package lazer

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func DataDir(configured, base string) (string, error) {
	if configured != "" {
		path := absolute(configured, base)
		if data := findData(path); data != "" {
			return data, nil
		}
		if !isInstall(path) && !isInstall(filepath.Join(path, "current")) {
			return "", fmt.Errorf("%s does not contain osu!lazer's client.realm", path)
		}
	}
	var defaults []string
	if config, err := os.UserConfigDir(); err == nil && runtime.GOOS == "windows" {
		defaults = append(defaults, filepath.Join(config, "osu"))
	}
	if data := os.Getenv("XDG_DATA_HOME"); data != "" {
		defaults = append(defaults, filepath.Join(data, "osu"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		defaults = append(defaults, filepath.Join(home, ".local", "share", "osu"), filepath.Join(home, ".var", "app", "sh.ppy.osu", "data", "osu"))
	}
	for _, path := range defaults {
		if data := findData(path); data != "" {
			return data, nil
		}
	}
	return "", nil
}

func InstallDir(configured, application, data, base string) string {
	var candidates []string
	for _, path := range []string{application, configured, data} {
		if path != "" {
			candidates = append(candidates, absolute(path, base))
		}
	}
	if path := os.Getenv("LOCALAPPDATA"); path != "" {
		candidates = append(candidates, filepath.Join(path, "osulazer"))
	}
	if found := findInstall(candidates); found != "" {
		return found
	}
	return findInstall(platformInstallRoots())
}

func findInstall(roots []string) string {
	for _, path := range roots {
		for _, candidate := range []string{filepath.Join(path, "current"), path} {
			if isInstall(candidate) {
				return candidate
			}
		}
	}
	return ""
}

func absolute(path, base string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	if path, err := filepath.Abs(path); err == nil {
		return path
	}
	return path
}

func findData(path string) string {
	// When the game moves its user data, the default location retains a
	// pointer to the active library in storage.ini.
	if file, err := os.Open(filepath.Join(path, "storage.ini")); err == nil {
		defer file.Close()
		scan := bufio.NewScanner(file)
		for scan.Scan() {
			key, value, ok := strings.Cut(strings.TrimPrefix(scan.Text(), "\ufeff"), "=")
			if target := strings.TrimSpace(value); ok && strings.EqualFold(strings.TrimSpace(key), "FullPath") && target != "" {
				target = absolute(target, path)
				if isFile(filepath.Join(target, "client.realm")) {
					return target
				}
			}
		}
	}
	if isFile(filepath.Join(path, "client.realm")) {
		return path
	}
	return ""
}

func isInstall(path string) bool {
	return isFile(filepath.Join(path, "Realm.dll")) && isFile(filepath.Join(path, "osu.Game.dll")) &&
		(runtime.GOOS != "windows" || isFile(filepath.Join(path, "coreclr.dll")))
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
