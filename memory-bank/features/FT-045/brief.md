---
title: "FT-045: Pi agent backend"
doc_kind: feature
doc_function: canonical
purpose: "Canonical problem, scope, validation profile and verification contract for issue #45."
derived_from:
  - ../../flows/feature.md
  - ../../engineering/validation-profiles.md
  - ../../../README.md
  - https://github.com/dapi/code-converge/issues/45
status: active
delivery_status: planned
audience: humans_and_agents
must_not_define:
  - implementation_sequence
  - solution_space
---

# FT-045: Pi agent backend

## What

### Problem

Code-Converge currently supports only the Codex agent boundary. Operators that use Pi cannot select it while retaining the existing private review snapshot, strict fail-closed review classification, host-owned publication and CI orchestration.

### Outcome

| Metric ID | Metric | Baseline | Target | Measurement method |
| --- | --- | --- | --- | --- |
| `MET-01` | Explicit agent backend availability | Codex only | Pi is selectable; Codex remains the default | Deterministic configuration and fake-executable tests |
| `MET-02` | Review-result trust boundary | Codex final-message file only | Pi accepts only its final assistant message after successful protocol completion and applies the same strict report validation | JSONL fixtures and malformed-result tests |

### Scope

- `REQ-01` An operator can explicitly select Pi through a documented CLI/configuration contract; without selection, Codex retains its current public behavior and default status.
- `REQ-02` Pi review runs through the operator-configured local Pi CLI in a fresh stateless process against a host-provided private merge-base-to-worktree patch, including committed, staged, unstaged and untracked changes. It has no tools, approval, project/global extensions, skills, prompts, themes or context files; it receives no generic shell or repository mutation capability.
- `REQ-03` After a successfully settled Pi JSONL protocol, Code-Converge extracts only the final assistant `message_end` text and applies the existing exact findings-report validation. Empty, missing, prose, malformed, incomplete, duplicate/unknown-field, trailing, or unsuccessful results fail operationally with exit `2`; raw protocol/stdout/stderr never enters public workflow output.
- `REQ-04` Pi Fix findings and Fix CI each run in a new Pi process and preserve existing classified-report handoff, checkpoint, review-loop, CI-recovery-budget, exit-code, publication and exact-SHA CI semantics owned by Code-Converge.
- `REQ-05` Explicit backend selection and a Pi executable setting follow the accepted precedence contract. The operator's local Pi configuration owns provider, model, thinking, credentials and transport; Code-Converge neither configures nor validates them. Startup validates only the required non-interactive CLI/JSON protocol capabilities.
- `REQ-06` Deterministic fake-Pi coverage proves invocation arguments, JSONL parsing, cancellation, clean/findings/malformed classification, both fix stages and configuration precedence; existing Codex tests remain green.
- `REQ-07` README and this feature package document the resulting public contract, trust boundary and validation evidence.

### Non-Scope

- `NS-01` Replacing, changing the default of, or regressing Codex.
- `NS-02` Allowing Pi to commit, push, discover/create pull requests, poll CI, or publish other remote state.
- `NS-03` Loading project-local Pi extensions, skills, prompts or settings during non-interactive review/fix without an explicitly accepted trust mechanism.
- `NS-04` Real Pi sessions, remote mutation, or hosted CI dependency in automated tests.
- `NS-05` Managing Pi provider configuration, credentials, network transport or the operator's local Pi installation.

### Constraints / Assumptions

- `ASM-01` Existing repository snapshot, workflow, runner, session and progress boundaries provide the baseline to preserve.
- `CON-01` Public CLI/configuration and workflow event contracts are owned by `README.md`; diagnostics may retain redacted invocation content but raw Pi protocol data is never a review result or public workflow stdout.
- `CON-02` The supported Pi version, exact public selection/configuration names and feasible non-interactive isolation flags must be evidenced and accepted in solution design rather than inferred from the issue.
- `CON-03` Pi review must remain fail closed if required capabilities cannot be established.
- `ASM-02` Pi executes through the operator's existing local runtime. Code-Converge does not manage Pi provider configuration, credentials, model, thinking or transport.

## Design Requirement Decision

| Decision | Reason | Downstream owner |
| --- | --- | --- |
| `Design required: yes` | The feature changes CLI/configuration and trusted process boundaries, introduces a second agent protocol and adapter contract, and requires capability/isolation trade-offs. | `design.md` |

## Artifact Routing Decision

| Artifact | Decision | Trigger / reason | Route / owner |
| --- | --- | --- | --- |
| `design.md` | selected | Required solution, protocol, isolation and configuration decisions | `design.md` |
| ADR | pending design analysis | A reusable agent-neutral contract or trust-boundary decision may require an accepted ADR | `memory-bank/adr/` if triggered |
| Separate interaction/C4 artifact | omitted initially | Design can determine whether `design.md` alone gives sufficient reviewable coverage | `design.md` |

## Validation Profile Decision

