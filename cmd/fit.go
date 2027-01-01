package cmd

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/spf13/cobra"

	"github.com/xrsl/cvx/pkg/ai"
	"github.com/xrsl/cvx/pkg/config"
	"github.com/xrsl/cvx/pkg/gh"
	"github.com/xrsl/cvx/pkg/style"
	"github.com/xrsl/cvx/pkg/utils"
	"github.com/xrsl/cvx/pkg/workflow"
)

var (
	// fit-specific flags (agentFlag and modelFlag are global in root.go)
	fitContextFlag         string
	fitPostAsCommentFlag   bool
	fitCallAPIDirectlyFlag bool
)

var fitCmd = &cobra.Command{
	Use:   "fit <issue-number-or-url>",
	Short: "Assess how well your CV fits a job",
	Long: `Assess how well your CV fits a job and get strategic career advice.

Takes a GitHub issue number or job posting URL and analyzes
how well your CV matches the position.

Two modes (like cvx build):
  1. CLI agent (default): Uses claude/agy/codex CLI tools
  2. API mode (-m flag): Direct API access with specified model

Examples:
  cvx fit 42                       # CLI agent (default)
  cvx fit 42 -m sonnet             # Claude API
  cvx fit 42 -m helium             # Gemini API
  cvx fit 42 -a agy                # Antigravity CLI agent
  cvx fit 42 -a codex              # Codex CLI agent
  cvx fit 42 --post-as-comment     # Post analysis as comment
  cvx fit 42 -c "Focus on backend" # Add context`,
	Args: cobra.ExactArgs(1),
	RunE: runFit,
}

func init() {
	// Note: -m and -a are global flags defined in root.go
	fitCmd.Flags().BoolVar(&fitCallAPIDirectlyFlag, "call-api-directly", false, "Deprecated: use -m flag instead")
	fitCmd.Flags().StringVarP(&fitContextFlag, "context", "c", "", "Additional context for analysis")
	fitCmd.Flags().BoolVar(&fitPostAsCommentFlag, "post-as-comment", false, "Post analysis to GitHub issue as comment")
	rootCmd.AddCommand(fitCmd)
}

func runFit(cmd *cobra.Command, args []string) error {
	target := args[0]

	// Load config
	cfg, _, err := config.LoadWithCache()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	// Check if target is URL or issue number
	isURL := strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://")

	ctx := cmd.Context()

	// Use agent when -m flag is set
	if modelFlag != "" {
		if err := setAgentModel(modelFlag); err != nil {
			return err
		}
		if isURL {
			return runFitURLWithAgent(ctx, cfg, target)
		}
		return runFitIssueWithAgent(ctx, cfg, target)
	}

	// CLI agent mode
	agent, err := resolveFitCLIAgent(cfg)
	if err != nil {
		return err
	}

	if isURL {
		return runFitURL(ctx, cfg, agent, target)
	}
	return runFitIssue(ctx, cfg, agent, target)
}

func resolveFitCLIAgent(cfg *config.Config) (string, error) {
	if agentFlag != "" {
		if !ai.IsAgentSupported(agentFlag) {
			return "", fmt.Errorf("unsupported CLI agent: %s (supported: claude, agy, codex). Use -m for API access", agentFlag)
		}
		return agentFlag, nil
	}
	if cfg.Agent.Default != "" {
		return cfg.Agent.Default, nil
	}
	return "", fmt.Errorf("no CLI agent configured. Run: cvx init, or use -m for API access")
}

// runFitURLWithAgent runs fit for URL using agent
func runFitURLWithAgent(ctx context.Context, cfg *config.Config, url string) error {
	if fitPostAsCommentFlag {
		fmt.Println("Warning: --post-as-comment flag is not supported for URL-based analysis")
		fmt.Println("Create an issue first, then run 'cvx fit <issue-number> --post-as-comment'")
	}

	fmt.Printf("Running analysis with agent (%s) for: %s\n", modelFlag, url)

	workflowPrompt, _, err := buildFitPromptParts(cfg, url, "")
	if err != nil {
		return err
	}

	result, err := runFitWithAgent(ctx, workflowPrompt, url, "", fitContextFlag)
	if err != nil {
		return err
	}

	// Display result
	fmt.Println("\nMatch Analysis:")
	fmt.Println(result)

	// Save to file
	filename := sanitizeFilename(url) + ".md"
	matchPath := filepath.Join(utils.CvxDir(), "matches", filename)
	if err := os.MkdirAll(filepath.Dir(matchPath), 0o755); err != nil {
		return fmt.Errorf("failed to create matches directory: %w", err)
	}
	if err := os.WriteFile(matchPath, []byte(result), 0o644); err != nil {
		fmt.Printf("Warning: Could not save analysis: %v\n", err)
	} else {
		fmt.Printf("\n%s%s\n", style.Success("Analysis saved to"), matchPath)
	}

	return nil
}

