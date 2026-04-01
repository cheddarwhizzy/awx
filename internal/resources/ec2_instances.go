package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// EC2InstancesProvider implements ResourceProvider for EC2 instances.
type EC2InstancesProvider struct {
	executor  *awscli.Executor
	profile   string
	region    string
	formatter ColumnFormatter
}

// NewEC2InstancesProvider creates a new provider for EC2 instances.
func NewEC2InstancesProvider(executor *awscli.Executor, profile, region string) *EC2InstancesProvider {
	return &EC2InstancesProvider{
		executor:  executor,
		profile:   profile,
		region:    region,
		formatter: NewEC2InstanceFormatter(),
	}
}

// Service returns the AWS service name.
func (p *EC2InstancesProvider) Service() string {
	return "ec2"
}

// ResourceKind returns a short label for the resource type.
func (p *EC2InstancesProvider) ResourceKind() string {
	return "instance"
}

// Formatter returns the column formatter for EC2 instances.
func (p *EC2InstancesProvider) Formatter() ColumnFormatter {
	return p.formatter
}

// List retrieves running EC2 instances and converts them to ResourceItems.
func (p *EC2InstancesProvider) List(ctx context.Context) ([]ResourceItem, error) {
	output, err := p.executor.Execute(ctx, p.profile, p.region, "ec2", "describe-instances", map[string]interface{}{})
	if err != nil {
		return nil, fmt.Errorf("describe-instances failed: %w", err)
	}

	var resp describeInstancesResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse describe-instances output: %w", err)
	}

	var items []ResourceItem
	for _, reservation := range resp.Reservations {
		for _, instance := range reservation.Instances {
			if !strings.EqualFold(instance.State.Name, "running") {
				continue
			}

			name := instance.InstanceID
			env := ""

			extra := map[string]string{
				"state":     instance.State.Name,
				"privateIp": instance.PrivateIPAddress,
				"env":       "",
			}

			for _, tag := range instance.Tags {
				switch {
				case strings.EqualFold(tag.Key, "Name"):
					name = tag.Value
				case strings.EqualFold(tag.Key, "Environment"), strings.EqualFold(tag.Key, "Env"):
					env = tag.Value
				}
			}
			extra["env"] = env

			items = append(items, ResourceItem{
				ID:    instance.InstanceID,
				Name:  name,
				Type:  "ec2.instance",
				Arn:   "",
				Extra: extra,
			})
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Name == items[j].Name {
			return items[i].ID < items[j].ID
		}
		return items[i].Name < items[j].Name
	})

	return items, nil
}

type describeInstancesResponse struct {
	Reservations []struct {
		Instances []struct {
			InstanceID       string `json:"InstanceId"`
			PrivateIPAddress string `json:"PrivateIpAddress"`
			State            struct {
				Name string `json:"Name"`
			} `json:"State"`
			Tags []struct {
				Key   string `json:"Key"`
				Value string `json:"Value"`
			} `json:"Tags"`
		} `json:"Instances"`
	} `json:"Reservations"`
}
