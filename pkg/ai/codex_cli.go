package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

// CodexCLI implements Client using the Codex CLI
type CodexCLI struct {
	model string // e.g., "gpt-6-luna"
}

// NewCodexCLI creates a Codex CLI client
func NewCodexCLI(model string) *CodexCLI {
	return &CodexCLI{model: model}
}

// IsCodexCLIAvailable checks if codex is installed
func IsCodexCLIAvailable() bool {
	_, err := exec.LookPath("codex")
	return err == nil
}

func (c *CodexCLI) GenerateContent(ctx context.Context, prompt string) (string, error) {
	args := []string{"exec", "--json", "--ephemeral", "--skip-git-repo-check", prompt}
	if c.model != "" {
		args = append(args, "--model", c.model)
	}
	output, err := exec.CommandContext(ctx, "codex", args...).Output()
	text, _, failure := ParseCodexOutput(output)
	if err != nil {
		if failure != "" {
			return "", fmt.Errorf("codex: %s", failure)
		}
		return "", err
	}
	return text, nil
}

func (c *CodexCLI) Close() {
	// No cleanup needed
}

// ParseCodexOutput reads the JSON lines of `codex exec --json`: the last message, the
// session ID, and why the turn failed, if it did.
func ParseCodexOutput(output []byte) (text, sessionID, failure string) {
	for line := range bytes.Lines(output) {
		var event struct {
			Type     string `json:"type"`
			ThreadID string `json:"thread_id"`
			Item     struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"item"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(line, &event) != nil {
			continue // stderr text between the events
		}
		switch {
		case event.Type == "thread.started":
			sessionID = event.ThreadID
		case event.Type == "turn.failed":
			failure = event.Error.Message
		case event.Type == "item.completed" && event.Item.Type == "agent_message":
			text = event.Item.Text
		}
	}
	return text, sessionID, failure
}
