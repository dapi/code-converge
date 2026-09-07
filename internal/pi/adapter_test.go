package pi

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/dapi/code-converge/internal/repository"

	"github.com/dapi/code-converge/internal/config"
	"github.com/dapi/code-converge/internal/runner"
)

type fakeRunner struct {
	invocations []runner.Invocation
	result      runner.Result
	err         error
}

func (r *fakeRunner) Run(_ context.Context, invocation runner.Invocation) (runner.Result, error) {
	r.invocations = append(r.invocations, invocation)
	return r.result, r.err
}

func TestValidate(t *testing.T) {
	help := strings.Join(requiredCLIFlags, " ")
	if err := Validate(context.Background(), &fakeRunner{result: runner.Result{Stdout: help}}, "pi"); err != nil {
		t.Fatal(err)
	}
	if err := Validate(context.Background(), &fakeRunner{result: runner.Result{Stdout: "--print"}}, "pi"); err == nil {
		t.Fatal("expected unsupported capability error")
	}
}

func TestFinalAssistantMessage(t *testing.T) {
	output := "{\"type\":\"agent_start\"}\n" +
		"{\"type\":\"message_end\",\"message\":{\"role\":\"assistant\",\"content\":[{\"type\":\"text\",\"text\":\"{\\\"findings\\\":[]}\"}]}}\n" +
		"{\"type\":\"agent_settled\"}\n"
	got, err := finalAssistantMessage(output)
	if err != nil {
		t.Fatal(err)
	}
	if got != `{"findings":[]}` {
		t.Fatalf("report = %q", got)
	}
}

func TestFinalAssistantMessageRejectsAmbiguousOutput(t *testing.T) {
	for name, output := range map[string]string{
		"partial":     "{\"type\":\"agent_start\"}",
		"missing":     "{\"type\":\"agent_start\"}\n",
		"unsettled":   "{\"type\":\"message_end\",\"message\":{\"role\":\"assistant\",\"content\":[{\"type\":\"text\",\"text\":\"a\"}]}}\n",
		"intervening": "{\"type\":\"message_end\",\"message\":{\"role\":\"assistant\",\"content\":[{\"type\":\"text\",\"text\":\"a\"}]}}\n{\"type\":\"turn_end\"}\n{\"type\":\"agent_settled\"}\n",
		"multiple":    "{\"type\":\"message_end\",\"message\":{\"role\":\"assistant\",\"content\":[{\"type\":\"text\",\"text\":\"a\"}]}}\n{\"type\":\"message_end\",\"message\":{\"role\":\"assistant\",\"content\":[{\"type\":\"text\",\"text\":\"b\"}]}}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := finalAssistantMessage(output); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestReviewPatchUsesLiteralDocumentPathspecs(t *testing.T) {
	r := &fakeRunner{}
	_, err := reviewPatch(context.Background(), r, repository.ReviewTarget{MergeBase: "base", DocumentPaths: []string{":(exclude)secret.md"}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.invocations[0].Args, []string{"diff", "--cached", "base", "--", ":(top,literal):(exclude)secret.md"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("args = %#v, want %#v", got, want)
	}
}

func TestFixUsesConfiguredPi(t *testing.T) {
	r := &fakeRunner{}
	a := Adapter{Runner: r, Config: config.Config{PiExecutable: "custom-pi", FixPrompt: "fix"}}
	if err := a.FixFindings(context.Background(), "report"); err != nil {
		t.Fatal(err)
	}
	if len(r.invocations) != 1 || r.invocations[0].Executable != "custom-pi" {
		t.Fatalf("invocations = %#v", r.invocations)
	}
	if !strings.Contains(r.invocations[0].Stdin, "report") {
		t.Fatalf("prompt = %q", r.invocations[0].Stdin)
	}
	args := strings.Join(r.invocations[0].Args, " ")
	if strings.Contains(args, "--no-tools") || !strings.Contains(args, "--tools read,edit,write") {
		t.Fatalf("fix tools = %q, want edit-only tools", args)
	}
}

func TestFixPropagatesPiFailure(t *testing.T) {
	r := &fakeRunner{err: errors.New("Pi failed")}
	a := Adapter{Runner: r, Config: config.Config{PiExecutable: "pi", FixPrompt: "fix"}}
	if err := a.FixFindings(context.Background(), "report"); err == nil {
		t.Fatal("expected error")
	}
}
