package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/magnifimind/go-utilities/gt/internal/ignore"
)

const (
	// LocalConfigFile is the name of the local configuration file
	LocalConfigFile = ".gt"
	// GlobalConfigFile is the name of the global configuration file in home directory
	GlobalConfigFile = ".gt"
)

// Config represents the loaded configuration
type Config struct {
	Matcher *ignore.Matcher
}

// Load loads configuration from both global and local .gt files
// Local configuration takes precedence and is applied after global
func Load() (*Config, error) {
	var patterns []string

	// Load global config from home directory
	globalPatterns, err := loadGlobalConfig()
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	patterns = append(patterns, globalPatterns...)

	// Load local config from current directory
	localPatterns, err := loadLocalConfig()
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	patterns = append(patterns, localPatterns...)

	return &Config{
		Matcher: ignore.NewMatcher(patterns),
	}, nil
}

// loadGlobalConfig loads patterns from ~/.gt
func loadGlobalConfig() ([]string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configPath := filepath.Join(homeDir, GlobalConfigFile)
	return loadPatternsFromFile(configPath)
}

// loadLocalConfig loads patterns from ./.gt
func loadLocalConfig() ([]string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	configPath := filepath.Join(wd, LocalConfigFile)
	return loadPatternsFromFile(configPath)
}

// loadPatternsFromFile reads a file and returns lines as patterns
func loadPatternsFromFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var patterns []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		patterns = append(patterns, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return patterns, nil
}
