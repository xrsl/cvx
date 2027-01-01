package cmd

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/xrsl/cvx/pkg/ai"
	"github.com/xrsl/cvx/pkg/config"
	"github.com/xrsl/cvx/pkg/style"
	"github.com/xrsl/cvx/pkg/workflow"
)

// buildModelList generates a formatted list of supported models for help text
func buildModelList() string {
	// Collect model names and sort them for consistent output
	var sb strings.Builder
	byProvider := func(a, b string) int { return cmp.Compare(ai.GetModel(a), ai.GetModel(b)) }
	for _, short := range slices.SortedFunc(maps.Keys(ai.SupportedModelMap), byProvider) {
		fmt.Fprintf(&sb, "  %-6s → %s\n", short, ai.GetModel(short))
	}
	return sb.String()
}

var buildCmd = &cobra.Command{
	Use:   "build [issue-number]",
	Short: "Build tailored CV and cover letter",
	Long: `Build tailored CV and cover letter for a job posting.

Two build modes:
  1. Interactive CLI (default): Real-time editing with your CLI agent; needs a terminal
  2. API mode (-m flag): Structured output with validation

Examples:
  cvx build                      # Interactive mode (default)
  cvx build 42                   # Interactive for issue #42
  cvx build -c "focus on ML"     # Interactive with context

  cvx build -m sonnet            # Claude API
  cvx build -m helium            # Gemini API
  cvx build -m sol               # OpenAI API

Supported models (short → full name):
` + buildModelList(),
	Args: cobra.MaximumNArgs(1),
	RunE: runBuild,
}

var (
	// build-specific flags (modelFlag is global in root.go)
	buildContextFlag string
	buildSchemaFlag  string
	buildBranchFlag  bool
)

func init() {
	// Note: -m is a global flag defined in root.go
	buildCmd.Flags().StringVarP(&buildContextFlag, "context", "c", "", "Feedback or additional context")
	buildCmd.Flags().StringVarP(&buildSchemaFlag, "schema", "s", "", "Schema path (defaults to schema from config)")
	buildCmd.Flags().BoolVarP(&buildBranchFlag, "branch", "b", false, "Switch to issue branch (creates if not exists, format: issue_number-company_name-role)")
	rootCmd.AddCommand(buildCmd)
}

func runBuild(cmd *cobra.Command, args []string) error {
	cfg, _, err := config.LoadWithCache()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	issueNum, err := resolveIssueNumber(args)
	if err != nil {
		return err
	}

	// Handle branch switching if requested
	if buildBranchFlag {
		if err := ensureIssueBranch(cfg.GitHub.Repo, issueNum); err != nil {
			return err
		}
	}

	// Agent Mode (use -m flag)
	if modelFlag != "" {
		if err := setAgentModel(modelFlag); err != nil {
			return err
		}
		return runBuildWithAgent(cmd.Context(), cfg, issueNum)
	}

	// Interactive CLI mode (default)
	agent, err := resolveFitCLIAgent(cfg)
	if err != nil {
		return err
	}

	return runBuildInteractive(cfg, agent, issueNum)
}

func resolveIssueNumber(args []string) (string, error) {
	if len(args) > 0 {
		issueNum := args[0]
		if _, err := fmt.Sscanf(issueNum, "%d", new(int)); err != nil {
			return "", fmt.Errorf("invalid issue number: %s (must be numeric)", issueNum)
		}
		return issueNum, nil
	}

	currentBranch, err := getCurrentBranch()
	if err != nil {
		return "", err
	}
	issueNum := extractIssueFromBranch(currentBranch)
	if issueNum == "" {
		return "", fmt.Errorf("could not infer issue number from branch '%s'. Provide it explicitly: cvx build <issue-number>", currentBranch)
	}
	fmt.Printf("Using issue #%s (from branch %s)\n", issueNum, currentBranch)
	return issueNum, nil
}

// interactiveArgs starts a session, or resumes sessionID; either may be empty
func interactiveArgs(agent, sessionID, prompt string) []string {
	resume := "--resume"
	if isCodex(agent) {
		resume = "resume" // a subcommand
	}

	var args []string
	if sessionID != "" {
		args = append(args, resume, sessionID)
	}
	if prompt != "" {
		if isAgy(agent) {
			args = append(args, "-i") // the others take a bare prompt
		}
		args = append(args, prompt)
	}
	return args
}

// isTerminal reports whether f is a terminal; /dev/null is a character device too
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

