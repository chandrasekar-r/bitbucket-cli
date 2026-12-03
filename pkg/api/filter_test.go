package api_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/chandrasekar-r/bitbucket-cli/pkg/api"
)

// TestPaginateAll_LoopGuard verifies that a `next` link pointing back at an
// already-visited page stops the walk instead of looping forever.
func TestPaginateAll_LoopGuard(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always point at the same next page.
		encodeJSON(t, w, map[string]interface{}{
			"values": []map[string]string{{"slug": "repo1"}},
			"next":   "https://api.bitbucket.org/2.0/repositories/ws?page=2",
			"page":   1,
		})
	}))

	_, err := api.PaginateAll(client, "/repositories/ws", 0)
	if err == nil {
		t.Fatal("expected an error for a looping next link, got nil")
	}
}

// TestGetPRDiff_ErrorStatus verifies that a failed diff request is reported
// as an error instead of returning the JSON error envelope as the diff.
func TestGetPRDiff_ErrorStatus(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		encodeJSON(t, w, map[string]interface{}{
			"type":  "error",
			"error": map[string]string{"message": "Not Found"},
		})
	}))

	_, err := client.GetPRDiff("ws", "repo", 999)
	if err == nil {
		t.Fatal("expected an error for a 404 diff, got nil")
	}
	var httpErr *api.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an *HTTPError, got %T: %v", err, err)
	}
	if httpErr.StatusCode != http.StatusNotFound {
		t.Errorf("status: got %d, want %d", httpErr.StatusCode, http.StatusNotFound)
	}
}

// TestAccountDecoding verifies that the account handle is read from
// "nickname" — Bitbucket's account object has no "username" field.
func TestAccountDecoding(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "nickname", raw: `{"nickname":"jane","display_name":"Jane D"}`, want: "jane"},
		{name: "legacy username", raw: `{"username":"jane"}`, want: "jane"},
		{name: "display name fallback", raw: `{"display_name":"Jane D"}`, want: "Jane D"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var a api.Account
			if err := json.Unmarshal([]byte(tc.raw), &a); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if a.Username != tc.want {
				t.Errorf("username: got %q, want %q", a.Username, tc.want)
			}
		})
	}
}

// TestUserDecodingKeepsLinks verifies that decoding a user resource also
// fills the links field.
func TestUserDecodingKeepsLinks(t *testing.T) {
	raw := `{"nickname":"jane","display_name":"Jane D","uuid":"{abc}","links":{"avatar":{"href":"https://avatar"}}}`
	var u api.User
	if err := json.Unmarshal([]byte(raw), &u); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if u.Username != "jane" {
		t.Errorf("username: got %q, want %q", u.Username, "jane")
	}
	if u.Links.Avatar.Href != "https://avatar" {
		t.Errorf("links were not decoded: %+v", u.Links)
	}
}
