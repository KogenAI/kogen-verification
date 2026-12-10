package verify

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestFeasibilityTimeoutNamesProbeLimit(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "input.txt"), []byte("input"), 0600); err != nil {
		t.Fatal(err)
	}
	in := &project.Intent{Slug: "fixture", Feasibility: []string{`- evidence: {"id":"slow","kind":"capability","inputs":["input.txt"],"observers":[],"checks":[{"name":"support","command":"sleep 10","exit":0,"output":""}]}`}}
	_, restore := ContractProbeDeadline(100*time.Millisecond, nil)
	defer restore()
	for _, shape := range []bool{false, true} {
		_, err := execute(context.Background(), sessionFor(root), Tools{}, root, in, root, nil, shape, nil)
		e, ok := sys.AsError(err)
		if !ok || e.Class != "intent" || e.Reason != "not_ready" || !strings.Contains(e.Render(), "300-second probe limit") || !strings.Contains(e.Render(), "timed_out") {
			t.Fatalf("shape %v: %v", shape, err)
		}
	}
}

func TestProbeObservationFailureNamesLimit(t *testing.T) {
	root := t.TempDir()
	restore := ContractProbeRun(func(*sys.Session, string, string, sys.Options) (sys.Result, error) {
		return sys.Result{}, fmt.Errorf("%w: observation failed", sys.ErrTimeoutObservation)
	})
	defer restore()
	result, err := RunProbe(context.Background(), sessionFor(root), root, "sleep 10", nil)
	if !errors.Is(err, sys.ErrTimeoutObservation) || result.TimedOut || !strings.Contains(err.Error(), "5m0s probe limit") || !strings.Contains(err.Error(), "result is unknown") {
		t.Fatalf("result %+v error %v", result, err)
	}
}

func TestCandidatePhaseTimeoutNamesLimit(t *testing.T) {
	old := candidatePhaseDeadline
	candidatePhaseDeadline = 100 * time.Millisecond
	defer func() { candidatePhaseDeadline = old }()
	dir := t.TempDir()
	npm := filepath.Join(dir, "npm")
	if err := os.WriteFile(npm, []byte("#!/bin/sh\nexec sleep 10\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	code, out, errOut := runCandidate(t, "--project", candidateFixture)
	if code != 1 || out != "candidate-build: failed install\n" || !strings.Contains(errOut, "candidate phase timeout limit: 10m0s") {
		t.Fatalf("exit %d stdout %q stderr %q", code, out, errOut)
	}
}

func TestShapeUnknownTimeoutNamesStepLimit(t *testing.T) {
	err := &stepTimeout{step: &AttemptStep{Name: "acceptance"}, unknown: true}
	text := err.Error()
	for _, want := range []string{"acceptance", "2m0s step limit", "observation failed", "result is unknown"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
}
