// Package models provides unit tests for AWS service model data structures.
package models

import (
	"encoding/json"
	"testing"
)

func TestOperation_IsReadOnlyOperation(t *testing.T) {
	tests := []struct {
		name     string
		op       *Operation
		expected bool
	}{
		{
			name:     "nil operation",
			op:       nil,
			expected: false,
		},
		{
			name: "list operation",
			op: &Operation{
				Name: "ListInstances",
			},
			expected: true,
		},
		{
			name: "describe operation",
			op: &Operation{
				Name: "DescribeInstances",
			},
			expected: true,
		},
		{
			name: "get operation",
			op: &Operation{
				Name: "GetParameter",
			},
			expected: true,
		},
		{
			name: "create operation",
			op: &Operation{
				Name: "CreateInstance",
			},
			expected: false,
		},
		{
			name: "delete operation",
			op: &Operation{
				Name: "DeleteInstance",
			},
			expected: false,
		},
		{
			name: "update operation",
			op: &Operation{
				Name: "UpdateInstance",
			},
			expected: false,
		},
		{
			name: "case insensitive list",
			op: &Operation{
				Name: "listinstances",
			},
			expected: true,
		},
		{
			name: "case insensitive describe",
			op: &Operation{
				Name: "DESCRIBEINSTANCES",
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.op.IsReadOnlyOperation()
			if result != tt.expected {
				t.Errorf("IsReadOnlyOperation() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOperation_GetInputShape(t *testing.T) {
	tests := []struct {
		name     string
		op       *Operation
		expected *Shape
	}{
		{
			name:     "nil operation",
			op:       nil,
			expected: nil,
		},
		{
			name: "operation with input shape",
			op: &Operation{
				Name: "DescribeInstances",
				Input: &Shape{
					Type: "structure",
				},
			},
			expected: &Shape{
				Type: "structure",
			},
		},
		{
			name: "operation without input shape",
			op: &Operation{
				Name:  "ListInstances",
				Input: nil,
			},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.op.GetInputShape()
			if (result == nil) != (tt.expected == nil) {
				t.Errorf("GetInputShape() = %v, want %v", result, tt.expected)
			}
			if result != nil && tt.expected != nil && result.Type != tt.expected.Type {
				t.Errorf("GetInputShape().Type = %v, want %v", result.Type, tt.expected.Type)
			}
		})
	}
}

func TestOperation_GetOutputShape(t *testing.T) {
	tests := []struct {
		name     string
		op       *Operation
		expected *Shape
	}{
		{
			name:     "nil operation",
			op:       nil,
			expected: nil,
		},
		{
			name: "operation with output shape",
			op: &Operation{
				Name: "DescribeInstances",
				Output: &Shape{
					Type: "structure",
				},
			},
			expected: &Shape{
				Type: "structure",
			},
		},
		{
			name: "operation without output shape",
			op: &Operation{
				Name:   "ListInstances",
				Output: nil,
			},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.op.GetOutputShape()
			if (result == nil) != (tt.expected == nil) {
				t.Errorf("GetOutputShape() = %v, want %v", result, tt.expected)
			}
			if result != nil && tt.expected != nil && result.Type != tt.expected.Type {
				t.Errorf("GetOutputShape().Type = %v, want %v", result.Type, tt.expected.Type)
			}
		})
	}
}

func TestShape_GetRequiredFields(t *testing.T) {
	tests := []struct {
		name     string
		shape    *Shape
		expected []string
	}{
		{
			name:     "nil shape",
			shape:    nil,
			expected: nil,
		},
		{
			name: "shape with required fields",
			shape: &Shape{
				Type:     "structure",
				Required: []string{"InstanceId", "Region"},
			},
			expected: []string{"InstanceId", "Region"},
		},
		{
			name: "shape without required fields",
			shape: &Shape{
				Type:     "structure",
				Required: nil,
			},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.shape.GetRequiredFields()
			if len(result) != len(tt.expected) {
				t.Errorf("GetRequiredFields() length = %v, want %v", len(result), len(tt.expected))
			}
			for i, field := range result {
				if field != tt.expected[i] {
					t.Errorf("GetRequiredFields()[%d] = %v, want %v", i, field, tt.expected[i])
				}
			}
		})
	}
}

func TestShape_IsRequired(t *testing.T) {
	tests := []struct {
		name      string
		shape     *Shape
		fieldName string
		expected  bool
	}{
		{
			name:      "nil shape",
			shape:     nil,
			fieldName: "InstanceId",
			expected:  false,
		},
		{
			name: "required field",
			shape: &Shape{
				Type:     "structure",
				Required: []string{"InstanceId", "Region"},
			},
			fieldName: "InstanceId",
			expected:  true,
		},
		{
			name: "not required field",
			shape: &Shape{
				Type:     "structure",
				Required: []string{"InstanceId", "Region"},
			},
			fieldName: "OptionalField",
			expected:  false,
		},
		{
			name: "empty required list",
			shape: &Shape{
				Type:     "structure",
				Required: []string{},
			},
			fieldName: "AnyField",
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.shape.IsRequired(tt.fieldName)
			if result != tt.expected {
				t.Errorf("IsRequired(%s) = %v, want %v", tt.fieldName, result, tt.expected)
			}
		})
	}
}

func TestShape_GetMemberShape(t *testing.T) {
	tests := []struct {
		name       string
		shape      *Shape
		memberName string
		expected   *Shape
	}{
		{
			name:       "nil shape",
			shape:      nil,
			memberName: "InstanceId",
			expected:   nil,
		},
		{
			name: "shape with members",
			shape: &Shape{
				Type: "structure",
				Members: map[string]*Shape{
					"InstanceId": {
						Type: "string",
					},
					"Region": {
						Type: "string",
					},
				},
			},
			memberName: "InstanceId",
			expected: &Shape{
				Type: "string",
			},
		},
		{
			name: "shape without members",
			shape: &Shape{
				Type:    "structure",
				Members: nil,
			},
			memberName: "InstanceId",
			expected:   nil,
		},
		{
			name: "member not found",
			shape: &Shape{
				Type: "structure",
				Members: map[string]*Shape{
					"Region": {
						Type: "string",
					},
				},
			},
			memberName: "InstanceId",
			expected:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.shape.GetMemberShape(tt.memberName)
			if (result == nil) != (tt.expected == nil) {
				t.Errorf("GetMemberShape(%s) = %v, want %v", tt.memberName, result, tt.expected)
			}
			if result != nil && tt.expected != nil && result.Type != tt.expected.Type {
				t.Errorf("GetMemberShape(%s).Type = %v, want %v", tt.memberName, result.Type, tt.expected.Type)
			}
		})
	}
}

