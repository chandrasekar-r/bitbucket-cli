package api

import "encoding/json"

// Account represents a Bitbucket Cloud user account.
//
// Bitbucket's account object has no "username" field: the account handle
// lives in "nickname", and "display_name" is only a display label. Older
// responses did carry "username", so all three are accepted and Username is
// populated with the best available handle.
type Account struct {
	Username    string `json:"nickname"`
	DisplayName string `json:"display_name"`
	UUID        string `json:"uuid"`
	AccountID   string `json:"account_id"`
}

// UnmarshalJSON decodes an account, falling back through the field names
// Bitbucket has used for the account handle.
func (a *Account) UnmarshalJSON(data []byte) error {
	var raw struct {
		Nickname    string `json:"nickname"`
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		UUID        string `json:"uuid"`
		AccountID   string `json:"account_id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	a.Username = raw.Nickname
	if a.Username == "" {
		a.Username = raw.Username
	}
	if a.Username == "" {
		a.Username = raw.DisplayName
	}
	a.DisplayName = raw.DisplayName
	a.UUID = raw.UUID
	a.AccountID = raw.AccountID
	return nil
}
