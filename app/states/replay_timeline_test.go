package states

import (
	"math"
	"slices"
	"testing"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/app/rulesets/keysfruit"
	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/platform/gcontext"
	"github.com/wieku/rplpa"
)

type timelineFixture struct {
	at      float64
	paused  bool
	preview *float64
	seeks   int
	timings *objects.Timings
	offset  float64
}

func (*timelineFixture) Show()                             {}
func (*timelineFixture) Hide()                             {}
func (*timelineFixture) Draw(float64)                      {}
func (*timelineFixture) Dispose()                          {}
func (*timelineFixture) ReplayBounds() (float64, float64)  { return 0, 120_000 }
func (p *timelineFixture) ReplayPosition() float64         { return p.at }
func (p *timelineFixture) ReplayPaused() bool              { return p.paused }
func (p *timelineFixture) ReplayTimings() *objects.Timings { return p.timings }
func (p *timelineFixture) ReplayTimingOffset() float64     { return p.offset }
func (p *timelineFixture) SetReplayPaused(paused bool)     { p.paused = paused }
func (p *timelineFixture) PreviewReplay(at *float64)       { p.preview = at }
func (p *timelineFixture) SeekReplay(at float64)           { p.at, p.seeks = at, p.seeks+1 }

func newTimelineFixture() (*timelineFixture, *ReplayTimeline) {
	timings := objects.NewTimings()
	timings.AddPoint(0, 500, 1, 0, 1, 4, false, false, false)
	timings.AddPoint(750, -50, 1, 0, 1, 4, true, false, false)
	timings.AddPoint(1000, 250, 1, 0, 1, 4, false, false, false)
	timings.FinalizePoints()
	player := &timelineFixture{at: 1000, timings: timings}
	return player, NewReplayTimeline(player)
}

func TestReplayShortcutsWhileHidden(t *testing.T) {
	player, timeline := newTimelineFixture()
	key := func(name string, action gcontext.Action) {
		t.Helper()
		if !timeline.HandleKey(gcontext.KeyEvent{Name: name, Action: action}) {
			t.Fatalf("replay ignored %s", name)
		}
		timeline.ApplyInput()
	}
	if timeline.visible {
		t.Fatal("timeline opened before the tab was clicked")
	}
	key("SPACE", gcontext.Press)
	key("SPACE", gcontext.Repeat)
	key("LEFT", gcontext.Press)
	if !player.paused || player.at != 500 || player.seeks != 1 {
		t.Fatalf("paused beat backward: %+v", player)
	}
	key("RIGHT", gcontext.Press)
	key("RIGHT", gcontext.Press)
	if !player.paused || player.at != 1250 {
		t.Fatalf("beat step across new tempo: %+v", player)
	}
	key("SPACE", gcontext.Press)
	if player.paused {
		t.Fatal("replay did not resume from stepped position")
	}
}

func TestReplayBindingsCanBeChanged(t *testing.T) {
	bindings := settings.Input.Replay
	original := *bindings
	t.Cleanup(func() { *bindings = original })
	bindings.PlayPause, bindings.PreviousBeat, bindings.NextBeat = "P", "N", "M"
	player, timeline := newTimelineFixture()
	if timeline.HandleKey(gcontext.KeyEvent{Name: "SPACE", Action: gcontext.Press}) {
		t.Fatal("default play/pause key was still active after rebinding")
	}
	timeline.HandleKey(gcontext.KeyEvent{Name: "P", Action: gcontext.Press})
	timeline.ApplyInput()
	timeline.HandleKey(gcontext.KeyEvent{Name: "M", Action: gcontext.Press})
	timeline.ApplyInput()
	if !player.paused || player.at != 1250 {
		t.Fatalf("custom replay bindings did not act: %+v", player)
	}
}