func TestServiceModel_Validate(t *testing.T) {
	tests := []struct {
		name    string
		model   *ServiceModel
		wantErr bool
	}{
		{
			name:    "nil model",
			model:   nil,
			wantErr: true,
		},
		{
			name: "valid model",
			model: &ServiceModel{
				ServiceName: "ec2",
				Operations:  map[string]*Operation{},
			},
			wantErr: false,
		},
		{
			name: "missing service name",
			model: &ServiceModel{
				ServiceName: "",
				Operations:  map[string]*Operation{},
			},
			wantErr: true,
		},
		{
			name: "missing operations",
			model: &ServiceModel{
				ServiceName: "ec2",
				Operations:  nil,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.model.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestServiceModel_FindListableOperations(t *testing.T) {
	tests := []struct {
		name     string
		model    *ServiceModel
		expected int
	}{
		{
			name:     "nil model",
			model:    nil,
			expected: 0,
		},
		{
			name: "model with mixed operations",
			model: &ServiceModel{
				ServiceName: "ec2",
				Operations: map[string]*Operation{
					"DescribeInstances": {
						Name: "DescribeInstances",
					},
					"ListInstances": {
						Name: "ListInstances",
					},
					"CreateInstance": {
						Name: "CreateInstance",
					},
					"DeleteInstance": {
						Name: "DeleteInstance",
					},
				},
			},
			expected: 2,
		},
		{
			name: "model with no operations",
			model: &ServiceModel{
				ServiceName: "ec2",
				Operations:  map[string]*Operation{},
			},
			expected: 0,
		},
		{
			name: "model with nil operations",
			model: &ServiceModel{
				ServiceName: "ec2",
				Operations:  nil,
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.model.FindListableOperations()
			if len(result) != tt.expected {
				t.Errorf("FindListableOperations() length = %v, want %v", len(result), tt.expected)
			}
		})
	}
}

func TestServiceModel_GetOperation(t *testing.T) {
	tests := []struct {
		name     string
		model    *ServiceModel
		opName   string
		expected *Operation
	}{
		{
			name:     "nil model",
			model:    nil,
			opName:   "DescribeInstances",
			expected: nil,
		},
		{
			name: "operation exists",
			model: &ServiceModel{
				ServiceName: "ec2",
				Operations: map[string]*Operation{
					"DescribeInstances": {
						Name: "DescribeInstances",
					},
				},
			},
			opName: "DescribeInstances",
			expected: &Operation{
				Name: "DescribeInstances",
			},
		},
		{
			name: "operation not found",
			model: &ServiceModel{
				ServiceName: "ec2",
				Operations: map[string]*Operation{
					"DescribeInstances": {
						Name: "DescribeInstances",
					},
				},
			},
			opName:   "ListInstances",
			expected: nil,
		},
		{
			name: "nil operations",
			model: &ServiceModel{
				ServiceName: "ec2",
				Operations:  nil,
			},
			opName:   "DescribeInstances",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.model.GetOperation(tt.opName)
			if (result == nil) != (tt.expected == nil) {
				t.Errorf("GetOperation(%s) = %v, want %v", tt.opName, result, tt.expected)
			}
			if result != nil && tt.expected != nil && result.Name != tt.expected.Name {
				t.Errorf("GetOperation(%s).Name = %v, want %v", tt.opName, result.Name, tt.expected.Name)
			}
		})
	}
}

func TestServiceModel_GetShape(t *testing.T) {
	tests := []struct {
		name      string
		model     *ServiceModel
		shapeName string
		expected  *Shape
	}{
		{
			name:      "nil model",
			model:     nil,
			shapeName: "Instance",
			expected:  nil,
		},
		{
			name: "shape exists",
			model: &ServiceModel{
				ServiceName: "ec2",
				Shapes: map[string]*Shape{
					"Instance": {
						Type: "structure",
					},
				},
			},
			shapeName: "Instance",
			expected: &Shape{
				Type: "structure",
			},
		},
		{
			name: "shape not found",
			model: &ServiceModel{
				ServiceName: "ec2",
				Shapes: map[string]*Shape{
					"Instance": {
						Type: "structure",
					},
				},
			},
			shapeName: "Vpc",
			expected:  nil,
		},
		{
			name: "nil shapes",
			model: &ServiceModel{
				ServiceName: "ec2",
				Shapes:      nil,
			},
			shapeName: "Instance",
			expected:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.model.GetShape(tt.shapeName)
			if (result == nil) != (tt.expected == nil) {
				t.Errorf("GetShape(%s) = %v, want %v", tt.shapeName, result, tt.expected)
			}
			if result != nil && tt.expected != nil && result.Type != tt.expected.Type {
				t.Errorf("GetShape(%s).Type = %v, want %v", tt.shapeName, result.Type, tt.expected.Type)
			}
		})
	}
}

func TestServiceModel_GetPaginator(t *testing.T) {
	tests := []struct {
		name     string
		model    *ServiceModel
		opName   string
		expected *Paginator
	}{
		{
			name:     "nil model",
			model:    nil,
			opName:   "DescribeInstances",
			expected: nil,
		},
		{
			name: "paginator exists",
			model: &ServiceModel{
				ServiceName: "ec2",
				Paginators: map[string]*Paginator{
					"DescribeInstances": {
						InputToken:  []string{"NextToken"},
						OutputToken: []string{"NextToken"},
						ResultKey:   "Reservations",
					},
				},
			},
			opName: "DescribeInstances",
			expected: &Paginator{
				InputToken:  []string{"NextToken"},
				OutputToken: []string{"NextToken"},
				ResultKey:   "Reservations",
			},
		},
		{
			name: "paginator not found",
			model: &ServiceModel{
				ServiceName: "ec2",
				Paginators: map[string]*Paginator{
					"DescribeInstances": {
						InputToken:  []string{"NextToken"},
						OutputToken: []string{"NextToken"},
						ResultKey:   "Reservations",
					},
				},
			},
			opName:   "ListInstances",
			expected: nil,
		},
		{
			name: "nil paginators",
			model: &ServiceModel{
				ServiceName: "ec2",
				Paginators:  nil,
			},
			opName:   "DescribeInstances",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.model.GetPaginator(tt.opName)
			if (result == nil) != (tt.expected == nil) {
				t.Errorf("GetPaginator(%s) = %v, want %v", tt.opName, result, tt.expected)
			}
			if result != nil && tt.expected != nil {
				if len(result.InputToken) != len(tt.expected.InputToken) {
					t.Errorf("GetPaginator(%s).InputToken length = %v, want %v", tt.opName, len(result.InputToken), len(tt.expected.InputToken))
				}
				if len(result.OutputToken) != len(tt.expected.OutputToken) {
					t.Errorf("GetPaginator(%s).OutputToken length = %v, want %v", tt.opName, len(result.OutputToken), len(tt.expected.OutputToken))
				}
				if result.ResultKey != tt.expected.ResultKey {
					t.Errorf("GetPaginator(%s).ResultKey = %v, want %v", tt.opName, result.ResultKey, tt.expected.ResultKey)
				}
			}
		})
	}
}

func TestServiceModel_JSONSerialization(t *testing.T) {
	model := &ServiceModel{
		ServiceName: "ec2",
		Operations: map[string]*Operation{
			"DescribeInstances": {
				Name: "DescribeInstances",
				Input: &Shape{
					Type: "structure",
					Members: map[string]*Shape{
						"InstanceIds": {
							Type: "list",
							Member: &Shape{
								Type: "string",
							},
						},
					},
				},
				Output: &Shape{
					Type: "structure",
					Members: map[string]*Shape{
						"Reservations": {
							Type: "list",
							Member: &Shape{
								Type: "structure",
							},
						},
					},
				},
			},
		},
		Shapes: map[string]*Shape{
			"Instance": {
				Type: "structure",
				Members: map[string]*Shape{
					"InstanceId": {
						Type: "string",
					},
					"State": {
						Type: "string",
					},
				},
			},
		},
		Paginators: map[string]*Paginator{
			"DescribeInstances": {
				InputToken:  []string{"NextToken"},
				OutputToken: []string{"NextToken"},
				ResultKey:   "Reservations",
			},
		},
		Metadata: map[string]interface{}{
			"apiVersion": "2016-11-15",
			"protocol":   "ec2",
		},
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(model)
	if err != nil {
		t.Fatalf("Failed to marshal model to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledModel ServiceModel
	err = json.Unmarshal(jsonData, &unmarshaledModel)
	if err != nil {
		t.Fatalf("Failed to unmarshal model from JSON: %v", err)
	}

	// Verify the unmarshaled model is valid
	if err := unmarshaledModel.Validate(); err != nil {
		t.Fatalf("Unmarshaled model is invalid: %v", err)
	}

	// Verify key fields
	if unmarshaledModel.ServiceName != model.ServiceName {
		t.Errorf("ServiceName = %v, want %v", unmarshaledModel.ServiceName, model.ServiceName)
	}

	if len(unmarshaledModel.Operations) != len(model.Operations) {
		t.Errorf("Operations count = %v, want %v", len(unmarshaledModel.Operations), len(model.Operations))
	}

	if len(unmarshaledModel.Shapes) != len(model.Shapes) {
		t.Errorf("Shapes count = %v, want %v", len(unmarshaledModel.Shapes), len(model.Shapes))
	}

	if len(unmarshaledModel.Paginators) != len(model.Paginators) {
		t.Errorf("Paginators count = %v, want %v", len(unmarshaledModel.Paginators), len(model.Paginators))
	}
}

func TestPaginator_JSONSerialization(t *testing.T) {
	paginator := &Paginator{
		InputToken:  []string{"NextToken"},
		OutputToken: []string{"NextToken"},
		LimitKey:    "MaxResults",
		ResultKey:   "Reservations",
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(paginator)
	if err != nil {
		t.Fatalf("Failed to marshal paginator to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledPaginator Paginator
	err = json.Unmarshal(jsonData, &unmarshaledPaginator)
	if err != nil {
		t.Fatalf("Failed to unmarshal paginator from JSON: %v", err)
	}

	// Verify fields
	if len(unmarshaledPaginator.InputToken) != len(paginator.InputToken) {
		t.Errorf("InputToken length = %v, want %v", len(unmarshaledPaginator.InputToken), len(paginator.InputToken))
	}

	if len(unmarshaledPaginator.OutputToken) != len(paginator.OutputToken) {
		t.Errorf("OutputToken length = %v, want %v", len(unmarshaledPaginator.OutputToken), len(paginator.OutputToken))
	}

	if unmarshaledPaginator.LimitKey != paginator.LimitKey {
		t.Errorf("LimitKey = %v, want %v", unmarshaledPaginator.LimitKey, paginator.LimitKey)
	}

	if unmarshaledPaginator.ResultKey != paginator.ResultKey {
		t.Errorf("ResultKey = %v, want %v", unmarshaledPaginator.ResultKey, paginator.ResultKey)
	}
}
