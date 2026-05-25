package api

import (
	"fmt"
	"net/url"
	"strings"
)

type PermedAccount struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Alias    string `json:"alias"`
}

type PermedProtocol struct {
	Name string `json:"name"`
	Port int    `json:"port"`
}

type Asset struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Address         string           `json:"address"`
	Platform        string           `json:"platform"`
	Category        string           `json:"category"`
	Type            string           `json:"type"`
	PermedAccounts  []PermedAccount  `json:"permed_accounts"`
	PermedProtocols []PermedProtocol `json:"permed_protocols"`
}

type AssetListResponse struct {
	Count   int     `json:"count"`
	Results []Asset `json:"results"`
}

type AssetQuery struct {
	Search string
	Limit  int
	Offset int
}

func (c *Client) ListAssets(q AssetQuery) (*AssetListResponse, error) {
	if q.Limit <= 0 {
		q.Limit = 100
	}
	params := url.Values{}
	params.Set("limit", fmt.Sprintf("%d", q.Limit))
	params.Set("offset", fmt.Sprintf("%d", q.Offset))
	params.Set("oid", c.orgID)
	if q.Search != "" {
		params.Set("search", q.Search)
	}
	path := "/api/v1/perms/users/self/assets/?" + params.Encode()
	var resp AssetListResponse
	if err := c.do("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetAsset(assetID string) (*Asset, error) {
	path := "/api/v1/perms/users/self/assets/" + assetID + "/"
	var resp Asset
	if err := c.do("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ResolveAsset(nameOrID string) (*Asset, error) {
	nameOrID = strings.TrimSpace(nameOrID)
	if nameOrID == "" {
		return nil, fmt.Errorf("asset name or id is required")
	}
	if asset, err := c.GetAsset(nameOrID); err == nil {
		return asset, nil
	}
	list, err := c.ListAssets(AssetQuery{Search: nameOrID, Limit: 50})
	if err != nil {
		return nil, err
	}
	var matches []Asset
	lower := strings.ToLower(nameOrID)
	for _, asset := range list.Results {
		if strings.EqualFold(asset.ID, nameOrID) || strings.EqualFold(asset.Name, nameOrID) {
			matches = append(matches, asset)
		} else if strings.Contains(strings.ToLower(asset.Name), lower) {
			matches = append(matches, asset)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("asset not found: %s", nameOrID)
	case 1:
		detail, err := c.GetAsset(matches[0].ID)
		if err != nil {
			return &matches[0], nil
		}
		return detail, nil
	default:
		names := make([]string, 0, len(matches))
		for _, m := range matches {
			names = append(names, m.Name)
		}
		return nil, fmt.Errorf("ambiguous asset %q: %s", nameOrID, strings.Join(names, ", "))
	}
}

func (a *Asset) PickProtocol(name string) (*PermedProtocol, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		name = "ssh"
	}
	for i := range a.PermedProtocols {
		p := &a.PermedProtocols[i]
		if strings.EqualFold(p.Name, name) {
			return p, nil
		}
	}
	return nil, fmt.Errorf("protocol %q not available on asset %s", name, a.Name)
}

func (a *Asset) PickAccount(name string) (*PermedAccount, error) {
	if len(a.PermedAccounts) == 0 {
		return nil, fmt.Errorf("no accounts available on asset %s", a.Name)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return &a.PermedAccounts[0], nil
	}
	for i := range a.PermedAccounts {
		acc := &a.PermedAccounts[i]
		if strings.EqualFold(acc.ID, name) ||
			strings.EqualFold(acc.Name, name) ||
			strings.EqualFold(acc.Username, name) ||
			strings.EqualFold(acc.Alias, name) {
			return acc, nil
		}
	}
	return nil, fmt.Errorf("account %q not found on asset %s", name, a.Name)
}
