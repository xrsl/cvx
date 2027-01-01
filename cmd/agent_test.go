package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestLoadSchemaJSON(t *testing.T) {
	if got := loadSchemaJSON(""); got != nil {
		t.Errorf("empty path: got %v, want nil", got)
	}
	if got := loadSchemaJSON("/nonexistent/schema.json"); got != nil {
		t.Errorf("missing file: got %v, want nil", got)
	}

	dir := t.TempDir()
	validPath := filepath.Join(dir, "schema.json")
	if err := os.WriteFile(validPath, []byte(`{"type":"object","properties":{"cv":{"type":"object"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := loadSchemaJSON(validPath)
	if got == nil || got["type"] != "object" {
		t.Errorf("valid schema: got %v, want object schema", got)
	}

	invalidPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalidPath, []byte(`{not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadSchemaJSON(invalidPath); got != nil {
		t.Errorf("invalid json: got %v, want nil", got)
	}
}

func TestExtractAgentToCacheErrorsWithoutFS(t *testing.T) {
	prev := agentFS
	agentFS = nil
	t.Cleanup(func() { agentFS = prev })

	if _, err := extractAgentToCache(); err == nil {
		t.Error("expected error when agentFS is nil")
	}
}

// The stand-in uv, like the real one, has a child that holds the output pipes.
func TestAgentProcessStopsWhenCancelled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nsleep 30 &\ntrap 'kill $!; exit 143' TERM\nwait\n"
	if err := os.WriteFile(filepath.Join(dir, "uv"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	cmd := agentProcess(ctx, dir)
	var out bytes.Buffer
	cmd.Stdout = &out

	start := time.Now()
	if err := cmd.Run(); err == nil {
		t.Error("expected an error from a cancelled agent")
	}
	// Under WaitDelay, so the child was stopped rather than abandoned.
	if took := time.Since(start); took > 4*time.Second {
		t.Errorf("took %v to stop", took)
	}
}
