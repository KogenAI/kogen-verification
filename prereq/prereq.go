// Package prereq finds or prepares the tools the tests of this module and of its consumers
// need: it looks up an installed Cucumber and, on a lookup miss, installs the pinned one
// under the module root, guarded by a cross-process file lock.
package prereq

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-verification/testdata/tools"
)

// SetupCommand installs what the tests need; run it in the module root.
const SetupCommand = "go run github.com/KogenAI/kogen-verification/cmd/setup-tools"

var pinnedFiles = []string{"package.json", "package-lock.json"}

const cucumberBin = "@cucumber/cucumber/bin/cucumber.js"

// Cucumber returns the node_modules folder that holds @cucumber/cucumber/bin/cucumber.js: the
// folder named by KOGEN_CUCUMBER when it holds that file, otherwise
// testdata/tools/cucumber/node_modules under the nearest folder at or above the working
// directory that holds a regular go.mod. When that install is missing, Cucumber writes the
// pinned files and runs npm ci once, under an exclusive lock on the install's .install.lock,
// and returns the same folder. Without a module root, or when the install fails, the test
// fails with one message that names the problem and SetupCommand.
func Cucumber(t testing.TB) string {
	t.Helper()
	if dir := os.Getenv("KOGEN_CUCUMBER"); dir != "" && isRegular(filepath.Join(dir, cucumberBin)) {
		return dir
	}
	root := moduleRoot()
	if root == "" {
		t.Fatal("cannot find module root for Cucumber; run the setup command: " + SetupCommand)
		return ""
	}
	dir, err := localCucumber(root)
	if err != nil {
		t.Fatal(err.Error() + "\nRun the setup command: " + SetupCommand)
		return ""
	}
	return dir
}

// localCucumber returns the module's install folder, installing the pinned Cucumber when the
// entry script is missing. The install runs under an exclusive cross-process lock so
// concurrent callers install once; the lock file stays in place for later callers.
func localCucumber(root string) (string, error) {
	prefix := filepath.Join(root, "testdata", "tools", "cucumber")
	dir := filepath.Join(prefix, "node_modules")
	entry := filepath.Join(dir, cucumberBin)
	if isRegular(entry) {
		return dir, nil
	}
	if err := os.MkdirAll(prefix, 0o755); err != nil {
		return "", err
	}
	lock, err := os.OpenFile(filepath.Join(prefix, ".install.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	if err := lockInstallFile(lock); err != nil {
		return "", fmt.Errorf("lock %s: %w", lock.Name(), err)
	}
	if isRegular(entry) {
		return dir, nil
	}
	if err := WriteMissing(root, "cucumber"); err != nil {
		return "", err
	}
	npm := exec.Command("npm", "ci", "--prefix", prefix)
	output, err := npm.CombinedOutput()
	if err != nil {
		invocation := strings.Join(npm.Args, " ")
		if npm.ProcessState == nil {
			return "", fmt.Errorf("%s: not started (no exit status or output): %w", invocation, err)
		}
		lines := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
		if len(lines) > 20 {
			lines = lines[len(lines)-20:]
		}
		if tail := strings.Join(lines, "\n"); tail != "" {
			return "", fmt.Errorf("%s: %w\n%s", invocation, err, tail)
		}
		return "", fmt.Errorf("%s: %w", invocation, err)
	}
	return dir, nil
}

// WriteMissing writes the pinned files of one tool that root does not have. An existing
// regular file is kept; an existing target of any other kind (a directory, a named pipe,
// symlink, ...) is an error naming the target.
func WriteMissing(root, tool string) error {
	dir := filepath.Join(root, "testdata", "tools", tool)
	for _, name := range pinnedFiles {
		target := filepath.Join(dir, name)
		if info, err := os.Lstat(target); err == nil {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("%s exists but is not a regular file (%s)", target, info.Mode().Type())
			}
			continue
		} else if !os.IsNotExist(err) {
			return err
		}
		data, err := tools.Files.ReadFile(path.Join(tool, name))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// moduleRoot is the nearest folder at or above the working directory that holds a go.mod, or ""
// when there is none.
func moduleRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if isRegular(filepath.Join(dir, "go.mod")) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func isRegular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
