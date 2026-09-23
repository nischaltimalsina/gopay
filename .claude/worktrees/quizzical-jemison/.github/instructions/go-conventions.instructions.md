---
description: "Use when writing or reviewing Go code in the payment system. Covers Go conventions, error handling, and project-specific patterns."
applyTo: "**/*.go"
---

# Go Code Conventions

- Money amounts: `int64` in paisa — never `float64`
- Errors: wrap with `fmt.Errorf("operation: %w", err)` — always add context
- DB queries: parameterized only (`$1, $2`) — never string concatenation
- Logging: structured JSON via project logger — no `fmt.Println` or `log.Println`
- Context: pass `context.Context` as first param to all service/repo methods
- Naming: `internal/float/service.go`, `internal/float/repository.go`, `internal/float/models.go`
- Tests: `_test.go` in same package, table-driven tests preferred, use `-race`
- Imports: stdlib → external → internal (grouped with blank lines)
