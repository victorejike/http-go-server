# ASCII Art Generator - Project Structure & Best Practices

## Project Overview

This is a well-organized Go project that generates ASCII art text using predefined banners. It demonstrates Go best practices including proper package organization, error handling, and code documentation.

## Project Structure

```
ascii-art/
├── cmd/
│   └── ascii-art/
│       └── main.go              # Application entry point
├── internal/
│   ├── banner/
│   │   ├── loader.go            # Banner loading and parsing
│   │   └── loader_test.go       # Banner package tests
│   ├── render/
│   │   ├── renderer.go          # ASCII art rendering logic
│   │   └── renderer_test.go     # Render package tests
│   └── validate/
│       ├── validator.go         # Input validation logic
│       └── validator_test.go    # Validation tests
├── assets/
│   └── banners/
│       ├── standard.txt         # Standard ASCII art banner
│       ├── shadow.txt           # Shadow ASCII art banner
│       └── thinkertoy.txt       # Thinkertoy ASCII art banner
├── go.mod                       # Go module definition
└── README.md                    # Project documentation
```

## Best Practices Applied

### 1. **Package Organization (Separation of Concerns)**
- **`cmd/`** - Contains application entry points
- **`internal/`** - Contains private packages not meant to be imported by external projects
- **`assets/`** - Contains non-code resources (banners)
- Each package has a single, well-defined responsibility

### 2. **Naming Conventions**
- **camelCase** for function and variable names (Go standard)
- **Exported functions** start with uppercase (e.g., `LoadBanner`, `ValidateInput`)
- **Unexported functions** start with lowercase (private to package)
- **Constants** use ALL_CAPS with underscores for readability

### 3. **Code Documentation**
- **Package comments** at the top of each file explain the package's purpose
- **Function comments** describe what each function does, parameters, and return values
- **Comments follow the Go convention**: Function name followed by description
- Inline comments explain complex logic

### 4. **Error Handling**
- **Explicit error returns** instead of panicking
- **Error wrapping** with context using `%w` format verb
- **Error messages** are clear and user-friendly
- **Validation** happens early in the pipeline

### 5. **DRY Principle (Don't Repeat Yourself)**
- **Shared constants** defined in one place (e.g., ASCII ranges)
- **Helper functions** avoid code duplication
- **Banner loading logic** is centralized in the `banner` package

### 6. **Code Quality**
- **No unnecessary comments** - code is self-explanatory
- **Consistent indentation** and formatting
- **Type definitions** (e.g., `type Banner`) improve clarity
- **Constants** for magic numbers (e.g., ASCII ranges, line heights)

### 7. **Testing**
- **Unit tests** for each package
- **Test files** placed in the same package as code
- **Table-driven tests** for comprehensive coverage
- **Helper functions** (e.g., `loadStandard`) avoid duplication in tests
- **Clear test names** that describe what is being tested

### 8. **File Organization**
- **Logical grouping** of related functionality
- **Clean separation** between logic and presentation
- **Configuration** separated from code
- **Tests** colocated with source files

## Usage

### Building the Application

```bash
go build -o ascii-art ./cmd/ascii-art
```

### Running the Application

```bash
./ascii-art "Hello"
```

### Using Different Banners

```bash
./ascii-art --banner=shadow "Hello"
./ascii-art --banner=thinkertoy "Hello"
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run specific package tests
go test ./internal/banner
go test ./internal/render
go test ./internal/validate
```

### Code Formatting

```bash
# Format all Go files
go fmt ./...

# Using goimports for automatic import management
goimports -w ./...
```

## Key Go Files

### cmd/ascii-art/main.go
- **Purpose**: Application entry point
- **Responsibilities**: 
  - Parse command-line arguments
  - Orchestrate the workflow
  - Handle errors and output

### internal/banner/loader.go
- **Purpose**: Load and parse ASCII art banner files
- **Key Function**: `LoadBanner(filename string) (Banner, error)`

### internal/render/renderer.go
- **Purpose**: Render ASCII art from input text
- **Key Functions**: 
  - `Line(text string, banner Banner) []string`
  - `GenerateArt(input string, banner Banner) string`

### internal/validate/validator.go
- **Purpose**: Validate input characters
- **Key Function**: `ValidateInput(input string) error`

## Best Practices Checklist

- [x] **KISS** (Keep It Simple Stupid) - Code is straightforward and easy to understand
- [x] **DRY** (Don't Repeat Yourself) - No code duplication
- [x] **YAGNI** (You Aren't Gonna Need It) - Only necessary code is included
- [x] **SOC** (Separation of Concerns) - Each package handles one responsibility
- [x] **Proper Error Handling** - Errors are checked and handled explicitly
- [x] **Clear Naming** - All identifiers have meaningful names
- [x] **Documentation** - All public functions and packages are documented
- [x] **Code Organization** - Logical structure with cmd/, internal/, assets/
- [x] **Testing** - Comprehensive unit tests with clear test names
- [x] **Consistent Formatting** - gofmt compliant code

## Constants and Configuration

The project uses constants for all magic numbers:
- **ASCII Range**: 32 (space) to 126 (tilde)
- **Line Height**: 8 lines per character
- **Block Size**: 9 lines per character block (1 header + 8 content)

## Error Messages

Error messages are user-friendly and provide context:
- File not found: `"error reading 'filename' banner: <details>"`
- Invalid character: `"unsupported character: X (ASCII N)"`
- Invalid banner: `"invalid banner content: <specific issue>"`

## Contributing

When contributing to this project, please:
1. Follow the existing code structure and organization
2. Add tests for new functionality
3. Document all public functions and packages
4. Keep functions focused and small
5. Use meaningful variable and function names
6. Run `gofmt` and `goimports` before committing

## References

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
