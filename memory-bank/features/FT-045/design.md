---
title: "FT-045: Design"
doc_kind: feature
doc_function: canonical
purpose: "Selected Pi backend design for issue #45."
derived_from:
  - brief.md
  - ../../adr/ADR-002-deterministic-delivery-orchestration.md
  - ../../adr/ADR-003-agent-neutral-workflow-contract.md
  - ../../../README.md
status: active
audience: humans_and_agents
must_not_define:
  - ft_045_scope
  - ft_045_acceptance_criteria
  - ft_045_evidence_contract
  - implementation_sequence
---

# FT-045: Design

## Selected solution

`agent-backend=codex` remains the built-in default. `agent-backend=pi` explicitly selects a locally installed Pi executable; `pi-executable` selects its command and defaults to `pi`. Both settings use existing CLI > project > user > environment > built-in precedence. Before constructing a selected Pi workflow, Code-Converge runs `pi-executable --help` and fail-closes unless the required non-interactive JSON, isolation and edit-tool flags are advertised.

The operator-owned Pi installation owns provider selection, credentials, model, thinking and transport. Code-Converge does not copy, inject, validate or report those values, and does not fall back to Codex after a selected Pi invocation fails.

`internal/agent` owns the provider-neutral `Agent`, result, counts and strict report parser (ADR-003). `internal/app` constructs precisely one adapter. The workflow remains the sole owner of checkpoint, commit, push, pull-request and CI lifecycle operations (ADR-002).

## Pi invocation contract

### Review

Code-Converge prepares the existing private merge-base-to-worktree `ReviewTarget`, obtains its staged diff through the existing scoped Git environment, and sends that patch in Pi's prompt. Pi is started fresh with:

```text
pi --print --mode json --no-session --no-extensions --no-skills \
  --no-prompt-templates --no-themes --no-context-files --no-approve --no-tools
```

The process receives no review tools, shell commands, repository path or mutable Git index. It can review only the host-provided patch.

After a zero process exit, the adapter accepts exactly one assistant-role `message_end` event with one non-empty text block from complete JSONL stdout. That text is the sole report carrier and must pass `agent.ParseStructuredReview`; malformed JSONL, partial output, absent or multiple candidates and invalid reports fail operationally. stderr and other events are diagnostics, not report input.

### Remediation

Fix findings and Fix CI each start a new stateless Pi process in the current worktree with project resources disabled. They allow only Pi's `read`, `edit` and `write` tools: Pi can remediate files but cannot execute shell, Git or GitHub commands. The working-directory filesystem scope of Pi's built-in file tools is owned by the operator's Pi runtime, not by Code-Converge; Code-Converge makes no sandbox containment claim. The validated report is passed only to Fix findings. Pi never receives host-owned publication or CI operations; the workflow performs those after agent completion.

## Invariants

- An unselected run uses the unchanged Codex adapter path.
- A selected Pi failure never selects Codex.
- Only an exact structured report can classify a Pi review as clean or findings.
- Pi review has no enabled tools and receives only the private patch.
- Each Pi stage is a fresh process; publication and CI ownership stay with Code-Converge.

## Failure handling

| Failure | Outcome |
| --- | --- |
| Invalid backend or empty executable | configuration failure before workflow start |
| Pi unavailable, cancelled or non-zero exit | operational failure; no fallback |
| Missing, malformed, partial or ambiguous JSONL | operational failure; never clean |
| Invalid structured final text | operational failure; never clean |
| Fix findings/Fix CI failure | existing workflow failure and exit semantics |

## Trade-offs

Pi's provider runtime is deliberately the operator's local Pi runtime, rather than a Code-Converge-managed credential, network or filesystem sandbox boundary. Review exposure is limited at the Pi protocol layer by providing only the prepared patch and no Pi tools. Remediation is intentionally writable through edit-only Pi tools; shell, Git and GitHub tools are excluded so the host retains delivery lifecycle control.

## Traceability

| Requirement | Design coverage |
| --- | --- |
| `REQ-01`, `REQ-05` | explicit backend/executable settings and default Codex path |
| `REQ-02` | private patch review with stateless no-tool Pi invocation |
| `REQ-03` | exact JSONL `message_end` and shared strict parser |
| `REQ-04` | fresh fix processes and host-owned lifecycle |
| `REQ-06`, `REQ-07` | adapter/config tests and README contract |
