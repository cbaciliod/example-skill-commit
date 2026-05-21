# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Module

`github.com/cbaciliod/example-skill-commit` — Go 1.26.3, no external dependencies.

## Commands

```powershell
go build ./cmd          # compile the binary
go run ./cmd            # run without building
go test ./...           # run all tests
go vet ./...            # static analysis
```

## Architecture

Single-package Go project. The only entry point is `cmd/main.go` → `main()`. All skill logic lives there until sub-packages are introduced.

The binary is compiled to `cmd.exe` at the repo root on Windows (`go build -o cmd.exe ./cmd`).
