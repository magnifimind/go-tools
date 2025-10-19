package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPatternsFromFile(t *testing.T) {
	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "gt-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a test config file
	configPath := filepath.Join(tmpDir, ".gt")
	content := `# Test config
*.log
node_modules/
!important.log

vendor/**`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// Load patterns
	patterns, err := loadPatternsFromFile(configPath)
	if err != nil {
		t.Fatalf("loadPatternsFromFile() error = %v", err)
	}

	// Check we got all lines (including comments and empty lines)
	expectedCount := 6
	if len(patterns) != expectedCount {
		t.Errorf("Expected %d patterns, got %d", expectedCount, len(patterns))
	}

	// Check specific patterns
	expected := []string{
		"# Test config",
		"*.log",
		"node_modules/",
		"!important.log",
		"",
		"vendor/**",
	}

	for i, want := range expected {
		if i >= len(patterns) {
			t.Errorf("Missing pattern at index %d", i)
			continue
		}
		if patterns[i] != want {
			t.Errorf("Pattern[%d] = %q, want %q", i, patterns[i], want)
		}
	}
}

func TestLoadPatternsFromFile_NotFound(t *testing.T) {
	_, err := loadPatternsFromFile("/nonexistent/path/.gt")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
	if !os.IsNotExist(err) {
		t.Errorf("Expected IsNotExist error, got %v", err)
	}
}

func TestLoad(t *testing.T) {
	// Create a temporary directory for local config
	tmpDir, err := os.MkdirTemp("", "gt-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Change to temp directory
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Errorf("Failed to restore working directory: %v", err)
		}
	}()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	// Create a local config file
	localConfig := `*.test
tmp/`
	if err := os.WriteFile(".gt", []byte(localConfig), 0644); err != nil {
		t.Fatal(err)
	}

	// Load config
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Matcher == nil {
		t.Error("Expected Matcher to be initialized")
	}

	// Test that patterns work
	if !cfg.Matcher.Match("file.test", false) {
		t.Error("Expected *.test pattern to match file.test")
	}

	if !cfg.Matcher.Match("tmp", true) {
		t.Error("Expected tmp/ pattern to match tmp directory")
	}
}

func TestLoad_NoConfigFiles(t *testing.T) {
	// Create a temporary directory with no config files
	tmpDir, err := os.MkdirTemp("", "gt-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Change to temp directory
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Errorf("Failed to restore working directory: %v", err)
		}
	}()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	// Load should succeed even with no config files
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Matcher == nil {
		t.Error("Expected Matcher to be initialized")
	}
}
