//go:build !windows

package fsnav

import "strings"

func isHiddenPlatform(_, name string) bool {
	return strings.HasPrefix(name, ".")
}
