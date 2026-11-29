//go:build !windows

package lazer

import "errors"

func runBridge(_, _, _ string) (int, error) {
	return 0, errors.New("the native lazer library reader is currently available on Windows")
}

func platformInstallRoots() []string { return nil }
