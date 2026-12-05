// Command setup-tools prepares the npm tools the tests need, in the working directory (a module
// root): it writes the pinned package.json and package-lock.json of Cucumber and Quint where
// they are absent, then runs npm ci for each, Cucumber first.
//
//	go run github.com/KogenAI/kogen-verification/cmd/setup-tools
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path"

	"github.com/KogenAI/kogen-verification/prereq"
)

var toolFolders = []string{"cucumber", "quint"}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	for _, tool := range toolFolders {
		if err := prereq.WriteMissing(".", tool); err != nil {
			return fmt.Errorf("setup-tools: %w", err)
		}
	}
	for _, tool := range toolFolders {
		prefix := path.Join("testdata", "tools", tool)
		cmd := exec.Command("npm", "ci", "--prefix", prefix)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("setup-tools: npm ci --prefix %s failed: %w", prefix, err)
		}
	}
	return nil
}
