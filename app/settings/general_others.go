//go:build !windows

package settings

import (
	"os"
	"path/filepath"
)

func stableInstallRoots() []string {
	if home, err := os.UserHomeDir(); err == nil {
		return []string{filepath.Join(home, ".osu")}
	}
	return nil
}
