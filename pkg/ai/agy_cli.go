package ai

import (
	"context"
	"os/exec"
)

// AgyCLI implements Client using the Antigravity CLI (agy)
type AgyCLI struct {
	model string // e.g., "gemini-4-neon-high"
}

// NewAgyCLI creates an Antigravity CLI client
func NewAgyCLI(model string) *AgyCLI {
	return &AgyCLI{model: model}
}

// IsAgyCLIAvailable checks if agy is installed
func IsAgyCLIAvailable() bool {
	_, err := exec.LookPath("agy")
	return err == nil
}

func (c *AgyCLI) GenerateContent(ctx context.Context, prompt string) (string, error) {
	args := []string{"-p", prompt, "--output-format", "text"}
	if c.model != "" {
		args = append(args, "--model", c.model)
	}
	cmd := exec.CommandContext(ctx, "agy", args...)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func (c *AgyCLI) Close() {
	// No cleanup needed
}
