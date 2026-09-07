---
title: "FT-045: Pi agent backend"
doc_kind: feature
doc_function: index
purpose: "Навигация по документации delivery-единицы issue #45; сначала открывай canonical brief, downstream routes добавляются после соответствующих gates."
derived_from:
  - ../../dna/governance.md
  - brief.md
status: active
audience: humans_and_agents
---

# FT-045: Pi agent backend

## О разделе

Этот package фиксирует delivery-единицу issue #45: поддержку Pi как явно выбранного второго agent backend при сохранении Codex default и host-owned workflow. Canonical problem space, validation profile и verify contract принадлежат `brief.md`. Реализация использует операторский локальный Pi runtime: Code-Converge не управляет provider, credentials, model, thinking или transport.

## Аннотированный индекс

- [`brief.md`](brief.md) — canonical problem-space owner: scope, non-scope, constraints, validation profile и verify contract.
- [`design.md`](design.md) — canonical solution-space owner: Pi protocol, restricted runtime boundary, contracts, failures and rollout/backout.
- [`implementation-plan.md`](implementation-plan.md) — active derived execution plan: ordered work, sandbox preflight, checks, evidence and stop conditions after the high-risk Human Gate.
