package notify

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func TestBuildCommand_CurrentPlatform(t *testing.T) {
	name, args := buildCommand("Test Title", "Test message", "")
	switch runtime.GOOS {
	case "darwin", "linux", "windows":
		if name == "" {
			t.Fatalf("expected non-empty command name on %s", runtime.GOOS)
		}
		if len(args) == 0 {
			t.Fatalf("expected non-empty args on %s", runtime.GOOS)
		}
	default:
		t.Skipf("unsupported platform %s", runtime.GOOS)
	}
}

func TestBuildCommand_DarwinSubtitle(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("darwin-only test")
	}
	name, args := buildCommand("Title", "Body", "Sub")
	if name != "osascript" {
		t.Fatalf("expected osascript, got %s", name)
	}
	// The script should contain the subtitle clause
	script := args[len(args)-1]
	if got := `subtitle "Sub"`; !contains(script, got) {
		t.Errorf("expected script to contain %q, got %q", got, script)
	}
}

func TestEscapeAS(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hello"},
		{`say "hi"`, `say \"hi\"`},
		{`""`, `\"\"`},
		{"", ""},
		{"no quotes here", "no quotes here"},
		{`back\slash`, `back\\slash`},
		{`trailing\`, `trailing\\`},
		{`a\"b`, `a\\\"b`},
	}
	for _, tt := range tests {
		got := escapeAS(tt.input)
		if got != tt.want {
			t.Errorf("escapeAS(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// TestEscapeAS_NoUnescapedQuote asserts the security invariant that matters:
// every quote in the escaped output is escaped, so attacker-controlled input
// can never terminate the AppleScript string literal early and turn the rest
// of the text into executable AppleScript.
//
// This is what a backslash before a quote used to break: AppleScript reads
// \" as an escaped quote, so an unescaped backslash swallowed the escape and
// the quote closed the literal.
func TestEscapeAS_NoUnescapedQuote(t *testing.T) {
	inputs := []string{
		"plain",
		`say "hi"`,
		`back\slash`,
		`trailing\`,
		`a\"b`,
		`\" & (do shell script "id") & "`,
		`\\`,
		`\`,
		`""`,
	}
	for _, in := range inputs {
		out := escapeAS(in)
		for i := 0; i < len(out); i++ {
			if out[i] != '"' {
				continue
			}
			backslashes := 0
			for j := i - 1; j >= 0 && out[j] == '\\'; j-- {
				backslashes++
			}
			if backslashes%2 == 0 {
				t.Errorf("escapeAS(%q) = %q has an unescaped quote at index %d", in, out, i)
			}
		}
	}
}

// TestEscapeAS_DarwinLiteralRoundTrip runs the escaped value through
// osascript and checks it comes back verbatim — proof that the literal was
// not terminated early.
func TestEscapeAS_DarwinLiteralRoundTrip(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("darwin-only test")
	}
	payloads := []string{
		`say "hi"`,
		`back\slash`,
		`x\" & (do shell script "echo PWNED") & "`,
	}
	for _, p := range payloads {
		script := `return "` + escapeAS(p) + `"`
		out, err := exec.Command("osascript", "-e", script).CombinedOutput()
		if err != nil {
			t.Fatalf("osascript failed for %q: %v | %s", p, err, out)
		}
		if got := strings.TrimRight(string(out), "\n"); got != p {
			t.Errorf("round trip of %q produced %q", p, got)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
