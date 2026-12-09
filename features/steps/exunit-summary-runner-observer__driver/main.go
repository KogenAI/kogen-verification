// Command driver gives the acceptance of exunit-summary-runner-observer the runner-observer result
// that the accounting of a Cucumber Messages report attaches to a failed step's message.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-verification/verify"
)

const feature = "Feature: Observed\n  Scenario: Observed step\n    Given a step\n"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run() error {
	var in struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		return err
	}
	expected, err := project.ParseGherkin(feature)
	if err != nil {
		return err
	}
	if len(expected) != 1 || len(expected[0].Steps) != 1 {
		return fmt.Errorf("fixture feature parsed to %d scenarios", len(expected))
	}
	type obj = map[string]any
	events := []obj{
		{"gherkinDocument": obj{"uri": "acceptance.feature", "feature": obj{"children": []any{obj{"scenario": obj{
			"id": "ast-scenario", "location": obj{"line": expected[0].Line}, "examples": []any{},
			"steps": []any{obj{"id": "ast-step", "location": obj{"line": expected[0].Steps[0].Line}, "keyword": expected[0].Steps[0].Keyword}},
		}}}}}},
		{"pickle": obj{"id": "pickle", "uri": "acceptance.feature", "name": expected[0].Name, "astNodeIds": []any{"ast-scenario"},
			"steps": []any{obj{"id": "pickle-step", "astNodeIds": []any{"ast-step"}, "text": "a step"}}}},
		{"testCase": obj{"id": "case", "pickleId": "pickle", "testSteps": []any{obj{"id": "test-step", "pickleStepId": "pickle-step"}}}},
		{"testCaseStarted": obj{"id": "started", "testCaseId": "case"}},
		{"testStepFinished": obj{"testCaseStartedId": "started", "testStepId": "test-step",
			"testStepResult": obj{"status": "FAILED", "message": in.Message}}},
		{"testCaseFinished": obj{"testCaseStartedId": "started", "willBeRetried": false}},
	}
	dir, err := os.MkdirTemp("", "exunit-observer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	var lines []byte
	for _, e := range events {
		b, err := json.Marshal(e)
		if err != nil {
			return err
		}
		lines = append(append(lines, b...), '\n')
	}
	report := filepath.Join(dir, "report.ndjson")
	if err := os.WriteFile(report, lines, 0o644); err != nil {
		return err
	}
	r := verify.Account(dir, "acceptance.feature", expected, report, 1, "")
	if len(r.Scenarios) != 1 || r.Scenarios[0].Status != "failed" {
		return fmt.Errorf("the fixture scenario did not account as failed: %+v", r)
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		RunnerObserver string `json:"runner_observer"`
	}{r.Scenarios[0].RunnerObserver})
}
