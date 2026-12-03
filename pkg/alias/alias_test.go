package alias_test

import (
	"testing"

	"github.com/chandrasekar-r/bitbucket-cli/pkg/alias"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/config"
)

func TestValidateExpansion(t *testing.T) {
	if err := alias.ValidateExpansion("pr list"); err != nil {
		t.Fatalf("expected valid expansion: %v", err)
	}
	if err := alias.ValidateExpansion("unknown list"); err == nil {
		t.Fatal("expected error for unknown command")
	}
}

// TestValidateExpansion_AliasCommand guards against the "alias" command being
// missing from the allowlist — without it an alias could not expand to
// another alias command.
func TestValidateExpansion_AliasCommand(t *testing.T) {
	if err := alias.ValidateExpansion("alias list"); err != nil {
		t.Fatalf("expected 'alias' to be a valid expansion target: %v", err)
	}
}

func TestIsKnownCommand(t *testing.T) {
	for _, name := range []string{"pr", "repo", "alias", "ext"} {
		if !alias.IsKnownCommand(name) {
			t.Errorf("expected %q to be a known command", name)
		}
	}
	for _, name := range []string{"prs", "", "notacommand"} {
		if alias.IsKnownCommand(name) {
			t.Errorf("expected %q not to be a known command", name)
		}
	}
}

func TestExpandWithAliases(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := cfg.SetAlias("pv", "pr view"); err != nil {
		t.Fatalf("SetAlias: %v", err)
	}
	got := alias.Expand([]string{"pv", "42"}, cfg)
	want := []string{"pr", "view", "42"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}