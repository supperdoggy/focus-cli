# Focus CLI Blueprint

## Product intent
Focus CLI is a Go-based macOS CLI that enforces screen-time boundaries by blocking outbound network access during configured schedules.

The system blocks:
- Domain-based entries such as `youtube.com`
- IP or CIDR entries such as `1.2.3.4` or `10.0.0.0/24`
- Pattern entries (regex-like domain rules) that expand to domain candidates before enforcement
- Global lock entry `*.*`, which means "block all internet traffic except explicit allowlist items"

## Rule model
- Rules are stored as normalized entries with a type: `domain`, `ip`, `cidr`, `pattern`, or `global`.
- `*.*` maps to `global` and has higher priority than all deny rules.
- Pattern rules are evaluated against candidate hostnames and resolved to IP targets before applying firewall tables.
- Domain and pattern-derived targets must be refreshed on TTL or periodic reconciliation.
- Invalid entries are rejected at validation time with clear user feedback.

## Enforcement model (macOS `pfctl`)
- Use a dedicated `pf` anchor and tables managed by Focus CLI.
- Apply flow:
1. Build effective deny/allow tables from the current schedule window.
2. Write/update anchor rules and tables atomically.
3. Load changes via `pfctl` and verify activation.
- Remove flow:
1. Flush Focus CLI anchor tables.
2. Remove or disable Focus CLI rules.
3. Verify no stale deny rules remain.
- Rollback safety:
1. Keep a last-known-good rendered ruleset.
2. Revert automatically on apply failure.
3. Never modify unrelated user firewall anchors.

## Scheduling model (`launchd`)
- `launchd` daemon is the source of truth for automatic enforcement.
- Schedule windows are evaluated in local timezone and must support:
1. Cross-midnight windows
2. Day-of-week boundaries
3. DST transitions
- Manual commands can force `enable`, `disable`, or `status`, but daemon reconciliation restores scheduled state.

## Safety model
- Maintain a small default allowlist for system-critical connectivity when in global lock mode (for example local network essentials if configured by user policy).
- Provide emergency unblock command path that clears Focus CLI anchor quickly.
- Require explicit user confirmation before enabling persistent global lock mode.
- Write audit logs for:
1. Schedule transitions
2. Rule compilation result
3. Apply/remove events
4. Rollback or failure conditions

## Non-goals for v1
- Deep packet inspection
- Content-aware filtering beyond host/IP level
- Cross-platform firewall backends (macOS only in this blueprint)
