package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xrsl/cvx/pkg/config"
)

func TestReadCV(t *testing.T) {
	// Create temporary test file
	tmpDir := t.TempDir()
	cvPath := filepath.Join(tmpDir, "cv.yaml")

	cvContent := `cv:
  name: John Doe
  email: john@example.com
  phone: "+1234567890"
  sections:
    experience:
      - company: Tech Corp
        position: Software Engineer
        start_date: "2020-01"
        end_date: present
`

	if err := os.WriteFile(cvPath, []byte(cvContent), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test reading
	cv, err := readCV(cvPath)
	if err != nil {
		t.Fatalf("readCV failed: %v", err)
	}

	// Validate structure
	if cv["name"] != "John Doe" {
		t.Errorf("Expected name 'John Doe', got %v", cv["name"])
	}
	if cv["email"] != "john@example.com" {
		t.Errorf("Expected email 'john@example.com', got %v", cv["email"])
	}

	// Check nested sections
	sections, ok := cv["sections"].(map[string]any)
	if !ok {
		t.Fatalf("Expected sections to be a map")
	}
	if sections["experience"] == nil {
		t.Errorf("Expected experience section to exist")
	}
}

func TestReadLetter(t *testing.T) {
	tmpDir := t.TempDir()
	letterPath := filepath.Join(tmpDir, "letter.yaml")

	letterContent := `letter:
  sender:
    name: Jane Doe
    email: jane@example.com
    phone: "+9876543210"
  recipient:
    name: Hiring Manager
    company: Target Corp
  content:
    salutation: Dear Hiring Manager
    opening: I am writing to apply...
    closing: Sincerely
  metadata:
    date: auto
`

	if err := os.WriteFile(letterPath, []byte(letterContent), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	letter, err := readLetter(letterPath)
	if err != nil {
		t.Fatalf("readLetter failed: %v", err)
	}

	// Validate sender
	sender, ok := letter["sender"].(map[string]any)
	if !ok {
		t.Fatalf("Expected sender to be a map")
	}
	if sender["name"] != "Jane Doe" {
		t.Errorf("Expected sender name 'Jane Doe', got %v", sender["name"])
	}

	// Validate recipient
	recipient, ok := letter["recipient"].(map[string]any)
	if !ok {
		t.Fatalf("Expected recipient to be a map")
	}
	if recipient["company"] != "Target Corp" {
		t.Errorf("Expected company 'Target Corp', got %v", recipient["company"])
	}
}

func TestWriteCV(t *testing.T) {
	tmpDir := t.TempDir()
	cvPath := filepath.Join(tmpDir, "cv.yaml")

	// Create test CV data
	cv := map[string]any{
		"name":  "Test User",
		"email": "test@example.com",
		"sections": map[string]any{
			"experience": []any{
				map[string]any{
					"company":  "Test Corp",
					"position": "Engineer",
				},
			},
		},
	}

	// Write CV
	if err := writeCV(cvPath, cv, ""); err != nil {
		t.Fatalf("writeCV failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(cvPath); os.IsNotExist(err) {
		t.Fatalf("CV file was not created")
	}

	// Read it back and verify
	cvRead, err := readCV(cvPath)
	if err != nil {
		t.Fatalf("Failed to read written CV: %v", err)
	}

	if cvRead["name"] != "Test User" {
		t.Errorf("Expected name 'Test User', got %v", cvRead["name"])
	}
}

func TestWriteLetter(t *testing.T) {
	tmpDir := t.TempDir()
	letterPath := filepath.Join(tmpDir, "letter.yaml")

	letter := map[string]any{
		"sender": map[string]any{
			"name":  "Test Sender",
			"email": "sender@example.com",
		},
		"recipient": map[string]any{
			"name":    "Test Recipient",
			"company": "Test Company",
		},
		"content": map[string]any{
			"salutation": "Dear Test",
			"opening":    "Test opening",
			"closing":    "Test closing",
		},
		"metadata": map[string]any{
			"date": "auto",
		},
	}

	if err := writeLetter(letterPath, letter, ""); err != nil {
		t.Fatalf("writeLetter failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(letterPath); os.IsNotExist(err) {
		t.Fatalf("Letter file was not created")
	}

	// Read it back
	letterRead, err := readLetter(letterPath)
	if err != nil {
		t.Fatalf("Failed to read written letter: %v", err)
	}

	sender, ok := letterRead["sender"].(map[string]any)
	if !ok {
		t.Fatalf("Expected sender to be a map")
	}
	if sender["name"] != "Test Sender" {
		t.Errorf("Expected sender name 'Test Sender', got %v", sender["name"])
	}
}

func TestReadWriteRoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	cvPath := filepath.Join(tmpDir, "cv.yaml")

	// Original data
	original := map[string]any{
		"name":  "Round Trip",
		"email": "roundtrip@example.com",
		"sections": map[string]any{
			"skills": []any{
				map[string]any{
					"label":   "Programming",
					"details": "Go, Python, JavaScript",
				},
			},
		},
	}

	// Write
	if err := writeCV(cvPath, original, ""); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	// Read
	readBack, err := readCV(cvPath)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	// Compare
	if readBack["name"] != original["name"] {
		t.Errorf("Name mismatch: expected %v, got %v", original["name"], readBack["name"])
	}
	if readBack["email"] != original["email"] {
		t.Errorf("Email mismatch: expected %v, got %v", original["email"], readBack["email"])
	}
}

func TestReadCV_FileNotFound(t *testing.T) {
	_, err := readCV("/nonexistent/path/cv.yaml")
	if err == nil {
		t.Errorf("Expected error for nonexistent file, got nil")
	}
}

func TestReadCV_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	cvPath := filepath.Join(tmpDir, "invalid.yaml")

	invalidContent := `cv:
  this is: not
  valid yaml: [
`

	if err := os.WriteFile(cvPath, []byte(invalidContent), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err := readCV(cvPath)
	if err == nil {
		t.Errorf("Expected error for invalid file, got nil")
	}
}

func TestReadCV_MissingCVField(t *testing.T) {
	tmpDir := t.TempDir()
	cvPath := filepath.Join(tmpDir, "no-cv-field.yaml")

	content := `name: Test
email: test@example.com
`

	if err := os.WriteFile(cvPath, []byte(content), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cv, err := readCV(cvPath)
	if err != nil {
		t.Fatalf("Should not error on missing cv field: %v", err)
	}

	// Should return nil/empty map for missing cv field
	if len(cv) > 0 {
		t.Logf("Got CV data even without cv field wrapper: %v", cv)
	}
}

func TestBuildBuildPromptUsesConfiguredPaths(t *testing.T) {
	t.Chdir(t.TempDir()) // no .cvx/workflows here, so the embedded default is used

	cfg := &config.Config{
		CV:     config.CVConfig{Source: "my/cv.toml"},
		Letter: config.LetterConfig{Source: "my/letter.toml"},
	}
	prompt, err := buildBuildPrompt(cfg, "the posting")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"CV to `my/cv.toml`", "letter to `my/letter.toml`", "the posting"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
}
