package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/spf13/cobra"

	"github.com/xrsl/cvx/pkg/ai"
	"github.com/xrsl/cvx/pkg/config"
	"github.com/xrsl/cvx/pkg/gh"
	"github.com/xrsl/cvx/pkg/project"
	"github.com/xrsl/cvx/pkg/schema"
	"github.com/xrsl/cvx/pkg/style"
	"github.com/xrsl/cvx/pkg/utils"
)

var (
	// add-specific flags (agentFlag and modelFlag are global in root.go)
	addRepoFlag            string
	addSchemaFlag          string
	addBodyFlag            string
	addFromJSONFlag        string
	addDryRunFlag          bool
	addCallAPIDirectlyFlag bool
)

var addCmd = &cobra.Command{
	Use:   "add [url]",
	Short: "Add a job application",
	Long: `Fetch job posting, extract details with AI, and create a GitHub issue.

Fields are extracted based on schema (GitHub issue template YAML).
Use --body to read job posting from a file instead of fetching URL.
Use --from-json to create issues from exported job CLI JSON.

Two modes (like cvx build):
  1. CLI agent (default): Uses claude/agy/codex CLI tools
  2. API mode (-m flag): Direct API access with specified model

Examples:
  cvx add https://company.com/job                 # CLI agent (default)
  cvx add https://company.com/job -m sonnet       # Claude API
  cvx add https://company.com/job -m helium       # Gemini API
  cvx add https://company.com/job -a agy          # Antigravity CLI agent
  cvx add https://company.com/job -a codex        # Codex CLI agent
  cvx add https://company.com/job --body          # Read from .cvx/body.md
  cvx add https://company.com/job --dry-run       # Extract only
  cvx add --from-json job.json                    # Create issues from job export`,
	Args: cobra.MaximumNArgs(1),
	RunE: runAdd,
}

func init() {
	// Note: -m and -a are global flags defined in root.go
	addCmd.Flags().BoolVar(&addCallAPIDirectlyFlag, "call-api-directly", false, "Deprecated: use -m flag instead")
	addCmd.Flags().StringVarP(&addRepoFlag, "repo", "r", "", "GitHub repo (overrides config)")
	addCmd.Flags().StringVarP(&addSchemaFlag, "schema", "s", "", "Schema file (overrides config)")
	addCmd.Flags().StringVarP(&addBodyFlag, "body", "b", "", "Read job posting from file (default: .cvx/body.md)")
	addCmd.Flags().StringVarP(&addFromJSONFlag, "from-json", "f", "", "Create issues from job CLI JSON export")
	addCmd.Flags().BoolVar(&addDryRunFlag, "dry-run", false, "Extract only, don't create issue")
	rootCmd.AddCommand(addCmd)
}

func log(format string, args ...any) {
	if !quiet {
		fmt.Printf(format+"\n", args...)
	}
}

func runAdd(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	// Load config
	cfg, _, err := config.LoadWithCache()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	// Resolve repo (flag > config)
	repo, err := resolveAddRepo(cfg)
	if err != nil {
		return err
	}

	// Resolve schema (flag > config > default)
	sch, err := resolveAddSchema(cfg)
	if err != nil {
		return err
	}

	// Handle --from-json mode (batch import from job CLI export)
	if addFromJSONFlag != "" {
		return runAddFromJSON(repo, sch)
	}

	// URL mode requires exactly 1 argument
	if len(args) == 0 {
		return fmt.Errorf("URL argument required (or use --from-json)")
	}
	url := args[0]

	// Resolve body file path if flag was used
	bodyPath := resolveAddBodyPath(cmd)

	// Get job text
	jobText, err := getJobText(ctx, url, bodyPath)
	if err != nil {
		return err
	}

	// Extract using AI - agent for -m flag, CLI for -a flag
	var data map[string]any
	if modelFlag != "" {
		// Agent mode (API)
		if err := setAgentModel(modelFlag); err != nil {
			return err
		}
		log("Extracting with agent (%s)...", modelFlag)
		data, err = extractWithAgent(ctx, sch, url, jobText)
	} else {
		// CLI agent mode
		var agent string
		agent, err = resolveAddCLIAgent(cfg)
		if err != nil {
			return err
		}
		log("Extracting with CLI agent (%s)...", agent)
		data, err = extractWithCLI(ctx, agent, sch, url, jobText)
	}
	if err != nil {
		return err
	}

	// Display result
	title := sch.GetTitle(data)
	printDynamicResult(title, data)

	if addDryRunFlag {
		log("Dry run - no issue created")
		return nil
	}

	// Create GitHub issue
	return createDynamicIssue(repo, sch, title, data)
}

// JobExport represents a job from the job CLI export JSON
type JobExport struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	Company       string `json:"company"`
	Location      string `json:"location"`
	Department    string `json:"department"`
	HiringManager string `json:"hiring_manager"`
	JobPostingURL string `json:"job_posting_url"`
	FullAd        string `json:"full_ad"`
	Deadline      string `json:"deadline"`
}

