package states

import (
	"context"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"slices"

	"github.com/wieku/danser-go/app/audio"
	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/app/utils"
	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/files"
	"github.com/wieku/danser-go/framework/frame"
	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/shape"
	"github.com/wieku/danser-go/framework/graphics/texture"
)

type TaikoPlayer struct {
	liveKeys                                            map[string]taiko.DrumAction
	liveHeld                                            taiko.DrumAction
	paused                                              bool
	hudPerformance                                      taiko.Performance
	officialPerformance                                 *lazer.Performance
	livePerformance                                     *taiko.LivePerformance
	hudRankedStatus                                     string
	hudImages                                           map[string]*texture.TextureRegion
	hudDensity                                          [200]float64
	hudShapes                                           *shape.Renderer
	hudAssets                                           skin.LazerHUDAssets
	hudRank                                             skin.LazerRank
	hudRankShown, hudRankAudible                        bool
	hudAnimation                                        taikoHUDAnimation
	lastObjectEnd                                       float64
	regularObjectCount                                  int
	replay                                              *taiko.Replay
	sim                                                 *taiko.Simulation
	track                                               *bass.TrackBass
	clock                                               songClock
	frameTime                                           frame.Counter
	time, start, end                                    float64
	started, finished                                   bool
	lastPress                                           [4]float64
	firstPress                                          [4]float64
	pressCounts                                         [4]int
	recentClicks                                        [64]float64
	clicksSeen                                          int
	drums                                               *audio.TaikoDrums
	hitSounds                                           []audio.HitSoundInfo
	batch                                               *batch.QuadBatch
	font                                                *font.Font
	scoreFont, comboFont                                *font.Font
	keyFont                                             *font.Font
	keyTexture                                          *texture.TextureRegion
	healthBackground                                    *texture.TextureRegion
	healthFill                                          []*texture.TextureRegion
	healthFrameTime                                     float64
	hudLayout                                           []skin.LazerComponent
	playfieldLayout                                     []skin.LazerComponent
	hudTree                                             skin.LazerHUD
	playfieldTree                                       skin.LazerHUD
	pixel, disc                                         texture.TextureRegion
	background                                          *texture.TextureSingle
	bar, barLeft, drumInner, drumOuter, note, overlay   *texture.TextureRegion
	barGlow, barLine, receptorRing, bigNote, bigOverlay *texture.TextureRegion
	legacySkinVersion                                   float64
	judgements                                          [4]*texture.TextureRegion
	scrollRates                                         []float64
	noteEndPrefix                                       []float64
	minScrollRate                                       float64
	replayPreview                                       *float64
	replayVisibleEnd                                    float64
	replayMisses                                        []float64
	missesReady                                         bool
}

