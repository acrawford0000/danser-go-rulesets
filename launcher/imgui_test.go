package launcher

import "testing"

func TestImGuiScissorUsesIndependentFramebufferScales(t *testing.T) {
	origin := vec2(50, 30)
	scale := vec2(1.5, 2)
	x, y, w, h := imguiScissor(vec4(40, 50, 130, 150), origin, scale, 180, 200)
	if got, want := [4]int{x, y, w, h}, [4]int{0, 0, 120, 160}; got != want {
		t.Fatalf("scissor = %v, want %v", got, want)
	}
	x, y, w, h = imguiScissor(vec4(60, 40, 120, 60), origin, scale, 180, 200)
	if got, want := [4]int{x, y, w, h}, [4]int{15, 140, 90, 40}; got != want {
		t.Fatalf("scissor = %v, want %v", got, want)
	}
}
