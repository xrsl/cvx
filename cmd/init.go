package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xrsl/cvx/pkg/ai"
	"github.com/xrsl/cvx/pkg/config"
	"github.com/xrsl/cvx/pkg/gh"
	"github.com/xrsl/cvx/pkg/project"
	"github.com/xrsl/cvx/pkg/style"
)

const defaultSchemaPath = ".github/ISSUE_TEMPLATE/job-ad-schema.yaml"

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize cvx configuration",
	Long: `Initialize cvx configuration file (cvx.toml).

Run this once per repository to set up cvx.`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	// Check if already initialized
	if _, err := os.Stat(config.Path()); err == nil {
		fmt.Printf("%s Already initialized\n", style.C(style.Green, "✓"))
		fmt.Printf("  Config: %s\n\n", style.C(style.Gray, config.Path()))
		return nil
	}

	reader := bufio.NewReader(os.Stdin)

	cfg, _ := config.Load()
	if cfg == nil {
		cfg = &config.Config{}
	}

	fmt.Printf("\n%s\n\n", style.C(style.Gray, "Press Enter to accept defaults shown in brackets."))

	// Step 1: Repository
	repo := cfg.GitHub.Repo
	if repo == "" {
		repo = inferRepo()
	}
	for {
		fmt.Printf("%s Repository ", style.C(style.Green, "?"))
		if repo != "" {
			fmt.Printf("%s: ", style.C(style.Cyan, "["+repo+"]"))
		} else {
			fmt.Printf("%s: ", style.C(style.Cyan, "[owner/repo]"))
		}

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" && repo != "" {
			fmt.Println()
			break
		} else if input != "" {
			repo = input
		} else {
			fmt.Println("  Repository is required")
			continue
		}

		parts := strings.Split(repo, "/")
		if len(parts) != 2 {
			fmt.Println("  Invalid format (expected owner/repo)")
			repo = cfg.GitHub.Repo
			continue
		}

		fmt.Print("  Checking... ")
		cli := gh.New()
		if _, err := cli.RepoView(repo, []string{"name"}); err != nil {
			fmt.Println("repository not found or no access")
			repo = cfg.GitHub.Repo
			continue
		}
		fmt.Printf("%s\n\n", style.C(style.Green, "✓"))
		break
	}
	cfg.GitHub.Repo = repo

	// Step 2: CLI Agent
	cfg.Agent.Default = chooseAgent(reader, buildAgentList(), cfg.Agent.Default)

	// Step 3: CV source path
	cvSource := cfg.CV.Source
	if cvSource == "" {
		cvSource = "src/cv.yaml"
	}
	fmt.Printf("%s CV source %s: ", style.C(style.Green, "?"), style.C(style.Cyan, "["+cvSource+"]"))
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input != "" {
		cvSource = input
	}
	cfg.CV.Source = cvSource
	if cfg.CV.Output == "" {
		cfg.CV.Output = "out/cv.pdf"
	}
	if cfg.CV.Schema == "" {
		cfg.CV.Schema = "schema/schema.json"
	}
	fmt.Println()

	// Step 4: Letter source path
	letterSource := cfg.Letter.Source
	if letterSource == "" {
		letterSource = "src/letter.yaml"
	}
	fmt.Printf("%s Letter source %s: ", style.C(style.Green, "?"), style.C(style.Cyan, "["+letterSource+"]"))
	input, _ = reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input != "" {
		letterSource = input
	}
	cfg.Letter.Source = letterSource
	if cfg.Letter.Output == "" {
		cfg.Letter.Output = "out/letter.pdf"
	}
	if cfg.Letter.Schema == "" {
		cfg.Letter.Schema = "schema/schema.json"
	}
	fmt.Println()

	// Step 5: Reference directory
	refPath := cfg.Paths.Reference
	if refPath == "" {
		refPath = "reference/"
	}
	fmt.Printf("%s Reference directory %s: ", style.C(style.Green, "?"), style.C(style.Cyan, "["+refPath+"]"))
	input, _ = reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input != "" {
		refPath = input
	}
	cfg.Paths.Reference = refPath
	fmt.Println()

	// Step 6: Job ad schema
	jobAdSchema := cfg.Schema.JobAd
	if jobAdSchema == "" {
		jobAdSchema = defaultSchemaPath
	}
	fmt.Printf("%s Job ad schema %s: ", style.C(style.Green, "?"), style.C(style.Cyan, "["+jobAdSchema+"]"))
	input, _ = reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input != "" {
		jobAdSchema = input
	}
	cfg.Schema.JobAd = jobAdSchema
	fmt.Println()

	// Step 7: GitHub Project
	if cfg.GitHub.Project == "" {
		fmt.Printf("%s GitHub Project %s: ", style.C(style.Green, "?"), style.C(style.Cyan, "(number to use existing, 'new' to create, enter to skip)"))
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		client := project.New(repo)

		if input == "new" {
			fmt.Printf("Creating project... ")
			proj, fields, err := client.Create("Job Applications", nil)
			if err != nil {
				fmt.Printf("\n  %s %v\n", style.C(style.Cyan, "Failed:"), err)
			} else {
				fmt.Printf("%s\n", style.C(style.Green, "✓"))
				saveProjectConfig(proj, fields, repo)
				fmt.Printf("  Project #%d created\n", proj.Number)
			}
		} else if projNum, err := strconv.Atoi(input); err == nil {
			fmt.Printf("Linking project #%d... ", projNum)
			projects, err := client.ListProjects()
			if err != nil {
				fmt.Printf("\n  %s %v\n", style.C(style.Cyan, "Failed:"), err)
			} else {
				var found *project.ProjectInfo
				for _, p := range projects {
					if p.Number == projNum {
						found = &p
						break
					}
				}
				if found == nil {
					fmt.Printf("\n  %s Project #%d doesn't exist\n", style.C(style.Cyan, "Not found:"), projNum)
				} else {
					fields, err := client.DiscoverFields(found.ID)
					if err != nil {
						fmt.Printf("\n  %s %v\n", style.C(style.Cyan, "Failed:"), err)
					} else {
						fmt.Printf("%s\n", style.C(style.Green, "✓"))
						saveProjectConfig(found, fields, repo)
						fmt.Printf("  Linked to \"%s\"\n", found.Title)
					}
				}
			}
		}
		fmt.Println()
	} else {
		fmt.Printf("%s GitHub Project %s linked\n\n", style.C(style.Green, "✓"), cfg.GitHub.Project)
	}

	// Save config
	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("\n%s Configuration saved to %s\n", style.C(style.Green, "✓"), config.Path())
	fmt.Printf("\n%s Next steps:\n", style.C(style.Blue, "→"))
	fmt.Printf("  %s    Add a job posting\n", style.C(style.Cyan, "cvx add <job-url>"))
	fmt.Printf("  %s  Build tailored CV/letter\n\n", style.C(style.Cyan, "cvx build <issue>"))
	return nil
}

