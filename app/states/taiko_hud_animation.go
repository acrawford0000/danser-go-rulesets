package states

import (
	"math"

	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/math/animation/easing"
)

type taikoHUDTween struct {
	from, target, start, duration float64
}

func (t taikoHUDTween) value(now float64, curve func(float64) float64) float64 {
	if t.duration == 0 {
		return t.target
	}
	x := curve(min(1, max(0, (now-t.start)/t.duration)))
	return t.from + (t.target-t.from)*x
}

func (t *taikoHUDTween) to(now, target, duration float64, curve func(float64) float64) {
	if target != t.target {
		*t = taikoHUDTween{t.value(now, curve), target, now, duration}
	}
}

type taikoHUDAnimation struct {
	score, combo, pp, health                              taikoHUDTween
	accuracy                                              [3]taikoHUDTween
	keys                                                  [4]taikoHUDTween
	latestHit                                             float64
	timing                                                skin.LazerTiming
	comboPop                                              float64
	argonScore, argonCombo, argonPP, argonUR, argonHealth taikoHUDTween
	argonAccuracy                                         [3]taikoHUDTween
	comboBreak, damageAt                                  float64
}

var taikoHUDKeys = [...]taiko.DrumAction{taiko.LeftCentre, taiko.RightCentre, taiko.LeftRim, taiko.RightRim}

func (p *TaikoPlayer) bindHUDAnimation() {
	if len(p.hudLayout)+len(p.playfieldLayout) == 0 {
		return
	}
	p.hudAnimation = taikoHUDAnimation{latestHit: math.Inf(-1), comboPop: math.Inf(-1), comboBreak: math.Inf(-1), damageAt: math.Inf(-1)}
	a := &p.hudAnimation
	a.accuracy[0].target, a.accuracy[1].target = 1, 1
	a.argonAccuracy[0].target, a.argonAccuracy[1].target = 1, 1
	for i := range a.keys {
		a.keys[i].target = 1
	}
	p.sim.ObserveHUD(p.updateHUDAnimation)
}

func (p *TaikoPlayer) updateHUDAnimation(now float64, s taiko.Summary, held taiko.DrumAction) {
	a := &p.hudAnimation
	a.score.to(now, float64(s.Score), 1000, easing.OutQuad)
	a.argonScore.to(now, float64(s.Score), 250, easing.OutQuad)
	graded := s.Great + s.OK + s.Miss
	base := float64(s.Great) + float64(s.OK)/2
	minimum := base / float64(max(1, p.regularObjectCount))
	maximum := min(1, minimum+float64(max(0, p.regularObjectCount-graded))/float64(max(1, p.regularObjectCount)))
	for i, target := range [...]float64{s.Accuracy(), maximum, minimum} {
		a.accuracy[i].to(now, target, 375, easing.OutQuad)
		a.argonAccuracy[i].to(now, target, 250, easing.OutQuad)
	}
	combo := float64(s.Combo)
	if combo > a.combo.target {
		a.comboPop = now
	}
	if combo == 0 && a.combo.target > 1 {
		a.comboBreak = now
	}
	if s.Health < a.health.target {
		a.damageAt = now
	}
	a.combo.to(now, combo, max(20, 20*math.Abs(combo-a.combo.value(now, easing.OutQuad))), easing.OutQuad)
	a.argonCombo.to(now, combo, 250, easing.OutQuad)
	a.health.to(now, s.Health, 200, easing.OutQuint)
	a.argonHealth.to(now, s.Health, 500, easing.OutQuint)
	a.argonUR.to(now, s.UnstableRate, 250, easing.OutQuad)
	if graded < len(p.hudPerformance.Points) {
		a.pp.to(now, p.hudPerformance.Points[graded], 500, easing.OutQuad)
		a.argonPP.to(now, p.hudPerformance.Points[graded], 250, easing.OutQuad)
	}
	for i, key := range taikoHUDKeys {
		scale := 1.0
		if held&key != 0 {
			scale = 0.8
		}
		a.keys[i].to(now, scale, 160, easing.OutQuad)
	}
	if hit, ok := p.sim.LatestTimingHit(); ok && hit.Time != a.latestHit {
		a.latestHit = hit.Time
		a.timing.Add(hit.Time, hit.Offset)
	}
}