func NewTaikoPlayer(replay *taiko.Replay) (*TaikoPlayer, error) {
	sim, err := taiko.NewSimulation(replay)
	if err != nil {
		return nil, err
	}
	mapDir, err := filepath.Abs(filepath.Dir(replay.BeatmapPath))
	if err != nil {
		return nil, fmt.Errorf("resolve Taiko beatmap folder: %w", err)
	}
	metadata := replay.Map.Metadata
	start := max(0, settings.START*1000)
	if settings.SKIP || settings.Gameplay.AlwaysSkipIntro {
		start = max(start, replay.Map.Notes[0].StartTime-2000)
	}
	end := min(float64(metadata.Length)+1100, settings.END*1000)
	if start >= end || math.IsNaN(start) || math.IsNaN(end) {
		return nil, fmt.Errorf("Taiko playback start must be before the end of the selected section")
	}
	if settings.SPEED <= 0 || math.IsNaN(settings.SPEED) || math.IsInf(settings.SPEED, 0) {
		return nil, fmt.Errorf("Taiko playback speed must be finite and positive")
	}
	media := replay.Media
	if media == nil {
		media, err = files.NewFileMap(mapDir)
		if err != nil {
			return nil, fmt.Errorf("read Taiko beatmap folder: %w", err)
		}
	}
	audioPath, err := media.GetFile(metadata.Audio)
	if err != nil {
		return nil, fmt.Errorf("could not find beatmap audio %q next to %q", metadata.Audio, replay.BeatmapPath)
	}
	track := bass.NewTrack(audioPath)
	if track == nil {
		return nil, fmt.Errorf("could not open beatmap audio %q next to %q", metadata.Audio, replay.BeatmapPath)
	}
	p := &TaikoPlayer{replay: replay, sim: sim, track: track, time: start, start: start, end: end}
	if replay.Live {
		replay.Header.Username = settings.Gameplay.PlayUsername
		if p.liveKeys, err = taikoKeyBindings(); err != nil {
			return nil, err
		}
	}
	p.batch = batch.NewQuadBatch()
	p.hudShapes = shape.NewRendererSize(256)
	p.font = font.GetFont("Quicksand Bold")
	p.scoreFont = skin.GetFont("score")
	p.comboFont = skin.GetFont("combo")
	for _, note := range replay.Map.Notes {
		p.lastObjectEnd = max(p.lastObjectEnd, note.EndTime)
		if note.Kind == beatmap.TaikoCentre || note.Kind == beatmap.TaikoRim {
			p.regularObjectCount++
		}
	}
	request := lazer.PerformanceRequest{Mode: "taiko", Beatmap: replay.BeatmapPath, Mods: replay.Mods.Official}
	if !replay.Live {
		request.ReplayStatistics(replay.Header)
	}
	if perf, err := lazer.CalculatePerformance(context.Background(), settings.General.GetLazerInstallDir(), request); err == nil {
		p.officialPerformance = &perf
		log.Printf("osu!lazer taiko difficulty: %.6f stars; %.6f SS PP", perf.Stars, perf.MaxPP)
		if perf.PP != nil {
			log.Printf("osu!lazer taiko replay performance: %.6f PP", *perf.PP)
		}
	} else {
		log.Println(err)
	}
	p.loadLazerSkin()
	p.bindHUDAnimation()
	pixel := texture.NewTextureSingle(1, 1, 0)
	pixel.SetData(0, 0, 1, 1, []byte{255, 255, 255, 255})
	p.pixel = pixel.GetRegion()
	p.disc = makeTaikoDisc()
	if backgroundPath, err := media.GetFile(metadata.Bg); err == nil {
		p.background, _ = utils.LoadTexture(backgroundPath)
	}
	track.SetTempo(settings.SPEED)
	track.SetPitch(settings.PITCH)
	p.bar = skin.GetTexture("taiko-bar-right")
	p.barGlow = skin.GetTexture("taiko-bar-right-glow")
	p.barLine = skin.GetTexture("taiko-barline")
	p.barLeft = skin.GetTexture("taiko-bar-left")
	p.drumInner = skin.GetTexture("taiko-drum-inner")
	p.drumOuter = skin.GetTexture("taiko-drum-outer")
	p.note = skin.GetTexture("taikohitcircle")
	p.overlay = skin.GetTexture("taikohitcircleoverlay")
	p.bigNote = skin.GetTexture("taikobigcircle")
	p.bigOverlay = skin.GetTexture("taikobigcircleoverlay")
	if p.bigNote != nil {
		p.receptorRing = skin.GetTexture("approachcircle")
	}
	p.legacySkinVersion = skin.GetInfo().Version
	p.judgements[taiko.Great] = skin.GetTexture("taiko-hit300")
	p.judgements[taiko.OK] = skin.GetTexture("taiko-hit100")
	p.judgements[taiko.Miss] = skin.GetTexture("taiko-hit0")
	p.drums = audio.NewTaikoDrums(media)
	p.hitSounds = make([]audio.HitSoundInfo, len(replay.Map.Notes))
	p.scrollRates = make([]float64, len(replay.Map.Notes))
	p.noteEndPrefix = make([]float64, len(replay.Map.Notes))
	p.minScrollRate = math.Inf(1)
	maxEnd := math.Inf(-1)
	for i, note := range replay.Map.Notes {
		maxEnd = max(maxEnd, note.EndTime)
		p.noteEndPrefix[i] = maxEnd
		point := metadata.Timings.GetPointAt(note.StartTime)
		samplePoint := metadata.Timings.GetPointAt(note.StartTime + 6)
		info := objects.ParseHitSoundInfo(note.HitSample)
		if note.HitSound&(2|4|8) == 0 {
			info.AdditionSet = 0
		}
		if info.SampleSet == 0 {
			info.SampleSet = samplePoint.SampleSet
			if info.SampleSet == 0 {
				info.SampleSet = metadata.Timings.BaseSet
			}
		}
		if info.CustomIndex == 0 {
			info.CustomIndex = samplePoint.SampleIndex
		}
		if info.CustomVolume == 0 {
			info.CustomVolume = samplePoint.SampleVolume
		}
		p.hitSounds[i] = info
		p.scrollRates[i] = min(4, max(0.2, 400/point.GetBaseBeatLength()*point.GetRatioLazer()))
		if replay.Mods.Easy {
			p.scrollRates[i] *= 0.8
		}
		if replay.Mods.HardRock {
			p.scrollRates[i] *= 1.4 * 4 / 3
		}
		p.minScrollRate = min(p.minScrollRate, p.scrollRates[i])
	}
	for i := range p.lastPress {
		p.lastPress[i] = math.Inf(-1)
	}
	if replay.Live {
		log.Printf("Playing Taiko live: %s - %s [%s]", metadata.Artist, metadata.Name, metadata.Difficulty)
	} else {
		log.Printf("Playing Taiko replay: %s - %s [%s]", metadata.Artist, metadata.Name, metadata.Difficulty)
	}
	log.Printf("Taiko skin: %s (note %t, lane %t, drum %t)", skin.CurrentSkin, p.note != nil, p.bar != nil, p.drumInner != nil || p.drumOuter != nil)
	return p, nil
}

