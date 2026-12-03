package states

import (
	"math"
	"testing"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/rulesets/keysfruit"
	"github.com/wieku/danser-go/app/rulesets/playmods"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/platform/gcontext"
	"github.com/wieku/rplpa"
)

func TestManiaLegacyColumnSizes(t *testing.T) {
	var art maniaArt
	values := map[string]string{
		"columnwidth":             "20,40,30,50",
		"columnspacing":           "2,3,4,99",
		"widthfornoteheightscale": "0",
	}
	art.loadColumnSizes(values, 4)
	widths, gaps := [4]float64{30, 60, 45, 75}, [4]float64{3, 4.5, 6, 0}
	for i, column := range art.columns {
		if column.width != widths[i] || column.spacing != gaps[i] {
			t.Errorf("column %d: got width %v and gap %v", i, column.width, column.spacing)
		}
	}
	if art.noteWidth != 30 {
		t.Errorf("note height basis = %v, want the smallest lane width", art.noteWidth)
	}
	values["widthfornoteheightscale"] = "25"
	art.loadColumnSizes(values, 4)
	if art.noteWidth != 37.5 {
		t.Errorf("explicit note height basis = %v, want 37.5", art.noteWidth)
	}
}

func TestManiaLegacyNoteAnchors(t *testing.T) {
	image := &texture.TextureRegion{Width: 256, Height: 256}
	for _, direction := range []float64{1, -1} {
		center, height := maniaNoteGeometry(image, 106.5, 690, direction)
		if center+height/2 != 690 || height != direction*106.5 {
			t.Fatalf("direction %v: center %v, signed height %v", direction, center, height)
		}
	}
}

func TestCatchLegacyGeometryAt720p(t *testing.T) {
	span, plate, travel := catchPlayfield(1280)
	if span != 768 || math.Abs(plate-618) > 0.001 || travel != 660 {
		t.Fatalf("playfield span %f, plate %f, travel %f", span, plate, travel)
	}
	width, height := catchFruitSize(&texture.TextureRegion{Width: 128, Height: 128}, 0.85*1.5)
	if math.Abs(width-163.2) > 0.001 || width != height {
		t.Fatalf("Motionctb fruit size %f x %f", width, height)
	}
}

func TestManiaReplayScrollKeysAreTemporary(t *testing.T) {
	original := settings.Input.Mania.ScrollSpeed
	settings.Input.Mania.ScrollSpeed = 1
	t.Cleanup(func() { settings.Input.Mania.ScrollSpeed = original })
	session := &keysfruit.Session{Chart: &keysfruit.Chart{Keys: 4}, Replay: &rplpa.Replay{}}
	p := &KeysFruitPlayer{session: session}
	if !p.HandleKey(gcontext.KeyEvent{Name: "F3", Action: gcontext.Press}) || p.maniaSpeedMultiplier() != 0.9 {
		t.Fatal("F3 should slow a Mania replay")
	}
	if !p.HandleKey(gcontext.KeyEvent{Name: "F4", Action: gcontext.Repeat}) || p.maniaSpeedMultiplier() != 1 {
		t.Fatal("F4 should speed up a Mania replay on press or repeat")
	}
	for range 50 {
		p.HandleKey(gcontext.KeyEvent{Name: "F4", Action: gcontext.Repeat})
	}
	if p.maniaSpeedMultiplier() != 4 || settings.Input.Mania.ScrollSpeed != 1 {
		t.Fatal("scroll adjustment should clamp and preserve the saved preference")
	}
	catch := &KeysFruitPlayer{session: &keysfruit.Session{Chart: &keysfruit.Chart{}, Replay: session.Replay}}
	if catch.HandleKey(gcontext.KeyEvent{Name: "F4", Action: gcontext.Press}) {
		t.Fatal("Catch replay should leave F4 alone")
	}
}

func TestManiaLiveHoldReleaseTracksPhysicalKey(t *testing.T) {
	chart := &keysfruit.Chart{
		Metadata: beatmap.NewBeatMap(),
		Keys:     8,
		Objects:  []keysfruit.Object{{Time: 1000, End: 2000, Lane: 7}, {Time: 2110, End: 2110, Lane: 7}},
	}
	session := &keysfruit.Session{Chart: chart, Mods: playmods.Config{Rate: 1}}
	p := &KeysFruitPlayer{session: session, track: &bass.TrackBass{}, started: true, liveKeys: map[string]uint16{";": 1 << 7}}
	p.sim = keysfruit.NewSimulation(session, 0)
	send := func(at float64, name string, action gcontext.Action) {
		t.Helper()
		p.time += at - p.chartTime()
		event := gcontext.KeyEvent{Name: name, Scancode: sdl.SCANCODE_SEMICOLON, Action: action}
		if !p.HandleKey(event) {
			t.Fatalf("missed %q key transition at %v", name, at)
		}
	}
	send(1000, ";", gcontext.Press)
	send(1300, ":", gcontext.Repeat)
	if !p.sim.States[0].Holding || p.sim.States[0].Head != keysfruit.Perfect {
		t.Fatalf("Mania did not keep holding across a repeat: %+v", p.sim.States[0])
	}
	send(2000, ":", gcontext.Release)
	send(2110, ";", gcontext.Press)
	if p.sim.States[0].Holding || p.sim.States[0].Tail != keysfruit.Perfect || p.sim.States[1].Head != keysfruit.Perfect {
		t.Fatalf("hold release interfered with the next note: %+v", p.sim.States)
	}
}
