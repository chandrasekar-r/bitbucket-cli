package sshurl

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "legacy scp-like host is rewritten",
			in:   "git@bitbucket.org:myws/my-repo.git",
			want: "git@ssh.bitbucket.org:myws/my-repo.git",
		},
		{
			name: "legacy url form is rewritten",
			in:   "ssh://git@bitbucket.org/myws/my-repo.git",
			want: "ssh://git@ssh.bitbucket.org/myws/my-repo.git",
		},
		{
			name: "legacy url form keeps the port",
			in:   "ssh://git@bitbucket.org:22/myws/my-repo.git",
			want: "ssh://git@ssh.bitbucket.org:22/myws/my-repo.git",
		},
		{
			name: "current scp-like host is unchanged",
			in:   "git@ssh.bitbucket.org:myws/my-repo.git",
			want: "git@ssh.bitbucket.org:myws/my-repo.git",
		},
		{
			name: "current url form is unchanged",
			in:   "ssh://git@ssh.bitbucket.org/myws/my-repo.git",
			want: "ssh://git@ssh.bitbucket.org/myws/my-repo.git",
		},
		{
			name: "https is untouched",
			in:   "https://bitbucket.org/myws/my-repo.git",
			want: "https://bitbucket.org/myws/my-repo.git",
		},
		{
			name: "https with credentials is untouched",
			in:   "https://user@bitbucket.org/myws/my-repo.git",
			want: "https://user@bitbucket.org/myws/my-repo.git",
		},
		{
			name: "git protocol is untouched",
			in:   "git://bitbucket.org/myws/my-repo.git",
			want: "git://bitbucket.org/myws/my-repo.git",
		},
		{
			name: "other ssh host is untouched",
			in:   "git@github.com:owner/repo.git",
			want: "git@github.com:owner/repo.git",
		},
		{
			name: "empty string is untouched",
			in:   "",
			want: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Normalize(tc.in); got != tc.want {
				t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestNormalize_LegacyHostInPath guards against rewriting a repository path
// that happens to contain the legacy hostname.
func TestNormalize_LegacyHostInPath(t *testing.T) {
	in := "git@bitbucket.org:myws/bitbucket.org.git"
	want := "git@ssh.bitbucket.org:myws/bitbucket.org.git"
	if got := Normalize(in); got != want {
		t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
	}
}

func TestIsSCPLike(t *testing.T) {
	scpLike := []string{
		"git@bitbucket.org:myws/my-repo.git",
		"git@ssh.bitbucket.org:myws/my-repo.git",
	}
	for _, u := range scpLike {
		if !IsSCPLike(u) {
			t.Errorf("IsSCPLike(%q) = false, want true", u)
		}
	}

	notSCPLike := []string{
		"https://bitbucket.org/myws/my-repo.git",
		"ssh://git@ssh.bitbucket.org/myws/my-repo.git",
		"ext::git-remote-ext",
		"",
	}
	for _, u := range notSCPLike {
		if IsSCPLike(u) {
			t.Errorf("IsSCPLike(%q) = true, want false", u)
		}
	}
}
