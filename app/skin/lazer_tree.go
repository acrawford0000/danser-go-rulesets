package skin

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/math/vector"
)

// LazerHUD keeps draw order and the parent coordinate space of each component.
type LazerHUD []lazerHUDNode

type lazerHUDNode struct {
	component   LazerComponent
	decorations LazerDecorations
	children    LazerHUD
}

func VisitLazerComponents(components []LazerComponent, visit func(LazerComponent)) {
	for _, component := range components {
		visit(component)
		VisitLazerComponents(component.Children, visit)
	}
}

func LoadLazerHUD(components []LazerComponent, fonts LazerFonts, prepare func(*LazerComponent)) LazerHUD {
	nodes := make(LazerHUD, 0, len(components))
	for _, component := range components {
		if prepare != nil {
			prepare(&component)
		}
		nodes = append(nodes, lazerHUDNode{
			component, LoadLazerDecorations([]LazerComponent{component}, fonts), LoadLazerHUD(component.Children, fonts, prepare),
		})
	}
	return nodes
}

// Draw clips empty components naturally by drawing only supported nodes. Native
// widgets are supplied by the ruleset using the resolved parent and position.
func (nodes LazerHUD) Draw(b *batch.QuadBatch, f *font.Font, parent vector.Vector2d, units, alpha float64, widget func(LazerComponent, vector.Vector2d)) {
	for _, node := range nodes {
		component := node.component
		component.Position = component.Position.Scl(units)
		if len(node.decorations) > 0 {
			b.ResetTransform()
			b.SetColor(1, 1, 1, 1)
			node.decorations.Draw(b, f, parent, vector.Vector2d{}, units, alpha)
		} else {
			widget(component, parent)
		}
		if len(node.children) == 0 {
			continue
		}
		localSize := parent
		if component.Width != nil && *component.Width > 0 {
			localSize.X = *component.Width * units
		}
		if component.Height != nil && *component.Height > 0 {
			localSize.Y = *component.Height * units
		}
		scale := component.SizeScale()
		if scale.X == 0 || scale.Y == 0 {
			continue
		}
		point := component.TopLeft(parent, localSize.Mult(scale))
		previous := b.Projection
		b.SetCamera(previous.Mul4(mgl32.Translate3D(point.X32(), point.Y32(), 0)).
			Mul4(mgl32.HomogRotate3DZ(float32(component.Rotation * math.Pi / 180))).
			Mul4(mgl32.Scale3D(scale.X32(), scale.Y32(), 1)))
		node.children.Draw(b, f, localSize, units, alpha, widget)
		b.SetCamera(previous)
	}
}
