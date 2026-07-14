# Contributing to LazyVBox

## Environment

Install Go 1.22 or newer. VirtualBox is useful for manual testing, but unit tests do not require it.

```bash
go mod download
make test
make test-race
make vet
make build
```

## Code Conventions

- Keep VirtualBox integration in `internal/virtualbox`.
- Keep Bubble Tea UI logic in `internal/tui`.
- Do not call `VBoxManage` from views.
- Use UUIDs for VM operations.
- Use `exec.CommandContext` with separate arguments. Do not use `sh -c`.
- Wrap errors with `%w` when adding context.
- Keep comments brief and useful.

## Bugs

When reporting bugs, include:

- LazyVBox version.
- Go version if building from source.
- OS and architecture.
- VirtualBox version from `VBoxManage --version`.
- What action was attempted.
- Anonymized `VBoxManage` output when useful.

Do not share UUIDs, host paths, VM names or other sensitive data unless they are necessary and sanitized.

## Features

Open an issue describing the workflow, expected behavior and relevant `VBoxManage` commands. For VirtualBox-related changes, include anonymized command output where possible.

## Pull Requests

Run formatting, tests, race tests and vet before submitting:

```bash
make fmt
make test
make test-race
make vet
```