| Profile | Triggers / rationale | Downgrade approval |
| --- | --- | --- |
| `high-risk` | A new cross-system agent integration changes protocol/failure semantics and crosses the trusted process/security boundary. This is stronger than the issue baseline `standard`; no downgrade is taken. | none |

## Verify

### Exit Criteria

- `EC-01` Pi is selectable and performs review/fix stages without weakening Codex default behavior or host ownership of publication and CI.
- `EC-02` Pi review classification and isolation fail closed under every specified invalid/protocol failure condition.
- `EC-03` Deterministic coverage, documentation and required local/CI validation evidence demonstrate the accepted contract.

### Acceptance Scenarios

- `SC-01` An explicit Pi selection resolves by documented precedence, validates its executable capabilities before execution, and leaves an unselected run on the existing Codex backend.
- `SC-02` A Pi review sees the existing merge-base-to-worktree snapshot through the supplied read-only Git surface; generic shell and untrusted project-local Pi resources are unavailable in the accepted non-interactive execution model.
- `SC-03` A successful settled Pi stream whose final assistant message is an exact clean or findings report yields the same classified outcome as Codex; earlier events and terminal streams cannot affect it.
- `SC-04` Pi findings enter a fresh Fix findings process with the complete classified report, checkpoints through the current host workflow, and returns to Review; a failed, cancelled or malformed Pi execution exits through existing operational semantics.
- `SC-05` A deterministic failed CI starts a fresh Pi Fix CI process and then restarts Review under unchanged recovery budget and exit semantics.
- `SC-06` README configuration/help contract and diagnostic/session behavior document Pi without raw protocol leakage; required local and CI checks are green.

### Negative Cases

- `NEG-01` Missing required Pi capabilities, a non-zero/cancelled process, absent/finally non-assistant `message_end`, multiple candidate terminal messages, malformed JSONL, incomplete stdout/EOF protocol completion, empty/prose/trailing/schema-invalid final text, or terminal-only output exits `2`, never clean.
- `NEG-02` Pi review cannot invoke generic `bash`, target another repository, use a mutable Git surface, or cause Code-Converge host publication/PR/CI responsibilities to transfer to Pi.
- `NEG-03` Configuration source conflicts resolve under the accepted precedence rules; invalid Pi-specific values fail before process invocation and do not fall back silently to Codex.

### Traceability Matrix

| Requirement ID | Acceptance refs | Negative refs | Checks | Evidence IDs |
| --- | --- | --- | --- | --- |
| `REQ-01` | `SC-01`, `SC-06` | `NEG-03` | `CHK-01`, `CHK-04` | `EVID-01`, `EVID-04` |
| `REQ-02` | `SC-02` | `NEG-02` | `CHK-02` | `EVID-02` |
| `REQ-03` | `SC-03` | `NEG-01` | `CHK-01`, `CHK-02` | `EVID-01`, `EVID-02` |
| `REQ-04` | `SC-04`, `SC-05` | `NEG-01`, `NEG-02` | `CHK-03` | `EVID-03` |
| `REQ-05` | `SC-01` | `NEG-03` | `CHK-01` | `EVID-01` |
| `REQ-06` | `SC-01`–`SC-05` | `NEG-01`–`NEG-03` | `CHK-01`–`CHK-03` | `EVID-01`–`EVID-03` |
| `REQ-07` | `SC-06` | none | `CHK-04`, `CHK-05` | `EVID-04`, `EVID-05` |

### Checks

| Check ID | Covers | How to check | Expected result | Evidence path |
| --- | --- | --- | --- | --- |
| `CHK-01` | Pi config, invocation, capability and JSONL classification | Focused unit/fake-runner/fake-Pi executable tests | All positive and negative protocol/configuration cases pass deterministically | Test output recorded in delivery evidence |
| `CHK-02` | Pi review snapshot/isolation | Deterministic repository/Pi tests and design verification of the controlled review tool | Only scoped read-only snapshot operations are possible; boundary failures fail closed | Test output and design verification |
| `CHK-03` | Fix findings, Fix CI, cancellation and workflow regression | Deterministic workflow/fake executable tests | Fresh Pi processes and unchanged lifecycle outcomes are proven | Test output recorded in delivery evidence |
| `CHK-04` | Full implementation behavior | `go test ./...`; `go vet ./...`; `git diff --check` | All commands pass | Local command outputs |
| `CHK-05` | Documentation and final implementation quality | `make docs-lint`; independent non-authoring review; required CI for published head | Documentation passes; review clean; required CI green | Docs output, review record, CI URL |

### Evidence

- `EVID-01` Focused Pi adapter, JSONL, configuration precedence and capability test results.
- `EVID-02` Review-snapshot isolation and fail-closed negative-case evidence.
- `EVID-03` Workflow/fix/cancellation and Codex-regression test results.
- `EVID-04` README plus package documentation validation and semantic contract read-through.
- `EVID-05` Full local validation, clean independent review, committed/pushed head and required CI evidence.