// runAddFromJSON creates GitHub issues from a job CLI export JSON file
func runAddFromJSON(repo string, sch *schema.Schema) error {
	// Read JSON file
	content, err := os.ReadFile(addFromJSONFlag)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", addFromJSONFlag, err)
	}

	// Parse JSON array
	var jobs []JobExport
	if err := json.Unmarshal(content, &jobs); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	if len(jobs) == 0 {
		return fmt.Errorf("no jobs found in %s", addFromJSONFlag)
	}

	log("Found %d job(s) in %s", len(jobs), addFromJSONFlag)

	// Process each job
	var created, failed int
	for i, job := range jobs {
		log("\n[%d/%d] Processing: %s @ %s", i+1, len(jobs), job.Title, job.Company)

		// Convert JobExport to map[string]any for schema compatibility
		// Field names now match between job CLI export and cvx schema
		data := map[string]any{
			"job_posting_url": job.JobPostingURL,
			"title":           job.Title,
			"company":         job.Company,
			"location":        job.Location,
			"department":      job.Department,
			"hiring_manager":  job.HiringManager,
			"full_ad":         job.FullAd,
			"deadline":        job.Deadline,
		}

		title := sch.GetTitle(data)
		printDynamicResult(title, data)

		if addDryRunFlag {
			log("  Dry run - skipped")
			continue
		}

		if err := createDynamicIssue(repo, sch, title, data); err != nil {
			fmt.Printf("  Error: %v\n", err)
			failed++
			continue
		}
		created++
	}

	if addDryRunFlag {
		log("\nDry run - no issues created (%d jobs)", len(jobs))
	} else {
		log("\nDone: %d created, %d failed", created, failed)
	}

	return nil
}

func resolveAddRepo(cfg *config.Config) (string, error) {
	repo := addRepoFlag
	if repo == "" {
		repo = cfg.GitHub.Repo
	}
	if repo == "" && !addDryRunFlag {
		return "", fmt.Errorf("no repo configured. Run: cvx init")
	}
	return repo, nil
}

func resolveAddCLIAgent(cfg *config.Config) (string, error) {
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

func resolveAddSchema(cfg *config.Config) (*schema.Schema, error) {
	schemaPath := addSchemaFlag
	if schemaPath == "" {
		schemaPath = cfg.Schema.JobAd
	}

	sch, err := schema.Load(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("schema error: %w", err)
	}

	return sch, nil
}

func resolveAddBodyPath(cmd *cobra.Command) string {
	if !cmd.Flags().Changed("body") {
		return ""
	}
	if addBodyFlag == "" {
		return filepath.Join(utils.CvxDir(), "body.md")
	}
	return addBodyFlag
}

func getJobText(ctx context.Context, url, bodyPath string) (string, error) {
	// Use body file if specified
	if bodyPath != "" {
		content, err := os.ReadFile(bodyPath)
		if err != nil {
			return "", fmt.Errorf("failed to read %s: %w", bodyPath, err)
		}
		if strings.TrimSpace(string(content)) == "" {
			return "", fmt.Errorf("%s is empty", bodyPath)
		}
		log("Using job posting from %s", bodyPath)
		return string(content), nil
	}

	log("Fetching %s", url)
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	req.Header.Set("User-Agent", "cvx/"+getVersion())

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch failed: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read failed: %w", err)
	}

	return cleanHTML(string(body))
}

func cleanHTML(html string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Remove unwanted elements
	doc.Find("script, style, nav, footer, header").Remove()

	// Extract text
	text := doc.Text()

	// Clean up whitespace
	lines := strings.Split(text, "\n")
	var cleaned []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}

	result := strings.Join(cleaned, "\n")
	log("Extracted %d chars (cleaned from HTML)", len(result))
	return result, nil
}

// extractWithAgent uses the pydantic-ai agent for extraction
func extractWithAgent(ctx context.Context, sch *schema.Schema, url, jobText string) (map[string]any, error) {
	schemaPrompt, _ := sch.GeneratePromptParts(url, jobText)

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
				msg := fmt.Sprintf("Extracting job details using 🤖 %s...", modelFlag)
				fmt.Fprintf(os.Stderr, "\r%s %s", style.C(style.Cyan, spinnerFrames[i%len(spinnerFrames)]), msg)
				time.Sleep(80 * time.Millisecond)
				i++
			}
		}
	}()

	data, err := callAgentExtract(ctx, jobText, url, schemaPrompt)

	done <- true
	close(done)

	if err != nil {
		return nil, fmt.Errorf("extraction failed: %w", err)
	}

	return data, nil
}

