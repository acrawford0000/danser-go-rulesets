package states

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
	"github.com/wieku/danser-go/framework/platform/gcontext"
)

type replayPlayback interface {
	ReplayBounds() (float64, float64)
	ReplayPosition() float64
	ReplayPaused() bool
	ReplayTimings() *objects.Timings
	SetReplayPaused(bool)
	SeekReplay(float64)
}

type replayPreviewer interface{ PreviewReplay(*float64) }
type replayMissSource interface{ ReplayMisses() []float64 }
type replayTimingOffset interface{ ReplayTimingOffset() float64 }
type replayVisibleNotes interface{ ReplayVisibleEnd() float64 }

const (
	replayHeight    = 720.0
	replayPanel     = replayHeight - 80
	replayInset     = 22.0
	replayWheelStep = 500.0 // Chart milliseconds per wheel notch.
)

// ReplayTimeline coalesces an entire pointer drag into one seek.
type ReplayTimeline struct {
	player                             replayPlayback
	previewer                          replayPreviewer
	missSource                         replayMissSource
	start, end, target                 float64
	visible, dragging, pending, toggle bool
	playingBeforeDrag, released        bool
	batch                              *batch.QuadBatch
	font                               *font.Font
	pixel                              texture.TextureRegion
	misses                             []float64
}

func NewReplayTimeline(state State) *ReplayTimeline {
	player, ok := state.(replayPlayback)
	if !ok {
		return nil
	}
	start, end := player.ReplayBounds()
	if !(end > start) || math.IsInf(end, 0) {
		return nil
	}
	previewer, _ := state.(replayPreviewer)
	missSource, _ := state.(replayMissSource)
	return &ReplayTimeline{player: player, previewer: previewer, missSource: missSource, start: start, end: end}
}

func replayBindings() (play, back, forward string) {
	if b := settings.Input.Replay; b != nil {
		return b.PlayPause, b.PreviousBeat, b.NextBeat
	}
	return "SPACE", "LEFT", "RIGHT"
}

func (t *ReplayTimeline) HandleKey(e gcontext.KeyEvent) bool {
	if e.Name == "" || e.Mod&(sdl.KMOD_CTRL|sdl.KMOD_ALT|sdl.KMOD_GUI) != 0 ||
		e.Name == "ESCAPE" || e.Name == "F11" || strings.EqualFold(e.Name, settings.Input.ScreenshotKey) {
		return false
	}
	play, back, forward := replayBindings()
	switch {
	case strings.EqualFold(e.Name, play):
		if e.Action == gcontext.Press && !t.dragging {
			t.toggle = !t.toggle
		}
	case strings.EqualFold(e.Name, back):
		if !t.dragging && (e.Action == gcontext.Press || e.Action == gcontext.Repeat) {
			t.step(false)
		}
	case strings.EqualFold(e.Name, forward):
		if !t.dragging && (e.Action == gcontext.Press || e.Action == gcontext.Repeat) {
			t.step(true)
		}
	default:
		return false
	}
	return true
}

func (t *ReplayTimeline) step(forward bool) {
	offset := 0.0
	if timing, ok := t.player.(replayTimingOffset); ok {
		offset = timing.ReplayTimingOffset()
	}
	t.queue(t.player.ReplayTimings().StepBeat(t.seekPosition()-offset, forward) + offset)
}

func (t *ReplayTimeline) seekPosition() float64 {
	if t.pending {
		return t.target
	}
	return min(t.end, max(t.start, t.player.ReplayPosition()))
}

func (t *ReplayTimeline) queue(at float64) {
	target := min(t.end, max(t.start, at))
	if target != t.seekPosition() {
		t.target, t.pending = target, true
	}
}

func (t *ReplayTimeline) tabTop() float64 {
	if t.visible {
		return replayPanel - 24
	}
	return replayHeight - 24
}

