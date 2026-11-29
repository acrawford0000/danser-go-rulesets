package skin

import (
	"math"
	"strconv"
	"strings"

	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

type lazerDecoration struct {
	component LazerComponent
	image     *texture.TextureRegion
	face      *font.Font
}

type LazerDecorations []lazerDecoration

func LoadLazerDecorations(components []LazerComponent, fonts LazerFonts) LazerDecorations {
	var decorations LazerDecorations
	for _, component := range components {
		switch component.Name() {
		case "SkinnableSprite":
			if image := GetSkinSpriteFile(component.Settings.SpriteName); image != nil && image.Width > 0 && image.Height > 0 {
				decorations = append(decorations, lazerDecoration{component: component, image: image})
			}
		case "TextElement":
			if strings.TrimSpace(component.Settings.Text) != "" {
				decorations = append(decorations, lazerDecoration{component: component, face: fonts.Component(component, component.Settings.Text, nil)})
			}
		}
	}
	return decorations
}

// Draw uses the caller's HUD or playfield camera. Units maps one exported
// layout unit to the units of that camera.
func (decorations LazerDecorations) Draw(b *batch.QuadBatch, f *font.Font, parent, offset vector.Vector2d, units, alpha float64) {
	for _, decoration := range decorations {
		c := decoration.component
		c.Position = c.Position.Scl(units).Add(offset)
		opacity := alpha
		if c.Settings.Opacity != nil {
			opacity *= float64(min(1, max(0, *c.Settings.Opacity)))
		}
		tint := color.NewLA(1, float32(opacity))
		if r := decoration.image; r != nil {
			w, h := float64(r.Width), float64(r.Height)
			if c.Width != nil && *c.Width > 0 {
				w = *c.Width
			}
			if c.Height != nil && *c.Height > 0 {
				h = *c.Height
			}
			scale := c.SizeScale()
			w, h = w*units*math.Abs(scale.X), h*units*math.Abs(scale.Y)
			if w <= 0 || h <= 0 {
				continue
			}
			angle := c.Rotation * math.Pi / 180
			size := vector.NewVec2d(w, h)
			centre := c.TopLeft(parent, size).Add(size.Scl(0.5).Rotate(angle))
			b.DrawStObject(centre, vector.Centre, vector.NewVec2d(w/float64(r.Width), h/float64(r.Height)), scale.X < 0, scale.Y < 0, angle, tint, false, *r)
			continue
		}
		if rgb, err := strconv.ParseUint(strings.TrimPrefix(c.Settings.TextColour, "#"), 16, 24); err == nil && len(c.Settings.TextColour) == 7 {
			tint = color.NewI(uint32(rgb))
			tint.A = float32(opacity)
		}
		face := decoration.face
		if face == nil {
			face = f
		}
		c.DrawText(b, face, parent, 40*units, c.Settings.Text, tint)
	}
}

func FindLazerComponent(components []LazerComponent, name string) (LazerComponent, bool) {
	for i := len(components) - 1; i >= 0; i-- {
		if components[i].Name() == name {
			return components[i], true
		}
	}
	return LazerComponent{}, false
}

func (c LazerComponent) DrawText(b *batch.QuadBatch, f *font.Font, parent vector.Vector2d, size float64, text string, tint color.Color) {
	c.drawText(b, f, parent, size, text, tint, false)
}

func (c LazerComponent) DrawFixedText(b *batch.QuadBatch, f *font.Font, parent vector.Vector2d, size float64, text string, tint color.Color) {
	c.drawText(b, f, parent, size, text, tint, true)
}

func (c LazerComponent) drawText(b *batch.QuadBatch, f *font.Font, parent vector.Vector2d, size float64, text string, tint color.Color, fixedWidth bool) {
	scale := c.SizeScale()
	size *= math.Abs(scale.Y)
	if size <= 0 || scale.X == 0 {
		return
	}
	aspect := math.Abs(scale.X / scale.Y)
	width := f.GetWidth(size, text)
	if fixedWidth {
		width = f.GetWidthMonospaced(size, text)
	}
	point := c.TopLeft(parent, vector.NewVec2d(width*aspect, size))
	previous := b.GetSubScale()
	b.SetSubScale(aspect, 1)
	f.DrawOriginRotationColor(b, point.X, point.Y, vector.TopLeft, size, c.Rotation*math.Pi/180, fixedWidth, tint, text)
	b.SetSubScale(previous.X, previous.Y)
}

// DrawHUDValue anchors the complete number-and-label group, including when it
// is rotated. Labels use lazer's smaller text along the value's baseline.
func (c LazerComponent) DrawHUDValue(b *batch.QuadBatch, f *font.Font, parent vector.Vector2d, units, valueSize float64, value, label, secondLine string, tint color.Color) {
	scale := c.SizeScale()
	if scale.X == 0 || scale.Y == 0 {
		return
	}
	units *= math.Abs(scale.Y)
	aspect := math.Abs(scale.X / scale.Y)
	valueSize *= units
	labelSize := 8 * units
	valueWidth := f.GetWidthMonospaced(valueSize, value) * aspect
	labelWidth := max(f.GetWidth(labelSize, label), f.GetWidth(labelSize, secondLine)) * aspect
	gap := 2 * units * aspect
	if labelWidth == 0 {
		gap = 0
	}
	size := vector.NewVec2d(valueWidth+gap+labelWidth, valueSize)
	angle := c.Rotation * math.Pi / 180
	previous := b.GetSubScale()
	b.SetSubScale(aspect, 1)
	defer b.SetSubScale(previous.X, previous.Y)
	text := func(x, y, height float64, text string, fixed bool) {
		point := c.LocalPoint(parent, size, vector.NewVec2d(x, y))
		f.DrawOriginRotationColor(b, point.X, point.Y, vector.TopLeft, height, angle, fixed, tint, text)
	}
	text(0, 0, valueSize, value, true)
	labelY := valueSize - labelSize - 1.5*units
	if secondLine != "" {
		text(valueWidth+gap, labelY, labelSize, secondLine, false)
		labelY -= labelSize
	}
	if label != "" {
		text(valueWidth+gap, labelY, labelSize, label, false)
	}
}
