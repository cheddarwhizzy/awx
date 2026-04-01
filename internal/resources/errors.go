package resources

import "fmt"

// ErrNoResourcesFound indicates that no resources were found for a given query.
var ErrNoResourcesFound = fmt.Errorf("no resources found")

// ErrResourceNotFound indicates that a specific resource was not found.
var ErrResourceNotFound = fmt.Errorf("resource not found")

// ErrActionFailed indicates that an action failed to execute.
type ErrActionFailed struct {
	Action  string
	Resource string
	Err     error
}

func (e *ErrActionFailed) Error() string {
	if e.Resource != "" {
		return fmt.Sprintf("action %q failed for resource %q: %v", e.Action, e.Resource, e.Err)
	}
	return fmt.Sprintf("action %q failed: %v", e.Action, e.Err)
}

func (e *ErrActionFailed) Unwrap() error {
	return e.Err
}

// NewErrActionFailed creates a new ErrActionFailed error.
func NewErrActionFailed(action, resource string, err error) *ErrActionFailed {
	return &ErrActionFailed{
		Action:   action,
		Resource: resource,
		Err:      err,
	}
}

// ErrProviderFailed indicates that a resource provider failed to list resources.
type ErrProviderFailed struct {
	Service string
	Err     error
}

func (e *ErrProviderFailed) Error() string {
	return fmt.Sprintf("provider for service %q failed: %v", e.Service, e.Err)
}

func (e *ErrProviderFailed) Unwrap() error {
	return e.Err
}

// NewErrProviderFailed creates a new ErrProviderFailed error.
func NewErrProviderFailed(service string, err error) *ErrProviderFailed {
	return &ErrProviderFailed{
		Service: service,
		Err:     err,
	}
}

