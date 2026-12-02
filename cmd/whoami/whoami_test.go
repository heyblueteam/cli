package whoami

import (
	"encoding/json"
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

func TestResultWithoutCompanyMarshalsNull(t *testing.T) {
	out, err := json.Marshal(whoamiResult{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"company":null`) {
		t.Fatalf("want company null, got %s", out)
	}
}
