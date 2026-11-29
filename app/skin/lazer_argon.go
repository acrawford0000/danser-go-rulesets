package skin

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/shape"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

func (c LazerComponent) HUDSize(parent vector.Vector2d, units, defaultWidth, defaultHeight float64) vector.Vector2d {
	w, h := defaultWidth, defaultHeight
	if c.Width != nil {
		w = *c.Width
		if c.Settings.UseRelativeSize {
			w *= parent.X / units
		}
	}
	if c.Height != nil {
		h = *c.Height
	}
	scale := c.SizeScale().Scl(units)
	return vector.NewVec2d(max(0, w)*math.Abs(scale.X), max(0, h)*math.Abs(scale.Y))
}

// DrawArgonCounter draws the number sprites and the independently skinnable
// wireframe layer. A font is used when the local Argon sprites are unavailable.
func (a LazerHUDAssets) DrawArgonCounter(b *batch.QuadBatch, c LazerComponent, fallback *font.Font, parent vector.Vector2d, units float64, value, wire, label string, alpha, pulse float64, digits, labelColour color.Color) {
	if c.Settings.ShowLabel != nil && !*c.Settings.ShowLabel {
		label = ""
	}
	if a.argonDigits['5'] == nil {
		digits.A *= float32(alpha)
		c.DrawHUDValue(b, fallback, parent, units, 27, value, label, "", digits)
		return
	}
	scale := c.SizeScale().Scl(units)
	scale = vector.NewVec2d(math.Abs(scale.X), math.Abs(scale.Y))
	if scale.X == 0 || scale.Y == 0 {
		return
	}
	const labelHeight = 12.0
	angle := c.Rotation * math.Pi / 180
	labelFace := a.Fonts.Typeface("Torus-Bold", label, fallback)
	visibleLabelHeight := 0.0
	if label != "" {
		visibleLabelHeight = labelHeight * scale.Y
	}
	width := func(text string, factor float64) float64 {
		var sum float64
		for _, ch := range text {
			if tex := a.argonDigits[ch]; tex != nil {
				sum += (float64(tex.Width)*.125 - 2) * scale.X * factor
			}
		}
		return max(0, sum+2*scale.X*factor)
	}
	left, decimal := value, ""
	leftWire, decimalWire := wire, ""
	if whole, fraction, ok := strings.Cut(value, "."); ok && strings.HasSuffix(fraction, "%") {
		left, decimal = whole, "."+strings.TrimSuffix(fraction, "%")
		leftWire, decimalWire = "###", ".##"
	}
	leftWidth := max(width(left, 1), width(leftWire, 1))
	decimalWidth := 0.0
	if decimal != "" {
		decimalWidth = max(width(decimal, .5), width(decimalWire, .5)) + width("%", 1)
	}
	numberWidth := leftWidth + decimalWidth
	height := float64(a.argonDigits['5'].Height) * .125 * scale.Y
	bounds := vector.NewVec2d(max(numberWidth, labelFace.GetWidth(12*scale.Y, label)*scale.X/scale.Y), height+visibleLabelHeight)
	wireOpacity := .25
	if c.Settings.WireframeOpacity != nil {
		wireOpacity = min(1, max(0, *c.Settings.WireframeOpacity))
	}
	wireTint := digits
	digits.A *= float32(alpha)
	wireTint.A *= float32(alpha * wireOpacity)
	labelColour.A *= float32(alpha)
	if label != "" {
		pt := c.LocalPoint(parent, bounds, vector.NewVec2d(2.5*scale.X, 0))
		before := b.GetSubScale()
		b.SetSubScale(scale.X/scale.Y, 1)
		labelFace.DrawOriginRotationColor(b, pt.X, pt.Y, vector.TopLeft, 12*scale.Y, angle, false, labelColour, label)
		b.SetSubScale(before.X, before.Y)
	}
	center := vector.NewVec2d(numberWidth*.5, visibleLabelHeight+height*.5)
	drawRun := func(text string, x, y, factor float64, tint color.Color) {
		for _, ch := range text {
			if tex := a.argonDigits[ch]; tex != nil {
				dim := vector.NewVec2d(float64(tex.Width), float64(tex.Height)).Mult(scale).Scl(.125 * factor)
				at := vector.NewVec2d(x, y).Sub(center).Scl(pulse).Add(center)
				pt := c.LocalPoint(parent, bounds, at)
				b.DrawStObject(pt, vector.TopLeft, scale.Scl(.125*factor*pulse), false, false, angle, tint, false, *tex)
				x += dim.X - 2*scale.X*factor
			}
		}
	}
	y := visibleLabelHeight
	if wireOpacity > 0 {
		drawRun(leftWire, leftWidth-width(leftWire, 1), y, 1, wireTint)
	}
	drawRun(left, leftWidth-width(left, 1), y, 1, digits)
	if decimal != "" {
		if wireOpacity > 0 {
			drawRun(decimalWire, leftWidth, y+height*.43, .5, wireTint)
			drawRun("#", numberWidth-width("%", 1), y, 1, wireTint)
		}
		drawRun(decimal, leftWidth, y+height*.43, .5, digits)
		drawRun("%", numberWidth-width("%", 1), y, 1, digits)
	}
}

