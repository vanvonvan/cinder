package sim

import (
	"strings"
	"testing"
)

// run steps the whole world n times.
func run(w *World, n int) {
	for range n {
		w.Step(0, w.H)
	}
}

// box makes a world with rock walls and floor.
func box(wd, ht int) *World {
	w := New(wd, ht, 1)
	w.Fill(0, 0, 1, ht, Rock)
	w.Fill(wd-1, 0, wd, ht, Rock)
	w.Fill(0, ht-1, wd, ht, Rock)
	return w
}

// column is the height of the top of non-empty cells in column x.
func column(w *World, x int, m Mat) int {
	n := 0
	for y := 0; y < w.H; y++ {
		if w.At(x, y) == m {
			n++
		}
	}
	return n
}

func picture(w *World) string {
	var b strings.Builder
	sym := map[Mat]byte{Empty: '.', Rock: '#', Sand: 's', Water: '~', Oil: 'o', Gas: 'g', Steam: '^', Dirt: 'd'}
	for y := 0; y < w.H; y++ {
		for x := 0; x < w.W; x++ {
			c, ok := sym[w.At(x, y)]
			if !ok {
				c = '?'
			}
			b.WriteByte(c)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestSandFallsAndPiles(t *testing.T) {
	w := box(41, 40)
	w.Fill(18, 0, 23, 15, Sand) // 75 grains in a column
	before := w.Count(Sand)
	run(w, 300)
	if got := w.Count(Sand); got != before {
		t.Fatalf("sand went from %d to %d grains", before, got)
	}
	if w.At(20, 5) != Empty {
		t.Fatal("sand should have fallen from the top")
	}
	mid, edge := column(w, 20, Sand), column(w, 12, Sand)
	if mid <= edge {
		t.Fatalf("sand should pile up in the middle: middle %d, side %d\n%s", mid, edge, picture(w))
	}
	if mid > 15 {
		t.Fatalf("the pile should slump, not stand as a column: %d high\n%s", mid, picture(w))
	}
}

func TestSandRestsOnDirt(t *testing.T) {
	w := box(20, 20)
	w.Fill(1, 10, 19, 11, Dirt)
	w.Set(10, 2, Sand)
	run(w, 50)
	if w.At(10, 9) != Sand {
		t.Fatalf("sand should rest on the dirt\n%s", picture(w))
	}
}

func TestWaterLevelsOut(t *testing.T) {
	w := box(42, 30)
	w.Fill(1, 0, 11, 20, Water) // a wall of water on the left
	before := w.Count(Water)
	run(w, 600)
	if got := w.Count(Water); got != before {
		t.Fatalf("water went from %d to %d", before, got)
	}
	l, r := column(w, 3, Water), column(w, 38, Water)
	if l-r > 1 || r-l > 1 {
		t.Fatalf("water should be level: left %d, right %d\n%s", l, r, picture(w))
	}
}

func TestOilFloatsOnWater(t *testing.T) {
	w := box(22, 30)
	w.Fill(1, 5, 21, 10, Oil) // oil on top of air on top of nothing
	w.Fill(1, 10, 21, 15, Water)
	// Swap them around: water above oil.
	for y := 5; y < 15; y++ {
		for x := 1; x < 21; x++ {
			if y < 10 {
				w.Set(x, y, Water)
			} else {
				w.Set(x, y, Oil)
			}
		}
	}
	run(w, 800)
	// Most oil should now be above most water.
	oilY, waterY, no, nw := 0, 0, 0, 0
	for y := 0; y < w.H; y++ {
		for x := 1; x < 21; x++ {
			switch w.At(x, y) {
			case Oil:
				oilY += y
				no++
			case Water:
				waterY += y
				nw++
			}
		}
	}
	if no != 100 || nw != 100 {
		t.Fatalf("lost liquid: %d oil, %d water", no, nw)
	}
	if float64(oilY)/float64(no) >= float64(waterY)/float64(nw)-3 {
		t.Fatalf("oil should float above water\n%s", picture(w))
	}
}

func TestSandSinksThroughWater(t *testing.T) {
	w := box(12, 30)
	w.Fill(1, 10, 11, 29, Water)
	w.Fill(4, 2, 8, 4, Sand)
	run(w, 400)
	if column(w, 5, Sand)+column(w, 6, Sand) == 0 {
		t.Fatal("sand vanished")
	}
	for x := 1; x < 11; x++ {
		for y := 0; y < 25; y++ {
			if w.At(x, y) == Sand {
				t.Fatalf("sand should have sunk to the bottom, found at %d,%d\n%s", x, y, picture(w))
			}
		}
	}
}

func TestGasRisesAndSpreads(t *testing.T) {
	w := box(30, 40)
	w.Fill(1, 0, 29, 1, Rock) // a ceiling
	w.Fill(13, 30, 17, 34, Gas)
	run(w, 400)
	top := 0
	for y := 1; y < 8; y++ {
		for x := 1; x < 29; x++ {
			if w.At(x, y) == Gas {
				top++
			}
		}
	}
	if top < 12 {
		t.Fatalf("gas should have gathered under the ceiling, %d cells near the top\n%s", top, picture(w))
	}
	if got := w.Count(Gas); got != 16 {
		t.Fatalf("gas lasts: want 16 cells, got %d", got)
	}
}

func TestGasBubblesUpThroughWater(t *testing.T) {
	w := box(10, 30)
	w.Fill(1, 10, 9, 29, Water)
	w.Set(5, 27, Gas)
	run(w, 300)
	for y := 10; y < 29; y++ {
		for x := 1; x < 9; x++ {
			if w.At(x, y) == Gas {
				t.Fatalf("gas should have bubbled out of the water\n%s", picture(w))
			}
		}
	}
}

func TestSolidsStay(t *testing.T) {
	w := New(10, 10, 3)
	w.Set(5, 2, Rock)
	w.Set(6, 2, Dirt)
	w.Set(7, 2, Wood)
	run(w, 50)
	if w.At(5, 2) != Rock || w.At(6, 2) != Dirt || w.At(7, 2) != Wood {
		t.Fatal("static materials must not move")
	}
}

func TestShortLivedThingsFade(t *testing.T) {
	w := box(20, 20)
	w.Fill(5, 5, 15, 10, Smoke)
	run(w, 400)
	if n := w.Count(Smoke); n != 0 {
		t.Fatalf("smoke should fade away, %d cells left", n)
	}
}

func TestStepOnlyTouchesItsRows(t *testing.T) {
	w := box(20, 60)
	w.Set(10, 5, Sand)
	w.Set(10, 40, Sand)
	for range 30 {
		w.Step(30, 60)
	}
	if w.At(10, 5) != Sand {
		t.Fatal("sand outside the stepped rows should not move")
	}
	if w.At(10, 40) == Sand {
		t.Fatal("sand inside the stepped rows should fall")
	}
}

func TestSameSeedSameWorld(t *testing.T) {
	make := func(seed uint64) string {
		w := box(30, 30)
		w.rng = seed
		w.Fill(5, 2, 25, 8, Sand)
		w.Fill(5, 10, 25, 14, Water)
		run(w, 100)
		return picture(w)
	}
	if make(7) != make(7) {
		t.Fatal("the same seed must give the same world")
	}
	if make(7) == make(8) {
		t.Fatal("different seeds should differ")
	}
}

func TestEdgesActLikeRock(t *testing.T) {
	w := New(10, 10, 1)
	w.Fill(0, 0, 10, 3, Water)
	run(w, 200)
	if got := w.Count(Water); got != 30 {
		t.Fatalf("water must not leave the world: %d cells", got)
	}
	if w.At(-1, 0) != Rock || w.At(0, 10) != Rock || w.Cell(10, 0) != nil {
		t.Fatal("outside the world should be rock")
	}
}

func TestPropertiesMakeSense(t *testing.T) {
	for m := Mat(0); m < numMats; m++ {
		p := m.P()
		if p.Name == "" {
			t.Errorf("material %d has no name", m)
		}
		if (p.Kind == Liquid || p.Kind == Vapour) && p.Spread == 0 {
			t.Errorf("%s flows but has no spread", m)
		}
		if p.Melt != 0 && p.MeltTo == m {
			t.Errorf("%s melts into itself", m)
		}
	}
	if !Sand.Solid() || Water.Solid() || !Rock.Solid() || Empty.Solid() {
		t.Error("solid and fluid are mixed up")
	}
	if Oil.P().Density >= Water.P().Density || Sand.P().Density <= Water.P().Density {
		t.Error("densities are in the wrong order")
	}
}

// BenchmarkBusyView steps a view-sized band full of moving things: what one
// frame of the game costs.
func BenchmarkBusyView(b *testing.B) {
	w := box(320, 300)
	for y := 20; y < 290; y++ {
		for x := 1; x < 319; x++ {
			switch (x/20 + y/30) % 5 {
			case 0:
				w.Set(x, y, Sand)
			case 1:
				w.Set(x, y, Water)
			case 2:
				w.Set(x, y, Oil)
			case 3:
				w.Set(x, y, Dirt)
			}
		}
	}
	b.ResetTimer()
	for range b.N {
		w.Step(0, 300)
	}
}
