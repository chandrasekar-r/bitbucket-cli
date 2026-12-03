package auth

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestUpdateTokens_KeepsRefreshToken verifies that a refresh response
// without a refresh token does not destroy the stored one — losing it ends
// the session permanently.
func TestUpdateTokens_KeepsRefreshToken(t *testing.T) {
	dir := t.TempDir()
	store := NewTokenStoreAt(filepath.Join(dir, "tokens.json"))

	acc := &Account{
		Username:     "testuser",
		AccessToken:  "access-1",
		RefreshToken: "refresh-1",
		AuthType:     AuthTypeOAuth,
	}
	if err := store.SetAccount(acc); err != nil {
		t.Fatalf("SetAccount: %v", err)
	}

	// A refresh response that omits the refresh token.
	if err := store.UpdateTokens("testuser", "access-2", "", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("UpdateTokens: %v", err)
	}

	got, err := store.GetAccount("testuser")
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if got.AccessToken != "access-2" {
		t.Errorf("access token: got %q, want %q", got.AccessToken, "access-2")
	}
	if got.RefreshToken != "refresh-1" {
		t.Errorf("refresh token: got %q, want it preserved as %q", got.RefreshToken, "refresh-1")
	}

	// A refresh response that rotates the refresh token replaces it.
	if err := store.UpdateTokens("testuser", "access-3", "refresh-2", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("UpdateTokens: %v", err)
	}
	got, err = store.GetAccount("testuser")
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if got.RefreshToken != "refresh-2" {
		t.Errorf("refresh token: got %q, want %q", got.RefreshToken, "refresh-2")
	}
}

// TestRemoveAccount_ClearsActiveAccount verifies that logging out of the
// active account leaves no account active, instead of silently activating a
// random remaining one.
func TestRemoveAccount_ClearsActiveAccount(t *testing.T) {
	dir := t.TempDir()
	store := NewTokenStoreAt(filepath.Join(dir, "tokens.json"))

	for _, name := range []string{"alice", "bob", "carol"} {
		if err := store.SetAccount(&Account{Username: name, AccessToken: "t-" + name, AuthType: AuthTypeToken}); err != nil {
			t.Fatalf("SetAccount(%s): %v", name, err)
		}
	}

	// "carol" is the active account (SetAccount activates each account).
	if err := store.RemoveAccount("carol"); err != nil {
		t.Fatalf("RemoveAccount: %v", err)
	}

	tf, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if tf.ActiveAccount != "" {
		t.Errorf("active account: got %q, want it cleared", tf.ActiveAccount)
	}
	if _, ok := tf.Accounts["carol"]; ok {
		t.Error("carol was not removed")
	}
	if len(tf.Accounts) != 2 {
		t.Errorf("account count: got %d, want 2", len(tf.Accounts))
	}
}

// TestGetActive_LegacyStore verifies that a store written before the account
// handle was read from the API — where the account is filed under an empty
// name — still resolves to that account.
func TestGetActive_LegacyStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tokens.json")
	// A legacy store: one account filed under the empty name.
	legacy := `{"accounts":{"":{"access_token":"t","auth_type":"oauth"}},"active_account":""}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatalf("writing legacy store: %v", err)
	}

	store := NewTokenStoreAt(path)
	acc, err := store.GetActive()
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if acc == nil {
		t.Fatal("expected the legacy account to resolve, got nil")
	}
	if acc.AccessToken != "t" {
		t.Errorf("access token: got %q, want %q", acc.AccessToken, "t")
	}
}

// TestGetActive_LegacyStoreAmbiguous verifies that a legacy store with more
// than one account does not guess which one was active.
func TestGetActive_LegacyStoreAmbiguous(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tokens.json")
	legacy := `{"accounts":{"":{"access_token":"a"},"other":{"access_token":"b"}},"active_account":""}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatalf("writing legacy store: %v", err)
	}

	store := NewTokenStoreAt(path)
	acc, err := store.GetActive()
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if acc != nil {
		t.Errorf("expected no active account for an ambiguous legacy store, got %+v", acc)
	}
}

// TestCorruptStoreCanBeRepaired verifies that a truncated token file does not
// lock the user out of `bb auth login` forever.
func TestCorruptStoreCanBeRepaired(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tokens.json")
	if err := os.WriteFile(path, []byte(`{"accounts": {"alice":`), 0600); err != nil {
		t.Fatalf("writing corrupt file: %v", err)
	}

	store := NewTokenStoreAt(path)

	// Reading still reports the problem.
	if _, err := store.GetActive(); err == nil {
		t.Error("expected an error reading a corrupt store")
	}

	// Writing repairs the file.
	if err := store.SetAccount(&Account{Username: "alice", AccessToken: "t", AuthType: AuthTypeToken}); err != nil {
		t.Fatalf("SetAccount on a corrupt store: %v", err)
	}
	got, err := store.GetActive()
	if err != nil {
		t.Fatalf("GetActive after repair: %v", err)
	}
	if got == nil || got.Username != "alice" {
		t.Errorf("expected alice to be the active account, got %+v", got)
	}
}

// TestRenameAccount verifies that an account stored under an empty name can
// be re-filed under its real handle.
func TestRenameAccount(t *testing.T) {
	dir := t.TempDir()
	store := NewTokenStoreAt(filepath.Join(dir, "tokens.json"))

	if err := store.SetAccount(&Account{Username: "", AccessToken: "t", AuthType: AuthTypeToken}); err != nil {
		t.Fatalf("SetAccount: %v", err)
	}

	acc, err := store.GetActive()
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if err := store.EnsureUsername(acc, func() (string, error) { return "jane", nil }); err != nil {
		t.Fatalf("EnsureUsername: %v", err)
	}
	if acc.Username != "jane" {
		t.Errorf("username: got %q, want %q", acc.Username, "jane")
	}

	tf, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, ok := tf.Accounts["jane"]; !ok {
		t.Errorf("expected the account to be filed under %q, got %v", "jane", tf.Accounts)
	}
	if tf.ActiveAccount != "jane" {
		t.Errorf("active account: got %q, want %q", tf.ActiveAccount, "jane")
	}
}

// TestGetActive_AfterLogout verifies that logging out of the active account
// really ends the session: the remaining account must not be picked up as
// active.
func TestGetActive_AfterLogout(t *testing.T) {
	dir := t.TempDir()
	store := NewTokenStoreAt(filepath.Join(dir, "tokens.json"))

	if err := store.SetAccount(&Account{Username: "alice", AccessToken: "a", AuthType: AuthTypeToken}); err != nil {
		t.Fatalf("SetAccount: %v", err)
	}
	if err := store.SetAccount(&Account{Username: "bob", AccessToken: "b", AuthType: AuthTypeToken}); err != nil {
		t.Fatalf("SetAccount: %v", err)
	}

	// "bob" is active; log out of it.
	if err := store.RemoveAccount("bob"); err != nil {
		t.Fatalf("RemoveAccount: %v", err)
	}

	acc, err := store.GetActive()
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if acc != nil {
		t.Errorf("expected no active account after logout, got %+v", acc)
	}
}
