// Package models provides data structures for AWS service models,
// operations, and shapes that are used throughout the application.
package models

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Error types for better error handling
type ModelLoadError struct {
	ServiceName string
	Operation   string
	Err         error
}

func (e *ModelLoadError) Error() string {
	if e.Operation != "" {
		return fmt.Sprintf("failed to load model for service %s, operation %s: %v", e.ServiceName, e.Operation, e.Err)
	}
	return fmt.Sprintf("failed to load model for service %s: %v", e.ServiceName, e.Err)
}

func (e *ModelLoadError) Unwrap() error {
	return e.Err
}

type ModelParseError struct {
	FilePath string
	Field    string
	Err      error
}

func (e *ModelParseError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("failed to parse model file %s, field %s: %v", e.FilePath, e.Field, e.Err)
	}
	return fmt.Sprintf("failed to parse model file %s: %v", e.FilePath, e.Err)
}

func (e *ModelParseError) Unwrap() error {
	return e.Err
}

type ModelNotFoundError struct {
	ServiceName string
	FilePath    string
}

func (e *ModelNotFoundError) Error() string {
	if e.FilePath != "" {
		return fmt.Sprintf("model file not found for service %s at %s", e.ServiceName, e.FilePath)
	}
	return fmt.Sprintf("model file not found for service %s", e.ServiceName)
}

type ModelValidationError struct {
	ServiceName string
	Field       string
	Value       interface{}
	Err         error
}

func (e *ModelValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation failed for service %s, field %s (value: %v): %v", e.ServiceName, e.Field, e.Value, e.Err)
	}
	return fmt.Sprintf("validation failed for service %s: %v", e.ServiceName, e.Err)
}

func (e *ModelValidationError) Unwrap() error {
	return e.Err
}

type ModelCacheError struct {
	ServiceName string
	Operation   string
	Err         error
}

func (e *ModelCacheError) Error() string {
	if e.Operation != "" {
		return fmt.Sprintf("cache error for service %s, operation %s: %v", e.ServiceName, e.Operation, e.Err)
	}
	return fmt.Sprintf("cache error for service %s: %v", e.ServiceName, e.Err)
}

func (e *ModelCacheError) Unwrap() error {
	return e.Err
}

// ServiceModel represents a complete AWS service model.
type ServiceModel struct {
	ServiceName string                 `json:"serviceName"`
	Operations  map[string]*Operation  `json:"operations"`
	Shapes      map[string]*Shape      `json:"shapes"`
	Paginators  map[string]*Paginator  `json:"paginators"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// ServiceModelInfo represents basic information about a service model without loading the full model.
type ServiceModelInfo struct {
	ServiceName     string `json:"serviceName"`
	ServiceFullName string `json:"serviceFullName"`
	APIVersion      string `json:"apiVersion"`
	Protocol        string `json:"protocol"`
	OperationCount  int    `json:"operationCount"`
	ModelFilePath   string `json:"modelFilePath"`
}

// Operation represents an AWS service operation.
type Operation struct {
	Name          string                 `json:"name"`
	HTTP          map[string]interface{} `json:"http"`
	Input         *Shape                 `json:"input"`
	Output        *Shape                 `json:"output"`
	Errors        []*Shape               `json:"errors"`
	Documentation string                 `json:"documentation"`
	Deprecated    bool                   `json:"deprecated,omitempty"`
	AuthType      string                 `json:"authType,omitempty"`
}

// Shape represents an AWS data shape with comprehensive Botocore support.
type Shape struct {
	Type            string            `json:"type"`
	Member          *Shape            `json:"member"`
	Members         map[string]*Shape `json:"members"`
	Key             *Shape            `json:"key"`
	Value           *Shape            `json:"value"`
	Required        []string          `json:"required"`
	Enum            []string          `json:"enum"`
	Min             *int              `json:"min,omitempty"`
	Max             *int              `json:"max,omitempty"`
	Pattern         string            `json:"pattern,omitempty"`
	Documentation   string            `json:"documentation,omitempty"`
	Default         interface{}       `json:"default,omitempty"`
	Sensitive       bool              `json:"sensitive,omitempty"`
	Deprecated      bool              `json:"deprecated,omitempty"`
	Union           bool              `json:"union,omitempty"`
	EventStream     bool              `json:"eventstream,omitempty"`
	Recursive       bool              `json:"recursive,omitempty"`
	TimestampFormat string            `json:"timestampFormat,omitempty"`
	// Botocore-specific fields
	ShapeName    string        `json:"shape_name,omitempty"`    // Reference to another shape
	Flattened    bool          `json:"flattened,omitempty"`     // For flattened lists
	Location     string        `json:"location,omitempty"`      // Location in request/response
	LocationName string        `json:"location_name,omitempty"` // Name in location
	QueryName    string        `json:"query_name,omitempty"`    // Query parameter name
	Idempotency  bool          `json:"idempotency,omitempty"`   // Idempotency token
	Streaming    bool          `json:"streaming,omitempty"`     // Streaming payload
	Payload      bool          `json:"payload,omitempty"`       // Payload member
	XmlNamespace *XmlNamespace `json:"xml_namespace,omitempty"` // XML namespace info
	XmlOrder     []string      `json:"xml_order,omitempty"`     // XML element order
	XmlAttribute bool          `json:"xml_attribute,omitempty"` // XML attribute
	XmlFlattened bool          `json:"xml_flattened,omitempty"` // XML flattened
	XmlName      string        `json:"xml_name,omitempty"`      // XML element name
	// Additional metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"` // Additional metadata
}

