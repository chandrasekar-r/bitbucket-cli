package project

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestProjectCreate_PrivateFalse verifies that an explicit --private=false
// creates a public project. The flag value alone cannot express that — only
// whether the flag was passed can.
func TestProjectCreate_PrivateFalse(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{
			name: "no flag defaults to private",
			args: []string{"--key", "PROJ", "--name", "My Project"},
			want: true,
		},
		{
			name: "explicit --private=false is public",
			args: []string{"--key", "PROJ", "--name", "My Project", "--private=false"},
			want: false,
		},
		{
			name: "explicit --public is public",
			args: []string{"--key", "PROJ", "--name", "My Project", "--public"},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body map[string]interface{}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Errorf("decoding body: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				if err := json.NewEncoder(w).Encode(sampleProject()); err != nil {
					t.Errorf("encoding project: %v", err)
				}
			}))
			defer srv.Close()

			f, _ := makeFactory(t, srv)
			cmd := newCmdCreate(f)
			cmd.SilenceUsage = true
			cmd.SetArgs(tc.args)

			if err := cmd.Execute(); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			got, ok := body["is_private"].(bool)
			if !ok {
				t.Fatalf("is_private missing from request body: %v", body)
			}
			if got != tc.want {
				t.Errorf("is_private: got %v, want %v (body: %v)", got, tc.want, body)
			}
		})
	}
}

// TestProjectUpdate_CanClearDescription verifies that an explicitly empty
// description is sent, so a description can be cleared.
func TestProjectUpdate_CanClearDescription(t *testing.T) {
	var body map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("decoding body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(sampleProject()); err != nil {
			t.Errorf("encoding project: %v", err)
		}
	}))
	defer srv.Close()

	f, _ := makeFactory(t, srv)
	cmd := newCmdUpdate(f)
	cmd.SilenceUsage = true
	cmd.SetArgs([]string{"PROJ", "--description", ""})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	desc, ok := body["description"]
	if !ok {
		t.Fatalf("description missing from request body: %v", body)
	}
	if s, _ := desc.(string); s != "" {
		t.Errorf("description: got %q, want it cleared", s)
	}
}
