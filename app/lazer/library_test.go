package lazer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogIndexesExactRevisionsAndResolvesMedia(t *testing.T) {
	root := t.TempDir()
	chartHash, audioHash := strings.Repeat("a", 64), strings.Repeat("b", 64)
	firstMD5, editedMD5 := strings.Repeat("c", 32), strings.Repeat("d", 32)
	lib := Library{Sets: []Set{{ID: "set", Files: []NamedFile{{"audio/Song.ogg", audioHash}}, Charts: []Chart{
		{SHA256: chartHash, MD5: firstMD5, OnlineID: 42, Mode: "taiko"},
		{SHA256: chartHash, MD5: strings.ToUpper(firstMD5), OnlineID: 42, Mode: "taiko"},
		{SHA256: audioHash, MD5: editedMD5, OnlineID: 42, Mode: "taiko"},
	}}}}
	lib.index(root)
	if charts := lib.Charts("taiko"); len(charts) != 2 {
		t.Fatalf("got %d exact revisions, want 2", len(charts))
	}
	chart := lib.Chart(strings.ToUpper(firstMD5))
	if chart == nil || chart.Path() != filepath.Join(root, "files", "a", "aa", chartHash) {
		t.Fatalf("wrong chart path: %+v", chart)
	}
	path, err := chart.Media().GetFile(`AUDIO\song.ogg`)
	if err != nil || path != filepath.Join(root, "files", "b", "bb", audioHash) {
		t.Fatalf("audio resolves to %q (%v)", path, err)
	}
	if got := assetPath(root, strings.Repeat("../", 22)[:64]); got != "" {
		t.Fatalf("invalid hash became a path: %q", got)
	}
}

func TestDataFolderFollowsLazerStoragePointer(t *testing.T) {
	config, data := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(config, "storage.ini"), []byte("FullPath = "+data+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "client.realm"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := DataDir(config, ""); err != nil || got != data {
		t.Fatalf("data directory = %q (%v), want %q", got, err, data)
	}
}

func TestApplicationOverrideTakesPrecedence(t *testing.T) {
	data, install := t.TempDir(), t.TempDir()
	app := filepath.Join(install, "current")
	if err := os.Mkdir(app, 0700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{data, app} {
		for _, name := range []string{"Realm.dll", "osu.Game.dll", "coreclr.dll"} {
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if got := InstallDir(data, install, data, ""); got != app {
		t.Fatalf("osu!lazer install = %q, want manual application override %q", got, app)
	}
}
