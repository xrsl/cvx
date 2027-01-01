package utils

import (
	"os"
	"path/filepath"
	"strings"
)

func ReadFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func WriteFile(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func FileExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// MainCheckout returns the main checkout's root when the current directory is the root of a
// linked git worktree, otherwise "". There, .git is a file, not a directory:
// "gitdir: <main>/.git/worktrees/<name>".
func MainCheckout() string {
	content, err := os.ReadFile(".git")
	if err != nil {
		return ""
	}
	gitDir, ok := strings.CutPrefix(strings.TrimSpace(string(content)), "gitdir: ")
	worktrees := filepath.Dir(gitDir)
	// A submodule has a .git file too, and a bare repository has no checkout
	if !ok || filepath.Base(worktrees) != "worktrees" || filepath.Base(filepath.Dir(worktrees)) != ".git" {
		return ""
	}
	return filepath.Dir(filepath.Dir(worktrees))
}

// CvxDir returns the .cvx directory. Git ignores it, so a linked worktree has none
// of its own and uses the main checkout's.
func CvxDir() string {
	return filepath.Join(MainCheckout(), ".cvx")
}

// EnsureCvxGitignore creates .cvx/.gitignore to keep .cvx/ out of git
func EnsureCvxGitignore() error {
	gitignorePath := filepath.Join(CvxDir(), ".gitignore")

	// Skip if already exists
	if FileExists(gitignorePath) {
		return nil
	}

	// Create .cvx directory if needed
	if err := os.MkdirAll(CvxDir(), 0o755); err != nil {
		return err
	}

	// Create .gitignore that ignores everything
	content := "*\n"
	return os.WriteFile(gitignorePath, []byte(content), 0o644)
}
