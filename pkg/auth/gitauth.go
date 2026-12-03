package auth

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// askPassScript is the helper git calls to obtain HTTPS credentials.
//
// Git runs GIT_ASKPASS with a prompt describing what it wants ("Username
// for 'https://bitbucket.org': " or "Password for ..."), so the helper
// answers with the matching credential. The credentials themselves are
// passed through the environment, never through the command line.
//
// The prompt is matched on its leading word because git embeds the account
// name in the password prompt — "Password for 'https://user@bitbucket.org':"
// — so an account name that happens to contain "username" must not be
// mistaken for a username prompt.
const askPassScript = `#!/bin/sh
case "$1" in
  Username*) printf '%s' "$BB_GIT_USERNAME" ;;
  *) printf '%s' "$BB_GIT_PASSWORD" ;;
esac
`

// CloneCredentials returns the username and password git should use for an
// HTTPS clone of Bitbucket Cloud.
//
// It returns empty strings when no credentials are available, in which case
// the caller should leave the clone URL untouched and let git prompt.
func CloneCredentials() (username, password string) {
	// 1. Environment variable token auth (CI/headless — highest priority)
	envUser := os.Getenv("BITBUCKET_USERNAME")
	envToken := os.Getenv("BITBUCKET_TOKEN")
	if envUser != "" && envToken != "" {
		return envUser, envToken
	}

	// 2. Stored credentials
	store := NewTokenStore()
	acc, err := store.GetActive()
	if err != nil || acc == nil {
		return "", ""
	}

	// Refresh the token if it has expired
	if acc.IsExpired() && acc.AuthType == AuthTypeOAuth {
		if rfErr := RefreshAccessToken(store, acc.Username); rfErr != nil {
			return "", ""
		}
		acc, err = store.GetAccount(acc.Username)
		if err != nil || acc == nil {
			return "", ""
		}
	}

	switch acc.AuthType {
	case AuthTypeOAuth:
		// Bitbucket OAuth token: x-token-auth is the required username
		return "x-token-auth", acc.AccessToken
	case AuthTypeToken:
		// Bitbucket API token uses Basic auth: username:token
		return acc.Username, acc.AccessToken
	}

	return "", ""
}

// PrepareGitClone configures cmd so that git can authenticate an HTTPS clone
// without the credentials appearing in the clone URL, in git's command line
// (visible to every local user through `ps`), or in the cloned repository's
// .git/config — where a credential-bearing URL would leave the access token
// in plaintext.
//
// It returns a cleanup function that removes the temporary askpass helper.
// When no credentials are available the command is left untouched and git
// falls back to its normal prompting behaviour.
func PrepareGitClone(cmd *exec.Cmd) (func(), error) {
	username, password := CloneCredentials()
	if username == "" || password == "" {
		return func() {}, nil
	}

	dir, err := os.MkdirTemp("", "bb-askpass-")
	if err != nil {
		return func() {}, fmt.Errorf("creating askpass helper: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(dir) }

	script := filepath.Join(dir, "askpass.sh")
	if err := os.WriteFile(script, []byte(askPassScript), 0700); err != nil {
		cleanup()
		return func() {}, fmt.Errorf("writing askpass helper: %w", err)
	}

	cmd.Env = append(os.Environ(),
		"GIT_ASKPASS="+script,
		"GIT_TERMINAL_PROMPT=0",
		"BB_GIT_USERNAME="+username,
		"BB_GIT_PASSWORD="+password,
	)
	return cleanup, nil
}
