package cmd

import "testing"

func TestMergeInitConfig(t *testing.T) {
	values := map[string]string{
		"COMPANY_ID": "acme", "DEFAULT_WORKSPACE_ID": "ws-acme", "COMPANIES": "acme",
		"OAUTH_ACCESS_TOKEN": "tok", "AUTH_TOKEN": "old",
	}
	oauth := mergeInitConfig(values, "u", "cid", "secret", "other")
	if !oauth {
		t.Fatal("expected OAuth session to be reported")
	}
	if _, ok := values["DEFAULT_WORKSPACE_ID"]; ok {
		t.Fatal("default workspace must be cleared when company changes")
	}
	if values["COMPANY_ID"] != "other" || values["AUTH_TOKEN"] != "secret" || values["CLIENT_ID"] != "cid" ||
		values["OAUTH_ACCESS_TOKEN"] != "tok" || values["COMPANIES"] != "acme" {
		t.Fatalf("unexpected merge: %v", values)
	}

	values = map[string]string{"COMPANY_ID": "acme", "DEFAULT_WORKSPACE_ID": "ws"}
	if mergeInitConfig(values, "u", "c", "s", "acme") {
		t.Fatal("no OAuth session expected")
	}
	if values["DEFAULT_WORKSPACE_ID"] != "ws" {
		t.Fatal("default workspace must survive same-company re-init")
	}
}
