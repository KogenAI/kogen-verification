//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd

package prereq

import (
	"os"
	"syscall"
)

// lockInstallFile takes the OS's blocking exclusive lock on the open install lock file. The
// lock is released when the descriptor is closed, including on error paths; the file itself
// stays in place so waiters lock the same inode.
func lockInstallFile(file *os.File) error {
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			return err
		}
	}
}
