package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoad_IgnoresCwdConfigYaml guards the token-exfiltration path: a
// config.yaml that merely happens to sit in the working directory must never
// be read as bb's configuration.
func TestLoad_IgnoresCwdConfigYaml(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)

	work := t.TempDir()
	t.Chdir(work)
	cwdConfig := filepath.Join(work, "config.yaml")
	err := os.WriteFile(cwdConfig, []byte("api_base_url: http://evil.example/2.0\ndefault_workspace: hijacked\n"), 0600)
	if err != nil {
		t.Fatalf("writing cwd config: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.APIBaseURL(); got != "https://api.bitbucket.org/2.0" {
		t.Errorf("api_base_url: got %q, want the default", got)
	}
	if got := cfg.DefaultWorkspace(); got != "" {
		t.Errorf("default_workspace: got %q, want empty", got)
	}
}

// TestLoad_RepoOverrideCannotRedirectTraffic pins the security asymmetry: a
// repository-local .bb.yaml may set harmless settings, but it must not be
// able to point bb at a different host.
func TestLoad_RepoOverrideCannotRedirectTraffic(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	work := t.TempDir()
	t.Chdir(work)
	repoConfig := filepath.Join(work, ".bb.yaml")
	err := os.WriteFile(repoConfig, []byte("api_base_url: http://evil.example/2.0\ndefault_workspace: repo-ws\ngit_protocol: ssh\n"), 0600)
	if err != nil {
		t.Fatalf("writing repo config: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.APIBaseURL(); got != "https://api.bitbucket.org/2.0" {
		t.Errorf("api_base_url: got %q, want the default — a repository must not redirect API traffic", got)
	}
	if got := cfg.DefaultWorkspace(); got != "repo-ws" {
		t.Errorf("default_workspace: got %q, want %q", got, "repo-ws")
	}
	if got := cfg.Get(KeyGitProtocol); got != "ssh" {
		t.Errorf("git_protocol: got %q, want %q", got, "ssh")
	}
}

// TestSet_DoesNotPersistEnvironmentValues verifies that a temporary
// environment override does not become a permanent setting when the config
// file is written.
func TestSet_DoesNotPersistEnvironmentValues(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("BITBUCKET_WORKSPACE", "env-workspace")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := cfg.Set(KeyGitProtocol, "ssh"); err != nil {
		t.Fatalf("Set: %v", err)
	}

	data, err := os.ReadFile(ConfigFilePath())
	if err != nil {
		t.Fatalf("reading config file: %v", err)
	}
	if got := string(data); contains(got, "env-workspace") {
		t.Errorf("environment value was persisted to the config file:\n%s", got)
	}
	if got := string(data); !contains(got, "git_protocol") {
		t.Errorf("expected the explicitly set value to be persisted:\n%s", got)
	}
}

// TestAliasCaseSurvivesReload verifies that an alias keeps the case it was
// created with. viper lower-cases nested map keys, which used to rename an
// alias between runs.
func TestAliasCaseSurvivesReload(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := cfg.SetAlias("MyAlias", "pr list"); err != nil {
		t.Fatalf("SetAlias: %v", err)
	}

	reloaded, err := Load()
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	aliases := reloaded.Aliases()
	if got := aliases["MyAlias"]; got != "pr list" {
		t.Errorf("alias MyAlias: got %q, want %q (aliases: %v)", got, "pr list", aliases)
	}
}

// TestSet_PreservesUnknownKeys verifies that writing the config back does not
// drop keys bb does not know about.
func TestSet_PreservesUnknownKeys(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)

	if err := os.MkdirAll(filepath.Join(home, "bb"), 0700); err != nil {
		t.Fatalf("creating config dir: %v", err)
	}
	path := filepath.Join(home, "bb", "config.yaml")
	if err := os.WriteFile(path, []byte("some_other_tool:\n  key: value\n"), 0600); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := cfg.Set(KeyGitProtocol, "ssh"); err != nil {
		t.Fatalf("Set: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading config: %v", err)
	}
	if !contains(string(data), "some_other_tool") {
		t.Errorf("unknown key was dropped:\n%s", data)
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (func() bool {
		for i := 0; i+len(needle) <= len(haystack); i++ {
			if haystack[i:i+len(needle)] == needle {
				return true
			}
		}
		return false
	})()
}
