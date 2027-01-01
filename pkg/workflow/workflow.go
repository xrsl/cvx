package workflow

import (
	_ "embed"
	"os"
	"path/filepath"

	"github.com/xrsl/cvx/pkg/schema"
	"github.com/xrsl/cvx/pkg/utils"
)

//go:embed defaults/add.md
var DefaultAdd string

//go:embed defaults/fit.md
var DefaultFit string

//go:embed defaults/build.md
var DefaultBuild string

const DefaultSchemaPath = ".github/ISSUE_TEMPLATE/job-ad-schema.yaml"

var (
	workflowsDir = filepath.Join(utils.CvxDir(), "workflows")
	AddPath      = filepath.Join(workflowsDir, "add.md")
	FitPath      = filepath.Join(workflowsDir, "fit.md")
	BuildPath    = filepath.Join(workflowsDir, "build.md")
)

// Init creates .cvx/ directory structure with default workflow files.
// If schemaPath is empty, uses DefaultSchemaPath.
func Init(schemaPath string) error {
	if schemaPath == "" {
		schemaPath = DefaultSchemaPath
	}

	// Ensure .cvx/.gitignore exists
	if err := utils.EnsureCvxGitignore(); err != nil {
		return err
	}

	// Create directories
	dirs := []string{workflowsDir, filepath.Join(utils.CvxDir(), "sessions"), filepath.Join(utils.CvxDir(), "matches"), ".github/ISSUE_TEMPLATE"}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	// Create default job-ad-schema.yaml if it doesn't exist
	if _, err := os.Stat(schemaPath); os.IsNotExist(err) {
		if err := os.WriteFile(schemaPath, schema.DefaultSchemaYAML(), 0o644); err != nil {
			return err
		}
	}

	// Create default add.md if it doesn't exist
	if _, err := os.Stat(AddPath); os.IsNotExist(err) {
		if err := os.WriteFile(AddPath, []byte(DefaultAdd), 0o644); err != nil {
			return err
		}
	}

	// Create default fit.md if it doesn't exist
	if _, err := os.Stat(FitPath); os.IsNotExist(err) {
		if err := os.WriteFile(FitPath, []byte(DefaultFit), 0o644); err != nil {
			return err
		}
	}

	// Create default build.md if it doesn't exist
	if _, err := os.Stat(BuildPath); os.IsNotExist(err) {
		if err := os.WriteFile(BuildPath, []byte(DefaultBuild), 0o644); err != nil {
			return err
		}
	}

	return nil
}

// LoadFit loads the fit workflow, falling back to embedded default
func LoadFit() (string, error) {
	content, err := os.ReadFile(FitPath)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultFit, nil
		}
		return "", err
	}
	return string(content), nil
}

// LoadBuild loads the build workflow, falling back to embedded default
func LoadBuild() (string, error) {
	content, err := os.ReadFile(BuildPath)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultBuild, nil
		}
		return "", err
	}
	return string(content), nil
}

// LoadAdd loads the add workflow, falling back to embedded default
func LoadAdd() (string, error) {
	content, err := os.ReadFile(AddPath)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultAdd, nil
		}
		return "", err
	}
	return string(content), nil
}

// ResetWorkflows overwrites workflow files with defaults
func ResetWorkflows() error {
	// Ensure .cvx/.gitignore exists
	if err := utils.EnsureCvxGitignore(); err != nil {
		return err
	}

	if err := os.MkdirAll(workflowsDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(AddPath, []byte(DefaultAdd), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(FitPath, []byte(DefaultFit), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(BuildPath, []byte(DefaultBuild), 0o644); err != nil {
		return err
	}
	return nil
}
