package verify

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/KogenAI/kogen-loop/sys"
)

// ProbeResult is one probe: the command's exit status, whether the 5-minute limit stopped
// it, its combined output and wall time in seconds (SHP-10). InputChanges names declared
// evidence inputs the command changed in its scratch copy.
type ProbeResult struct {
	Status       int      `json:"status"`
	TimedOut     bool     `json:"timed_out"`
	Output       string   `json:"output"`
	Wall         float64  `json:"wall"`
	InputChanges []string `json:"input_changes,omitempty"`
	omittedEnv   []string
}

// ProbeTimeout is how long a probe may run (SHP-10).
const ProbeTimeout = 5 * time.Minute

// probeDeadline is the deadline probes run under: ProbeTimeout, except while a test has
// contracted it with ContractProbeDeadline. It is not a user-visible setting.
var probeDeadline = ProbeTimeout

// probeRun runs the probe command; tests replace it with ContractProbeRun.
var probeRun = func(s *sys.Session, command, dir string, o sys.Options) (sys.Result, error) {
	return s.RunContext(o.Context, command, dir, o)
}

// ContractProbeRun is a test hook: probes run fn instead of the session's Run, until the
// returned function restores the production runner.
func ContractProbeRun(fn func(s *sys.Session, command, dir string, o sys.Options) (sys.Result, error)) (restore func()) {
	prev := probeRun
	probeRun = fn
	return func() { probeRun = prev }
}

// probeObserver, when set by ObserveProbes, hears about every probe that ran.
var probeObserver func(ProbeObservation)

// ProbeObservation is what one probe run did, for the test that contracts the deadline.
type ProbeObservation struct {
	Command  string
	Scratch  string        // the scratch folder the command ran in
	Deadline time.Duration // the deadline the command ran under
	Group    int           // process group of the command, 0 if it did not start
	Result   ProbeResult
}

// ContractProbeDeadline is a test hook: it makes probes run under d instead of ProbeTimeout
// and returns the production deadline in force before, with a function that restores it.
// observe, if not nil, hears about every probe that ran meanwhile.
func ContractProbeDeadline(d time.Duration, observe func(ProbeObservation)) (production time.Duration, restore func()) {
	production, observer := probeDeadline, probeObserver
	probeDeadline, probeObserver = d, observe
	return production, func() { probeDeadline, probeObserver = production, observer }
}

// CopyTree copies the working tree at root into scratch for a probe: every file including
// ignored ones, without `.git` and `.kogen/local`, cloned copy-on-write where the file
// system supports it.
func CopyTree(root, scratch string) error {
	type pair struct{ src, dst string }
	var entries []pair
	top, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, e := range top {
		if e.Name() != ".git" && e.Name() != ".kogen" {
			entries = append(entries, pair{filepath.Join(root, e.Name()), filepath.Join(scratch, e.Name())})
		}
	}
	kogen := filepath.Join(root, ".kogen")
	if st, err := os.Stat(kogen); err == nil && st.IsDir() {
		if err := os.MkdirAll(filepath.Join(scratch, ".kogen"), 0o755); err != nil {
			return err
		}
		sub, err := os.ReadDir(kogen)
		if err != nil {
			return err
		}
		for _, e := range sub {
			if e.Name() != "local" {
				entries = append(entries, pair{filepath.Join(kogen, e.Name()), filepath.Join(scratch, ".kogen", e.Name())})
			}
		}
	}
	flags := []string{"-a", "--reflink=auto"}
	if runtime.GOOS == "darwin" {
		flags = []string{"-cRp"}
	}
	for _, e := range entries {
		if out, err := exec.Command("cp", append(slices.Clone(flags), e.src, e.dst)...).CombinedOutput(); err != nil {
			return fmt.Errorf("copying %s for a probe failed: %s", e.src, out)
		}
	}
	return nil
}

