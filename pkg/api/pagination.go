package api

import (
	"encoding/json"
	"fmt"
)

// Page represents a single Bitbucket paginated response envelope.
// Bitbucket uses offset-based pagination with a max of 100 items per page.
//
// All list endpoints return this shape:
//
//	{"pagelen":10, "page":1, "size":47, "next":"...", "values":[...]}
type Page struct {
	Pagelen int             `json:"pagelen"`
	Page    int             `json:"page"`
	Size    int             `json:"size"`
	Next    string          `json:"next"`
	Values  json.RawMessage `json:"values"`
}

// PaginateAll fetches all pages from startURL, appending each page's values
// into a single JSON array. Stops after collecting limit items (0 = no limit).
//
// The returned []byte is a valid JSON array, e.g. [{"slug":"repo1"}, ...].
func PaginateAll(client *Client, startURL string, limit int) ([]json.RawMessage, error) {
	var all []json.RawMessage
	err := paginate(client, startURL, func(items []json.RawMessage) bool {
		for _, item := range items {
			all = append(all, item)
			if limit > 0 && len(all) >= limit {
				return true
			}
		}
		return false
	})
	if err != nil {
		return nil, err
	}
	return all, nil
}

// paginate walks the pages of a paginated collection and calls fn with each
// page's values. Iteration stops when fn returns true.
//
// A `next` link that points back at an already-visited page is refused: the
// API's page cursor is not a reliable counter, so a repeated link means the
// collection is looping and the result set would grow without bound.
func paginate(client *Client, startURL string, fn func(items []json.RawMessage) bool) error {
	url := startURL
	visited := map[string]bool{}

	for url != "" {
		if visited[url] {
			return fmt.Errorf("pagination loop detected at %q", url)
		}
		visited[url] = true

		// Strip base URL prefix if the `next` field returns an absolute URL
		path := stripBase(client.baseURL, url)

		var page Page
		if err := client.Get(path, &page); err != nil {
			return fmt.Errorf("fetching page: %w", err)
		}

		var items []json.RawMessage
		if err := json.Unmarshal(page.Values, &items); err != nil {
			return fmt.Errorf("parsing page values: %w", err)
		}

		if fn(items) {
			return nil
		}

		url = page.Next
	}
	return nil
}

// stripBase removes the baseURL prefix from an absolute URL returned by the
// Bitbucket API's `next` field, leaving a path-only string for Client.Get.
func stripBase(baseURL, url string) string {
	if len(url) > len(baseURL) && url[:len(baseURL)] == baseURL {
		return url[len(baseURL):]
	}
	return url
}
