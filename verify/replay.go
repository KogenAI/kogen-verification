package verify

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

// replayQuintVersion is the one qualified Quint of the maintained-model cutover
// (quint-mbt-cutover-20261125); a replay reports and requires exactly this version.
const replayQuintVersion = "0.34.0"

// ReplayPath is one required model path: its name, the Quint witness expression whose
// negation must be violated, and how the implementation order must relate to the model
// order ("complete": equal; "prefix": the model order is a prefix).
type ReplayPath struct {
	Name    string
	Witness string
	Kind    string // "complete" or "prefix"
}

// ReplayEnrollment enrolls one maintained Quint model for native replay: the model with
// its bounds, the implementation source files bound into the candidate identity, the
// required paths, and the native replay of one path through the real implementation.
type ReplayEnrollment struct {
	Model   project.ModelSpec
	Sources []string
	Paths   []ReplayPath
	Replay  func(path string) (order []string, replayed bool)
}

// MaintainedReplays is the production enrollment: the one maintained model of this
// repository, checked with the TypeScript backend (seed 17, 100 samples, 20 steps), whose
// required paths replay through the real schedule with items 0,1,2,3 (kind check, in that
// ordinary order), selected [3] and dependencies {3:[0]}.
func MaintainedReplays() []ReplayEnrollment {
	items := []item{{name: "0", kind: "check"}, {name: "1", kind: "check"}, {name: "2", kind: "check"}, {name: "3", kind: "check"}}
	deps := map[string][]string{"3": {"0"}}
	return []ReplayEnrollment{{
		Model: project.ModelSpec{
			Path:       ".kogen/models/k-verify-previously-red-first/model.qnt",
			Invariants: []string{"Complete", "Prerequisite"},
			Seed:       "17",
			Samples:    "100",
			Steps:      "20",
		},
		Sources: []string{"verify/schedule.go"},
		Paths: []ReplayPath{
			{Name: "complete-green", Witness: "green", Kind: "complete"},
			{Name: "stopped-midway", Witness: "stopped and done.contains(3) and not(done.contains(2))", Kind: "prefix"},
		},
		Replay: func(string) ([]string, bool) {
			order, _ := schedule(items, []string{"3"}, deps)
			names := make([]string, 0, len(order))
			for _, it := range order {
				names = append(names, it.name)
			}
			return names, true
		},
	}}
}

// ReplayCandidate is the candidate identity of a replay: the sha256 of each enrolled
// model file and each enrolled source file, keyed by repository-relative path.
type ReplayCandidate struct {
	Models  map[string]string `json:"models"`
	Sources map[string]string `json:"sources"`
}

// ReplayCheck is one model check that ran: typecheck or run-<Invariant>.
type ReplayCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"` // passed or failed
}

// ReplayModel is the model evidence of one enrolled model: the tool, bounds and the
// checks that ran, separate from reachability and implementation evidence.
type ReplayModel struct {
	Path         string        `json:"path"`
	Backend      string        `json:"backend"`
	QuintVersion string        `json:"quint_version"`
	Seed         string        `json:"seed"`
	Samples      string        `json:"samples"`
	Steps        string        `json:"steps"`
	Checks       []ReplayCheck `json:"checks"`
}

// ReplayReach is the reachability evidence of one required path: the violating run of
// not(<witness>) and the model order read from its ITF trace.
type ReplayReach struct {
	Model   string   `json:"model"`
	Path    string   `json:"path"`
	Witness string   `json:"witness"`
	Seed    string   `json:"seed"`
	Samples string   `json:"samples"`
	Steps   string   `json:"steps"`
	Status  string   `json:"status"` // reached or unreached
	Trace   []string `json:"trace"`
}

// ReplayImpl is the implementation evidence of one required path: the native replay
// order against the model order.
type ReplayImpl struct {
	Model    string   `json:"model"`
	Path     string   `json:"path"`
	Status   string   `json:"status"` // matched, diverged or missing
	Expected []string `json:"expected"`
	Actual   []string `json:"actual"`
}

// ReplayEvidence is the replay result: separate model, reachability and implementation
// sections bound to the candidate, with every failure named in problems.
type ReplayEvidence struct {
	Status         string          `json:"status"` // passed or failed
	Candidate      ReplayCandidate `json:"candidate"`
	Model          []ReplayModel   `json:"model"`
	Reachability   []ReplayReach   `json:"reachability"`
	Implementation []ReplayImpl    `json:"implementation"`
	Problems       []string        `json:"problems"`
}

