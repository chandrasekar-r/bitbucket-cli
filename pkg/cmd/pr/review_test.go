package pr

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chandrasekar-r/bitbucket-cli/pkg/cmdutil"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/iostreams"
)

// TestReview_RequestChangesKeepsApprovalWhenBodyMissing verifies that the
// approval is only removed once the review comment is ready — otherwise a
// missing --body silently destroys the approval without posting anything.
func TestReview_RequestChangesKeepsApprovalWhenBodyMissing(t *testing.T) {
	changeToBitbucketRepo(t)

	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/pullrequests/5"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":          5,
				"title":       "Test PR",
				"state":       "OPEN",
				"author":      map[string]string{"nickname": "alice"},
				"source":      map[string]interface{}{"branch": map[string]string{"name": "feature"}},
				"destination": map[string]interface{}{"branch": map[string]string{"name": "main"}},
			})
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()

	ios, _, _, _ := iostreams.Test()
	f := &cmdutil.Factory{
		IOStreams:  ios,
		HttpClient: func() (*http.Client, error) { return &http.Client{}, nil },
		BaseURL:    srv.URL + "/2.0",
		Workspace:  func() (string, error) { return "testws", nil },
	}

	cmd := newCmdReview(f)
	cmd.SetArgs([]string{"5", "--request-changes"})
	// Non-interactive: without a body the command must fail.
	ios.SetNoTTY(true)

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected an error when --body is missing")
	}
	if !strings.Contains(err.Error(), "--body is required") {
		t.Errorf("unexpected error: %v", err)
	}

	for _, req := range requests {
		if strings.Contains(req, "/approve") {
			t.Errorf("approval was removed even though no review was posted: %v", requests)
		}
	}
}
