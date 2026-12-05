package verify

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

const sessionReuseCommand = "mix test"

var sessionReuseBase = []string{
	"PATH=empty-bin", "HOME=/fixture-home", "TMPDIR=/fixture-tmp", "MIX_ENV=test",
	"STUDIO_TEST_DATABASE_URL=fixture-db", "STUDIO_TEST_PG_BIN=/fixture-pg",
	"KOGEN_REPO=fixture-repo", "KOGEN_ATTEMPT_ID_X=kept",
}

var sessionReuseNoise = []string{
	"KL_X=loop", "KOGEN_ATTEMPT_ID=attempt", "KOGEN_GENERATION=generation",
	"CODEX_SESSION_ID=codex", "CODEX_THREAD_ID=thread", "CODEX_TOOL_CALL_ID=call",
	"GROK_SESSION_ID=grok", "SSH_CLIENT=client", "SSH_CONNECTION=connection",
	"PWD=/fixture-new", "OLDPWD=/fixture-old", "SHLVL=2", "_=launcher",
	"KOGEN_WORKER_STUDIO_TOKEN=synthetic-token", "TERM_SESSION_ID=terminal",
	// Exercise the shortest matching name for each prefix.
	"KL_=loop", "CODEX_=codex", "GROK_=grok", "SSH_=ssh",
}

func sessionReuseFixture(t *testing.T) (string, func([]string) checkIdentity) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), []byte("fixture lockfile\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return dir, func(env []string) checkIdentity {
		return snapshotIdentity(&sys.Session{Env: env}, Tools{}, "c2d54a21d28b", dir)
	}
}

type sessionReuseEvent map[string]any

func (e *sessionReuseEvent) Log(fields map[string]any) { *e = fields }

func sessionReuseLog(id checkIdentity) sessionReuseEvent {
	var e sessionReuseEvent
	(&identityLogger{inner: &e, identity: id}).Log(map[string]any{"event": "command", "command": sessionReuseCommand})
	return e
}

func sessionReuseDigest(t *testing.T, e sessionReuseEvent, field string) string {
	t.Helper()
	s, _ := e[field].(string)
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 || s != strings.ToLower(s) {
		t.Fatalf("command event %s = %q; want a lowercase SHA-256 digest", field, s)
	}
	return s
}

func TestSessionReuseAcceptanceIgnoresSessionEnvironment(t *testing.T) {
	dir, snapshot := sessionReuseFixture(t)
	a := snapshot(sessionReuseBase)
	withSession := append(slices.Clone(sessionReuseBase), sessionReuseNoise...)
	b := snapshot(withSession)
	keyA, keyB := a.reuseSnapshot().Key(sessionReuseCommand), b.reuseSnapshot().Key(sessionReuseCommand)
	t.Logf("Key(%q): %s vs %s", sessionReuseCommand, keyA, keyB)
	if keyA != keyB {
		t.Errorf("adding only session variables changed the reuse key: %s vs %s", keyA, keyB)
	}
	loggedA := sessionReuseDigest(t, sessionReuseLog(a), "reuse_sha256")
	loggedB := sessionReuseDigest(t, sessionReuseLog(b), "reuse_sha256")
	if loggedA != loggedB || loggedA != keyA || loggedB != keyB {
		t.Errorf("logged reuse_sha256: %s vs %s; want equal and matching Key for each snapshot", loggedA, loggedB)
	}
	for _, row := range []struct {
		env  []string
		want string
	}{{sessionReuseBase, keyA}, {withSession, keyB}} {
		if got := NewReuseSnapshot(&sys.Session{Env: row.env}, Tools{}, a.Tree, dir).Key(sessionReuseCommand); got != row.want {
			t.Errorf("public NewReuseSnapshot key = %s; want %s as in the command event path", got, row.want)
		}
	}
	if keyA == snapshot(nil).reuseSnapshot().Key(sessionReuseCommand) {
		t.Error("a real environment and an empty environment must have different reuse keys")
	}
}

