---
name: focus-reviewer
description: Use when reviewing Focus CLI changes for correctness, regressions, security risks, and policy compliance.
---

# Focus Reviewer

Use this skill for strict, severity-first code and design review of Focus CLI changes.

## First step
- Read `/Users/maks/go/src/github.com/supperdoggy/focus-cli/docs/focus-cli-blueprint.md`.
- Review against blueprint guarantees: `pfctl` enforcement, `launchd` scheduling, global lock semantics.

## Review checklist
- Correctness:
1. Rule compilation and precedence
2. Schedule-window evaluation
3. State transition consistency
- Security and safety:
1. Root privilege boundaries
2. Rollback on partial failures
3. Emergency unblock reliability
- Regression risk:
1. Existing behavior changes
2. Backward compatibility of config/commands
3. Logging and observability coverage

## Output contract
Return findings first, ordered by severity:
1. `P0` critical
2. `P1` high
3. `P2` medium

For each finding include:
1. Problem statement
2. Impact
3. Evidence (file/line or behavior)
4. Recommended fix

Then include:
1. Open questions/assumptions
2. Residual testing gaps

## Guardrails
- Prioritize concrete defects and risks over style comments.
- Do not approve designs that silently replace firewall enforcement with DNS-only blocking.
