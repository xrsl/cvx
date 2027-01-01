package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/xrsl/cvx/pkg/ai"
	"github.com/xrsl/cvx/pkg/style"
)

// callAgentGeneric calls the agent with an action and input data.
// This is the unified interface for all AI operations.
func callAgentGeneric(action string, input map[string]any, schemaPath string) (map[string]any, error) {
	// Check if uv is available
	if _, err := exec.LookPath("uv"); err != nil {
		return nil, fmt.Errorf("uv is not installed. Please install uv: https://docs.astral.sh/uv/")
	}

	// Extract embedded agent to cache directory
	agentDir, err := extractAgentToCache()
	if err != nil {
		return nil, err
	}

	// Regenerate models.py from project schema (for build action)
	if schemaPath != "" {
		regenerateModels(agentDir, schemaPath)
	}

	// Add action to input
	input["action"] = action

	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal input: %w", err)
	}

	// Call agent via uvx
	cmd := exec.Command("uvx", "--from", agentDir, "cvx-agent")
	cmd.Stdin = bytes.NewReader(inputJSON)

	// Pass environment variables to subprocess (including API keys)
	cmd.Env = os.Environ()

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("agent failed: %w\nstderr: %s", err, stderr.String())
	}
	printAgentNotices(stderr.String())

	// Parse output JSON
	var output map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &output); err != nil {
		return nil, fmt.Errorf("failed to parse output: %w\noutput: %s", err, stdout.String())
	}

	return output, nil
}

// printAgentNotices shows what the agent wants the user to know, such as a switch to the
// fallback model; the rest of its stderr is noise unless it fails.
func printAgentNotices(stderr string) {
	for line := range strings.Lines(stderr) {
		if notice, ok := strings.CutPrefix(line, "cvx: "); ok {
			fmt.Fprintf(os.Stderr, "\r\033[K%s %s", style.C(style.Yellow, "⚠"), notice)
		}
	}
}

// setAgentModel tells the agent which model to use, resolving short names like "sonnet",
// also in CVX_FALLBACK_MODEL.
func setAgentModel(name string) error {
	if err := os.Setenv("CVX_MODEL", ai.GetModel(name)); err != nil {
		return fmt.Errorf("failed to set CVX_MODEL: %w", err)
	}
	if fallback := os.Getenv("CVX_FALLBACK_MODEL"); fallback != "" {
		if err := os.Setenv("CVX_FALLBACK_MODEL", ai.GetModel(fallback)); err != nil {
			return fmt.Errorf("failed to set CVX_FALLBACK_MODEL: %w", err)
		}
	}
	return nil
}

// callAgentExtract calls the agent to extract job posting fields.
func callAgentExtract(jobText, url, schemaPrompt string) (map[string]any, error) {
	input := map[string]any{
		"job_text":      jobText,
		"url":           url,
		"schema_prompt": schemaPrompt,
	}
	return callAgentGeneric("extract", input, "")
}

// callAgentFit calls the agent to analyze job-CV match.
func callAgentFit(jobPosting, cvContent, workflowPrompt, context string) (string, error) {
	input := map[string]any{
		"job_posting":     jobPosting,
		"cv_content":      cvContent,
		"workflow_prompt": workflowPrompt,
		"context":         context,
	}

	output, err := callAgentGeneric("fit", input, "")
	if err != nil {
		return "", err
	}

	if analysis, ok := output["analysis"].(string); ok {
		return analysis, nil
	}

	return "", fmt.Errorf("unexpected output format: %v", output)
}
