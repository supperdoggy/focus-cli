# focus-cli

`focus-cli` is a macOS-focused Go CLI for managing screen time by blocking network access to a blacklist of websites/IPs during scheduled windows.

It uses:
- `pfctl` anchor rules for network blocking
- `launchd` (`LaunchDaemon`) for periodic schedule reconciliation
- Persistent JSON config storage on disk

Supported rule inputs:
- Domain rules like `youtube.com`
- IP/CIDR rules
- Regex-style pattern rules (accepted in config; currently not enforceable by `pfctl` tables)
- `*.*` global lock mode (block all internet traffic except explicit allowlist rules)

## Current status

The app is runnable and enforces real firewall rules when executed with root privileges.

## Requirements

- Go `1.22+`
- macOS
- `sudo` access for `enforce on/off` and `daemon install/uninstall`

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
focus-cli allow add <rule>
focus-cli allow list
focus-cli allow clear
focus-cli schedule add <days_csv> <start_HH:MM> <end_HH:MM> [timezone]
focus-cli schedule list
focus-cli schedule clear
focus-cli enforce on|off
focus-cli daemon install|uninstall|status|reconcile
```

## Build and run (recommended)

```bash
go build -o ./bin/focus-cli ./cmd/focus-cli

# Configure rules/schedule (regular user is fine if config path is writable)
./bin/focus-cli rule add youtube.com
./bin/focus-cli rule add '*.*'
./bin/focus-cli allow add 1.1.1.1
./bin/focus-cli schedule add mon,tue,wed,thu,fri 09:00 18:00 Europe/Prague

# Apply immediately (requires root)
sudo ./bin/focus-cli enforce on

# Install launchd daemon to reconcile every minute (requires root)
sudo FOCUS_BINARY_PATH="$(pwd)/bin/focus-cli" ./bin/focus-cli daemon install
sudo ./bin/focus-cli daemon status
```

To disable and remove daemon:

```bash
sudo ./bin/focus-cli enforce off
sudo ./bin/focus-cli daemon uninstall
```

## Configuration path and env vars

Default config path:
- `~/.focus-cli/config.json`

When you run with `sudo`, `focus-cli` reuses the invoking user's home config path via `SUDO_USER`, so `rule add` and `sudo enforce on` use the same config by default.

Useful env vars:
- `FOCUS_CONFIG_PATH`: override config file location
- `FOCUS_DRY_RUN=1`: disable real `pfctl`/`launchd` mutations
- `FOCUS_PF_ANCHOR`: override pf anchor (default `com.apple/focuscli`)
- `FOCUS_LAUNCHD_LABEL`: override launchd label
- `FOCUS_LAUNCHD_PLIST`: override plist output path
- `FOCUS_BINARY_PATH`: binary path used in generated launchd plist

## How scheduling works

- `daemon install` creates a LaunchDaemon that executes `focus-cli daemon reconcile` every 60 seconds.
- `daemon reconcile` evaluates configured windows in their declared timezone.
- If currently inside a window, deny rules are applied.
- If outside all windows, Focus CLI-managed firewall rules are cleared.

## Project structure

```text
cmd/focus-cli/                # CLI entrypoint
internal/app/                 # Command routing and orchestration
internal/domain/rules/        # Rule parsing/normalization
internal/domain/schedule/     # Time-window logic (including cross-midnight)
internal/domain/policy/       # Policy model (deny rules, allowlist, windows)
internal/firewall/            # Firewall interface
internal/firewall/pfctl/      # Real pfctl manager
internal/runtime/             # Runtime path/env defaults
internal/scheduler/           # Scheduler interface
internal/scheduler/launchd/   # Real launchd manager
internal/store/               # Policy persistence interface
internal/store/file/          # JSON file store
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

- Add richer pattern-rule enforcement strategy for domain expansion.
- Add integration tests for schedule transitions and rollback behavior.
- Add safe allowlist defaults for global-lock mode.

## Safety note

`*.*` can block all outbound internet traffic. Keep an emergency path ready:
- `sudo focus-cli enforce off`
- `sudo focus-cli daemon uninstall`
