package states

import (
	"fmt"
	"math"
	"sort"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

var (
	taikoWhite  = color.NewRGB(1, 1, 1)
	taikoBlack  = color.NewRGB(0.01, 0.01, 0.015)
	taikoCentre = color.NewRGB(1, 0.29, 0.19)
	taikoRim    = color.NewRGB(0.30, 0.68, 0.85)
)

const taikoLongNoteHeadSize = 65.0

func (p *TaikoPlayer) paint(region texture.TextureRegion, x, y, w, h float64, tint color.Color) {
	p.sprite(region, x, y, w, h, tint, false)
}

func (p *TaikoPlayer) sprite(region texture.TextureRegion, x, y, w, h float64, tint color.Color, flip bool) {
	p.batch.DrawStObject(vector.NewVec2d(x, y), vector.NewVec2d(0, 0), vector.NewVec2d(w/float64(region.Width), h/float64(region.Height)), flip, false, 0, tint, false, region)
}

type taikoLane struct {
	top, height, scale, target float64
}

func newTaikoLane(width, height float64) taikoLane {
	aspect := width / height
	scale := height / 768
	switch {
	case aspect > 16.0/9:
		scale *= aspect / (16.0 / 9)
	case aspect < 5.0/4:
		scale *= aspect / (5.0 / 4)
	}
	scale = min(scale, height/600)
	return taikoLane{height * 135 / 480, 200 * scale, scale, 256 * scale}
}

func (l taikoLane) center() float64 { return l.top + l.height/2 }

func (p *TaikoPlayer) Draw(_ float64) {
	const height = 720.0
	width := height * settings.Graphics.GetWidthF() / settings.Graphics.GetHeightF()
	lane := newTaikoLane(width, height)
	laneY, target := lane.center(), lane.target
	now := p.chartTime()
	if p.replayPreview != nil {
		now = adjustedSongTime(*p.replayPreview, settings.SPEED, 0, false)
	}
	p.batch.Begin()
	p.batch.SetCamera(mgl32.Ortho(0, float32(width), height, 0, -1, 1))
	p.paint(p.pixel, width/2, height/2, width, height, taikoBlack)
	if p.background != nil {
		bg := p.background.GetRegion()
		scale := max(width/float64(bg.Width), height/float64(bg.Height))
		p.paint(bg, width/2, height/2, float64(bg.Width)*scale, float64(bg.Height)*scale, color.NewRGB(0.13, 0.13, 0.14))
	}
	if p.bar != nil {
		barX := 0.0
		if p.legacySkinVersion < 2.1 {
			barX = 180 * lane.scale
		}
		p.paint(*p.bar, (barX+width)/2, laneY, width-barX, lane.height, taikoWhite)
		if p.barGlow != nil && p.replay.Map.Metadata.Timings.GetPointAt(now).Kiai {
			p.paint(*p.barGlow, (barX+width)/2, laneY, width-barX, lane.height, taikoWhite)
		}
	} else {
		p.paint(p.pixel, width/2, laneY, width, lane.height, taikoBlack)
		p.paint(p.pixel, width/2, lane.top, width, 2, taikoWhite)
	}

	p.drawMeasureLines(lane, width, now)
	p.drawTarget(lane, now)
	p.replayVisibleEnd = p.drawNotes(target, laneY, width, now) + p.ReplayTimingOffset()
	if p.replayPreview == nil {
		p.drawFlyingNotes(target, laneY, now)
	}
	if p.barLeft == nil {
		p.drawDrum(90*lane.scale, laneY, now)
	} else {
		p.drawSkinnedDrum(lane, now)
	}
	if p.replayPreview == nil {
		if len(p.hudLayout) == 0 {
			p.drawHUD(width, now)
		}
		p.drawLazerExtras(width, now, lane)
	}
	if p.replay.Live {
		switch {
		case p.paused:
			p.centerText(width/2, height*.83, 18, "Paused · Space to resume", taikoWhite)
		case p.finished:
			p.centerText(width/2, height*.83, 18, "Finished · "+settings.Input.RestartKey+" to restart", taikoWhite)
		}
	}
	if !settings.RECORD && (settings.Graphics.ShowFPS || settings.DEBUG) && p.frameTime.GetAverage() > 0 {
		fps := fmt.Sprintf("%.0f fps (%.2f ms)", p.frameTime.GetFPS(), p.frameTime.GetAverage())
		p.font.DrawOriginRotationColor(p.batch, width-7, height-7, vector.BottomRight, 12, 0, true, taikoBlack, fps)
		p.font.DrawOriginRotationColor(p.batch, width-8, height-8, vector.BottomRight, 12, 0, true, taikoWhite, fps)
	}
	p.batch.End()
}

func (p *TaikoPlayer) drawMeasureLines(lane taikoLane, width, now float64) {
	point := p.replay.Map.Metadata.Timings.GetOriginalPointAt(now)
	measure := point.GetBaseBeatLength() * float64(point.Signature)
	if measure <= 0 || math.IsNaN(measure) {
		return
	}
	rate := (width - lane.target) / 1650 * min(4, max(0.2, 400/point.GetBaseBeatLength()))
	start := point.Time + max(0, math.Ceil((now-point.Time)/measure))*measure
	for i := range 16 {
		x := lane.target + (start+float64(i)*measure-now)*rate
		if x > width {
			break
		}
		if p.barLine != nil {
			p.paint(*p.barLine, x, lane.center(), float64(p.barLine.Width)*lane.scale, lane.height, taikoWhite)
		} else {
			p.paint(p.pixel, x, lane.center(), 1.5, lane.height*.88, color.NewRGBA(1, 1, 1, 0.65))
		}
	}
}

func (p *TaikoPlayer) drawTarget(lane taikoLane, now float64) {
	x, y := lane.target, lane.center()
	if p.receptorRing != nil && p.bigNote != nil {
		p.drawLegacySprite(p.receptorRing, x, y, lane.scale*0.83, 0.47, false, true)
		p.drawLegacySprite(p.bigNote, x, y, lane.scale*0.8, 0.22, false, true)
	} else {
		p.paint(p.disc, x, y, 101, 101, color.NewRGB(0.48, 0.48, 0.48))
		p.paint(p.disc, x, y, 95, 95, taikoBlack)
		p.paint(p.disc, x, y, 86, 86, color.NewRGB(0.28, 0.28, 0.3))
		p.paint(p.disc, x, y, 81, 81, taikoBlack)
	}
	if p.replayPreview != nil {
		return
	}
	s := p.sim.Summary()
	if s.LastResult == taiko.Pending || now < s.LastTime || now-s.LastTime >= 270 {
		return
	}
	result := s.LastResult
	if result == taiko.SwellComplete {
		result = taiko.Great
	} else if result == taiko.SwellMiss {
		result = taiko.Miss
	}
	fade := float32(1 - (now-s.LastTime)/370)
	if sprite := p.judgements[result]; sprite != nil {
		p.paint(*sprite, x, y, 246, 246, color.NewRGBA(1, 1, 1, fade))
		return
	}
	tint := [...]color.Color{{}, color.NewRGB(1, 0.77, 0.28), taikoRim, taikoCentre}[result]
	tint.A = fade
	p.paint(p.disc, x, y, 83, 83, tint)
	label := [...]string{"", "GREAT", "OK", "MISS"}[result]
	p.centerText(x, y, 16, label, taikoBlack)
}

func (p *TaikoPlayer) drawNotes(target, y, width, now float64) float64 {
	latest := now
	noteRoom := width - target
	first, end := p.visibleReplayNotes(now, noteRoom)
	for i := end - 1; i >= first; i-- {
		note := p.replay.Map.Notes[i]
		var state taiko.NoteState
		if p.replayPreview == nil {
			state = p.sim.Note(i)
		}
		if note.EndTime < now-130 || state.Result != taiko.Pending {
			continue
		}
		rate := noteRoom / 1650 * p.scrollRates[i]
		x := target + (note.StartTime-now)*rate
		if x > width+62 {
			continue
		}
		if note.Kind == beatmap.TaikoDrumroll || note.Kind == beatmap.TaikoSwell {
			endX := min(width+25, target+(note.EndTime-now)*rate)
			x = max(target, x)
			if endX >= x {
				p.drawLongNote(note.Kind, state, x, endX, y)
				if x-taikoLongNoteHeadSize/2 < width {
					// Stop at the screen edge when the end of the roll is still offscreen.
					latest = max(latest, note.StartTime, min(note.EndTime, now+noteRoom/rate))
				}
			}
			continue
		}
		if x >= target-54 {
			p.drawNote(note, x, y, 1)
			if x-taikoNoteSize(note.Strong)/2 < width {
				latest = max(latest, note.StartTime)
			}
		}
	}
	return latest
}

func (p *TaikoPlayer) visibleReplayNotes(now, noteRoom float64) (int, int) {
	notes := p.replay.Map.Notes
	first := sort.SearchFloat64s(p.noteEndPrefix, now-130)
	end := len(notes)
	if noteRoom > 0 && p.minScrollRate > 0 {
		last := now + 1650*(noteRoom+62)/(noteRoom*p.minScrollRate)
		end = sort.Search(end, func(i int) bool { return notes[i].StartTime > last })
	}
	return first, end
}

func (p *TaikoPlayer) drawLongNote(kind beatmap.TaikoNoteKind, state taiko.NoteState, x, endX, y float64) {
	tint := color.NewRGBA(0.98, 0.66, 0.23, 0.95)
	if kind == beatmap.TaikoSwell {
		tint = color.NewRGBA(0.80, 0.61, 1, 0.95)
	}
	p.paint(p.pixel, (x+endX)/2, y, max(8, endX-x), 47, tint)
	p.paint(p.disc, x, y, taikoLongNoteHeadSize, taikoLongNoteHeadSize, tint)
	p.paint(p.disc, endX, y, 47, 47, tint)
	if state.Hits > 0 {
		p.centerText(x, y, 15, fmt.Sprintf("%d/%d", state.Hits, state.Required), taikoBlack)
	}
}

func taikoNoteSize(strong bool) float64 {
	if strong {
		return 141
	}
	return 94
}

func (p *TaikoPlayer) drawNote(note beatmap.TaikoNote, x, y float64, alpha float32) {
	tint := taikoCentre
	if note.Kind == beatmap.TaikoRim {
		tint = taikoRim
	}
	tint.A = alpha
	size := taikoNoteSize(note.Strong)
	white := taikoWhite
	white.A = alpha
	image, overlay := p.note, p.overlay
	if note.Strong && p.bigNote != nil {
		image, overlay = p.bigNote, p.bigOverlay
	}
	if image != nil {
		p.paint(*image, x, y, size, size, tint)
	} else {
		p.paint(p.disc, x, y, size, size, tint)
		tint.R, tint.G, tint.B = tint.R*0.65, tint.G*0.65, tint.B*0.65
		p.paint(p.disc, x, y, size-9, size-9, tint)
	}
	if overlay != nil {
		p.paint(*overlay, x, y, size, size, white)
	}
}

func (p *TaikoPlayer) drawLegacySprite(image *texture.TextureRegion, x, y, scale float64, alpha float32, flip, centred bool) {
	w, h := float64(image.Width)*scale, float64(image.Height)*scale
	if !centred {
		x, y = x+w/2, y+h/2
	}
	p.sprite(*image, x, y, w, h, color.NewLA(1, alpha), flip)
}

func (p *TaikoPlayer) drawSkinnedDrum(lane taikoLane, now float64) {
	const stableUnits = 1.6
	p.drawLegacySprite(p.barLeft, 0, lane.top, lane.scale, 1, false, false)
	if p.replayPreview != nil {
		return
	}
	for i, at := range p.lastPress {
		age := now - at
		if age < 0 || age >= 150 {
			continue
		}
		alpha := min(1-math.Pow(1-min(age/80, 1), 3), min(1, (150-age)/50))
		rim, right := i >= 2, i%2 == 1
		image := p.drumInner
		if rim {
			image = p.drumOuter
		}
		if image == nil {
			continue
		}
		x, y := 0.0, 0.0
		if right {
			x = 56
		}
		if p.legacySkinVersion < 2.1 {
			switch {
			case right && rim:
				x, y = 53, 23
			case right:
				x, y = 54, 31
			case rim:
				x, y = 8, 23
			default:
				x, y = 18, 31
			}
		}
		p.drawLegacySprite(image, x*stableUnits*lane.scale, lane.top+y*stableUnits*lane.scale, lane.scale, float32(alpha), right != rim, false)
	}
}

func (p *TaikoPlayer) drawFlyingNotes(target, y, now float64) {
	for _, hit := range p.sim.TimingHits() {
		t := (now - hit.Time) / 430
		if t >= 0 && t < 1 {
			p.drawNote(p.replay.Map.Notes[hit.Note], target-(target+94)*t, y-188*math.Sin(t*1.3), float32((1-t)*0.82))
		}
	}
}

func (p *TaikoPlayer) drawDrum(x, y, now float64) {
	diameter := min(150.0, x*1.8)
	p.paint(p.disc, x, y, diameter, diameter, taikoWhite)
	p.paint(p.disc, x, y, diameter-7, diameter-7, color.NewRGB(0.25, 0.25, 0.25))
	p.paint(p.disc, x, y, diameter*0.72, diameter*0.72, taikoWhite)
	p.paint(p.disc, x, y, diameter*0.67, diameter*0.67, taikoBlack)
	if p.replayPreview != nil {
		return
	}
	for i, time := range p.lastPress {
		age := now - time
		if age < 0 || age >= 150 {
			continue
		}
		fade := 1 - age/150
		inner := i < 2
		radius := diameter * 0.67 / 2
		sprite := p.drumInner
		if !inner {
			radius = (diameter - 7) / 2
			sprite = p.drumOuter
		}
		flip := i%2 == 1
		side := -1.0
		if flip {
			side = 1
		}
		half := p.disc
		half.U2 = (half.U1 + half.U2) / 2
		half.Width /= 2
		tint := color.NewRGBA(1, 1, 1, float32(fade*0.93))
		if sprite != nil {
			if inner {
				// The inner image's straight edge meets the seam. The rim
				// texture faces the other way in the legacy Taiko atlas.
				height := diameter * 1.2
				width := height * float64(sprite.Width) / float64(sprite.Height)
				p.sprite(*sprite, x+side*width/2, y, width, height, tint, flip)
			} else {
				p.sprite(*sprite, x+side*diameter/4, y, diameter/2, diameter, tint, !flip)
			}
		} else {
			p.sprite(half, x+side*radius/2, y, radius, radius*2, tint, flip)
			if !inner {
				p.sprite(half, x+side*diameter*0.67/4, y, diameter*0.67/2, diameter*0.67, taikoBlack, flip)
			}
		}
	}
}

func (p *TaikoPlayer) centerText(x, y, size float64, value string, tint color.Color) {
	p.font.DrawOriginRotationColor(p.batch, x, y, vector.Centre, size, 0, false, tint, value)
}

func (p *TaikoPlayer) drawHUD(width, now float64) {
	s := p.sim.Summary()
	score := fmt.Sprintf("%07d", s.Score)
	p.font.Draw(p.batch, width-16-p.font.GetWidth(36, score), 40, 36, score)
	accuracy := fmt.Sprintf("%.2f%%", s.Accuracy()*100)
	accuracyLeft := width - 16 - p.font.GetWidth(23, accuracy)
	p.font.Draw(p.batch, accuracyLeft, 78, 23, accuracy)
	if perf := p.officialPerformance; perf != nil {
		label := fmt.Sprintf("%.2f stars", perf.Stars)
		if perf.PP != nil {
			label += fmt.Sprintf("   Replay %.1f pp", *perf.PP)
		}
		p.font.DrawOrigin(p.batch, width-94, 99, vector.TopRight, 15, false, label)
	}
	pie := skin.LazerComponent{Position: vector.NewVec2d(accuracyLeft-22, 66), Origin: 18}
	mapProgress := skin.LazerSongProgress(now, 0, p.replay.Map.Notes[0].StartTime, p.lastObjectEnd)
	pie.DrawLegacyProgress(p.batch, p.hudShapes, vector.NewVec2d(width, 720), 26.0/33, mapProgress, 1)

	rankTint := color.NewRGB(0.46, 0.82, 0.33)
	switch s.Rank() {
	case "SS":
		rankTint = color.NewRGB(0.81, 0.30, 0.70)
	case "S":
		rankTint = color.NewRGB(0.12, 0.71, 0.81)
	}
	rankX := width - 55
	p.paint(p.pixel, rankX, 108, 34, 26, rankTint)
	p.paint(p.disc, rankX-17, 108, 26, 26, rankTint)
	p.paint(p.disc, rankX+17, 108, 26, 26, rankTint)
	p.centerText(rankX, 108, 20.28, s.Rank(), taikoBlack)
	p.font.Draw(p.batch, 18, 697, 52, fmt.Sprintf("%dx", s.Combo))

	progress := min(1, max(0, (p.time-p.start)/p.GetRunningTime()))
	barWidth := width * 0.46
	p.paint(p.pixel, 16+barWidth/2, 22, barWidth, 9, color.NewRGB(0.40, 0.42, 0.46))
	p.paint(p.pixel, 16+barWidth*progress/2, 22, barWidth*progress, 9, taikoWhite)
	p.drawTiming(width, now, s.UnstableRate)
	for position, i := range taikoKeyDisplayOrder {
		count := p.pressCounts[i]
		x := 24 + float64(position)*40
		alpha := float32(0.25 + 0.75*max(0, 1-(now-p.lastPress[i])/140))
		p.paint(p.disc, x, 417, 32, 32, color.NewRGBA(1, 1, 1, alpha))
		p.paint(p.disc, x, 417, 29, 29, taikoBlack)
		p.centerText(x, 417, 12, fmt.Sprint(count), taikoWhite)
	}
	meta := p.replay.Map.Metadata
	title := fmt.Sprintf("%s - %s [%s]", meta.Artist, meta.Name, meta.Difficulty)
	player := p.replay.Header.Username
	p.font.Draw(p.batch, width-16-p.font.GetWidth(18, title), 474, 18, title)
	p.font.Draw(p.batch, width-16-p.font.GetWidth(15, player), 499, 15, player)
	p.drawJudgementCounts(s, rankTint, width-152, 533, 1, true)
}

func (p *TaikoPlayer) drawJudgementCounts(s taiko.Summary, rankTint color.Color, x, y, scale float64, showLabel bool) {
	for i, item := range []struct {
		name  string
		count int
		tint  color.Color
	}{
		{"GREAT", s.Great, taikoRim}, {"OK", s.OK, rankTint}, {"MISS", s.Miss, taikoCentre},
		{"BONUS", s.StrongBonus + s.SwellsCompleted, taikoWhite}, {"ROLL TICK", s.RollHits, taikoWhite},
	} {
		row := y + float64(i)*30*scale
		if showLabel {
			p.font.DrawOriginRotationColor(p.batch, x, row, vector.TopLeft, 12*scale, 0, false, item.tint, item.name)
		}
		count := fmt.Sprint(item.count)
		p.font.Draw(p.batch, x+130*scale-p.font.GetWidth(19*scale, count), row+14*scale, 19*scale, count)
	}
}

func (p *TaikoPlayer) drawTiming(width, now, ur float64) {
	x, y, span := width*0.5, 227.0, 118.0
	great, ok := p.sim.HitWindows()
	green := color.NewRGB(0.56, 0.76, 0.22)
	p.paint(p.pixel, x, y, span*2, 2, green)
	p.paint(p.pixel, x, y, span*2*great/ok, 2, taikoRim)
	p.paint(p.pixel, x, y, 2, 12, taikoWhite)
	for _, hit := range p.sim.TimingHits() {
		fade := float32(max(0, 1-(now-hit.Time)/3300))
		tint := taikoRim
		if math.Abs(hit.Offset) > great {
			tint = green
		}
		tint.A = fade
		p.paint(p.pixel, x+span*hit.Offset/ok, y, 3, 13, tint)
	}
	p.centerText(x, 184, 15, fmt.Sprintf("%.0f UR", ur), taikoWhite)
}
