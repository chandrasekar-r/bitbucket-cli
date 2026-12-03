package api

import "strings"

// escapeFilterValue escapes a value for use inside a quoted Bitbucket filter
// expression.
//
// The filter grammar (the `q` query parameter) uses double-quoted string
// literals. A double quote inside a value would otherwise terminate the
// literal early — Bitbucket then rejects the whole query, or, with a crafted
// value, silently evaluates an extra filter term and returns the wrong
// records.
func escapeFilterValue(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, `"`, `\"`)
}
