package skin

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/wieku/danser-go/framework/files"
)

func TestSkinArchivePublishesCompleteFileMap(t *testing.T) {
	base := t.TempDir()
	packagePath := filepath.Join(base, "example.osk")
	cache := filepath.Join(base, "cache")
	writeSkinArchive(t, packagePath, "Overlay/Score.png")
	dir, err := unpackSkin(packagePath, cache)
	if err != nil {
		t.Fatal(err)
	}
	skinFiles, err := files.NewFileMap(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := skinFiles.GetFile("overlay/score.PNG"); err != nil {
		t.Fatal(err)
	}
	if again, err := unpackSkin(packagePath, cache); err != nil || again != dir {
		t.Fatalf("reuse = %q, %v; want %q", again, err, dir)
	}
}

func TestSkinArchiveRejectsTraversal(t *testing.T) {
	base := t.TempDir()
	packagePath := filepath.Join(base, "malformed.osk")
	cache := filepath.Join(base, "cache")
	writeSkinArchive(t, packagePath, "../outside.png")
	if _, err := unpackSkin(packagePath, cache); err == nil {
		t.Fatal("unsafe archive was accepted")
	}
	if entries, err := os.ReadDir(cache); err != nil || len(entries) != 0 {
		t.Fatalf("failed import left cache entries: %v, %v", entries, err)
	}
}

func writeSkinArchive(t *testing.T, filename, entryName string) {
	t.Helper()
	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	archive := zip.NewWriter(file)
	entry, err := archive.Create(entryName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("fixture")); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
}
