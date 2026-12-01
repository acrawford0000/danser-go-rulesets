package states

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

func (p *TaikoPlayer) taikoPP(s taiko.Summary) string {
	if p.livePerformance != nil {
		return fmt.Sprintf("%.0f", p.livePerformance.Current())
	}
	count := s.Great + s.OK + s.Miss
	if p.officialPerformance != nil && p.officialPerformance.PP != nil && count >= p.regularObjectCount {
		return fmt.Sprintf("%.0f", *p.officialPerformance.PP)
	}
	if count >= len(p.hudPerformance.Points) {
		return "—"
	}
	return fmt.Sprint(int(math.Round(p.hudPerformance.Points[count])))
}

func (p *TaikoPlayer) taikoScoreAttribute(c skin.LazerComponent, s taiko.Summary) string {
	mods := "NM"
	if len(p.replay.Mods.Official) > 0 {
		names := make([]string, 0, len(p.replay.Mods.Official))
		for _, mod := range p.replay.Mods.Official {
			names = append(names, mod.Acronym)
		}
		mods = strings.Join(names, "")
	}
	return skin.FormatScoreHUD(c, [8]string{
		p.replay.Header.Username, strconv.FormatInt(s.Score, 10), strconv.Itoa(s.MaxCombo),
		fmt.Sprintf("%.2f%%", s.Accuracy()*100), p.replay.Header.Timestamp.Format("2006-01-02"),
		p.taikoPP(s), s.Rank(), mods,
	})
}

func taikoWidgetSize(c skin.LazerComponent, w, h float64) vector.Vector2d {
	if c.Width != nil && *c.Width > 0 {
		w = *c.Width
	}
	if c.Height != nil && *c.Height > 0 {
		h = *c.Height
	}
	scale := c.SizeScale().Scl(taikoHUDUnit)
	return vector.NewVec2d(w*math.Abs(scale.X), h*math.Abs(scale.Y))
}

func (p *TaikoPlayer) loadTaikoHUDImages() {
	p.hudImages = make(map[string]*texture.TextureRegion)
	load := func(c skin.LazerComponent) {
		switch c.Name() {
		case "PlayerAvatar":
			p.hudImages["PlayerAvatar"] = skin.GetSkinSpriteFile("player-avatar.png")
		case "PlayerFlag":
			p.hudImages["PlayerFlag"] = skin.GetSkinSpriteFile("player-flag.png")
		case "PlayerTeamFlag":
			p.hudImages["PlayerTeamFlag"] = skin.GetSkinSpriteFile("player-team-flag.png")
		}
	}
	skin.VisitLazerComponents(p.hudLayout, load)
	skin.VisitLazerComponents(p.playfieldLayout, load)
}

func (p *TaikoPlayer) drawTaikoIdentity(c skin.LazerComponent, screen vector.Vector2d) {
	size := taikoWidgetSize(c, 80, 80)
	if image := p.hudImages[c.Name()]; image != nil {
		p.drawHUDShape(*image, c, screen, size, size.Scl(.5), size, taikoWhite)
		return
	}
	if c.Name() != "PlayerAvatar" {
		return
	}
	p.drawHUDRounded(c, screen, size, 0.25, color.NewRGB(.17, .22, .31))
	if initial, _ := utf8.DecodeRuneInString(p.replay.Header.Username); initial != utf8.RuneError {
		center := c.LocalPoint(screen, size, size.Scl(.5))
		p.centerText(center.X, center.Y, min(size.X, size.Y)*.56, strings.ToUpper(string(initial)), taikoWhite)
	}
}

func (p *TaikoPlayer) drawConfiguredBox(c skin.LazerComponent, screen vector.Vector2d) {
	width, height := 400.0, 80.0
	tint := taikoWhite
	if c.Name() == "BigBlackBox" {
		tint = taikoBlack
	}
	size := taikoWidgetSize(c, width, height)
	tint = taikoSkinColour(c.Settings.AccentColour, tint)
	p.drawHUDRounded(c, screen, size, .25, tint)
}

func (p *TaikoPlayer) drawHUDRounded(c skin.LazerComponent, screen, size vector.Vector2d, round float64, tint color.Color) {
	if c.Settings.CornerRadius != nil {
		round = min(.5, max(0, *c.Settings.CornerRadius))
	}
	radius := min(size.X, size.Y) * round
	center := size.Scl(.5)
	p.drawHUDShape(p.pixel, c, screen, size, center, size.Sub(vector.NewVec2d(2*radius, 0)), tint)
	if radius == 0 {
		return
	}
	for _, x := range []float64{radius / 2, size.X - radius/2} {
		p.drawHUDShape(p.pixel, c, screen, size, vector.NewVec2d(x, center.Y), vector.NewVec2d(radius, size.Y-2*radius), tint)
	}
	diameter := vector.NewVec2d(radius*2, radius*2)
	for _, x := range []float64{radius, size.X - radius} {
		for _, y := range []float64{radius, size.Y - radius} {
			p.drawHUDShape(p.disc, c, screen, size, vector.NewVec2d(x, y), diameter, tint)
		}
	}
}