// gitOutput runs git in dir with env and returns its trimmed standard output.
func gitOutput(ctx context.Context, env []string, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(slices.Clone(env), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// copyGitMetadata gives the scratch copy of the checkout at root a repository of its own at
// scratch/.git: the source's HEAD (branch or detached) at the same commit, the source's objects
// borrowed through alternates, an index read from HEAD, hooks disabled and none of the source's
// config. It reads the source only. It returns an error, leaving a partial repository for the
// caller to remove, when root is not the top level of a git work tree with a commit at HEAD or
// any step fails.
func copyGitMetadata(ctx context.Context, env []string, root, scratch string) error {
	git := func(dir string, args ...string) (string, error) { return gitOutput(ctx, env, dir, args...) }
	top, err := git(root, "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if a, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = a
	}
	if t, err := filepath.EvalSymlinks(top); err != nil || t != absRoot {
		return fmt.Errorf("%s is not the top level of a work tree", root)
	}
	commit, err := git(root, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		return err
	}
	format, err := git(root, "rev-parse", "--show-object-format")
	if err != nil {
		return err
	}
	objects, err := git(root, "rev-parse", "--path-format=absolute", "--git-path", "objects")
	if err != nil {
		return err
	}
	shallow, err := git(root, "rev-parse", "--path-format=absolute", "--git-path", "shallow")
	if err != nil {
		return err
	}
	branch, err := git(root, "symbolic-ref", "--quiet", "HEAD")
	var exit *exec.ExitError
	switch {
	case err == nil:
		if !strings.HasPrefix(branch, "refs/heads/") {
			return fmt.Errorf("HEAD names %s, not a branch", branch)
		}
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		branch = ""
	default:
		return err
	}
	if _, err := git(scratch, "init", "--quiet", "--template=", "--object-format="+format, scratch); err != nil {
		return err
	}
	dotGit := filepath.Join(scratch, ".git")
	info := filepath.Join(dotGit, "objects", "info")
	if err := os.MkdirAll(info, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(info, "alternates"), []byte(objects+"\n"), 0o644); err != nil {
		return err
	}
	if data, err := os.ReadFile(shallow); err == nil {
		if err := os.WriteFile(filepath.Join(dotGit, "shallow"), data, 0o644); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if _, err := git(scratch, "config", "core.hooksPath", "/dev/null"); err != nil {
		return err
	}
	if branch != "" {
		if _, err := git(scratch, "update-ref", branch, commit); err != nil {
			return err
		}
		if _, err := git(scratch, "symbolic-ref", "HEAD", branch); err != nil {
			return err
		}
	} else if _, err := git(scratch, "update-ref", "--no-deref", "HEAD", commit); err != nil {
		return err
	}
	_, err = git(scratch, "read-tree", "HEAD")
	return err
}

// ProbeFile is a file a probe adds to (or replaces in) its scratch copy before the command
// runs, relative to the copy.
type ProbeFile struct{ Path, Content string }

// Probe is one disposable probe (SHP-10): Command runs in a scratch copy of the working tree
// at Root with Files laid over it, under the 5-minute limit.
type Probe struct {
	Root    string
	Command string
	Files   []ProbeFile
	// Inputs maps repository-relative paths to the lowercase SHA-256 of the bytes the check
	// is bound to; the result's InputChanges names those the command replaced, removed or
	// re-moded in its copy, so final declared evidence cannot qualify other bytes.
	Inputs map[string]string
	Log    Logger // receives sweep and cleanup failure events, when set
	Tools  Tools  // KOGEN_NODE, KOGEN_QUINT and KOGEN_CUCUMBER for the command, when set
}

// ProbeFileError is the refusal of a probe whose files do not stay in the scratch copy.
type ProbeFileError struct{ Problems []string }

func (e *ProbeFileError) Error() string { return "error: " + strings.Join(e.Problems, "; ") }

// RunProbe runs command in a scratch copy of the working tree at root, deleted afterwards
// (SHP-10). inputs maps repository-relative paths to the lowercase SHA-256 of the bytes the
// check is bound to; the result's InputChanges names those the command replaced, removed or
// re-moded in its copy, so final declared evidence cannot qualify other bytes.
func RunProbe(ctx context.Context, s *sys.Session, root, command string, inputs map[string]string) (ProbeResult, error) {
	return Probe{Root: root, Command: command, Inputs: inputs}.Run(ctx, s)
}

// Run runs the probe. Files that would leave the scratch copy or be written through a
// symlink refuse it with a *ProbeFileError before the command starts.
func (pr Probe) Run(ctx context.Context, s *sys.Session) (ProbeResult, error) {
	scratch := filepath.Join(os.TempDir(), "kogen-probe-"+randomHex(6))
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		return ProbeResult{}, err
	}
	defer os.RemoveAll(scratch)
	home, err := os.MkdirTemp("", "kogen-probe-home-")
	if err != nil {
		return ProbeResult{}, err
	}
	defer removeProbeHome(home, pr.Log)
	runTmp, err := os.MkdirTemp("", "kogen-probe-tmp-")
	if err != nil {
		return ProbeResult{}, err
	}
	defer os.RemoveAll(runTmp)
	hexHome, err := privateHexHome(s)
	if err != nil {
		return ProbeResult{}, err
	}
	if hexHome != "" {
		defer os.RemoveAll(hexHome)
	}
	if err := CopyTree(pr.Root, scratch); err != nil {
		return ProbeResult{}, err
	}
	penv := probeEnv(s, scratch, home, runTmp, hexHome)
	if err := copyGitMetadata(ctx, penv, pr.Root, scratch); err != nil {
		os.RemoveAll(filepath.Join(scratch, ".git"))
	}
	var problems []string
	for _, f := range pr.Files {
		problems = append(problems, writeScratch(scratch, f)...)
	}
	if len(problems) > 0 {
		return ProbeResult{}, &ProbeFileError{problems}
	}
	t0 := time.Now()
	before := map[string]inputState{}
	for p := range pr.Inputs {
		before[p] = probeInput(scratch, p)
	}
	if err := ctx.Err(); err != nil {
		if ie := s.Err(); ie != nil {
			return ProbeResult{}, ie
		}
		return ProbeResult{}, err
	}
	if err := s.Err(); err != nil {
		return ProbeResult{}, err
	}
	runID, err := newAcceptanceRunID()
	if err != nil {
		return ProbeResult{}, err
	}
	markerFile, err := newAcceptanceMarkerFile()
	if err != nil {
		return ProbeResult{}, err
	}
	defer os.Remove(markerFile)
	deadline, observer := probeDeadline, probeObserver
	ps := sys.NewWith(penv, scratch)
	defer followInterrupt(s, ps)()
	env := pr.Tools.env()
	env[stepMarker] = runID
	var r sys.Result
	if rule, refused := sys.ForeignKill(pr.Command, ps.Owned); refused {
		r = sys.Result{Status: 126, Output: sys.RefusalText(rule), Rule: rule}
	} else {
		script := acceptanceReaped(acceptanceScript(markerFile, pr.Command))
		r, err = probeRun(ps, script, scratch, sys.Options{Context: ctx, Timeout: deadline, Env: env, KillGroupOnExit: true, RefuseForeignKill: true})
	}
	wall := math.Round(time.Since(t0).Seconds()*10) / 10
	if r.Rule == "" {
		logSweep(pr.Log, "probe", stepMarker, runID, markerFile)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		if ie := s.Err(); ie != nil {
			return ProbeResult{}, ie
		}
	}
	if errors.Is(err, sys.ErrTimeoutObservation) {
		return ProbeResult{}, fmt.Errorf("probe failed: the timeout observation failed after the %s probe limit, so the probe's result is unknown: %w", ProbeTimeout, err)
	}
	if err != nil {
		return ProbeResult{}, err
	}
	var changes []string
	for p, hash := range pr.Inputs {
		if st := before[p]; !st.ok || st.hash != hash || probeInput(scratch, p) != st {
			changes = append(changes, p)
		}
	}
	slices.Sort(changes)
	output := r.Output
	if strings.Contains(output, "fatal: not a git repository") {
		if !strings.HasSuffix(output, "\n") {
			output += "\n"
		}
		output += "probe copy has no git metadata: scratch-copy isolation, not evidence that the source project lacks a repository\n"
	}
	result := ProbeResult{Status: r.Status, TimedOut: r.TimedOut, Output: output, Wall: wall, InputChanges: changes, omittedEnv: omittedProbeEnv(s.Env, penv, env)}
	if observer != nil {
		group := 0
		for _, g := range ps.Groups() {
			group = g
		}
		observer(ProbeObservation{Command: pr.Command, Scratch: scratch, Deadline: deadline, Group: group, Result: result})
	}
	return result, nil
}

// removeProbeHome runs on return, after any probe processes have been settled.
func removeProbeHome(home string, log Logger) {
	if os.RemoveAll(home) == nil {
		return
	}
	// Read-only module directories can prevent unlinking their entries. WalkDir
	// visits real directories before reading them and does not follow symlinks.
	// Repair what we can; the retry determines whether anything was left behind.
	_ = filepath.WalkDir(home, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			if info, err := entry.Info(); err == nil && info.Mode()&0o700 != 0o700 {
				_ = os.Chmod(path, info.Mode()|0o700)
			}
		}
		return nil
	})
	if err := os.RemoveAll(home); err != nil {
		logEvent(log, map[string]any{"event": "probe_home_cleanup_failed", "path": home, "error": err.Error()})
	}
}

