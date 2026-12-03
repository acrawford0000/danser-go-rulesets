package states

import (
	"context"
	"fmt"
	"log"
	"math"
	"sort"

	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/app/rulesets/keysfruit"
	"github.com/wieku/danser-go/app/settings"
)

const performanceSampleInterval = 125

func (p *KeysFruitPlayer) loadOfficialPerformance() {
	install := settings.General.GetLazerInstallDir()
	if install == "" {
		return
	}
	session := p.session
	mode := "catch"
	if session.Chart.Keys > 0 {
		mode = "mania"
	}
	request := lazer.PerformanceRequest{Mode: mode, Beatmap: session.Chart.Metadata.ChartPath(), Mods: session.Mods.Official}
	ctx, cancel := context.WithCancel(context.Background())
	updates := make(chan lazer.Performance, 2)
	p.cancelPerformance, p.performanceUpdate = cancel, updates

	if session.Replay == nil {
		input := make(chan lazer.PerformanceSample, 1)
		p.performanceInputs = input
		go func() {
			defer close(updates)
			if err := lazer.StreamPerformance(ctx, install, request, input, updates); err != nil && ctx.Err() == nil {
				log.Println("osu!lazer live performance:", err)
			}
		}()
		return
	}

	start := p.start
	calculate := func() {
		defer close(updates)
		request.ReplayStatistics(session.Replay)
		request.Samples = replayPerformanceSamples(ctx, session, start, mode)
		if ctx.Err() != nil {
			return
		}
		value, err := lazer.CalculatePerformance(ctx, install, request)
		if err != nil {
			if ctx.Err() == nil {
				log.Println(err)
			}
			return
		}
		value.Times = make([]float64, len(request.Samples))
		for i, point := range request.Samples {
			value.Times[i] = point.Time
		}
		updates <- value
	}
	if settings.RECORD {
		calculate()
		p.readPerformance()
	} else {
		go calculate()
	}
}

func replayPerformanceSamples(ctx context.Context, session *keysfruit.Session, start float64, mode string) []lazer.PerformanceSample {
	type snapshot struct {
		at    float64
		score keysfruit.Score
	}
	var snapshots []snapshot
	sim := keysfruit.NewSimulation(session, start)
	sim.OnJudgement = func(at float64) {
		if ctx.Err() != nil {
			return
		}
		next := snapshot{at, sim.Score}
		if n := len(snapshots); n > 0 && math.Floor(snapshots[n-1].at/performanceSampleInterval) == math.Floor(at/performanceSampleInterval) {
			snapshots[n-1] = next
		} else {
			snapshots = append(snapshots, next)
		}
	}
	sim.Advance(math.Inf(1))
	points := make([]lazer.PerformanceSample, len(snapshots))
	for i, point := range snapshots {
		points[i] = makePerformanceSample(mode, point.at, point.score)
	}
	return points
}

func (p *KeysFruitPlayer) readPerformance() {
	select {
	case value, ok := <-p.performanceUpdate:
		if ok {
			p.performance, p.performanceAvailable = value, true
		} else {
			p.performanceUpdate, p.performanceInputs = nil, nil
		}
	default:
	}
}

func (p *KeysFruitPlayer) submitPerformance(at float64) {
	if p.performanceInputs == nil {
		return
	}
	score := p.sim.Score
	if score.Judged() == p.submittedJudgements ||
		!score.Complete() && p.submittedJudgements > 0 && at-p.submittedAt < performanceSampleInterval {
		return
	}
	mode := "catch"
	if p.session.Chart.Keys > 0 {
		mode = "mania"
	}
	sample := makePerformanceSample(mode, at, score)
	select {
	case <-p.performanceInputs:
	default:
	}
	p.performanceInputs <- sample
	p.submittedJudgements, p.submittedAt = score.Judged(), at
}

func makePerformanceSample(mode string, at float64, score keysfruit.Score) lazer.PerformanceSample {
	point := lazer.PerformanceSample{Time: at, Combo: score.MaxCombo, Accuracy: score.Accuracy(), Complete: score.Complete()}
	if mode == "mania" {
		point.Statistics = map[string]int64{
			"perfect": int64(score.Counts[keysfruit.Perfect]), "great": int64(score.Counts[keysfruit.Great]),
			"good": int64(score.Counts[keysfruit.Good]), "ok": int64(score.Counts[keysfruit.OK]),
			"meh": int64(score.Counts[keysfruit.Meh]), "miss": int64(score.Counts[keysfruit.Miss]),
		}
	} else {
		point.Statistics = map[string]int64{
			"great": int64(score.CatchHits[keysfruit.Fruit]), "miss": int64(score.CatchMisses[keysfruit.Fruit]),
			"large_tick_hit": int64(score.CatchHits[keysfruit.Droplet]), "large_tick_miss": int64(score.CatchMisses[keysfruit.Droplet]),
			"small_tick_hit": int64(score.CatchHits[keysfruit.TinyDroplet]), "small_tick_miss": int64(score.CatchMisses[keysfruit.TinyDroplet]),
		}
	}
	return point
}

func (p *KeysFruitPlayer) performanceLabel(now float64) string {
	if !p.performanceAvailable {
		if p.performanceUpdate != nil {
			return "Calculating PP…"
		}
		if chart := p.session.Chart.Metadata.LazerChart; chart != nil && len(p.session.Mods.Official) == 0 {
			return fmt.Sprintf("%.2f stars   PP unavailable", chart.Stars)
		}
		return "PP unavailable"
	}
	value := p.performance
	pp := 0.0
	if p.session.Replay != nil {
		i := sort.Search(len(value.Times), func(i int) bool { return value.Times[i] > now })
		if i > 0 {
			pp = value.Points[i-1]
		}
		if value.PP != nil && p.sim.Score.Complete() {
			pp = *value.PP
		}
	} else if value.PP != nil {
		pp = *value.PP
	}
	return fmt.Sprintf("%.2f stars   %.1f pp", value.Stars, pp)
}

func (p *KeysFruitPlayer) displayScore(now float64) int64 {
	if replay := p.session.Replay; replay != nil && replay.Score != 0 &&
		p.sim.Score.Complete() && now >= float64(p.session.Chart.Metadata.Length) {
		return int64(uint32(replay.Score))
	}
	score := math.RoundToEven(p.sim.Score.Points())
	if p.performance.ScoreMultiplier != nil {
		score = math.RoundToEven(score * *p.performance.ScoreMultiplier)
	}
	return int64(score)
}