func (p *TaikoPlayer) drawConfiguredHealth(c skin.LazerComponent, screen vector.Vector2d, units, now, health float64) {
	if bg := p.healthBackground; c.Name() == "LegacyHealthDisplay" && bg != nil && len(p.healthFill) > 0 && p.healthFill[0] != nil {
		scale := c.SizeScale().Scl(units)
		scale = vector.NewVec2d(math.Abs(scale.X), math.Abs(scale.Y))
		size := vector.NewVec2d(float64(bg.Width), float64(bg.Height)).Mult(scale)
		p.drawHUDShape(*bg, c, screen, size, size.Scl(.5), size, taikoWhite)
		frame := 0
		if len(p.healthFill) > 1 && p.healthFrameTime > 0 {
			frame = int(max(0, now)/p.healthFrameTime) % len(p.healthFill)
		}
		if tex := p.healthFill[frame]; tex != nil && health > 0 {
			fill := *tex
			fill.U2 = fill.U1 + (fill.U2-fill.U1)*float32(health)
			fill.Width *= float32(health)
			fillSize := vector.NewVec2d(float64(fill.Width), float64(fill.Height)).Mult(scale)
			position := vector.NewVec2d(4.8, 16).Mult(scale)
			p.drawHUDShape(fill, c, screen, size, position.Add(fillSize.Scl(.5)), fillSize, taikoWhite)
		}
		return
	}
	size := taikoWidgetSize(c, 180, 5)
	p.drawHUDShape(p.pixel, c, screen, size, size.Scl(.5), size, color.NewRGBA(.5, .5, .5, .45))
	fill := vector.NewVec2d(size.X*health, size.Y)
	p.drawHUDShape(p.pixel, c, screen, size, fill.Scl(.5), fill, taikoSkinColour(c.Settings.AccentColour, taikoHUDGreat))
	if c.Name() != "LegacyHealthDisplay" {
		p.drawHUDShape(p.pixel, c, screen, size, size.Scl(.5), vector.NewVec2d(1.5, size.Y+3), taikoWhite)
	}
}

func (p *TaikoPlayer) drawTaikoLeaderboard(c skin.LazerComponent, screen vector.Vector2d, s taiko.Summary) {
	const size = 18 * taikoHUDUnit
	text := fmt.Sprintf("1  %s   %d", p.replay.Header.Username, s.Score)
	p.drawSkinnedText(c, screen, p.font, size, text, taikoWhite)
}

func (p *TaikoPlayer) drawConfiguredJudgements(c skin.LazerComponent, screen vector.Vector2d, units float64, s taiko.Summary) {
	type row struct {
		label string
		value int
		tint  color.Color
	}
	base := []row{{"GREAT", s.Great, taikoHUDGreat}, {"OK", s.OK, taikoHUDOK}, {"MISS", s.Miss, taikoHUDMiss}}
	// lazer's enum is Simple, Normal, All, MissesOnly.
	if c.Settings.Mode == 3 {
		base = base[2:]
	} else if c.Settings.ShowMaxJudgement != nil && !*c.Settings.ShowMaxJudgement {
		base = base[1:]
	}
	if c.Settings.Mode == 1 || c.Settings.Mode == 2 {
		base = append(base, row{"DRUM TICK", s.RollHits, color.NewRGB(.74, .62, .94)})
	}
	if c.Settings.Mode == 2 {
		base = append(base, row{"BONUS", s.StrongBonus + s.SwellsCompleted, color.NewRGB(.84, .73, .98)})
	}
	if c.Name() == "ArgonJudgementCounterDisplay" {
		var rows [5]skin.ArgonJudgement
		for i, row := range base {
			rows[i] = skin.ArgonJudgement{Label: row.label, Count: row.value, Colour: row.tint}
		}
		p.hudAssets.DrawArgonJudgements(p.batch, c, p.font, screen, units, 1, rows[:len(base)])
		return
	}
	scale := c.SizeScale().Scl(units)
	sx, sy := math.Abs(scale.X), math.Abs(scale.Y)
	if sx == 0 || sy == 0 {
		return
	}
	labelSize, valueSize := 8*sy, 16*sy
	showLabel := c.ShowJudgementLabels()
	vertical := c.Settings.FlowDirection == 1
	face := p.hudAssets.Fonts.Typeface("Venera-Bold", "0123456789 GREATOKMISSDRUM TICKBONUS", p.font)
	var numberWidths, widths [5]float64
	var values [5]string
	rowHeight := valueSize
	if vertical && showLabel {
		rowHeight += labelSize
	}
	var bounds vector.Vector2d
	for i, row := range base {
		values[i] = strconv.Itoa(row.value)
		numberWidths[i] = face.GetWidthMonospaced(valueSize, values[i]) * sx / sy
		widths[i] = numberWidths[i]
		if showLabel {
			labelWidth := face.GetWidth(labelSize, row.label) * sx / sy
			if vertical {
				widths[i] = max(widths[i], labelWidth)
			} else {
				widths[i] += 2*sx + labelWidth
			}
		}
		if vertical {
			bounds.X = max(bounds.X, widths[i])
			bounds.Y += rowHeight + 10*sy
		} else {
			bounds.X += widths[i] + 10*sx
			bounds.Y = rowHeight
		}
	}
	if vertical {
		bounds.Y -= 10 * sy
	} else {
		bounds.X -= 10 * sx
	}
	angle := c.Rotation * math.Pi / 180
	previous := p.batch.GetSubScale()
	p.batch.SetSubScale(sx/sy, 1)
	defer p.batch.SetSubScale(previous.X, previous.Y)
	var offset vector.Vector2d
	for i, row := range base {
		value := c.LocalPoint(screen, bounds, offset)
		face.DrawOriginRotationColor(p.batch, value.X, value.Y, vector.TopLeft, valueSize, angle, true, row.tint, values[i])
		if showLabel {
			labelOffset := vector.NewVec2d(numberWidths[i]+2*sx, valueSize-labelSize)
			if vertical {
				labelOffset = vector.NewVec2d(0, valueSize)
			}
			label := c.LocalPoint(screen, bounds, offset.Add(labelOffset))
			face.DrawOriginRotationColor(p.batch, label.X, label.Y, vector.TopLeft, labelSize, angle, false, row.tint, row.label)
		}
		if vertical {
			offset.Y += rowHeight + 10*sy
		} else {
			offset.X += widths[i] + 10*sx
		}
	}
}
