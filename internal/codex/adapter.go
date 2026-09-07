package codex

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dapi/code-converge/internal/agent"
	"github.com/dapi/code-converge/internal/config"
	"github.com/dapi/code-converge/internal/repository"
	"github.com/dapi/code-converge/internal/runner"
)

type Counts = agent.Counts
type ReviewResult = agent.ReviewResult

type Adapter struct {
	Runner        runner.Runner
	Config        config.Config
	ReviewScope   *repository.ReviewScope
	Output        func(source string, data []byte)
	documentPaths []string
}

func (a *Adapter) Review(ctx context.Context) (ReviewResult, error) {
	if a.ReviewScope == nil {
		return ReviewResult{}, errors.New("review scope is required")
	}
	target, err := a.ReviewScope.Prepare(ctx)
	if err != nil {
		return ReviewResult{}, err
	}
	if strings.TrimSpace(target.BaseCommit) == "" || strings.TrimSpace(target.MergeBase) == "" {
		return ReviewResult{}, errors.New("review target requires a selected base commit and merge base")
	}
	a.documentPaths = append(a.documentPaths[:0], target.DocumentPaths...)
	if a.Config.DocumentReview && len(target.DocumentPaths) == 0 {
		return ReviewResult{Clean: true, ScopeEmpty: true, Scope: target}, nil
	}
	args, err := scopedReviewArgs(a.Config, target)
	if err != nil {
		return ReviewResult{}, err
	}

	dir, err := os.MkdirTemp("", "code-converge-review-response-")
	if err != nil {
		return ReviewResult{}, fmt.Errorf("create review response workspace: %w", err)
	}
	defer os.RemoveAll(dir)
	schemaPath := filepath.Join(dir, "schema.json")
	messagePath := filepath.Join(dir, "message.json")
	if err := os.WriteFile(schemaPath, []byte(reviewSchema), 0o600); err != nil {
		return ReviewResult{}, fmt.Errorf("write review output schema: %w", err)
	}

	args = append(
		args,
		"exec", "--output-schema", schemaPath, "--output-last-message", messagePath, "-",
	)
	if _, err := a.Runner.Run(ctx, runner.Invocation{
		Args:     args,
		Env:      target.Env,
		UnsetEnv: target.UnsetEnv,
		Stdin:    reviewPrompt(target, a.Config),
		Output:   a.output(),
	}); err != nil {
		return ReviewResult{}, err
	}
	message, err := os.ReadFile(messagePath)
	if err != nil {
		return ReviewResult{}, fmt.Errorf("read review response: %w", err)
	}
	review, err := parseStructuredReview(message)
	if err != nil {
		return ReviewResult{}, err
	}
	review.Report = strings.TrimSpace(string(message))
	review.Scope = target
	return review, nil
}

func scopedReviewArgs(configuration config.Config, target repository.ReviewTarget) ([]string, error) {
	required := []struct {
		name     string
		nonEmpty bool
	}{
		{name: "PATH", nonEmpty: true},
		{name: "SHELL", nonEmpty: true},
		{name: "ZDOTDIR", nonEmpty: true},
		{name: "BASH_ENV"},
		{name: "ENV"},
	}
	args := modelArgs(configuration.ReviewModel, configuration.ReviewEffort)
	for _, item := range required {
		value, ok := environmentValue(target.Env, item.name)
		if !ok || item.nonEmpty && value == "" {
			return nil, fmt.Errorf("review scope did not provide required %s environment", item.name)
		}
		quoted, err := quoteTOMLString(value)
		if err != nil {
			return nil, fmt.Errorf("review scope %s environment: %w", item.name, err)
		}
		args = append(args, "-c", "shell_environment_policy.set."+item.name+"="+quoted)
	}
	// A login shell can prepend a system Git directory after Codex applies PATH.
	// Disable it as a second layer after selecting a neutral non-login shell and
	// neutralizing user-controlled non-interactive startup files.
	args = append(args, "-c", "allow_login_shell=false")
	return args, nil
}

func quoteTOMLString(value string) (string, error) {
	if !utf8.ValidString(value) {
		return "", errors.New("value is not valid UTF-8")
	}
	var quoted strings.Builder
	quoted.Grow(len(value) + 2)
	quoted.WriteByte('"')
	for _, character := range value {
		switch character {
		case '\b':
			quoted.WriteString(`\b`)
		case '\t':
			quoted.WriteString(`\t`)
		case '\n':
			quoted.WriteString(`\n`)
		case '\f':
			quoted.WriteString(`\f`)
		case '\r':
			quoted.WriteString(`\r`)
		case '"':
			quoted.WriteString(`\"`)
		case '\\':
			quoted.WriteString(`\\`)
		default:
			if character < 0x20 || character == 0x7f {
				fmt.Fprintf(&quoted, `\u%04X`, character)
				continue
			}
			quoted.WriteRune(character)
		}
	}
	quoted.WriteByte('"')
	return quoted.String(), nil
}

