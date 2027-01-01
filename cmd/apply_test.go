package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xrsl/cvx/pkg/config"
	"github.com/xrsl/cvx/pkg/project"
)

// fakeBin puts only an executable with this name and script on PATH
func fakeBin(t *testing.T, name, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

// The cache that init writes must be one apply can read.
func TestApplySetsTheStatusInitSaved(t *testing.T) {
	t.Run("created project", func(t *testing.T) { applyWithDateField(t, "applied_date") })
	t.Run("linked project", func(t *testing.T) { applyWithDateField(t, "applieddate") })
}

func applyWithDateField(t *testing.T, dateField string) {
	t.Helper()
	t.Chdir(t.TempDir())
	config.ResetForTest(".")
	log := filepath.Join(t.TempDir(), "log")
	fakeBin(t, "gh", `echo "$*" >> `+log+`
echo '{"data":{"repository":{"issue":{"projectItems":{"nodes":[{"id":"ITEM"}]}}}}}'`)

	saveProjectConfig(&project.ProjectInfo{ID: "P", Number: 1}, map[string]project.FieldInfo{
		"status":  {ID: "S", Options: []project.OptionInfo{{ID: "OPT", Name: "Applied"}}},
		dateField: {ID: "D"},
	}, "o/r")
	cfg, cache, err := config.LoadWithCache()
	if err != nil || cache == nil {
		t.Fatalf("no cache: %v", err)
	}
	cfg.GitHub.Repo = "o/r"

	if err := updateProjectStatus(cfg, cache, "42"); err != nil {
		t.Fatal(err)
	}
	calls, _ := os.ReadFile(log)
	for _, want := range []string{`singleSelectOptionId: "OPT"`, `fieldId: "D"`} {
		if !strings.Contains(string(calls), want) {
			t.Errorf("gh was not called with %s:\n%s", want, calls)
		}
	}
}

func TestDoctorNeedsAnAgentOrAKey(t *testing.T) {
	t.Chdir(t.TempDir())
	config.ResetForTest(".")
	if err := os.Mkdir("src", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"src/cv.yaml", "src/letter.yaml"} {
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []string{"ANTHROPIC_API_KEY", "GEMINI_API_KEY", "OPENAI_API_KEY"} {
		t.Setenv(key, "")
	}

	fakeBin(t, "claude", "")
	if err := runDoctor(nil, nil); err != nil {
		t.Errorf("with only an agent: %v", err)
	}
	t.Setenv("PATH", "")
	if err := runDoctor(nil, nil); err == nil {
		t.Error("with neither an agent nor a key: want an error")
	}
	t.Setenv("OPENAI_API_KEY", "k")
	if err := runDoctor(nil, nil); err != nil {
		t.Errorf("with only a key: %v", err)
	}
}

func TestApplyStopsOnAnotherBranch(t *testing.T) {
	t.Chdir(t.TempDir())
	config.ResetForTest(".")
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"checkout", "-q", "-b", "7-other-job"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		if err := runApply(nil, []string{"42"}); err == nil || !strings.Contains(err.Error(), "not for issue #42") {
			t.Errorf("after git %v: got %v", args, err)
		}
	}
}
