package overlays

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/math/vector"
)

func TestStandardSkinWidgetBottomRight(t *testing.T) {
	parent := vector.NewVec2d(1280, 720)
	from := vector.NewVec2d(15, 45)
	size := vector.NewVec2d(120, 24)
	scale := vector.NewVec2d(0.8, 1.2)
	component := skin.LazerComponent{
		Position: vector.NewVec2d(-22, -31),
		Anchor:   36, Origin: 36, Scale: &scale,
	}
	transform := widgetTransform(component, parent, from, size, 1, 0)
	bottomRight := from.Add(size)
	got := transform.Mul4x1(mgl32.Vec4{bottomRight.X32(), bottomRight.Y32(), 0, 1})
	if math.Abs(float64(got.X())-1258) > 0.001 || math.Abs(float64(got.Y())-689) > 0.001 {
		t.Fatalf("bottom-right point moved to %v", got)
	}
}

func TestStandardSkinWidgetRotatesAboutExportedOrigin(t *testing.T) {
	component := skin.LazerComponent{Position: vector.NewVec2d(38, 49), Anchor: 9, Origin: 18, Rotation: 90}
	transform := widgetTransform(component, vector.NewVec2d(1280, 720), vector.NewVec2d(10, 20), vector.NewVec2d(40, 20), 1, 0)
	centre := transform.Mul4x1(mgl32.Vec4{30, 30, 0, 1})
	right := transform.Mul4x1(mgl32.Vec4{50, 30, 0, 1})
	if math.Abs(float64(centre.X())-38) > 0.001 || math.Abs(float64(centre.Y())-49) > 0.001 ||
		math.Abs(float64(right.X())-38) > 0.001 || math.Abs(float64(right.Y())-69) > 0.001 {
		t.Fatalf("rotated centre %v and right point %v", centre, right)
	}
}

func TestStandardSkinHorizontalTimingOrigin(t *testing.T) {
	component := skin.LazerComponent{Position: vector.NewVec2d(0, 110), Anchor: 17, Origin: 34, Rotation: -90}
	transform := widgetTransform(component, vector.NewVec2d(1280, 720), vector.NewVec2d(0, 0), vector.NewVec2d(280, 20), 1, 90)
	topCentre := transform.Mul4x1(mgl32.Vec4{140, 0, 0, 1})
	if math.Abs(float64(topCentre.X())-640) > 0.001 || math.Abs(float64(topCentre.Y())-110) > 0.001 {
		t.Fatalf("timing bar top centre is %v", topCentre)
	}
}
