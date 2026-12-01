package lazer

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"slices"
	"time"

	"github.com/wieku/rplpa"
)

type PerformanceRequest struct {
	Mode, Beatmap string
	Mods          []rplpa.ModInfo
	Statistics    map[string]int64
	Accuracy      float64
	Combo         int
	Legacy        bool
}

type Performance struct {
	Stars, MaxPP float64
	PP           *float64
}

func CalculatePerformance(ctx context.Context, install string, request PerformanceRequest) (Performance, error) {
	if install == "" {
		return Performance{}, fmt.Errorf("osu!lazer installation is unavailable")
	}
	input, err := json.Marshal(request)
	if err != nil {
		return Performance{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	output, err := workerOutputWithInput(ctx, install, "--performance", bytes.NewReader(input))
	if err != nil {
		return Performance{}, fmt.Errorf("osu!lazer %s calculator: %w", request.Mode, err)
	}
	var result Performance
	if err = json.Unmarshal(output, &result); err != nil {
		return Performance{}, fmt.Errorf("read osu!lazer calculator result: %w", err)
	}
	return result, nil
}

// ReplayStatistics uses the score's recorded counts, which need not exactly
// match the displayed local simulation. Legacy Catch combines big misses.
func (r *PerformanceRequest) ReplayStatistics(replay *rplpa.Replay) {
	r.Combo = int(replay.MaxCombo)
	r.Legacy = replay.OsuVersion < 30000000
	if r.Legacy && !slices.ContainsFunc(r.Mods, func(mod rplpa.ModInfo) bool { return mod.Acronym == "CL" }) {
		r.Mods = append(slices.Clone(r.Mods), rplpa.ModInfo{Acronym: "CL"})
	}
	r.Statistics = make(map[string]int64)
	if replay.ScoreInfo != nil && len(replay.ScoreInfo.Statistics) > 0 {
		for kind, count := range replay.ScoreInfo.Statistics {
			r.Statistics[string(kind)] = count
		}
	} else {
		r.Statistics["great"] = int64(replay.Count300)
		r.Statistics["miss"] = int64(replay.CountMiss)
		switch r.Mode {
		case "mania":
			r.Statistics["perfect"] = int64(replay.CountGeki)
			r.Statistics["good"] = int64(replay.CountKatu)
			r.Statistics["ok"] = int64(replay.Count100)
			r.Statistics["meh"] = int64(replay.Count50)
		case "catch":
			r.Statistics["large_tick_hit"] = int64(replay.Count100)
			r.Statistics["small_tick_hit"] = int64(replay.Count50)
			r.Statistics["small_tick_miss"] = int64(replay.CountKatu)
		default:
			r.Statistics["ok"] = int64(replay.Count100)
		}
	}
	s := r.Statistics
	var points, total int64
	switch r.Mode {
	case "mania":
		points = 305*s["perfect"] + 300*s["great"] + 200*s["good"] + 100*s["ok"] + 50*s["meh"]
		total = 305 * (s["perfect"] + s["great"] + s["good"] + s["ok"] + s["meh"] + s["miss"])
	case "catch":
		points = s["great"] + s["large_tick_hit"] + s["small_tick_hit"]
		total = points + s["miss"] + s["large_tick_miss"] + s["small_tick_miss"]
	default:
		points = 2*s["great"] + s["ok"]
		total = 2 * (s["great"] + s["ok"] + s["miss"])
	}
	if total > 0 {
		r.Accuracy = float64(points) / float64(total)
	}
}