func (p *TaikoPlayer) Show() {}
func (p *TaikoPlayer) Hide() {}
func (p *TaikoPlayer) Dispose() {
	if p.livePerformance != nil {
		p.livePerformance.Close()
	}
	p.track.Stop()
}
func (p *TaikoPlayer) GetTime() float64        { return p.time }
func (p *TaikoPlayer) GetTimeOffset() float64  { return p.time - p.start }
func (p *TaikoPlayer) GetRunningTime() float64 { return p.end - p.start }

func (p *TaikoPlayer) Update(delta float64) bool {
	if !settings.RECORD && delta > 0 {
		p.frameTime.PutSample(delta)
	}
	if p.finished {
		return true
	}
	if p.paused {
		return false
	}
	if !p.started {
		p.sim.AdvanceTo(math.Nextafter(p.chartTime(), math.Inf(-1)), p.trackInput)
		p.track.Play()
		p.track.SetPosition(p.start / 1000)
		p.started = true
	}
	target := p.time + delta*settings.SPEED
	if !settings.RECORD && p.track.GetState() == bass.MusicPlaying {
		target = p.clock.update(p.time, p.track.GetPosition()*1000, delta*settings.SPEED)
	}
	p.time = min(target, p.end)
	p.sim.AdvanceTo(p.chartTime(), p.onInput)
	if p.hudRankShown {
		p.hudRank.Update(p.chartTime(), p.sim.Summary().Rank(), p.chartTime() >= p.lastObjectEnd+150, p.hudAssets, p.hudRankAudible)
	}
	if p.time < p.end {
		return false
	}
	p.track.Stop()
	p.finished = true
	s := p.sim.Summary()
	log.Printf("Taiko drum audio: %d strong centre strikes and %d strong rim strikes", p.drums.StrongCentreCount, p.drums.StrongRimCount)
	log.Printf("Taiko judgements: %d great, %d ok, %d miss, %d strong bonuses, %d roll hits, max combo %d, score %d", s.Great, s.OK, s.Miss, s.StrongBonus, s.RollHits, s.MaxCombo, s.Score)
	if s.SwellsCompleted+s.SwellsMissed > 0 {
		log.Printf("Taiko swells: %d completed, %d missed", s.SwellsCompleted, s.SwellsMissed)
	}
	if !p.replay.Live && p.end >= float64(p.replay.Map.Metadata.Length)+1000 {
		r := p.replay.Header
		log.Printf("Replay totals: %d great, %d ok, %d miss, max combo %d, score %d", r.Count300, r.Count100, r.CountMiss, r.MaxCombo, r.Score)
	}
	return true
}

func (p *TaikoPlayer) ReplayBounds() (float64, float64) {
	if p.replay.Live || settings.RECORD {
		return 0, 0
	}
	return max(0, settings.START*1000), p.end
}

func (p *TaikoPlayer) ReplayPosition() float64 { return p.time }
func (p *TaikoPlayer) ReplayPaused() bool      { return p.paused || p.finished }
func (p *TaikoPlayer) ReplayTimings() *objects.Timings {
	return p.replay.Map.Metadata.Timings
}