// extractWithCLI uses CLI agents (claude/agy/codex CLI) for extraction
func extractWithCLI(ctx context.Context, agent string, sch *schema.Schema, url, jobText string) (map[string]any, error) {
	client, err := ai.NewClient(agent)
	if err != nil {
		return nil, err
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
				msg := fmt.Sprintf("Extracting job details using 🤖 %s...", agent)
				fmt.Fprintf(os.Stderr, "\r%s %s", style.C(style.Cyan, spinnerFrames[i%len(spinnerFrames)]), msg)
				time.Sleep(80 * time.Millisecond)
				i++
			}
		}
	}()

	var resp string

	// Use prompt caching if client supports it (Claude API)
	if cachingClient, ok := client.(ai.CachingClient); ok {
		systemPrompt, userPrompt := sch.GeneratePromptParts(url, jobText)
		resp, err = cachingClient.GenerateContentWithSystem(ctx, systemPrompt, userPrompt)
	} else {
		prompt := sch.GeneratePrompt(url, jobText)
		resp, err = client.GenerateContent(ctx, prompt)
	}

	done <- true
	close(done)

	if err != nil {
		return nil, fmt.Errorf("extraction failed: %w", err)
	}

	// Clean markdown code blocks
	resp = strings.TrimSpace(resp)
	resp = strings.TrimPrefix(resp, "```json")
	resp = strings.TrimPrefix(resp, "```")
	resp = strings.TrimSpace(resp)
	resp = strings.TrimSuffix(resp, "```")
	resp = strings.TrimSpace(resp)

	var data map[string]any
	if err := json.Unmarshal([]byte(resp), &data); err != nil {
		return nil, fmt.Errorf("parse failed: %w\nResponse: %s", err, resp)
	}

	return data, nil
}

func printDynamicResult(title string, data map[string]any) {
	company := data["company"]
	location := data["location"]

	fmt.Printf("\n%s", style.C(style.Green, title))
	if company != nil {
		fmt.Printf(" @ %s", style.C(style.Cyan, fmt.Sprintf("%v", company)))
	}
	if location != nil {
		fmt.Printf(" (%v)", location)
	}
	fmt.Println()
}

func createDynamicIssue(repo string, sch *schema.Schema, title string, data map[string]any) error {
	body := sch.BuildIssueBody(data)

	cli := gh.New()
	output, err := cli.IssueCreate(repo, title, body)
	if err != nil {
		return err
	}

	issueURL := strings.TrimSpace(output)
	fmt.Printf("%s%s\n", style.Success("Created"), issueURL)

	// Add to project if configured
	_, projectCache, _ := config.LoadWithCache()
	if projectCache != nil && projectCache.ID != "" {
		if err := addToProject(projectCache, repo, issueURL, data); err != nil {
			fmt.Printf("Warning: Could not add to project: %v\n", err)
		}
	}

	return nil
}

func addToProject(proj *config.ProjectCache, repo, issueURL string, data map[string]any) error {
	// Extract issue number from URL
	re := regexp.MustCompile(`/issues/(\d+)$`)
	matches := re.FindStringSubmatch(issueURL)
	if len(matches) < 2 {
		return fmt.Errorf("could not extract issue number from URL")
	}
	issueNum := 0
	if _, err := fmt.Sscanf(matches[1], "%d", &issueNum); err != nil {
		return fmt.Errorf("failed to parse issue number: %w", err)
	}

	client := project.New(repo)

	// Get issue node ID
	nodeID, err := client.GetIssueNodeID(issueNum)
	if err != nil {
		return fmt.Errorf("failed to get issue node ID: %w", err)
	}

	// Add to project
	itemID, err := client.AddItem(proj.ID, nodeID)
	if err != nil {
		return fmt.Errorf("failed to add to project: %w", err)
	}

	fmt.Printf("%s%s\n", style.Success("Added to project"), proj.Title)

	// Set Company field
	company := ""
	if c, ok := data["company"].(string); ok && c != "" && proj.Fields.Company != "" {
		company = c
		if err := client.SetTextField(proj.ID, itemID, proj.Fields.Company, company); err != nil {
			log("Warning: Could not set company field: %v", err)
		}
	}

	// Set Deadline field (default +7 days if not provided)
	deadline := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	if d, ok := data["deadline"].(string); ok && d != "" {
		deadline = d
	}
	if proj.Fields.Deadline != "" {
		if err := client.SetDateField(proj.ID, itemID, proj.Fields.Deadline, deadline); err != nil {
			log("Warning: Could not set deadline field: %v", err)
		}
	}

	// Set initial status to "To be Applied"
	if proj.Fields.Status != "" {
		if statusID, ok := proj.Statuses["to_be_applied"]; ok {
			if err := client.SetStatusField(proj.ID, itemID, proj.Fields.Status, statusID); err != nil {
				log("Warning: Could not set status field: %v", err)
			}
		}
	}

	// Print fields that were set
	fmt.Printf("%scompany, deadline: %s\n", style.Success("Set fields"), deadline)

	return nil
}