// runFitIssueWithAgent runs fit for issue using agent
func runFitIssueWithAgent(ctx context.Context, cfg *config.Config, issueNum string) error {
	matchPath := filepath.Join(utils.CvxDir(), "matches", issueNum+".md")

	// Handle --post-as-comment flag
	if fitPostAsCommentFlag {
		// Check if analysis exists
		content, err := os.ReadFile(matchPath)
		if err != nil && os.IsNotExist(err) {
			// Create analysis first
			fmt.Printf("No existing analysis found, creating new analysis for issue #%s...\n", issueNum)
			if err := runFitIssueAnalysisWithAgent(ctx, cfg, issueNum, matchPath); err != nil {
				return err
			}
			content, err = os.ReadFile(matchPath)
			if err != nil {
				return fmt.Errorf("error reading analysis: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("error reading %s: %w", matchPath, err)
		}

		// Post as comment
		fmt.Printf("Posting analysis to issue #%s...\n", issueNum)
		cli := gh.New()
		if err := cli.IssueComment(cfg.GitHub.Repo, issueNum, string(content)); err != nil {
			return fmt.Errorf("error posting comment: %w", err)
		}
		fmt.Printf("%sissue #%s\n", style.Success("Analysis posted as comment to"), issueNum)
		return nil
	}

	// Run analysis
	return runFitIssueAnalysisWithAgent(ctx, cfg, issueNum, matchPath)
}

func runFitIssueAnalysisWithAgent(ctx context.Context, cfg *config.Config, issueNum, matchPath string) error {
	// Fetch issue body for context
	issueBody, err := fetchIssueBody(cfg.GitHub.Repo, issueNum)
	if err != nil {
		return fmt.Errorf("error fetching issue: %w", err)
	}

	fmt.Printf("Running analysis with agent (%s) for issue #%s...\n", modelFlag, issueNum)

	workflowPrompt, _, err := buildFitPromptParts(cfg, "", issueBody)
	if err != nil {
		return err
	}

	result, err := runFitWithAgent(ctx, workflowPrompt, issueBody, "", fitContextFlag)
	if err != nil {
		return err
	}

	// Save output
	_ = os.MkdirAll(filepath.Dir(matchPath), 0o755)
	if err := os.WriteFile(matchPath, []byte(result), 0o644); err != nil {
		fmt.Printf("Warning: Could not save analysis: %v\n", err)
	} else {
		fmt.Printf("%s%s\n", style.Success("Analysis saved to"), matchPath)
	}

	fmt.Println("\nMatch Analysis:")
	fmt.Println(result)

	return nil
}

func runFitWithAgent(ctx context.Context, workflowPrompt, jobPosting, cvContent, ctxStr string) (string, error) {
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
				msg := fmt.Sprintf("Analyzing job match using 🤖 %s...", modelFlag)
				fmt.Fprintf(os.Stderr, "\r%s %s", style.C(style.Cyan, spinnerFrames[i%len(spinnerFrames)]), msg)
				time.Sleep(80 * time.Millisecond)
				i++
			}
		}
	}()

	result, err := callAgentFit(ctx, jobPosting, cvContent, workflowPrompt, ctxStr)

	done <- true
	close(done)

	return result, err
}

