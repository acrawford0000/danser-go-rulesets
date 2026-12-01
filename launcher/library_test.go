package launcher

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMoveBeatmapArchivePreservesExistingArchives(t *testing.T) {
	const name = "map.osz"
	source := filepath.Join(t.TempDir(), name)
	destination := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(source, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := moveBeatmapArchive(source, source); err != nil {
		t.Fatalf("archive already in Songs: %v", err)
	}
	if err := os.WriteFile(destination, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := moveBeatmapArchive(source, destination); err == nil {
		t.Fatal("expected the duplicate name to be rejected")
	}
	for path, want := range map[string]string{source: "original", destination: "existing"} {
		if content, err := os.ReadFile(path); err != nil || string(content) != want {
			t.Errorf("archive %s = %q (%v), want %q", path, content, err, want)
		}
	}
}
