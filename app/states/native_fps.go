package states

import (
	"fmt"

	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/frame"
	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/math/vector"
	"github.com/wieku/danser-go/framework/qpc"
)

type fpsCadence struct {
	frame.Counter
	last int64
}

func (c *fpsCadence) sample() {
	if settings.RECORD {
		return
	}
	now := qpc.GetNanoTime()
	if c.last != 0 && now > c.last {
		c.PutSample(float64(now-c.last) / 1e6)
	}
	c.last = now
}

type nativeFPS struct {
	draw, update fpsCadence
}

func (f *nativeFPS) drawHUD(batch *batch.QuadBatch, face *font.Font, width, height float64) {
	f.draw.sample()
	if settings.RECORD || !settings.Graphics.ShowFPS && !settings.DEBUG || f.draw.GetAverage() <= 0 || f.update.GetAverage() <= 0 {
		return
	}
	const size, padding = 16.0, 4.0
	draw := fmt.Sprintf("%.0ffps (%.2fms)", f.draw.GetFPS(), f.draw.GetAverage())
	update := fmt.Sprintf("%.0ffps (%.2fms)", f.update.GetFPS(), f.update.GetAverage())
	shift := max(len(draw), len(update))
	for i, label := range [2]string{fmt.Sprintf("Update: %*s", shift, update), fmt.Sprintf("Draw: %*s", shift, draw)} {
		y := height - padding - float64(i)*(size+padding)
		face.DrawOriginRotationColor(batch, width+size*0.1, y+size*0.1, vector.BottomRight, size, 0, true, taikoBlack, label)
		face.DrawOriginRotationColor(batch, width, y, vector.BottomRight, size, 0, true, taikoWhite, label)
	}
}
