package common

import (
	"strings"
	"testing"
)

func TestParseGraphQLResponse(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		retry   string
		body    string
		wantErr string // substring; "" means success
	}{
		{"ok", 200, "", `{"data":{"a":1}}`, ""},
		{"graphql error", 200, "", `{"errors":[{"message":"boom"}]}`, "GraphQL error: boom"},
		{"rate limited", 429, "", `{"error":"RATE_LIMITED","message":"Too many requests. Limit: 60 per minute.","retryAfter":2}`, "Too many requests. Limit: 60 per minute. Retry after 2s."},
		{"rate limited header wins", 429, "7", `{"error":"RATE_LIMITED","message":"slow down","retryAfter":2}`, "Retry after 7s."},
		{"json 502", 502, "", `{"error":"bad gateway"}`, "HTTP 502"},
		{"html 502", 502, "", `<html>Bad Gateway</html>`, "HTTP 502: <html>Bad Gateway</html>"},
		{"empty ok body object", 200, "", `{}`, "no data in response"},
		{"garbage 200", 200, "", `nope`, "error parsing response"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data, err := parseGraphQLResponse(c.status, c.retry, []byte(c.body))
			if c.wantErr == "" {
				if err != nil || data == nil {
					t.Fatalf("want data, got %v %v", data, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("want error containing %q, got %v", c.wantErr, err)
			}
		})
	}
}