func (p *TaikoPlayer) ReplayTimingOffset() float64 { return float64(settings.LOCALOFFSET) }
func (p *TaikoPlayer) ReplayVisibleEnd() float64   { return p.replayVisibleEnd }

func (p *TaikoPlayer) SetReplayPaused(paused bool) {
	p.paused = paused
	if paused {
		p.track.Pause()
	} else if !p.finished {
		if p.started {
			startReplayAudio(p.track, p.time)
			p.clock.seek(p.time)
		}
	}
}

func (p *TaikoPlayer) PreviewReplay(at *float64) { p.replayPreview = at }

func (p *TaikoPlayer) ReplayMisses() []float64 {
	if !p.missesReady {
		p.missesReady = true
		if sim, err := taiko.NewSimulation(p.replay); err == nil {
			sim.AdvanceTo(math.Inf(1), nil)
			for i, note := range p.replay.Map.Notes {
				switch sim.Note(i).Result {
				case taiko.Miss:
					p.replayMisses = append(p.replayMisses, note.StartTime+float64(settings.LOCALOFFSET))
				case taiko.SwellMiss:
					p.replayMisses = append(p.replayMisses, note.EndTime+float64(settings.LOCALOFFSET))
				}
			}
			slices.Sort(p.replayMisses)
		}
	}
	return p.replayMisses
}

func (p *TaikoPlayer) SeekReplay(at float64) {
	wasPaused := p.ReplayPaused()
	p.track.Pause()
	bass.StopLoops()
	if !p.started || at < p.time {
		sim, err := taiko.NewSimulation(p.replay)
		if err != nil {
			log.Println("Could not reset Taiko replay:", err)
			return
		}
		p.sim = sim
		for i := range p.lastPress {
			p.lastPress[i] = math.Inf(-1)
		}
		clear(p.firstPress[:])
		clear(p.pressCounts[:])
		clear(p.recentClicks[:])
		p.clicksSeen = 0
		p.hudRank = skin.LazerRank{}
		p.bindHUDAnimation()
	}
	p.time, p.started, p.paused, p.finished = at, true, wasPaused, false
	p.sim.AdvanceTo(p.chartTime(), func(change taiko.ActionChange) {
		p.trackInput(change)
		p.sim.SampleNote(change.Time)
	})
	if p.hudRankShown {
		p.hudRank.Update(p.chartTime(), p.sim.Summary().Rank(), p.chartTime() >= p.lastObjectEnd+150, p.hudAssets, false)
	}
	if !p.paused {
		startReplayAudio(p.track, p.time)
	}
	p.clock.seek(p.time)
}

func (p *TaikoPlayer) chartTime() float64 {
	return adjustedSongTime(p.time, settings.SPEED, settings.Input.Taiko.Offset, p.replay.Live)
}

func (p *TaikoPlayer) onInput(change taiko.ActionChange) {
	p.trackInput(change)
	info := p.hitSounds[p.sim.SampleNote(change.Time)]
	for key := range change.Presses {
		rim := key == taiko.LeftRim || key == taiko.RightRim
		right := key == taiko.RightCentre || key == taiko.RightRim
		p.drums.Play(change.Time, rim, right, info)
	}
}

func (p *TaikoPlayer) trackInput(change taiko.ActionChange) {
	for i, action := range taikoHUDKeys {
		if change.Pressed&action == 0 {
			continue
		}
		p.lastPress[i] = change.Time
		if p.pressCounts[i] == 0 {
			p.firstPress[i] = change.Time
		}
		p.pressCounts[i]++
		p.recentClicks[p.clicksSeen%len(p.recentClicks)] = change.Time
		p.clicksSeen++
	}
}

func makeTaikoDisc() texture.TextureRegion {
	const size = 64
	pixels := make([]byte, 4*size*size)
	for y := range size {
		for x := range size {
			i := 4 * (y*size + x)
			alpha := min(1, max(0, size/2-math.Hypot(float64(x)+0.5-size/2, float64(y)+0.5-size/2)))
			pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = 255, 255, 255, byte(255*alpha)
		}
	}
	disk := texture.NewTextureSingle(size, size, 0)
	disk.SetData(0, 0, size, size, pixels)
	return disk.GetRegion()
}