// probeEnvKeys are the only caller variables a probe inherits besides PATH and locale:
// explicit toolchain locations and Go caches, so installed tools and caches stay reachable.
var probeEnvKeys = []string{"PATH", "LANG", "LANGUAGE", "GOROOT", "GOPATH", "GOTOOLDIR", "GOCACHE", "GOMODCACHE",
	"MISE_CONFIG_DIR", "MISE_CACHE_DIR", "ASDF_DIR", "ASDF_DATA_DIR"}

// callerToolHome is the caller's directory for a Mix or Hex home: the variable's value when
// nonempty, else <HOME>/<dflt> when HOME is nonempty, if that path is an existing directory.
// It is "" otherwise.
func callerToolHome(s *sys.Session, variable, dflt string) string {
	dir := s.Getenv(variable)
	if dir == "" {
		home := s.Getenv("HOME")
		if home == "" {
			return ""
		}
		dir = filepath.Join(home, dflt)
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return ""
	}
	return dir
}

// privateHexEntries are the only entries of the caller's Hex home a probe reaches: the package
// tarball cache and the registry cache. The Hex home also holds hex.config, which has keys.
var privateHexEntries = []string{"packages", "cache.bin"}

// privateHexHome makes the probe's own HEX_HOME when the caller has a Hex home: a fresh
// directory holding symbolic links to the caller's package and registry caches, and nothing
// else. It returns "" when the caller has none. The caller removes it with os.RemoveAll,
// which does not follow the links.
func privateHexHome(s *sys.Session) (string, error) {
	callerHex := callerToolHome(s, "HEX_HOME", ".hex")
	if callerHex == "" {
		return "", nil
	}
	dir, err := os.MkdirTemp("", "kogen-probe-hex-")
	if err != nil {
		return "", err
	}
	for _, name := range privateHexEntries {
		target := filepath.Join(callerHex, name)
		if _, err := os.Stat(target); err != nil {
			continue
		}
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			os.RemoveAll(dir)
			return "", err
		}
	}
	return dir, nil
}

