# Changelog

All notable changes to this project will be documented in this file.

The format is based on Keep a Changelog, and this project follows semantic versioning after the MVP stabilizes.

## [v0.1.0] - 2026-07-14

### Added

- First public MVP release.
- Bubble Tea TUI for listing local VirtualBox VMs.
- `VBoxManage` client with timeouts and UUID-based operations.
- Normalized VM states and action validation.
- Start, ACPI shutdown, power off, reset, pause, resume and save state actions.
- Search and filtering.
- Confirmation dialogs for dangerous actions.
- Release installer that downloads binaries and verifies SHA-256 checksums.
- Linux amd64 and arm64 release artifacts.
- CI and tag-based GitHub Release automation.
- Search, auto-refresh, notifications, help panel, ASCII mode and no-color mode.
- Unit tests for parsers, states and core TUI update logic.
- Makefile, source installer and GitHub Actions workflows.
