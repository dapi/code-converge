// Package pi adapts the locally configured Pi CLI to Code-Converge's agent contract.
package pi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dapi/code-converge/internal/agent"
	"github.com/dapi/code-converge/internal/config"
	"github.com/dapi/code-converge/internal/repository"
	"github.com/dapi/code-converge/internal/runner"
)

var requiredCLIFlags = []string{"--print", "--mode", "--no-session", "--no-extensions", "--no-skills", "--no-prompt-templates", "--no-themes", "--no-context-files", "--no-approve", "--no-tools", "--tools"}

// Validate confirms that the selected executable exposes the non-interactive
// protocol and isolation flags required by this adapter before a workflow starts.
func Validate(ctx context.Context, r runner.Runner, executable string) error {
	result, err := r.Run(ctx, runner.Invocation{Executable: executable, Args: []string{"--help"}})
	if err != nil {
		return fmt.Errorf("inspect Pi CLI capabilities: %w", err)
	}
	help := result.Stdout + "\n" + result.Stderr
	for _, flag := range requiredCLIFlags {
		if !strings.Contains(help, flag) {
			return fmt.Errorf("Pi executable does not support required %s capability", flag)
		}
	}
	return nil
}

type Adapter struct {
	Runner        runner.Runner
	Config        config.Config
	ReviewScope   *repository.ReviewScope
	Output        func(source string, data []byte)
	documentPaths []string
}

func (a *Adapter) Review(ctx context.Context) (agent.ReviewResult, error) {
	if a.ReviewScope == nil {
		return agent.ReviewResult{}, errors.New("review scope is required")
	}
	target, err := a.ReviewScope.Prepare(ctx)
	if err != nil {
		return agent.ReviewResult{}, err
	}
	if strings.TrimSpace(target.BaseCommit) == "" || strings.TrimSpace(target.MergeBase) == "" {
		return agent.ReviewResult{}, errors.New("review target requires a selected base commit and merge base")
	}
	a.documentPaths = append(a.documentPaths[:0], target.DocumentPaths...)
	if a.Config.DocumentReview && len(target.DocumentPaths) == 0 {
		return agent.ReviewResult{Clean: true, ScopeEmpty: true, Scope: target}, nil
	}
	patch, err := reviewPatch(ctx, a.Runner, target)
	if err != nil {
		return agent.ReviewResult{}, err
	}
	result, err := a.Runner.Run(ctx, runner.Invocation{
		Executable: a.Config.PiExecutable,
		Args:       []string{"--print", "--mode", "json", "--no-session", "--no-extensions", "--no-skills", "--no-prompt-templates", "--no-themes", "--no-context-files", "--no-approve", "--no-tools"},
		Stdin:      reviewPrompt(target, a.Config, patch),
	})
	if err != nil {
		return agent.ReviewResult{}, err
	}
	report, err := finalAssistantMessage(result.Stdout)
	if err != nil {
		return agent.ReviewResult{}, err
	}
	review, err := agent.ParseStructuredReview([]byte(report))
	if err != nil {
		return agent.ReviewResult{}, err
	}
	review.Report = strings.TrimSpace(report)
	review.Scope = target
	return review, nil
}

func (a *Adapter) FixFindings(ctx context.Context, report string) error {
	prompt := a.Config.FixPrompt + "\n\nReview findings to address:\n\n" + report
	if a.Config.DocumentReview {
		if len(a.documentPaths) == 0 {
			return errors.New("document review fix scope is unavailable")
		}
		prompt += "\n\nDocument fix scope:\nFix only confirmed findings in the eligible Markdown paths listed below. Do not inspect or modify any other file in the worktree.\n" + strings.Join(a.documentPaths, "\n")
	}
	_, err := a.Runner.Run(ctx, runner.Invocation{Executable: a.Config.PiExecutable, Args: interactiveArgs(), Stdin: prompt, Output: a.output()})
	return err
}

func (a *Adapter) FixCI(ctx context.Context) error {
	_, err := a.Runner.Run(ctx, runner.Invocation{Executable: a.Config.PiExecutable, Args: interactiveArgs(), Stdin: a.Config.CIFixPrompt, Output: a.output()})
	return err
}

