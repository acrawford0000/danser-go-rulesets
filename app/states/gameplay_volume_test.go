package states

import (
	"testing"

	"github.com/wieku/danser-go/app/settings"
)

func TestGameplayVolumeTargetsHoveredRowWhileOpen(t *testing.T) {
	original := *settings.Audio
	t.Cleanup(func() { *settings.Audio = original })
	settings.Audio.GeneralVolume, settings.Audio.MusicVolume, settings.Audio.SampleVolume = 0.6, 0.5, 0.4
	var volume GameplayVolume
	const width = 1280
	x := width - volumeInset - volumeWidth/2
	music := volumeTop + volumeRow + volumeGap + 4
	samples := music + volumeRow + volumeGap
	volume.Scroll(nil, x, music, width, -2, 1000)
	if settings.Audio.GeneralVolume != 0.5 || volume.Changes.Music != nil {
		t.Fatal("first scroll should open the overlay and adjust general volume")
	}
	volume.Scroll(nil, x, music, width, -1, 1700)
	volume.Scroll(nil, x, samples, width, 20, 1800)
	if settings.Audio.MusicVolume != 0.45 || settings.Audio.SampleVolume != 1 ||
		volume.Changes.General == nil || volume.Changes.Music == nil || volume.Changes.Samples == nil {
		t.Fatal("expected separate adjustments and clamping for each hovered row")
	}
	volume.Scroll(nil, x, samples, width, -1, 5000)
	if settings.Audio.GeneralVolume != 0.45 || settings.Audio.SampleVolume != 1 {
		t.Fatal("overlay should fall back to general after its wall-clock timeout")
	}
}

func TestTimelineKeepsWheelOwnershipDuringDragAndAtEdges(t *testing.T) {
	_, timeline := newTimelineFixture()
	if !timeline.OwnsScroll(20, 706) || timeline.OwnsScroll(300, 706) {
		t.Fatal("when minimized only the timeline tab should own scrolling")
	}
	timeline.visible = true
	if !timeline.OwnsScroll(1200, replayPanel+1) || timeline.OwnsScroll(1200, replayPanel-1) {
		t.Fatal("the expanded controls should own only their own footprint")
	}
	timeline.dragging = true
	if !timeline.OwnsScroll(200, 100) {
		t.Fatal("moving the cursor away during a drag must not change volume")
	}
}
