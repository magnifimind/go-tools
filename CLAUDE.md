# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`gt` (Go Tools) is a CLI utility providing developer tools with smart ignore pattern support. The primary feature is a parallel `find` command that respects `.gitignore`-style patterns defined in `~/.gt` (global) and `./.gt` (local) files.

## Development Commands

### Build
```bash
go build -o gt
```

### Run Tests
```bash
# All tests
go test ./...

# With coverage
go test -cover ./...

# Detailed coverage report
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# Run specific package tests
go test ./cmd/find
go test ./internal/ignore
go test ./internal/config

# Run specific test
go test -v -run TestExecute ./cmd/find
```

### Run Application
```bash
./gt find -n "*.go"
./gt --help
./gt find --help
```

## Architecture

### Module Structure
- **Module Path**: `github.com/magnifimind/go-tools/gt`
- **Commands**: Each command lives in its own package under `cmd/` (e.g., `cmd/find/`)
- **Internal Packages**: Shared logic in `internal/ignore/` and `internal/config/`

### Key Architectural Patterns

**1. Cobra Command Organization**
- `cmd/root.go`: Root command and version command
- `cmd/find/find.go`: Find command with Cobra integration
- Each command package exports a `Cmd` variable that root imports
- Adding new commands: Create `cmd/newcommand/` package, export `Cmd`, import in `root.go`

**2. Parallel Directory Traversal** (cmd/find/find.go)
- **Worker Pool**: N goroutines (N = CPU cores) process directories concurrently
- **Work Queue**: Buffered channel of `workItem` structs representing directories to process
- **Results Channel**: Buffered channel for matched paths
- **Synchronization**: `sync.WaitGroup` tracks pending work items to know when traversal completes
- **Printer Goroutine**: Dedicated goroutine reads results channel and prints (avoids race conditions)
- **Non-deterministic Output**: Due to parallelism; users can pipe to `sort`

Key flow:
1. Main goroutine seeds work queue with root directory
2. Workers pull from work queue, process directories
3. Workers add matching files to results channel
4. Workers add subdirectories back to work queue
5. Printer goroutine consumes results and outputs
6. Shutdown occurs when work queue empties and all workers finish

**3. Configuration Merge Strategy** (internal/config/)
- Global config (`~/.gt`) loaded first
- Local config (`./.gt`) loaded second and appended
- Patterns combine (both apply)
- Local patterns can negate global patterns using `!` prefix
- This matches `.gitignore` behavior

**4. Pattern Matching** (internal/ignore/)
- `Matcher` processes `.gitignore`-style patterns
- Handles wildcards (`*`), doublestar (`**`), negation (`!`), directory-only (`/`)
- Pattern matching is stateless and concurrent-safe
- Patterns without `/` match anywhere in path (like `node_modules/`)
- Patterns with `/` match full path

### Import Path Changes
When renaming or reorganizing, update all imports:
- `cmd/find/find.go` imports `internal/config`
- `cmd/root.go` imports `cmd/find`
- `internal/config/loader.go` imports `internal/ignore`
- `main.go` imports `cmd`

### Testing Philosophy
- Current coverage: 87.2%
- `internal/ignore`: 94.5% (core pattern matching)
- `internal/config`: 84.4% (config loading)
- `cmd/find`: 81.1% (find command logic)
- `main.go` and `cmd/root.go` not tested (thin integration layer)

## Configuration Files

**Pattern Syntax** (`.gt` files):
- `*` matches any characters except `/`
- `**` matches any directory depth
- `?` matches single character
- `!` negates pattern
- `/` suffix means directory-only
- `#` for comments
- Blank lines ignored

**Global vs Local**:
- Global: `~/.gt` applies to all gt commands everywhere
- Local: `./.gt` applies to commands run from that directory
- Both files merge (local does NOT replace global)

## Adding New Commands

1. Create `cmd/newcommmand/` directory
2. Create `cmd/newcommmand/newcommmand.go`:
   ```go
   package newcommmand

   import "github.com/spf13/cobra"

   var Cmd = &cobra.Command{
       Use:   "newcommmand",
       Short: "Description",
       RunE: func(cmd *cobra.Command, args []string) error {
           // Implementation
           return nil
       },
   }

   func init() {
       // Add flags
   }
   ```
3. Import in `cmd/root.go`:
   ```go
   import "github.com/magnifimind/go-tools/gt/cmd/newcommmand"
   ```
4. Add to root command in `cmd/root.go` init():
   ```go
   rootCmd.AddCommand(newcommmand.Cmd)
   ```

## Git Workflow

- **Branch Protection**: Main branch requires PR approval
- **Bypass Rule**: Repository admins can bypass (owner can self-approve)
- **Auto-delete branches**: Enabled on merge
- **Never commit directly to main**: Always use feature branches