func TestReplayWheelMovesPlayhead(t *testing.T) {
	player, timeline := newTimelineFixture()
	const panelY = replayPanel + 61
	timeline.Scroll(panelY, -1)
	if timeline.ApplyInput() {
		t.Fatal("hidden timeline handled a scroll")
	}
	timeline.visible = true
	timeline.Scroll(replayPanel-1, -1)
	if timeline.ApplyInput() {
		t.Fatal("timeline handled a scroll outside the panel")
	}
	timeline.Scroll(panelY, -1)
	timeline.Scroll(panelY, -0.5)
	timeline.Scroll(panelY, 1)
	if !timeline.ApplyInput() || player.seeks != 1 || player.at != 1250 || player.paused {
		t.Fatalf("wheel should coalesce into one seek while playing: %+v", player)
	}
	player.paused = true
	timeline.Scroll(panelY, 10)
	if !timeline.ApplyInput() || player.seeks != 2 || player.at != timeline.start || !player.paused {
		t.Fatalf("wheel should clamp to the start and stay paused: %+v", player)
	}
	timeline.Scroll(panelY, 1)
	if timeline.ApplyInput() || player.seeks != 2 {
		t.Fatal("wheel sought again at the replay boundary")
	}
	timeline.Scroll(panelY, -1000)
	if !timeline.ApplyInput() || player.at != timeline.end || !player.paused {
		t.Fatalf("wheel should clamp to the end and stay paused: %+v", player)
	}
}

func TestReplayDragCoalescesExtremeMoves(t *testing.T) {
	player, timeline := newTimelineFixture()
	const width = 1280.0
	const railY = replayPanel + 61
	timeline.MouseButton(20, 706, width, true)
	if !timeline.visible {
		t.Fatal("tab did not open the timeline")
	}
	timeline.MouseButton(replayInset, railY, width, true)
	timeline.Scroll(railY, -4)
	for i := range 10_000 {
		timeline.UpdateInput(float64(i%2)*width, width, true, true)
		if timeline.ApplyInput() || player.seeks != 0 || !player.paused {
			t.Fatal("replay applied a seek during a held drag")
		}
	}
	if player.preview == nil || *player.preview != 120_000 {
		t.Fatalf("wrong preview target: %v", player.preview)
	}
	timeline.MouseButton(width/2, railY, width, false)
	// Both clicks may be delivered in one SDL poll before the pending seek.
	timeline.MouseButton(replayInset, railY, width, true)
	timeline.MouseButton(width/2, railY, width, false)
	timeline.ApplyInput()
	if player.seeks != 1 || player.at != 60_000 || player.paused || player.preview != nil {
		t.Fatalf("expected one committed seek and resumed playback: %+v", player)
	}
	timeline.MouseButton(20, replayPanel-12, width, true)
	if timeline.visible {
		t.Fatal("tab did not minimize the timeline")
	}
}

func TestReplayFocusLossAndPlayAtEnd(t *testing.T) {
	player, timeline := newTimelineFixture()
	timeline.visible = true
	timeline.MouseButton(300, 705, 1280, true)
	timeline.UpdateInput(1000, 1280, false, false)
	timeline.ApplyInput()
	if player.seeks != 0 || player.paused || player.preview != nil {
		t.Fatalf("focus loss must cancel the drag and restore playback: %+v", player)
	}
	player.at, player.paused = timeline.end, true
	timeline.HandleKey(gcontext.KeyEvent{Name: "SPACE", Action: gcontext.Press})
	timeline.ApplyInput()
	if player.at != timeline.start || player.paused {
		t.Fatalf("play at end must restart the replay: %+v", player)
	}
}

func TestReplayBeatButtonsSnapWithOffset(t *testing.T) {
	player, timeline := newTimelineFixture()
	player.at, player.offset, player.paused = 895, 20, true
	timeline.visible = true
	timeline.MouseButton(200, replayPanel+20, 1280, true)
	if !timeline.ApplyInput() || player.at != 1020 || !player.paused {
		t.Fatalf("next beat should snap to the timing point plus offset: %+v", player)
	}
	timeline.MouseButton(120, replayPanel+20, 1280, true)
	if !timeline.ApplyInput() || player.at != 520 || !player.paused {
		t.Fatalf("previous beat should cross the timing point plus offset: %+v", player)
	}
}

