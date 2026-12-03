// Package browser provides cross-platform URL opening.
package browser

import (
	"net/url"
	"os/exec"
	"runtime"
	"strings"
)

// EscapePath escapes a branch name for use in a URL path.
//
// Each "/"-separated segment is escaped on its own so that the separators
// Bitbucket uses in branch URLs (e.g. "feature/JIRA-123") survive, while
// characters that would otherwise truncate or alter the URL — such as "?",
// "#", "&" and spaces — are percent-encoded.
func EscapePath(path string) string {
	segments := strings.Split(path, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return strings.Join(segments, "/")
}

// Open opens url in the system's default browser.
// Returns an error if the browser command fails; the process is not waited on
// (the browser opens asynchronously).
func Open(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		// Do not go through cmd.exe: it parses the command line itself, so a
		// URL containing "&" (or any other cmd metacharacter) would be split
		// into a second command. rundll32 hands the URL to the shell's URL
		// handler without any shell parsing.
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default: // linux and others
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
