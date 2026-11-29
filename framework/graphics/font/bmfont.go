package font

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"unicode/utf8"

	"github.com/wieku/danser-go/framework/graphics/texture"
)

type bitmapFont struct {
	lineHeight, baseline, pages int
	characters, kernings        []byte
}

// parseBitmapFont reads AngelCode BMFont v3 metrics. Position and advance are
// signed, while texture coordinates and glyph dimensions are unsigned.
func parseBitmapFont(data []byte) (bitmapFont, error) {
	var f bitmapFont
	if len(data) < 4 || string(data[:4]) != "BMF\x03" {
		return f, fmt.Errorf("unsupported BMFont header")
	}
	for data = data[4:]; len(data) > 0; {
		if len(data) < 5 {
			return f, io.ErrUnexpectedEOF
		}
		kind, length := data[0], int(binary.LittleEndian.Uint32(data[1:5]))
		data = data[5:]
		if length < 0 || length > len(data) {
			return f, io.ErrUnexpectedEOF
		}
		block := data[:length]
		data = data[length:]
		switch kind {
		case 2:
			if len(block) != 15 {
				return f, fmt.Errorf("invalid BMFont common metrics")
			}
			f.lineHeight = int(binary.LittleEndian.Uint16(block))
			f.baseline = int(binary.LittleEndian.Uint16(block[2:]))
			f.pages = int(binary.LittleEndian.Uint16(block[8:]))
		case 4:
			f.characters = block
		case 5:
			f.kernings = block
		}
	}
	if f.lineHeight <= 0 || f.pages < 1 || f.pages > 256 || len(f.characters) == 0 || len(f.characters)%20 != 0 || len(f.kernings)%10 != 0 {
		return f, fmt.Errorf("invalid BMFont glyph metrics")
	}
	return f, nil
}

// LoadBitmapFont loads textured glyphs from BMFont metrics and numbered PNG
// pages. The textures are shared by all glyphs on each page.
func LoadBitmapFont(data []byte, openPage func(int) (io.ReadCloser, error)) (*Font, error) {
	metrics, err := parseBitmapFont(data)
	if err != nil {
		return nil, err
	}
	pages := make([]*image.NRGBA, metrics.pages)
	for i := range pages {
		file, err := openPage(i)
		if err != nil {
			return nil, err
		}
		img, err := png.Decode(file)
		file.Close()
		if err != nil {
			return nil, err
		}
		pages[i] = image.NewNRGBA(img.Bounds())
		draw.Draw(pages[i], pages[i].Bounds(), img, img.Bounds().Min, draw.Src)
	}
	f := &Font{
		initialSize: float64(metrics.lineHeight), ascent: float64(metrics.lineHeight),
		glyphs: make(map[rune]*glyphData), kernTable: make(map[rune]map[rune]float64),
	}
	textures := make([]*texture.TextureSingle, len(pages))
	for i, page := range pages {
		w, h := page.Bounds().Dx(), page.Bounds().Dy()
		textures[i] = texture.NewTextureSingle(w, h, 0)
		textures[i].SetData(0, 0, w, h, page.Pix)
	}
	for data := metrics.characters; len(data) >= 20; data = data[20:] {
		id := rune(binary.LittleEndian.Uint32(data))
		page := int(data[18])
		if !utf8.ValidRune(id) || page >= len(textures) {
			continue
		}
		u16 := binary.LittleEndian.Uint16
		x, y, w, h := float32(u16(data[4:])), float32(u16(data[6:])), float32(u16(data[8:])), float32(u16(data[10:]))
		atlas := textures[page]
		aw, ah := float32(atlas.GetWidth()), float32(atlas.GetHeight())
		if x+w > aw || y+h > ah {
			continue
		}
		region := &texture.TextureRegion{Texture: atlas, U1: x / aw, U2: (x + w) / aw, V1: y / ah, V2: (y + h) / ah, Width: w, Height: h}
		advance := float64(int16(u16(data[16:])))
		f.glyphs[id] = &glyphData{region, advance, float64(int16(u16(data[12:]))), float64(int16(u16(data[14:])))}
		if id >= '0' && id <= '9' {
			f.biggest = max(f.biggest, advance)
		}
	}
	for data := metrics.kernings; len(data) >= 10; data = data[10:] {
		left, right := rune(binary.LittleEndian.Uint32(data)), rune(binary.LittleEndian.Uint32(data[4:]))
		if f.kernTable[left] == nil {
			f.kernTable[left] = make(map[rune]float64)
		}
		f.kernTable[left][right] = float64(int16(binary.LittleEndian.Uint16(data[8:])))
	}
	return f, nil
}

func (f *Font) HasGlyphs(text string) bool {
	for _, c := range text {
		if f.glyphs[c] == nil {
			return false
		}
	}
	return true
}
