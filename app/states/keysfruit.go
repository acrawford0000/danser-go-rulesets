package states

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/wieku/danser-go/app/audio"
	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/app/rulesets/keysfruit"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/app/utils"
	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/frame"
	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/platform/gcontext"
)

type KeysFruitPlayer struct {
	session                   *keysfruit.Session
	sim                       *keysfruit.Simulation
	track                     *bass.TrackBass
	clock                     songClock
	frameTime                 frame.Counter
	time, start, end          float64
	started, paused, finished bool
	liveKeys                  map[string]uint16
	heldKeys                  uint16
	inputOffset               int
	batch                     *batch.QuadBatch
	font                      *font.Font
	pixel, disc               texture.TextureRegion
	background                *texture.TextureSingle
	namedSamples              map[string]*bass.Sample
	mania                     maniaArt
	catch                     catchArt
	firstVisible              int
	performance               lazer.Performance
	performanceAvailable      bool
	performanceUpdate         <-chan lazer.Performance
	cancelPerformance         context.CancelFunc
	replayMisses              []float64
	missesReady               bool
}

func NewKeysFruitPlayer(session *keysfruit.Session) (*KeysFruitPlayer, error) {
	chart := session.Chart
	b := chart.Metadata
	path, err := b.GetAudioFile()
	if err != nil {
		return nil, fmt.Errorf("find beatmap audio %q: %w", b.Audio, err)
	}
	track := bass.NewTrack(path)
	if track == nil {
		return nil, fmt.Errorf("could not open beatmap audio %q", b.Audio)
	}
	start := max(0, settings.START*1000)
	if settings.SKIP || settings.Gameplay.AlwaysSkipIntro {
		start = max(start, chart.Objects[0].Time-2000)
	}
	end := min(float64(b.Length)+1100, settings.END*1000)
	if !(start < end) || !(settings.SPEED > 0) || math.IsInf(settings.SPEED, 0) {
		return nil, fmt.Errorf("invalid playback range or speed")
	}
	p := &KeysFruitPlayer{session: session, track: track, start: start, time: start, end: end}
	if session.Replay == nil {
		if chart.Keys > 0 {
			p.inputOffset = settings.Input.Mania.Offset
		} else {
			p.inputOffset = settings.Input.Catch.Offset
		}
		p.liveKeys, err = nativeBindings(chart.Keys)
		if err != nil {
			return nil, err
		}
	}
	pixel := texture.NewTextureSingle(1, 1, 0)
	pixel.SetData(0, 0, 1, 1, []byte{255, 255, 255, 255})
	p.pixel, p.disc = pixel.GetRegion(), makeTaikoDisc()
	p.batch, p.font = batch.NewQuadBatch(), font.GetFont("Quicksand Bold")
	if bg, err := b.GetRelatedFile(b.Bg); err == nil {
		p.background, _ = utils.LoadTexture(bg)
	}
	p.loadArt()
	audio.LoadSamples()
	b.LoadCustomSamples()
	p.namedSamples = make(map[string]*bass.Sample)
	if !settings.Audio.IgnoreBeatmapSamples {
		for _, obj := range chart.Objects {
			name := obj.Sample.Info.Filename
			if name == "" {
				continue
			}
			if _, loaded := p.namedSamples[name]; !loaded {
				if path, err := b.GetRelatedFile(name); err == nil {
					p.namedSamples[name] = bass.LoadSample(path)
				} else {
					p.namedSamples[name] = nil
				}
			}
		}
	}
	track.SetTempo(settings.SPEED)
	track.SetPitch(settings.PITCH)
	p.resetSimulation()
	p.loadOfficialPerformance()
	mode := "Catch"
	if chart.Keys > 0 {
		mode = fmt.Sprintf("Mania %dK", chart.Keys)
	}
	log.Printf("Playing %s: %s - %s [%s]", mode, b.Artist, b.Name, b.Difficulty)
	return p, nil
}

