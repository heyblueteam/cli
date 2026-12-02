package forms

import (
	"fmt"

	"github.com/heyblueteam/cli/common"

	"github.com/spf13/cobra"
)

var copyCmd = &cobra.Command{
	Use:   "copy",
	Short: "Duplicate a form",
	Example: `  blue forms copy --form <id>
  blue forms copy --form <id> --workspace <id>`,
	RunE: runCopy,
}

var (
	copyForm      string
	copyWorkspace string
	copySimple    bool
	copyTitle     string
)

func init() {
	copyCmd.Flags().StringVarP(&copyForm, "form", "f", "", "Form ID to copy (required)")
	copyCmd.Flags().StringVarP(&copyWorkspace, "workspace", "w", "", "Workspace ID or slug (required)")
	copyCmd.Flags().StringVar(&copyTitle, "title", "", "Title for the copied form")
	copyCmd.Flags().BoolVarP(&copySimple, "simple", "s", false, "Simple output format")
}

func runCopy(cmd *cobra.Command, args []string) error {
	if copyForm == "" {
		return fmt.Errorf("form ID is required. Use --form flag")
	}
	if copyWorkspace == "" {
		return fmt.Errorf("workspace is required. Use --workspace flag")
	}

	config, err := common.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}
	client := common.NewClient(config)
	client.SetProject(copyWorkspace)

	mutation := `
		mutation CopyForm($input: CopyFormInput!) {
			copyForm(input: $input) {
				...FormDetailFields
			}
		}
	` + formDetailFragment

	projectID, err := client.ResolveProjectID(copyWorkspace)
	if err != nil {
		return err
	}
	variables := map[string]interface{}{
		"input": copyInput(copyForm, projectID, copyTitle),
	}

	var resp struct {
		CopyForm FormDetail `json:"copyForm"`
	}
	if err := client.ExecuteQueryWithResult(mutation, variables, &resp); err != nil {
		return fmt.Errorf("copyForm failed: %w", err)
	}
	printFormDetail(&resp.CopyForm, copySimple)
	return nil
}

func copyInput(formID, projectID, title string) map[string]interface{} {
	input := map[string]interface{}{"formId": formID, "projectId": projectID}
	if title != "" {
		input["title"] = title
	}
	return input
}
