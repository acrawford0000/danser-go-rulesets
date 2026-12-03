package states

import (
	"cmp"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/wieku/danser-go/app/beatmap/difficulty"
	"github.com/wieku/danser-go/app/rulesets/keysfruit"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

type maniaColumn struct {
	width, spacing                       float64
	tint, background                     color.Color
	note, head, body, tail, key, pressed *texture.TextureRegion
}

type maniaArt struct {
	start, line, noteWidth, comboY, judgementY float64
	columns                                    []maniaColumn
	lineWidths                                 []float64
	lineColor                                  color.Color
	hint, stageLeft, stageRight, stageBottom   *texture.TextureRegion
	judgements                                 [7]*texture.TextureRegion
	keysUnderNotes, judgementLine              bool
}

type catchArt struct {
	fruits, overlays                               [4]*texture.TextureRegion
	droplet, dropletOverlay, banana, bananaOverlay *texture.TextureRegion
	idle, kiai, fail                               *texture.TextureRegion
	hyper, hyperFruit, hyperAfterImage             color.Color
}

func asset(name string) *texture.TextureRegion {
	name = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(name), ".png"), "@2x")
	if name == "" {
		return nil
	}
	return cmp.Or(skin.GetTexture(name), skin.GetTexture(name+"-0"))
}

func iniNumber(value string, fallback float64) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return fallback
	}
	return f
}

func iniList(values string, index int, fallback float64) float64 {
	fields := strings.Split(values, ",")
	if index >= len(fields) {
		return fallback
	}
	return iniNumber(fields[index], fallback)
}

func iniColor(value string, fallback color.Color) color.Color {
	fields := strings.Split(value, ",")
	if len(fields) < 3 {
		return fallback
	}
	rgba := [4]float32{1, 1, 1, 1}
	for i := range min(len(fields), len(rgba)) {
		rgba[i] = float32(min(255, max(0, iniNumber(fields[i], 255))) / 255)
	}
	return color.NewRGBA(rgba[0], rgba[1], rgba[2], rgba[3])
}

func (m *maniaArt) loadColumnSizes(values map[string]string, keys int) {
	const scale = 720.0 / 480
	const defaultWidth = 30
	m.columns = make([]maniaColumn, keys)
	m.noteWidth = 0
	for i := range m.columns {
		column := &m.columns[i]
		width := iniList(values["columnwidth"], i, defaultWidth)
		if width <= 0 {
			width = defaultWidth
		}
		column.width = width * scale
		if i+1 < keys {
			column.spacing = iniList(values["columnspacing"], i, 0) * scale
		}
		if i == 0 || column.width < m.noteWidth {
			m.noteWidth = column.width
		}
	}
	if width := iniNumber(values["widthfornoteheightscale"], 0); width > 0 {
		m.noteWidth = width * scale
	}
}