func runBuildInteractive(cfg *config.Config, agent, issueNum string) error {
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return fmt.Errorf("interactive mode needs a terminal; use -m <model> to build through the API instead")
	}

	sessionKey := issueNum + "-build"
	sessionID, hasSession := getSession(agent, sessionKey)

	var execCmd *exec.Cmd

	if hasSession {
		fmt.Printf("%s Resuming session for issue %s\n", style.C(style.Cyan, "↻"), style.C(style.Cyan, "#"+issueNum))
		execCmd = agentCommand(agent, interactiveArgs(agent, sessionID, buildContextFlag)...)
	} else {
		noteOtherSession(agent, sessionKey, issueNum)
		fmt.Printf("%s Starting build session for issue %s\n", style.C(style.Green, "▶"), style.C(style.Cyan, "#"+issueNum))

		// Fetch issue body
		issueBody, err := fetchIssueBody(cfg.GitHub.Repo, issueNum)
		if err != nil {
			return fmt.Errorf("error fetching issue: %w", err)
		}

		prompt, err := buildBuildPrompt(cfg, issueBody)
		if err != nil {
			return err
		}

		if buildContextFlag != "" {
			prompt = fmt.Sprintf("%s\n\nAdditional context: %s", prompt, buildContextFlag)
		}

		execCmd = agentCommand(agent, interactiveArgs(agent, "", prompt)...)
	}

	execCmd.Stdin = os.Stdin
	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr

	if err := execCmd.Run(); err != nil {
		return fmt.Errorf("error running %s: %w", agent, err)
	}

	// Save session if new
	if !hasSession {
		if newSessionID := getMostRecentAgentSession(agent); newSessionID != "" {
			_ = saveSession(agent, sessionKey, newSessionID)
			fmt.Printf("%s Session saved for issue %s\n", style.C(style.Green, "✓"), style.C(style.Cyan, "#"+issueNum))
		}
	}

	return nil
}

func buildBuildPrompt(cfg *config.Config, issueBody string) (string, error) {
	workflowContent, err := workflow.LoadBuild()
	if err != nil {
		return "", fmt.Errorf("error loading workflow: %w", err)
	}

	tmpl, err := template.New("build").Parse(workflowContent)
	if err != nil {
		return "", fmt.Errorf("error parsing workflow template: %w", err)
	}

	data := struct {
		CVYAMLPath    string
		LetterPath    string
		ReferencePath string
	}{
		CVYAMLPath:    cfg.CV.Source,
		LetterPath:    cfg.Letter.Source,
		ReferencePath: cfg.Paths.Reference,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("error executing workflow template: %w", err)
	}

	return fmt.Sprintf("%s\n\n## Job Posting\n%s", buf.String(), issueBody), nil
}

// ========================================
// Agent Mode Functions
// ========================================

// readCV reads cv.yaml or cv.toml and extracts the cv field
func readCV(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		CV map[string]any `yaml:"cv" toml:"cv"`
	}

	// Detect format based on file extension
	if strings.HasSuffix(path, ".toml") {
		if err := toml.Unmarshal(data, &wrapper); err != nil {
			return nil, err
		}
	} else {
		if err := yaml.Unmarshal(data, &wrapper); err != nil {
			return nil, err
		}
	}
	return wrapper.CV, nil
}

// readLetter reads letter.yaml or letter.toml and extracts the letter field
func readLetter(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Letter map[string]any `yaml:"letter" toml:"letter"`
	}

	// Detect format based on file extension
	if strings.HasSuffix(path, ".toml") {
		if err := toml.Unmarshal(data, &wrapper); err != nil {
			return nil, err
		}
	} else {
		if err := yaml.Unmarshal(data, &wrapper); err != nil {
			return nil, err
		}
	}
	return wrapper.Letter, nil
}

// removeNilValues recursively removes nil values from maps and slices
// This prevents "null" from appearing in YAML output
func removeNilValues(data any) any {
	switch v := data.(type) {
	case map[string]any:
		result := make(map[string]any)
		for key, val := range v {
			if val != nil {
				cleaned := removeNilValues(val)
				if cleaned != nil {
					result[key] = cleaned
				}
			}
		}
		return result
	case []any:
		result := make([]any, 0, len(v))
		for _, val := range v {
			if val != nil {
				cleaned := removeNilValues(val)
				if cleaned != nil {
					result = append(result, cleaned)
				}
			}
		}
		return result
	default:
		return v
	}
}

