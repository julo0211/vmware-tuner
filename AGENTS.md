# AGENTS.md

Welcome, Agent! This document outlines the development guidelines, structure, and best practices for contributing to the `vmware-tuner` project.

## 1. Project Overview

`vmware-tuner` is a comprehensive, safe, and interactive utility for optimizing, auditing, and maintaining Linux virtual machines on VMware (ESXi/Workstation). It is designed to be air-gap ready, secure, and user-friendly.

**Key Features:**
*   **Optimization:** GRUB, Sysctl, Network, Disk tuning.
*   **Safety:** Backup/Rollback (JSON manifest), non-destructive defaults.
*   **Maintenance:** Disk expansion, time sync, system cleaning.
*   **Auditing:** System scoring, log scanning.
*   **Air-Gap:** Fully functional offline mode.

## 2. Project Structure

*   **`cmd/`**: Contains the main application entry point(s).
    *   `vmware-tuner/`: The main CLI application (`main.go`).
*   **`internal/`**: Private application code.
    *   `tuner/`: Core logic packages (e.g., `audit.go`, `backup.go`, `network.go`, `sysctl.go`).
*   **`vendor/`**: Vendored dependencies for offline builds.
*   **`tests/`**: Integration/End-to-End tests (if any). Unit tests are co-located with source code (`*_test.go`).
*   **`go.mod` / `go.sum`**: Go module definition and checksums.
*   **`.golangci.yml`**: Configuration for `golangci-lint`.

## 3. Development Workflow

### Building
To build the project, run:
```bash
go build -o vmware-tuner ./cmd/vmware-tuner
```

### Running
Run the built binary with sudo privileges (required for system modifications):
```bash
sudo ./vmware-tuner
```

For non-interactive mode (automation):
```bash
sudo ./vmware-tuner --dry-run=false --install-tools=true
```

### Code Style & Linting
*   Follow standard Go formatting: `go fmt ./...`
*   Run linting checks: `golangci-lint run` (uses settings in `.golangci.yml`).

### Testing
Run unit tests for all packages:
```bash
go test -v ./...
```

## 4. Coding Standards

*   **Error Handling:** Always check and handle errors. Use `fmt.Errorf` or `errors.New` appropriately.
*   **Logging:** Use structured logging where possible or standard `log` package for simple output.
*   **Configuration:** Prefer configuration over hardcoding. Use constants or config structs.
*   **Safety:** Any function that modifies system state (files, services) **MUST** have a corresponding rollback mechanism or backup step. See `internal/tuner/backup.go`.

## 5. Safety & Security Guidelines

*   **Backups:** Before modifying any configuration file (e.g., `/etc/sysctl.conf`, `/etc/default/grub`), create a backup. The project uses a manifest-based backup system.
*   **Verification:** Verify changes where possible (e.g., `sshd -t` after editing SSH config).
*   **User Confirmation:** For destructive actions (e.g., disk expansion, sealing VM), require explicit user confirmation unless running in non-interactive mode.
*   **Root Privileges:** Ensure the application checks for root privileges at startup if performing system-level operations.

## 6. Contribution Guidelines

*   **Commits:** Write clear, descriptive commit messages.
*   **Pull Requests:** Explain the changes, potential impacts, and how they were tested.
*   **New Features:** Discuss major features with maintainers before implementation.

## 7. Troubleshooting

*   **Logs:** Check system logs (`dmesg`, `/var/log/syslog`) if specific system calls fail.
*   **Debugging:** Use `fmt.Println` or a debugger (`dlv`) for local debugging.

Thank you for your contribution!
