package auth

import (
	"fmt"
	"os"
	"os/exec"
)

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
// The bb binary itself is installed as git's askpass helper: git runs it
// with the prompt as its only argument and reads the credential from its
// standard output. Using the binary rather than a generated helper script
// keeps the mechanism identical on every platform — a "#!/bin/sh" script is
// not executable on Windows unless a POSIX shell happens to be on PATH, and
// git resolves a shebang to the interpreter's base name and looks that up on
// PATH.
//
// When no credentials are available the command is left untouched and git
// falls back to its normal prompting behaviour.
func PrepareGitClone(cmd *exec.Cmd) error {
	username, password := CloneCredentials()
	if username == "" || password == "" {
		return nil
	}

	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locating the bb executable to use as git's askpass helper: %w", err)
	}

	cmd.Env = append(os.Environ(),
		"GIT_ASKPASS="+self,
		"GIT_TERMINAL_PROMPT=0",
		AskPassEnvVar+"=1",
		UsernameEnvVar+"="+username,
		PasswordEnvVar+"="+password,
	)
	return nil
}
