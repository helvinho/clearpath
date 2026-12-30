//go:build windows

package fsnav

import (
	"fmt"
	"syscall"
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	getLogicalDrives = kernel32.NewProc("GetLogicalDrives")
)

func listDrivesPlatform() []string {
	mask, _, _ := getLogicalDrives.Call()
	if mask == 0 {
		return nil
	}
	var drives []string
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			drives = append(drives, fmt.Sprintf("%c:\\", 'A'+i))
		}
	}
	return drives
}
