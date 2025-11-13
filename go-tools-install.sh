#!/bin/bash
# Essential Go tools installation

echo "Installing essential Go tools..."

# Code quality (the big one)
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Vulnerability scanning
go install golang.org/x/vuln/cmd/govulncheck@latest

# Testing
go install gotest.tools/gotestsum@latest

# Code generation
go install go.uber.org/mock/mockgen@latest
go install golang.org/x/tools/cmd/stringer@latest

# Debugging
go install github.com/go-delve/delve/cmd/dlv@latest

# Imports and formatting
go install golang.org/x/tools/cmd/goimports@latest
go install mvdan.cc/gofumpt@latest

# Documentation
go install golang.org/x/tools/cmd/godoc@latest

# Performance
go install golang.org/x/perf/cmd/benchstat@latest

# Kubernetes (if doing platform work)
go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest
go install sigs.k8s.io/kind@latest

echo "Done! Tools installed to: $(go env GOPATH)/bin"
echo "Make sure $(go env GOPATH)/bin is in your PATH"