package main

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// The agent runs from the embedded files only, so a file missing there breaks every -m command.
func TestAgentFSHasEverySourceFile(t *testing.T) {
	err := filepath.WalkDir("agent/src", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".py") {
			return err
		}
		if _, err := fs.Stat(AgentFS, filepath.ToSlash(path)); err != nil {
			t.Errorf("%s is not embedded", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
