package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xrsl/cvx/pkg/config"
	"github.com/xrsl/cvx/pkg/gh"
	"github.com/xrsl/cvx/pkg/style"
)

var (
	viewLetterFlag bool
	viewCVFlag     bool
)

var viewCmd = &cobra.Command{
	Use:   "view <issue-number>",
	Short: "View submitted application documents",
	Long: `Open submitted CV or cover letter for a job application.

Finds the git tag for the issue and extracts the PDF documents
that were submitted with the application.

By default, opens the combined PDF (CV + letter) if available,
otherwise falls back to CV only.

Shows the PDF in the terminal with tdf if it is installed, otherwise
opens it with the system viewer.

Examples:
  cvx view 42              # Open combined or CV
  cvx view 42 -l           # Open cover letter
  cvx view 42 -c           # Open CV only`,
	Args: cobra.ExactArgs(1),
	RunE: runView,
}

func init() {
	viewCmd.Flags().BoolVarP(&viewLetterFlag, "letter", "l", false, "Open cover letter")
	viewCmd.Flags().BoolVarP(&viewCVFlag, "cv", "c", false, "Open CV only")
	rootCmd.AddCommand(viewCmd)
}

func runView(cmd *cobra.Command, args []string) error {
	issueNum := args[0]

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	// Find tag for this issue
	gitCmd := exec.Command("git", "tag")
	output, err := gitCmd.Output()
	if err != nil {
		return fmt.Errorf("error listing tags: %w", err)
	}

	tags := strings.Split(strings.TrimSpace(string(output)), "\n")
	var foundTag string
	prefix := issueNum + "-"

	for _, tag := range tags {
		if strings.HasPrefix(tag, prefix) {
			foundTag = tag
			break
		}
	}

	if foundTag == "" {
		return fmt.Errorf("no tag found for issue #%s (application not yet submitted?)", issueNum)
	}

	// Fetch issue details
	cli := gh.New()
	issueNumInt, _ := strconv.Atoi(issueNum)
	issueData, err := cli.IssueView(cfg.GitHub.Repo, issueNumInt, []string{"title", "body"})
	if err != nil {
		return fmt.Errorf("error fetching issue #%s: %w", issueNum, err)
	}

	var issue struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}

	if err := json.Unmarshal(issueData, &issue); err != nil {
		return fmt.Errorf("error parsing issue: %w", err)
	}

	// Extract company from body
	company := extractCompany(issue.Body)

	// Determine document type and path
	var gitPath, tmpPath, docType string

	exists := func(path string) bool {
		cmd := exec.Command("git", "show", fmt.Sprintf("%s:%s", foundTag, path))
		return cmd.Run() == nil
	}

	if viewLetterFlag {
		docType = "letter"
		if exists("out/letter.pdf") {
			gitPath = fmt.Sprintf("%s:out/letter.pdf", foundTag)
		} else {
			gitPath = fmt.Sprintf("%s:build/letter.pdf", foundTag)
		}
	} else if viewCVFlag {
		docType = "cv"
		if exists("out/cv.pdf") {
			gitPath = fmt.Sprintf("%s:out/cv.pdf", foundTag)
		} else {
			gitPath = fmt.Sprintf("%s:build/cv.pdf", foundTag)
		}
	} else {
		// Try combined first, fallback to cv
		// Priority: out/combined -> build/combined -> out/cv -> build/cv
		if exists("out/combined.pdf") {
			gitPath = fmt.Sprintf("%s:out/combined.pdf", foundTag)
			docType = "combined"
		} else if exists("build/combined.pdf") {
			gitPath = fmt.Sprintf("%s:build/combined.pdf", foundTag)
			docType = "combined"
		} else if exists("out/cv.pdf") {
			gitPath = fmt.Sprintf("%s:out/cv.pdf", foundTag)
			docType = "cv"
		} else {
			gitPath = fmt.Sprintf("%s:build/cv.pdf", foundTag)
			docType = "cv"
		}
	}

	tmpPath = fmt.Sprintf("/tmp/%s-%s.pdf", issueNum, docType)

	// Extract PDF from git
	extractCmd := exec.Command("git", "show", gitPath)
	pdfData, err := extractCmd.Output()
	if err != nil {
		return fmt.Errorf("error extracting %s PDF: %w", docType, err)
	}

	if err := os.WriteFile(tmpPath, pdfData, 0o644); err != nil {
		return fmt.Errorf("error writing PDF: %w", err)
	}

	if err := openPDF(tmpPath); err != nil {
		return err
	}

	// Print formatted message
	if company != "" {
		fmt.Printf("Opened %s submitted to %s for %s\n",
			docType,
			style.C(style.Cyan, company),
			style.C(style.Green, issue.Title))
	} else {
		fmt.Printf("Opened %s submitted for %s\n",
			docType,
			style.C(style.Green, issue.Title))
	}

	return nil
}

// openPDF shows a PDF in the terminal with tdf, else in the system viewer
func openPDF(path string) error {
	for _, viewer := range []string{"tdf", "open", "xdg-open"} {
		if _, err := exec.LookPath(viewer); err != nil {
			continue
		}
		cmd := exec.Command(viewer, path)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error opening PDF with %s: %w", viewer, err)
		}
		return nil
	}
	return fmt.Errorf("no PDF viewer found (tdf, open or xdg-open); the PDF is at %s", path)
}
