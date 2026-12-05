//go:build !darwin && !dragonfly && !freebsd && !illumos && !linux && !netbsd && !openbsd

package prereq

import (
	"errors"
	"os"
)

// lockInstallFile reports that automatic installation is unavailable: this platform has no
// supported exclusive file lock, and installing without exclusion is not allowed.
func lockInstallFile(*os.File) error {
	return errors.New("Cucumber automatic installation requires file locking on this platform")
}