func TestReplayBeatStepsUseChartGrid(t *testing.T) {
	timings := objects.NewTimings()
	timings.AddPoint(100, 500, 1, 0, 1, 4, false, false, false)
	timings.AddPoint(750, -50, 1, 0, 1, 4, true, false, false)
	timings.AddPoint(950, 1000.0/3, 1, 0, 1, 4, false, false, false)
	timings.FinalizePoints()
	for _, test := range []struct {
		name     string
		at, want float64
		forward  bool
	}{
		{"before first timing point", 20, 100, true},
		{"back from first timing point", 100, -400, false},
		{"snap earlier within beat", 875, 600, false},
		{"snap later to new timing point", 875, 950, true},
		{"back from off-grid timing point", 950, 600, false},
		{"forward from exact beat", 950, 950 + 1000.0/3, true},
		{"before fractional beat", 1283, 950 + 1000.0/3, true},
		{"forward from fractional beat with rounding", 950 + 1000.0/3 - 1e-9, 950 + 2000.0/3, true},
		{"back from fractional beat with rounding", 950 + 1000.0/3 + 1e-9, 950, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := timings.StepBeat(test.at, test.forward); math.Abs(got-test.want) > 1e-8 {
				t.Fatalf("step from %v = %v, want %v", test.at, got, test.want)
			}
		})
	}
}

func BenchmarkReplayDragUpdates(b *testing.B) {
	_, timeline := newTimelineFixture()
	timeline.visible = true
	timeline.MouseButton(replayInset, replayPanel+61, 1280, true)
	x := 0.0
	b.ReportAllocs()
	for b.Loop() {
		timeline.UpdateInput(x, 1280, true, true)
		x = 1280 - x
	}
}

func TestNativeReplayMissMarkersUseChartJudgements(t *testing.T) {
	previous := settings.LOCALOFFSET
	settings.LOCALOFFSET = 20
	t.Cleanup(func() { settings.LOCALOFFSET = previous })
	mapInfo := beatmap.NewBeatMap()
	rep := &taiko.Replay{
		Header: &rplpa.Replay{OsuVersion: 30000001},
		Map: &beatmap.TaikoMap{
			Metadata: mapInfo,
			Notes: []beatmap.TaikoNote{
				{StartTime: 1000, EndTime: 1000, Kind: beatmap.TaikoCentre},
				{StartTime: 2000, EndTime: 2000, Kind: beatmap.TaikoRim},
			},
		},
		Actions: []taiko.ActionChange{{Time: 1000, Pressed: taiko.LeftCentre}},
	}
	if got := (&TaikoPlayer{replay: rep}).ReplayMisses(); !slices.Equal(got, []float64{2020}) {
		t.Fatalf("Taiko misses %v, want [2020]", got)
	}
	catch := &KeysFruitPlayer{session: &keysfruit.Session{
		Chart: &keysfruit.Chart{CatchWidth: 40, Objects: []keysfruit.Object{
			{Time: 1000, End: 1000, X: 0, Kind: keysfruit.Fruit},
			{Time: 1200, End: 1200, X: 0, Kind: keysfruit.Banana},
		}},
		Frames: []keysfruit.Frame{{Time: 0, X: 256}},
	}}
	if got := catch.ReplayMisses(); !slices.Equal(got, []float64{1020}) {
		t.Fatalf("Catch misses %v, want [1020] without the optional banana", got)
	}
	mania := &KeysFruitPlayer{session: &keysfruit.Session{
		Chart: &keysfruit.Chart{Metadata: mapInfo, Keys: 4, Objects: []keysfruit.Object{
			{Time: 1000, End: 1000, Lane: 0},
			{Time: 1300, End: 1700, Lane: 1},
		}},
		Frames: []keysfruit.Frame{{Time: 1000, Keys: 1}, {Time: 1020, Keys: 0}},
	}}
	if got := mania.ReplayMisses(); !slices.Equal(got, []float64{1320, 1720}) {
		t.Fatalf("Mania misses %v, want hold head and tail markers", got)
	}
}
