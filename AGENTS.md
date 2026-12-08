# Project Overview & Stack
- Language: Go 1.27+ (see `go.mod` for exact toolchain)
- Architecture: A web service written with the Gin web framework with a JSON API, Web UI, and HTMX partials for server side rendering.

# Commands
- Test all: `go test -race ./...`
- Lint & format: `staticcheck ./...` and `gofmt -s -w .`
- Tidy modules: `go mod tidy`

# Go Conventions
- Do not use `errors.New` inside of functions, instead define errors as variables in the `pkg/errors/errors.go` file and return the variable.
- Perfer if statement; condition, declaring variables ahead of the if statement rather than using := followed by an if statement.

# Testing Rules
- Find the CI plan in the .github/workflows folder.
- Co-locate unit tests (`*_test.go`) next to implementation files.
- Prefer table-driven tests using `t.Run` subtests.
- Add a regression test for every bug fix when practical.
- Use github.com/stretchr/testify/require to make assertions in tests
- Ensure that all assertions have a message that states what the purpose of the check is

# PR Instructions
- Use conventional commits to describe the type of change, prefix the PR title with [FEAT] for features or [FIX] for bug fixes. You can also use the [CHORE], [DOCS], [STYLE], [REFACTOR], [PERF], and [TEST] prefixes where appropriate.
- Always run `staticcheck ./...` and `go test -race ./...` before committing.
