package auth

import "os"

// EnvAccount returns an account built from the BITBUCKET_USERNAME and
// BITBUCKET_TOKEN environment variables, or nil when they are not both set.
//
// Environment credentials take priority over stored ones everywhere else in
// bb, so the `bb auth` commands have to see them too — otherwise `bb auth
// status` would report "not logged in" for a session that works.
func EnvAccount() *Account {
	user := os.Getenv("BITBUCKET_USERNAME")
	token := os.Getenv("BITBUCKET_TOKEN")
	if user == "" || token == "" {
		return nil
	}
	return &Account{
		Username:    user,
		AccessToken: token,
		TokenType:   "bearer",
		AuthType:    AuthTypeToken,
	}
}
