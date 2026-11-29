package overlays

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wieku/danser-go/app/rulesets/osu"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

func (o *ScoreOverlay) hasLazerPPWidget() bool {
	for _, name := range []string{"ArgonPerformancePointsCounter", "TrianglesPerformancePointsCounter", "LegacyPerformancePointsCounter"} {
		if _, present := o.skinComponent(name); present {
			return true
		}
	}
	return false
}

func (o *ScoreOverlay) drawAdditionalHUDWidget(b *batch.QuadBatch, c skin.LazerComponent, parent vector.Vector2d, units, alpha float64) {
	const numberSize = 24
	name := c.Name()
	switch name {
	case "DefaultRankDisplay", "LegacyRankDisplay":
		o.lazerLayout.rank.Draw(b, o.shapeRenderer, c, parent, units, o.audioTime, alpha, o.lazerLayout.assets, o.keyFont)
	case "ArgonScoreCounter", "ArgonAccuracyCounter", "ArgonComboCounter", "ArgonPerformancePointsCounter", "ArgonUnstableRateCounter":
		o.drawStandardArgonCounter(b, c, parent, units, alpha)
	case "ArgonJudgementCounterDisplay":
		score := o.ruleset.GetScore(o.cursor)
		rows := [...]skin.ArgonJudgement{
			{Label: "GREAT", Count: int(score.Count300), Colour: color.NewRGB(.41, .81, 1)},
			{Label: "OK", Count: int(score.Count100), Colour: color.NewRGB(.58, .77, .10)},
			{Label: "MEH", Count: int(score.Count50), Colour: color.NewRGB(.90, .67, .18)},
			{Label: "MISS", Count: int(score.CountMiss), Colour: color.NewRGB(.96, .10, .16)},
		}
		active := rows[:]
		if c.Settings.Mode == 3 {
			active = active[3:]
		} else if c.Settings.ShowMaxJudgement != nil && !*c.Settings.ShowMaxJudgement {
			active = active[1:]
		}
		o.lazerLayout.assets.DrawArgonJudgements(b, c, o.keyFont, parent, units, alpha, active)
	case "ArgonHealthDisplay":
		c.DrawArgonHealth(b, o.shapeRenderer, parent, units, o.ruleset.GetHP(o.cursor), 0, alpha)
	case "ArgonKeyCounterDisplay":
		var keys [5]skin.ArgonKey
		for i, key := range o.keyInfos {
			intensity := 0.0
			if key.count > 0 {
				intensity = min(1, max(0, (key.lastPress+100-o.normalTime)/200))
			}
			keys[i] = skin.ArgonKey{Name: [...]string{"K1", "K2", "M1", "M2", "S"}[i], Count: key.count, Intensity: intensity}
		}
		o.lazerLayout.assets.DrawArgonKeys(b, o.shapeRenderer, c, o.keyFont, parent, units, alpha, keys[:len(o.keyInfos)])
	case "BarHitErrorMeter":
		diff := o.ruleset.GetPlayerDifficulty(o.cursor)
		o.lazerLayout.assets.DrawTimingMeter(b, o.shapeRenderer, c, parent, o.keyFont, units, o.audioTime, alpha,
			&o.lazerLayout.timing, []float64{float64(diff.Hit300), float64(diff.Hit100), float64(diff.Hit50)})
	case "BPMCounter", "ClicksPerSecondCounter", "LongestComboCounter", "PlayerName",
		"BeatmapAttributeText", "ScoreAttributeText",
		"TrianglesPerformancePointsCounter", "LegacyPerformancePointsCounter",
		"SkinnableModDisplay", "ModDisplay", "DrawableGameplayLeaderboard":
		var text string
		scale := float64(numberSize)
		score := o.ruleset.GetScore(o.cursor)
		diff := o.ruleset.GetPlayerDifficulty(o.cursor)
		meta := o.ruleset.GetBeatMap()
		switch name {
		case "BPMCounter":
			beatLength := meta.Timings.GetOriginalPointAt(o.audioTime).GetBaseBeatLength()
			text = fmt.Sprintf("%.0f BPM", 60000/beatLength*diff.GetSpeed())
		case "ClicksPerSecondCounter":
			count := 0
			for _, event := range o.lazerClicks[:min(o.lazerClickCount, len(o.lazerClicks))] {
				if event > o.audioTime-1000*diff.GetSpeed() {
					count++
				}
			}
			text = fmt.Sprintf("%d CPS", count)
		case "LongestComboCounter":
			text = fmt.Sprintf("%dx", score.Combo)
		case "PlayerName":
			text, scale = o.cursor.Name, 30
		case "BeatmapAttributeText":
			seconds := int(math.Round(float64(meta.Length) / 1000 / diff.GetSpeed()))
			text, scale = skin.FormatBeatmapHUD(c, [14]string{
				fmt.Sprintf("%.1f", diff.GetCS()), fmt.Sprintf("%.1f", diff.GetHP()),
				fmt.Sprintf("%.1f", diff.GetOD()), fmt.Sprintf("%.1f", diff.GetAR()),
				fmt.Sprintf("%.2f", o.ruleset.GetFinalDiffAttribs(o.cursor).Total),
				meta.Name, meta.Artist, meta.Difficulty, meta.Creator, fmt.Sprintf("%02d:%02d", seconds/60, seconds%60),
				o.lazerLayout.rankedStatus, fmt.Sprintf("%.0f", meta.MaxBPM*diff.GetSpeed()), meta.Source,
				fmt.Sprintf("%.0f", o.lazerLayout.perfectPP),
			}), 40
		case "ScoreAttributeText":
			text, scale = skin.FormatScoreHUD(c, [8]string{
				o.cursor.Name, strconv.FormatInt(score.Score, 10), strconv.Itoa(int(score.Combo)),
				fmt.Sprintf("%.2f%%", score.Accuracy*100), o.cursor.ScoreTime.Format("2006-01-02"),
				fmt.Sprintf("%.0f", score.PP.Total), score.Grade.String(), diff.GetModString(),
			}), 40
		case "SkinnableModDisplay", "ModDisplay":
			text = strings.Join(diff.GetModStringFull(), " ")
		case "DrawableGameplayLeaderboard":
			text = fmt.Sprintf("1  %s   %d", o.cursor.Name, score.Score)
		default:
			text = fmt.Sprintf("%.0f", score.PP.Total)
			if c.Settings.ShowLabel == nil || *c.Settings.ShowLabel {
				text += " PP"
			}
		}
		tint := standardHUDColour(c.Settings.TextColour, color.NewL(1))
		tint.A *= float32(alpha)
		face := o.keyFont
		switch name {
		case "BeatmapAttributeText", "ScoreAttributeText", "PlayerName":
			face = o.lazerLayout.assets.Fonts.Component(c, text, face)
		case "BPMCounter", "ClicksPerSecondCounter", "LongestComboCounter", "ArgonPerformancePointsCounter", "TrianglesPerformancePointsCounter", "LegacyPerformancePointsCounter":
			face = o.lazerLayout.assets.Fonts.Typeface("Venera-Bold", text, face)
		}
		c.DrawText(b, face, parent, scale*units, text, tint)
	case "ColourHitErrorMeter":
		o.drawStandardColourHits(b, c, parent, units, alpha)
	case "LegacySongProgress":
		c.DrawLegacyProgress(b, o.shapeRenderer, parent, units, o.getProgress(), alpha)
	case "ArgonSongProgress":
		objects := o.ruleset.GetBeatMap().HitObjects
		first, last := objects[0].GetStartTime(), objects[len(objects)-1].GetEndTime()
		o.lazerLayout.assets.DrawArgonProgress(b, o.shapeRenderer, c, o.keyFont, parent, units, o.getProgress(),
			min(o.audioTime, last)-first, last-first, alpha, standardHUDColour(c.Settings.AccentColour, color.NewL(1)), &o.lazerLayout.density)
	case "DefaultSongProgress":
		width := standardHUDSize(c, parent, units, 300, 4)
		if c.Settings.ShowGraph == nil || *c.Settings.ShowGraph {
			o.drawStandardHUDDensity(b, c, parent, width, alpha)
		}
		o.drawStandardHUDRect(b, c, parent, width, vector.Vector2d{}, width, color.NewLA(1, .25*float32(alpha)))
		fill := vector.NewVec2d(width.X*min(1, max(0, o.getProgress())), width.Y)
		tint := standardHUDColour(c.Settings.AccentColour, color.NewL(1))
		tint.A *= float32(alpha)
		o.drawStandardHUDRect(b, c, parent, width, vector.Vector2d{}, fill, tint)
		if c.Settings.ShowTime == nil || *c.Settings.ShowTime {
			elapsed := int(max(0, o.audioTime) / 1000)
			point := c.LocalPoint(parent, width, vector.NewVec2d(width.X/2, -12*units))
			o.keyFont.DrawOriginRotationColor(b, point.X, point.Y, vector.Centre, 12*units, 0, false,
				color.NewLA(1, float32(alpha)), fmt.Sprintf("%02d:%02d", elapsed/60, elapsed%60))
		}
	case "ArgonWedgePiece":
		c.DrawArgonWedge(b, o.shapeRenderer, parent, units, alpha, standardHUDColour(c.Settings.AccentColour, color.NewRGB(.4, .8, 1)))
	case "BoxElement", "BigBlackBox":
		tint := color.NewL(1)
		if name == "BigBlackBox" {
			tint = color.NewL(0)
		}
		tint = standardHUDColour(c.Settings.AccentColour, tint)
		tint.A *= float32(alpha)
		size := standardHUDSize(c, parent, units, 400, 80)
		o.drawStandardHUDRect(b, c, parent, size, vector.Vector2d{}, size, tint)
	case "PlayerAvatar":
		if o.lazerLayout.avatar != nil {
			o.drawStandardHUDImage(b, c, parent, units, alpha, o.lazerLayout.avatar, 80, 80)
		} else {
			size := standardHUDSize(c, parent, units, 80, 80)
			o.drawStandardHUDRect(b, c, parent, size, vector.Vector2d{}, size, color.NewRGBA(.17, .22, .31, float32(alpha)))
			if initial, _ := utf8.DecodeRuneInString(o.cursor.Name); initial != utf8.RuneError {
				center := c.LocalPoint(parent, size, size.Scl(.5))
				o.keyFont.DrawOriginRotationColor(b, center.X, center.Y, vector.Centre, .56*min(size.X, size.Y), 0, false, color.NewLA(1, float32(alpha)), strings.ToUpper(string(initial)))
			}
		}
	case "PlayerFlag", "PlayerTeamFlag":
		i := 0
		if name == "PlayerTeamFlag" {
			i = 1
		}
		if image := o.lazerLayout.flags[i]; image != nil {
			o.drawStandardHUDImage(b, c, parent, units, alpha, image, 40, 28)
		}
	}
}

