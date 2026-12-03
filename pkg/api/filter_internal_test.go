package api

import "testing"

func TestEscapeFilterValue(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain", in: "alice", want: "alice"},
		{name: "double quote is escaped", in: `a"b`, want: `a\"b`},
		{name: "backslash is escaped", in: `a\b`, want: `a\\b`},
		{name: "quote after backslash", in: `a\"b`, want: `a\\\"b`},
		{name: "empty", in: "", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := escapeFilterValue(tc.in); got != tc.want {
				t.Errorf("escapeFilterValue(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestEscapeFilterValue_PreventsInjection checks that a value cannot close
// the filter literal and add a term of its own.
func TestEscapeFilterValue_PreventsInjection(t *testing.T) {
	escaped := escapeFilterValue(`x" OR name ~ "z`)
	for i := 0; i < len(escaped); i++ {
		if escaped[i] != '"' {
			continue
		}
		backslashes := 0
		for j := i - 1; j >= 0 && escaped[j] == '\\'; j-- {
			backslashes++
		}
		if backslashes%2 == 0 {
			t.Errorf("unescaped quote at index %d in %q", i, escaped)
		}
	}
}
