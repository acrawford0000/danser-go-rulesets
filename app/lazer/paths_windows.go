package lazer

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

func platformInstallRoots() []string {
	const uninstallPath = `Software\Microsoft\Windows\CurrentVersion\Uninstall`
	var paths []string
	for _, root := range [...]registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		uninstall, err := registry.OpenKey(root, uninstallPath, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		names, _ := uninstall.ReadSubKeyNames(-1)
		for _, name := range names {
			entry, err := registry.OpenKey(uninstall, name, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			display, _, _ := entry.GetStringValue("DisplayName")
			if strings.EqualFold(strings.TrimSpace(display), "osu!(lazer)") {
				if path, _, err := entry.GetStringValue("InstallLocation"); err == nil && path != "" {
					paths = append(paths, path)
				}
			}
			entry.Close()
		}
		uninstall.Close()
	}
	return paths
}
