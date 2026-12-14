# go-learning

A hands-on Go learning repository focused on programming fundamentals through practical examples and exercises.

## Learning Topics

### Go Fundamentals
- Go program structure and packages
- Variables, constants, and data types
- Type inference and zero values
- Arithmetic, assignment, comparison, and logical operators
- Conditional statements and loops
- Functions and return values
- Arrays and slices
- Maps and key-value operations
- Structs and struct slices
- Iterating over collections using `range`

### Go Programming Concepts
- Pointers and memory addresses
- Struct methods and receivers
- Value receivers and pointer receivers
- Interfaces and implicit implementation
- Error handling with `error`, `errors.New()`, and `fmt.Errorf()`
- Custom packages and package imports
- Exported and unexported identifiers

### Go Modules and Dependency Management
- Go modules and `go.mod`
- Module paths and package import paths
- `go.sum` and dependency integrity
- Managing dependencies with `go get`
- Synchronizing dependencies with `go mod tidy`
- Downloading dependencies with `go mod download`
- Discovering packages with `go list`

### Go Testing and Code Quality
- Unit testing with the `testing` package
- Table-driven tests and subtests
- Error validation and test assertions
- Test coverage and coverage reports
- Code formatting with `gofmt`
- Static analysis with `go vet`

## Common Go Commands

| Command | Purpose |
|---|---|
| `go run .` | Compile and execute the current application |
| `go build .` | Build the current package |
| `go build ./...` | Compile all packages in the module |
| `go install .` | Build and install the executable |
| `go test ./...` | Run tests across all packages |
| `go test -v ./...` | Run tests with verbose output |
| `go test -cover` | Display test coverage |
| `go test -coverprofile coverage.out` | Generate a coverage profile |
| `go tool cover -func coverage.out` | Display coverage by function |
| `go tool cover -html=coverage.out` | Generate an HTML coverage report |
| `go fmt ./...` | Format Go packages |
| `go vet ./...` | Analyze packages for suspicious code |
| `go list ./...` | List packages in the module |
| `go mod tidy` | Synchronize module dependencies |
| `go mod download` | Download required modules |

## Project Structure

```text
go-learning/
├── go.mod
├── hello.go
├── maps.go
├── pointer.go
├── error.go
├── validation_test.go
└── resource/
    └── resource.go
```

The repository contains a root package and a custom `resource` subpackage.

The root `go.mod` file manages the module and its packages. Subpackages do not require separate `go.mod` files.

## Purpose

Build a solid foundation in Go for DevOps and DevSecOps automation, scripting, and infrastructure tooling.
