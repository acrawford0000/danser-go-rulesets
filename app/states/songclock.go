package states

import (
	"runtime"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/platform/gcontext"
)

func adjustedSongTime(position, rate float64, inputOffset int, live bool) float64 {
	if live {
		offset := float64(settings.Audio.Offset)
		if runtime.GOOS == "windows" {
			offset += windowsOffset
		}
		position += offset*rate - float64(inputOffset)
	}
	return position - float64(settings.LOCALOFFSET)
}

// songClock fills the gaps between BASS position reports without jumping backward.
type songClock struct {
	reported float64
	observed uint64
}

func (c *songClock) update(position, reported, delta float64) float64 {
	previous := c.reported
	c.reported = reported
	c.observed = sdl.TicksNS()
	if previous != reported {
		return max(position, reported)
	}
	if reported > 1 {
		return max(position, min(position+delta, reported+12))
	}
	return position
}

func (c songClock) keyPosition(event gcontext.KeyEvent, position, reported, rate float64) float64 {
	now := sdl.TicksNS()
	at := event.Timestamp
	if at == 0 || at > now {
		at = now
	}
	return max(positionAt(position, rate, c.observed, at), reported-float64(now-at)/1e6*rate)
}

func positionAt(position, rate float64, observed, event uint64) float64 {
	if observed == 0 || event <= observed {
		return position
	}
	return position + float64(event-observed)/1e6*rate
}
