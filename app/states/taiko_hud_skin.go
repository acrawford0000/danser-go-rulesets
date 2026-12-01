package states

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/animation/easing"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

const taikoHUDUnit = 720.0 / 768.0

var (
	taikoHUDGreat = color.NewRGB(0.41, 0.81, 1)
	taikoHUDOK    = color.NewRGB(0.58, 0.77, 0.10)
	taikoHUDMiss  = color.NewRGB(0.96, 0.10, 0.16)
)

func (p *TaikoPlayer) drawConfiguredTaikoHUD(tree skin.LazerHUD, screen vector.Vector2d, now, units float64) {
	s := p.sim.Summary()
	meta := p.replay.Map.Metadata
	bpm := 60000 / meta.Timings.GetOriginalPointAt(now).GetBaseBeatLength()
	progress := skin.LazerSongProgress(now, 0, p.replay.Map.Notes[0].StartTime, p.lastObjectEnd)
	a := &p.hudAnimation
	tree.Draw(p.batch, p.font, screen, units, 1, func(c skin.LazerComponent, screen vector.Vector2d) {
		switch c.Name() {
		case "ArgonScoreCounter", "ArgonAccuracyCounter", "ArgonComboCounter", "ArgonPerformancePointsCounter", "ArgonUnstableRateCounter":
			p.drawTaikoArgonCounter(c, screen, units, now, s)
		case "LegacyScoreCounter", "DefaultScoreCounter":
			text := fmt.Sprintf("%06d", int64(math.Round(a.score.value(now, easing.OutQuad))))
			face, size := p.hudAssets.Fonts.Typeface("Venera-Bold", text, p.font), 40.0
			if c.Name() == "LegacyScoreCounter" {
				face, size = p.scoreFont, p.scoreFont.GetSize()
				c.Position.X -= 10 * units
			}
			c.DrawFixedText(p.batch, face, screen, size*units, text, taikoWhite)
		case "LegacyAccuracyCounter", "DefaultAccuracyCounter":
			mode := min(2, max(0, c.Settings.AccuracyDisplay))
			text := fmt.Sprintf("%.2f%%", a.accuracy[mode].value(now, easing.OutQuad)*100)
			face, size := p.hudAssets.Fonts.Typeface("Venera-Bold", text, p.font), 20.0
			if c.Name() == "LegacyAccuracyCounter" {
				face, size = p.scoreFont, p.scoreFont.GetSize()
				c.Position = c.Position.AddS(-17*units, 9*units)
			}
			c.DrawFixedText(p.batch, face, screen, size*units, text, taikoWhite)
		case "LegacyDefaultComboCounter", "LegacyComboCounter":
			p.drawLegacyCombo(c, screen, units, now)
		case "DefaultComboCounter":
			value := fmt.Sprintf("%dx", s.Combo)
			c.DrawFixedText(p.batch, p.hudAssets.Fonts.Typeface("Venera-Bold", value, p.font), screen, 40*units, value, taikoWhite)
		case "LongestComboCounter":
			p.drawTaikoValueUnit(c, screen, units, 20, fmt.Sprintf("%dx", s.MaxCombo), "LONGEST", "COMBO", color.NewRGB(1, .85, .37))
		case "LegacyRankDisplay", "DefaultRankDisplay":
			p.hudRank.Draw(p.batch, p.hudShapes, c, screen, units, now, 1, p.hudAssets, p.font)
		case "PlayerName":
			text := p.replay.Header.Username
			p.drawSkinnedText(c, screen, p.hudAssets.Fonts.Component(c, text, p.font), 40*units, text, taikoSkinColour(c.Settings.TextColour, taikoWhite))
		case "BeatmapAttributeText":
			if text := c.Settings.Text; text != "" {
				p.drawSkinnedText(c, screen, p.hudAssets.Fonts.Component(c, text, p.font), 40*units, text, taikoSkinColour(c.Settings.TextColour, taikoWhite))
			}
		case "BPMCounter":
			p.drawTaikoValueUnit(c, screen, units, 16, fmt.Sprintf("%.0f", bpm), "BPM", "", taikoHUDGreat)
		case "ClicksPerSecondCounter":
			p.drawTaikoValueUnit(c, screen, units, 16, strconv.Itoa(p.clicksPerSecond(now)), "CLICKS", "/SEC", taikoHUDGreat)
		case "TrianglesPerformancePointsCounter", "LegacyPerformancePointsCounter", "PerformancePointsCounter":
			value := p.taikoPP(s)
			if len(p.hudPerformance.Points) > 0 {
				value = fmt.Sprintf("%.0f", a.pp.value(now, easing.OutQuad))
			}
			label := ""
			if c.Settings.ShowLabel == nil || *c.Settings.ShowLabel {
				label = "PP"
			}
			p.drawTaikoValueUnit(c, screen, units, 16, value, label, "", taikoHUDGreat)
		case "TrianglesUnstableRateCounter", "UnstableRateCounter":
			p.drawTaikoValueUnit(c, screen, units, 16, fmt.Sprintf("%.0f", s.UnstableRate), "UR", "", taikoHUDGreat)
		case "ArgonKeyCounterDisplay":
			var keys [4]skin.ArgonKey
			for slot, i := range taikoKeyDisplayOrder {
				keys[slot] = skin.ArgonKey{Name: [...]string{"D", "D", "K", "K"}[i], Count: p.pressCounts[i], Intensity: (1 - a.keys[i].value(now, easing.OutQuad)) * 5}
			}
			if math.Abs(math.Sin(c.Rotation*math.Pi/180)) > .7 && math.Cos(c.Rotation*math.Pi/180) < 0 {
				keys[0], keys[1], keys[2], keys[3] = keys[3], keys[2], keys[1], keys[0]
			}
			p.hudAssets.DrawArgonKeys(p.batch, p.hudShapes, c, p.font, screen, units, 1, keys[:])
		case "LegacyKeyCounterDisplay", "DefaultKeyCounterDisplay":
			p.drawConfiguredKeys(c, screen, now)
		case "ColourHitErrorMeter":
			p.drawColourHitError(c, screen)
		case "BarHitErrorMeter", "LegacyBarHitErrorMeter":
			great, ok := p.sim.HitWindows()
			p.hudAssets.DrawTimingMeter(p.batch, p.hudShapes, c, screen, p.font, units, now, 1, &a.timing, []float64{great, ok})
		case "LegacySongProgress":
			c.DrawLegacyProgress(p.batch, p.hudShapes, screen, units, progress, 1)
		case "ArgonSongProgress":
			first := p.replay.Map.Notes[0].StartTime
			p.hudAssets.DrawArgonProgress(p.batch, p.hudShapes, c, p.font, screen, units, progress,
				min(now, p.lastObjectEnd)-first, p.lastObjectEnd-first, 1, taikoSkinColour(c.Settings.AccentColour, taikoWhite), &p.hudDensity)
		case "DefaultSongProgress":
			p.drawConfiguredProgress(c, screen, max(0, progress), now)
		case "ArgonJudgementCounterDisplay", "JudgementCounterDisplay":
			p.drawConfiguredJudgements(c, screen, units, s)
		case "ArgonHealthDisplay":
			damage := 1 - easing.OutQuad(min(1, max(0, (now-a.damageAt)/1000)))
			c.DrawArgonHealth(p.batch, p.hudShapes, screen, units, a.argonHealth.value(now, easing.OutQuint), damage, 1)
		case "LegacyHealthDisplay", "DefaultHealthDisplay", "HealthDisplay":
			p.drawConfiguredHealth(c, screen, units, now, a.health.value(now, easing.OutQuint))
		case "ScoreAttributeText":
			text := p.taikoScoreAttribute(c, s)
			p.drawSkinnedText(c, screen, p.hudAssets.Fonts.Component(c, text, p.font), 40*units, text, taikoSkinColour(c.Settings.TextColour, taikoWhite))
		case "ArgonWedgePiece":
			c.DrawArgonWedge(p.batch, p.hudShapes, screen, units, 1, taikoSkinColour(c.Settings.AccentColour, taikoHUDGreat))
		case "BoxElement", "BigBlackBox":
			p.drawConfiguredBox(c, screen)
		case "PlayerAvatar", "PlayerFlag", "PlayerTeamFlag":
			p.drawTaikoIdentity(c, screen)
		case "DrawableGameplayLeaderboard":
			p.drawTaikoLeaderboard(c, screen, s)
		case "SpectatorList", "SkinnableModDisplay", "ModDisplay":
			// A local No Mod replay has no viewers or active mods.
		}
	})
}

