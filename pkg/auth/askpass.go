package auth

import (
	"fmt"
	"os"
	"strings"
)

// bb doubles as git's askpass helper.
//
// git runs the program named by GIT_ASKPASS with the prompt as its only
// argument and reads the answer from the program's standard output. Using
// the bb binary itself — rather than a generated helper script — keeps the
// mechanism identical on every platform: a "#!/bin/sh" helper is not
// executable on Windows unless a POSIX shell happens to be on PATH, and git
// resolves a shebang to the interpreter's base name and looks *that* up on
// PATH.
const (
	// AskPassEnvVar marks a bb process as git's askpass helper.
	AskPassEnvVar = "BB_GIT_ASKPASS"

	// UsernameEnvVar and PasswordEnvVar carry the credentials to the
	// helper process. They are set only on the environment of the git
	// child process, never in the user's shell.
	UsernameEnvVar = "BB_GIT_USERNAME"
	PasswordEnvVar = "BB_GIT_PASSWORD"
)

// IsAskPassHelper reports whether the current process was started as git's
// askpass helper.
func IsAskPassHelper() bool {
	return os.Getenv(AskPassEnvVar) == "1"
}

// AskPassAnswer returns the credential git is asking for.
//
// The prompt is matched on its leading word because git embeds the account
// name in the password prompt — "Password for 'https://user@bitbucket.org':"
// — so an account name that happens to contain "username" must not be
// mistaken for a username prompt.
func AskPassAnswer(prompt string) string {
	if strings.HasPrefix(prompt, "Username") {
		return os.Getenv(UsernameEnvVar)
	}
	return os.Getenv(PasswordEnvVar)
}

// RunAskPass answers git's prompt on standard output.
//
// It returns the process exit code: 0 when an answer was written, 1 when no
// credential is available.
func RunAskPass(args []string) int {
	prompt := ""
	if len(args) > 0 {
		prompt = args[0]
	}

	answer := AskPassAnswer(prompt)
	if answer == "" {
		return 1
	}

	fmt.Fprintln(os.Stdout, answer)
	return 0
}