// probeEnv is the probe's whole environment, built from the caller session by allowlist: PATH,
// locale, toolchain locations and Go caches, the caller's Mix home when it exists, HEX_HOME as the probe's
// private Hex directory when hexHome is set, the caller's effective mise data directory, TMPDIR as the
// probe's private temporary directory, MISE_TRUSTED_CONFIG_PATHS naming the scratch copy and that
// temporary directory (then the caller's value after a colon, when it has one), MISE_CEILING_PATHS
// naming the directories that hold them, and HOME set to the probe's private empty home. Nothing
// else the caller has set (credentials, tokens, shell startup or tool option selectors) is passed on.
//
// The ceiling keeps mise from reading configuration above the scratch copy and that temporary
// directory. When the system temporary directory is under the caller's home, the caller's
// ~/.config/mise/config.toml is an ancestor of the scratch copy; with HOME private, mise would
// take it for an untrusted project file and refuse to run every shim.
func probeEnv(s *sys.Session, scratch, home, runTmp, hexHome string) []string {
	var env []string
	seen := map[string]bool{}
	for i := len(s.Env) - 1; i >= 0; i-- {
		k, v, ok := strings.Cut(s.Env[i], "=")
		if !ok || seen[k] || !(slices.Contains(probeEnvKeys, k) || strings.HasPrefix(k, "LC_")) {
			continue
		}
		seen[k] = true
		env = append(env, k+"="+v)
	}
	slices.Reverse(env)
	data := s.Getenv("MISE_DATA_DIR")
	if data == "" {
		if xdg := s.Getenv("XDG_DATA_HOME"); xdg != "" {
			data = filepath.Join(xdg, "mise")
		} else if callerHome := s.Getenv("HOME"); callerHome != "" {
			data = filepath.Join(callerHome, ".local", "share", "mise")
		}
	}
	if data != "" {
		env = append(env, "MISE_DATA_DIR="+data)
	}
	if mix := callerToolHome(s, "MIX_HOME", ".mix"); mix != "" {
		env = append(env, "MIX_HOME="+mix)
	}
	if hexHome != "" {
		env = append(env, "HEX_HOME="+hexHome)
	}
	trusted := scratch + ":" + runTmp
	if caller := s.Getenv("MISE_TRUSTED_CONFIG_PATHS"); caller != "" {
		trusted += ":" + caller
	}
	ceiling := filepath.Dir(scratch)
	if dir := filepath.Dir(runTmp); dir != ceiling {
		ceiling += ":" + dir
	}
	env = append(env, "TMPDIR="+runTmp, "MISE_TRUSTED_CONFIG_PATHS="+trusted, "MISE_CEILING_PATHS="+ceiling)
	return append(env, "HOME="+home)
}

