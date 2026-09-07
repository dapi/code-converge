---
title: "ADR-003: Agent-neutral workflow contract"
doc_kind: adr
doc_function: canonical
purpose: "Proposes the reusable boundary by which Code-Converge selects local agent implementations without coupling workflow state to one provider."
derived_from:
  - ../features/FT-045/brief.md
  - ../features/FT-045/design.md
  - ADR-002-deterministic-delivery-orchestration.md
status: accepted
decision_status: accepted
date: 2026-09-06
audience: humans_and_agents
must_not_define:
  - implementation_plan
---

# ADR-003: Agent-neutral workflow contract

## Контекст

`internal/workflow.Agent` currently returns `codex.ReviewResult`. Adding Pi while retaining Codex would otherwise make orchestration depend on a provider package and make every later backend add another workflow-facing provider type. The workflow must retain the host-owned checkpoint, publication and CI boundary established by ADR-002.

## Драйверы решения

- Codex remains the default and its classified-result, event and exit semantics remain compatible.
- A selected backend must expose one complete review verdict and two remediation operations.
- Provider protocol parsing, process invocation and tool isolation must remain outside workflow.
- Repository snapshot preparation, checkpointing, publication and CI remain host responsibilities.

## Рассмотренные варианты

| Вариант | Плюсы | Минусы | Почему рассматривается как основной кандидат / не основной кандидат |
| --- | --- | --- | --- |
| Keep `workflow.Agent` returning `codex.ReviewResult` | Smallest immediate diff | Workflow remains provider-coupled; Pi imports Codex implementation types | Not selected. |
| Add Pi-specific branches to workflow | No shared type extraction | Duplicates state-machine behavior and risks divergent exits/events | Not selected. |
| Extract an agent-neutral contract and classified result package | Stable workflow boundary; adapters own their protocols | Moves existing shared types and updates tests | Proposed. |

## Решение

Adopt an `internal/agent` boundary that owns the backend-neutral `Agent` interface, `ReviewResult`, severity counts and exact structured findings validation reused by Codex and Pi. `internal/workflow` consumes only this package. `internal/codex` and a new `internal/pi` implement the contract; `internal/app` selects one adapter from resolved configuration. Repository snapshot, session diagnostics, publish and CI remain host-owned under ADR-002.

Accepted through the FT-045 high-risk Human Gate: the requester explicitly approved the high-risk profile, this ADR and the restricted-runtime direction in this conversation on 2026-09-06.

## Последствия

### Положительные

- Later local agent backends do not alter workflow transition policy.
- Pi and Codex have one classified report handoff and one event/exit vocabulary.
- Protocol-specific trust and failure handling stays at adapter boundaries.

### Отрицательные

- Existing Codex names and tests move to a new internal package.
- The extracted parser becomes shared critical behavior and needs regression coverage.

### Нейтральные / организационные

- ADR-002 remains authoritative for lifecycle operations.
- The architecture and README must name the generic boundary while preserving explicit Codex/Pi protocol documentation.

## Риски и mitigation

A careless extraction could alter strict parsing or counters. Move the existing implementation with characterization tests first; retain exact validation and add cross-adapter fixtures. A future backend must implement the same fail-closed contract rather than add workflow exceptions.

## Follow-up

- If accepted, realize the boundary through FT-045 `implementation-plan.md`.
- If rejected, update FT-045 design before planning; do not implement a Pi adapter against an unreviewed provider-coupled workflow contract.

## Связанные ссылки

- [FT-045 brief](../features/FT-045/brief.md)
- [FT-045 design](../features/FT-045/design.md)
- [ADR-002](ADR-002-deterministic-delivery-orchestration.md)
