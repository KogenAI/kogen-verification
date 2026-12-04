package verify

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

func TestProbeKeepsInstalledMiseData(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	home := filepath.Join(base, "home")
	xdg := filepath.Join(base, "xdg")
	explicit := filepath.Join(base, "explicit")
	root := t.TempDir()
	for _, tc := range []struct {
		name, data string
		env        []string
	}{
		{"default", filepath.Join(home, ".local/share/mise"), []string{"MISE_DATA_DIR=", "XDG_DATA_HOME="}},
		{"xdg", filepath.Join(xdg, "mise"), []string{"MISE_DATA_DIR=", "XDG_DATA_HOME=" + xdg}},
		{"explicit", explicit, []string{"MISE_DATA_DIR=" + explicit, "XDG_DATA_HOME=" + xdg}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(tc.data, "installs/ruby/3.4.8")
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "package"), []byte("installed rails package\n"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "run"), []byte("#!/bin/sh\ncat \"$(dirname \"$0\")/package\"\n"), 0755); err != nil {
				t.Fatal(err)
			}
			env := append([]string{"HOME=" + home, "PROBE_SECRET=secret", "GEM_HOME=wrong", "GEM_PATH=wrong", "BUNDLE_PATH=wrong"}, tc.env...)
			command := `test -z "${XDG_DATA_HOME:-}${PROBE_SECRET:-}${GEM_HOME:-}${GEM_PATH:-}${BUNDLE_PATH:-}" && test ! -e "$HOME/marker" && "$MISE_DATA_DIR/installs/ruby/3.4.8/run"`
			if err := os.WriteFile(filepath.Join(home, "marker"), []byte("private"), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := (Probe{Root: root, Command: command}).Run(context.Background(), sys.NewWith(testEnv(env...), root))
			if err != nil || got.Status != 0 || got.Output != "installed rails package\n" {
				t.Fatalf("probe = %+v, err %v", got, err)
			}
		})
	}
}

// configSearchShim stands for a mise shim: it searches its working directory and each parent
// for a project file, stops before an entry of MISE_CEILING_PATHS, and refuses a file outside
// MISE_TRUSTED_CONFIG_PATHS, as mise does.
const configSearchShim = `#!/bin/sh
dir=$(pwd -P)
while :; do
  old=$IFS; IFS=:
  for c in $MISE_CEILING_PATHS; do
    [ -n "$c" ] && [ "$dir" = "$(cd "$c" && pwd -P)" ] && { IFS=$old; break 2; }
  done
  for f in "$dir/.mise.toml" "$dir/.config/mise/config.toml"; do
    [ -f "$f" ] || continue
    trusted=no
    for t in $MISE_TRUSTED_CONFIG_PATHS; do
      [ -n "$t" ] || continue
      case "$dir/" in "$(cd "$t" && pwd -P)"/*) trusted=yes ;; esac
    done
    [ $trusted = yes ] || { echo "mise ERROR Config files in $f are not trusted."; exit 1; }
  done
  IFS=$old
  [ "$dir" = / ] && break
  dir=$(dirname "$dir")
done
echo "hello from the tool"
`

// When the temporary directory is under the caller's home, the caller's own mise configuration
// is an ancestor of the probe's scratch copy. The probe's HOME is private, so mise would read
// that file as an untrusted project file and refuse every shim: the probe stops the search at
// the directory holding its scratch copy and temporary directory, and still reads the trusted
// configuration of the scratch copy itself.
func TestProbeStopsToolConfigurationSearchAboveItsDirectories(t *testing.T) {
	callerHome, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	global := filepath.Join(callerHome, ".config", "mise")
	tmp := filepath.Join(callerHome, ".local", "tmp")
	bin := filepath.Join(callerHome, "bin")
	for _, dir := range []string{global, tmp, bin} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(global, "config.toml"), []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "greet"), []byte(configSearchShim), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", tmp)
	project := t.TempDir()
	s := sys.NewWith(testEnv("HOME="+callerHome, "PATH="+bin+":"+os.Getenv("PATH")), project)
	run := func(command string) ProbeResult {
		t.Helper()
		got, err := (Probe{Root: project, Command: command}).Run(context.Background(), s)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := run(`printf '%s\n' "$MISE_CEILING_PATHS"`); got.Status != 0 || got.Output != tmp+"\n" {
		t.Fatalf("MISE_CEILING_PATHS = %d %q, want %q", got.Status, got.Output, tmp)
	}
	// Without the ceiling the shim reaches the caller's configuration and refuses it.
	if got := run("MISE_CEILING_PATHS= greet"); got.Status != 1 || !strings.Contains(got.Output, "are not trusted.") {
		t.Fatalf("the shim without a ceiling = %d %q", got.Status, got.Output)
	}
	if got := run("greet"); got.Status != 0 || got.Output != "hello from the tool\n" {
		t.Fatalf("the shim in the scratch copy = %d %q", got.Status, got.Output)
	}
	if err := os.WriteFile(filepath.Join(project, ".mise.toml"), []byte("[tools]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := run("greet"); got.Status != 0 || got.Output != "hello from the tool\n" {
		t.Fatalf("the shim with the scratch copy's own configuration = %d %q", got.Status, got.Output)
	}
	if got := run("mkdir sub && cd sub && greet"); got.Status != 0 || got.Output != "hello from the tool\n" {
		t.Fatalf("the shim below the scratch copy = %d %q", got.Status, got.Output)
	}
	// Real mise, where installed, reads the scratch copy's file and not the caller's.
	if _, err := exec.LookPath("mise"); err == nil {
		got := run("mise config ls 2>&1")
		if got.Status != 0 || strings.Contains(got.Output, global) || !strings.Contains(got.Output, ".mise.toml") {
			t.Fatalf("mise config ls in the scratch copy = %d %q", got.Status, got.Output)
		}
	}
}
