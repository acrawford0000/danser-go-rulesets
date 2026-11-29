package skin

import (
	"math"

	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/shape"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

// LazerSongProgress returns a negative fraction for the remaining intro and
// a positive fraction for the completed part of the playable chart.
func LazerSongProgress(now, intro, first, last float64) float64 {
	if now < first && intro < first {
		return -min(1, (first-now)/(first-intro))
	}
	if last <= first {
		return 0
	}
	return min(1, max(0, (now-first)/(last-first)))
}

func (c LazerComponent) DrawLegacyProgress(b *batch.QuadBatch, r *shape.Renderer, parent vector.Vector2d, units, progress, alpha float64) {
	const diameter, segments = 33, 64
	scale := c.SizeScale().Scl(units)
	radius := vector.NewVec2d(diameter/2*math.Abs(scale.X), diameter/2*math.Abs(scale.Y))
	bounds := radius.Scl(2)
	point := func(angle, fraction float64) vector.Vector2f {
		return c.LocalPoint(parent, bounds, radius.Add(vector.NewVec2d(math.Sin(angle)*scale.X, -math.Cos(angle)*scale.Y).Scl(fraction*diameter/2))).Copy32()
	}
	center := c.LocalPoint(parent, bounds, radius).Copy32()
	step := 2 * math.Pi / segments
	b.Flush()
	r.SetCamera(b.Projection)
	r.Begin()
	tint := color.NewLA(1, .6*float32(alpha))
	if progress < 0 {
		tint = color.NewRGBA(199.0/255, 1, 47.0/255, .6*float32(alpha))
	}
	r.SetColorM(tint)
	sweep := 2 * math.Pi * math.Abs(progress)
	direction := math.Copysign(1, progress)
	for angle := 0.0; angle < sweep; angle += step {
		r.DrawTriangleV(center, point(angle*direction, .92), point(min(sweep, angle+step)*direction, .92))
	}
	r.SetColorM(color.NewLA(1, float32(alpha)))
	const inside, dot = (diameter - 4.0) / diameter, 4.0 / diameter
	for i := range segments {
		from, to := float64(i)*step, float64(i+1)*step
		r.DrawQuadV(point(from, 1), point(to, 1), point(to, inside), point(from, inside))
		r.DrawTriangleV(center, point(from, dot), point(to, dot))
	}
	r.End()
}
