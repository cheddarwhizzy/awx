package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// DescribeS3Bucket prints metadata for a bucket.
func DescribeS3Bucket(ctx context.Context, executor *awscli.Executor, profile, region, bucket string) error {
	if bucket == "" {
		return fmt.Errorf("bucket name cannot be empty")
	}

	info := make(map[string]interface{})

	if output, err := executor.Execute(ctx, profile, region, "s3api", "get-bucket-location", map[string]interface{}{
		"bucket": bucket,
	}); err == nil {
		var body map[string]interface{}
		_ = json.Unmarshal(output, &body)
		info["location"] = body
	} else {
		info["location_error"] = err.Error()
	}

	if output, err := executor.Execute(ctx, profile, region, "s3api", "get-bucket-versioning", map[string]interface{}{
		"bucket": bucket,
	}); err == nil {
		var body map[string]interface{}
		_ = json.Unmarshal(output, &body)
		info["versioning"] = body
	} else {
		info["versioning_error"] = err.Error()
	}

	if output, err := executor.Execute(ctx, profile, region, "s3api", "get-bucket-encryption", map[string]interface{}{
		"bucket": bucket,
	}); err == nil {
		var body map[string]interface{}
		_ = json.Unmarshal(output, &body)
		info["encryption"] = body
	} else {
		info["encryption_error"] = err.Error()
	}

	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to format bucket details: %w", err)
	}

	fmt.Println(string(data))
	return nil
}

// ListS3Objects lists objects in a bucket.
func ListS3Objects(ctx context.Context, executor *awscli.Executor, profile, region, bucket string) ([]ResourceItem, error) {
	if bucket == "" {
		return nil, fmt.Errorf("bucket name cannot be empty")
	}

	output, err := executor.Execute(ctx, profile, region, "s3api", "list-objects-v2", map[string]interface{}{
		"bucket": bucket,
	})
	if err != nil {
		return nil, fmt.Errorf("list-objects-v2 failed: %w", err)
	}

	var resp listObjectsResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse list-objects response: %w", err)
	}

	items := make([]ResourceItem, 0, len(resp.Contents))
	for _, obj := range resp.Contents {
		sizeMB := fmt.Sprintf("%.2f", float64(obj.Size)/(1024*1024))
		last := obj.LastModified
		if last != "" {
			if t, err := time.Parse(time.RFC3339, last); err == nil {
				last = t.Format(time.RFC3339)
			}
		}
		items = append(items, ResourceItem{
			ID:    obj.Key,
			Name:  obj.Key,
			Type:  "s3.object",
			Extra: map[string]string{"sizeMB": sizeMB, "lastModified": last},
		})
	}

	return items, nil
}

// PrintS3SyncCommand prints a sample aws s3 sync command.
func PrintS3SyncCommand(bucket string) {
	if bucket == "" {
		fmt.Println("Bucket name cannot be empty.")
		return
	}
	fmt.Printf("aws s3 sync s3://%s ./local-folder\n", bucket)
	fmt.Printf("aws s3 sync ./local-folder s3://%s\n", bucket)
}

// PrintS3ObjectPath prints the selected object's S3 URI.
func PrintS3ObjectPath(bucket, key string) {
	fmt.Printf("s3://%s/%s\n", bucket, key)
}

type listObjectsResponse struct {
	Contents []struct {
		Key          string `json:"Key"`
		LastModified string `json:"LastModified"`
		ETag         string `json:"ETag"`
		Size         int64  `json:"Size"`
		StorageClass string `json:"StorageClass"`
	} `json:"Contents"`
	Name string `json:"Name"`
}