func (o *ScoreOverlay) drawStandardArgonCounter(b *batch.QuadBatch, c skin.LazerComponent, parent vector.Vector2d, units, alpha float64) {
	score := o.ruleset.GetScore(o.cursor)
	value, label := "", ""
	minimum := 0
	switch c.Name() {
	case "ArgonScoreCounter":
		value, label, minimum = fmt.Sprintf("%.0f", o.scoreGlider.GetValue()), "SCORE", 6
	case "ArgonAccuracyCounter":
		accuracy := o.accuracyGlider.GetValue()
		if c.Settings.AccuracyDisplay == 1 || c.Settings.AccuracyDisplay == 2 {
			total := float64(len(o.ruleset.GetBeatMap().HitObjects))
			judged := float64(score.Count300 + score.Count100 + score.Count50 + score.CountMiss)
			accuracy = 100 * score.Accuracy * judged / max(1, total)
			if c.Settings.AccuracyDisplay == 1 {
				accuracy += 100 * max(0, total-judged) / max(1, total)
			}
		}
		value, label = fmt.Sprintf("%.2f%%", min(100, max(0, accuracy))), "ACCURACY"
	case "ArgonComboCounter":
		value, label = fmt.Sprintf("%dx", score.CurrentCombo), "COMBO"
	case "ArgonPerformancePointsCounter":
		value, label = fmt.Sprintf("%.0f", score.PP.Total), "PP"
	case "ArgonUnstableRateCounter":
		value, label = fmt.Sprintf("%.0f", o.hitErrorMeter.GetUnstableRateConverted()), "UR"
	}
	wire := strings.Repeat("#", max(minimum, len(value)))
	o.lazerLayout.assets.DrawArgonCounter(b, c, o.keyFont, parent, units, value, wire, label, alpha, 1, color.NewL(1), color.NewRGB(.64, .9, 1))
}

