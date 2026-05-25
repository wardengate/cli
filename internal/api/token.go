package api

import "fmt"

type ConnectionTokenRequest struct {
	Asset         string         `json:"asset"`
	Account       string         `json:"account"`
	Protocol      string         `json:"protocol"`
	InputUsername string         `json:"input_username"`
	InputSecret   string         `json:"input_secret"`
	ConnectMethod string         `json:"connect_method"`
	ConnectOptions map[string]any `json:"connect_options,omitempty"`
}

type ConnectionToken struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

type ClientURLResponse struct {
	URL string `json:"url"`
}

func (c *Client) CreateConnectionToken(req ConnectionTokenRequest) (*ConnectionToken, error) {
	var resp ConnectionToken
	if err := c.do("POST", "/api/v1/authentication/connection-token/", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetClientURL(tokenID string) (string, error) {
	var resp ClientURLResponse
	path := "/api/v1/authentication/connection-token/" + tokenID + "/client-url/"
	if err := c.do("GET", path, nil, &resp); err != nil {
		return "", err
	}
	if resp.URL == "" {
		return "", fmt.Errorf("empty client URL returned")
	}
	return resp.URL, nil
}

func (c *Client) ConnectAsset(assetID, accountID, protocol, connectMethod string) (string, error) {
	if connectMethod == "" {
		connectMethod = defaultConnectMethod(protocol)
	}
	token, err := c.CreateConnectionToken(ConnectionTokenRequest{
		Asset:         assetID,
		Account:       accountID,
		Protocol:      protocol,
		ConnectMethod: connectMethod,
	})
	if err != nil {
		return "", err
	}
	return c.GetClientURL(token.ID)
}

func defaultConnectMethod(protocol string) string {
	switch protocol {
	case "ssh", "telnet", "sftp":
		return "ssh_client"
	case "rdp":
		return "mstsc"
	case "vnc":
		return "vnc_client"
	default:
		return "ssh_client"
	}
}
