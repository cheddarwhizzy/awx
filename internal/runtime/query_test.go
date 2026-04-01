package runtime

import (
	"testing"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

func TestNewQueryBuilder(t *testing.T) {
	builder := NewQueryBuilder()
	if builder == nil {
		t.Fatal("NewQueryBuilder() returned nil")
	}
}

func TestQueryBuilder_BuildArgs(t *testing.T) {
	builder := NewQueryBuilder()

	tests := []struct {
		name      string
		service   string
		operation string
		params    map[string]interface{}
		wantErr   bool
	}{
		{
			name:      "empty service",
			service:   "",
			operation: "test",
			params:    map[string]interface{}{},
			wantErr:   true,
		},
		{
			name:      "empty operation",
			service:   "ec2",
			operation: "",
			params:    map[string]interface{}{},
			wantErr:   true,
		},
		{
			name:      "valid basic args",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{},
			wantErr:   false,
		},
		{
			name:      "with string parameters",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"instanceIds": "i-1234567890abcdef0"},
			wantErr:   false,
		},
		{
			name:      "with integer parameters",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"maxResults": 10},
			wantErr:   false,
		},
		{
			name:      "with boolean parameters",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"dryRun": true},
			wantErr:   false,
		},
		{
			name:      "with list parameters",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"instanceIds": []string{"i-123", "i-456"}},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args, err := builder.BuildArgs(tt.service, tt.operation, tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("BuildArgs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && args == nil {
				t.Error("Expected args to be non-nil")
			}
		})
	}
}

func TestQueryBuilder_DefaultColumnsFromOutputShape(t *testing.T) {
	builder := NewQueryBuilder()

	tests := []struct {
		name  string
		shape *models.Shape
		want  []string
	}{
		{
			name:  "nil shape",
			shape: nil,
			want:  []string{"Name", "Id", "Status"},
		},
		{
			name: "list shape with structure member",
			shape: &models.Shape{
				Type: "list",
				Member: &models.Shape{
					Type: "structure",
					Members: map[string]*models.Shape{
						"InstanceId": {Type: "string"},
						"State":      {Type: "string"},
						"Type":       {Type: "string"},
					},
				},
			},
			want: []string{"InstanceId", "State", "Type"},
		},
		{
			name: "structure with array member",
			shape: &models.Shape{
				Type: "structure",
				Members: map[string]*models.Shape{
					"Instances": {
						Type: "list",
						Member: &models.Shape{
							Type: "structure",
							Members: map[string]*models.Shape{
								"InstanceId": {Type: "string"},
								"State":      {Type: "string"},
							},
						},
					},
				},
			},
			want: []string{"InstanceId", "State"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := builder.DefaultColumnsFromOutputShape(tt.shape)
			if len(got) == 0 {
				t.Error("Expected columns to be non-empty")
			}
		})
	}
}

