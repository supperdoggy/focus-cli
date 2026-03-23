---
name: focus-business-logic-review
description: Use when validating Focus CLI behavior, schedule semantics, rule precedence, and policy safety before implementation.
---

# Focus Business Logic Review

Use this skill for requirement shaping, business logic validation, and policy-risk analysis for Focus CLI.

## First step
- Read `/Users/maks/go/src/github.com/supperdoggy/focus-cli/docs/focus-cli-blueprint.md`.
- Treat this blueprint as the default architecture baseline: `pfctl` enforcement with `launchd` scheduling.

## What to review
- Rule semantics and precedence:
1. `*.*` must be interpreted as global lock.
2. Allowlist behavior must stay explicit and auditable.
3. Domain/IP/pattern normalization must be deterministic.
- Schedule semantics:
1. Cross-midnight windows
2. Timezone handling
3. DST boundary behavior
- Operational safety:
1. Emergency unblock path
2. Rollback requirements
3. Risk of stale rules or partial apply

## Output contract
Return sections in this order:
1. Decision summary
2. Requirement gaps
3. Policy conflicts
4. Edge-case matrix (input, expected behavior, risk)
5. Risk ranking (`P0`/`P1`/`P2`)
6. Acceptance criteria

## Guardrails
- Do not downgrade enforcement to DNS-only approaches unless explicitly requested.
- Call out where a proposed feature conflicts with the shared blueprint.
- Keep recommendations implementation-feasible for Go CLI + macOS firewall constraints.
