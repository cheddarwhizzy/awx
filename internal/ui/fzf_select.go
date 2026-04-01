package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/resources"
)

// ErrFZFCanceled indicates that the user canceled the fzf selection.
var ErrFZFCanceled = errors.New("fzf selection canceled")

// SelectResourceWithFZF renders the provided resources through fzf and returns the chosen item.
func SelectResourceWithFZF(ctx context.Context, items []resources.ResourceItem, formatter resources.ColumnFormatter) (*resources.ResourceItem, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("no resources available for selection")
	}

	if formatter == nil {
		return nil, fmt.Errorf("column formatter is required")
	}

	if _, err := exec.LookPath("fzf"); err != nil {
		return nil, fmt.Errorf("fzf is required but was not found in PATH: %w", err)
	}

	var input bytes.Buffer
	indexByID := make(map[string]resources.ResourceItem, len(items))
	indexByName := make(map[string]resources.ResourceItem, len(items))
	for _, item := range items {
		line := formatter.FormatItem(item)
		input.WriteString(line + "\n")
		indexByID[item.ID] = item
		if item.Name != "" {
			indexByName[item.Name] = item
		}
	}

	cmd := exec.CommandContext(ctx, "fzf",
		"--prompt", "Select resource> ",
		"--delimiter", "\t",
	)
	if header := formatter.FormatHeader(); header != "" {
		cmd.Args = append(cmd.Args, "--header", header)
	}
	cmd.Stdin = &input
	cmd.Stderr = os.Stderr

	var output bytes.Buffer
	cmd.Stdout = &output

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			// fzf returns 130 on ESC / Ctrl-C, 1 on no match.
			if exitErr.ExitCode() == 130 || exitErr.ExitCode() == 1 {
				return nil, ErrFZFCanceled
			}
		}
		return nil, fmt.Errorf("fzf failed: %w", err)
	}

	id, err := formatter.ParseSelection(output.String())
	if err != nil {
		return nil, err
	}

	// Try matching by ID first, then by Name
	item, ok := indexByID[id]
	if !ok {
		item, ok = indexByName[id]
		if !ok {
			return nil, fmt.Errorf("selected resource %s not found", id)
		}
	}

	return &item, nil
}
