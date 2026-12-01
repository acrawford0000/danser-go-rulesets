package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStableDiscoveryUsesRelocatedSongsAndInstallSkins(t *testing.T) {
	stale, install, songs := t.TempDir(), t.TempDir(), t.TempDir()
	skins := filepath.Join(install, "Skins")
	replays := filepath.Join(install, "Replays")
	for _, dir := range []string{skins, replays} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(install, "osu!.Alice.cfg"), []byte("BeatmapDirectory = "+songs+"\n"), 0600); err != nil {
		t.Fatal(err)
	}

	want := stableFolders{songs: songs, skins: skins, replays: replays}
	if got := findStableFolders([]string{stale, install}, "Alice"); got != want {
		t.Fatalf("stable folders = %+v, want %+v", got, want)
	}
	if got := findStableFolders([]string{stale}, "Alice"); got != (stableFolders{}) {
		t.Fatalf("missing installation returned %+v", got)
	}
}

func TestFreshProfileKeepsAutomaticPathsBlank(t *testing.T) {
	path := filepath.Join(t.TempDir(), "default.json")
	NewConfigFile().Save(path, true)
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	config, err := LoadConfig(file)
	if err != nil {
		t.Fatal(err)
	}
	general := config.General
	if general.OsuSongsDir != "" || general.OsuSkinsDir != "" || general.OsuReplaysDir != "" ||
		general.LazerDataDir != "" || general.LazerInstallDir != "" {
		t.Fatalf("fresh profile contains path overrides: %+v", general)
	}
}

func TestExplicitStablePathsTakePrecedence(t *testing.T) {
	root := t.TempDir()
	songs := filepath.Join(root, "Custom songs")
	skins := filepath.Join(root, "Skins")
	replays := filepath.Join(root, "Custom replays")
	for _, dir := range []string{songs, skins, replays} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	config := initGeneral()
	config.OsuSongsDir, config.OsuReplaysDir = songs, replays
	if !config.HasStableSongs() || config.GetSongsDir() != songs || config.GetSkinsDir() != skins || config.GetReplaysDir() != replays {
		t.Fatal("manual Songs or Replays path was ignored, or sibling Skins was missed")
	}
}
