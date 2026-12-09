package render

import (
	"math"
	"testing"

	"github.com/vanvonvan/cinder/internal/sim"
)

func finite(c rgb) bool {
	for _, v := range []float32{c.r, c.g, c.b} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 {
			return false
		}
	}
	return true
}

func TestEveryMaterialHasALook(t *testing.T) {
	w := sim.New(8, 8, 1)
	for m := sim.Mat(0); m.String() != "?"; m++ {
		w.Set(4, 4, m)
		c := w.Cell(4, 4)
		for _, open := range [][4]bool{{}, {true, true, true, true}, {true, false, false, true}} {
			l := cellLook(c, 4, 4, open, 1, 0.5, detailNone, 1.5)
			if !finite(l.albedo) || !finite(l.emit) {
				t.Fatalf("%v has a broken colour: %+v", m, l)
			}
			if l.occ < 0 || l.occ > 1 {
				t.Fatalf("%v blocks light by %v", m, l.occ)
			}
		}
		l := cellLook(c, 4, 4, [4]bool{}, 1, 0.5, detailNone, 0)
		if m.Solid() && m != sim.Ice && l.occ < 0.5 { // ice lets some light through
			t.Errorf("solid %v should block the lamp", m)
		}
		if m == sim.Empty && l.occ != 0 {
			t.Error("air must not block the lamp")
		}
		if m.P().Glow > 0 && l.emit == (rgb{}) {
			t.Errorf("%v glows in the rules but not on screen", m)
		}
	}
}

func TestBlackbody(t *testing.T) {
	if blackbody(300) != (rgb{}) {
		t.Fatal("cool things don't glow")
	}
	prev := float32(0)
	for temp := float32(500); temp <= 1500; temp += 100 {
		c := blackbody(temp)
		sum := c.r + c.g + c.b
		if sum < prev {
			t.Fatalf("hotter should glow brighter: %v at %v", sum, temp)
		}
		prev = sum
	}
	if c := blackbody(800); c.r <= c.b {
		t.Fatal("warm glow should be red before blue")
	}
}

func TestHotRockGlows(t *testing.T) {
	w := sim.New(4, 4, 1)
	w.Set(1, 1, sim.Rock)
	c := w.Cell(1, 1)
	if l := cellLook(c, 1, 1, [4]bool{}, 1, 0.5, detailNone, 0); l.emit != (rgb{}) {
		t.Fatal("cold rock shouldn't glow")
	}
	c.Temp = 1000
	if l := cellLook(c, 1, 1, [4]bool{}, 1, 0.5, detailNone, 0); l.emit.r <= 0 {
		t.Fatal("rock heated by lava should glow")
	}
}

func TestDepthField(t *testing.T) {
	w := sim.New(cols+40, 100, 1)
	w.Fill(0, 50, cols+40, 100, sim.Rock) // ground from row 50 down
	r := &Renderer{vh: 40, left: 0}
	r.depthField(w, 30) // rows 30 to 70 in view
	dw := cols + 2*margin
	at := func(vx, vy int) uint8 { return r.depth[(vy+margin)*dw+vx+margin] }
	if at(10, 10) != 0 {
		t.Fatal("open air has no depth")
	}
	if at(10, 20) != 1 || at(10, 21) != 2 || at(10, 25) != 6 {
		t.Fatalf("depth should count rows into the ground: %d %d %d", at(10, 20), at(10, 21), at(10, 25))
	}
	if at(10, 35) != margin {
		t.Fatal("depth is capped")
	}
}

func TestScreenAndWorldAgree(t *testing.T) {
	r := &Renderer{screenW: 1920, screenH: 1200, CamX: 37.5, CamY: 412.25, shakeX: 3, shakeY: -2}
	for _, p := range [][2]float64{{0, 0}, {960, 600}, {1919, 1199}} {
		x, y := r.ToWorld(p[0], p[1])
		sx, sy := r.ToScreen(x, y)
		if math.Abs(sx-p[0]) > 1e-9 || math.Abs(sy-p[1]) > 1e-9 {
			t.Fatalf("%v went to %.3f,%.3f and back to %.3f,%.3f", p, x, y, sx, sy)
		}
	}
	if r.Scale() != 1920.0/ViewW {
		t.Fatal("scale is screen width over the view width")
	}
	if rows := r.viewRows(); float64(rows)*r.Scale() < 1200 {
		t.Fatal("the view must cover the whole screen")
	}
}
