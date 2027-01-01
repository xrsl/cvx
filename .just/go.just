# The Go CLI.
import 'shared.just'

set default-list
set working-directory := '..'

# Run the tests: every package, or `just go test -run TestFoo ./pkg/retry`
[positional-arguments]
test *args='./...': && (_ok "go tests passed")
    go test "$@"

# Write coverage.html
cover: && (_ok "go coverage: coverage.html")
    go test -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html

# Rewrite code to current Go idioms, then tidy go.mod
fix: && (_ok "go code modernized")
    go fix ./...
    go mod tidy
