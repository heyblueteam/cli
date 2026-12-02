package files

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/heyblueteam/cli/common"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

var downloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download files from a workspace",
	Long: `Download files from a Blue workspace and create a zip archive.

Interactive Mode (default):
  You will be prompted for:
  - AUTH_TOKEN: Your personal access token (labeled 'Secret' in Blue)
  - CLIENT_ID: Your client ID (labeled 'ID' in Blue)
  - COMPANY_ID: Your company ID
  - PROJECT_ID: The workspace ID or slug
  - FOLDER_ID: (optional) Specific folder ID, leave empty for root

Environment Mode (--use-env, non-interactive):
  Reads credentials from .env file in current directory.
  Requires PROJECT_ID in the environment (errors if missing, never prompts).
  FOLDER_ID is optional; unset means root.`,
	Example: `  blue files download
  PROJECT_ID=<id> blue files download --use-env
  PROJECT_ID=<id> FOLDER_ID="" blue files download --use-env --output "backup.zip" --parallel 10`,
	RunE: runDownload,
}

var (
	downloadUseEnv   bool
	downloadOutput   string
	downloadParallel int
)

func init() {
	downloadCmd.Flags().BoolVar(&downloadUseEnv, "use-env", false, "Use credentials from .env file instead of prompts")
	downloadCmd.Flags().StringVarP(&downloadOutput, "output", "o", "", "Output path for zip file (default: blue-files-TIMESTAMP.zip)")
	downloadCmd.Flags().IntVar(&downloadParallel, "parallel", 5, "Number of concurrent downloads (1-20)")
}

const filesQuery = `
query Files($filter: FileFilterInput, $sort: [FileSort!], $skip: Int, $take: Int) {
  files(filter: $filter, sort: $sort, skip: $skip, take: $take) {
    items {
      uid
      name
      extension
    }
    pageInfo {
      totalItems
      hasNextPage
    }
  }
}
`

func runDownload(cmd *cobra.Command, args []string) error {
	var config *common.Config
	var projectID string
	var folderID string
	var err error

	if downloadUseEnv {
		// Load from .env file
		config, err = common.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// --use-env is the non-interactive path: never fall back to a prompt.
		projectID = os.Getenv("PROJECT_ID")
		if projectID == "" {
			return fmt.Errorf("PROJECT_ID environment variable is required with --use-env")
		}

		// FOLDER_ID is optional; unset means root.
		folderID = os.Getenv("FOLDER_ID")
	} else {
		// Interactive mode - prompt for all values
		authToken, err := promptForInput("AUTH_TOKEN", false)
		if err != nil {
			return err
		}

		clientID, err := promptForInput("CLIENT_ID", false)
		if err != nil {
			return err
		}

		companyID, err := promptForInput("COMPANY_ID", false)
		if err != nil {
			return err
		}

		projectID, err = promptForInput("PROJECT_ID or slug", false)
		if err != nil {
			return err
		}

		folderID, err = promptForInput("FOLDER_ID (optional, press Enter to skip)", true)
		if err != nil {
			return err
		}

		config = &common.Config{
			APIUrl:    common.DefaultAPIUrl,
			AuthToken: authToken,
			ClientID:  clientID,
			CompanyID: companyID,
		}
	}

	// Create client and set project context
	client := common.NewClient(config)
	client.SetProject(projectID)

	common.PrintInfo(fmt.Sprintf("Fetching files from workspace: %s", projectID))
	if folderID != "" {
		common.PrintInfo(fmt.Sprintf("Folder: %s", folderID))
	} else {
		common.PrintInfo("Folder: root")
	}

	// Fetch files
	files, err := fetchFiles(client, config.CompanyID, projectID, folderID)
	if err != nil {
		return fmt.Errorf("failed to fetch files: %w", err)
	}

	if len(files) == 0 {
		common.PrintInfo("No files found")
		return nil
	}

	common.PrintSuccess(fmt.Sprintf("Found %d file(s)", len(files)))

	// Download files and create zip
	zipPath := downloadOutput
	if zipPath == "" {
		timestamp := time.Now().Format("20060102-150405")
		zipPath = fmt.Sprintf("blue-files-%s.zip", timestamp)
	}

	err = downloadAndZipFiles(client, files, zipPath, downloadParallel)
	if err != nil {
		return fmt.Errorf("failed to download files: %w", err)
	}

	common.PrintSuccess(fmt.Sprintf("Files downloaded and zipped to: %s", zipPath))
	return nil
}

// promptForInput prompts the user for input
func promptForInput(label string, allowEmpty bool) (string, error) {
	prompt := promptui.Prompt{
		Label: label,
		Validate: func(input string) error {
			if !allowEmpty && strings.TrimSpace(input) == "" {
				return fmt.Errorf("value cannot be empty")
			}
			return nil
		},
	}

	result, err := prompt.Run()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(result), nil
}

