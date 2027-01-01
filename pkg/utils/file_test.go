package utils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCvxDir(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir()) // git writes the resolved path
	if err != nil {
		t.Fatal(err)
	}
	repo, worktree := filepath.Join(root, "cv"), filepath.Join(root, "cv.42-acme")
	for _, args := range [][]string{
		{"init", "-q", repo},
		{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "x"},
		{"-C", repo, "worktree", "add", "-q", worktree},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	submodule := filepath.Join(root, "submodule")
	if err := WriteFile(filepath.Join(submodule, ".git"), "gitdir: ../.git/modules/submodule\n"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "plain"), 0o755); err != nil {
		t.Fatal(err)
	}

	for dir, want := range map[string]string{
		repo:                         ".cvx",
		worktree:                     filepath.Join(repo, ".cvx"),
		submodule:                    ".cvx",
		filepath.Join(root, "plain"): ".cvx",
	} {
		t.Chdir(dir)
		if got := CvxDir(); got != want {
			t.Errorf("in %s: CvxDir() = %q, want %q", dir, got, want)
		}
	}
}
