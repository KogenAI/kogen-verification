package verify

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestQuintReplayMaintainedModel enrolls the repository's own maintained model in the
// project checks: RunQuintReplay over the module root with MaintainedReplays and the
// real tools (npm ci in testdata/tools/quint installs the qualified Quint).
func TestQuintReplayMaintainedModel(t *testing.T) {
	t.Parallel()
	tools := replayTools(t)
	p := newProj(t)
	s, _ := p.session()
	ev, err := RunQuintReplay(context.Background(), s, replayRoot(t), tools, MaintainedReplays())
	if err != nil {
		t.Fatal(err)
	}
	if ev.Status != "passed" {
		b, _ := json.MarshalIndent(ev, "", "  ")
		t.Fatalf("maintained model replay failed:\n%s", b)
	}
}

// Resolve a mise shim for scratch-root replay without changing shared test support.
func init() {
	root, err := os.Getwd()
	if err != nil {
		return
	}
	root = filepath.Dir(root)
	node, err := exec.LookPath("node")
	if err != nil {
		return
	}
	probe := exec.Command(node, "--version")
	probe.Dir = os.TempDir()
	if probe.Run() == nil {
		return
	}
	cmd := exec.Command("mise", "which", "node")
	cmd.Dir = root
	out, err := cmd.Output()
	if err == nil {
		nodeOnce.Do(func() { nodeOnce.path = strings.TrimSpace(string(out)) })
	}
}

func TestQuintReplayFailures(t *testing.T) {
	tools := replayTools(t)
	root := replayRoot(t)
	for _, tc := range []struct {
		name         string
		change       func([]ReplayEnrollment) []ReplayEnrollment
		wrongVersion bool
		want         string
	}{
		{name: "omitted path", change: func(e []ReplayEnrollment) []ReplayEnrollment { e[0].Paths = nil; return e }, want: "stopped-midway"},
		{name: "missing model", change: func(e []ReplayEnrollment) []ReplayEnrollment {
			e[0].Model.Path = ".kogen/models/missing/model.qnt"
			e[0].Paths = nil
			return e
		}, want: "missing/model.qnt"},
		{name: "wrong version", change: func(e []ReplayEnrollment) []ReplayEnrollment { e[0].Paths = nil; return e }, wrongVersion: true, want: "quint version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := tc.change(MaintainedReplays())
			tool := tools
			if tc.wrongVersion {
				p := filepath.Join(t.TempDir(), "quint.js")
				if err := os.WriteFile(p, []byte("console.log('0.33.0')"), 0600); err != nil {
					t.Fatal(err)
				}
				tool.Quint = p
			}
			p := newProj(t)
			s, _ := p.session()
			ev, err := RunQuintReplay(context.Background(), s, root, tool, e)
			if err != nil || ev.Status != "failed" || !strings.Contains(strings.Join(ev.Problems, "\n"), tc.want) {
				t.Fatalf("evidence=%+v err=%v", ev, err)
			}
		})
	}
}

func TestQuintReplayUnreachedIsNotMatched(t *testing.T) {
	tools := replayTools(t)
	pth := filepath.Join(t.TempDir(), "quint.js")
	if err := os.WriteFile(pth, []byte("console.log('0.34.0')"), 0600); err != nil {
		t.Fatal(err)
	}
	tools.Quint = pth
	p := newProj(t)
	s, _ := p.session()
	ev, err := RunQuintReplay(context.Background(), s, replayRoot(t), tools, MaintainedReplays())
	if err != nil || ev.Status != "failed" {
		t.Fatalf("evidence=%+v err=%v", ev, err)
	}
	for _, impl := range ev.Implementation {
		if impl.Status == "matched" {
			t.Fatalf("unreached path matched: %+v", impl)
		}
	}
}

func replayRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(dir)
}

func replayTools(t *testing.T) Tools {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	if nodeOnce.path != "" {
		node = nodeOnce.path
	}
	return Tools{Node: node, Quint: filepath.Join(replayRoot(t), "testdata/tools/quint/node_modules/@informalsystems/quint/dist/src/cli.js")}
}