func runFitURL(ctx context.Context, cfg *config.Config, agent, url string) error {
	if fitPostAsCommentFlag {
		fmt.Println("Warning: --post-as-comment flag is not supported for URL-based analysis")
		fmt.Println("Create an issue first, then run 'cvx fit <issue-number> --post-as-comment'")
	}

	fmt.Printf("Running analysis for: %s\n", url)

	var result string

	// Use API client with caching when agent is not CLI-based
	if !ai.IsAgentCLI(cfg.Agent.Default) {
		systemPrompt, userPrompt, err := buildFitPromptParts(cfg, url, "")
		if err != nil {
			return err
		}
		if fitContextFlag != "" {
			userPrompt = fmt.Sprintf("%s\n\nAdditional context: %s", userPrompt, fitContextFlag)
		}

		result, err = runFitWithAPI(ctx, cfg.Agent.Default, systemPrompt, userPrompt)
		if err != nil {
			return err
		}
	} else {
		// CLI agent path
		prompt, err := buildFitPrompt(cfg, url, "")
		if err != nil {
			return err
		}
		if fitContextFlag != "" {
			prompt = fmt.Sprintf("%s\n\nAdditional context: %s", prompt, fitContextFlag)
		}

		args := buildCLIArgs(agent, prompt, "", false)
		spinnerMsg := fmt.Sprintf("Analyzing job posting using 🤖 %s...", agent)
		output, err := runAgentWithSpinner(agent, args, spinnerMsg)
		if err != nil {
			return fmt.Errorf("agent error: %w", err)
		}

		var sessionID string
		result, sessionID = parseAgentOutput(agent, output)

		// Clean up session (one-off analysis)
		if sessionID != "" {
			cleanupSession(agent, sessionID)
		}
	}

	// Display result
	fmt.Println("\nMatch Analysis:")
	fmt.Println(result)

	// Save to file
	filename := sanitizeFilename(url) + ".md"
	matchPath := filepath.Join(utils.CvxDir(), "matches", filename)
	if err := os.MkdirAll(filepath.Dir(matchPath), 0o755); err != nil {
		return fmt.Errorf("failed to create matches directory: %w", err)
	}
	if err := os.WriteFile(matchPath, []byte(result), 0o644); err != nil {
		fmt.Printf("Warning: Could not save analysis: %v\n", err)
	} else {
		fmt.Printf("\n%s%s\n", style.Success("Analysis saved to"), matchPath)
	}

	return nil
}

// runFitWithAPI runs analysis using API client with caching
func runFitWithAPI(ctx context.Context, agent, systemPrompt, userPrompt string) (string, error) {
	client, err := ai.NewClient(agent)
	if err != nil {
		return "", fmt.Errorf("error creating AI client: %w", err)
	}
	defer client.Close()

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
				msg := fmt.Sprintf("Analyzing job match using 🤖 %s...", agent)
				fmt.Fprintf(os.Stderr, "\r%s %s", style.C(style.Cyan, spinnerFrames[i%len(spinnerFrames)]), msg)
				time.Sleep(80 * time.Millisecond)
				i++
			}
		}
	}()

	var result string

	// Use caching if supported
	if cachingClient, ok := client.(ai.CachingClient); ok {
		result, err = cachingClient.GenerateContentWithSystem(ctx, systemPrompt, userPrompt)
	} else {
		// Fall back to regular prompt
		prompt := systemPrompt + "\n\n" + userPrompt
		result, err = client.GenerateContent(ctx, prompt)
	}

	done <- true
	close(done)

	return result, err
}