func (o *ScoreOverlay) drawStandardHUDDensity(b *batch.QuadBatch, c skin.LazerComponent, parent, bounds vector.Vector2d, alpha float64) {
	b.Flush()
	shape := o.shapeRenderer
	shape.SetCamera(b.Projection)
	shape.SetColorM(color.NewLA(1, .17*float32(alpha)))
	shape.Begin()
	step := bounds.X / float64(len(o.lazerLayout.density))
	for i, value := range o.lazerLayout.density {
		if value <= 0 {
			continue
		}
		x, height := float64(i)*step, -bounds.Y*5*value
		shape.DrawQuadV(c.LocalPoint(parent, bounds, vector.NewVec2d(x, 0)).Copy32(),
			c.LocalPoint(parent, bounds, vector.NewVec2d(x+step, 0)).Copy32(),
			c.LocalPoint(parent, bounds, vector.NewVec2d(x+step, height)).Copy32(),
			c.LocalPoint(parent, bounds, vector.NewVec2d(x, height)).Copy32())
	}
	shape.End()
}

func standardHUDColour(value string, fallback color.Color) color.Color {
	n, err := strconv.ParseUint(strings.TrimPrefix(value, "#"), 16, 32)
	if err != nil {
		return fallback
	}
	if len(value) == 9 {
		return color.NewIA(uint32(n))
	}
	if len(value) == 7 {
		return color.NewI(uint32(n))
	}
	return fallback
}

