package keysfruit

import (
	"testing"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/rulesets/playmods"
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