// fetchFiles fetches all files from the project/folder
func fetchFiles(client *common.Client, companyID, projectID, folderID string) ([]common.File, error) {
	variables := map[string]interface{}{
		"filter": map[string]interface{}{
			"companyIds": []string{companyID},
			"projectIds": []string{projectID},
			"folderId":   nil,
			"q":          "",
		},
		"sort": []string{"createdAt_DESC"},
		"take": 10000000,
	}

	// Set folder ID if provided
	if folderID != "" {
		variables["filter"].(map[string]interface{})["folderId"] = folderID
	}

	data, err := client.ExecuteQuery(filesQuery, variables)
	if err != nil {
		return nil, err
	}

	// Parse response
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("error marshaling data: %w", err)
	}

	var response common.FilesResponse
	if err := json.Unmarshal(jsonData, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return response.Files.Items, nil
}

// downloadAndZipFiles downloads all files and creates a zip archive
func downloadAndZipFiles(client *common.Client, files []common.File, zipPath string, parallel int) error {
	if parallel < 1 {
		parallel = 1
	}

	// Create zip file
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("error creating zip file: %w", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	type downloadJob struct {
		index int
		file  common.File
	}

	type downloadResult struct {
		index    int
		filename string
		data     []byte
		err      error
	}

	zipNames := uniqueZipNames(files)

	jobs := make(chan downloadJob, len(files))
	results := make(chan downloadResult, len(files))

	// Start worker goroutines
	var wg sync.WaitGroup
	for w := 0; w < parallel; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				common.PrintInfo(fmt.Sprintf("[%d/%d] Downloading: %s", job.index+1, len(files), job.file.Name))

				fileURL := fmt.Sprintf("https://api.blue.app/uploads/%s", job.file.UID)
				data, err := client.DownloadFile(fileURL)

				results <- downloadResult{
					index:    job.index,
					filename: zipNames[job.index],
					data:     data,
					err:      err,
				}
			}
		}()
	}

	// Send jobs
	for i, file := range files {
		jobs <- downloadJob{index: i, file: file}
	}
	close(jobs)

	// Wait for all downloads to complete in a separate goroutine
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results and add to zip
	var zipMutex sync.Mutex
	successCount := 0
	errorCount := 0

	for result := range results {
		if result.err != nil {
			common.PrintError(fmt.Sprintf("Failed to download %s: %v", result.filename, result.err))
			errorCount++
			continue
		}

		zipMutex.Lock()
		writer, err := zipWriter.Create(result.filename)
		if err != nil {
			zipMutex.Unlock()
			common.PrintError(fmt.Sprintf("Failed to add %s to zip: %v", result.filename, err))
			errorCount++
			continue
		}

		_, err = writer.Write(result.data)
		zipMutex.Unlock()

		if err != nil {
			common.PrintError(fmt.Sprintf("Failed to write %s to zip: %v", result.filename, err))
			errorCount++
			continue
		}

		common.PrintSuccess(fmt.Sprintf("Added to zip: %s (%d bytes)", result.filename, len(result.data)))
		successCount++
	}

	common.PrintInfo(fmt.Sprintf("Download complete: %d succeeded, %d failed", successCount, errorCount))

	if errorCount > 0 {
		return fmt.Errorf("%d of %d files failed to download", errorCount, successCount+errorCount)
	}

	return nil
}

// uniqueZipNames returns one sanitized zip entry name per file, in input order.
// Blue allows several files with the same name, so repeats get " (n)" before
// the extension instead of overwriting each other on extraction.
func uniqueZipNames(files []common.File) []string {
	names := make([]string, len(files))
	used := make(map[string]bool, len(files))
	for i, file := range files {
		filename := file.Name
		if file.Extension != "" && !strings.HasSuffix(strings.ToLower(filename), strings.ToLower(file.Extension)) {
			filename = fmt.Sprintf("%s.%s", filename, file.Extension)
		}
		name := sanitizeFilename(filename)
		if used[strings.ToLower(name)] {
			ext := filepath.Ext(name)
			base := strings.TrimSuffix(name, ext)
			for n := 1; ; n++ {
				candidate := fmt.Sprintf("%s (%d)%s", base, n, ext)
				if !used[strings.ToLower(candidate)] {
					name = candidate
					break
				}
			}
		}
		used[strings.ToLower(name)] = true
		names[i] = name
	}
	return names
}

// sanitizeFilename removes or replaces invalid characters from filename
func sanitizeFilename(filename string) string {
	invalid := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
	result := filename
	for _, char := range invalid {
		result = strings.ReplaceAll(result, char, "_")
	}
	return filepath.Clean(result)
}