// omittedProbeEnv compares names, not values, with the environment actually used.
func omittedProbeEnv(caller, effective []string, overrides map[string]string) []string {
	present := map[string]bool{}
	for _, entry := range effective {
		if name, _, ok := strings.Cut(entry, "="); ok {
			present[name] = true
		}
	}
	for name := range overrides {
		present[name] = true
	}
	omitted := map[string]bool{}
	for _, entry := range caller {
		if name, _, ok := strings.Cut(entry, "="); ok && !present[name] {
			omitted[name] = true
		}
	}
	names := make([]string, 0, len(omitted))
	for name := range omitted {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// followInterrupt carries the caller session's interrupt to the probe's own session, whose
// process groups it then stops. The returned function ends the watch.
func followInterrupt(caller, probe *sys.Session) (stop func()) {
	quit := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-caller.Context().Done():
			var intr *sys.Interrupted
			if errors.As(caller.Err(), &intr) {
				probe.Interrupt(intr.Signal)
			}
		case <-quit:
		}
	}()
	return func() { close(quit); <-done }
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// writeScratch lays one file over the scratch copy: no `..` out of it and no copied symlink
// on the way. The returned problems are the reasons it was not written.
func writeScratch(scratch string, f ProbeFile) []string {
	dest := f.Path
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(scratch, dest)
	}
	dest = filepath.Clean(dest)
	rel, ok := strings.CutPrefix(dest, scratch+"/")
	if !ok {
		return []string{f.Path + " is outside the scratch copy"}
	}
	cur := scratch
	for _, part := range strings.Split(rel, "/") {
		cur = filepath.Join(cur, part)
		if st, err := os.Lstat(cur); err == nil && st.Mode()&os.ModeSymlink != 0 {
			return []string{f.Path + " would be written through a symlink"}
		}
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return []string{f.Path + ": " + posix(err)}
	}
	if err := os.WriteFile(dest, []byte(f.Content), 0o666); err != nil {
		return []string{f.Path + ": " + posix(err)}
	}
	return nil
}

// posix names an error as Erlang names its POSIX reason (`eisdir`, `enotdir`, ...).
func posix(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		if name, ok := posixNames[errno]; ok {
			return name
		}
	}
	return strings.ToLower(err.Error())
}

var posixNames = map[syscall.Errno]string{
	syscall.ENOENT: "enoent", syscall.EISDIR: "eisdir", syscall.ENOTDIR: "enotdir", syscall.EACCES: "eacces",
	syscall.EEXIST: "eexist", syscall.ENOSPC: "enospc", syscall.EPERM: "eperm", syscall.EROFS: "erofs",
	syscall.ENAMETOOLONG: "enametoolong", syscall.ELOOP: "eloop", syscall.EINVAL: "einval",
}

type inputState struct {
	ok   bool
	exec uint32
	hash string
}

// probeInput is the regular file at path under root, reached without symlinks, as its
// executable bits and hash.
func probeInput(root, path string) inputState {
	cur := root
	for _, part := range strings.Split(path, "/") {
		if part == "" {
			continue
		}
		cur = filepath.Join(cur, part)
		st, err := os.Lstat(cur)
		if err != nil || !(st.Mode().IsRegular() || st.IsDir()) {
			return inputState{}
		}
	}
	st, err := os.Lstat(cur)
	if err != nil || !st.Mode().IsRegular() {
		return inputState{}
	}
	bytes, err := os.ReadFile(cur)
	if err != nil {
		return inputState{}
	}
	sum := sha256.Sum256(bytes)
	return inputState{ok: true, exec: uint32(st.Mode().Perm()) & 0o111, hash: hex.EncodeToString(sum[:])}
}
