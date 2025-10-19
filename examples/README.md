# Example .gt Configuration Files

This directory contains example `.gt` configuration files for different project types. These files use `.gitignore` syntax to define patterns that `gt` commands will ignore.

## Available Examples

### gt-minimal
A minimal configuration suitable for any project. Good starting point.

**Use case:** Generic projects, quick setup

**Install globally:**
```bash
cp examples/gt-minimal ~/.gt
```

**Install locally:**
```bash
cp examples/gt-minimal .gt
```

### gt-go-project
Configuration optimized for Go projects with common patterns for Go builds, tests, and tooling.

**Use case:** Go applications and libraries

**Includes patterns for:**
- Go build artifacts (`.test`, `.out`, binaries)
- Vendor directories
- IDE files
- Coverage reports
- Temporary files

**Install:**
```bash
cp examples/gt-go-project .gt
```

### gt-web-project
Configuration for web development projects (JavaScript, TypeScript, React, Vue, etc.)

**Use case:** Frontend and full-stack web projects

**Includes patterns for:**
- Node modules and dependencies
- Build outputs (webpack, vite, next.js, etc.)
- IDE files
- Log files
- Environment files
- Cache directories
- Test coverage

**Install:**
```bash
cp examples/gt-web-project .gt
```

## Customizing Your Configuration

### Local vs Global Configuration

**Global configuration (`~/.gt`):**
- Applies to all `gt` commands everywhere on your system
- Good for IDE files, OS files, and personal preferences
- Example: `.DS_Store`, `.vscode/`, `*.swp`

**Local configuration (`./.gt`):**
- Applies only to the current directory
- Good for project-specific patterns
- Example: `node_modules/`, `dist/`, project build artifacts

**Both configurations merge** - patterns from both files are combined. Local patterns can negate global patterns using `!` prefix.

### Pattern Syntax

`.gt` files support `.gitignore` syntax:

```gitignore
# Comments start with #

# Ignore all .log files
*.log

# Ignore node_modules directory
node_modules/

# Ignore all .tmp files in any directory
**/*.tmp

# Don't ignore important.log (negation)
!important.log

# Ignore directories named build
build/

# Ignore test files
*_test.go
*.test.js
```

**Wildcards:**
- `*` - Matches any characters except `/`
- `**` - Matches any directory depth
- `?` - Matches single character
- `!` - Negates pattern (don't ignore)
- `/` at end - Matches directories only

### Creating Your Own Configuration

1. Start with one of the examples:
   ```bash
   cp examples/gt-minimal .gt
   ```

2. Edit the file to add your project-specific patterns:
   ```bash
   nano .gt
   # or
   vim .gt
   ```

3. Test your configuration:
   ```bash
   gt find
   ```

4. Iterate and refine based on what you see

### Combining Examples

You can combine patterns from multiple examples:

```bash
# Start with minimal
cp examples/gt-minimal .gt

# Add Go-specific patterns
cat examples/gt-go-project >> .gt

# Edit to remove duplicates and customize
nano .gt
```

## Tips

1. **Start small:** Begin with `gt-minimal` and add patterns as needed
2. **Use global for personal preferences:** Put IDE and OS-specific patterns in `~/.gt`
3. **Keep local project-specific:** Use `./.gt` for build artifacts and dependencies
4. **Test your patterns:** Run `gt find` to verify what's being ignored
5. **Version control local config:** Commit `.gt` to your repository to share with your team
6. **Comment your patterns:** Add comments explaining why patterns exist

## Pattern Examples by Use Case

### Ignore all TypeScript build output:
```gitignore
*.js
*.js.map
*.d.ts
dist/
```

### Ignore Python artifacts:
```gitignore
__pycache__/
*.py[cod]
*$py.class
*.so
.Python
venv/
*.egg-info/
```

### Ignore Rust artifacts:
```gitignore
target/
Cargo.lock
**/*.rs.bk
```

### Ignore Java artifacts:
```gitignore
*.class
*.jar
*.war
target/
.gradle/
build/
```

## Need Help?

- See the main README.md for full pattern syntax documentation
- Check `.gitignore` documentation - the syntax is the same
- Open an issue if you have questions about specific patterns
