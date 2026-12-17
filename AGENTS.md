# AGENTS.md — Project Development Guide

Rules for AI agents and contributors working on PC Spec Checker.

## Project Overview

CLI tool that collects hardware specifications on Linux/macOS/Windows. Dependencies beyond the Go standard library are limited to the approved ones below.

**Approved external dependencies** (discuss before adding):
- `github.com/wkqco33/wcli` — CLI framework
- `github.com/wkqco33/LLM_client_go` — LLM client (`analyzer/` package, `--ai` feature)

```
main.go              # Entry point (flag parsing, flow coordination)
model/               # Data models (SystemInfo, etc.)
collector/           # OS-specific collection (factory + linux/darwin/windows)
formatter/           # Formats collected data into console text
analyzer/            # AI spec analysis (LLM client, --ai flag)
```

## Development Workflow (TDD)

This project follows **TDD (Test-Driven Development)**. Every change proceeds in this order.

1. **Write a failing test first**: add a test verifying the behavior you intend to implement.
2. **Pass with minimum implementation**: implement only enough to make the test pass.
3. **Refactor**: clean up code and remove duplication. Tests must still pass at this stage.

### Test Execution Rules

- Run `go test ./...` after every change to confirm everything passes.
- Run `go vet ./...` and `gofmt -l .` before committing.
- Use build tags (`//go:build`) so OS-independent logic stays testable on any platform.

```bash
task test            # All unit tests
go test ./...        # Run go test directly
task verify          # fmt + test + build full verification
```

### OS-specific Implementation Testing

- `collector/linux`, `collector/darwin`, and `collector/windows` are OS-dependent.
- Tests depending on real system calls (`/proc`, `sysctl`, `wmic`, `lspci`) use the same build tag.
- **Split pure parsing/validation logic into files without build tags** so it is testable on any platform.
  - Examples: `linux/parse.go`, `darwin/vmstat_parse.go`, `windows/vendor_detect.go`, `windows/parse.go` (no tag + dedicated test file)

## CLI Guidelines (clig.dev)

- **Separate output streams**: print spec results and final data only to `stdout`; print progress ("Collecting...", "Analyzing...") and warnings/errors to `stderr`.
- **Machine-readable support**: always honor `--json` and `-q`/`--quiet`.
- **Exit codes**: keep standard exit codes per error type (0: success, 1: general error, 2: usage error, 3: config error).
- **External command timeouts**: always apply a 5-second timeout guard via `exec.CommandContext` against hardware/driver hangs.

## Code Style

- Follow `gofmt`; `gofmt -l .` must be empty after changes.
- Use only the Go standard library and approved external dependencies (`wcli`, `LLM_client_go`).
- Comments in English, concise one-line summary style. Verbose explanations, AI monologues, and comments enumerating execution flow are forbidden.

## Branches / Commits and Change History

- Commit in small units; commit messages use an English Conventional Commits prefix + Korean summary.
- Commit only when tests, lint, and formatting all pass.
- Record significant user-facing changes and bug fixes in the `[Unreleased]` section of `CHANGELOG.md`.

## Performance

- Parallelize independent collection tasks with `sync.WaitGroup` (see Linux `CollectAll`).
- Collect multiple values in one call rather than repeatedly invoking external commands (spawns).

## OSS Rules

- Follow the contribution and security policies in `LICENSE` (MIT), `CONTRIBUTING.md`, and `SECURITY.md`.
- Do not commit secrets, personal data, or build artifacts (binaries).
