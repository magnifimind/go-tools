package ignore

import (
	"testing"
)

func TestMatcher_Match(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		path     string
		isDir    bool
		want     bool
	}{
		{
			name:     "exact file match",
			patterns: []string{"test.txt"},
			path:     "test.txt",
			isDir:    false,
			want:     true,
		},
		{
			name:     "exact file no match",
			patterns: []string{"test.txt"},
			path:     "other.txt",
			isDir:    false,
			want:     false,
		},
		{
			name:     "wildcard pattern",
			patterns: []string{"*.txt"},
			path:     "file.txt",
			isDir:    false,
			want:     true,
		},
		{
			name:     "wildcard pattern no match",
			patterns: []string{"*.txt"},
			path:     "file.go",
			isDir:    false,
			want:     false,
		},
		{
			name:     "directory pattern",
			patterns: []string{"node_modules/"},
			path:     "node_modules",
			isDir:    true,
			want:     true,
		},
		{
			name:     "directory pattern on file",
			patterns: []string{"node_modules/"},
			path:     "node_modules",
			isDir:    false,
			want:     false,
		},
		{
			name:     "nested file match",
			patterns: []string{"*.log"},
			path:     "logs/error.log",
			isDir:    false,
			want:     true,
		},
		{
			name:     "path with slash",
			patterns: []string{"src/*.go"},
			path:     "src/main.go",
			isDir:    false,
			want:     true,
		},
		{
			name:     "path with slash no match",
			patterns: []string{"src/*.go"},
			path:     "cmd/main.go",
			isDir:    false,
			want:     false,
		},
		{
			name:     "negation pattern",
			patterns: []string{"*.txt", "!important.txt"},
			path:     "important.txt",
			isDir:    false,
			want:     false,
		},
		{
			name:     "negation with previous match",
			patterns: []string{"*.txt", "!important.txt"},
			path:     "other.txt",
			isDir:    false,
			want:     true,
		},
		{
			name:     "doublestar pattern",
			patterns: []string{"**/test/*.go"},
			path:     "src/test/main.go",
			isDir:    false,
			want:     true,
		},
		{
			name:     "doublestar prefix",
			patterns: []string{"vendor/**"},
			path:     "vendor/github.com/pkg/errors",
			isDir:    true,
			want:     true,
		},
		{
			name:     "comment line ignored",
			patterns: []string{"# this is a comment", "*.txt"},
			path:     "file.txt",
			isDir:    false,
			want:     true,
		},
		{
			name:     "empty line ignored",
			patterns: []string{"", "*.txt"},
			path:     "file.txt",
			isDir:    false,
			want:     true,
		},
		{
			name:     "leading slash pattern",
			patterns: []string{"/root.txt"},
			path:     "root.txt",
			isDir:    false,
			want:     true,
		},
		{
			name:     "dot prefix path",
			patterns: []string{"*.txt"},
			path:     "./file.txt",
			isDir:    false,
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMatcher(tt.patterns)
			if got := m.Match(tt.path, tt.isDir); got != tt.want {
				t.Errorf("Matcher.Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewMatcher(t *testing.T) {
	patterns := []string{
		"*.txt",
		"# comment",
		"",
		"!important.txt",
		"node_modules/",
	}

	m := NewMatcher(patterns)

	// Should have 3 patterns (excluding comment and empty line)
	if len(m.patterns) != 3 {
		t.Errorf("Expected 3 patterns, got %d", len(m.patterns))
	}

	// Check negate flag
	if !m.patterns[1].negate {
		t.Error("Expected second pattern to have negate=true")
	}

	// Check dirOnly flag
	if !m.patterns[2].dirOnly {
		t.Error("Expected third pattern to have dirOnly=true")
	}
}
