package api

import "encoding/json"

// User represents the Bitbucket Cloud authenticated user resource.
// Returned by GET /user.
type User struct {
	Username    string
	DisplayName string
	UUID        string
	AccountID   string
	Links       struct {
		Avatar struct {
			Href string `json:"href"`
		} `json:"avatar"`
	} `json:"links"`
}

// UnmarshalJSON decodes the user resource.
//
// Account cannot simply be embedded here: it defines its own UnmarshalJSON,
// and an embedded type's methods are promoted, so *User would implement
// json.Unmarshaler and the links field would never be decoded.
func (u *User) UnmarshalJSON(data []byte) error {
	var raw struct {
		Nickname    string `json:"nickname"`
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		UUID        string `json:"uuid"`
		AccountID   string `json:"account_id"`
		Links       struct {
			Avatar struct {
				Href string `json:"href"`
			} `json:"avatar"`
		} `json:"links"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	u.Username = raw.Nickname
	if u.Username == "" {
		u.Username = raw.Username
	}
	if u.Username == "" {
		u.Username = raw.DisplayName
	}
	u.DisplayName = raw.DisplayName
	u.UUID = raw.UUID
	u.AccountID = raw.AccountID
	u.Links = raw.Links
	return nil
}

// GetUser fetches the authenticated user's profile.
// Used during `bb auth login` to validate credentials and retrieve the username.
func (c *Client) GetUser() (*User, error) {
	var u User
	if err := c.Get("/user", &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// workspaceEntry is the shape of each item in GET /workspaces values.
type workspaceEntry struct {
	Workspace struct {
		Slug string `json:"slug"`
		Name string `json:"name"`
	} `json:"workspace"`
	// Bitbucket returns the workspace directly (not nested) in the /workspaces endpoint
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// GetUserWorkspaces returns all workspace slugs accessible to the authenticated user.
//
// The endpoint is /user/workspaces — there is no /workspaces collection
// route in the Bitbucket Cloud API.
func (c *Client) GetUserWorkspaces() ([]string, error) {
	items, err := PaginateAll(c, "/user/workspaces?pagelen=100", 0)
	if err != nil {
		return nil, err
	}

	var slugs []string
	for _, raw := range items {
		var entry workspaceEntry
		if err := json.Unmarshal(raw, &entry); err != nil {
			continue
		}
		slug := entry.Slug
		if slug == "" {
			slug = entry.Workspace.Slug
		}
		if slug != "" {
			slugs = append(slugs, slug)
		}
	}
	return slugs, nil
}