func runFitIssue(ctx context.Context, cfg *config.Config, agent, issueNum string) error {
	sessionKey := issueNum
	matchPath := filepath.Join(utils.CvxDir(), "matches", issueNum+".md")

	// Check for existing session
	sessionID, hasSession := getSession(agent, sessionKey)

	// Handle --post-as-comment flag
	if fitPostAsCommentFlag {
		// Check if analysis exists
		content, err := os.ReadFile(matchPath)
		if err != nil && os.IsNotExist(err) {
			// Create analysis first
			fmt.Printf("No existing analysis found, creating new analysis for issue #%s...\n", issueNum)
			if err := runFitAnalysis(ctx, cfg, agent, issueNum, sessionKey, hasSession, sessionID); err != nil {
				return err
			}
			content, err = os.ReadFile(matchPath)
			if err != nil {
				return fmt.Errorf("error reading analysis: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("error reading %s: %w", matchPath, err)
		}

		// Post as comment
		fmt.Printf("Posting analysis to issue #%s...\n", issueNum)
		cli := gh.New()
		if err := cli.IssueComment(cfg.GitHub.Repo, issueNum, string(content)); err != nil {
			return fmt.Errorf("error posting comment: %w", err)
		}
		fmt.Printf("%sissue #%s\n", style.Success("Analysis posted as comment to"), issueNum)
		return nil
	}

	// Run analysis
	return runFitAnalysis(ctx, cfg, agent, issueNum, sessionKey, hasSession, sessionID)
}

func runFitAnalysis(ctx context.Context, cfg *config.Config, agent, issueNum, sessionKey string, hasSession bool, sessionID string) error {
	// Fetch issue body for context
	issueBody, err := fetchIssueBody(cfg.GitHub.Repo, issueNum)
	if err != nil {
		return fmt.Errorf("error fetching issue: %w", err)
	}

	var result string

	// Use API client with caching when agent is not CLI-based
	if !ai.IsAgentCLI(cfg.Agent.Default) {
		fmt.Printf("Running analysis for issue #%s...\n", issueNum)

		systemPrompt, userPrompt, err := buildFitPromptParts(cfg, "", issueBody)
		if err != nil {
			return err
		}
		if fitContextFlag != "" {
			userPrompt = fmt.Sprintf("%s\n\nAdditional context: %s", userPrompt, fitContextFlag)
		}

		result, err = runFitWithAPI(ctx, cfg.Agent.Default, systemPrompt, userPrompt)
		if err != nil {
			return err
		}
	} else {
		// CLI agent path with session support
		prompt, err := buildFitPrompt(cfg, "", issueBody)
		if err != nil {
			return err
		}

		if fitContextFlag != "" {
			prompt = fmt.Sprintf("%s\n\nAdditional context: %s", prompt, fitContextFlag)
		}

		args := buildCLIArgs(agent, prompt, sessionID, hasSession)
		if hasSession {
			if fitContextFlag != "" {
				fmt.Printf("Resuming session for issue #%s with new context...\n", issueNum)
			} else {
				fmt.Printf("Resuming existing session for issue #%s...\n", issueNum)
			}
		} else {
			noteOtherSession(agent, sessionKey, issueNum)
			fmt.Printf("Running analysis for issue #%s...\n", issueNum)
		}

		// Build spinner message with agent name and model
		spinnerMsg := fmt.Sprintf("Analyzing job match using 🤖 %s...", agent)

		output, err := runAgentWithSpinner(agent, args, spinnerMsg)
		if err != nil {
			return fmt.Errorf("agent error: %w", err)
		}

		// Debug: print raw output
		if os.Getenv("CVX_DEBUG") != "" {
			fmt.Printf("\n=== RAW OUTPUT ===\n%s\n=== END RAW OUTPUT ===\n", string(output))
		}

		var newSessionID string
		result, newSessionID = parseAgentOutput(agent, output)

		// Save session if new
		if !hasSession && newSessionID != "" {
			if err := saveSession(agent, sessionKey, newSessionID); err != nil {
				fmt.Printf("Warning: Could not save session: %v\n", err)
			} else {
				fmt.Printf("%sUse 'cvx fit %s -c \"context\"' to continue.\n",
					style.Success("Session saved"), issueNum)
			}
		}
	}

	// Save output
	matchPath := filepath.Join(utils.CvxDir(), "matches", issueNum+".md")
	_ = os.MkdirAll(filepath.Dir(matchPath), 0o755)
	if err := os.WriteFile(matchPath, []byte(result), 0o644); err != nil {
		fmt.Printf("Warning: Could not save analysis: %v\n", err)
	} else {
		fmt.Printf("%s%s\n", style.Success("Analysis saved to"), matchPath)
	}

	fmt.Println("\nMatch Analysis:")
	fmt.Println(result)

	return nil
}

func buildFitPrompt(cfg *config.Config, url, issueBody string) (string, error) {
	system, user, err := buildFitPromptParts(cfg, url, issueBody)
	if err != nil {
		return "", err
	}
	return system + "\n\n" + user, nil
}

// buildFitPromptParts returns the prompt split for caching:
// - system: workflow template with paths (cacheable)
// - user: job content + context (variable)
func buildFitPromptParts(cfg *config.Config, url, issueBody string) (system, user string, err error) {
	// Load workflow
	workflowContent, err := workflow.LoadFit()
	if err != nil {
		return "", "", fmt.Errorf("error loading workflow: %w", err)
	}

	// Substitute config paths
	tmpl, err := template.New("match").Parse(workflowContent)
	if err != nil {
		return "", "", fmt.Errorf("error parsing workflow template: %w", err)
	}

	data := struct {
		CVYAMLPath    string
		ReferencePath string
	}{
		CVYAMLPath:    cfg.CV.Source,
		ReferencePath: cfg.Paths.Reference,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", "", fmt.Errorf("error executing workflow template: %w", err)
	}

	system = buf.String()

	// Build user part with job content
	if url != "" {
		user = fmt.Sprintf("## Job Posting URL\n%s", url)
	} else if issueBody != "" {
		user = fmt.Sprintf("## Job Posting Content\n%s", issueBody)
	}

	return system, user, nil
}

func fetchIssueBody(repo, issueNum string) (string, error) {
	cli := gh.New()
	output, err := cli.IssueViewByStr(repo, issueNum, []string{"body"})
	if err != nil {
		return "", err
	}

	var result struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return "", err
	}

	return result.Body, nil
}

// Session management

// sessionFile names a session per agent, since agents cannot resume each other's.
// Claude's has no agent in it: those files predate the other agents.
func sessionFile(agent, key string) string {
	name, _, _ := strings.Cut(agent, ":")
	if name != "claude" {
		key += "." + name
	}
	return filepath.Join(utils.CvxDir(), "sessions", key+".sid")
}

func getSession(agent, key string) (string, bool) {
	content, err := os.ReadFile(sessionFile(agent, key))
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(content)), true
}

