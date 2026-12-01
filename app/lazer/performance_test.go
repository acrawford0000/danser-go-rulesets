package lazer

import (
	"testing"

	"github.com/wieku/rplpa"
)

func TestReplayStatisticsKeepsCatchResultsSeparate(t *testing.T) {
	req := PerformanceRequest{Mode: "catch"}
	req.ReplayStatistics(&rplpa.Replay{
		OsuVersion: 30000025, MaxCombo: 9, CountMiss: 100,
		ScoreInfo: &rplpa.ScoreInfo{Statistics: map[rplpa.LazerHitResult]int64{
			rplpa.LazerGreat: 4, rplpa.LazerMiss: 1,
			rplpa.LazerLargeTickHit: 3, rplpa.LazerLargeTickMiss: 1,
			rplpa.LazerSmallTickHit: 2, rplpa.LazerSmallTickMiss: 2,
		}},
	})
	if req.Accuracy != 9.0/13 || req.Combo != 9 || req.Statistics["miss"] != 1 || req.Statistics["small_tick_miss"] != 2 {
		t.Fatalf("wrong official Catch inputs: %+v", req)
	}
}

func TestReplayStatisticsUsesClassicForStable(t *testing.T) {
	req := PerformanceRequest{Mode: "mania"}
	req.ReplayStatistics(&rplpa.Replay{OsuVersion: 20231102, CountGeki: 10, CountKatu: 5})
	if len(req.Mods) != 1 || req.Mods[0].Acronym != "CL" || req.Statistics["good"] != 5 {
		t.Fatalf("wrong legacy Mania inputs: %+v", req)
	}
}