func (p *KeysFruitPlayer) loadArt() {
	keys := p.session.Chart.Keys
	if keys > 0 {
		v := skin.ModeINI("Mania", strconv.Itoa(keys))
		p.mania.start = iniNumber(v["columnstart"], -1) * 1.5
		p.mania.line = min(480, max(240, iniNumber(v["hitposition"], 402))) * 1.5
		p.mania.comboY = iniNumber(v["comboposition"], 111) * 1.5
		p.mania.judgementY = iniNumber(v["scoreposition"], 290) * 1.5
		if p.mania.judgementY > p.mania.line/2 {
			p.mania.judgementY += 720 - p.mania.line
		}
		p.mania.lineColor = iniColor(v["colourcolumnline"], taikoWhite)
		p.mania.lineWidths = make([]float64, keys+1)
		for i := range p.mania.lineWidths {
			p.mania.lineWidths[i] = min(40, max(0, iniList(v["columnlinewidth"], i, 2))) * 1.5
		}
		p.mania.keysUnderNotes = v["keysundernotes"] == "1"
		p.mania.judgementLine = v["judgementline"] != "0"
		p.mania.loadColumnSizes(v, keys)
		layouts := [...]string{"", "S", "11", "1S1", "1221", "12S21", "121121", "121S121", "12122121", "1212S2121", "1212112121"}
		for i := range keys {
			n := string(layouts[keys][i])
			id := strconv.Itoa(i)
			noteName := "mania-note" + n
			keyName := "mania-key" + n
			tint := color.NewRGB(0.90, 0.93, 1)
			if n == "2" {
				tint = color.NewRGB(0.37, 0.65, 0.99)
			}
			if n == "S" {
				tint = color.NewRGB(1, 0.65, 0.36)
			}
			note := asset(cmp.Or(v["noteimage"+id], noteName))
			column := &p.mania.columns[i]
			column.tint = iniColor(v["colour"+id], tint)
			column.background = iniColor(v["colour"+strconv.Itoa(i+1)], color.NewRGBA(0.02, 0.03, 0.05, 0.9))
			column.background.A = min(1, column.background.A*2)
			column.note = note
			column.head = cmp.Or(asset(cmp.Or(v["noteimage"+id+"h"], noteName+"H")), note)
			column.body = asset(cmp.Or(v["noteimage"+id+"l"], noteName+"L"))
			column.tail = cmp.Or(asset(cmp.Or(v["noteimage"+id+"t"], noteName+"T")), note)
			column.key = asset(cmp.Or(v["keyimage"+id], keyName))
			column.pressed = asset(cmp.Or(v["keyimage"+id+"d"], keyName+"D"))
		}
		p.mania.hint = asset(cmp.Or(v["stagehint"], "mania-stage-hint"))
		p.mania.stageLeft = asset(cmp.Or(v["stageleft"], "mania-stage-left"))
		p.mania.stageRight = asset(cmp.Or(v["stageright"], "mania-stage-right"))
		p.mania.stageBottom = asset(cmp.Or(v["stagebottom"], "mania-stage-bottom"))
		for i, key := range [...]string{"", "hit300g", "hit300", "hit200", "hit100", "hit50", "hit0"} {
			if key != "" {
				p.mania.judgements[i] = asset(cmp.Or(v[key], "mania-"+key))
			}
		}
		if len(v) > 0 {
			log.Printf("Mania skin: matched %dK skin.ini section", keys)
		}
		return
	}

	v := skin.ModeINI("CatchTheBeat", "")
	colours := skin.ModeINI("Colours", "")
	p.catch.hyper = iniColor(cmp.Or(v["hyperdash"], colours["hyperdash"]), color.NewRGB(1, 0, 0))
	p.catch.hyperFruit = iniColor(cmp.Or(v["hyperdashfruit"], colours["hyperdashfruit"]), p.catch.hyper)
	p.catch.hyperAfterImage = iniColor(cmp.Or(v["hyperdashafterimage"], colours["hyperdashafterimage"]), p.catch.hyper)
	for i, name := range [...]string{"pear", "grapes", "apple", "orange"} {
		p.catch.fruits[i] = asset("fruit-" + name)
		p.catch.overlays[i] = asset("fruit-" + name + "-overlay")
	}
	p.catch.droplet, p.catch.dropletOverlay = asset("fruit-drop"), asset("fruit-drop-overlay")
	p.catch.banana, p.catch.bananaOverlay = asset("fruit-bananas"), asset("fruit-bananas-overlay")
	legacy := asset("fruit-ryuuta")
	p.catch.idle = cmp.Or(asset("fruit-catcher-idle"), legacy)
	if skin.GetInfo().Version < 2.3 && legacy != nil {
		p.catch.idle = legacy
	}
	p.catch.kiai = cmp.Or(asset("fruit-catcher-kiai"), p.catch.idle)
	p.catch.fail = cmp.Or(asset("fruit-catcher-fail"), p.catch.idle)
	log.Printf("Catch skin: fruit %t, catcher %t", p.catch.fruits[0] != nil, p.catch.idle != nil)
}

func (p *KeysFruitPlayer) sprite(region texture.TextureRegion, x, y, w, h float64, tint color.Color) {
	p.rotatedSprite(region, x, y, w, h, 0, tint)
}

func (p *KeysFruitPlayer) rotatedSprite(region texture.TextureRegion, x, y, w, h, angle float64, tint color.Color) {
	p.batch.DrawStObject(vector.NewVec2d(x, y), vector.NewVec2d(0, 0), vector.NewVec2d(w/float64(region.Width), math.Abs(h)/float64(region.Height)), false, h < 0, angle, tint, false, region)
}

func (p *KeysFruitPlayer) artSprite(image *texture.TextureRegion, x, y, w, h float64, fallback texture.TextureRegion, tint color.Color) {
	if image != nil {
		p.sprite(*image, x, y, w, h, taikoWhite)
	} else {
		p.sprite(fallback, x, y, w, h, tint)
	}
}

