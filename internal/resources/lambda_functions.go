package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// LambdaFunctionsProvider lists AWS Lambda functions.
type LambdaFunctionsProvider struct {
	executor  *awscli.Executor
	profile   string
	region    string
	formatter ColumnFormatter
}

// NewLambdaFunctionsProvider creates a provider for Lambda functions.
func NewLambdaFunctionsProvider(executor *awscli.Executor, profile, region string) *LambdaFunctionsProvider {
	return &LambdaFunctionsProvider{
		executor:  executor,
		profile:   profile,
		region:    region,
		formatter: NewLambdaFunctionFormatter(),
	}
}

// Service returns the AWS service identifier.
func (p *LambdaFunctionsProvider) Service() string {
	return "lambda"
}

// ResourceKind describes the resource type.
func (p *LambdaFunctionsProvider) ResourceKind() string {
	return "function"
}

// Formatter returns the column formatter for Lambda functions.
func (p *LambdaFunctionsProvider) Formatter() ColumnFormatter {
	return p.formatter
}

// List returns Lambda functions for the configured region.
func (p *LambdaFunctionsProvider) List(ctx context.Context) ([]ResourceItem, error) {
	output, err := p.executor.Execute(ctx, p.profile, p.region, "lambda", "list-functions", map[string]interface{}{})
	if err != nil {
		return nil, fmt.Errorf("list-functions failed: %w", err)
	}

	var resp listFunctionsResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse list-functions output: %w", err)
	}

	items := make([]ResourceItem, 0, len(resp.Functions))
	for _, fn := range resp.Functions {
		codeSizeMB := "-"
		if fn.CodeSize > 0 {
			codeSizeMB = fmt.Sprintf("%.2f", float64(fn.CodeSize)/(1024*1024))
		}

		items = append(items, ResourceItem{
			ID:   fn.FunctionName,
			Name: fn.FunctionName,
			Type: "lambda.function",
			Arn:  fn.FunctionArn,
			Extra: map[string]string{
				"runtime":      fn.Runtime,
				"lastModified": fn.LastModified,
				"codeSizeMB":   codeSizeMB,
				"handler":      fn.Handler,
				"version":      fn.Version,
				"timeout":      strconv.Itoa(fn.Timeout),
			},
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})

	return items, nil
}

type listFunctionsResponse struct {
	Functions []struct {
		FunctionName string `json:"FunctionName"`
		FunctionArn  string `json:"FunctionArn"`
		Runtime      string `json:"Runtime"`
		Handler      string `json:"Handler"`
		CodeSize     int64  `json:"CodeSize"`
		Description  string `json:"Description"`
		Timeout      int    `json:"Timeout"`
		LastModified string `json:"LastModified"`
		Version      string `json:"Version"`
	} `json:"Functions"`
	NextMarker string `json:"NextMarker"`
}
