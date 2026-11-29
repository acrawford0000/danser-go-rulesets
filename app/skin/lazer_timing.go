package skin

import (
	"math"

	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/shape"
	"github.com/wieku/danser-go/framework/math/animation/easing"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

type LazerTimingHit struct{ Time, Offset float64 }

type LazerTiming struct {
	hits                        [50]LazerTimingHit
	count                       int
	start, startAverage, target float64
}

func (t *LazerTiming) Add(now, offset float64) {
	t.hits[t.count%len(t.hits)] = LazerTimingHit{now, offset}
	t.count++
	t.startAverage = t.average(now)
	t.target = .9*t.target + .1*offset
	t.start = now
}

func (t *LazerTiming) average(now float64) float64 {
	x := easing.OutQuint(min(1, max(0, (now-t.start)/800)))
	return t.startAverage + (t.target-t.startAverage)*x
}

func (a LazerHUDAssets) DrawTimingMeter(b *batch.QuadBatch, r *shape.Renderer, c LazerComponent, parent vector.Vector2d, fallback *font.Font,
	units, now, alpha float64, timing *LazerTiming, windows []float64) {
	scale := c.SizeScale().Scl(units)
	x, y := math.Abs(scale.X), math.Abs(scale.Y)
	if x == 0 || y == 0 || len(windows) < 2 || len(windows) > 3 {
		return
	}
	size := vector.NewVec2d(14*x, 200*y)
	cx, cy := size.X/2, size.Y/2
	last := max(1, windows[len(windows)-1])
	palette := [...]color.Color{color.NewRGB(.41, .81, 1), color.NewRGB(.58, .77, .10), color.NewRGB(.9, .67, .18)}
	point := func(px, py float64) vector.Vector2f {
		return c.LocalPoint(parent, size, vector.NewVec2d(px, py)).Copy32()
	}
	rect := func(px, py, w, h float64, tint color.Color) {
		if w > 0 && h > 0 {
			tint.A *= float32(alpha)
			r.SetColorM(tint)
			r.DrawQuadV(point(px-w/2, py-h/2), point(px+w/2, py-h/2), point(px+w/2, py+h/2), point(px-w/2, py+h/2))
		}
	}
	b.Flush()
	r.SetCamera(b.Projection)
	r.Begin()
	if c.Settings.ColourBarVisibility == nil || *c.Settings.ColourBarVisibility {
		for i := len(windows) - 1; i >= 0; i-- {
			rect(cx, cy, 2*x, size.Y*windows[i]/last, palette[i])
		}
	}
	marker := 1
	if c.Settings.CentreMarkerStyle != nil {
		marker = *c.Settings.CentreMarkerStyle
	}
	if marker == 1 {
		drawHUDCapsule(r, c, parent, size, vector.NewVec2d(cx-4*x, cy-4*y), vector.NewVec2d(8*x, 8*y), color.NewLA(1, float32(.7*alpha)))
		drawHUDCapsule(r, c, parent, size, vector.NewVec2d(cx-2.5*x, cy-2.5*y), vector.NewVec2d(5*x, 5*y), color.NewRGBA(.22, .59, .78, float32(alpha)))
	} else if marker == 2 {
		rect(cx, cy, 14*x, 1.5*y, color.NewL(1))
	}
	thickness := 4.0
	if c.Settings.JudgementLineThickness != nil {
		thickness = min(8, max(1, *c.Settings.JudgementLineThickness))
	}
	for index := max(0, timing.count-len(timing.hits)); index < timing.count; index++ {
		hit := timing.hits[index%len(timing.hits)]
		age := now - hit.Time
		if age < 0 || age >= 5100 {
			continue
		}
		in, out := easing.OutQuint(min(1, age/100)), max(0, age-100)/5000
		colour := palette[len(windows)-1]
		for i, limit := range windows {
			if math.Abs(hit.Offset) <= limit {
				colour = palette[i]
				break
			}
		}
		colour.A = float32(.6 * in * (1 - out))
		rect(cx, cy+cy*min(1, max(-1, hit.Offset/last)), 14*x*in*(1-easing.InQuint(out)), thickness*y, colour)
	}
	if c.Settings.ShowMovingAverage == nil || *c.Settings.ShowMovingAverage {
		py := cy + cy*min(1, max(-1, timing.average(now)/last))
		r.SetColorM(color.NewLA(1, float32(alpha)))
		r.DrawLineV(point(-6*x, py-4*y), point(-2*x, py), float32(1.7*x))
		r.DrawLineV(point(-2*x, py), point(-6*x, py+4*y), float32(1.7*x))
	}
	r.End()
	label := 1
	if c.Settings.LabelStyle != nil {
		label = *c.Settings.LabelStyle
	}
	if label == 1 || label == 2 {
		face := a.Fonts.Typeface("Torus-Regular", "EarlyLate", fallback)
		for i, name := range [...]string{"Early", "Late"} {
			py := [...]float64{-14 * y, size.Y + 14*y}[i]
			pt := c.LocalPoint(parent, size, vector.NewVec2d(cx, py))
			if label == 2 || !a.DrawTimingIcon(b, i, pt, 14*x, alpha) {
				face.DrawOriginRotationColor(b, pt.X, pt.Y, vector.Centre, 10*x, 0, false, color.NewLA(1, float32(alpha)), name)
			}
		}
	}
}
