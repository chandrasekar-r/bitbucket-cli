package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestTableRender(t *testing.T) {
	var buf bytes.Buffer
	tbl := NewTable(&buf, false)
	tbl.AddHeader("NAME", "STATE")
	tbl.AddRow("fix-login", "OPEN")
	if err := tbl.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "NAME") || !strings.Contains(out, "fix-login") {
		t.Errorf("unexpected output: %q", out)
	}
}

// TestTableRenderTwice guards against Render mutating the caller's header
// slice, which would wrap the headers in ANSI codes again on every render.
func TestTableRenderTwice(t *testing.T) {
	var buf bytes.Buffer
	tbl := NewTable(&buf, true)
	tbl.AddHeader("NAME")
	tbl.AddRow("fix-login")

	if err := tbl.Render(); err != nil {
		t.Fatalf("first Render: %v", err)
	}
	if err := tbl.Render(); err != nil {
		t.Fatalf("second Render: %v", err)
	}

	out := buf.String()
	if strings.Count(out, "\033[1m") != 2 {
		t.Errorf("expected one bold sequence per render (2 total), got %d in %q",
			strings.Count(out, "\033[1m"), out)
	}
	if strings.Contains(out, "\033[1m\033[1m") {
		t.Errorf("headers were wrapped twice: %q", out)
	}
}
