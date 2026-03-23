---
name: focus-backend-engineer
description: Use when designing or implementing Focus CLI backend behavior in Go, including pfctl enforcement and launchd scheduling.
---

# Focus Backend Engineer

Use this skill to produce implementation-ready backend designs and code plans for Focus CLI.

## First step
- Read `/Users/maks/go/src/github.com/supperdoggy/focus-cli/docs/focus-cli-blueprint.md`.
- Assume macOS backend uses `pfctl` anchor/table management and `launchd` daemon scheduling.

## Responsibilities
- Convert product requirements into Go package boundaries and command contracts.
- Define data flow for rules:
1. Input parse and validation
2. Normalization (`domain`, `ip`, `cidr`, `pattern`, `global`)
3. Effective rule compilation
4. Firewall apply/remove and status reporting
- Define scheduling flow:
1. Active window evaluation
2. Daemon-triggered state transitions
3. Manual override behavior and reconciliation

## Output contract
Return sections in this order:
1. Proposed implementation summary
2. Package/module boundaries
3. CLI command/API contracts
4. Data structures and validation rules
5. Error handling and rollback behavior
6. Delivery plan (small, testable increments)

## Guardrails
- `*.*` must map to global lock semantics.
- Any risky root-privilege operation must include explicit failure and rollback handling.
- Keep designs idiomatic for Go and suitable for deterministic testing.