func standardHUDSize(c skin.LazerComponent, parent vector.Vector2d, units, w, h float64) vector.Vector2d {
	scale := c.SizeScale()
	if c.Width != nil && *c.Width > 0 {
		w = *c.Width
		if c.Settings.UseRelativeSize {
			w *= parent.X / units
		}
	}
	if c.Height != nil && *c.Height > 0 {
		h = *c.Height
	}
	return vector.NewVec2d(w*math.Abs(scale.X)*units, h*math.Abs(scale.Y)*units)
}

func (o *ScoreOverlay) drawStandardHUDImage(b *batch.QuadBatch, c skin.LazerComponent, parent vector.Vector2d, units, alpha float64, image *texture.TextureRegion, w, h float64) {
	size := standardHUDSize(c, parent, units, w, h)
	pos := c.LocalPoint(parent, size, size.Scl(.5))
	b.DrawStObject(pos, vector.Centre, vector.NewVec2d(size.X/float64(image.Width), size.Y/float64(image.Height)),
		false, false, c.Rotation*math.Pi/180, color.NewLA(1, float32(alpha)), false, *image)
}

func (o *ScoreOverlay) drawStandardHUDRect(b *batch.QuadBatch, c skin.LazerComponent, parent, bounds, local, size vector.Vector2d, tint color.Color) {
	shape := o.shapeRenderer
	b.Flush()
	shape.SetCamera(b.Projection)
	shape.SetColorM(tint)
	shape.Begin()
	shape.DrawQuadV(c.LocalPoint(parent, bounds, local).Copy32(),
		c.LocalPoint(parent, bounds, local.Add(vector.NewVec2d(size.X, 0))).Copy32(),
		c.LocalPoint(parent, bounds, local.Add(size)).Copy32(),
		c.LocalPoint(parent, bounds, local.Add(vector.NewVec2d(0, size.Y))).Copy32())
	shape.End()
}

func (o *ScoreOverlay) drawStandardColourHits(b *batch.QuadBatch, c skin.LazerComponent, parent vector.Vector2d, units, alpha float64) {
	count, spacing := 20, 2.0
	if c.Settings.JudgementCount != nil {
		count = min(50, max(1, *c.Settings.JudgementCount))
	}
	if c.Settings.JudgementSpacing != nil {
		spacing = min(10, max(0, *c.Settings.JudgementSpacing))
	}
	dot := 8 * units * math.Abs(c.SizeScale().Y)
	step := dot * (8 + spacing) / 8
	bounds := vector.NewVec2d(dot, dot+step*float64(count-1))
	b.Flush()
	shape := o.shapeRenderer
	shape.SetCamera(b.Projection)
	shape.Begin()
	for i := range min(count, o.lazerJudgementCount) {
		var tint color.Color
		switch o.lazerJudgements[(o.lazerJudgementCount-1-i)%len(o.lazerJudgements)] {
		case osu.Hit300:
			tint = color.NewRGB(.41, .81, 1)
		case osu.Hit100:
			tint = color.NewRGB(.58, .77, .10)
		case osu.Hit50:
			tint = color.NewRGB(.90, .67, .18)
		default:
			tint = color.NewRGB(.96, .10, .16)
		}
		tint.A *= float32(alpha)
		shape.SetColorM(tint)
		pos := c.LocalPoint(parent, bounds, vector.NewVec2d(dot/2, dot/2+float64(i)*step)).Copy32()
		if c.Settings.JudgementShape == 0 {
			shape.DrawCircleS(pos, float32(dot/2), 20)
		} else {
			shape.DrawPixelV(pos, float32(dot))
		}
	}
	shape.End()
}