func (p *KeysFruitPlayer) Draw(_ float64) {
	const height = 720.0
	width := height * settings.Graphics.GetWidthF() / settings.Graphics.GetHeightF()
	now := p.chartTime()
	p.batch.Begin()
	p.batch.SetCamera(mgl32.Ortho(0, float32(width), height, 0, -1, 1))
	p.sprite(p.pixel, width/2, height/2, width, height, taikoBlack)
	if p.background != nil {
		bg := p.background.GetRegion()
		scale := max(width/float64(bg.Width), height/float64(bg.Height))
		p.sprite(bg, width/2, height/2, float64(bg.Width)*scale, float64(bg.Height)*scale, color.NewRGB(0.21, 0.21, 0.22))
	}
	var latest float64
	if p.session.Chart.Keys > 0 {
		latest = p.drawMania(width, now)
		if time.Now().Before(p.scrollSpeedNoticeUntil) {
			p.font.DrawOrigin(p.batch, width-17, 115, vector.TopRight, 16, true, fmt.Sprintf("Scroll speed %.2f×", p.maniaSpeedMultiplier()))
		}
	} else {
		latest = p.drawCatch(width, now)
	}
	p.replayVisibleEnd = latest + p.ReplayTimingOffset()
	score := p.sim.Score
	p.font.DrawOrigin(p.batch, width-17, 12, vector.TopRight, 36, true, fmt.Sprintf("%08d", p.displayScore(now)))
	p.font.DrawOrigin(p.batch, width-17, 59, vector.TopRight, 23, true, fmt.Sprintf("%.2f%%   %dx", score.Accuracy()*100, score.Combo))
	p.font.DrawOrigin(p.batch, width-17, 90, vector.TopRight, 16, true, p.performanceLabel(now))
	if p.paused && p.session.Replay == nil {
		p.font.DrawOrigin(p.batch, width/2, 555, vector.Centre, 22, false, "Paused · F10 to resume")
	}
	if p.finished && p.session.Replay == nil {
		p.font.DrawOrigin(p.batch, width/2, 555, vector.Centre, 22, false, "Finished · "+settings.Input.RestartKey+" to restart")
	}
	p.fps.drawHUD(p.batch, p.font, width, height)
	p.batch.End()
}

