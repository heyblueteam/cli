package cmd

import (
	"os"
	"testing"

	"github.com/heyblueteam/cli/common"
	"github.com/spf13/cobra"
)

func TestApplyDefaultWorkspaceSkipsOtherCompany(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DEFAULT_WORKSPACE_ID", "")
	os.Unsetenv("DEFAULT_WORKSPACE_ID")
	if err := common.WriteConfigFile(map[string]string{"COMPANY_ID": "acme", "DEFAULT_WORKSPACE_ID": "ws1"}); err != nil {
		t.Fatal(err)
	}
	run := func(company string) string {
		c := &cobra.Command{Use: "x"}
		c.Flags().String("workspace", "", "")
		c.Flags().String("company", "", "")
		if company != "" {
			_ = c.Flags().Set("company", company)
		}
		os.Unsetenv("DEFAULT_WORKSPACE_ID")
		applyDefaultWorkspace(c)
		v, _ := c.Flags().GetString("workspace")
		return v
	}
	if got := run(""); got != "ws1" {
		t.Fatalf("no override: want ws1, got %q", got)
	}
	if got := run("acme"); got != "ws1" {
		t.Fatalf("same company: want ws1, got %q", got)
	}
	if got := run("other"); got != "" {
		t.Fatalf("other company: want empty, got %q", got)
	}
}
