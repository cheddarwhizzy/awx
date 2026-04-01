package resources

import (
	"fmt"
	"strings"
)

// SanitizeColumn normalizes content for TSV output.
func SanitizeColumn(value string) string {
	value = strings.ReplaceAll(value, "\t", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	if value == "" {
		return "-"
	}
	return value
}

// EC2InstanceFormatter renders EC2 instances in a fixed column layout.
type EC2InstanceFormatter struct{}

// NewEC2InstanceFormatter returns a formatter for EC2 instances.
func NewEC2InstanceFormatter() ColumnFormatter {
	return &EC2InstanceFormatter{}
}

// FormatHeader returns the header line used in fzf.
func (f *EC2InstanceFormatter) FormatHeader() string {
	return "INSTANCE_ID\tNAME\tSTATE\tPRIVATE_IP\tENV"
}

// FormatItem renders an EC2 instance as a TSV row.
func (f *EC2InstanceFormatter) FormatItem(item ResourceItem) string {
	state := SanitizeColumn(item.Extra["state"])
	privateIP := SanitizeColumn(item.Extra["privateIp"])
	env := SanitizeColumn(item.Extra["env"])
	return fmt.Sprintf("%s\t%s\t%s\t%s\t%s",
		SanitizeColumn(item.ID),
		SanitizeColumn(item.Name),
		state,
		privateIP,
		env,
	)
}

// ParseSelection extracts the instance ID from a formatted row.
func (f *EC2InstanceFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) == 0 || strings.TrimSpace(fields[0]) == "" {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	return strings.TrimSpace(fields[0]), nil
}

// RDSInstanceFormatter renders RDS instances in a tabular form.
type RDSInstanceFormatter struct{}

// NewRDSInstanceFormatter returns a formatter for RDS instances.
func NewRDSInstanceFormatter() ColumnFormatter {
	return &RDSInstanceFormatter{}
}

// FormatHeader returns the header string for RDS selections.
func (f *RDSInstanceFormatter) FormatHeader() string {
	return "DB_ID\tENGINE\tSTATUS\tENDPOINT\tPORT"
}

// FormatItem renders an RDS instance as TSV.
func (f *RDSInstanceFormatter) FormatItem(item ResourceItem) string {
	engine := SanitizeColumn(item.Extra["engine"])
	status := SanitizeColumn(item.Extra["status"])
	endpoint := SanitizeColumn(item.Extra["endpoint"])
	port := SanitizeColumn(item.Extra["port"])

	return fmt.Sprintf("%s\t%s\t%s\t%s\t%s",
		SanitizeColumn(item.ID),
		engine,
		status,
		endpoint,
		port,
	)
}

// ParseSelection extracts the DB identifier.
func (f *RDSInstanceFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) == 0 || strings.TrimSpace(fields[0]) == "" {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	return strings.TrimSpace(fields[0]), nil
}

// RDSLogFormatter renders RDS log files for selection.
type RDSLogFormatter struct{}

// NewRDSLogFormatter creates a formatter for RDS log files.
func NewRDSLogFormatter() ColumnFormatter {
	return &RDSLogFormatter{}
}

// FormatHeader returns the header string.
func (f *RDSLogFormatter) FormatHeader() string {
	return "LOG_FILE\tSIZE_MB\tLAST_WRITTEN"
}

// FormatItem renders a log file row.
func (f *RDSLogFormatter) FormatItem(item ResourceItem) string {
	size := SanitizeColumn(item.Extra["sizeMB"])
	last := SanitizeColumn(item.Extra["lastWritten"])
	return fmt.Sprintf("%s\t%s\t%s",
		SanitizeColumn(item.ID),
		size,
		last,
	)
}

// ParseSelection extracts the log file name.
func (f *RDSLogFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) == 0 || strings.TrimSpace(fields[0]) == "" {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	return strings.TrimSpace(fields[0]), nil
}

// LambdaFunctionFormatter renders Lambda functions into columns.
type LambdaFunctionFormatter struct{}

// NewLambdaFunctionFormatter returns a formatter for Lambda functions.
func NewLambdaFunctionFormatter() ColumnFormatter {
	return &LambdaFunctionFormatter{}
}

// FormatHeader returns the header string.
func (f *LambdaFunctionFormatter) FormatHeader() string {
	return "FUNCTION\tRUNTIME\tLAST_MODIFIED\tSIZE_MB"
}

// FormatItem renders Lambda function metadata.
func (f *LambdaFunctionFormatter) FormatItem(item ResourceItem) string {
	runtime := SanitizeColumn(item.Extra["runtime"])
	lastModified := SanitizeColumn(item.Extra["lastModified"])
	size := SanitizeColumn(item.Extra["codeSizeMB"])
	return fmt.Sprintf("%s\t%s\t%s\t%s",
		SanitizeColumn(item.ID),
		runtime,
		lastModified,
		size,
	)
}

// ParseSelection extracts the function name.
func (f *LambdaFunctionFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) == 0 || strings.TrimSpace(fields[0]) == "" {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	return strings.TrimSpace(fields[0]), nil
}

// S3BucketFormatter renders S3 buckets in tabular form.
type S3BucketFormatter struct{}

// NewS3BucketFormatter returns a formatter for S3 buckets.
func NewS3BucketFormatter() ColumnFormatter {
	return &S3BucketFormatter{}
}

// FormatHeader returns the header for buckets.
func (f *S3BucketFormatter) FormatHeader() string {
	return "BUCKET\tCREATED\tREGION"
}

// FormatItem renders bucket metadata.
func (f *S3BucketFormatter) FormatItem(item ResourceItem) string {
	created := SanitizeColumn(item.Extra["creationDate"])
	region := SanitizeColumn(item.Extra["region"])
	return fmt.Sprintf("%s\t%s\t%s",
		SanitizeColumn(item.ID),
		created,
		region,
	)
}

// ParseSelection extracts the bucket name.
func (f *S3BucketFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) == 0 || strings.TrimSpace(fields[0]) == "" {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	return strings.TrimSpace(fields[0]), nil
}

// S3ObjectFormatter renders S3 objects.
type S3ObjectFormatter struct{}

// NewS3ObjectFormatter returns a formatter for S3 objects.
func NewS3ObjectFormatter() ColumnFormatter {
	return &S3ObjectFormatter{}
}

// FormatHeader returns header string.
func (f *S3ObjectFormatter) FormatHeader() string {
	return "KEY\tSIZE_MB\tLAST_MODIFIED"
}

// FormatItem renders object row.
func (f *S3ObjectFormatter) FormatItem(item ResourceItem) string {
	size := SanitizeColumn(item.Extra["sizeMB"])
	last := SanitizeColumn(item.Extra["lastModified"])
	return fmt.Sprintf("%s\t%s\t%s",
		SanitizeColumn(item.ID),
		size,
		last,
	)
}

// ParseSelection extracts object key.
func (f *S3ObjectFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) == 0 || strings.TrimSpace(fields[0]) == "" {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	return strings.TrimSpace(fields[0]), nil
}

// ECSServiceFormatter renders ECS services.
type ECSServiceFormatter struct{}

// NewECSServiceFormatter returns a formatter for ECS services.
func NewECSServiceFormatter() ColumnFormatter {
	return &ECSServiceFormatter{}
}

// FormatHeader returns header string.
func (f *ECSServiceFormatter) FormatHeader() string {
	return "CLUSTER\tSERVICE\tSTATUS\tRUNNING\tDESIRED"
}

// FormatItem renders service row.
func (f *ECSServiceFormatter) FormatItem(item ResourceItem) string {
	cluster := SanitizeColumn(item.Extra["cluster"])
	status := SanitizeColumn(item.Extra["status"])
	running := SanitizeColumn(item.Extra["runningCount"])
	desired := SanitizeColumn(item.Extra["desiredCount"])
	return fmt.Sprintf("%s\t%s\t%s\t%s\t%s",
		cluster,
		SanitizeColumn(item.Name),
		status,
		running,
		desired,
	)
}

// ParseSelection extracts service identifier (cluster/service).
func (f *ECSServiceFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) < 2 {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	return strings.TrimSpace(fields[0]) + "/" + strings.TrimSpace(fields[1]), nil
}

// ECSTaskFormatter renders ECS tasks.
type ECSTaskFormatter struct{}

// NewECSTaskFormatter returns a formatter for ECS tasks.
func NewECSTaskFormatter() ColumnFormatter {
	return &ECSTaskFormatter{}
}

// FormatHeader returns header string.
func (f *ECSTaskFormatter) FormatHeader() string {
	return "CLUSTER\tTASK_ID\tSTATUS\tTASK_DEF\tSTARTED"
}

// FormatItem renders task row.
func (f *ECSTaskFormatter) FormatItem(item ResourceItem) string {
	cluster := SanitizeColumn(item.Extra["cluster"])
	status := SanitizeColumn(item.Extra["status"])
	taskDef := SanitizeColumn(item.Extra["taskDefinition"])
	started := SanitizeColumn(item.Extra["startedAt"])
	return fmt.Sprintf("%s\t%s\t%s\t%s\t%s",
		cluster,
		SanitizeColumn(item.Name),
		status,
		taskDef,
		started,
	)
}

// ParseSelection extracts task ID for matching.
// Note: This returns the task ID (short name), and the caller should match by item.Name
func (f *ECSTaskFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) < 2 {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	// Return task ID (second column) - caller will match by Name field
	return strings.TrimSpace(fields[1]), nil
}

// LogGroupFormatter renders CloudWatch log groups.
type LogGroupFormatter struct{}

// NewLogGroupFormatter returns a formatter for log groups.
func NewLogGroupFormatter() ColumnFormatter {
	return &LogGroupFormatter{}
}

// FormatHeader returns header string.
func (f *LogGroupFormatter) FormatHeader() string {
	return "LOG_GROUP_NAME\tCREATION_TIME\tSTORED_BYTES"
}

// FormatItem renders log group row.
func (f *LogGroupFormatter) FormatItem(item ResourceItem) string {
	creationTime := SanitizeColumn(item.Extra["creationTime"])
	storedBytes := SanitizeColumn(item.Extra["storedBytes"])
	return fmt.Sprintf("%s\t%s\t%s",
		SanitizeColumn(item.ID),
		creationTime,
		storedBytes,
	)
}

// ParseSelection extracts log group name.
func (f *LogGroupFormatter) ParseSelection(selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return "", fmt.Errorf("empty selection")
	}
	fields := strings.Split(selected, "\t")
	if len(fields) == 0 || strings.TrimSpace(fields[0]) == "" {
		return "", fmt.Errorf("unable to parse selection: %q", selected)
	}
	return strings.TrimSpace(fields[0]), nil
}