func (p *TaikoPlayer) drawTaikoArgonCounter(c skin.LazerComponent, screen vector.Vector2d, units, now float64, s taiko.Summary) {
	a := &p.hudAnimation
	value, wire, label := "", "", ""
	alpha, pulse := 1.0, 1.0
	tint := taikoWhite
	switch c.Name() {
	case "ArgonScoreCounter":
		value, label = fmt.Sprintf("%.0f", a.argonScore.value(now, easing.OutQuad)), "SCORE"
		wire = strings.Repeat("#", max(6, len(value)))
	case "ArgonAccuracyCounter":
		mode := min(2, max(0, c.Settings.AccuracyDisplay))
		value, label = fmt.Sprintf("%.2f%%", a.argonAccuracy[mode].value(now, easing.OutQuad)*100), "ACCURACY"
	case "ArgonComboCounter":
		value, label = fmt.Sprintf("%.0fx", a.argonCombo.value(now, easing.OutQuad)), "COMBO"
		pulse += .13 * (1 - easing.OutQuint(min(1, max(0, (now-a.comboPop)/500))))
		miss := 1 - easing.OutQuint(min(1, max(0, (now-a.comboBreak)/2000)))
		pulse -= .2 * miss
		tint = tint.Mix(color.NewRGB(1, .22, .26), float32(miss))
	case "ArgonPerformancePointsCounter":
		value, label = p.taikoPP(s), "PP"
		if len(p.hudPerformance.Points) > 0 {
			value = fmt.Sprintf("%.0f", a.argonPP.value(now, easing.OutQuad))
		} else if p.livePerformance == nil {
			value, alpha = "0", .3
		}
	case "ArgonUnstableRateCounter":
		value, label = fmt.Sprintf("%.0f", a.argonUR.value(now, easing.OutQuad)), "UR"
		if s.Great+s.OK < 2 {
			alpha = .3
		}
	}
	if wire == "" {
		wire = strings.Repeat("#", len(value))
	}
	p.hudAssets.DrawArgonCounter(p.batch, c, p.font, screen, units, value, wire, label, alpha, pulse, tint, taikoHUDGreat)
}