func (t *ReplayTimeline) MouseButton(x, y, width float64, down bool) {
	if !down {
		if t.dragging {
			t.updateDrag(x, width)
			t.endDrag(true)
		}
		return
	}
	if x >= 12 && x <= 155 && y >= t.tabTop() && y <= t.tabTop()+24 {
		t.visible = !t.visible
		return
	}
	if !t.visible || t.dragging {
		return
	}
	switch {
	case y >= replayPanel+8 && y <= replayPanel+38:
		switch {
		case x >= 16 && x <= 99:
			t.toggle = !t.toggle
		case x >= 107 && x <= 184:
			t.step(false)
		case x >= 192 && x <= 269:
			t.step(true)
		}
	case x >= replayInset-8 && x <= width-replayInset+8 && y >= replayPanel+45 && y <= replayHeight:
		t.dragging = true
		t.pending = false
		if !t.released {
			t.playingBeforeDrag = !t.player.ReplayPaused()
			if t.playingBeforeDrag {
				t.player.SetReplayPaused(true)
			}
		}
		t.released = false
		t.updateDrag(x, width)
	}
}

func (t *ReplayTimeline) endDrag(commit bool) {
	if commit {
		t.queue(t.target)
	}
	t.dragging, t.released = false, true
	if t.previewer != nil {
		t.previewer.PreviewReplay(nil)
	}
}

func (t *ReplayTimeline) updateDrag(x, width float64) {
	ratio := min(1, max(0, (x-replayInset)/max(1, width-2*replayInset)))
	t.target = t.start + ratio*(t.end-t.start)
	if t.previewer != nil {
		t.previewer.PreviewReplay(&t.target)
	}
}

func (t *ReplayTimeline) Scroll(y, amount float64) {
	if !t.visible || y < replayPanel || y > replayHeight || amount == 0 || t.dragging {
		return
	}
	t.queue(t.seekPosition() - amount*replayWheelStep)
}

func (t *ReplayTimeline) OwnsScroll(x, y float64) bool {
	return t.dragging || t.visible && y >= replayPanel && y <= replayHeight ||
		x >= 12 && x <= 155 && y >= t.tabTop() && y <= t.tabTop()+24
}

func (t *ReplayTimeline) UpdateInput(x, width float64, leftDown, focused bool) {
	if !t.dragging {
		return
	}
	if !focused {
		t.endDrag(false)
		return
	}
	t.updateDrag(x, width)
	if !leftDown {
		t.endDrag(true)
	}
}

// ApplyInput applies at most one seek per frame, before playback updates.
func (t *ReplayTimeline) ApplyInput() bool {
	discontinuity := false
	if t.pending && !t.dragging {
		t.player.SeekReplay(t.target)
		t.pending = false
		discontinuity = true
	}
	if t.released {
		t.released = false
		if t.playingBeforeDrag && t.player.ReplayPosition() < t.end {
			t.player.SetReplayPaused(false)
		}
		discontinuity = true
	}
	if t.toggle && !t.dragging {
		t.toggle = false
		paused := t.player.ReplayPaused()
		if paused && t.player.ReplayPosition() >= t.end {
			t.player.SeekReplay(t.start)
		}
		t.player.SetReplayPaused(!paused)
		discontinuity = true
	}
	return discontinuity
}

func (t *ReplayTimeline) Draw() {
	if t.batch == nil {
		t.batch = batch.NewQuadBatch()
		t.font = font.GetFont("Quicksand Bold")
		pixel := texture.NewTextureSingle(1, 1, 0)
		pixel.SetData(0, 0, 1, 1, []byte{255, 255, 255, 255})
		t.pixel = pixel.GetRegion()
	}
	width := replayHeight * settings.Graphics.GetAspectRatio()
	at := min(t.end, max(t.start, t.player.ReplayPosition()))
	if t.dragging {
		at = t.target
	}
	if t.visible && t.missSource != nil && !t.dragging {
		t.misses = t.missSource.ReplayMisses()
	}
	t.batch.Begin()
	t.batch.ResetTransform()
	t.batch.SetCamera(mgl32.Ortho(0, float32(width), replayHeight, 0, -1, 1))
	label := "Replay timeline ^"
	if t.visible {
		label = "Replay timeline v"
	}
	t.button(12, t.tabTop(), 143, 24, label)
	if t.visible {
		t.drawPanel(width, at)
	}
	t.batch.End()
}

