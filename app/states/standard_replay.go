package states

import (
	"math"
	"runtime"
	"slices"
	"time"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/app/dance"
	"github.com/wieku/danser-go/app/graphics"
	"github.com/wieku/danser-go/app/rulesets/osu"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/bass"
)

func isStandardReplayWatch() bool {
	return !settings.RECORD && !settings.PLAY && settings.KNOCKOUT && settings.REPLAY != ""
}

func (p *Player) ReplayBounds() (float64, float64) {
	if !isStandardReplayWatch() {
		return 0, 0
	}
	return max(0, settings.START*1000), p.replayEnd
}

func (p *Player) ReplayPosition() float64         { return p.progressMsF }
func (p *Player) ReplayPaused() bool              { return p.replayPaused }
func (p *Player) ReplayTimings() *objects.Timings { return p.bMap.Timings }

func (p *Player) ReplayVisibleEnd() float64 {
	at := p.ReplayPosition()
	if !settings.Playfield.DrawObjects || p.objectsAlpha.GetValue()*p.objectsAlphaFail.GetValue() <= 0 {
		return at
	}
	return p.objectContainer.LastVisibleHitCircle(at)
}

type standardMissScan struct {
	controller *dance.ReplayController
	at, end    float64
	misses     []float64
}

func (p *Player) ReplayMisses() []float64 {
	if p.replayMisses == nil {
		chart := *p.bMap
		timings := *chart.Timings
		chart.Diff, chart.Timings, chart.HitObjects = chart.Diff.Clone(), &timings, nil
		beatmap.ParseObjects(&chart, false, false)
		chart.Reset()
		for _, object := range chart.HitObjects {
			object.DisableAudioSubmission(true)
		}
		scan := &standardMissScan{
			controller: p.controller.(*dance.ReplayController).Rebuild(&chart),
			at:         -200, end: p.replayEnd,
		}
		ruleset := scan.controller.GetRuleset()
		ruleset.SetQuietReplay(true)
		ruleset.SetListener(func(_ *graphics.Cursor, judgement osu.JudgementResult, _ osu.Score) {
			if judgement.HitResult&osu.Miss != 0 && judgement.Number >= 0 && judgement.Number < int64(len(chart.HitObjects)) {
				scan.misses = append(scan.misses, chart.HitObjects[judgement.Number].GetStartTime())
			}
		})
		p.replayMisses = scan
	}
	scan := p.replayMisses
	if scan.controller != nil {
		limit := time.Now().Add(3 * time.Millisecond)
		oldCount := len(scan.misses)
		for scan.at < scan.end && time.Now().Before(limit) {
			scan.at = min(scan.end, scan.at+128)
			scan.controller.Update(scan.at, 0)
		}
		if len(scan.misses) != oldCount {
			slices.Sort(scan.misses)
		}
		if scan.at >= scan.end {
			scan.controller = nil
		}
	}
	return scan.misses
}

// Interactive Standard replay updates run on the same thread as input and draw.
func (p *Player) UpdateReplayFrame(delta float64) {
	p.profilerU.PutSample(delta)
	if p.replayPaused {
		return
	}
	speed := p.musicPlayer.GetSpeed()
	if p.musicPlayer.GetState() == bass.MusicPlaying {
		p.rawPositionF = p.replayClock.update(p.rawPositionF, p.musicPlayer.GetPosition()*1000, delta*speed)
	} else {
		p.rawPositionF += delta * speed
	}
	p.progressMsF = min(p.MapEnd, p.rawPositionF+p.replayAudioOffset(speed))
	p.updateMain(delta)
	if p.progressMsF >= p.MapEnd {
		p.SetReplayPaused(true)
	}
}

func (p *Player) replayAudioOffset(speed float64) float64 {
	offset := float64(settings.Audio.Offset)
	if runtime.GOOS == "windows" {
		offset += windowsOffset
	}
	offset *= speed
	if p.bMap.Version < 5 {
		offset -= 24
	}
	return offset - float64(settings.LOCALOFFSET) - p.onlineOffset
}

func (p *Player) SetReplayPaused(paused bool) {
	p.replayPaused = paused
	if paused {
		p.musicPlayer.Pause()
		bass.StopLoops()
	} else if p.start {
		startReplayAudio(p.musicPlayer, p.rawPositionF)
		p.replayClock.seek(p.rawPositionF)
	}
}

func (p *Player) SeekReplay(at float64) {
	wasPaused := p.replayPaused
	p.SetReplayPaused(true)
	// The ruleset, sprites, and gliders consume events as time moves forward.
	// Rebuild them on rewind and keep the music stream and GPU framebuffers.
	if at < p.progressMsF {
		p.bMap.HitObjects = nil
		beatmap.ParseObjects(p.bMap, false, false)
		*p = *newPlayer(p.bMap, p)
		p.trySetupFail()
	}
	p.replaySeek = true
	ruleset := p.controller.(*dance.ReplayController).GetRuleset()
	ruleset.SetQuietReplay(true)
	for _, object := range p.bMap.HitObjects {
		object.DisableAudioSubmission(true)
	}
	if p.overlay != nil {
		p.overlay.DisableAudioSubmission(true)
	}
	p.progressMsF = at
	p.updateMain(0)
	ruleset.SetQuietReplay(false)
	for _, object := range p.bMap.HitObjects {
		object.DisableAudioSubmission(false)
	}
	if p.overlay != nil {
		p.overlay.DisableAudioSubmission(false)
		p.overlay.SetMusic(p.musicPlayer)
	}
	p.replaySeek = false
	p.rawPositionF = at - p.replayAudioOffset(p.musicPlayer.GetSpeed())
	p.start = p.rawPositionF >= max(0, p.startPoint)
	if at < p.startPointE {
		// An intro skipped at launch remains accessible while watching.
		p.startPoint, p.startPointE = 0, math.Inf(-1)
		p.start = p.rawPositionF >= 0
	}
	p.SetReplayPaused(wasPaused)
}
