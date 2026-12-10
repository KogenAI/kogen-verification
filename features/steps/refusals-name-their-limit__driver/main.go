package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

func main() {
	root, err := os.MkdirTemp("", "limit-driver-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(root)
	if err := os.WriteFile(filepath.Join(root, "input.txt"), []byte("fixture"), 0600); err != nil {
		panic(err)
	}
	line := `- evidence: {"id":"slow","kind":"capability","inputs":["input.txt"],"observers":[],"checks":[{"name":"support","command":"sleep 10","exit":0,"output":""}]}`
	in := &project.Intent{Slug: "fixture", Feasibility: []string{line}}
	_, restore := verify.ContractProbeDeadline(300*time.Millisecond, nil)
	defer restore()
	s := sys.NewWith(os.Environ(), root)
	_, err = verify.Execute(context.Background(), s, verify.Tools{}, root, in, root, nil)
	text := ""
	if err != nil {
		text = err.Error()
		if e, ok := sys.AsError(err); ok {
			text = e.Render()
		}
	}
	fmt.Fprintln(os.Stdout, mustJSON(map[string]string{"refusal": text}))
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