// writeData is a generic function to write CV or Letter data with schema support
func writeData(path string, data map[string]any, fieldName, schemaPath string) error {
	// Remove nil values to avoid "null" in output
	cleaned := removeNilValues(data).(map[string]any)

	// Create wrapper with dynamic field name
	wrapper := map[string]any{
		fieldName: cleaned,
	}

	var marshaledData []byte
	var err error

	// Detect format based on file extension
	if strings.HasSuffix(path, ".toml") {
		marshaledData, err = toml.Marshal(wrapper)
	} else {
		marshaledData, err = yaml.Marshal(wrapper)
	}
	if err != nil {
		return err
	}

	// Prepend schema comment for IDE support (if schema path provided)
	finalData := marshaledData
	if schemaPath != "" {
		// Calculate relative path from file to schema
		relPath, err := filepath.Rel(filepath.Dir(path), schemaPath)
		if err != nil {
			relPath = schemaPath // fallback to absolute path
		}

		// Use different comment format for TOML vs YAML
		var schemaComment string
		if strings.HasSuffix(path, ".toml") {
			schemaComment = fmt.Sprintf("#:schema %s\n", relPath)
		} else {
			schemaComment = fmt.Sprintf("# yaml-language-server: $schema=%s\n", relPath)
		}
		finalData = append([]byte(schemaComment), marshaledData...)
	}

	if err := os.WriteFile(path, finalData, 0o644); err != nil {
		return err
	}

	// Auto-format TOML files with tombi if available
	if strings.HasSuffix(path, ".toml") {
		formatTOML(path)
	}

	return nil
}

// writeCV writes cv data back to cv.yaml or cv.toml
func writeCV(path string, cv map[string]any, schemaPath string) error {
	return writeData(path, cv, "cv", schemaPath)
}

// writeLetter writes letter data back to letter.yaml or letter.toml
func writeLetter(path string, letter map[string]any, schemaPath string) error {
	return writeData(path, letter, "letter", schemaPath)
}

// formatTOML formats a TOML file using tombi if available
func formatTOML(path string) {
	if _, err := exec.LookPath("tombi"); err != nil {
		return // tombi not available, skip formatting
	}

	cmd := exec.Command("tombi", "format", path)
	_ = cmd.Run() // ignore errors - formatting is best-effort
}

// callAgentWithSpinner wraps callAgentBuild with a spinner.
func callAgentWithSpinner(ctx context.Context, modelName string, jobPosting string, cv, letter map[string]any, schemaPath string) (cvOut, letterOut map[string]any, err error) {
	// Start spinner
	done := make(chan bool)
	go func() {
		i := 0
		for {
			select {
			case <-done:
				fmt.Fprintf(os.Stderr, "\r\033[K")
				return
			default:
				msg := fmt.Sprintf("Building with 🤖 %s...", modelName)
				fmt.Fprintf(os.Stderr, "\r%s %s", style.C(style.Cyan, spinnerFrames[i%len(spinnerFrames)]), msg)
				time.Sleep(80 * time.Millisecond)
				i++
			}
		}
	}()

	cvOut, letterOut, err = callAgentBuild(ctx, jobPosting, cv, letter, schemaPath)

	done <- true
	close(done)

	return cvOut, letterOut, err
}

// runBuildWithAgent executes the build command using the agent
// This mode is triggered when -m flag is used without --call-api-directly
func runBuildWithAgent(ctx context.Context, cfg *config.Config, issueNum string) error {
	// Get full model name from CVX_MODEL env var (already set to full API name)
	modelFullName := os.Getenv("CVX_MODEL")

	fmt.Printf("%s Building with 🤖 %s for issue %s\n",
		style.C(style.Green, "▶"), style.C(style.Cyan, modelFullName), style.C(style.Cyan, "#"+issueNum))

	// 1. Fetch job posting from GitHub
	issueBody, err := fetchIssueBody(cfg.GitHub.Repo, issueNum)
	if err != nil {
		return fmt.Errorf("error fetching issue: %w", err)
	}

	// 2. Read YAML files
	cvPath := cfg.CV.Source
	if cvPath == "" {
		cvPath = "src/cv.yaml"
	}
	letterPath := cfg.Letter.Source
	if letterPath == "" {
		letterPath = "src/letter.yaml"
	}

	cv, err := readCV(cvPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", cvPath, err)
	}

	letter, err := readLetter(letterPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", letterPath, err)
	}

	// 3. Read schema if available
	schemaPath := buildSchemaFlag
	if schemaPath == "" {
		schemaPath = cfg.CV.Schema
	}
	if schemaPath == "" {
		schemaPath = "schema/schema.json" // fallback default
	}

	// 4. Call agent with spinner
	cvOut, letterOut, err := callAgentWithSpinner(ctx, modelFullName, issueBody, cv, letter, schemaPath)
	if err != nil {
		return err
	}

	// 5. Write output files
	if err := writeCV(cvPath, cvOut, schemaPath); err != nil {
		return fmt.Errorf("failed to write %s: %w", cvPath, err)
	}
	fmt.Printf("%s Wrote %s\n", style.C(style.Green, "✓"), cvPath)

	if err := writeLetter(letterPath, letterOut, schemaPath); err != nil {
		return fmt.Errorf("failed to write %s: %w", letterPath, err)
	}
	fmt.Printf("%s Wrote %s\n", style.C(style.Green, "✓"), letterPath)

	return nil
}
