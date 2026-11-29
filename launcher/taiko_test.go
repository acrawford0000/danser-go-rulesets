package launcher

import (
	"slices"
	"testing"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/rplpa"
)

func TestTaikoLauncherCommand(t *testing.T) {
	mode, pMode := launcherConfig.CurrentMode, launcherConfig.CurrentPMode
	t.Cleanup(func() { launcherConfig.CurrentMode, launcherConfig.CurrentPMode = mode, pMode })
	b := newBuilder()
	b.taikoBeatmap = "Some Taiko map.osu"
	b.config = "taiko"
	launcherConfig.CurrentMode, launcherConfig.CurrentPMode = PlayTaiko, Record
	if got, want := b.getArguments(), []string{
		"-nodbcheck", "-noupdatecheck", "-settings", "taiko", "-play", "-beatmap-file", b.taikoBeatmap,
	}; !slices.Equal(got, want) {
		t.Fatalf("play args = %v, want %v", got, want)
	}
	b.currentReplay = &rplpa.Replay{PlayMode: beatmap.ModeTaiko}
	b.replayPath = "A Taiko replay.osr"
	launcherConfig.CurrentMode, launcherConfig.CurrentPMode = Replay, Watch
	if got, want := b.getArguments(), []string{
		"-nodbcheck", "-noupdatecheck", "-settings", "taiko", "-replay", b.replayPath, "-beatmap-file", b.taikoBeatmap,
	}; !slices.Equal(got, want) {
		t.Fatalf("replay args = %v, want %v", got, want)
	}
}
