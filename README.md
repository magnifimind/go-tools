# gt - Go Tools

A command-line utility for common development tasks with smart ignore pattern support.

![David Alexander English](doc-images/david-english.jpg)

![David Alexander English](doc-images/magnifiMind.jpg)

*David Alexander English IS magnifimind!*

Built with modern development tools including [Claude Code](https://claude.com/claude-code).

## Features

- **Smart Find**: Like the Unix `find` command but respects `.gitignore`-style ignore patterns
- **Parallel Processing**: Uses goroutines for fast concurrent directory traversal on multi-core systems
- **Local and Global Configuration**: Define ignore patterns in `.gt` files (both local and global)
- **Pattern Matching**: Full support for `.gitignore` syntax including wildcards, negation, and directory-only patterns
- **Modern CLI**: Built with Cobra for excellent UX, including short/long flags and shell completion
- **Extensible**: Easy to add new commands using Cobra's command framework

## Installation

### Option 1: Download Pre-built Binary (Easiest)

Download the latest release for your platform from the [Releases page](https://github.com/magnifimind/go-tools/releases).

**Available platforms:**
- Linux (amd64, arm64, arm v7, 386)
- macOS (Intel and Apple Silicon)
- Windows (amd64, arm64, 386)
- FreeBSD (amd64, arm64)

**Installation steps:**

1. Download the appropriate archive for your system
2. Extract the archive:
   ```bash
   # Linux/macOS
   tar xzf gt-v0.1.0-linux-amd64.tar.gz

   # Windows (PowerShell)
   Expand-Archive gt-v0.1.0-windows-amd64.zip
   ```
3. Move the binary to your PATH:
   ```bash
   # Linux/macOS
   sudo mv gt /usr/local/bin/

   # Windows: Move gt.exe to a directory in your PATH
   ```

### Option 2: Install via `go install` (Recommended for Go users)

```bash
go install github.com/magnifimind/go-tools/gt@latest
```

This will install the latest version of `gt` to your `$GOPATH/bin` directory. Make sure `$GOPATH/bin` is in your `PATH`.

To install a specific version:

```bash
go install github.com/magnifimind/go-tools/gt@v0.1.0
```

### Option 3: Build from Source

```bash
git clone https://github.com/magnifimind/go-tools.git
cd go-tools
go build -o gt
```

Move the binary to a location in your PATH:

```bash
sudo mv gt /usr/local/bin/
```

## Usage

### Getting Help

```bash
# Show all available commands
gt --help

# Get help for a specific command
gt find --help
```

### Find Command

Find files and directories while respecting ignore patterns. Supports both short and long flag formats:

```bash
# Find all files in current directory
gt find

# Find all .go files (short and long flag formats)
gt find -n "*.go"
gt find --name "*.go"

# Find only directories
gt find -t d
gt find --type d

# Find only files
gt find -t f
gt find --type f

# Limit search depth
gt find -d 2
gt find --maxdepth 2

# Print full paths instead of relative
gt find -f
gt find --fullpath

# Search in specific directory (path as positional argument)
gt find /path/to/dir -n "*.txt"

# Combine multiple flags
gt find -t f -n "*.go" -d 3

# For sorted output, pipe to sort (output order is non-deterministic due to parallel processing)
gt find -n "*.go" | sort

# Combine with other Unix tools
gt find -t f | wc -l              # Count files
gt find -n "*.go" | xargs grep "func"  # Search in files
```

**Note on Performance:** The find command uses parallel processing with goroutines, automatically utilizing all available CPU cores. This provides significant speedup on large directory trees. Output order is non-deterministic; pipe to `sort` if you need ordered results.

### Configuration

Create a `.gt` file in your home directory (`~/.gt`) for global ignore patterns, or in your project directory for local patterns.

#### Pattern Syntax

The `.gt` file uses `.gitignore` syntax:

```gitignore
# Comments start with #

# Ignore all log files
*.log

# Ignore node_modules directory
node_modules/

# Ignore vendor directory and all subdirectories
vendor/**

# Don't ignore important.log (negation)
!important.log

# Ignore all .tmp files in any directory
**/*.tmp
```

#### Supported Pattern Features

- `*` - Matches any characters except `/`
- `**` - Matches any number of directories
- `?` - Matches any single character
- `!` - Negates a pattern (don't ignore)
- `/` at end - Matches directories only
- `#` - Comments
- Blank lines are ignored

### Other Commands

```bash
# Show version
gt version

# Show help
gt help

# Generate shell completion script
gt completion bash   # For Bash
gt completion zsh    # For Zsh
gt completion fish   # For Fish
gt completion powershell  # For PowerShell
```

### Shell Completion

To enable shell completion, run the appropriate command for your shell:

**Bash:**
```bash
# Linux
gt completion bash | sudo tee /etc/bash_completion.d/gt

# macOS
gt completion bash > /usr/local/etc/bash_completion.d/gt
```

**Zsh:**
```bash
gt completion zsh > "${fpath[1]}/_gt"
```

**Fish:**
```bash
gt completion fish > ~/.config/fish/completions/gt.fish
```

## Examples

### Example 1: Finding Go Source Files

Create a `.gt` file:

```gitignore
vendor/
*.test
.git/
```

Then run:

```bash
gt find -n "*.go"
# or
gt find --name "*.go"
```

This will find all `.go` files except those in `vendor/`, `.git/`, or any `.test` files.

### Example 2: Finding Directories

```bash
gt find -t d -d 1
# or
gt find --type d --maxdepth 1
```

This finds all directories in the current directory (no subdirectories) while respecting ignore patterns.

### Example 3: Global Configuration

Create `~/.gt`:

```gitignore
.git/
node_modules/
.DS_Store
*.swp
```

Now all `gt find` commands will automatically ignore these patterns across all directories.

## Development

### Running Tests

```bash
go test ./...
```

### Project Structure

```
.
├── main.go                      # CLI entry point
├── cmd/
│   ├── root.go                  # Cobra root command & version command
│   └── find/                    # Find command package
│       ├── find.go              # Find command implementation
│       └── find_test.go         # Find command tests
├── internal/
│   ├── ignore/
│   │   ├── matcher.go           # Pattern matching logic
│   │   └── matcher_test.go      # Pattern matching tests
│   └── config/
│       ├── loader.go            # Config file loading
│       └── loader_test.go       # Config loader tests
└── README.md
```

**Note:** Each command is organized in its own package under `cmd/`. This modular structure makes it easy to add new commands (e.g., `cmd/config/`, `cmd/init/`) as the tool grows.

### Architecture

**Parallel Directory Traversal:**

The `find` command uses a worker pool pattern with goroutines for concurrent directory processing:

1. **Worker Pool**: Creates N worker goroutines (where N = number of CPU cores)
2. **Work Queue**: Buffered channel for directories to process
3. **Results Channel**: Buffered channel for matched paths
4. **Synchronization**: Uses `sync.WaitGroup` to track pending work items
5. **Printer Goroutine**: Dedicated goroutine for output to avoid race conditions

This architecture provides:
- **Concurrent I/O**: Multiple directories read simultaneously
- **CPU Utilization**: Work distributed across all cores
- **Scalability**: Handles large directory trees efficiently
- **Non-blocking**: Workers continue processing while I/O operations complete

### Technology Stack

- **[Cobra](https://github.com/spf13/cobra)**: Command-line interface framework
- **Go Standard Library**: Core functionality and file system operations
- **Goroutines & Channels**: Concurrent directory traversal

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
