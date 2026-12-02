package open

import (
	"testing"

	"github.com/heyblueteam/cli/common"
)

func TestOrgPathRequiresCompany(t *testing.T) {
	client := common.NewClient(&common.Config{})
	if got, err := orgPath(client, "dashboards/abc"); err == nil {
		t.Fatalf("expected error, got %q", got)
	}
}
