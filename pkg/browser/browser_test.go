package browser

import "testing"

func TestEscapePath(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "plain branch",
			in:   "main",
			want: "main",
		},
		{
			name: "slash separated segments are preserved",
			in:   "feature/JIRA-123",
			want: "feature/JIRA-123",
		},
		{
			name: "query separator is escaped",
			in:   "feature?x=1",
			want: "feature%3Fx=1",
		},
		{
			name: "fragment separator is escaped",
			in:   "feature#1",
			want: "feature%231",
		},
		{
			name: "ampersand is legal in a path and is preserved",
			in:   "a&b",
			want: "a&b",
		},
		{
			name: "space is escaped",
			in:   "my branch",
			want: "my%20branch",
		},
		{
			name: "escape happens per segment",
			in:   "feat/x?y",
			want: "feat/x%3Fy",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EscapePath(tc.in); got != tc.want {
				t.Errorf("EscapePath(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
