package skin

import (
	"log"
	"math"

	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/shape"
	"github.com/wieku/danser-go/framework/math/animation/easing"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

type LazerRank struct {
	current, previous string
	changed           float64
}

func (r *LazerRank) Update(now float64, rank string, complete bool, assets LazerHUDAssets, audible bool) {
	if rank == "" || rank == "None" {
		return
	}
	if r.current == "" || now < r.changed {
		*r = LazerRank{current: rank, changed: now}
		return
	}
	if rank == r.current || (!complete && rank != "F" && now-r.changed < 1500) {
		return
	}
	r.previous, r.current, r.changed = r.current, rank, now
	if audible && rank != "F" {
		index := 0
		if rankOrder(rank) > rankOrder(r.previous) {
			index = 1
		}
		if sample := assets.RankSounds[index]; sample != nil {
			if channel := sample.Play(); channel.IsMixed() {
				log.Printf("HUD rank sample: %s to %s (rank-%s, %.1f ms)", r.previous, rank, [...]string{"down", "up"}[index], now)
			}
		}
	}
}

func rankOrder(rank string) int {
	switch rank {
	case "SS", "SSH", "X", "XH":
		return 6
	case "S", "SH":
		return 5
	case "A":
		return 4
	case "B":
		return 3
	case "C":
		return 2
	case "D":
		return 1
	}
	return 0
}

func (r LazerRank) Draw(b *batch.QuadBatch, shapes *shape.Renderer, c LazerComponent, parent vector.Vector2d, units, now, alpha float64, assets LazerHUDAssets, fallback *font.Font) {
	if r.current == "" {
		return
	}
	if c.Name() == "LegacyRankDisplay" {
		name := r.current
		if name == "SS" {
			name = "X"
		}
		if name == "SSH" {
			name = "XH"
		}
		if region := GetTexture("ranking-" + name + "-small"); region != nil {
			scale := c.SizeScale().Scl(units)
			size := vector.NewVec2d(float64(region.Width)*math.Abs(scale.X), float64(region.Height)*math.Abs(scale.Y))
			center := c.LocalPoint(parent, size, size.Scl(.5))
			rotation := c.Rotation * math.Pi / 180
			b.DrawStObject(center, vector.Centre, scale, false, false, rotation, color.NewLA(1, float32(alpha)), false, *region)
			if age := now - r.changed; r.previous != "" && age < 500 {
				progress := easing.OutQuad(max(0, age/500))
				b.DrawStObject(center, vector.Centre, scale.Scl(1+.625*progress), false, false, rotation, color.NewLA(1, float32(alpha*(1-progress))), true, *region)
			}
			return
		}
	}
	size := c.HUDSize(parent, units, 70, 35)
	center := c.LocalPoint(parent, size, size.Scl(.5))
	age := now - r.changed
	newAlpha := alpha
	if r.previous != "" && age < 600 {
		progress := easing.OutQuad(max(0, age/600))
		r.drawBadge(b, shapes, c, center, size.Scl(1+.8*progress), r.previous, alpha*(1-progress), assets, fallback)
		newAlpha *= progress
	}
	r.drawBadge(b, shapes, c, center, size, r.current, newAlpha, assets, fallback)
}

func (r LazerRank) drawBadge(b *batch.QuadBatch, shapes *shape.Renderer, c LazerComponent, center, size vector.Vector2d, rank string, alpha float64, assets LazerHUDAssets, fallback *font.Font) {
	if alpha <= .001 {
		return
	}
	backgrounds := [...]uint32{0x3f3f3f, 0xff5a5a, 0xff8e5d, 0xe3b130, 0x88da20, 0x02b5c3, 0xde31ae}
	foregrounds := [...]uint32{0xcc3333, 0x512525, 0x473625, 0x553a2b, 0x275227, 0xffd76e, 0xffd76e}
	weight := rankOrder(rank)
	bg, fg := color.NewI(backgrounds[weight]), color.NewI(foregrounds[weight])
	bg.A, fg.A = float32(alpha), float32(alpha)
	badge := LazerComponent{Position: center, Origin: 18, Rotation: c.Rotation}
	b.Flush()
	shapes.SetCamera(b.Projection)
	shapes.Begin()
	drawHUDCapsule(shapes, badge, vector.Vector2d{}, size, vector.Vector2d{}, size, bg)
	shapes.End()
	if weight == 6 {
		rank = "SS"
	} else if weight == 5 {
		rank = "S"
	}
	face := assets.Fonts.Typeface("Venera-Bold", rank, fallback)
	face.DrawOriginRotationColor(b, center.X, center.Y, vector.Centre, size.Y*25/32, c.Rotation*math.Pi/180, false, fg, rank)
}
