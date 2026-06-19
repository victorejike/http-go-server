# Contributing to ASCII Art Project

Thank you for your interest in contributing! This document outlines our guidelines and best practices.

## Code Standards

### 1. Style & Formatting

All code must be formatted with `gofmt`:

```bash
go fmt ./...
goimports -w ./...
```

### 2. Naming Conventions

- **Exported functions/types**: `PascalCase` (e.g., `LoadBanner`, `ValidateInput`)
- **Unexported functions/variables**: `camelCase` (e.g., `lineHeight`, `asciiStart`)
- **Constants**: `UPPER_CASE` with underscores (e.g., `MIN_ASCII`, `LINE_HEIGHT`)
- **Packages**: lowercase, no underscores (e.g., `banner`, `validate`)

### 3. Documentation

Every exported function and package must have a comment:

```go
// LoadBanner reads a banner file and returns a structured Banner.
//
// Parameters:
//   - filename: path to the banner file to load
//
// Returns:
//   - Banner: map of runes to their ASCII art representations
//   - error: if file cannot be read or has invalid content
func LoadBanner(filename string) (Banner, error) {
    // ...
}
```

### 4. Error Handling

- Always check errors immediately
- Wrap errors with context: `fmt.Errorf("description: %w", err)`
- Provide user-friendly error messages

```go
// Good ✓
if err != nil {
    return nil, fmt.Errorf("loading banner: %w", err)
}

// Bad ✗
if err != nil {
    panic(err)
}
```

### 5. Package Structure

- Keep packages focused on a single responsibility
- Place tests in the same package as the code
- Use `internal/` for packages that shouldn't be imported externally

## Development Workflow

### Before Submitting

1. **Run all tests:**
   ```bash
   go test ./...
   ```

2. **Check for issues:**
   ```bash
   go vet ./...
   ```

3. **Format your code:**
   ```bash
   go fmt ./...
   goimports -w ./...
   ```

4. **Update documentation:**
   - Add comments to exported functions
   - Update README if needed
   - Document any new packages

### Testing Requirements

- Write tests for all new functionality
- Use table-driven tests for multiple cases
- Test both success and error cases
- Aim for > 80% code coverage

Example test structure:

```go
func TestFunction_DescribesBehavior(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        {
            name:  "basic case",
            input: "test",
            want:  "expected",
        },
        {
            name:    "error case",
            input:   "invalid",
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := Function(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("wantErr %v, got %v", tt.wantErr, err != nil)
            }
            if err == nil && got != tt.want {
                t.Errorf("got %q, want %q", got, tt.want)
            }
        })
    }
}
```

## Code Review Checklist

When reviewing code, check for:

- [ ] Code is formatted with `gofmt`
- [ ] All exported functions have comments
- [ ] Error handling is explicit (no ignored errors)
- [ ] No code duplication (DRY principle)
- [ ] Tests included and passing
- [ ] Variable names are descriptive
- [ ] No magic numbers (use named constants)
- [ ] No unnecessary complexity (KISS principle)
- [ ] Comments are clear and helpful
- [ ] No unused imports or variables

## Common Pitfalls to Avoid

### 1. Ignoring Errors
```go
// Bad ✗
file, _ := os.Open(filename)

// Good ✓
file, err := os.Open(filename)
if err != nil {
    return fmt.Errorf("opening file: %w", err)
}
```

### 2. Magic Numbers
```go
// Bad ✗
for ascii := 32; ascii <= 126; ascii++ {

// Good ✓
const minASCII = 32
const maxASCII = 126
for ascii := minASCII; ascii <= maxASCII; ascii++ {
```

### 3. Unclear Variable Names
```go
// Bad ✗
lines := strings.Split(string(data), "\n")

// Good ✓
splitLines := strings.Split(string(data), "\n")
// or even better with context in function name
fileLinesContent := strings.Split(string(data), "\n")
```

### 4. Missing Documentation
```go
// Bad ✗
func Process(s string) (map[rune][]string, error) {

// Good ✓
// Process parses a banner file and returns character mappings.
func Process(filename string) (Banner, error) {
```

## Adding New Features

### Step 1: Plan the Change
- Create an issue describing the feature
- Discuss the approach with maintainers
- Get feedback before implementing

### Step 2: Create a Package
```
internal/<package_name>/
├── feature.go
└── feature_test.go
```

### Step 3: Implement with Tests
- Write tests first (TDD approach preferred)
- Implement the feature
- Ensure all tests pass

### Step 4: Document
- Add package comment
- Document all exported functions
- Update README if user-facing
- Add usage examples

### Step 5: Submit
```bash
git checkout -b feature/description
git add .
git commit -m "feat: description of changes"
git push origin feature/description
```

## Reporting Issues

When reporting bugs, please include:

1. **Description**: What is the issue?
2. **Steps to Reproduce**: How can we reproduce it?
3. **Expected Behavior**: What should happen?
4. **Actual Behavior**: What actually happens?
5. **Environment**: Go version, OS, etc.

Example:

```
Title: Banner loading fails with non-ASCII files

Description:
When loading a banner file that contains non-ASCII characters, 
the application crashes.

Steps to Reproduce:
1. Create a banner file with non-ASCII characters
2. Run: `ascii-art --banner=custom "Hello"`

Expected: Error message about unsupported characters
Actual: Panic with stack trace

Environment: Go 1.22.2 on Linux
```

## Code Style Examples

### Good Code Style ✓

```go
package validate

import "fmt"

// ValidateInput checks if all characters are supported ASCII.
func ValidateInput(input string) error {
    const (
        minASCII = 32
        maxASCII = 126
    )
    
    for _, r := range input {
        if r < minASCII || r > maxASCII {
            return fmt.Errorf("unsupported character: %c", r)
        }
    }
    
    return nil
}
```

### Poor Code Style ✗

```go
package main

import "fmt"

// v validates input
func v(s string) error {
    for _, r := range s {
        if r < 32 || r > 126 { // what are these magic numbers?
            return fmt.Errorf("bad char: %c", r)
        }
    }
    return nil
}
```

## Resources

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Project's BEST_PRACTICES.md](./BEST_PRACTICES.md)

## Questions?

If you have questions about contributing, please:
1. Check existing issues and discussions
2. Review the BEST_PRACTICES.md file
3. Open a discussion issue for guidance

Thank you for helping improve this project! 🎉
