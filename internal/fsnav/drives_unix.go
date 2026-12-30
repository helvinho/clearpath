//go:build !windows

package fsnav

func listDrivesPlatform() []string {
	return nil
}
