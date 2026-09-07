---
title: "FT-045: Implementation Plan"
doc_kind: feature
doc_function: derived
purpose: "Implementation and validation plan for the explicit Pi backend."
derived_from:
  - brief.md
  - design.md
  - ../../adr/ADR-003-agent-neutral-workflow-contract.md
  - ../../../README.md
status: active
audience: humans_and_agents
must_not_define:
  - ft_045_scope
  - ft_045_selected_design
  - ft_045_acceptance_criteria
---

# FT-045: Implementation Plan

## Realization

| Step | Result | Status |
| --- | --- | --- |
| `STEP-01` | Extract provider-neutral workflow contract into `internal/agent`; keep Codex behavior | complete |
| `STEP-02` | Add explicit `agent-backend` and `pi-executable` configuration and app selection | complete |
| `STEP-03` | Implement Pi review adapter: private patch prompt, no-tool stateless invocation and strict final JSONL message parsing | complete |
| `STEP-04` | Implement fresh Pi Fix findings/Fix CI invocations while retaining host workflow ownership | complete |
| `STEP-05` | Document the public contract and add focused config/app/Pi tests | complete |

## Validation contract

| Surface | Evidence |
| --- | --- |
| Neutral contract and Codex compatibility | compile checks for `internal/agent`, `internal/codex` and `internal/workflow` |
| Configuration / selection | `internal/config` and `internal/app` tests cover Pi selection and invalid configuration |
| Pi protocol | `internal/pi` tests cover a valid final assistant message, partial/missing/multiple carrier rejection and fix command selection |
| Documentation | `make docs-lint` and README link check |
| Source hygiene | `gofmt` and `git diff --check` |

## Known local validation constraint

Running Go test binaries on this machine can fail before test execution with macOS `dyld: missing LC_UUID load command` in temporary `go-build` outputs. Package compile checks (`go test -c`) are used locally until that machine/toolchain condition is repaired; published CI must run the full suite.

## Delivery gate

The requester authorized commit, push, pull request creation and review. Before merge, the published head requires independent review and required CI results.
