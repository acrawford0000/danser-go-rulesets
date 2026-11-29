package states

import (
	"fmt"
	"math"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/platform/gcontext"
)

var taikoKeyDisplayOrder = [...]int{2, 0, 1, 3}

func taikoKeyBindings() (map[string]taiko.DrumAction, error) {
	config := settings.Input.Taiko
	if config == nil {
		return nil, fmt.Errorf("Taiko keyboard settings are missing")
	}
	keys := make(map[string]taiko.DrumAction, 4)
	for _, binding := range []struct {
		key    string
		action taiko.DrumAction
	}{
		{config.LeftRim, taiko.LeftRim}, {config.LeftCentre, taiko.LeftCentre},
		{config.RightCentre, taiko.RightCentre}, {config.RightRim, taiko.RightRim},
	} {
		key := strings.ToUpper(strings.TrimSpace(binding.key))
		if key == "" || key == "ESCAPE" || key == "SPACE" || strings.EqualFold(key, settings.Input.RestartKey) ||
			strings.EqualFold(key, settings.Input.ScreenshotKey) || keys[key] != 0 {
			return nil, fmt.Errorf("Taiko needs four distinct drum keys separate from pause, quit, restart and screenshot: %q", binding.key)
		}
		keys[key] = binding.action
	}
	return keys, nil
}

// HandleKey runs on the interactive loop alongside the simulation and draw.
func (p *TaikoPlayer) HandleKey(event gcontext.KeyEvent) bool {
	if !p.replay.Live {
		return false
	}
	if event.Action == gcontext.Press {
		if strings.EqualFold(event.Name, settings.Input.RestartKey) {
			p.restartLive()
			return true
		}
		if event.Name == "SPACE" && p.started && !p.finished {
			p.paused = !p.paused
			p.sim.ApplyAction(taiko.ActionChange{Time: p.chartTime(), Released: p.liveHeld}, nil)
			p.liveHeld = 0
			if p.paused {
				p.track.Pause()
			} else {
				p.track.Resume()
			}
			return true
		}
	}
	key := p.liveKeys[strings.ToUpper(event.Name)]
	if key == 0 {
		return false
	}
	if !p.started || p.paused || p.finished {
		return true
	}
	eventTime := p.chartTime()
	if p.track.GetState() == bass.MusicPlaying {
		now := sdl.TicksNS()
		age := 0.0
		if event.Timestamp > 0 && event.Timestamp <= now {
			age = float64(now-event.Timestamp) / 1e6 * settings.SPEED
		}
		actual := p.track.GetPosition()*1000 - age - float64(settings.LOCALOFFSET+settings.Input.Taiko.Offset)
		eventTime = max(eventTime, actual)
	}
	if event.Action == gcontext.Press && p.liveHeld&key == 0 {
		p.liveHeld |= key
		p.sim.ApplyAction(taiko.ActionChange{Time: eventTime, Pressed: key}, p.onInput)
	} else if event.Action == gcontext.Release && p.liveHeld&key != 0 {
		p.liveHeld &^= key
		p.sim.ApplyAction(taiko.ActionChange{Time: eventTime, Released: key}, nil)
	}
	return true
}

func (p *TaikoPlayer) restartLive() {
	sim, err := taiko.NewSimulation(p.replay)
	if err != nil {
		return
	}
	p.track.Stop()
	p.drums.Reset()
	p.sim, p.time = sim, p.start
	p.hudRank = skin.LazerRank{}
	p.bindHUDAnimation()
	if p.livePerformance != nil {
		p.livePerformance.Bind(sim)
	}
	p.liveHeld, p.clicksSeen = 0, 0
	p.pressCounts = [4]int{}
	for i := range p.lastPress {
		p.lastPress[i] = math.Inf(-1)
	}
	p.started, p.paused, p.finished = false, false, false
}