// XmlNamespace represents XML namespace information.
type XmlNamespace struct {
	URI    string `json:"uri,omitempty"`
	Prefix string `json:"prefix,omitempty"`
}

// Paginator represents pagination information for an operation.
type Paginator struct {
	InputToken  []string `json:"input_token"`
	OutputToken []string `json:"output_token"`
	LimitKey    string   `json:"limit_key"`
	ResultKey   string   `json:"result_key"`
}

// IsReadOnlyOperation checks if an operation is read-only (List* or Describe*).
func (o *Operation) IsReadOnlyOperation() bool {
	if o == nil {
		return false
	}

	name := strings.ToLower(o.Name)
	return strings.HasPrefix(name, "list") ||
		strings.HasPrefix(name, "describe") ||
		strings.HasPrefix(name, "get")
}

// GetInputShape returns the input shape for the operation.
func (o *Operation) GetInputShape() *Shape {
	if o == nil {
		return nil
	}
	return o.Input
}

// GetOutputShape returns the output shape for the operation.
func (o *Operation) GetOutputShape() *Shape {
	if o == nil {
		return nil
	}
	return o.Output
}

// GetRequiredFields returns the list of required fields for the input shape.
func (s *Shape) GetRequiredFields() []string {
	if s == nil {
		return nil
	}
	return s.Required
}

// IsRequired checks if a field is required.
func (s *Shape) IsRequired(fieldName string) bool {
	if s == nil {
		return false
	}

	for _, required := range s.Required {
		if required == fieldName {
			return true
		}
	}
	return false
}

// GetMemberShape returns the shape for a specific member.
func (s *Shape) GetMemberShape(memberName string) *Shape {
	if s == nil || s.Members == nil {
		return nil
	}
	return s.Members[memberName]
}

// Validate validates the service model structure.
func (sm *ServiceModel) Validate() error {
	if sm == nil {
		return fmt.Errorf("service model is nil")
	}

	if sm.ServiceName == "" {
		return fmt.Errorf("service name is required")
	}

	if sm.Operations == nil {
		return fmt.Errorf("operations map is required")
	}

	return nil
}

// FindListableOperations returns all read-only operations in the service model.
func (sm *ServiceModel) FindListableOperations() []*Operation {
	if sm == nil || sm.Operations == nil {
		return nil
	}

	var listable []*Operation
	for _, op := range sm.Operations {
		if op.IsReadOnlyOperation() {
			listable = append(listable, op)
		}
	}

	return listable
}

// GetOperation returns an operation by name.
func (sm *ServiceModel) GetOperation(name string) *Operation {
	if sm == nil || sm.Operations == nil {
		return nil
	}
	return sm.Operations[name]
}

// GetShape returns a shape by name.
func (sm *ServiceModel) GetShape(name string) *Shape {
	if sm == nil || sm.Shapes == nil {
		return nil
	}
	return sm.Shapes[name]
}

// GetPaginator returns pagination information for an operation.
func (sm *ServiceModel) GetPaginator(operationName string) *Paginator {
	if sm == nil || sm.Paginators == nil {
		return nil
	}
	return sm.Paginators[operationName]
}

// MarshalJSON customizes JSON marshaling for ServiceModel.
func (sm *ServiceModel) MarshalJSON() ([]byte, error) {
	type Alias ServiceModel
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(sm),
	})
}

// UnmarshalJSON customizes JSON unmarshaling for ServiceModel.
func (sm *ServiceModel) UnmarshalJSON(data []byte) error {
	type Alias ServiceModel
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(sm),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	return sm.Validate()
}