type agentOption struct {
	name string
	note string
}

func saveProjectConfig(proj *project.ProjectInfo, fields map[string]project.FieldInfo, repo string) {
	// Extract owner from repo (owner/name)
	owner := ""
	if parts := strings.Split(repo, "/"); len(parts) == 2 {
		owner = parts[0]
	}

	cache := config.ProjectCache{
		ID:       proj.ID,
		Title:    proj.Title,
		Statuses: make(map[string]string),
		Fields:   config.FieldIDs{},
	}

	// Look for status field - prefer custom "Application Status" over default "Status"
	var statusField *project.FieldInfo
	if f, ok := fields["application_status"]; ok {
		statusField = &f
	} else if f, ok := fields["status"]; ok {
		statusField = &f
	}
	if statusField != nil {
		cache.Fields.Status = statusField.ID
		for _, opt := range statusField.Options {
			key := strings.ToLower(strings.ReplaceAll(opt.Name, " ", "_"))
			cache.Statuses[key] = opt.ID
		}
	}
	if f, ok := fields["company"]; ok {
		cache.Fields.Company = f.ID
	}
	if f, ok := fields["deadline"]; ok {
		cache.Fields.Deadline = f.ID
	}
	// Create returns "applied_date"; a linked project's "AppliedDate" field is found as "applieddate"
	for _, key := range []string{"applied_date", "applieddate"} {
		if f, ok := fields[key]; ok {
			cache.Fields.AppliedDate = f.ID
		}
	}

	_ = config.SaveProject(owner, proj.Number, cache)
}

func inferRepo() string {
	// Try git remote origin first
	if out, err := exec.Command("git", "remote", "get-url", "origin").Output(); err == nil {
		url := strings.TrimSpace(string(out))
		// Parse git@github.com:owner/repo.git or https://github.com/owner/repo.git
		url = strings.TrimSuffix(url, ".git")
		if strings.Contains(url, "github.com") {
			if strings.HasPrefix(url, "git@") {
				// git@github.com:owner/repo
				parts := strings.Split(url, ":")
				if len(parts) == 2 {
					return parts[1]
				}
			} else {
				// https://github.com/owner/repo
				parts := strings.Split(url, "github.com/")
				if len(parts) == 2 {
					return parts[1]
				}
			}
		}
	}

	// Fallback: gh user + current directory name
	cli := gh.New()
	user, err := cli.APIUser()
	if err != nil {
		return ""
	}
	username := strings.TrimSpace(user)

	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	dirname := filepath.Base(wd)

	return username + "/" + dirname
}

// chooseAgent asks which CLI agent to use; "" if none is installed
func chooseAgent(reader *bufio.Reader, agents []agentOption, currentAgent string) string {
	if len(agents) == 0 {
		fmt.Printf("%s No agent CLI found (claude, agy or codex)\n", style.C(style.Yellow, "⚠"))
		fmt.Printf("  Install one and run cvx init again, or use -m <model> with an API key\n\n")
		return ""
	}

	defaultAgent := agents[0].name
	if currentAgent == "" {
		currentAgent = defaultAgent
	}

	currentIdx := 0
	for i, a := range agents {
		if a.name == currentAgent {
			currentIdx = i
			break
		}
	}

	fmt.Printf("%s CLI Agent\n", style.C(style.Green, "?"))
	for i, a := range agents {
		marker := "   "
		if i == currentIdx {
			marker = "  " + style.C(style.Green, "→")
		}
		fmt.Printf("%s%s %s", marker, style.C(style.Cyan, fmt.Sprintf("%d)", i+1)), a.name)
		if a.note != "" {
			fmt.Printf(" %s", style.C(style.Gray, "("+a.note+")"))
		}
		fmt.Println()
	}
	fmt.Printf("\n  Choice %s: ", style.C(style.Cyan, fmt.Sprintf("[%d]", currentIdx+1)))

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	selectedAgent := currentAgent
	if input != "" {
		if idx, err := strconv.Atoi(input); err == nil && idx >= 1 && idx <= len(agents) {
			selectedAgent = agents[idx-1].name
		}
	}

	fmt.Printf("  Using %s\n\n", style.C(style.Cyan, selectedAgent))
	return selectedAgent
}

func buildAgentList() []agentOption {
	var agents []agentOption

	for _, name := range ai.SupportedAgents() {
		agents = append(agents, agentOption{name, ""})
	}

	return agents
}
