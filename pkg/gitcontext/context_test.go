package gitcontext

import "testing"

func TestParseRemoteURL(t *testing.T) {
	cases := []struct {
		name      string
		remote    string
		workspace string
		slug      string
	}{
		{
			name:      "ssh host (current)",
			remote:    "git@ssh.bitbucket.org:myws/my-repo.git",
			workspace: "myws",
			slug:      "my-repo",
		},
		{
			name:      "ssh url form (current)",
			remote:    "ssh://git@ssh.bitbucket.org/myws/my-repo.git",
			workspace: "myws",
			slug:      "my-repo",
		},
		{
			name:      "ssh url form with port (current)",
			remote:    "ssh://git@ssh.bitbucket.org:22/myws/my-repo.git",
			workspace: "myws",
			slug:      "my-repo",
		},
		{
			name:      "ssh host (legacy)",
			remote:    "git@bitbucket.org:myws/my-repo.git",
			workspace: "myws",
			slug:      "my-repo",
		},
		{
			name:      "ssh url form (legacy)",
			remote:    "ssh://git@bitbucket.org/myws/my-repo.git",
			workspace: "myws",
			slug:      "my-repo",
		},
		{
			name:      "https",
			remote:    "https://bitbucket.org/myws/my-repo.git",
			workspace: "myws",
			slug:      "my-repo",
		},
		{
			name:      "https with username",
			remote:    "https://user@bitbucket.org/myws/my-repo.git",
			workspace: "myws",
			slug:      "my-repo",
		},
		{
			name:      "ssh host without .git suffix",
			remote:    "git@ssh.bitbucket.org:myws/my-repo",
			workspace: "myws",
			slug:      "my-repo",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := ParseRemoteURL(tc.remote)
			if ctx == nil {
				t.Fatalf("ParseRemoteURL(%q) = nil, want %s/%s", tc.remote, tc.workspace, tc.slug)
			}
			if ctx.Workspace != tc.workspace {
				t.Errorf("workspace: got %q, want %q", ctx.Workspace, tc.workspace)
			}
			if ctx.RepoSlug != tc.slug {
				t.Errorf("slug: got %q, want %q", ctx.RepoSlug, tc.slug)
			}
		})
	}
}

func TestParseRemoteURL_NonBitbucket(t *testing.T) {
	cases := []string{
		"git@github.com:owner/repo.git",
		"ssh://git@github.com/owner/repo.git",
		"https://github.com/owner/repo.git",
		"https://example.com/myws/my-repo.git",
		"",
	}
	for _, remote := range cases {
		if ctx := ParseRemoteURL(remote); ctx != nil {
			t.Errorf("ParseRemoteURL(%q) = %+v, want nil", remote, ctx)
		}
	}
}
