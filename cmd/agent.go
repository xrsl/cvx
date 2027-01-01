package cmd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/xrsl/cvx/pkg/ai"
	"github.com/xrsl/cvx/pkg/style"
)

// extractAgentToCache extracts the embedded agent to a content-addressed cache directory.
// Extraction happens into a temporary directory first and is atomically renamed into place
// so concurrent invocations or interrupted runs never observe a half-written cache.
func extractAgentToCache() (string, error) {
	if agentFS == nil {
		return "", fmt.Errorf("agent filesystem not initialized")
	}

	hash := sha256.New()
	err := fs.WalkDir(*agentFS, "agent", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(*agentFS, path)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(hash, "%s %d\n%s", path, len(data), data)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("failed to read embedded agent: %w", err)
	}

	cacheBase := filepath.Join(os.ExpandEnv("$HOME"), ".cache", "cvx")
	cacheDir := filepath.Join(cacheBase, fmt.Sprintf("agent-%x", hash.Sum(nil)[:6]))

	if stat, err := os.Stat(cacheDir); err == nil && stat.IsDir() {
		return cacheDir, nil
	}

	if err := os.MkdirAll(cacheBase, 0o755); err != nil {
		return "", fmt.Errorf("failed to create cache base dir: %w", err)
	}

	tmpDir, err := os.MkdirTemp(cacheBase, "agent-extract-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp cache dir: %w", err)
	}

	err = fs.WalkDir(*agentFS, "agent", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath := strings.TrimPrefix(path, "agent")
		relPath = strings.TrimPrefix(relPath, "/")
		if relPath == "" {
			return nil
		}

		targetPath := filepath.Join(tmpDir, relPath)
		if d.IsDir() {
			return os.MkdirAll(targetPath, 0o755)
		}

		data, err := fs.ReadFile(*agentFS, path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		return os.WriteFile(targetPath, data, 0o644)
	})
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return "", fmt.Errorf("failed to extract agent: %w", err)
	}

	if err := os.Rename(tmpDir, cacheDir); err != nil {
		_ = os.RemoveAll(tmpDir)
		// Another process may have extracted the identical version concurrently.
		if stat, statErr := os.Stat(cacheDir); statErr == nil && stat.IsDir() {
			return cacheDir, nil
		}
		return "", fmt.Errorf("failed to finalize agent cache: %w", err)
	}

	return cacheDir, nil
}

// loadSchemaJSON reads a JSON Schema file if it exists; missing files are ignored.
func loadSchemaJSON(schemaPath string) map[string]any {
	if schemaPath == "" {
		return nil
	}
	schemaData, err := os.ReadFile(schemaPath)
	if err != nil {
		return nil
	}
	var schema map[string]any
	if err := json.Unmarshal(schemaData, &schema); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to parse schema %s: %v\n", schemaPath, err)
		return nil
	}
	return schema
}

// agentProcess prepares the run of the extracted agent, without dev dependencies.
//
// No deadline here: the agent limits each request and its retries itself.
// Not --locked: uv keeps to uv.lock anyway, and --locked fails behind a package mirror.
func agentProcess(ctx context.Context, agentDir string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "uv", "run", "--project", agentDir, "--no-dev", "cvx-agent")
	// uv forwards SIGTERM to Python; the default SIGKILL would leave Python running.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

// callAgentGeneric calls the embedded Python agent with a typed action payload.
// This is the unified interface for all BYOK API operations.
func callAgentGeneric(ctx context.Context, action string, input map[string]any) (map[string]any, error) {
	if _, err := exec.LookPath("uv"); err != nil {
		return nil, fmt.Errorf("uv is not installed. Please install uv: https://docs.astral.sh/uv/")
	}

	agentDir, err := extractAgentToCache()
	if err != nil {
		return nil, err
	}

	payload := make(map[string]any, len(input)+1)
	for k, v := range input {
		payload[k] = v
	}
	payload["action"] = action

	inputJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal input: %w", err)
	}

	cmd := agentProcess(ctx, agentDir)
	cmd.Stdin = bytes.NewReader(inputJSON)

	env := os.Environ()
	if verbose && os.Getenv("CVX_LOG_LEVEL") == "" {
		env = append(env, "CVX_LOG_LEVEL=DEBUG")
	}
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("agent failed: %w\nstderr: %s", err, stderr.String())
	}
	printAgentNotices(stderr.String())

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

// callAgentBuild calls the agent to tailor a CV and cover letter.
func callAgentBuild(ctx context.Context, jobPosting string, cv, letter map[string]any, schemaPath string) (cvOut, letterOut map[string]any, err error) {
	input := map[string]any{
		"job_posting": jobPosting,
		"cv":          cv,
		"letter":      letter,
	}
	if schema := loadSchemaJSON(schemaPath); schema != nil {
		input["output_schema"] = schema
	}

	output, err := callAgentGeneric(ctx, "build", input)
	if err != nil {
		return nil, nil, err
	}

	cvMap, cvOK := output["cv"].(map[string]any)
	letterMap, letterOK := output["letter"].(map[string]any)
	if !cvOK || !letterOK || cvMap == nil || letterMap == nil {
		return nil, nil, fmt.Errorf("invalid output: missing cv or letter fields (cv=%v, letter=%v)", !cvOK || cvMap == nil, !letterOK || letterMap == nil)
	}

	return cvMap, letterMap, nil
}

// callAgentExtract calls the agent to extract job posting fields.
func callAgentExtract(ctx context.Context, jobText, url, schemaPrompt string) (map[string]any, error) {
	input := map[string]any{
		"job_text":      jobText,
		"url":           url,
		"schema_prompt": schemaPrompt,
	}
	return callAgentGeneric(ctx, "extract", input)
}

// callAgentFit calls the agent to analyze job-CV match.
func callAgentFit(ctx context.Context, jobPosting, cvContent, workflowPrompt, contextStr string) (string, error) {
	input := map[string]any{
		"job_posting":     jobPosting,
		"cv_content":      cvContent,
		"workflow_prompt": workflowPrompt,
		"context":         contextStr,
	}

	output, err := callAgentGeneric(ctx, "fit", input)
	if err != nil {
		return "", err
	}

	if analysis, ok := output["analysis"].(string); ok {
		return analysis, nil
	}

	return "", fmt.Errorf("unexpected output format: %v", output)
}
