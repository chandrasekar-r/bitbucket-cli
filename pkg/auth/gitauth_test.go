package auth

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestMain lets the test binary act as git's askpass helper, exactly like the
// real bb binary does, so the end-to-end test can drive the real protocol
// with the real git.
func TestMain(m *testing.M) {
	if IsAskPassHelper() {
		os.Exit(RunAskPass(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// fakeGit installs a `git` executable on PATH that records its argv and
// environment, so a test can assert what the real git would have seen.
//
// The helper has to be a batch file on Windows: a shell script with a shebang
// cannot be executed there directly.
func fakeGit(t *testing.T) (dir, argvFile, envFile string) {
	t.Helper()
	dir = t.TempDir()
	argvFile = filepath.Join(dir, "argv.txt")
	envFile = filepath.Join(dir, "env.txt")

	name := "git"
	var script string
	if runtime.GOOS == "windows" {
		name = "git.bat"
		script = "@echo off\r\n" +
			"echo %* > \"" + argvFile + "\"\r\n" +
			"set > \"" + envFile + "\"\r\n"
	} else {
		script = "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argvFile + "\nenv > " + envFile + "\n"
	}

	gitPath := filepath.Join(dir, name)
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
	if err := PrepareGitClone(cmd); err != nil {
		t.Fatalf("PrepareGitClone: %v", err)
	}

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

// TestPrepareGitClone_UsesBinaryAsAskpass checks that the askpass helper is
// the bb binary itself.
//
// A generated "#!/bin/sh" helper cannot be executed on Windows unless a
// POSIX shell happens to be on PATH — git resolves a shebang to the
// interpreter's base name and looks that up on PATH — so the helper must be
// a native executable instead.
func TestPrepareGitClone_UsesBinaryAsAskpass(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("BITBUCKET_USERNAME", "jane")
	t.Setenv("BITBUCKET_TOKEN", "SECRET-TOKEN-123")

	self, err := os.Executable()
	if err != nil {
		t.Fatalf("locating the test binary: %v", err)
	}

	cmd := exec.Command("git", "clone", "--", "https://bitbucket.org/myws/my-repo.git")
	if err := PrepareGitClone(cmd); err != nil {
		t.Fatalf("PrepareGitClone: %v", err)
	}

	var askpass string
	var username, password string
	for _, kv := range cmd.Env {
		switch {
		case strings.HasPrefix(kv, "GIT_ASKPASS="):
			askpass = strings.TrimPrefix(kv, "GIT_ASKPASS=")
		case strings.HasPrefix(kv, UsernameEnvVar+"="):
			username = strings.TrimPrefix(kv, UsernameEnvVar+"=")
		case strings.HasPrefix(kv, PasswordEnvVar+"="):
			password = strings.TrimPrefix(kv, PasswordEnvVar+"=")
		}
	}

	if askpass != self {
		t.Errorf("GIT_ASKPASS = %q, want the bb binary %q", askpass, self)
	}
	if username != "jane" {
		t.Errorf("username = %q, want %q", username, "jane")
	}
	if password != "SECRET-TOKEN-123" {
		t.Errorf("password = %q, want the access token", password)
	}
}

// TestAskPassAnswer checks that the helper answers git's prompts correctly.
//
// The password prompt embeds the account name — "Password for
// 'https://jane.username@bitbucket.org': " — so matching on anything but the
// leading word would hand the username to git as the password.
func TestAskPassAnswer(t *testing.T) {
	t.Setenv(UsernameEnvVar, "the-user")
	t.Setenv(PasswordEnvVar, "the-password")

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
			if got := AskPassAnswer(tc.prompt); got != tc.want {
				t.Errorf("askpass answered %q, want %q", got, tc.want)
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
	if err := PrepareGitClone(cmd); err != nil {
		t.Fatalf("PrepareGitClone: %v", err)
	}

	if cmd.Env != nil {
		t.Errorf("expected the command environment to be untouched, got %v", cmd.Env)
	}
}

// TestGitAskPass_EndToEnd drives the real git through the real askpass
// protocol: git asks the helper for a username and for a password, and the
// helper has to answer both.
//
// This is the check that matters on Windows, where a generated shell script
// is not executable unless a POSIX shell happens to be on PATH. The test
// binary impersonates the bb binary here (see TestMain), so the helper under
// test is the same code path the shipped binary uses.
func TestGitAskPass_EndToEnd(t *testing.T) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		// On CI the test must actually run: a green job that silently
		// skipped it would prove nothing about the Windows clone path.
		if os.Getenv("CI") != "" {
			t.Fatalf("git is required for this test: %v", err)
		}
		t.Skip("git is not installed")
	}

	self, err := os.Executable()
	if err != nil {
		t.Fatalf("locating the test binary: %v", err)
	}

	// Isolate git from the user's configuration so that a credential
	// helper or a stored credential cannot answer the prompt instead.
	isolated := t.TempDir()

	cmd := exec.Command(gitPath, "-c", "credential.helper=", "credential", "fill")
	cmd.Stdin = strings.NewReader("protocol=https\nhost=bitbucket.org\n\n")
	cmd.Env = append(os.Environ(),
		"GIT_ASKPASS="+self,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_GLOBAL="+filepath.Join(isolated, "gitconfig"),
		"GIT_CONFIG_SYSTEM="+filepath.Join(isolated, "systemconfig"),
		AskPassEnvVar+"=1",
		UsernameEnvVar+"=jane",
		PasswordEnvVar+"=SECRET-TOKEN-123",
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git credential fill: %v\n%s", err, out)
	}

	got := string(out)
	if !strings.Contains(got, "username=jane") {
		t.Errorf("git did not receive the username:\n%s", got)
	}
	if !strings.Contains(got, "password=SECRET-TOKEN-123") {
		t.Errorf("git did not receive the password:\n%s", got)
	}
}
