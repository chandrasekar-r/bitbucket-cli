// Package notify provides cross-platform desktop notifications.
package notify

import (
	"os/exec"
	"runtime"
	"strings"
)

// Send fires a desktop notification. Best-effort: errors are silently ignored.
func Send(title, message, subtitle string) {
	name, args := buildCommand(title, message, subtitle)
	if name == "" {
		return
	}
	cmd := exec.Command(name, args...)
	_ = cmd.Start() // fire and forget
}

// buildCommand returns the OS-specific notification command and arguments.
func buildCommand(title, message, subtitle string) (string, []string) {
	switch runtime.GOOS {
	case "darwin":
		script := `display notification "` + escapeAS(message) + `" with title "` + escapeAS(title) + `"`
		if subtitle != "" {
			script += ` subtitle "` + escapeAS(subtitle) + `"`
		}
		return "osascript", []string{"-e", script}
	case "linux":
		return "notify-send", []string{title, message}
	case "windows":
		// Single quotes are PowerShell string delimiters; escape by doubling them.
		ps := `[System.Reflection.Assembly]::LoadWithPartialName('System.Windows.Forms') | Out-Null; ` +
			`$n = New-Object System.Windows.Forms.NotifyIcon; ` +
			`$n.Icon = [System.Drawing.SystemIcons]::Information; ` +
			`$n.Visible = $true; ` +
			`$n.ShowBalloonTip(5000, '` + escapePS(title) + `', '` + escapePS(message) + `', 'Info')`
		return "powershell", []string{"-Command", ps}
	default:
		return "", nil
	}
}

// escapeAS escapes a string for embedding in an AppleScript string literal.
//
// Backslashes must be escaped before quotes. AppleScript reads \" as an
// escaped quote, so a literal backslash immediately before a quote would
// otherwise swallow the quote's escape and let the string literal end early —
// turning the rest of the text into executable AppleScript.
func escapeAS(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, `"`, `\"`)
}

// escapePS escapes single quotes for PowerShell single-quoted strings.
// In PowerShell, a literal single quote inside '' is represented as ''.
func escapePS(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
