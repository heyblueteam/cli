package charts

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heyblueteam/cli/common"
)

func TestResolveCustomFieldListsWorkspaceFields(t *testing.T) {
	var queries []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		queries = append(queries, req.Query)
		w.Header().Set("Content-Type", "application/json")
		filter, _ := req.Variables["filter"].(map[string]interface{})
		if filter["projectId"] == "p1" {
			_, _ = w.Write([]byte(`{"data":{"customFields":{"items":[{"id":"other","name":"X","type":"TEXT_SINGLE"}],"pageInfo":{"hasNextPage":false}}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"customFields":{"items":[{"id":"f1","name":"Budget","type":"CURRENCY","referenceProject":{"id":"rp"}}],"pageInfo":{"hasNextPage":false}}}}`))
	}))
	defer server.Close()
	t.Setenv("API_URL", server.URL)
	t.Setenv("AUTH_TOKEN", "token")
	t.Setenv("CLIENT_ID", "client")
	t.Setenv("COMPANY_ID", "company")
	config, err := common.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	client := common.NewClient(config)
	field, err := resolveCustomField(client, []string{"p1", "p2"}, "f1")
	if err != nil {
		t.Fatal(err)
	}
	if field.Name != "Budget" || field.Type != "CURRENCY" || field.ReferenceProjectID != "rp" {
		t.Fatalf("unexpected field: %#v", field)
	}
	for _, q := range queries {
		if strings.Contains(q, "customField(id") {
			t.Fatalf("must not use Query.customField: %s", q)
		}
	}
	if _, err := resolveCustomField(client, []string{"p1"}, "missing"); err == nil {
		t.Fatal("expected not-found error")
	}
}