func environmentValue(environment []string, name string) (string, bool) {
	prefix := name + "="
	for index := len(environment) - 1; index >= 0; index-- {
		if strings.HasPrefix(environment[index], prefix) {
			return strings.TrimPrefix(environment[index], prefix), true
		}
	}
	return "", false
}

func reviewPrompt(target repository.ReviewTarget, configuration config.Config) string {
	diffCommand := fmt.Sprintf("git diff --cached %s", target.MergeBase)
	inspectionInstruction := "Inspect related files when needed"
	if configuration.DocumentReview {
		pathspecs := make([]string, 0, len(target.DocumentPaths))
		for _, path := range target.DocumentPaths {
			pathspecs = append(pathspecs, shellQuote(":(top,literal)"+path))
		}
		diffCommand += " -- " + strings.Join(pathspecs, " ")
		inspectionInstruction = "Inspect only the eligible paths listed below when needed"
	}
	prompt := fmt.Sprintf(
		`Review the changes in the prepared private Git index.

Selected base commit: %s
Merge base and comparison start: %s

A scoped Git helper exposes the private snapshot only to Git commands that target the reviewed repository. Review the equivalent of %s so the comparison covers the merge-base-to-private-snapshot change. %s, but do not modify the repository, the real index, or the worktree.

Return actionable code-review findings. Use an empty findings array when there are none. Return only the JSON object required by the supplied output schema.`,
		target.BaseCommit,
		target.MergeBase,
		diffCommand,
		inspectionInstruction,
	)
	if configuration.ReviewPrompt != "" {
		prompt += "\n\nAdditional review criteria:\n\n" + configuration.ReviewPrompt
	}
	if configuration.DocumentReview {
		prompt += "\n\nEligible Markdown paths:\n" + strings.Join(target.DocumentPaths, "\n")
	}
	return prompt
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func (a *Adapter) FixFindings(ctx context.Context, report string) error {
	prompt := a.Config.FixPrompt + "\n\nReview findings to address:\n\n" + report
	if a.Config.DocumentReview {
		if len(a.documentPaths) == 0 {
			return errors.New("document review fix scope is unavailable")
		}
		prompt += "\n\nDocument fix scope:\nFix only confirmed findings in the eligible Markdown paths listed below. Do not inspect or modify any other file in the worktree.\n" + strings.Join(a.documentPaths, "\n")
	}
	_, err := a.Runner.Run(ctx, runner.Invocation{Args: append(modelArgs(a.Config.FixModel, a.Config.FixEffort), "exec", "-"), Stdin: prompt, Output: a.output()})
	return err
}

func (a Adapter) FixCI(ctx context.Context) error {
	args := append(modelArgs(a.Config.CIFixModel, a.Config.CIFixEffort), "exec", "-")
	_, err := a.Runner.Run(ctx, runner.Invocation{Args: args, Stdin: a.Config.CIFixPrompt, Output: a.output()})
	return err
}

func (a Adapter) output() func(runner.Output) {
	if a.Output == nil {
		return nil
	}
	return func(chunk runner.Output) { a.Output(chunk.Source, chunk.Data) }
}

func modelArgs(model, effort string) []string {
	args := []string{"-c", "model=" + strconv.Quote(model)}
	if effort != "" {
		args = append(args, "-c", "model_reasoning_effort="+strconv.Quote(effort))
	}
	return args
}

func parseStructuredReview(data []byte) (ReviewResult, error) {
	return agent.ParseStructuredReview(data)
}

func rejectDuplicateJSONKeys(data []byte) error { return agent.RejectDuplicateJSONKeys(data) }

const reviewSchema = `{
  "type": "object",
  "additionalProperties": false,
  "required": ["findings", "overall_correctness", "overall_explanation", "overall_confidence_score"],
  "properties": {
    "findings": {
      "type": "array",
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": ["title", "body", "confidence_score", "priority", "code_location"],
        "properties": {
          "title": {"type": "string"},
          "body": {"type": "string"},
          "confidence_score": {"type": "number"},
          "priority": {"type": "integer", "enum": [0, 1, 2, 3]},
          "code_location": {
            "type": "object",
            "additionalProperties": false,
            "required": ["absolute_file_path", "line_range"],
            "properties": {
              "absolute_file_path": {"type": "string"},
              "line_range": {
                "type": "object",
                "additionalProperties": false,
                "required": ["start", "end"],
                "properties": {
                  "start": {"type": "integer"},
                  "end": {"type": "integer"}
                }
              }
            }
          }
        }
      }
    },
    "overall_correctness": {"type": "string"},
    "overall_explanation": {"type": "string"},
    "overall_confidence_score": {"type": "number"}
  }
}`
