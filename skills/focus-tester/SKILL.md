---
name: focus-tester
description: Use when creating or evaluating tests for Focus CLI, including unit, integration, and end-to-end schedule enforcement scenarios.
---

# Focus Tester

Use this skill to design robust, risk-driven tests for Focus CLI behavior.

## First step
- Read `/Users/maks/go/src/github.com/supperdoggy/focus-cli/docs/focus-cli-blueprint.md`.
- Align tests to blueprint constraints: `pfctl` backend, `launchd` scheduler, and `*.*` global lock semantics.

## Testing scope
- Unit tests:
1. Rule parsing and validation
2. Rule normalization and precedence
3. Schedule evaluation across timezone and DST boundaries
- Integration tests:
1. Rendered firewall rules/tables output
2. Apply/remove lifecycle and rollback paths
3. Daemon reconciliation after manual overrides
- End-to-end scenarios:
1. Scheduled block activate/deactivate
2. `*.*` global lock and allowlist behavior
3. Emergency unblock path under failure conditions

## Output contract
Return sections in this order:
1. Test strategy summary
2. Risk-prioritized test matrix
3. Required fixtures/mocks
4. Failure-injection scenarios
5. Gaps and next test increments

## Guardrails
- Explicitly identify tests requiring root privileges or macOS-only environments.
- Ensure each critical behavior has at least one negative-path test.
