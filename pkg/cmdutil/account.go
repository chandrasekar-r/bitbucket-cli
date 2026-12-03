package cmdutil

import (
	bbauth "github.com/chandrasekar-r/bitbucket-cli/pkg/auth"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/api"
)

// EnsureAccountUsername fills in the handle of an account that was stored
// without one.
//
// The handle used to be read from a "username" field that Bitbucket's
// account object does not have, so it was always empty and every account
// written to the token store has an empty username — including the key it is
// filed under. The lookup resolves the handle for the active account.
func EnsureAccountUsername(f *Factory, store *bbauth.TokenStore, acc *bbauth.Account) error {
	if acc == nil || acc.Username != "" {
		return nil
	}
	lookup := func() (string, error) {
		httpClient, err := f.HttpClient()
		if err != nil {
			return "", err
		}
		client := api.New(httpClient, f.BaseURL)
		user, err := client.GetUser()
		if err != nil {
			return "", err
		}
		return user.Username, nil
	}
	return store.EnsureUsername(acc, lookup)
}
