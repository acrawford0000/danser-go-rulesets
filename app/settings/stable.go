package settings

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wieku/danser-go/framework/files"
)

type stableFolders struct {
	songs, skins, replays string
}

var detectedStable = sync.OnceValue(func() stableFolders {
	return findStableFolders(stableInstallRoots(), os.Getenv("USERNAME"))
})

func findStableFolders(roots []string, username string) stableFolders {
	for _, root := range roots {
		if root == "" {
			continue
		}
		if songs := stableSongs(root, username); songs != "" {
			return stableFolders{
				songs:   songs,
				skins:   existingDirectory(filepath.Join(root, "Skins")),
				replays: existingDirectory(filepath.Join(root, "Replays")),
			}
		}
	}
	return stableFolders{}
}

func stableSongs(root, username string) string {
	if username != "" {
		if dir := stableSongsFromConfig(root, "osu!."+username+".cfg"); dir != "" {
			return dir
		}
	}
	if dir := stableSongsFromConfig(root, "osu!.cfg"); dir != "" {
		return dir
	}
	return existingDirectory(filepath.Join(root, "Songs"))
}

func stableSongsFromConfig(root, name string) string {
	file, err := os.Open(filepath.Join(root, name))
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := files.NewScanner(file)
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), "=")
		if ok && strings.EqualFold(strings.TrimSpace(key), "BeatmapDirectory") {
			value = strings.Trim(strings.TrimSpace(value), "\"")
			if value == "" {
				return ""
			}
			if !filepath.IsAbs(value) {
				value = filepath.Join(root, value)
			}
			return existingDirectory(value)
		}
	}
	return ""
}
