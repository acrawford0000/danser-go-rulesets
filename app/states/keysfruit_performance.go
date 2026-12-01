package states

import (
	"context"
	"log"

	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/app/rulesets/keysfruit"
	"github.com/wieku/danser-go/app/settings"
)

func (p *KeysFruitPlayer) performanceRequest() lazer.PerformanceRequest {
	mode := "catch"
	if p.session.Chart.Keys > 0 {
		mode = "mania"
	}
	return lazer.PerformanceRequest{
		Mode: mode, Beatmap: p.session.Chart.Metadata.ChartPath(), Mods: p.session.Mods.Official,
	}
}

func (p *KeysFruitPlayer) loadOfficialPerformance() {
	request := p.performanceRequest()
	if replay := p.session.Replay; replay != nil {
		request.ReplayStatistics(replay)
	}
	result, err := lazer.CalculatePerformance(context.Background(), settings.General.GetLazerInstallDir(), request)
	if err != nil {
		log.Println(err)
		return
	}
	p.performance, p.performanceAvailable = result, true
	log.Printf("osu!lazer %s difficulty: %.6f stars; %.6f SS PP", request.Mode, result.Stars, result.MaxPP)
	if result.PP != nil {
		log.Printf("osu!lazer %s replay performance: %.6f PP", request.Mode, *result.PP)
	}
}

func (p *KeysFruitPlayer) calculateLivePP(score keysfruit.Score) {
	request := p.performanceRequest()
	request.Combo, request.Accuracy = score.MaxCombo, score.Accuracy()
	if request.Mode == "mania" {
		request.Statistics = map[string]int64{
			"perfect": int64(score.Counts[keysfruit.Perfect]), "great": int64(score.Counts[keysfruit.Great]),
			"good": int64(score.Counts[keysfruit.Good]), "ok": int64(score.Counts[keysfruit.OK]),
			"meh": int64(score.Counts[keysfruit.Meh]), "miss": int64(score.Counts[keysfruit.Miss]),
		}
	} else {
		request.Statistics = map[string]int64{
			"great": int64(score.CatchHits[keysfruit.Fruit]), "miss": int64(score.CatchMisses[keysfruit.Fruit]),
			"large_tick_hit": int64(score.CatchHits[keysfruit.Droplet]), "large_tick_miss": int64(score.CatchMisses[keysfruit.Droplet]),
			"small_tick_hit": int64(score.CatchHits[keysfruit.TinyDroplet]), "small_tick_miss": int64(score.CatchMisses[keysfruit.TinyDroplet]),
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	install := settings.General.GetLazerInstallDir()
	result := make(chan lazer.Performance, 1)
	p.performanceUpdate, p.cancelPerformance = result, cancel
	go func() {
		value, err := lazer.CalculatePerformance(ctx, install, request)
		if err != nil {
			log.Println(err)
			return
		}
		if value.PP != nil {
			log.Printf("osu!lazer %s finished-play performance: %.6f PP", request.Mode, *value.PP)
		}
		result <- value
	}()
}
