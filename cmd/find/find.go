package find

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/magnifimind/go-utilities/gt/internal/config"
	"github.com/spf13/cobra"
)

// Options holds options for the find command
type Options struct {
	Path      string
	Name      string
	Type      string // "f" for file, "d" for directory
	MaxDepth  int
	PrintPath bool // Print full path or relative path
}

// workItem represents a directory to process
type workItem struct {
	path     string
	relPath  string
	depth    int
	basePath string
}

// Execute executes the find command with the given options using parallel traversal
func Execute(opts Options) error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Default to current directory if no path specified
	if opts.Path == "" {
		opts.Path = "."
	}

	// Clean the path
	opts.Path = filepath.Clean(opts.Path)

	// Determine number of workers (use number of CPUs)
	numWorkers := runtime.NumCPU()
	if numWorkers < 1 {
		numWorkers = 1
	}

	// Create channels
	workQueue := make(chan workItem, numWorkers*2)
	results := make(chan string, numWorkers*2)
	done := make(chan struct{})

	// Track active work items
	var pendingWork sync.WaitGroup
	var workerWg sync.WaitGroup

	// Start result printer goroutine
	go func() {
		for result := range results {
			fmt.Println(result)
		}
		close(done)
	}()

	// Start worker goroutines
	for i := 0; i < numWorkers; i++ {
		workerWg.Add(1)
		go func() {
			defer workerWg.Done()
			for item := range workQueue {
				processDirectory(item, opts, cfg, workQueue, results, &pendingWork)
				pendingWork.Done()
			}
		}()
	}

	// Start with the root directory
	pendingWork.Add(1)
	workQueue <- workItem{
		path:     opts.Path,
		relPath:  ".",
		depth:    0,
		basePath: opts.Path,
	}

	// Wait for all work to complete, then close channels
	go func() {
		pendingWork.Wait()
		close(workQueue)
		workerWg.Wait()
		close(results)
	}()

	// Wait for all results to be printed
	<-done

	return nil
}

// processDirectory processes a single directory and sends subdirectories to work queue
func processDirectory(item workItem, opts Options, cfg *config.Config, workQueue chan<- workItem, results chan<- string, pendingWork *sync.WaitGroup) {
	entries, err := os.ReadDir(item.path)
	if err != nil {
		// Skip directories we can't read
		return
	}

	for _, entry := range entries {
		fullPath := filepath.Join(item.path, entry.Name())

		// Calculate relative path
		relPath, err := filepath.Rel(item.basePath, fullPath)
		if err != nil {
			relPath = fullPath
		}

		// Calculate depth
		depth := strings.Count(relPath, string(os.PathSeparator))

		// Check max depth
		if opts.MaxDepth > 0 && depth >= opts.MaxDepth {
			continue
		}

		// Check if path should be ignored
		if cfg.Matcher.Match(relPath, entry.IsDir()) {
			continue
		}

		// Apply type filter
		if opts.Type != "" {
			if opts.Type == "f" && entry.IsDir() {
				// If looking for files only, still need to recurse into directories
				if entry.IsDir() {
					pendingWork.Add(1)
					workQueue <- workItem{
						path:     fullPath,
						relPath:  relPath,
						depth:    depth,
						basePath: item.basePath,
					}
				}
				continue
			}
			if opts.Type == "d" && !entry.IsDir() {
				continue
			}
		}

		// Apply name filter
		if opts.Name != "" {
			matched, err := filepath.Match(opts.Name, entry.Name())
			if err != nil || !matched {
				// Still recurse into directories even if name doesn't match
				if entry.IsDir() && opts.Type != "d" {
					pendingWork.Add(1)
					workQueue <- workItem{
						path:     fullPath,
						relPath:  relPath,
						depth:    depth,
						basePath: item.basePath,
					}
				}
				continue
			}
		}

		// Format output path
		printPath := fullPath
		if !opts.PrintPath {
			printPath = relPath
		} else {
			absPath, _ := filepath.Abs(fullPath)
			if absPath != "" {
				printPath = absPath
			}
		}

		// Send matching path to results
		results <- printPath

		// If it's a directory, add to work queue for processing
		if entry.IsDir() {
			pendingWork.Add(1)
			workQueue <- workItem{
				path:     fullPath,
				relPath:  relPath,
				depth:    depth,
				basePath: item.basePath,
			}
		}
	}
}

// validateOptions validates the find options
func validateOptions(opts Options) error {
	// Check if path exists
	if opts.Path != "" {
		info, err := os.Stat(opts.Path)
		if err != nil {
			return fmt.Errorf("path does not exist: %s", opts.Path)
		}
		if !info.IsDir() {
			return fmt.Errorf("path is not a directory: %s", opts.Path)
		}
	}

	// Validate type option
	if opts.Type != "" && opts.Type != "f" && opts.Type != "d" {
		return fmt.Errorf("invalid type: %s (must be 'f' or 'd')", opts.Type)
	}

	return nil
}

// Cmd is the find command
var Cmd = &cobra.Command{
	Use:   "find [path]",
	Short: "Find files and directories (respects .gt ignore files)",
	Long: `Find files and directories while respecting ignore patterns defined in .gt files.

The find command works like the Unix find command but automatically excludes
files and directories matching patterns in ~/.gt (global) and ./.gt (local).

Examples:
  gt find                          # Find all non-ignored files
  gt find -name "*.go"             # Find all .go files
  gt find -type d                  # Find all directories
  gt find -maxdepth 2              # Search up to 2 levels deep
  gt find /path/to/dir -name "*.txt"  # Find .txt files in specific directory`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := Options{}

		// Get path from args if provided
		if len(args) > 0 {
			opts.Path = args[0]
		}

		// Get flags
		opts.Name, _ = cmd.Flags().GetString("name")
		opts.Type, _ = cmd.Flags().GetString("type")
		opts.MaxDepth, _ = cmd.Flags().GetInt("maxdepth")
		opts.PrintPath, _ = cmd.Flags().GetBool("fullpath")

		// Validate options
		if err := validateOptions(opts); err != nil {
			return err
		}

		// Execute find
		return Execute(opts)
	},
}

func init() {
	Cmd.Flags().StringP("name", "n", "", "Filter by name pattern (supports wildcards)")
	Cmd.Flags().StringP("type", "t", "", "Filter by type (f=file, d=directory)")
	Cmd.Flags().IntP("maxdepth", "d", 0, "Maximum depth to search")
	Cmd.Flags().BoolP("fullpath", "f", false, "Print full paths instead of relative paths")
}
