// Run one real probe in a fixture supplied by the acceptance step.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

type trace struct {
	Events    []map[string]any
	AtSweep   string
	SweepMode uint32
}

func (t *trace) Log(event map[string]any) {
	t.Events = append(t.Events, event)
	if event["event"] == "step_sweep" && event["error"] == nil {
		home, err := os.ReadFile(filepath.Join(os.TempDir(), "observed-home"))
		if err != nil {
			panic(err)
		}
		dir := filepath.Join(string(home), "go/pkg/mod/example.org/m@v1.0.0")
		if b, err := os.ReadFile(filepath.Join(dir, "generated")); err == nil {
			t.AtSweep = string(b)
		}
		if st, err := os.Stat(dir); err == nil {
			t.SweepMode = uint32(st.Mode().Perm())
		}
	}
}

func main() {
	var t trace
	p := verify.Probe{Root: os.Args[1], Command: os.Args[2], Log: &t,
		Inputs: map[string]string{"input": fmt.Sprintf("%x", sha256.Sum256([]byte("before")))}}
	r, err := p.Run(context.Background(), sys.New())
	if err != nil {
		panic(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(struct {
		Result verify.ProbeResult
		Trace  trace
	}{r, t}); err != nil {
		panic(err)
	}
}