func (p *TaikoPlayer) drawTaikoValueUnit(c skin.LazerComponent, screen vector.Vector2d, units, size float64, value, label, secondLine string, tint color.Color) {
	face := p.hudAssets.Fonts.Typeface("Venera-Bold", value+label+secondLine, p.font)
	c.DrawHUDValue(p.batch, face, screen, units, size, value, label, secondLine, tint)
}

func (p *TaikoPlayer) drawLegacyCombo(c skin.LazerComponent, screen vector.Vector2d, units, now float64) {
	a := &p.hudAnimation
	shown := int(math.Round(a.combo.value(now, easing.OutQuad)))
	if shown == 0 {
		return
	}
	base := c.SizeScale()
	size := p.comboFont.GetSize() * units
	age := now - a.comboPop
	if age >= 0 && age < 300 {
		scale := base.Scl(1 + .56*(1-age/300))
		pop := c
		pop.Scale = &scale
		p.drawSkinnedText(pop, screen, p.comboFont, size, fmt.Sprintf("%dx", int(a.combo.target)), color.NewLA(1, .6*float32(1-age/300)))
	}
	if age >= 0 && age < 100 {
		scale := base.Scl(1 + .1*(1-math.Abs(age-50)/50))
		c.Scale = &scale
	}
	p.drawSkinnedText(c, screen, p.comboFont, size, fmt.Sprintf("%dx", shown), taikoWhite)
}

func taikoSkinColour(value string, fallback color.Color) color.Color {
	if len(value) == 9 && value[0] == '#' {
		if rgba, err := strconv.ParseUint(value[1:], 16, 32); err == nil {
			return color.NewIA(uint32(rgba))
		}
	} else if len(value) == 7 && value[0] == '#' {
		if rgb, err := strconv.ParseUint(value[1:], 16, 24); err == nil {
			return color.NewI(uint32(rgb))
		}
	}
	return fallback
}