func nativeBindings(keys int) (map[string]uint16, error) {
	bindings := []string{settings.Input.Catch.Left, settings.Input.Catch.Right, settings.Input.Catch.Dash}
	if keys > 0 {
		bindings = strings.Split(settings.Input.Mania.Bindings(keys), ",")
		if len(bindings) != keys {
			return nil, fmt.Errorf("Mania %dK requires %d bindings", keys, keys)
		}
	}
	used := make(map[string]uint16)
	reserved := []string{"ESCAPE", "F10", strings.ToUpper(settings.Input.RestartKey), strings.ToUpper(settings.Input.ScreenshotKey)}
	for i, key := range bindings {
		key = strings.ToUpper(strings.TrimSpace(key))
		if key == "LEFT SHIFT" {
			key = "LSHIFT"
		}
		if key == "RIGHT SHIFT" {
			key = "RSHIFT"
		}
		if key == "SEMICOLON" {
			key = ";"
		}
		if key == "" || used[key] != 0 || slices.Contains(reserved, key) {
			return nil, fmt.Errorf("invalid or repeated gameplay binding %q", key)
		}
		used[key] = 1 << i
	}
	return used, nil
}

func (p *KeysFruitPlayer) resetSimulation() {
	if p.cancelPerformance != nil {
		p.cancelPerformance()
		p.cancelPerformance = nil
	}
	p.performance.PP = nil
	p.performanceUpdate = nil
	p.sim = keysfruit.NewSimulation(p.session, p.start)
	p.time, p.clock, p.started, p.paused, p.finished = p.start, songClock{}, false, false, false
	p.heldKeys = 0
	p.firstVisible = 0
}

func (p *KeysFruitPlayer) chartTime() float64 {
	return adjustedSongTime(p.time, settings.SPEED, p.inputOffset, p.session.Replay == nil)
}

func (p *KeysFruitPlayer) Update(delta float64) bool {
	select {
	case result := <-p.performanceUpdate:
		p.performance, p.performanceAvailable, p.performanceUpdate = result, true, nil
	default:
	}
	if !settings.RECORD && delta > 0 {
		p.frameTime.PutSample(delta)
	}
	if p.finished || p.paused {
		return p.finished
	}
	if !p.started {
		p.sim.Advance(math.Nextafter(p.chartTime(), math.Inf(-1)))
		p.sim.OnHit = p.playSample
		p.track.Play()
		p.track.SetPosition(p.start / 1000)
		p.started = true
		if p.session.Replay == nil && p.heldKeys != 0 {
			p.sim.SetKeys(p.chartTime(), p.heldKeys)
		}
	}
	target := p.time + delta*settings.SPEED
	if !settings.RECORD && p.track.GetState() == bass.MusicPlaying {
		target = p.clock.update(p.time, p.track.GetPosition()*1000, delta*settings.SPEED)
	}
	p.time = min(p.end, target)
	p.sim.Advance(p.chartTime())
	if p.time >= p.end {
		p.track.Stop()
		p.finished = true
		score := p.sim.Score
		log.Printf("Judgements: %d perfect, %d great, %d good, %d ok, %d meh, %d miss, %d bonus, max combo %d, accuracy %.2f%%", score.Counts[1], score.Counts[2], score.Counts[3], score.Counts[4], score.Counts[5], score.Counts[6], score.Bonus, score.MaxCombo, score.Accuracy()*100)
		if p.session.Replay == nil && p.start <= p.session.Chart.Objects[0].Time && p.end >= float64(p.session.Chart.Metadata.Length)+220 {
			p.calculateLivePP(score)
		}
	}
	return p.finished
}

func (p *KeysFruitPlayer) ReplayBounds() (float64, float64) {
	if p.session.Replay == nil || settings.RECORD {
		return 0, 0
	}
	return max(0, settings.START*1000), p.end
}

func (p *KeysFruitPlayer) ReplayPosition() float64 { return p.time }
func (p *KeysFruitPlayer) ReplayPaused() bool      { return p.paused || p.finished }
func (p *KeysFruitPlayer) ReplayTimings() *objects.Timings {
	return p.session.Chart.Metadata.Timings
}

func (p *KeysFruitPlayer) ReplayTimingOffset() float64 { return float64(settings.LOCALOFFSET) }

func (p *KeysFruitPlayer) ReplayMisses() []float64 {
	if !p.missesReady {
		p.missesReady = true
		sim := keysfruit.NewSimulation(p.session, p.start)
		last := 0.0
		for _, object := range p.session.Chart.Objects {
			last = max(last, object.End)
		}
		sim.Advance(last + 2000)
		offset := float64(settings.LOCALOFFSET)
		for i, object := range p.session.Chart.Objects {
			if object.Kind == keysfruit.Banana {
				continue
			}
			if sim.States[i].Head == keysfruit.Miss {
				p.replayMisses = append(p.replayMisses, object.Time+offset)
			}
			if sim.States[i].Tail == keysfruit.Miss {
				p.replayMisses = append(p.replayMisses, object.End+offset)
			}
		}
		slices.Sort(p.replayMisses)
	}
	return p.replayMisses
}

