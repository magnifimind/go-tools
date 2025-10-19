package find

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateOptions(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "gt-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a temporary file
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{
			name: "valid options with existing path",
			opts: Options{
				Path: tmpDir,
				Type: "f",
			},
			wantErr: false,
		},
		{
			name: "valid options with empty path",
			opts: Options{
				Path: "",
			},
			wantErr: false,
		},
		{
			name: "invalid type",
			opts: Options{
				Path: tmpDir,
				Type: "x",
			},
			wantErr: true,
		},
		{
			name: "nonexistent path",
			opts: Options{
				Path: "/nonexistent/path",
			},
			wantErr: true,
		},
		{
			name: "path is a file not directory",
			opts: Options{
				Path: tmpFile,
			},
			wantErr: true,
		},
		{
			name: "valid type f",
			opts: Options{
				Path: tmpDir,
				Type: "f",
			},
			wantErr: false,
		},
		{
			name: "valid type d",
			opts: Options{
				Path: tmpDir,
				Type: "d",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOptions(tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateOptions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestExecute(t *testing.T) {
	// Create a temporary directory structure for testing
	tmpDir, err := os.MkdirTemp("", "gt-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test directory structure
	// tmpDir/
	//   file1.txt
	//   file2.go
	//   subdir/
	//     file3.txt
	//     nested/
	//       file4.txt

	files := []string{
		"file1.txt",
		"file2.go",
		"subdir/file3.txt",
		"subdir/nested/file4.txt",
	}

	for _, f := range files {
		fullPath := filepath.Join(tmpDir, f)
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Create a config file to ignore .go files
	configPath := filepath.Join(tmpDir, ".gt")
	if err := os.WriteFile(configPath, []byte("*.go\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Change to temp directory for test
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

	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{
			name: "find all files",
			opts: Options{
				Path: ".",
				Type: "f",
			},
			wantErr: false,
		},
		{
			name: "find with name pattern",
			opts: Options{
				Path: ".",
				Name: "*.txt",
			},
			wantErr: false,
		},
		{
			name: "find directories only",
			opts: Options{
				Path: ".",
				Type: "d",
			},
			wantErr: false,
		},
		{
			name: "find with max depth",
			opts: Options{
				Path:     ".",
				MaxDepth: 1,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Execute(tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
