package states

import (
	"runtime"
	"testing"

	"github.com/wieku/danser-go/app/settings"
)

func TestNativePlayClockOffsets(t *testing.T) {
	oldGlobal, oldLocal := settings.Audio.Offset, settings.LOCALOFFSET
	defer func() { settings.Audio.Offset, settings.LOCALOFFSET = oldGlobal, oldLocal }()
	settings.Audio.Offset, settings.LOCALOFFSET = 20, 7
	want := 1000 + 20*1.5 - 7 - 3
	if runtime.GOOS == "windows" {
		want += 15 * 1.5
	}
	if got := adjustedSongTime(1000, 1.5, 3, true); got != want {
		t.Fatalf("live clock %f; want %f", got, want)
	}
	if got := adjustedSongTime(1000, 1.5, 3, false); got != 993 {
		t.Fatalf("replay clock %f; want 993", got)
	}
	if a, b := positionAt(20, 1.5, 1000000, 2000000), positionAt(20, 1.5, 1000000, 3000000); a != 21.5 || b != 23 {
		t.Fatalf("events collapsed: %f %f", a, b)
	}
}
