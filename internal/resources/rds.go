package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// DescribeRDSInstance fetches and prints details for an RDS DB instance.
func DescribeRDSInstance(ctx context.Context, executor *awscli.Executor, profile, region, identifier string) error {
	if identifier == "" {
		return fmt.Errorf("db instance identifier cannot be empty")
	}

	output, err := executor.Execute(ctx, profile, region, "rds", "describe-db-instances", map[string]interface{}{
		"db-instance-identifier": identifier,
	})
	if err != nil {
		return fmt.Errorf("describe-db-instances failed for %s: %w", identifier, err)
	}

	var pretty json.RawMessage
	if err := json.Unmarshal(output, &pretty); err != nil {
		return fmt.Errorf("failed to parse describe-db-instances output: %w", err)
	}

	var formatted []byte
	formatted, err = json.MarshalIndent(pretty, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to format describe output: %w", err)
	}

	if _, err := os.Stdout.Write(formatted); err != nil {
		return fmt.Errorf("failed to write describe output: %w", err)
	}
	fmt.Fprintln(os.Stdout)
	return nil
}

// PrintRDSConnectCommand prints a sample connection string for the instance.
func PrintRDSConnectCommand(item ResourceItem) {
	host := item.Extra["endpoint"]
	port := item.Extra["port"]
	dbName := item.Extra["dbName"]
	if host == "" || host == "-" {
		fmt.Println("Instance does not expose an endpoint yet.")
		return
	}

	if port == "" || port == "-" {
		port = "5432"
	}
	if dbName == "" || dbName == "-" {
		dbName = "<database>"
	}

	fmt.Println("Use the following template to connect:")
	fmt.Printf("psql \"host=%s port=%s dbname=%s user=<user> password=<password> sslmode=require\"\n", host, port, dbName)
	fmt.Println("\nFor IAM auth:")
	fmt.Printf("aws rds generate-db-auth-token --hostname %s --port %s --region <region> --username <user>\n", host, port)
}

// FetchRDSLogFiles retrieves log file metadata for the given DB instance.
func FetchRDSLogFiles(ctx context.Context, executor *awscli.Executor, profile, region, identifier string) ([]ResourceItem, error) {
	output, err := executor.Execute(ctx, profile, region, "rds", "describe-db-log-files", map[string]interface{}{
		"db-instance-identifier": identifier,
	})
	if err != nil {
		return nil, fmt.Errorf("describe-db-log-files failed: %w", err)
	}

	var resp describeDBLogFilesResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse describe-db-log-files output: %w", err)
	}

	items := make([]ResourceItem, 0, len(resp.DescribeDBLogFiles))
	for _, logFile := range resp.DescribeDBLogFiles {
		sizeMB := fmt.Sprintf("%.2f", float64(logFile.Size)/(1024*1024))
		lastWritten := time.UnixMilli(logFile.LastWritten).Local().Format(time.RFC3339)
		items = append(items, ResourceItem{
			ID:   logFile.LogFileName,
			Name: logFile.LogFileName,
			Type: "rds.log",
			Extra: map[string]string{
				"sizeMB":      sizeMB,
				"lastWritten": lastWritten,
			},
		})
	}

	return items, nil
}

// StreamRDSLogFile streams the selected log file to stdout.
func StreamRDSLogFile(ctx context.Context, executor *awscli.Executor, profile, region, identifier, logFileName string) error {
	if logFileName == "" {
		return fmt.Errorf("log file name cannot be empty")
	}

	fmt.Printf("Streaming log file %s...\n", logFileName)
	args := []string{}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args,
		"rds", "download-db-log-file-portion",
		"--db-instance-identifier", identifier,
		"--log-file-name", logFileName,
		"--starting-token", "0",
		"--output", "text",
	)
	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

type describeDBLogFilesResponse struct {
	DescribeDBLogFiles []struct {
		LogFileName string `json:"LogFileName"`
		LastWritten int64  `json:"LastWritten"`
		Size        int64  `json:"Size"`
	} `json:"DescribeDBLogFiles"`
	Marker string `json:"Marker"`
}