func (p *KeysFruitPlayer) drawMania(width, now float64) float64 {
	m := p.mania
	latest := now
	var full float64
	for _, c := range m.columns {
		full += c.width + c.spacing
	}
	start := m.start
	if start < 0 {
		start = (width - full) / 2
	}
	start = min(max(0, start), max(0, width-full))
	line, dir := m.line, 1.0
	if settings.Input.Mania.Upscroll {
		line, dir = 720-line, -1
	}
	speed := 0.55 * p.maniaSpeedMultiplier() / settings.SPEED
	// Both scroll directions have the same distance from the entry edge to the judgement line.
	edgeTime := now + m.line/speed
	var centres [10]float64
	x := start
	for i, c := range m.columns {
		centres[i] = x + c.width/2
		p.sprite(p.pixel, centres[i], 360, c.width, 720, c.background)
		if w := m.lineWidths[i]; w > 0 {
			p.sprite(p.pixel, x+w/2, 360, w, 720, m.lineColor)
		}
		x += c.width + c.spacing
	}
	if w := m.lineWidths[len(m.columns)]; w > 0 {
		p.sprite(p.pixel, start+full-w/2, 360, w, 720, m.lineColor)
	}
	if m.hint != nil {
		h := full * float64(m.hint.Height) / float64(m.hint.Width)
		p.sprite(*m.hint, start+full/2, line, full, h, taikoWhite)
	} else if m.judgementLine {
		p.sprite(p.pixel, start+full/2, line, full, 2, taikoWhite)
	}
	if m.stageLeft != nil {
		w := float64(m.stageLeft.Width) * 0.9375
		p.sprite(*m.stageLeft, start-w/2, 360, w, 720, taikoWhite)
	}
	if m.stageRight != nil {
		w := float64(m.stageRight.Width) * 0.9375
		p.sprite(*m.stageRight, start+full+w/2, 360, w, 720, taikoWhite)
	}
	if m.stageBottom != nil {
		w, h := float64(m.stageBottom.Width)*1.5, float64(m.stageBottom.Height)*1.5
		y := 720 - h/2
		if dir < 0 {
			y = h / 2
		}
		p.sprite(*m.stageBottom, start+full/2, y, w, dir*h, taikoWhite)
	}
	if m.keysUnderNotes {
		p.drawManiaReceptors(centres, dir)
	}
	objects := p.session.Chart.Objects
	for p.firstVisible < len(objects) && objects[p.firstVisible].End < now-220 {
		p.firstVisible++
	}
	for i := p.firstVisible; i < len(objects); i++ {
		o := objects[i]
		if o.Time > now+750/speed {
			break
		}
		state := p.sim.States[i]
		if o.End < now-220 || o.End == o.Time && state.Head != keysfruit.Pending || state.Tail != keysfruit.Pending {
			continue
		}
		c := m.columns[o.Lane]
		x := centres[o.Lane]
		y := line - (o.Time-now)*speed*dir
		if o.End > o.Time {
			tail := line - (o.End-now)*speed*dir
			if state.Holding && !state.Broken && state.Head != keysfruit.Miss && now > o.Time {
				y = line
				tail = line - max(0, o.End-now)*speed*dir
			}
			headY, headHeight := maniaNoteGeometry(c.head, p.mania.noteWidth, y, dir)
			tailY, tailHeight := maniaNoteGeometry(c.tail, p.mania.noteWidth, tail, -dir)
			bodyY := (tailY + headY) / 2
			bodyHeight := max(0, dir*(headY-tailY))
			if bodyHeight > 0 {
				p.artSprite(c.body, x, bodyY, c.width, dir*bodyHeight, p.pixel, c.tint)
			}
			p.artSprite(c.tail, x, tailY, c.width, tailHeight, p.pixel, c.tint)
			p.artSprite(c.head, x, headY, c.width, headHeight, p.pixel, c.tint)
			switch {
			case nativeSpriteVisible(tailY, tailHeight):
				latest = max(latest, o.End)
			case bodyHeight > 0 && nativeSpriteVisible(bodyY, bodyHeight):
				latest = max(latest, o.Time, min(o.End, edgeTime))
			case nativeSpriteVisible(headY, headHeight):
				latest = max(latest, o.Time)
			}
		} else {
			centerY, height := maniaNoteGeometry(c.note, p.mania.noteWidth, y, dir)
			p.artSprite(c.note, x, centerY, c.width, height, p.pixel, c.tint)
			if nativeSpriteVisible(centerY, height) {
				latest = max(latest, o.Time)
			}
		}
	}
	if !m.keysUnderNotes {
		p.drawManiaReceptors(centres, dir)
	}
	s := p.sim.Score
	center := start + full/2
	judgeY, comboY := m.judgementY, m.comboY
	if dir < 0 {
		judgeY, comboY = 720-judgeY, 720-comboY
	}
	if s.Combo > 1 {
		p.font.DrawOrigin(p.batch, center, comboY, vector.Centre, 48, true, strconv.Itoa(s.Combo))
	}
	if s.Last != keysfruit.Pending && now-s.LastTime < 220 {
		if image := m.judgements[s.Last]; image != nil {
			p.sprite(*image, center, judgeY, float64(image.Width)*0.9375, float64(image.Height)*0.9375, taikoWhite)
		} else {
			p.font.DrawOrigin(p.batch, center, judgeY, vector.Centre, 23, false, s.Last.String())
		}
	}
	return latest
}

func (p *KeysFruitPlayer) drawManiaReceptors(centres [10]float64, direction float64) {
	for i, column := range p.mania.columns {
		image, tint := column.key, color.NewRGB(0.26, 0.28, 0.36)
		if p.sim.Keys&(1<<i) != 0 {
			image, tint = cmp.Or(column.pressed, column.key), column.tint
		}
		height := column.width * 0.8
		if image != nil {
			height = column.width * float64(image.Height) / float64(image.Width)
		}
		y := 720 - height/2
		if direction < 0 {
			y = height / 2
		}
		p.artSprite(image, centres[i], y, column.width, direction*height, p.pixel, tint)
	}
}

func maniaNoteGeometry(image *texture.TextureRegion, noteWidth, anchorY, direction float64) (centerY, signedHeight float64) {
	height := 15.0
	if image != nil {
		height = noteWidth * float64(image.Height) / float64(image.Width)
	}
	signedHeight = direction * height
	return anchorY - signedHeight/2, signedHeight
}

func nativeSpriteVisible(y, height float64) bool {
	half := math.Abs(height) / 2
	return y+half > 0 && y-half < 720
}