func interactiveArgs() []string {
	// Remediation can read and edit only the current worktree. In particular, it
	// cannot use Pi's bash tool to perform host-owned Git or GitHub operations.
	return []string{"--print", "--no-session", "--no-extensions", "--no-skills", "--no-prompt-templates", "--no-themes", "--no-context-files", "--no-approve", "--tools", "read,edit,write"}
}

func reviewPatch(ctx context.Context, r runner.Runner, target repository.ReviewTarget) (string, error) {
	args := []string{"diff", "--cached", target.MergeBase}
	if len(target.DocumentPaths) > 0 {
		args = append(args, "--")
		for _, path := range target.DocumentPaths {
			args = append(args, ":(top,literal)"+path)
		}
	}
	result, err := r.Run(ctx, runner.Invocation{Executable: scopedGitExecutable(target), Args: args, Env: target.Env, UnsetEnv: target.UnsetEnv})
	if err != nil {
		return "", fmt.Errorf("read private review patch: %w", err)
	}
	return result.Stdout, nil
}

func scopedGitExecutable(target repository.ReviewTarget) string {
	for _, value := range target.Env {
		if path, ok := strings.CutPrefix(value, "PATH="); ok && path != "" {
			return filepath.Join(strings.Split(path, string(filepath.ListSeparator))[0], "git")
		}
	}
	return "git"
}

func reviewPrompt(target repository.ReviewTarget, cfg config.Config, patch string) string {
	prompt := fmt.Sprintf(`Review the following private Git diff from merge base %s. Return only one JSON object with exactly this schema:
{"findings":[{"title":"string","body":"string","confidence_score":0,"priority":0,"code_location":{"absolute_file_path":"string","line_range":{"start":1,"end":1}}}],"overall_correctness":"string","overall_explanation":"string","overall_confidence_score":0}

Use an empty findings array when there are no actionable findings. Priority must be 0, 1, 2, or 3. Do not use tools. Do not add Markdown or prose outside the JSON object.

PATCH:\n%s`, target.MergeBase, patch)
	if cfg.ReviewPrompt != "" {
		prompt += "\n\nAdditional review criteria:\n\n" + cfg.ReviewPrompt
	}
	if cfg.DocumentReview {
		prompt += "\n\nEligible Markdown paths:\n" + strings.Join(target.DocumentPaths, "\n")
	}
	return prompt
}

type event struct {
	Type    string `json:"type"`
	Message *struct {
		Role    string `json:"role"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"message"`
}

func finalAssistantMessage(output string) (string, error) {
	if !strings.HasSuffix(output, "\n") {
		return "", errors.New("Pi JSONL output has a partial final line")
	}
	var candidate string
	found, settled, candidateIsLast := false, false, false
	scanner := bufio.NewScanner(strings.NewReader(output))
	buffer := make([]byte, 0, 64*1024)
	scanner.Buffer(buffer, 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var item event
		if err := json.Unmarshal([]byte(line), &item); err != nil {
			return "", fmt.Errorf("parse Pi JSONL event: %w", err)
		}
		if settled {
			return "", errors.New("Pi output contains an event after agent_settled")
		}
		if item.Type == "agent_settled" {
			if !candidateIsLast {
				return "", errors.New("Pi output has no final assistant message before agent_settled")
			}
			settled = true
			continue
		}
		candidateIsLast = false
		if item.Type != "message_end" {
			continue
		}
		if item.Message == nil || item.Message.Role != "assistant" {
			return "", errors.New("Pi message_end is not an assistant message")
		}
		if found {
			return "", errors.New("Pi output contains multiple assistant message_end events")
		}
		if len(item.Message.Content) != 1 || item.Message.Content[0].Type != "text" || item.Message.Content[0].Text == "" {
			return "", errors.New("Pi final assistant message must contain exactly one non-empty text block")
		}
		candidate, found, candidateIsLast = item.Message.Content[0].Text, true, true
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read Pi JSONL output: %w", err)
	}
	if !found {
		return "", errors.New("Pi output has no assistant message_end event")
	}
	if !settled {
		return "", errors.New("Pi output has no agent_settled event")
	}
	return candidate, nil
}

func (a *Adapter) output() func(runner.Output) {
	if a.Output == nil {
		return nil
	}
	return func(chunk runner.Output) { a.Output(chunk.Source, chunk.Data) }
}
