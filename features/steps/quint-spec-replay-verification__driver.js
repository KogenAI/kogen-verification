// Acceptance-only Go overlay; not linked into production.
module.exports = String.raw`package verify
import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "os"
 "path/filepath"
 "testing"
)
func copyInto(t *testing.T, from, to string) []byte {
 b, err := os.ReadFile(from)
 if err != nil { t.Fatal(err) }
 if err = os.MkdirAll(filepath.Dir(to), 0o755); err != nil { t.Fatal(err) }
 if err = os.WriteFile(to, b, 0o644); err != nil { t.Fatal(err) }
 return b
}
func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func TestQuintReplayAcceptanceDriver(t *testing.T) {
 mode := os.Getenv("QUINT_REPLAY_CASE")
 repo := moduleRoot(t)
 root := t.TempDir()
 modelDir := ".kogen/models/k-verify-previously-red-first"
 model := copyInto(t, filepath.Join(repo, modelDir, "model.qnt"), filepath.Join(root, modelDir, "model.qnt"))
 copyInto(t, filepath.Join(repo, modelDir, "model.json"), filepath.Join(root, modelDir, "model.json"))
 source := copyInto(t, filepath.Join(repo, "verify/schedule.go"), filepath.Join(root, "verify/schedule.go"))
 enrolled := MaintainedReplays()
 if len(enrolled) != 1 { t.Fatalf("MaintainedReplays enrolls %d models, want 1", len(enrolled)) }
 items := []item{{name: "0", kind: "check"}, {name: "1", kind: "check"}, {name: "2", kind: "check"}, {name: "3", kind: "check"}}
 deps := map[string][]string{"3": {"0"}}
 replay := func(selected string) func(string) ([]string, bool) {
  return func(string) ([]string, bool) {
   order, _ := schedule(items, []string{selected}, deps)
   names := []string{}
   for _, it := range order { names = append(names, it.name) }
   return names, true
  }
 }
 switch mode {
 case "missing-path":
  real := enrolled[0].Replay
  enrolled[0].Replay = func(path string) ([]string, bool) {
   if path == "stopped-midway" { return nil, false }
   return real(path)
  }
 case "wrong-implementation":
  enrolled[0].Replay = replay("2")
 case "omitted-check":
  enrolled[0].Model.Invariants = []string{"Complete"}
 case "unenrolled":
  copyInto(t, filepath.Join(repo, modelDir, "model.qnt"), filepath.Join(root, ".kogen/models/unenrolled-model/model.qnt"))
  if err := os.WriteFile(filepath.Join(root, ".kogen/models/unenrolled-model/model.json"), []byte("{}"), 0o644); err != nil { t.Fatal(err) }
 case "positive":
 default:
  t.Fatalf("unknown case %q", mode)
 }
 p := newProj(t)
 s, _ := p.session()
 ev, err := RunQuintReplay(context.Background(), s, root, realTools(t), enrolled)
 if err != nil { t.Fatal(err) }
 result := map[string]any{"evidence": ev, "model_sha256": sum(model), "source_sha256": sum(source), "model_path": modelDir + "/model.qnt", "source_path": "verify/schedule.go"}
 b, err := json.Marshal(result)
 if err != nil { t.Fatal(err) }
 if err = os.WriteFile(os.Getenv("QUINT_REPLAY_REPORT"), b, 0o600); err != nil { t.Fatal(err) }
}
`;
