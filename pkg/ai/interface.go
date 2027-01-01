package ai

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
)

// Client is the common interface for AI providers
type Client interface {
	GenerateContent(ctx context.Context, prompt string) (string, error)
	Close()
}

// CachingClient supports prompt caching (optional interface)
type CachingClient interface {
	Client
	GenerateContentWithSystem(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

// NewClient creates an AI client for a CLI agent; "claude:opus" means claude with model opus.
// API calls go through the agent subprocess instead.
func NewClient(agent string) (Client, error) {
	name, model, _ := strings.Cut(agent, ":")
	if IsAgentCLI(agent) && !IsAgentSupported(agent) {
		return nil, fmt.Errorf("%s CLI not found in PATH", name)
	}
	switch name {
	case "claude":
		return NewClaudeCLI(model), nil
	case "agy":
		return NewAgyCLI(model), nil
	case "codex":
		return NewCodexCLI(model), nil
	default:
		return nil, fmt.Errorf("unknown CLI agent: %s (use claude, agy or codex for CLI, or use -m flag for API)", agent)
	}
}

// IsAgentCLI returns true if the agent is a CLI agent, installed or not
func IsAgentCLI(agent string) bool {
	name, _, _ := strings.Cut(agent, ":")
	return name == "claude" || name == "agy" || name == "codex"
}

// IsAgentSupported checks if an agent is a CLI agent that is installed
func IsAgentSupported(agent string) bool {
	name, _, _ := strings.Cut(agent, ":")
	return slices.Contains(SupportedAgents(), name)
}

// SupportedAgents returns the installed CLI agents
func SupportedAgents() []string {
	agents := []string{}
	if IsClaudeCLIAvailable() {
		agents = append(agents, "claude")
	}
	if IsAgyCLIAvailable() {
		agents = append(agents, "agy")
	}
	if IsCodexCLIAvailable() {
		agents = append(agents, "codex")
	}
	return agents
}

// SupportedModelMap maps short model names to the API's. A short name follows its family's
// latest model; -m also takes any full API name.
var SupportedModelMap = map[string]string{
	"sonnet": "claude-sonnet-5-6",
	"opus":   "claude-opus-5-6",
	"fable":  "claude-fable-5-2",
	"haiku":  "claude-haiku-5-5",
	"helium": "gemini-helium",
	"neon":   "gemini-4-neon",
	"carbon": "gemini-4-carbon",
	"astra":  "gpt-6.3-astra",
	"sol":    "gpt-6.2-sol",
	"luna":   "gpt-6-luna",
}

// GetModel returns the API name for a short model name, or the name itself if it is not one
func GetModel(name string) string {
	return cmp.Or(SupportedModelMap[name], name)
}
