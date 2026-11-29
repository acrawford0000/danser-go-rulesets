package taiko

import (
	"math"
	"strings"
	"testing"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/rplpa"
)

func TestJudgementsAcrossFrameRates(t *testing.T) {
	replay := judgementFixture(t, `256,192,100,1,4
256,192,200,1,8
256,192,300,1,0
256,192,340,1,0
256,192,500,1,8
`, []ActionChange{
		{Time: 100, Pressed: LeftCentre | RightCentre},
		{Time: 110, Released: LeftCentre | RightCentre},
		{Time: 242, Pressed: LeftRim},
		{Time: 246, Released: LeftRim},
		{Time: 380, Pressed: LeftCentre},
		{Time: 381, Released: LeftCentre},
		{Time: 500, Pressed: RightCentre},
	})

	for _, step := range []float64{1, 1000.0 / 60, 1000} {
		sim, err := NewSimulation(replay)
		if err != nil {
			t.Fatal(err)
		}
		for now := 0.0; now < 1000; now += step {
			sim.AdvanceTo(now, nil)
		}
		sim.AdvanceTo(1000, nil)
		s := sim.Summary()
		if s.Great != 1 || s.OK != 2 || s.Miss != 2 || s.StrongBonus != 1 || s.MaxCombo != 2 {
			t.Errorf("step %v MS: got %+v", step, s)
		}
		if sim.Note(2).Time != 373.5 || sim.Note(3).Time != 380 {
			t.Errorf("step %v MS: a late hit should pass to the next note", step)
		}
		for i, want := range []Result{Miss, OK, Miss, OK, Great, Pending} {
			if got := sim.RecentJudgement(i); got != want {
				t.Errorf("step %v MS: recent judgement %d = %v, want %v", step, i, got, want)
			}
		}
		wantHealth := 5.2*sim.healthGain - 2*sim.healthLoss
		if math.Abs(s.Health-wantHealth) > 1e-9 {
			t.Errorf("step %v MS: health = %v, want %v", step, s.Health, wantHealth)
		}
	}
}

func TestLongNoteProgress(t *testing.T) {
	replay := judgementFixture(t, `256,192,100,2,4,L|300:192,1,112
256,192,1000,8,0,1300
256,192,1600,8,0,1900
`, []ActionChange{
		{Time: 100, Pressed: LeftCentre | RightCentre},
		{Time: 102, Released: LeftCentre | RightCentre},
		{Time: 225, Pressed: LeftRim},
		{Time: 230, Released: LeftRim},
		{Time: 1000, Pressed: LeftCentre},
		{Time: 1030, Pressed: RightCentre},
		{Time: 1050, Pressed: LeftRim},
		{Time: 1100, Pressed: RightRim},
		{Time: 1150, Released: LeftCentre | RightCentre | LeftRim | RightRim},
		{Time: 1175, Pressed: LeftCentre},
		{Time: 1650, Pressed: LeftRim},
	})
	sim, err := NewSimulation(replay)
	if err != nil {
		t.Fatal(err)
	}
	sim.AdvanceTo(2000, nil)
	roll, swell, missed := sim.Note(0), sim.Note(1), sim.Note(2)
	if roll.Result != RollComplete || roll.Hits != 2 || roll.Required != 4 ||
		swell.Result != SwellComplete || swell.Hits != 2 || missed.Result != SwellMiss || missed.Hits != 1 {
		t.Fatalf("roll %+v, swell %+v, missed swell %+v", roll, swell, missed)
	}
	summary := sim.Summary()
	if summary.MaxCombo != 0 || summary.Great != 0 || summary.Miss != 0 ||
		summary.StrongBonus != 3 || summary.SwellsCompleted != 1 || summary.SwellsMissed != 1 {
		t.Fatalf("long note bonuses and misses must leave regular accuracy and combo intact: %+v", summary)
	}
}

func TestLiveActionsUseReplayJudgements(t *testing.T) {
	replay := judgementFixture(t, "256,192,100,1,4\n256,192,200,1,8\n", []ActionChange{
		{Time: 100, Pressed: LeftCentre},
		{Time: 104, Pressed: RightCentre},
		{Time: 105, Released: LeftCentre | RightCentre},
		{Time: 200, Pressed: LeftRim},
	})
	replayed, err := NewSimulation(replay)
	if err != nil {
		t.Fatal(err)
	}
	replayed.AdvanceTo(400, nil)
	liveReplay := *replay
	liveReplay.Live = true
	liveReplay.Actions = nil
	live, err := NewSimulation(&liveReplay)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range replay.Actions {
		live.ApplyAction(change, nil)
	}
	live.AdvanceTo(400, nil)
	if got, want := live.Summary(), replayed.Summary(); got != want || got.Great != 2 || got.StrongBonus != 1 {
		t.Fatalf("live = %+v, replay = %+v", got, want)
	}
}

func judgementFixture(t *testing.T, objects string, actions []ActionChange) *Replay {
	t.Helper()
	m, err := beatmap.ReadTaikoMap(strings.NewReader(`osu file format v14
[General]
Mode:1
[Difficulty]
OverallDifficulty:6
SliderMultiplier:1.4
[TimingPoints]
0,500,4,1,0,100,1,0
[HitObjects]
` + objects))
	if err != nil {
		t.Fatal(err)
	}
	return &Replay{Map: m, Header: &rplpa.Replay{OsuVersion: 30000016}, Actions: actions}
}
