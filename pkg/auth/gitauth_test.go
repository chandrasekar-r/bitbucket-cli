package auth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGit installs a `git` executable on PATH that records its argv and
// environment, so a test can assert what the real git would have seen.
func fakeGit(t *testing.T) (dir, argvFile, envFile string) {
	t.Helper()
	dir = t.TempDir()
	argvFile = filepath.Join(dir, "argv.txt")
	envFile = filepath.Join(dir, "env.txt")

	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argvFile + "\nenv > " + envFile + "\n"
	gitPath := filepath.Join(dir, "git")
	if err := os.WriteFile(gitPath, []byte(script), 0700); err != nil {
		t.Fatalf("writing fake git: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir, argvFile, envFile
}

// TestPrepareGitClone_NoCredentialsInArgv is the core guarantee: the access
// token must not appear in git's command line (visible to every local user
// through `ps`) nor in the cloned repository's .git/config.
func TestPrepareGitClone_NoCredentialsInArgv(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("BITBUCKET_USERNAME", "jane")
	t.Setenv("BITBUCKET_TOKEN", "SECRET-TOKEN-123")

	_, argvFile, envFile := fakeGit(t)

	url := "https://bitbucket.org/myws/my-repo.git"
	cmd := exec.Command("git", "clone", "--", url)
	cleanup, err := PrepareGitClone(cmd)
	if err != nil {
		t.Fatalf("PrepareGitClone: %v", err)
	}
	defer cleanup()

	if err := cmd.Run(); err != nil {
		t.Fatalf("running fake git: %v", err)
	}

	argv, err := os.ReadFile(argvFile)
	if err != nil {
		t.Fatalf("reading argv: %v", err)
	}
	argvText := string(argv)
	if strings.Contains(argvText, "SECRET-TOKEN-123") {
		t.Errorf("token leaked into git's argv: %q", argvText)
	}
	if strings.Contains(argvText, "jane") {
		t.Errorf("credentials leaked into git's argv: %q", argvText)
	}
	if !strings.Contains(argvText, url) {
		t.Errorf("expected the clean clone URL in argv, got %q", argvText)
	}

	env, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatalf("reading env: %v", err)
	}
	envText := string(env)
	if !strings.Contains(envText, "GIT_ASKPASS=") {
		t.Errorf("GIT_ASKPASS not set in git's environment")
	}
	if !strings.Contains(envText, "GIT_TERMINAL_PROMPT=0") {
		t.Errorf("GIT_TERMINAL_PROMPT not disabled in git's environment")
	}
}

// TestAskPassScript checks that the helper answers git's prompts correctly.
//
// The password prompt embeds the account name — "Password for
// 'https://jane.username@bitbucket.org': " — so matching on anything but the
// leading word would hand the username to git as the password.
func TestAskPassScript(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "askpass.sh")
	if err := os.WriteFile(script, []byte(askPassScript), 0700); err != nil {
		t.Fatalf("writing askpass script: %v", err)
	}

	cases := []struct {
		name   string
		prompt string
		want   string
	}{
		{
			name:   "username prompt",
			prompt: "Username for 'https://bitbucket.org': ",
			want:   "the-user",
		},
		{
			name:   "password prompt",
			prompt: "Password for 'https://bitbucket.org': ",
			want:   "the-password",
		},
		{
			name:   "password prompt whose account name contains username",
			prompt: "Password for 'https://jane.username@bitbucket.org': ",
			want:   "the-password",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("sh", script, tc.prompt)
			cmd.Env = append(os.Environ(),
				"BB_GIT_USERNAME=the-user",
				"BB_GIT_PASSWORD=the-password",
			)
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("running askpass helper: %v", err)
			}
			if string(out) != tc.want {
				t.Errorf("askpass answered %q, want %q", out, tc.want)
			}
		})
	}
}

// TestPrepareGitClone_NoCredentials verifies that a clone without stored
// credentials is left alone — an SSH clone must not get
// GIT_TERMINAL_PROMPT=0, and git should still be able to prompt.
func TestPrepareGitClone_NoCredentials(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("BITBUCKET_USERNAME", "")
	t.Setenv("BITBUCKET_TOKEN", "")

	cmd := exec.Command("git", "clone", "--", "git@ssh.bitbucket.org:myws/my-repo.git")
	cleanup, err := PrepareGitClone(cmd)
	if err != nil {
		t.Fatalf("PrepareGitClone: %v", err)
	}
	defer cleanup()

	if cmd.Env != nil {
		t.Errorf("expected the command environment to be untouched, got %v", cmd.Env)
	}
}

// TestPrepareGitClone_Cleanup verifies the temporary helper is removed.
func TestPrepareGitClone_Cleanup(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("BITBUCKET_USERNAME", "jane")
	t.Setenv("BITBUCKET_TOKEN", "SECRET-TOKEN-123")

	cmd := exec.Command("git", "clone", "--", "https://bitbucket.org/myws/my-repo.git")
	cleanup, err := PrepareGitClone(cmd)
	if err != nil {
		t.Fatalf("PrepareGitClone: %v", err)
	}

	var scriptPath string
	for _, kv := range cmd.Env {
		if strings.HasPrefix(kv, "GIT_ASKPASS=") {
			scriptPath = strings.TrimPrefix(kv, "GIT_ASKPASS=")
		}
	}
	if scriptPath == "" {
		t.Fatal("GIT_ASKPASS was not set")
	}
	if _, err := os.Stat(scriptPath); err != nil {
		t.Fatalf("askpass helper missing: %v", err)
	}

	cleanup()
	if _, err := os.Stat(scriptPath); !os.IsNotExist(err) {
		t.Errorf("askpass helper was not removed by cleanup")
	}
}