func TestSessionReuseAcceptanceChangesWithEveryRealInput(t *testing.T) {
	_, snapshot := sessionReuseFixture(t)
	base := snapshot(sessionReuseBase)
	wantDifferentFrom := base.reuseSnapshot().Key(sessionReuseCommand)
	for _, pair := range sessionReuseBase {
		name, value, _ := strings.Cut(pair, "=")
		t.Run(name, func(t *testing.T) {
			env := slices.Clone(sessionReuseBase)
			env[slices.Index(env, pair)] = name + "=" + value + "-changed"
			if got := snapshot(env).reuseSnapshot().Key(sessionReuseCommand); got == wantDifferentFrom {
				t.Fatalf("changing only %s kept reuse key %s", name, got)
			}
		})
	}
	// The prefix includes the underscore; exact-name exclusions do not match suffixes.
	for _, name := range []string{"KL", "CODEX", "GROK", "SSH", "PWD_EXTRA", "KOGEN_WORKER_STUDIO_TOKEN_EXTRA"} {
		t.Run(name, func(t *testing.T) {
			if got := snapshot(append(slices.Clone(sessionReuseBase), name+"=kept")).reuseSnapshot().Key(sessionReuseCommand); got == wantDifferentFrom {
				t.Fatalf("adding only %s kept reuse key %s", name, got)
			}
		})
	}
	version := "fixture version"
	for _, row := range []struct {
		name   string
		change func(*checkIdentity, *string)
	}{
		{"tree", func(id *checkIdentity, _ *string) { id.Tree += "-changed" }},
		{"tool_version", func(id *checkIdentity, _ *string) { id.Tools[0].Version = &version }},
		{"lockfile_hash", func(id *checkIdentity, _ *string) { id.Lockfiles[0].SHA256 = strings.Repeat("0", 64) }},
		{"host_architecture", func(id *checkIdentity, _ *string) { id.Host.Arch += "-changed" }},
		{"command", func(_ *checkIdentity, command *string) { *command += " --trace" }},
	} {
		t.Run(row.name, func(t *testing.T) {
			changed, command := snapshot(sessionReuseBase), sessionReuseCommand
			row.change(&changed, &command)
			if got := changed.reuseSnapshot().Key(command); got == wantDifferentFrom {
				t.Fatalf("changing only %s kept reuse key %s", row.name, got)
			}
		})
	}
}

func TestSessionReuseAcceptanceKeepsFullIdentity(t *testing.T) {
	_, snapshot := sessionReuseFixture(t)
	a := snapshot(sessionReuseBase)
	withSession := append(slices.Clone(sessionReuseBase), sessionReuseNoise...)
	b := snapshot(withSession)
	base := sessionReuseDigest(t, sessionReuseLog(a), "identity_sha256")
	changed := sessionReuseDigest(t, sessionReuseLog(b), "identity_sha256")
	t.Logf("identity_sha256: %s vs %s", base, changed)
	if base == changed {
		t.Error("full check identity ignored session environment")
	}
	for _, pair := range sessionReuseNoise {
		name, _, _ := strings.Cut(pair, "=")
		one := snapshot(append(slices.Clone(sessionReuseBase), pair))
		if got := sessionReuseDigest(t, sessionReuseLog(one), "identity_sha256"); got == base {
			t.Errorf("full check identity ignored %s", name)
		}
	}
	if a.reuseSnapshot().Key(sessionReuseCommand) != b.reuseSnapshot().Key(sessionReuseCommand) {
		t.Error("the full identity changes but the reuse key must stay equal")
	}
	for _, name := range []string{"KOGEN_STEP_RUN", "KOGEN_ACCEPTANCE_RUN", "KOGEN_CHECK_REPORT", "KOGEN_ACCEPTANCE_REPORT"} {
		t.Run(name, func(t *testing.T) {
			one := snapshot(append(slices.Clone(sessionReuseBase), name+"=fixture"))
			if got := sessionReuseDigest(t, sessionReuseLog(one), "identity_sha256"); got != base {
				t.Errorf("full check identity used previously excluded %s", name)
			}
			if one.reuseSnapshot().Key(sessionReuseCommand) != a.reuseSnapshot().Key(sessionReuseCommand) {
				t.Errorf("reuse key used previously excluded %s", name)
			}
		})
	}
}
