package cmd

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAgySessionIsTheOneOfThisFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(t.TempDir())
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if got := getMostRecentAgentSession("agy"); got != "" {
		t.Errorf("without a record: got %q, want none", got)
	}

	cache := filepath.Join(home, ".gemini", "antigravity-cli", "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(map[string]string{wd: "here", "/elsewhere": "other"})
	if err := os.WriteFile(filepath.Join(cache, "last_conversations.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := getMostRecentAgentSession("agy"); got != "here" {
		t.Errorf("got %q, want %q", got, "here")
	}
}

func TestParseAgentOutput(t *testing.T) {
	for name, output := range map[string]string{
		"claude": `{"session_id":"id1","result":"text"}`,
		"agy":    `{"conversation_id":"id1","status":"SUCCESS","response":"text"}`,
	} {
		if result, id := parseAgentOutput(name, []byte(output)); result != "text" || id != "id1" {
			t.Errorf("%s: got (%q, %q)", name, result, id)
		}
	}
}

func TestAgentCommandSplitsModel(t *testing.T) {
	for agent, want := range map[string][]string{
		"claude":      {"claude", "-p", "hi"},
		"claude:opus": {"claude", "-p", "hi", "--model", "opus"},
	} {
		if got := agentCommand(agent, "-p", "hi").Args; !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", agent, got, want)
		}
	}
}

func TestSetAgentModelResolvesShortNames(t *testing.T) {
	t.Setenv("CVX_MODEL", "")
	t.Setenv("CVX_FALLBACK_MODEL", "helium")
	for name, want := range map[string]string{"sonnet": "claude-sonnet-5-6", "some-new-model": "some-new-model"} {
		if err := setAgentModel(name); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv("CVX_MODEL"); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	if got := os.Getenv("CVX_FALLBACK_MODEL"); got != "gemini-helium" {
		t.Errorf("fallback: got %q", got)
	}
}

func TestSessionsAreKeptPerAgent(t *testing.T) {
	t.Chdir(t.TempDir())
	for agent, id := range map[string]string{"claude:opus": "c1", "codex": "x1"} {
		if err := saveSession(agent, "42", id); err != nil {
			t.Fatal(err)
		}
	}
	for agent, want := range map[string]string{"claude": "c1", "codex:gpt-6-luna": "x1", "agy": ""} {
		if got, _ := getSession(agent, "42"); got != want {
			t.Errorf("%s: got %q, want %q", agent, got, want)
		}
	}
	if _, err := os.Stat(".cvx/sessions/42.sid"); err != nil {
		t.Error("claude's sessions must keep the name that earlier versions gave them")
	}
}

func TestChooseAgentWithoutAnyInstalled(t *testing.T) {
	if got := chooseAgent(bufio.NewReader(strings.NewReader("\n")), nil, "claude"); got != "" {
		t.Errorf("got %q, want none", got)
	}
}

func TestCodexSessionIsTheNewestOfThisFolder(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CODEX_HOME", root)
	t.Chdir(t.TempDir())
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []struct{ day, id, cwd string }{{"01", "old", wd}, {"02", "new", wd}, {"03", "other", "/elsewhere"}} {
		dir := filepath.Join(root, "sessions", "2027", "01", s.day)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		meta, _ := json.Marshal(map[string]any{"type": "session_meta", "payload": map[string]string{"id": s.id, "cwd": s.cwd}})
		if err := os.WriteFile(filepath.Join(dir, "rollout-"+s.id+".jsonl"), append(meta, "\n{}"...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := getMostRecentAgentSession("codex:gpt-6-luna"); got != "new" {
		t.Errorf("got %q, want %q", got, "new")
	}
}

func TestInteractiveArgs(t *testing.T) {
	for _, c := range []struct {
		agent, id, prompt string
		want              []string
	}{
		{"claude", "", "hi", []string{"hi"}},
		{"claude:opus", "id1", "hi", []string{"--resume", "id1", "hi"}},
		{"agy", "id1", "hi", []string{"--resume", "id1", "-i", "hi"}},
		{"codex", "", "hi", []string{"hi"}},
		{"codex:gpt-6-luna", "id1", "", []string{"resume", "id1"}},
	} {
		if got := interactiveArgs(c.agent, c.id, c.prompt); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.agent, got, c.want)
		}
	}
}

func TestClaudeProject(t *testing.T) {
	if got, want := claudeProject("/src/my_cv.42-acme"), "-src-my-cv-42-acme"; got != want {
		t.Errorf("claudeProject() = %q, want %q", got, want)
	}
}
