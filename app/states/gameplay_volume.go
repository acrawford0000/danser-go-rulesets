package states

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

const (
	volumeWidth = 196.0
	volumeRow   = 39.0
	volumeGap   = 4.0
	volumeTop   = 428.0
	volumeInset = 12.0
)

type GameplayVolume struct {
	Changes   settings.AudioVolumeChanges
	expiresAt float64
	batch     *batch.QuadBatch
	pixel     texture.TextureRegion
}

func volumeRowAt(x, y, width float64) int {
	left := width - volumeInset - volumeWidth
	if x < left || x > width-volumeInset {
		return -1
	}
	for i := range 3 {
		top := volumeTop + float64(i)*(volumeRow+volumeGap)
		if y >= top && y < top+volumeRow {
			return i
		}
	}
	return -1
}

func (v *GameplayVolume) Scroll(player State, x, y, width, amount, now float64) {
	if amount == 0 {
		return
	}
	row := 0
	if v.expiresAt > now {
		row = max(0, volumeRowAt(x, y, width))
	}
	v.expiresAt = now + 2200
	audio := settings.Audio
	values := [3]*float64{&audio.GeneralVolume, &audio.MusicVolume, &audio.SampleVolume}
	saved := [3]**float64{&v.Changes.General, &v.Changes.Music, &v.Changes.Samples}
	value := min(1, max(0, *values[row]+amount*0.05))
	if value == *values[row] {
		return
	}
	*values[row] = value
	*saved[row] = new(value)
	if row == 2 {
		return
	}
	switch p := player.(type) {
	case *Player:
		p.musicPlayer.SetVolumeRelative(p.volumeGlider.GetValue())
	case *KeysFruitPlayer:
		p.track.SetVolumeRelative(1)
	case *TaikoPlayer:
		p.track.SetVolumeRelative(1)
	}
}

func (v *GameplayVolume) Draw(x, y, width, now float64) {
	if now >= v.expiresAt {
		return
	}
	if v.batch == nil {
		v.batch = batch.NewQuadBatch()
		pixel := texture.NewTextureSingle(1, 1, 0)
		pixel.SetData(0, 0, 1, 1, []byte{255, 255, 255, 255})
		v.pixel = pixel.GetRegion()
	}
	face := font.GetFont("Quicksand Bold")
	left := width - volumeInset - volumeWidth
	opacity := float32(min(1, (v.expiresAt-now)/280))
	active := max(0, volumeRowAt(x, y, width))
	values := [3]float64{settings.Audio.GeneralVolume, settings.Audio.MusicVolume, settings.Audio.SampleVolume}
	v.batch.Begin()
	v.batch.ResetTransform()
	v.batch.SetCamera(mgl32.Ortho(0, float32(width), replayHeight, 0, -1, 1))
	for i, label := range [3]string{"General volume", "Music volume", "Sample volume"} {
		top := volumeTop + float64(i)*(volumeRow+volumeGap)
		tint := color.NewRGBA(0.035, 0.054, 0.09, 0.93*opacity)
		if i == active {
			tint = color.NewRGBA(0.15, 0.26, 0.42, 0.97*opacity)
		}
		v.rect(left, top, volumeWidth, volumeRow, tint)
		value := min(1, max(0, values[i]))
		v.rect(left+10, top+28, volumeWidth-20, 3, color.NewRGBA(0.29, 0.37, 0.52, opacity))
		if value > 0 {
			v.rect(left+10, top+28, (volumeWidth-20)*value, 3, color.NewRGBA(0.42, 0.68, 1, opacity))
		}
		textColor := color.NewLA(1, opacity)
		face.DrawOriginRotationColor(v.batch, left+10, top+15, vector.CentreLeft, 13, 0, true, textColor, label)
		face.DrawOriginRotationColor(v.batch, width-volumeInset-10, top+15, vector.CentreRight, 13, 0, true, textColor, fmt.Sprintf("%d%%", int(math.Round(value*100))))
	}
	v.batch.End()
}

func (v *GameplayVolume) rect(x, y, w, h float64, tint color.Color) {
	position := vector.NewVec2d(x+w/2, y+h/2)
	v.batch.DrawStObject(position, vector.Centre, vector.NewVec2d(w, h), false, false, 0, tint, false, v.pixel)
}