func TestQueryBuilder_JMESPathForColumns(t *testing.T) {
	builder := NewQueryBuilder()

	tests := []struct {
		name      string
		arrayPath string
		columns   []string
		want      string
	}{
		{
			name:      "empty array path",
			arrayPath: "",
			columns:   []string{"InstanceId", "State"},
			want:      "[InstanceId, State]",
		},
		{
			name:      "with array path",
			arrayPath: "Reservations[].Instances[]",
			columns:   []string{"InstanceId", "State"},
			want:      "Reservations[].Instances[] | [InstanceId, State]",
		},
		{
			name:      "empty columns",
			arrayPath: "[]",
			columns:   []string{},
			want:      "[]",
		},
		{
			name:      "single column",
			arrayPath: "[]",
			columns:   []string{"Name"},
			want:      "[Name]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := builder.JMESPathForColumns(tt.arrayPath, tt.columns)
			if got != tt.want {
				t.Errorf("JMESPathForColumns() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQueryBuilder_DetectArrayPath(t *testing.T) {
	builder := NewQueryBuilder()

	tests := []struct {
		name  string
		shape *models.Shape
		want  string
	}{
		{
			name:  "nil shape",
			shape: nil,
			want:  "[]",
		},
		{
			name: "list shape",
			shape: &models.Shape{
				Type: "list",
			},
			want: "[]",
		},
		{
			name: "structure with array member",
			shape: &models.Shape{
				Type: "structure",
				Members: map[string]*models.Shape{
					"Instances": {Type: "list"},
				},
			},
			want: "Instances[]",
		},
		{
			name: "structure with nested array",
			shape: &models.Shape{
				Type: "structure",
				Members: map[string]*models.Shape{
					"Reservations": {
						Type: "structure",
						Members: map[string]*models.Shape{
							"Instances": {Type: "list"},
						},
					},
				},
			},
			want: "Reservations.Instances[]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := builder.DetectArrayPath(tt.shape)
			if got != tt.want {
				t.Errorf("DetectArrayPath() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQueryBuilder_ValidateParameters(t *testing.T) {
	builder := NewQueryBuilder()

	tests := []struct {
		name      string
		operation *models.Operation
		params    map[string]interface{}
		wantErr   bool
	}{
		{
			name:      "nil operation",
			operation: nil,
			params:    map[string]interface{}{},
			wantErr:   true,
		},
		{
			name: "missing required parameter",
			operation: &models.Operation{
				Name: "test",
				Input: &models.Shape{
					Type:     "structure",
					Required: []string{"requiredField"},
				},
			},
			params:  map[string]interface{}{},
			wantErr: true,
		},
		{
			name: "all required parameters present",
			operation: &models.Operation{
				Name: "test",
				Input: &models.Shape{
					Type:     "structure",
					Required: []string{"requiredField"},
				},
			},
			params: map[string]interface{}{
				"requiredField": "value",
			},
			wantErr: false,
		},
		{
			name: "no input shape",
			operation: &models.Operation{
				Name:  "test",
				Input: nil,
			},
			params:  map[string]interface{}{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := builder.ValidateParameters(tt.operation, tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateParameters() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestQueryBuilder_ConvertParameter(t *testing.T) {
	builder := NewQueryBuilder()

	tests := []struct {
		name    string
		value   interface{}
		shape   *models.Shape
		want    interface{}
		wantErr bool
	}{
		{
			name:    "nil shape",
			value:   "test",
			shape:   nil,
			want:    "test",
			wantErr: false,
		},
		{
			name:    "string type",
			value:   "test",
			shape:   &models.Shape{Type: "string"},
			want:    "test",
			wantErr: false,
		},
		{
			name:    "integer type from string",
			value:   "123",
			shape:   &models.Shape{Type: "integer"},
			want:    123,
			wantErr: false,
		},
		{
			name:    "boolean type from string",
			value:   "true",
			shape:   &models.Shape{Type: "boolean"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "list type from string",
			value:   "a,b,c",
			shape:   &models.Shape{Type: "list"},
			want:    []string{"a", "b", "c"},
			wantErr: false,
		},
		{
			name:    "invalid integer",
			value:   "not-a-number",
			shape:   &models.Shape{Type: "integer"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid boolean",
			value:   "not-a-bool",
			shape:   &models.Shape{Type: "boolean"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "enum validation",
			value:   "invalid",
			shape:   &models.Shape{Type: "string", Enum: []string{"valid1", "valid2"}},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "valid enum",
			value:   "valid1",
			shape:   &models.Shape{Type: "string", Enum: []string{"valid1", "valid2"}},
			want:    "valid1",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := builder.ConvertParameter(tt.value, tt.shape)
			if (err != nil) != tt.wantErr {
				t.Errorf("ConvertParameter() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				// Handle slice comparison for list types
				if wantSlice, ok := tt.want.([]string); ok {
					if gotSlice, ok := got.([]string); ok {
						if len(gotSlice) != len(wantSlice) {
							t.Errorf("ConvertParameter() slice length = %d, want %d", len(gotSlice), len(wantSlice))
						} else {
							for i, v := range gotSlice {
								if v != wantSlice[i] {
									t.Errorf("ConvertParameter() slice[%d] = %v, want %v", i, v, wantSlice[i])
								}
							}
						}
					} else {
						t.Errorf("ConvertParameter() = %v, want %v", got, tt.want)
					}
				} else if got != tt.want {
					t.Errorf("ConvertParameter() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestQueryBuilder_GetHardcodedFallbacks(t *testing.T) {
	builder := NewQueryBuilder()

	tests := []struct {
		name      string
		service   string
		operation string
		wantCols  []string
		wantPath  string
	}{
		{
			name:      "EC2 describe-instances",
			service:   "ec2",
			operation: "describe-instances",
			wantCols:  []string{"InstanceId", "InstanceType", "State", "LaunchTime", "PublicIpAddress", "PrivateIpAddress"},
			wantPath:  "Reservations[].Instances[]",
		},
		{
			name:      "SSM describe-parameters",
			service:   "ssm",
			operation: "describe-parameters",
			wantCols:  []string{"Name", "Type", "Value", "LastModifiedDate", "Version"},
			wantPath:  "Parameters[]",
		},
		{
			name:      "Lambda list-functions",
			service:   "lambda",
			operation: "list-functions",
			wantCols:  []string{"FunctionName", "Runtime", "LastModified", "State", "CodeSize"},
			wantPath:  "Functions[]",
		},
		{
			name:      "unknown service",
			service:   "unknown",
			operation: "unknown",
			wantCols:  []string{"Name", "Id", "Status", "Created"},
			wantPath:  "[]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cols, path := builder.GetHardcodedFallbacks(tt.service, tt.operation)
			if len(cols) == 0 {
				t.Error("Expected columns to be non-empty")
			}
			if path == "" {
				t.Error("Expected path to be non-empty")
			}
		})
	}
}

func TestQueryBuilder_convertToCLIFormat(t *testing.T) {
	builder := NewQueryBuilder()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"camelCase", "instanceId", "instance-id"},
		{"PascalCase", "InstanceId", "instance-id"},
		{"already-kebab", "instance-id", "instance-id"},
		{"multipleCaps", "instanceIdList", "instance-id-list"},
		{"single word", "id", "id"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := builder.convertToCLIFormat(tt.input)
			if got != tt.want {
				t.Errorf("convertToCLIFormat() = %v, want %v", got, tt.want)
			}
		})
	}
}