func catchPlayfield(width float64) (span, plateY, travel float64) {
	const height = 720.
	gameScale := min(width/1024, height/768)
	span = 1024 * 0.8 * gameScale
	objectScale := span / 512
	plateY = (height-768*gameScale)/2 + (768*0.15+768*0.8)*gameScale - 44*objectScale
	return span, plateY, 440 * objectScale
}

func (p *KeysFruitPlayer) drawCatch(width, now float64) float64 {
	span, plateY, travel := catchPlayfield(width)
	origin := (width - span) / 2
	scale := span / 512
	csScale := p.session.Chart.CatchWidth / (106.75 * 0.8)
	preempt := p.session.Chart.Metadata.Diff.Preempt
	if p.session.Mods.Easy {
		preempt = difficulty.DifficultyRate(p.session.Chart.Metadata.Diff.GetBaseAR()*0.5, 1800, 1200, 450)
	}
	objects := p.session.Chart.Objects
	latest := now
	for p.firstVisible < len(objects) && objects[p.firstVisible].Time < now {
		p.firstVisible++
	}
	for i := p.firstVisible; i < len(objects); i++ {
		o := objects[i]
		if o.Time > now+preempt {
			break
		}
		if p.sim.States[i].Head != keysfruit.Pending || o.Time < now {
			continue
		}
		x, y := origin+o.X*scale, plateY-(o.Time-now)*travel/preempt
		var image, overlay *texture.TextureRegion
		size, artScale := 128.0, 0.5*csScale*scale
		tint := color.NewRGB(0.95, 0.40, 0.55)
		angle := (float64((i*7919)%101)/100 - 0.5) * (40 * math.Pi / 180)
		switch o.Kind {
		case keysfruit.Fruit:
			j := i % len(p.catch.fruits)
			image, overlay = p.catch.fruits[j], p.catch.overlays[j]
		case keysfruit.Droplet, keysfruit.TinyDroplet:
			size, tint = 64, color.NewRGB(0.35, 0.72, 1)
			artScale *= 0.8
			angle += 4 * math.Pi * (now - o.Time) / (preempt + 2000)
			image, overlay = p.catch.droplet, p.catch.dropletOverlay
			if o.Kind == keysfruit.TinyDroplet {
				artScale *= 0.5
			}
		case keysfruit.Banana:
			size, tint = 96, color.NewRGB(1, 0.81, 0.25)
			artScale *= 0.75
			image, overlay = p.catch.banana, p.catch.bananaOverlay
		}
		visible := false
		if image != nil {
			w, h := catchFruitSize(image, artScale)
			if o.HyperTarget >= 0 {
				p.rotatedSprite(*image, x, y, w*1.2, h*1.2, angle, p.catch.hyperFruit)
				visible = catchFruitVisible(y, w*1.2, h*1.2, angle)
			}
			p.rotatedSprite(*image, x, y, w, h, angle, taikoWhite)
			visible = visible || catchFruitVisible(y, w, h, angle)
		} else {
			if o.HyperTarget >= 0 {
				p.sprite(p.disc, x, y, size*artScale+6, size*artScale+6, p.catch.hyperFruit)
				visible = nativeSpriteVisible(y, size*artScale+6)
			}
			p.sprite(p.disc, x, y, size*artScale, size*artScale, tint)
			visible = visible || nativeSpriteVisible(y, size*artScale)
		}
		if overlay != nil {
			w, h := catchFruitSize(overlay, artScale)
			p.rotatedSprite(*overlay, x, y, w, h, angle, taikoWhite)
			visible = visible || catchFruitVisible(y, w, h, angle)
		}
		if visible {
			latest = max(latest, o.Time)
		}
	}
	catcher := p.catch.idle
	if p.sim.Score.Last == keysfruit.Miss && now-p.sim.Score.LastTime < 300 {
		catcher = p.catch.fail
	} else if p.session.Chart.Metadata.Timings.GetPointAt(now).Kiai {
		catcher = p.catch.kiai
	}
	p.drawCatcher(catcher, origin, plateY, scale, csScale, now)
	return latest
}

func catchFruitVisible(y, width, height, angle float64) bool {
	if y >= 0 && y <= 720 {
		return true
	}
	sin, cos := math.Sincos(angle)
	return nativeSpriteVisible(y, math.Abs(sin)*width+math.Abs(cos)*height)
}

func catchFruitSize(image *texture.TextureRegion, scale float64) (float64, float64) {
	w, h := float64(image.Width), float64(image.Height)
	scale *= min(1, 160/max(w, h))
	return w * scale, h * scale
}
