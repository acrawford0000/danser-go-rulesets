package states

import (
	"math"
	"testing"

	"github.com/wieku/danser-go/framework/graphics/texture"
)

func TestManiaLegacyColumnSizes(t *testing.T) {
	var art maniaArt
	values := map[string]string{
		"columnwidth":             "20,40,30,50",
		"columnspacing":           "2,3,4,99",
		"widthfornoteheightscale": "0",
	}
	art.loadColumnSizes(values, 4)
	widths, gaps := [4]float64{30, 60, 45, 75}, [4]float64{3, 4.5, 6, 0}
	for i, column := range art.columns {
		if column.width != widths[i] || column.spacing != gaps[i] {
			t.Errorf("column %d: got width %v and gap %v", i, column.width, column.spacing)
		}
	}
	if art.noteWidth != 30 {
		t.Errorf("note height basis = %v, want the smallest lane width", art.noteWidth)
	}
	values["widthfornoteheightscale"] = "25"
	art.loadColumnSizes(values, 4)
	if art.noteWidth != 37.5 {
		t.Errorf("explicit note height basis = %v, want 37.5", art.noteWidth)
	}
}

func TestManiaLegacyNoteAnchors(t *testing.T) {
	image := &texture.TextureRegion{Width: 256, Height: 256}
	for _, direction := range []float64{1, -1} {
		center, height := maniaNoteGeometry(image, 106.5, 690, direction)
		if center+height/2 != 690 || height != direction*106.5 {
			t.Fatalf("direction %v: center %v, signed height %v", direction, center, height)
		}
	}
}

func TestCatchLegacyGeometryAt720p(t *testing.T) {
	span, plate, travel := catchPlayfield(1280)
	if span != 768 || math.Abs(plate-618) > 0.001 || travel != 660 {
		t.Fatalf("playfield span %f, plate %f, travel %f", span, plate, travel)
	}
	width, height := catchFruitSize(&texture.TextureRegion{Width: 128, Height: 128}, 0.85*1.5)
	if math.Abs(width-163.2) > 0.001 || width != height {
		t.Fatalf("Motionctb fruit size %f x %f", width, height)
	}
}
