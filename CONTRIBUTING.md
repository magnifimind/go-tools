# Contributing to gt (Go Tools)

Thank you for your interest in contributing to gt! We welcome contributions from the community.

## Getting Started

1. Fork the repository on GitHub
2. Clone your fork locally:
   ```bash
   git clone git@github.com:YOUR_USERNAME/go-tools.git
   cd go-tools
   ```
3. Add the upstream repository:
   ```bash
   git remote add upstream git@github.com:magnifimind/go-tools.git
   ```

## Development Workflow

### Setting Up Your Environment

Ensure you have Go installed (version 1.21 or later recommended):

```bash
go version
```

Install dependencies:

```bash
go mod download
```

Build the project:

```bash
go build -o gt
```

### Running Tests

Always run tests before submitting a PR:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Generate detailed coverage report
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# Run specific package tests
go test ./cmd/find
go test ./internal/ignore
go test ./internal/config
```

### Making Changes

1. Create a feature branch from `main`:
   ```bash
   git checkout main
   git pull upstream main
   git checkout -b feature/your-feature-name
   ```

2. Make your changes following our code style guidelines

3. Write or update tests for your changes

4. Ensure all tests pass:
   ```bash
   go test ./...
   ```

5. Commit your changes with clear, descriptive commit messages:
   ```bash
   git add .
   git commit -m "Add feature: description of your changes"
   ```

### Branch Naming Conventions

- `feature/` - New features (e.g., `feature/add-grep-command`)
- `fix/` - Bug fixes (e.g., `fix/pattern-matching-bug`)
- `docs/` - Documentation updates (e.g., `docs/update-contributing`)
- `refactor/` - Code refactoring (e.g., `refactor/simplify-matcher`)
- `test/` - Test additions/updates (e.g., `test/add-config-tests`)

## Submitting a Pull Request

1. Push your branch to your fork:
   ```bash
   git push origin feature/your-feature-name
   ```

2. Open a Pull Request on GitHub against the `main` branch

3. In your PR description:
   - Clearly describe what changes you made and why
   - Reference any related issues (e.g., "Fixes #123")
   - Include before/after examples if applicable
   - Note any breaking changes

4. Ensure CI checks pass (tests, linting, build)

5. Address any review feedback

### PR Requirements

- All tests must pass
- Code coverage should not decrease significantly
- Code follows Go conventions and existing project patterns
- Commit messages are clear and descriptive
- Documentation is updated if needed

## Code Style Guidelines

- Follow standard Go conventions (use `gofmt` and `go vet`)
- Write clear, self-documenting code with helpful comments
- Keep functions focused and reasonably sized
- Use meaningful variable and function names
- Add tests for new functionality
- Current test coverage target: ~85%+

### Package Organization

- Commands go in `cmd/COMMANDNAME/` packages
- Shared utilities go in `internal/` packages
- Each command should export a `Cmd` variable for Cobra integration
- See `CLAUDE.md` for detailed architecture guidance

## Adding New Commands

To add a new command to gt:

1. Create a new package under `cmd/`:
   ```bash
   mkdir -p cmd/newcommand
   ```

2. Create `cmd/newcommand/newcommand.go`:
   ```go
   package newcommand

   import "github.com/spf13/cobra"

   var Cmd = &cobra.Command{
       Use:   "newcommand",
       Short: "Brief description",
       Long:  "Detailed description",
       RunE: func(cmd *cobra.Command, args []string) error {
           // Implementation
           return nil
       },
   }

   func init() {
       // Add flags here
       Cmd.Flags().StringP("flag", "f", "", "Flag description")
   }
   ```

3. Register the command in `cmd/root.go`:
   ```go
   import "github.com/magnifimind/go-tools/gt/cmd/newcommand"

   // In init():
   rootCmd.AddCommand(newcommand.Cmd)
   ```

4. Add tests in `cmd/newcommand/newcommand_test.go`

5. Update README.md with usage examples

## Testing Philosophy

- Write tests for all new functionality
- Use table-driven tests where appropriate
- Test both success and error cases
- Aim for high code coverage (current: 87%+)
- Focus testing on core logic in `internal/` packages

## Branch Protection

The `main` branch is protected and requires:
- Pull request reviews before merging
- All CI checks to pass
- Up-to-date branch with `main`

**Never commit directly to `main`.** Always use feature branches and PRs.

## Getting Help

- Check existing issues and PRs for similar work
- Review `CLAUDE.md` for architectural guidance
- Open an issue for questions or discussions
- Tag @davealexenglish for maintainer attention

## Code of Conduct

- Be respectful and constructive
- Welcome newcomers and help them learn
- Focus on what is best for the project and community
- Provide and gracefully accept constructive feedback

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

Thank you for contributing to gt!