func (p *TaikoPlayer) taikoAttributeText(c skin.LazerComponent) string {
	meta := p.replay.Map.Metadata
	title, artist := meta.Name, meta.Artist
	if meta.NameUnicode != "" {
		title = meta.NameUnicode
	}
	if meta.ArtistUnicode != "" {
		artist = meta.ArtistUnicode
	}
	duration := max(0, int(math.Round((float64(meta.Length)-p.replay.Map.Notes[0].StartTime)/1000)))
	length := fmt.Sprintf("%02d:%02d", duration/60, duration%60)
	bpm := fmt.Sprintf("%.0f", meta.MaxBPM)
	if math.Abs(meta.MaxBPM-meta.MinBPM) >= 1 {
		bpm = fmt.Sprintf("%.0f–%.0f", meta.MinBPM, meta.MaxBPM)
	}
	stars, maxPP := "—", "—"
	if p.officialPerformance != nil {
		stars = fmt.Sprintf("%.2f", p.officialPerformance.Stars)
		maxPP = fmt.Sprintf("%.0f", p.officialPerformance.MaxPP)
	} else if p.livePerformance != nil || len(p.hudPerformance.Points) > 0 {
		stars = fmt.Sprintf("%.2f", p.hudPerformance.Stars)
		maxPP = fmt.Sprintf("%.0f", p.hudPerformance.MaxPP)
	}
	return skin.FormatBeatmapHUD(c, [14]string{
		fmt.Sprintf("%.1f", meta.Diff.GetCS()), fmt.Sprintf("%.1f", meta.Diff.GetHP()),
		fmt.Sprintf("%.1f", meta.Diff.GetOD()), fmt.Sprintf("%.1f", meta.Diff.GetAR()), stars,
		title, artist, meta.Difficulty, meta.Creator, length, p.hudRankedStatus, bpm, meta.Source, maxPP,
	})
}

func (p *TaikoPlayer) drawHUDShape(image texture.TextureRegion, c skin.LazerComponent, parent, size, local, dimensions vector.Vector2d, tint color.Color) {
	if dimensions.X <= 0 || dimensions.Y <= 0 {
		return
	}
	point := c.LocalPoint(parent, size, local)
	scale := dimensions.Mult(vector.NewVec2d(1/float64(image.Width), 1/float64(image.Height)))
	p.batch.DrawStObject(point, vector.Centre, scale, false, false, c.Rotation*math.Pi/180, tint, false, image)
}

func (p *TaikoPlayer) drawColourHitError(c skin.LazerComponent, screen vector.Vector2d) {
	count, spacing := 20, 2.0
	if c.Settings.JudgementCount != nil {
		count = min(50, max(1, *c.Settings.JudgementCount))
	}
	if c.Settings.JudgementSpacing != nil {
		spacing = min(10, max(0, *c.Settings.JudgementSpacing))
	}
	scale := c.SizeScale().Scl(taikoHUDUnit)
	dot := vector.NewVec2d(8*math.Abs(scale.X), 8*math.Abs(scale.Y))
	step := dot.Y + spacing*math.Abs(scale.Y)
	size := vector.NewVec2d(dot.X, float64(count-1)*step+dot.Y)
	image := p.disc
	if c.Settings.JudgementShape != 0 {
		image = p.pixel
	}
	for i := range count {
		var tint color.Color
		switch p.sim.RecentJudgement(i) {
		case taiko.Great:
			tint = taikoHUDGreat
		case taiko.OK:
			tint = taikoHUDOK
		case taiko.Miss:
			tint = taikoHUDMiss
		default:
			return
		}
		p.drawHUDShape(image, c, screen, size, vector.NewVec2d(dot.X/2, dot.Y/2+float64(i)*step), dot, tint)
	}
}

func (p *TaikoPlayer) drawConfiguredKeys(c skin.LazerComponent, screen vector.Vector2d, now float64) {
	scale := c.SizeScale().Scl(taikoHUDUnit)
	rotated := math.Abs(math.Sin(c.Rotation*math.Pi/180)) > 0.7
	if rotated {
		size := vector.NewVec2d(36*scale.X, 176*math.Abs(scale.Y))
		for position, i := range taikoKeyDisplayOrder {
			if math.Sin(c.Rotation*math.Pi/180) > 0 {
				position = len(taikoKeyDisplayOrder) - 1 - position
			}
			point := c.LocalPoint(screen, size, vector.NewVec2d(size.X/2, (float64(position)+0.5)*size.Y/4))
			p.drawInputCount(c.Name(), point, math.Abs(scale.X), now, i, p.pressCounts[i])
		}
	} else {
		size := vector.NewVec2d(176*math.Abs(scale.X), 36*math.Abs(scale.Y))
		for position, i := range taikoKeyDisplayOrder {
			point := c.LocalPoint(screen, size, vector.NewVec2d((float64(position)+0.5)*size.X/4, size.Y/2))
			p.drawInputCount(c.Name(), point, math.Abs(scale.X), now, i, p.pressCounts[i])
		}
	}
}

