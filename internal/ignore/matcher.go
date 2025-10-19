package ignore

import (
	"path/filepath"
	"strings"
)

// Matcher represents a gitignore-style pattern matcher
type Matcher struct {
	patterns []pattern
}

type pattern struct {
	raw       string
	negate    bool
	dirOnly   bool
	matchPath string
}

// NewMatcher creates a new pattern matcher from a list of patterns
func NewMatcher(patterns []string) *Matcher {
	m := &Matcher{
		patterns: make([]pattern, 0, len(patterns)),
	}

	for _, p := range patterns {
		p = strings.TrimSpace(p)

		// Skip empty lines and comments
		if p == "" || strings.HasPrefix(p, "#") {
			continue
		}

		pat := pattern{raw: p}

		// Check for negation
		if strings.HasPrefix(p, "!") {
			pat.negate = true
			p = p[1:]
		}

		// Check for directory-only pattern
		if strings.HasSuffix(p, "/") {
			pat.dirOnly = true
			p = strings.TrimSuffix(p, "/")
		}

		// Remove leading slash for pattern matching
		p = strings.TrimPrefix(p, "/")

		pat.matchPath = p
		m.patterns = append(m.patterns, pat)
	}

	return m
}

// Match checks if a path should be ignored based on the patterns
// Returns true if the path should be ignored, false otherwise
func (m *Matcher) Match(path string, isDir bool) bool {
	// Normalize the path
	path = filepath.ToSlash(path)
	path = strings.TrimPrefix(path, "./")

	matched := false

	for _, pat := range m.patterns {
		// Skip directory-only patterns for files
		if pat.dirOnly && !isDir {
			continue
		}

		if m.matchPattern(pat.matchPath, path) {
			if pat.negate {
				matched = false
			} else {
				matched = true
			}
		}
	}

	return matched
}

// matchPattern matches a single pattern against a path
func (m *Matcher) matchPattern(pattern, path string) bool {
	// Exact match
	if pattern == path {
		return true
	}

	// Pattern contains slash - match against full path
	if strings.Contains(pattern, "/") {
		matched, _ := filepath.Match(pattern, path)
		if matched {
			return true
		}
		// Also try matching with ** expansion
		return m.matchWithDoublestar(pattern, path)
	}

	// Pattern without slash - match against basename or anywhere in path
	parts := strings.Split(path, "/")
	for _, part := range parts {
		matched, _ := filepath.Match(pattern, part)
		if matched {
			return true
		}
	}

	return false
}

// matchWithDoublestar handles ** patterns for matching multiple directory levels
func (m *Matcher) matchWithDoublestar(pattern, path string) bool {
	// Handle ** pattern
	if strings.Contains(pattern, "**") {
		parts := strings.Split(pattern, "**")
		if len(parts) == 2 {
			prefix := strings.TrimSuffix(parts[0], "/")
			suffix := strings.TrimPrefix(parts[1], "/")

			// Check prefix
			if prefix != "" {
				if !strings.HasPrefix(path, prefix) {
					return false
				}
				path = strings.TrimPrefix(path, prefix)
				path = strings.TrimPrefix(path, "/")
			}

			// Check suffix
			if suffix != "" {
				matched, _ := filepath.Match(suffix, filepath.Base(path))
				return matched
			}

			return true
		}
	}

	return false
}
