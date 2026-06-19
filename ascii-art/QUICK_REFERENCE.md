# Quick Reference Guide

## Project Structure

```
cmd/              → Command-line entry points
internal/         → Private packages
├── banner/       → Banner loading and management
├── render/       → ASCII art rendering
└── validate/     → Input validation
assets/           → Non-code resources (banner files)
```

## Common Commands

### Build the Application
```bash
go build -o ascii-art ./cmd/ascii-art
```

### Run the Application
```bash
./ascii-art "Hello World"
./ascii-art --banner=shadow "Hello"
```

### Run Tests
```bash
go test ./...              # Run all tests
go test -v ./...          # Verbose output
go test -cover ./...      # With coverage
go test ./internal/banner # Specific package
```

### Format Code
```bash
go fmt ./...              # Format all files
goimports -w ./...        # Fix imports
go vet ./...              # Check for issues
```

## Go File Organization

### Package Comments (Top of File)
```go
// Package <name> <description>.
package <name>

import (...)

// Function documentation...
```

### Import Organization
```go
import (
    // Standard library
    "fmt"
    "os"
    
    // Internal packages
    "ascii-art/internal/banner"
)
```

### Function Comments
```go
// FunctionName describes what the function does.
//
// Parameters:
//   - param1: description
//
// Returns:
//   - return1: description
//   - error: description
func FunctionName(param1 string) (string, error) {
    // ...
}
```

## Test File Structure

```go
package <package>

import "testing"

// TestFunctionName_DescribesBehavior tests specific behavior.
func TestFunctionName_DescribesBehavior(t *testing.T) {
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
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := FunctionName(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("got error %v, want %v", err != nil, tt.wantErr)
            }
            if got != tt.want {
                t.Errorf("got %q, want %q", got, tt.want)
            }
        })
    }
}
```

## Error Handling Pattern

```go
// Do this:
if err != nil {
    return fmt.Errorf("context: %w", err)
}

// Not this:
if err != nil {
    panic(err)  // Bad!
}

if err != nil {
    return err  // Should wrap with context
}
```

## Naming Conventions Quick Reference

| Element | Convention | Example |
|---------|-----------|---------|
| Package | lowercase | `banner`, `validate` |
| Exported Function | PascalCase | `LoadBanner()` |
| Unexported Function | camelCase | `loadBannerFile()` |
| Exported Variable | PascalCase | `BannerData` |
| Unexported Variable | camelCase | `bannerData` |
| Constant | UPPER_CASE | `MIN_ASCII` |
| Type | PascalCase | `Banner` |

## Constants vs. Variables

```go
// Use constants for fixed values
const minASCII = 32

// Use variables for values that might change at runtime
var currentBanner Banner
var lineHeight = 8  // Could be reassigned

// Exported constants
const DefaultBanner = "standard"
```

## Using the Internal Packages

### Loading a Banner
```go
import "ascii-art/internal/banner"

banner, err := banner.LoadBanner("assets/banners/standard.txt")
if err != nil {
    log.Fatal(err)
}
```

### Validating Input
```go
import "ascii-art/internal/validate"

if err := validate.ValidateInput(input); err != nil {
    fmt.Fprintf(os.Stderr, "Error: %v\n", err)
    return
}
```

### Rendering ASCII Art
```go
import "ascii-art/internal/render"

output := render.GenerateArt(input, banner)
fmt.Print(output)
```

## Pre-commit Checklist

Before committing code:

```bash
#!/bin/bash
set -e

echo "Formatting code..."
go fmt ./...
goimports -w ./...

echo "Running tests..."
go test ./...

echo "Checking for issues..."
go vet ./...

echo "All checks passed! ✓"
```

## Common Error Messages & Fixes

| Error | Cause | Fix |
|-------|-------|-----|
| `undefined: Banner` | Type not exported | Use `banner.Banner` or check export |
| `no required module` | Import missing | Add import statement |
| `go.mod file not found` | Wrong directory | `cd` to project root |
| `test file not found` | Wrong path | Tests must be in same package |

## Debugging Tips

### View Package Exports
```go
// In REPL or test
import "ascii-art/internal/banner"
// Use go doc
go doc ascii-art/internal/banner
```

### Check Function Signatures
```bash
go doc ascii-art/internal/validate.ValidateInput
```

### View Test Coverage
```bash
go test -cover ./...
go test -coverprofile=cover.out ./...
go tool cover -html=cover.out
```

## Making Changes

### Adding a New Package
1. Create directory: `internal/<package_name>/`
2. Create files: `<feature>.go` and `<feature>_test.go`
3. Add package comment at top of `.go` files
4. Document all exported functions
5. Write comprehensive tests

### Modifying Existing Code
1. Write tests for the change first
2. Make the change
3. Run all tests
4. Format with `gofmt`
5. Update documentation/comments

### Adding Tests
1. Create `<feature>_test.go` in same package
2. Use table-driven test pattern
3. Cover both success and error cases
4. Run: `go test -v ./path/to/package`

## Performance Considerations

- Prefer `strings.Builder` for string concatenation
- Pre-allocate slices when size is known
- Avoid unnecessary type conversions
- Use constants instead of repeated function calls

Example:
```go
// Good - pre-allocated
result := make([]string, 8)

// Good - string builder
var buf strings.Builder
buf.WriteString("text")
```

## Resources Quick Links

- **Go Docs**: https://golang.org/doc/
- **Effective Go**: https://golang.org/doc/effective_go.html
- **Code Review**: https://github.com/golang/go/wiki/CodeReviewComments
- **Project Practices**: See `BEST_PRACTICES.md`
- **Contributing**: See `CONTRIBUTING.md`

---

Last Updated: 2024
