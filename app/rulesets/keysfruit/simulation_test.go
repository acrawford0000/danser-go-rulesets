package keysfruit

import (
	"math"
	"testing"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/rulesets/playmods"
	"github.com/wieku/rplpa"
)

func TestManiaOrderedTapsAndHoldRelease(t *testing.T) {
	metadata := beatmap.NewBeatMap()
	metadata.Diff.SetOD(5)
	chart := &Chart{Metadata: metadata, Keys: 4, Objects: []Object{
		{Time: 1000, End: 1000, Lane: 0}, {Time: 1060, End: 1060, Lane: 0}, {Time: 1300, End: 1700, Lane: 2},
	}}
	s := NewSimulation(&Session{Chart: chart, Mods: playmods.Config{Rate: 1}}, 0)
	s.SetKeys(1060, 1)
	s.SetKeys(1080, 0)
	s.SetKeys(1300, 4)
	s.SetKeys(1420, 0)
	s.SetKeys(1480, 4)
	s.SetKeys(1700, 0)
	if s.States[0].Head != Miss || s.States[1].Head != Perfect || s.States[2].Tail != Meh || s.Score.ComboBreaks != 1 {
		t.Fatalf("unexpected Mania states %+v; score %+v", s.States, s.Score)
	}
}

func TestCatchReplayInterpolationAndLiveDash(t *testing.T) {
	frames := []Frame{{Time: 100, X: 50}, {Time: 200, X: 150, Keys: 4}}
	if x, keys := catchReplayAt(frames, 150); x != 100 || keys != 0 {
		t.Fatalf("interpolated %.1f, keys %d", x, keys)
	}
	c := &Chart{CatchWidth: 80, Objects: []Object{{Time: 100, X: 256, Kind: Fruit, HyperTarget: 1}, {Time: 200, X: 456, Kind: Fruit, HyperTarget: -1}}}
	s := NewSimulation(&Session{Chart: c}, 0)
	s.Advance(100)
	s.SetKeys(100, 2)
	s.Advance(125)
	walk := s.X - 256
	s.SetKeys(125, 6)
	s.Advance(150)
	if dash := s.X - 256 - walk; walk <= 12.5 || dash != walk*2 {
		t.Fatalf("walk %f; dash %f", walk, dash)
	}
}

func TestCatchReplayDashUsesRecordedShift(t *testing.T) {
	replay := &rplpa.Replay{ReplayData: []*rplpa.ReplayData{
		{Time: 100, MouseX: 10},
		{Time: 100, MouseX: 50, KeyPressed: new(rplpa.KeyPressed{LeftClick: true})},
		{Time: 100, MouseX: 150},
		{Time: 100, MouseX: 200, KeyPressed: new(rplpa.KeyPressed{LeftClick: true, RightClick: true})},
	}}
	frames, err := decodeFrames(replay, 0)
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{Frames: frames}
	if x, dash := session.CatchDashAt(250); x != 100 || !dash {
		t.Fatalf("at 250 ms = (%v, %v), want (100, true)", x, dash)
	}
	for _, at := range []float64{99, 199, 300, 400} {
		if _, dash := session.CatchDashAt(at); dash {
			t.Errorf("unexpected dash at %v ms", at)
		}
	}
}

func TestManiaScoreIncludesHoldHeadAndTail(t *testing.T) {
	mapInfo := beatmap.NewBeatMap()
	chart := &Chart{Metadata: mapInfo, Keys: 4, Objects: []Object{
		{Time: 1000, End: 1500},
		{Time: 2000, End: 2000},
	}}
	session := &Session{Chart: chart, Mods: playmods.Config{Rate: 1}}
	sim := NewSimulation(session, 0)
	sim.SetKeys(1000, 1)
	if got := sim.Score.Points(); !(got > 0 && got < 1_000_000) {
		t.Fatalf("hold head score = %v, want partial credit", got)
	}
	sim.SetKeys(1500, 0)
	sim.SetKeys(2000, 1)
	if !sim.Score.Complete() || math.Abs(sim.Score.Points()-1_000_000) > 1e-6 {
		t.Fatalf("perfect hold and tap = %v", sim.Score.Points())
	}
	missed := NewSimulation(session, 0)
	missed.SetKeys(1000, 1)
	missed.SetKeys(1100, 0)
	missed.SetKeys(2000, 1)
	missed.Advance(2500)
	if !missed.Score.Complete() || missed.Score.Points() >= sim.Score.Points() {
		t.Fatalf("dropped hold score = %v", missed.Score.Points())
	}
}

func TestCatchScoreWeightsTinyDropletsAndBananas(t *testing.T) {
	chart := &Chart{CatchWidth: 80, Objects: []Object{
		{Time: 1000, X: 256, Kind: Fruit, HyperTarget: -1},
		{Time: 1400, X: 256, Kind: Droplet, HyperTarget: -1},
		{Time: 1500, X: 256, Kind: TinyDroplet, HyperTarget: -1},
		{Time: 1700, X: 256, Kind: Banana, HyperTarget: -1},
	}}
	sim := NewSimulation(&Session{Chart: chart}, 0)
	sim.Advance(1500)
	if !sim.Score.Complete() || sim.Score.Combo != 2 || math.Abs(sim.Score.Points()-1_000_000) > 1e-6 {
		t.Fatalf("Catch full combo = %v (%dx)", sim.Score.Points(), sim.Score.Combo)
	}
	sim.Advance(1700)
	if math.Abs(sim.Score.Points()-1_000_200) > 1e-6 {
		t.Fatalf("Catch score with banana = %v", sim.Score.Points())
	}
	chart.Objects[2].X = 0
	missed := NewSimulation(&Session{Chart: chart}, 0)
	missed.Advance(1700)
	if missed.Score.Combo != 2 || math.Abs(missed.Score.Points()-800_200) > 1e-6 {
		t.Fatalf("Catch score with a missed tiny droplet = %v (%dx)", missed.Score.Points(), missed.Score.Combo)
	}
}