func (t *ReplayTimeline) drawPanel(width, at float64) {
	t.rect(0, replayPanel, width, replayHeight-replayPanel, color.NewRGBA(0.035, 0.054, 0.09, 0.96))
	t.rect(0, replayPanel, width, 1, color.NewRGB(0.29, 0.37, 0.52))
	label := "Pause"
	if t.player.ReplayPaused() {
		label = "Play"
	}
	t.button(16, replayPanel+8, 83, 30, label)
	t.button(107, replayPanel+8, 77, 30, "-1 beat")
	t.button(192, replayPanel+8, 77, 30, "+1 beat")
	t.text(286, replayPanel+23, vector.CentreLeft, 14, replayTime(at-t.start)+" / "+replayTime(t.end-t.start))
	if width > 590 {
		t.text(width-16, replayPanel+23, vector.CentreRight, 12, "Scroll to seek")
	}
	t.drawRail(width, at)
}

func (t *ReplayTimeline) drawRail(width, at float64) {
	const y = replayPanel + 61
	w := width - 2*replayInset
	span := t.end - t.start
	x := func(value float64) float64 { return replayInset + w*(value-t.start)/span }
	t.rect(replayInset, y-2, w, 4, color.NewRGB(0.29, 0.37, 0.52))
	playhead := x(at)
	if notes, ok := t.player.(replayVisibleNotes); ok && (!t.dragging || t.previewer != nil) {
		visibleEnd := min(t.end, notes.ReplayVisibleEnd())
		if visibleEnd > at {
			t.rect(playhead, y-5, x(visibleEnd)-playhead, 10, color.NewRGB(0.29, 0.49, 0.78))
		}
	}
	t.rect(replayInset, y-2, playhead-replayInset, 4, color.NewRGB(0.42, 0.68, 1))
	t.rect(playhead-2, y-8, 4, 16, color.NewRGB(0.82, 0.91, 1))
	misses := t.misses
	gap := 6 * span / max(1, w)
	tint := color.NewRGB(1, 0.42, 0.40)
	for i := sort.SearchFloat64s(misses, t.start); i < len(misses) && misses[i] <= t.end; {
		ms := misses[i]
		pos := vector.NewVec2d(x(ms), y-9)
		size := vector.NewVec2d(7, 1.6)
		t.batch.DrawStObject(pos, vector.Centre, size, false, false, math.Pi/4, tint, false, t.pixel)
		t.batch.DrawStObject(pos, vector.Centre, size, false, false, -math.Pi/4, tint, false, t.pixel)
		i += 1 + sort.SearchFloat64s(misses[i+1:], ms+gap)
	}
}

func (t *ReplayTimeline) button(x, y, w, h float64, label string) {
	t.rect(x, y, w, h, color.NewRGB(0.15, 0.21, 0.33))
	t.text(x+w/2, y+h/2, vector.Centre, 14, label)
}

func (t *ReplayTimeline) text(x, y float64, origin vector.Vector2d, size float64, label string) {
	t.font.DrawOriginRotationColor(t.batch, x, y, origin, size, 0, false, taikoWhite, label)
}

func (t *ReplayTimeline) rect(x, y, w, h float64, tint color.Color) {
	if w > 0 {
		t.batch.DrawStObject(vector.NewVec2d(x+w/2, y+h/2), vector.Centre, vector.NewVec2d(w, h), false, false, 0, tint, false, t.pixel)
	}
}

func replayTime(ms float64) string {
	seconds := int(max(0, ms) / 1000)
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func startReplayAudio(track bass.ITrack, at float64) {
	if at < 0 || at >= track.GetLength()*1000 {
		track.Stop()
		return
	}
	if track.GetState() == bass.MusicStopped {
		track.Stop()
		track.Play()
		track.SetPosition(at / 1000)
	} else {
		track.SetPosition(at / 1000)
		track.Resume()
	}
}