func (p *KeysFruitPlayer) SetReplayPaused(paused bool) {
	p.paused = paused
	if paused {
		p.track.Pause()
	} else if p.started && !p.finished {
		startReplayAudio(p.track, p.time)
		p.clock.seek(p.time)
	}
}

func (p *KeysFruitPlayer) SeekReplay(at float64) {
	wasPaused := p.ReplayPaused()
	p.track.Pause()
	bass.StopLoops()
	if !p.started || at < p.time {
		p.sim = keysfruit.NewSimulation(p.session, at)
		p.firstVisible = 0
	}
	p.time, p.started, p.paused, p.finished = at, true, wasPaused, false
	p.sim.OnHit = nil
	p.sim.Advance(p.chartTime())
	p.sim.OnHit = p.playSample
	if !p.paused {
		startReplayAudio(p.track, p.time)
	}
	p.clock.seek(p.time)
}

func (p *KeysFruitPlayer) playSample(index int, tail bool) {
	o := p.session.Chart.Objects[index]
	set := p.session.Chart.Metadata.Timings
	at := o.Time
	if tail {
		at = o.End
	}
	point := set.GetPointAt(at + 5)
	info := o.Sample.Info
	bank := cmp.Or(info.SampleSet, point.SampleSet, set.BaseSet)
	custom := cmp.Or(info.CustomIndex, point.SampleIndex)
	volume := cmp.Or(info.CustomVolume, point.SampleVolume)
	x := o.X
	if keys := p.session.Chart.Keys; keys > 0 {
		x = (o.X + 0.5) * 512 / float64(keys)
	}
	if sample := p.namedSamples[info.Filename]; sample != nil && !settings.Audio.IgnoreBeatmapSamples {
		if settings.Audio.IgnoreBeatmapSampleVolume {
			volume = 1
		}
		balance := max(-1, min(1, (x-256)/512*settings.Audio.HitsoundPositionMultiplier))
		sample.PlayRVPos(max(0.05, volume), balance)
		return
	}
	if o.Kind == keysfruit.Droplet {
		audio.PlaySliderTick(bank, custom, volume, int64(index), x)
	} else if p.session.Chart.Keys > 0 {
		audio.PlayUnlayeredSample(bank, info.AdditionSet, o.Sample.Sample, custom, volume, int64(index), x)
	} else {
		audio.PlaySample(bank, info.AdditionSet, o.Sample.Sample, custom, volume, int64(index), x)
	}
}

func (p *KeysFruitPlayer) HandleKey(event gcontext.KeyEvent) bool {
	if p.session.Replay != nil {
		return false
	}
	name := strings.ToUpper(event.Name)
	if event.Action == gcontext.Press {
		switch name {
		case strings.ToUpper(settings.Input.RestartKey):
			p.track.Stop()
			p.resetSimulation()
			return true
		case "F10":
			if p.started && !p.finished {
				p.paused = !p.paused
				if p.paused {
					p.track.Pause()
				} else {
					p.clock = songClock{}
					p.sim.SetKeys(p.chartTime(), p.heldKeys)
					p.track.Resume()
				}
			}
			return true
		}
	}
	mask := p.liveKeys[name]
	if mask == 0 {
		return false
	}
	switch event.Action {
	case gcontext.Press:
		p.heldKeys |= mask
	case gcontext.Release:
		p.heldKeys &^= mask
	}
	if p.started && !p.paused && !p.finished {
		at := p.chartTime()
		if p.track.GetState() == bass.MusicPlaying {
			raw := p.clock.keyPosition(event, p.time, p.track.GetPosition()*1000, settings.SPEED)
			at = max(at, adjustedSongTime(raw, settings.SPEED, p.inputOffset, true))
		}
		p.sim.SetKeys(at, p.heldKeys)
	}
	return true
}

func (p *KeysFruitPlayer) Show() {}
func (p *KeysFruitPlayer) Hide() {}
func (p *KeysFruitPlayer) Dispose() {
	if p.cancelPerformance != nil {
		p.cancelPerformance()
	}
	p.track.Stop()
}
func (p *KeysFruitPlayer) GetTime() float64        { return p.time }
func (p *KeysFruitPlayer) GetTimeOffset() float64  { return p.time - p.start }
func (p *KeysFruitPlayer) GetRunningTime() float64 { return p.end - p.start }