func saveSession(agent, key, sessionID string) error {
	// Ensure .cvx/.gitignore exists
	_ = utils.EnsureCvxGitignore()

	_ = os.MkdirAll(filepath.Join(utils.CvxDir(), "sessions"), 0o755)
	return os.WriteFile(sessionFile(agent, key), []byte(sessionID), 0o644)
}

// noteOtherSession says so when a new session starts although another agent has one
func noteOtherSession(agent, key, issueNum string) {
	for _, other := range []string{"claude", "agy", "codex"} {
		if _, ok := getSession(other, key); ok {
			fmt.Printf("%s #%s has a %s session, which %s cannot resume; starting a new one (-a %s continues the old)\n",
				style.C(style.Yellow, "⚠"), issueNum, other, agent, other)
		}
	}
}

// agentCommand runs a CLI agent; "claude:opus" means claude with --model opus
func agentCommand(agent string, args ...string) *exec.Cmd {
	name, model, _ := strings.Cut(agent, ":")
	if model != "" {
		args = append(args, "--model", model) // last: codex wants it after its subcommand
	}
	return exec.Command(name, args...)
}

func isAgy(agent string) bool {
	return agent == "agy" || strings.HasPrefix(agent, "agy:")
}

func isCodex(agent string) bool {
	return agent == "codex" || strings.HasPrefix(agent, "codex:")
}

// mostRecentCodexSession finds the newest session of this folder: codex files them by date,
// as sessions/YYYY/MM/DD/rollout-<time>-<id>.jsonl, and names the folder in the first line.
func mostRecentCodexSession(home, wd string) string {
	root := cmp.Or(os.Getenv("CODEX_HOME"), filepath.Join(home, ".codex"))
	files, _ := filepath.Glob(filepath.Join(root, "sessions", "*", "*", "*", "rollout-*.jsonl"))
	for _, path := range slices.Backward(files) { // Glob sorts, so the newest is last
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		var meta struct {
			Payload struct {
				ID  string `json:"id"`
				Cwd string `json:"cwd"`
			} `json:"payload"`
		}
		err = json.NewDecoder(f).Decode(&meta)
		_ = f.Close()
		if err == nil && meta.Payload.Cwd == wd {
			return meta.Payload.ID
		}
	}
	return ""
}

var notAlphanumeric = regexp.MustCompile(`[^a-zA-Z0-9]`)

// claudeProject is the folder name Claude files a directory's sessions under
func claudeProject(dir string) string {
	return notAlphanumeric.ReplaceAllString(dir, "-")
}

