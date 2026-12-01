//go:build windows

package settings

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func stableInstallRoots() []string {
	var paths []string
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		for _, progID := range []string{"osustable.File.osz", "osu!"} {
			key, err := registry.OpenKey(root, `Software\Classes\`+progID+`\shell\open\command`, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			command, valueType, err := key.GetStringValue("")
			key.Close()
			if err != nil {
				continue
			}
			if valueType == registry.EXPAND_SZ {
				command, err = registry.ExpandString(command)
				if err != nil {
					continue
				}
			}
			if path := stableExecutableDir(command); path != "" {
				paths = append(paths, path)
			}
		}
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		paths = append(paths, filepath.Join(local, "osu!"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".osu"))
	}
	return paths
}

func stableExecutableDir(command string) string {
	args, err := windows.DecomposeCommandLine(strings.TrimSpace(command))
	if err != nil || len(args) == 0 || !filepath.IsAbs(args[0]) || !strings.EqualFold(filepath.Base(args[0]), "osu!.exe") {
		return ""
	}
	if info, err := os.Stat(args[0]); err == nil && info.Mode().IsRegular() {
		return filepath.Dir(args[0])
	}
	return ""
}