func drawHUDCapsule(r *shape.Renderer, c LazerComponent, parent, bounds, offset, size vector.Vector2d, tint color.Color) {
	if size.X <= 0 || size.Y <= 0 || tint.A <= .001 {
		return
	}
	point := func(x, y float64) vector.Vector2f {
		return c.LocalPoint(parent, bounds, offset.AddS(x, y)).Copy32()
	}
	r.SetColorM(tint)
	radius := min(size.X, size.Y) / 2
	r.DrawQuadV(point(radius, 0), point(size.X-radius, 0), point(size.X-radius, size.Y), point(radius, size.Y))
	for _, cap := range [...]float64{radius, size.X - radius} {
		start := math.Pi / 2
		if cap == size.X-radius && size.X > 2*radius {
			start = -math.Pi / 2
		}
		if size.X == 2*radius {
			start = 0
		}
		center := point(cap, size.Y/2)
		sweep := math.Pi
		if size.X == 2*radius {
			sweep = 2 * math.Pi
		}
		for i := range 12 {
			a, b := start+float64(i)*sweep/12, start+float64(i+1)*sweep/12
			r.DrawTriangleV(center, point(cap+radius*math.Cos(a), size.Y/2+(size.Y/2)*math.Sin(a)),
				point(cap+radius*math.Cos(b), size.Y/2+(size.Y/2)*math.Sin(b)))
		}
		if sweep > math.Pi {
			break
		}
	}
}

func (c LazerComponent) DrawArgonHealth(b *batch.QuadBatch, r *shape.Renderer, parent vector.Vector2d, units, hp, damage, alpha float64) {
	height := 20.0
	if c.Settings.BarHeight != nil {
		height = min(64, max(0, *c.Settings.BarHeight))
	}
	size := c.HUDSize(parent, units, parent.X/units*.98, max(4, height))
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	b.Flush()
	r.SetCamera(b.Projection)
	r.Begin()
	drawHUDCapsule(r, c, parent, size, vector.Vector2d{}, size, color.NewRGBA(.09, .17, .24, float32(alpha*.9)))
	fill := size.X * min(1, max(0, hp))
	for i := 3; i >= 0; i-- {
		pad := float64(i) * units * 2
		glow := color.NewRGBA(.34, .78, 1, float32(alpha*.16))
		if damage > 0 {
			glow = glow.Mix(color.NewRGBA(1, .23, .36, float32(alpha*.36)), float32(damage))
		}
		drawHUDCapsule(r, c, parent, size, vector.NewVec2d(-pad, -pad), vector.NewVec2d(fill+2*pad, size.Y+2*pad), glow)
	}
	inner := size.Y * .32
	drawHUDCapsule(r, c, parent, size, vector.NewVec2d(0, (size.Y-inner)/2), vector.NewVec2d(fill, inner), color.NewLA(1, float32(alpha)))
	r.End()
}

func (c LazerComponent) DrawArgonWedge(b *batch.QuadBatch, r *shape.Renderer, parent vector.Vector2d, units, alpha float64, tint color.Color) {
	size := c.HUDSize(parent, units, 400, 100)
	shear := .8
	if c.Settings.InvertShear {
		shear = -.8
	}
	point := func(x, y float64) vector.Vector2f {
		return c.LocalPoint(parent, size, vector.NewVec2d(x+shear*(y-size.Y*.5), y)).Copy32()
	}
	b.Flush()
	r.SetCamera(b.Projection)
	r.Begin()
	for i := range 24 {
		start, stop := float64(i)/24, float64(i+1)/24
		band := tint
		band.A *= float32(alpha * .25 * (start + stop) / 2)
		r.SetColorM(band)
		r.DrawQuadV(point(0, start*size.Y), point(size.X, start*size.Y), point(size.X, stop*size.Y), point(0, stop*size.Y))
	}
	r.End()
}