// RunQuintReplay checks the enrolled maintained models under root with the real tools
// (typecheck and one run per enrolled invariant), establishes each required path by a
// violating run of not(<witness>) with an ITF trace, and replays each path's model order
// through the enrollment's native replay. Unenrolled or missing models, a wrong Quint
// version, omitted checks, unreached paths and replay divergence are problems in the
// evidence, not errors; an error is only a run that could not execute.
func RunQuintReplay(ctx context.Context, s *sys.Session, root string, tools Tools, enrolled []ReplayEnrollment) (ReplayEvidence, error) {
	ev := ReplayEvidence{
		Status:         "passed",
		Candidate:      ReplayCandidate{Models: map[string]string{}, Sources: map[string]string{}},
		Model:          []ReplayModel{},
		Reachability:   []ReplayReach{},
		Implementation: []ReplayImpl{},
		Problems:       []string{},
	}
	problem := func(text string) { ev.Problems = append(ev.Problems, text) }

	// Every directory under .kogen/models must be enrolled.
	dirs, err := os.ReadDir(filepath.Join(root, ".kogen/models"))
	if err != nil {
		problem(".kogen/models: " + err.Error())
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		rel := filepath.Join(".kogen/models", d.Name())
		found := false
		for _, e := range enrolled {
			if filepath.Dir(e.Model.Path) == rel {
				found = true
			}
		}
		if !found {
			problem(rel + ": maintained model is not enrolled")
		}
	}

	// The maintained enrollment defines the required paths even when a caller omits one.
	for _, required := range MaintainedReplays() {
		for _, e := range enrolled {
			if e.Model.Path != required.Model.Path {
				continue
			}
			for _, p := range required.Paths {
				if !slices.ContainsFunc(e.Paths, func(got ReplayPath) bool { return got == p }) {
					problem(e.Model.Path + ": required path " + p.Name + " is omitted or changed")
				}
			}
		}
	}

	// Candidate identity: the content digest of each enrolled model and source file.
	// A missing enrolled model fails here, named by its path.
	hashInto := func(rel string, into map[string]string) {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			problem(rel + ": " + err.Error())
			return
		}
		h := sha256.Sum256(b)
		into[rel] = hex.EncodeToString(h[:])
	}
	for _, e := range enrolled {
		hashInto(e.Model.Path, ev.Candidate.Models)
		for _, src := range e.Sources {
			hashInto(src, ev.Candidate.Sources)
		}
	}

	r, err := runStep(ctx, s, tools, "replay-quint-version", nil, quintCommand(tools, []string{"--version"}), root, nil)
	if err != nil {
		return ReplayEvidence{}, err
	}
	version := strings.TrimSpace(r.Output)
	if r.Status != 0 || version != replayQuintVersion {
		problem("quint version " + strconv.Quote(version) + " is not the qualified " + replayQuintVersion)
	}

	tmp, err := os.MkdirTemp("", "kogen-quint-replay-")
	if err != nil {
		return ReplayEvidence{}, err
	}
	defer os.RemoveAll(tmp)

	for i, e := range enrolled {
		m := e.Model
		modelEv := ReplayModel{Path: m.Path, Backend: "typescript", QuintVersion: version, Seed: m.Seed, Samples: m.Samples, Steps: m.Steps, Checks: []ReplayCheck{}}

		// model.json declares the invariants; an omitted one fails, named.
		var declared struct{ Invariants []string }
		b, err := os.ReadFile(filepath.Join(root, filepath.Dir(m.Path), "model.json"))
		if err != nil {
			problem(m.Path + ": model.json: " + err.Error())
		} else if err := json.Unmarshal(b, &declared); err != nil {
			problem(m.Path + ": model.json: " + err.Error())
		}
		for _, inv := range declared.Invariants {
			if !slices.Contains(m.Invariants, inv) {
				problem(m.Path + ": declared invariant " + inv + " is omitted from the enrollment")
			}
		}

		type check struct {
			name string
			args []string
		}
		checks := []check{{"typecheck", []string{"typecheck", m.Path}}}
		for _, inv := range m.Invariants {
			checks = append(checks, check{"run-" + inv, []string{"run", m.Path, "--backend", "typescript", "--invariant", inv, "--seed", m.Seed, "--max-samples", m.Samples, "--max-steps", m.Steps}})
		}
		for _, c := range checks {
			r, err := runStep(ctx, s, tools, "replay-"+c.name, nil, quintCommand(tools, c.args), root, nil)
			if err != nil {
				return ReplayEvidence{}, err
			}
			status := "passed"
			if r.Status != 0 {
				status = "failed"
				problem(m.Path + ": quint " + c.name + " failed (status " + itoa(r.Status) + ")\n" + Diagnostic(r.Output))
			}
			modelEv.Checks = append(modelEv.Checks, ReplayCheck{Name: c.name, Status: status})
		}
		ev.Model = append(ev.Model, modelEv)

		for _, p := range e.Paths {
			itf := filepath.Join(tmp, itoa(i)+"-"+p.Name+".itf.json")
			args := []string{"run", m.Path, "--backend", "typescript", "--invariant", "not(" + p.Witness + ")", "--seed", m.Seed, "--max-samples", m.Samples, "--max-steps", m.Steps, "--out-itf", itf}
			r, err := runStep(ctx, s, tools, "replay-reach-"+p.Name, nil, quintCommand(tools, args), root, nil)
			if err != nil {
				return ReplayEvidence{}, err
			}
			reach := ReplayReach{Model: m.Path, Path: p.Name, Witness: p.Witness, Seed: m.Seed, Samples: m.Samples, Steps: m.Steps, Status: "unreached", Trace: []string{}}
			if r.Status != 0 && strings.Contains(r.Output, "[violation]") {
				trace, err := readITFOrder(itf)
				if err != nil {
					problem(m.Path + ": path " + p.Name + ": " + err.Error())
				} else {
					reach.Status = "reached"
					reach.Trace = trace
				}
			} else {
				problem(m.Path + ": path " + p.Name + " witness not(" + p.Witness + ") was not reached\n" + Diagnostic(r.Output))
			}
			ev.Reachability = append(ev.Reachability, reach)

			impl := ReplayImpl{Model: m.Path, Path: p.Name, Expected: reach.Trace, Actual: []string{}}
			order, replayed := e.Replay(p.Name)
			if !replayed {
				impl.Status = "missing"
				problem(m.Path + ": path " + p.Name + " was not replayed")
			} else {
				impl.Actual = order
				matched := slices.Equal(order, reach.Trace)
				if p.Kind == "prefix" {
					matched = len(order) >= len(reach.Trace) && slices.Equal(order[:len(reach.Trace)], reach.Trace)
				}
				if matched && reach.Status == "reached" {
					impl.Status = "matched"
				} else {
					impl.Status = "diverged"
					problem(m.Path + ": path " + p.Name + " diverged: model order " + strings.Join(reach.Trace, ",") + ", implementation order " + strings.Join(order, ","))
				}
			}
			ev.Implementation = append(ev.Implementation, impl)
		}
	}
	if len(ev.Problems) > 0 {
		ev.Status = "failed"
	}
	return ev, nil
}

// quintCommand is one Quint command line on Kogen's own Node, quoted for the shell.
func quintCommand(tools Tools, args []string) string {
	words := []string{shellQuote(tools.Node), shellQuote(tools.Quint)}
	for _, a := range args {
		words = append(words, shellQuote(a))
	}
	return strings.Join(words, " ")
}

// readITFOrder reads an ITF trace and returns the model order: the sequence of elements
// added to the done state, state by state.
func readITFOrder(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var trace struct {
		States []struct {
			Done struct {
				Set []struct {
					Bigint string `json:"#bigint"`
				} `json:"#set"`
			} `json:"done"`
		} `json:"states"`
	}
	if err := json.Unmarshal(b, &trace); err != nil {
		return nil, err
	}
	order := []string{}
	seen := map[string]bool{}
	for _, st := range trace.States {
		current := map[string]bool{}
		for _, el := range st.Done.Set {
			current[el.Bigint] = true
			if !seen[el.Bigint] {
				order = append(order, el.Bigint)
			}
		}
		seen = current
	}
	return order, nil
}