func (p *TaikoPlayer) drawInputCount(widget string, point vector.Vector2d, units, now float64, i, count int) {
	if widget == "LegacyKeyCounterDisplay" && p.keyTexture != nil {
		scale := units * p.hudAnimation.keys[i].value(now, easing.OutQuad)
		tint := taikoWhite
		if p.hudAnimation.keys[i].target < 1 {
			tint = color.NewRGB(1, .76, .16)
		}
		p.paint(*p.keyTexture, point.X, point.Y, scale*float64(p.keyTexture.Width), scale*float64(p.keyTexture.Height), tint)
		textColour := skin.GetInfo().Colors[skin.InputOverlayText]
		fade := 0.0
		if count > 0 {
			fade = easing.OutQuad(min(1, max(0, (now-p.firstPress[i])/160)))
			value := strconv.Itoa(count)
			face := p.keyFont
			if face == nil || !face.HasGlyphs(value) {
				face = p.font
			}
			textColour.A = float32(fade)
			face.DrawOriginRotationColor(p.batch, point.X, point.Y, vector.Centre, 14*scale, 0, true, textColour, value)
		}
		if fade < 1 {
			label := [...]string{"D", "D", "K", "K"}[i]
			face := p.hudAssets.Fonts.Typeface("Torus-Regular", label, p.font)
			textColour.A = float32(1 - fade)
			face.DrawOriginRotationColor(p.batch, point.X, point.Y, vector.Centre, 16*scale, 0, false, textColour, label)
		}
		return
	}
	tint := taikoWhite
	if now-p.lastPress[i] < 115 {
		tint = taikoHUDGreat
	}
	p.centerText(point.X, point.Y-6, 12, strconv.Itoa(count), taikoWhite)
	p.paint(p.pixel, point.X, point.Y+8, 14, 3, tint)
}

func (p *TaikoPlayer) drawConfiguredProgress(c skin.LazerComponent, screen vector.Vector2d, progress, now float64) {
	width := 300 * taikoHUDUnit
	if c.Width != nil {
		width = *c.Width * taikoHUDUnit
		if c.Settings.UseRelativeSize {
			width = *c.Width * screen.X
		}
	}
	width *= math.Abs(c.SizeScale().X)
	height := 2.5 * math.Abs(c.SizeScale().Y)
	if c.SizeScale().X < 0 && c.SizeScale().Y < 0 {
		c.Rotation += 180
	}
	size := vector.NewVec2d(width, height)
	if c.Settings.ShowGraph == nil || *c.Settings.ShowGraph {
		step := width / float64(len(p.hudDensity))
		for i, value := range p.hudDensity {
			barHeight := 22 * value * math.Abs(c.SizeScale().Y)
			p.drawHUDShape(p.pixel, c, screen, size, vector.NewVec2d((float64(i)+.5)*step, -barHeight/2),
				vector.NewVec2d(step, barHeight), color.NewLA(1, .17))
		}
	}
	p.drawHUDShape(p.pixel, c, screen, size, vector.NewVec2d(width/2, height/2), size, color.NewLA(1, .16))
	active := vector.NewVec2d(progress*width, height)
	p.drawHUDShape(p.pixel, c, screen, size, active.Scl(.5), active, taikoSkinColour(c.Settings.AccentColour, taikoWhite))
	if c.Settings.ShowTime == nil || *c.Settings.ShowTime {
		elapsed := int(max(0, now) / 1000)
		point := c.LocalPoint(screen, size, vector.NewVec2d(width/2, -10))
		p.centerText(point.X, point.Y, 12, fmt.Sprintf("%02d:%02d", elapsed/60, elapsed%60), taikoWhite)
	}
}