func (a LazerHUDAssets) DrawArgonProgress(b *batch.QuadBatch, r *shape.Renderer, c LazerComponent, fallback *font.Font, parent vector.Vector2d, units, progress, elapsed, total, alpha float64, tint color.Color, density *[200]float64) {
	bar := c.HUDSize(parent, units, 300, 10)
	if bar.X <= 0 || bar.Y <= 0 {
		return
	}
	showTime := c.Settings.ShowTime == nil || *c.Settings.ShowTime
	timeHeight := 0.0
	if showTime {
		timeHeight = 22 * units * math.Abs(c.SizeScale().Y)
	}
	bounds := bar.AddS(0, timeHeight)
	offset := vector.NewVec2d(0, timeHeight)
	b.Flush()
	r.SetCamera(b.Projection)
	r.Begin()
	drawHUDCapsule(r, c, parent, bounds, offset, bar, color.NewRGBA(.15, .2, .26, float32(alpha*.8)))
	fill := bar
	fill.X *= min(1, max(0, progress))
	tint.A *= float32(alpha)
	drawHUDCapsule(r, c, parent, bounds, offset, fill, tint)
	if c.Settings.ShowGraph == nil || *c.Settings.ShowGraph {
		step := bar.X / float64(len(density))
		for i, value := range density {
			if value <= 0 {
				continue
			}
			x, top := float64(i)*step, bounds.Y-bar.Y*value
			r.SetColorM(color.NewLA(1, float32(.25*alpha)))
			p := func(x, y float64) vector.Vector2f {
				return c.LocalPoint(parent, bounds, vector.NewVec2d(x, y)).Copy32()
			}
			r.DrawQuadV(p(x, top), p(x+step, top), p(x+step, bounds.Y), p(x, bounds.Y))
		}
	}
	r.End()
	if showTime {
		stamp := func(ms float64) string {
			secs := int(max(0, ms) / 1000)
			return fmt.Sprintf("%d:%02d", secs/60, secs%60)
		}
		for i, label := range [...]string{stamp(elapsed), stamp(total)} {
			face := a.Fonts.Typeface("Torus-Bold", label, fallback)
			x := float64(i) * bar.X
			pt := c.LocalPoint(parent, bounds, vector.NewVec2d(x, 0))
			face.DrawOriginRotationColor(b, pt.X, pt.Y, vector.NewVec2d(float64(2*i-1), -1), timeHeight*18/22,
				c.Rotation*math.Pi/180, false, color.NewLA(1, float32(alpha)), label)
		}
	}
}

type ArgonJudgement struct {
	Label  string
	Count  int
	Colour color.Color
}

func (a LazerHUDAssets) DrawArgonJudgements(b *batch.QuadBatch, c LazerComponent, fallback *font.Font, parent vector.Vector2d, units, alpha float64, rows []ArgonJudgement) {
	if len(rows) == 0 {
		return
	}
	scale := c.SizeScale().Scl(units)
	x, y := math.Abs(scale.X), math.Abs(scale.Y)
	vertical := c.Settings.FlowDirection == 1
	const cellWidth, cellHeight = 103, 50
	bounds := vector.NewVec2d(cellWidth*x*float64(len(rows)), cellHeight*y)
	if vertical {
		bounds = vector.NewVec2d(cellWidth*x, cellHeight*y*float64(len(rows)))
	}
	show := c.ShowJudgementLabels()
	for i, row := range rows {
		cell := vector.NewVec2d(float64(i)*cellWidth*x, 0)
		if vertical {
			cell = vector.NewVec2d(0, float64(i)*cellHeight*y)
		}
		widget := c
		widget.Anchor, widget.Origin = 9, 9
		widget.Position = c.LocalPoint(parent, bounds, cell)
		widget.Settings.ShowLabel = &show
		tint := color.NewL(1)
		if !show {
			tint = row.Colour
		}
		value := strconv.Itoa(row.Count)
		a.DrawArgonCounter(b, widget, fallback, parent, units, value, strings.Repeat("#", max(3, len(value))), row.Label, alpha, 1, tint, row.Colour)
	}
}

type ArgonKey struct {
	Name      string
	Count     int
	Intensity float64
}

func (a LazerHUDAssets) DrawArgonKeys(b *batch.QuadBatch, r *shape.Renderer, c LazerComponent, fallback *font.Font, parent vector.Vector2d, units, alpha float64, keys []ArgonKey) {
	scale := c.SizeScale().Scl(units)
	x, y := math.Abs(scale.X), math.Abs(scale.Y)
	bounds := vector.NewVec2d(46*x*float64(len(keys)), 45*y)
	b.Flush()
	r.SetCamera(b.Projection)
	r.Begin()
	for i, key := range keys {
		intensity := min(1, max(0, key.Intensity))
		drawHUDCapsule(r, c, parent, bounds, vector.NewVec2d(float64(i)*46*x, 4*y*intensity), vector.NewVec2d(42*x, 4.5*y), color.NewLA(1, float32(alpha*(.5+.5*intensity))))
	}
	r.End()
	for i, key := range keys {
		for j, message := range [...]string{key.Name, strconv.Itoa(max(0, key.Count))} {
			pt := c.LocalPoint(parent, bounds, vector.NewVec2d(float64(i)*46*x+21*x, (15+16*float64(j))*y))
			tint := color.NewLA(1, float32(alpha))
			if j == 0 {
				tint = color.NewRGBA(.64, .9, 1, float32(alpha)).Mix(tint, float32(min(1, max(0, key.Intensity))))
			}
			face := a.Fonts.Typeface("Torus-Bold", message, fallback)
			face.DrawOriginRotationColor(b, pt.X, pt.Y, vector.Centre, (15+6*float64(j))*y, 0, false, tint, message)
		}
	}
}

func (a LazerHUDAssets) DrawTimingIcon(b *batch.QuadBatch, i int, point vector.Vector2d, size, alpha float64) bool {
	region := a.TimingIcons[i]
	if region == nil {
		return false
	}
	scale := size / float64(max(region.Width, region.Height))
	b.DrawStObject(point, vector.Centre, vector.NewVec2d(scale, scale), false, false, 0, color.NewLA(1, float32(alpha)), false, *region)
	return true
}
