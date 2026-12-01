package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStableAssociationRequiresExistingStableExe(t *testing.T) {
	install := t.TempDir()
	exe := filepath.Join(install, "osu!.exe")
	command := `"` + exe + `" "%1"`
	if got := stableExecutableDir(command); got != "" {
		t.Fatalf("stale association resolved to %q", got)
	}
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if got := stableExecutableDir(command); got != install {
		t.Fatalf("association resolved to %q, want %q", got, install)
	}
}
