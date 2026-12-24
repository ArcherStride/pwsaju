// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package main

import "os"

func atomicReplaceFile(source, destination string) error {
	return os.Rename(source, destination)
}
