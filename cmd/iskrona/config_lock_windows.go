// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package main

import (
	"golang.org/x/sys/windows"
	"os"
)

func lockConfigFile(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &windows.Overlapped{})
}
func unlockConfigFile(f *os.File) error {
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &windows.Overlapped{})
}
