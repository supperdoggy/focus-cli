# focus-cli

`focus-cli` is a macOS-focused Go CLI for managing screen time by blocking network access to a blacklist of websites/IPs during scheduled windows.

The long-term enforcement target is `pfctl` + `launchd`, with support for:
- Domain rules like `youtube.com`
- IP/CIDR rules
- Regex-style pattern rules
- `*.*` global lock mode (block all internet traffic except explicit allowlist rules)

## Current status

This repository currently contains a runnable scaffold:
- CLI commands and package structure are in place.
- Rule normalization and schedule-window logic are implemented.
- `pfctl` and `launchd` adapters are currently **dry-run scaffolds** (no real system changes yet).

## Requirements

- Go `1.22+`
- macOS (target runtime for real firewall/scheduler integration)

## Quick start

```bash
go run ./cmd/focus-cli --help
```

## Commands

```text
focus-cli status
focus-cli rule add <rule>
focus-cli rule list
focus-cli rule clear
focus-cli schedule add <days_csv> <start_HH:MM> <end_HH:MM> [timezone]
focus-cli schedule list
focus-cli schedule clear
focus-cli enforce on|off
focus-cli daemon install|uninstall|status|reconcile
```

## Example flow

```bash
# Add a blocked domain and global lock
go run ./cmd/focus-cli rule add youtube.com
go run ./cmd/focus-cli rule add '*.*'

# Add a weekday blocking schedule
go run ./cmd/focus-cli schedule add mon,tue,wed,thu,fri 09:00 18:00 Europe/Prague

# Install scheduler and reconcile current state
go run ./cmd/focus-cli daemon install
go run ./cmd/focus-cli daemon reconcile

# Check current status
go run ./cmd/focus-cli status
```

## Project structure

```text
cmd/focus-cli/                # CLI entrypoint
internal/app/                 # Command routing and orchestration
internal/domain/rules/        # Rule parsing/normalization
internal/domain/schedule/     # Time-window logic (including cross-midnight)
internal/domain/policy/       # Policy model (deny rules, allowlist, windows)
internal/firewall/            # Firewall interface
internal/firewall/pfctl/      # pfctl adapter (dry-run scaffold)
internal/scheduler/           # Scheduler interface
internal/scheduler/launchd/   # launchd adapter (dry-run scaffold)
internal/store/               # Policy persistence interface
internal/store/memory/        # In-memory store implementation
docs/focus-cli-blueprint.md   # Architecture and behavior blueprint
skills/                       # Repo-local Codex skill agents
```

## Development

Run formatting and tests:

```bash
gofmt -w cmd internal
go test ./...
```

## Roadmap

- Replace dry-run `pfctl` adapter with real anchor/table apply and cleanup.
- Replace dry-run `launchd` adapter with real plist install/uninstall management.
- Add persistent on-disk policy storage.
- Add integration tests for schedule transitions and rollback behavior.

## Safety note

When real firewall integration is enabled, this tool will require elevated privileges and must implement reliable rollback and emergency unblock behavior to avoid lockout.
