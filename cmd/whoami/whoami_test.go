package whoami

import (
	"strings"
	"testing"
)

func TestBuildQueryWithoutCompany(t *testing.T) {
	q, vars := buildQuery("")
	if strings.Contains(q, "company(") || vars != nil {
		t.Fatalf("company must be omitted: %s %v", q, vars)
	}
	q, vars = buildQuery("acme")
	if !strings.Contains(q, "company(id: $companyId)") || vars["companyId"] != "acme" {
		t.Fatalf("company missing: %s %v", q, vars)
	}
}
