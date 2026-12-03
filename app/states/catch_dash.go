package states

import (
	"math"

	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

const (
	catchTrailInterval = 16.0
	catchTrailDuration = 800.0
)

type catchTrailSample struct {
	at, x float64
	tint  color.Color
}

func (p *KeysFruitPlayer) drawCatcher(catcher *texture.TextureRegion, origin, plate, scale, csScale, now float64) {
	region, w, h, y := p.pixel, p.session.Chart.CatchWidth*scale, 12.0, plate+6
	if catcher != nil {
		region = *catcher
		spriteScale := 0.35 * csScale * scale
		w, h = spriteScale*float64(region.Width), spriteScale*float64(region.Height)
		y = plate + h/2 - 16*spriteScale
	}
	draw := func(x float64, tint color.Color, additive bool) {
		position := vector.NewVec2d(origin+x*scale, y)
		size := vector.NewVec2d(w/float64(region.Width), h/float64(region.Height))
		p.batch.DrawStObject(position, vector.Centre, size, false, false, 0, tint, additive, region)
	}
	tint := taikoWhite
	hyper := p.sim.HyperDashing()
	if hyper {
		tint = p.catch.hyper
	}
	draw(p.sim.X, tint, false)

	// Recorded Shift samples can be reconstructed immediately after a seek.
	// Live movement and hyperdashes use a short history from the simulation.
	if p.session.Replay != nil && !hyper {
		sample := math.Floor(now/catchTrailInterval) * catchTrailInterval
		for ; sample > now-catchTrailDuration; sample -= catchTrailInterval {
			tint := taikoWhite
			tint.A = catchTrailAlpha(now - sample)
			if tint.A < 0.001 {
				break
			}
			if x, dash := p.session.CatchDashAt(sample); dash {
				draw(x, tint, true)
			}
		}
	}

	first := 0
	for first < len(p.catchTrail) && now-p.catchTrail[first].at >= catchTrailDuration {
		first++
	}
	if first > 0 {
		remaining := copy(p.catchTrail, p.catchTrail[first:])
		p.catchTrail = p.catchTrail[:remaining]
	}
	if hyper || p.session.Replay == nil && p.sim.Dashing() {
		if len(p.catchTrail) == 0 || now-p.catchTrail[len(p.catchTrail)-1].at >= catchTrailInterval {
			if hyper {
				tint = p.catch.hyperAfterImage
			}
			p.catchTrail = append(p.catchTrail, catchTrailSample{now, p.sim.X, tint})
		}
	}
	for _, sample := range p.catchTrail {
		tint := sample.tint
		tint.A *= catchTrailAlpha(now - sample.at)
		draw(sample.x, tint, true)
	}
}

func catchTrailAlpha(age float64) float32 {
	return float32(0.4 * math.Pow(max(0, 1-age/catchTrailDuration), 5))
}
