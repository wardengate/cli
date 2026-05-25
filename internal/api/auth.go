package api

import "fmt"

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token       string `json:"token"`
	Keyword     string `json:"keyword"`
	DateExpired string `json:"date_expired"`
	Error       string `json:"error"`
	Msg         string `json:"msg"`
}

func (c *Client) Login(username, password string) (*AuthResponse, error) {
	var resp AuthResponse
	err := c.do("POST", "/api/v1/authentication/auth/", AuthRequest{
		Username: username,
		Password: password,
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	if resp.Token == "" {
		if resp.Msg != "" {
			return nil, fmt.Errorf("%s", resp.Msg)
		}
		return nil, fmt.Errorf("login failed: no token returned (MFA may be required)")
	}
	return &resp, nil
}

type UserProfile struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

func (c *Client) Profile() (*UserProfile, error) {
	var resp UserProfile
	if err := c.do("GET", "/api/v1/users/profile/", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

type Org struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (c *Client) CurrentOrg() (*Org, error) {
	var resp Org
	if err := c.do("GET", "/api/v1/orgs/orgs/current/", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
