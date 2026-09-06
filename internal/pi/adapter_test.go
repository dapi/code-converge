package pi

import (
	"context"
	"errors"
	"strings"
	"testing"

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
		"partial":   "{\"type\":\"agent_start\"}",
		"missing":   "{\"type\":\"agent_start\"}\n",
		"unsettled": "{\"type\":\"message_end\",\"message\":{\"role\":\"assistant\",\"content\":[{\"type\":\"text\",\"text\":\"a\"}]}}\n",
		"multiple":  "{\"type\":\"message_end\",\"message\":{\"role\":\"assistant\",\"content\":[{\"type\":\"text\",\"text\":\"a\"}]}}\n{\"type\":\"message_end\",\"message\":{\"role\":\"assistant\",\"content\":[{\"type\":\"text\",\"text\":\"b\"}]}}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := finalAssistantMessage(output); err == nil {
				t.Fatal("expected error")
			}
		})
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
	if strings.Contains(strings.Join(r.invocations[0].Args, " "), "--no-tools") {
		t.Fatal("fix must retain Pi's normal editing tools")
	}
}

func TestFixPropagatesPiFailure(t *testing.T) {
	r := &fakeRunner{err: errors.New("Pi failed")}
	a := Adapter{Runner: r, Config: config.Config{PiExecutable: "pi", FixPrompt: "fix"}}
	if err := a.FixFindings(context.Background(), "report"); err == nil {
		t.Fatal("expected error")
	}
}
