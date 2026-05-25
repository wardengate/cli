package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const oauthRedirectURI = "http://127.0.0.1:14876/auth/callback"

type OAuthDiscovery struct {
	ClientID             string   `json:"client_id"`
	AuthorizationEndpoint string  `json:"authorization_endpoint"`
	TokenEndpoint        string   `json:"token_endpoint"`
	ScopesSupported      []string `json:"scopes_supported"`
}

type OAuthTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	ClientID     string
}

func DiscoverOAuth(site string, insecure bool) (*OAuthDiscovery, error) {
	client := httpClient(insecure)
	url := strings.TrimRight(site, "/") + "/core/auth/oauth2-provider/.well-known/oauth-authorization-server"
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("oauth discovery: %s", strings.TrimSpace(string(raw)))
	}
	var disc OAuthDiscovery
	if err := json.Unmarshal(raw, &disc); err != nil {
		return nil, err
	}
	if disc.ClientID == "" || disc.AuthorizationEndpoint == "" || disc.TokenEndpoint == "" {
		return nil, fmt.Errorf("incomplete oauth discovery document")
	}
	return &disc, nil
}

func LoginOAuth(site string, insecure bool) (*OAuthTokens, error) {
	disc, err := DiscoverOAuth(site, insecure)
	if err != nil {
		return nil, err
	}

	verifier, challenge, err := pkceChallenge()
	if err != nil {
		return nil, err
	}
	state, err := randomURLSafe(32)
	if err != nil {
		return nil, err
	}

	authURL, err := url.Parse(disc.AuthorizationEndpoint)
	if err != nil {
		return nil, err
	}
	q := authURL.Query()
	q.Set("response_type", "code")
	q.Set("client_id", disc.ClientID)
	q.Set("redirect_uri", oauthRedirectURI)
	q.Set("scope", "write read")
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	authURL.RawQuery = q.Encode()

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	srv := &http.Server{Addr: "127.0.0.1:14876"}
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			errCh <- fmt.Errorf("oauth state mismatch")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("State mismatch. You can close this window."))
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("missing authorization code")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("Missing code. You can close this window."))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body><p>Login successful. You can close this window and return to the terminal.</p></body></html>"))
		codeCh <- code
	})
	srv.Handler = mux

	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return nil, fmt.Errorf("start callback server: %w", err)
	}
	go func() {
		_ = srv.Serve(ln)
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	fmt.Println("Opening browser for login...")
	fmt.Println(authURL.String())
	openBrowser(authURL.String())

	select {
	case code := <-codeCh:
		return exchangeOAuthCode(site, disc, code, verifier, insecure)
	case err := <-errCh:
		return nil, err
	case <-time.After(5 * time.Minute):
		return nil, fmt.Errorf("oauth login timed out after 5 minutes")
	}
}

func exchangeOAuthCode(site string, disc *OAuthDiscovery, code, verifier string, insecure bool) (*OAuthTokens, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", oauthRedirectURI)
	form.Set("client_id", disc.ClientID)
	form.Set("code_verifier", verifier)

	req, err := http.NewRequest(http.MethodPost, disc.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := httpClient(insecure).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("token exchange: %s", strings.TrimSpace(string(raw)))
	}

	var body struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Error        string `json:"error"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	if body.Error != "" {
		return nil, fmt.Errorf("token exchange: %s", body.Error)
	}
	if body.AccessToken == "" {
		return nil, fmt.Errorf("token exchange returned empty access token")
	}
	return &OAuthTokens{
		AccessToken:  body.AccessToken,
		RefreshToken: body.RefreshToken,
		ExpiresIn:    body.ExpiresIn,
		ClientID:     disc.ClientID,
	}, nil
}

func RefreshOAuth(site string, clientID, refreshToken string, insecure bool) (*OAuthTokens, error) {
	disc, err := DiscoverOAuth(site, insecure)
	if err != nil {
		return nil, err
	}
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	form.Set("client_id", clientID)

	req, err := http.NewRequest(http.MethodPost, disc.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := httpClient(insecure).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("token refresh: %s", strings.TrimSpace(string(raw)))
	}
	var body struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Error        string `json:"error"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	if body.Error != "" {
		return nil, fmt.Errorf("token refresh: %s", body.Error)
	}
	refresh := body.RefreshToken
	if refresh == "" {
		refresh = refreshToken
	}
	return &OAuthTokens{
		AccessToken:  body.AccessToken,
		RefreshToken: refresh,
		ExpiresIn:    body.ExpiresIn,
		ClientID:     clientID,
	}, nil
}

func httpClient(insecure bool) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if insecure {
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = &tls.Config{}
		}
		transport.TLSClientConfig.InsecureSkipVerify = true
	}
	return &http.Client{Timeout: 30 * time.Second, Transport: transport}
}

func pkceChallenge() (verifier, challenge string, err error) {
	verifier, err = randomURLSafe(64)
	if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

func randomURLSafe(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func openBrowser(target string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	_ = cmd.Start()
}