func getMostRecentAgentSession(agent string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	wd, err := os.Getwd()
	if err != nil {
		return ""
	}

	if isAgy(agent) {
		// agy records the last conversation of each folder
		data, err := os.ReadFile(filepath.Join(home, ".gemini", "antigravity-cli", "cache", "last_conversations.json"))
		if err != nil {
			return ""
		}
		var last map[string]string
		if err := json.Unmarshal(data, &last); err != nil {
			return ""
		}
		return last[wd]
	}

	if isCodex(agent) {
		return mostRecentCodexSession(home, wd)
	}

	// Claude uses ~/.claude/projects/{slug}/
	sessionDir := filepath.Join(home, ".claude", "projects", claudeProject(wd))
	fileExt := ".jsonl"

	entries, err := os.ReadDir(sessionDir)
	if err != nil {
		return ""
	}

	var mostRecentFile string
	var mostRecentTime time.Time

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), fileExt) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(mostRecentTime) {
			mostRecentTime = info.ModTime()
			mostRecentFile = entry.Name()
		}
	}

	if mostRecentFile == "" {
		return ""
	}

	return strings.TrimSuffix(mostRecentFile, fileExt)
}

func cleanupSession(agent, sessionID string) {
	if isAgy(agent) {
		_ = exec.Command("agy", "conversations", "clean", "--yes", sessionID).Run()
	} else if isCodex(agent) {
		_ = exec.Command("codex", "delete", "--force", sessionID).Run()
	} else {
		// Claude session cleanup
		home, _ := os.UserHomeDir()
		wd, _ := os.Getwd()
		sessionFile := filepath.Join(home, ".claude", "projects", claudeProject(wd), sessionID+".jsonl")
		_ = os.Remove(sessionFile)
	}
}

// buildCLIArgs constructs the arguments for one answer as JSON; claude and agy share theirs
func buildCLIArgs(agent, prompt, sessionID string, hasSession bool) []string {
	if isCodex(agent) {
		if hasSession && sessionID != "" {
			return []string{"exec", "resume", "--json", "--skip-git-repo-check", sessionID, prompt}
		}
		return []string{"exec", "--json", "--skip-git-repo-check", prompt}
	}

	args := []string{"-p", prompt, "--output-format", "json"}

	// Resume flag
	if hasSession && sessionID != "" {
		args = append(args, "--resume", sessionID)
	}

	return args
}

// Agent execution
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func runAgentWithSpinner(agent string, args []string, message string) ([]byte, error) {
	cmd := agentCommand(agent, args...)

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
				fmt.Fprintf(os.Stderr, "\r%s %s", style.C(style.Cyan, spinnerFrames[i%len(spinnerFrames)]), message)
				time.Sleep(80 * time.Millisecond)
				i++
			}
		}
	}()

	output, err := cmd.CombinedOutput()

	done <- true
	close(done)

	if err != nil && isCodex(agent) {
		if _, _, failure := ai.ParseCodexOutput(output); failure != "" {
			return output, fmt.Errorf("codex: %s", failure)
		}
	}
	return output, err
}

func parseAgentOutput(agent string, output []byte) (result string, sessionID string) {
	if isCodex(agent) {
		result, sessionID, _ = ai.ParseCodexOutput(output)
		return result, sessionID
	}

	// Try to extract JSON
	str := string(output)
	start := strings.Index(str, "{")
	end := strings.LastIndex(str, "}")

	if start == -1 || end == -1 || end <= start {
		return str, ""
	}

	jsonStr := str[start : end+1]

	var parsed struct {
		SessionID      string `json:"session_id"`
		Result         string `json:"result"`
		ConversationID string `json:"conversation_id"` // agy's session_id
		Response       string `json:"response"`        // agy uses "response" instead of "result"
	}

	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		return str, ""
	}

	// Try response field first (agy), then result field (claude)
	resultText := parsed.Response
	if resultText == "" {
		resultText = parsed.Result
	}

	return resultText, cmp.Or(parsed.SessionID, parsed.ConversationID)
}

func sanitizeFilename(s string) string {
	// Remove protocol
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")

	// Replace problematic characters
	replacer := strings.NewReplacer(
		"/", "-",
		"\\", "-",
		":", "",
		"?", "",
		"*", "",
		"\"", "",
		"<", "",
		">", "",
		"|", "",
		" ", "-",
	)
	s = replacer.Replace(s)

	// Remove multiple consecutive hyphens
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}

	// Trim and limit length
	s = strings.Trim(s, "-")
	if len(s) > 100 {
		s = s[:100]
	}

	return s
}
