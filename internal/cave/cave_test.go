package cave

import (
	"testing"

	"github.com/vanvonvan/cinder/internal/sim"
)

func TestSameSeedSameCave(t *testing.T) {
	a, b := Generate(3, 42), Generate(3, 42)
	for i := range a.World.C {
		if a.World.C[i].Mat != b.World.C[i].Mat {
			t.Fatalf("cell %d differs between two caves from the same seed", i)
		}
	}
	if a.StartX != b.StartX || a.ShaftX0 != b.ShaftX0 {
		t.Fatal("start and shaft should match too")
	}
	c := Generate(3, 43)
	same := 0
	for i := range a.World.C {
		if a.World.C[i].Mat == c.World.C[i].Mat {
			same++
		}
	}
	if same > len(a.World.C)*9/10 {
		t.Fatal("different seeds should make different caves")
	}
	d := Generate(4, 42)
	if d.StartX == a.StartX && d.ShaftX0 == a.ShaftX0 {
		t.Fatal("each depth of a run should be its own cave")
	}
}

func TestAlwaysAWayThrough(t *testing.T) {
	n := 0
	for seed := uint64(1); seed <= 12; seed++ {
		for _, depth := range []int{1, 3, 5, 8, 10} {
			l := Generate(depth, seed)
			if !Passable(l) {
				t.Errorf("seed %d depth %d: no way from the start to the shaft", seed, depth)
			}
			n++
		}
	}
	if testing.Verbose() {
		t.Logf("checked %d caves", n)
	}
}

func TestStartAndShaftAreOpen(t *testing.T) {
	l := Generate(5, 9)
	w := l.World
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if m := w.At(l.StartX+dx, l.StartY+dy); m.Solid() {
				t.Fatalf("the start should be open air, found %v", m)
			}
		}
	}
	if !l.InShaft((l.ShaftX0+l.ShaftX1)/2, H-2) || l.InShaft(l.ShaftX0-1, H-2) || l.InShaft(l.ShaftX0+1, l.ShaftY-1) {
		t.Fatal("InShaft is wrong")
	}
	for x := l.ShaftX0; x < l.ShaftX1; x++ {
		if w.At(x, H-1).Solid() {
			t.Fatalf("the shaft should be open to the bottom, found %v at x %d", w.At(x, H-1), x)
		}
	}
	for y := 0; y < H; y++ {
		if w.At(0, y) != sim.Rock || w.At(W-1, y) != sim.Rock {
			t.Fatal("the sides should be rock")
		}
	}
}

func TestDeeperIsHarder(t *testing.T) {
	count := func(depth int) map[sim.Mat]int {
		total := map[sim.Mat]int{}
		for seed := uint64(1); seed <= 4; seed++ {
			l := Generate(depth, seed)
			for _, c := range l.World.C {
				total[c.Mat]++
			}
		}
		return total
	}
	top, bottom := count(1), count(10)
	if bottom[sim.Lava] <= top[sim.Lava] {
		t.Errorf("deep caves should have more lava: %d at the top, %d at the bottom", top[sim.Lava], bottom[sim.Lava])
	}
	if bottom[sim.Dirt] >= top[sim.Dirt] {
		t.Errorf("deep caves should have less soft ground: %d dirt at the top, %d at the bottom", top[sim.Dirt], bottom[sim.Dirt])
	}
	if bottom[sim.Rock] <= top[sim.Rock] {
		t.Errorf("deep caves should have more rock")
	}
	if top[sim.Wood] == 0 {
		t.Error("shallow caves should have roots")
	}
	for d := 1; d < Deepest; d++ {
		a, b := RecipeFor(d), RecipeFor(d+1)
		if b.Lava < a.Lava || b.Gas < a.Gas || b.Dirt > a.Dirt {
			t.Errorf("recipe for depth %d is easier than depth %d", d+1, d)
		}
	}
	if RecipeFor(0) != RecipeFor(1) || RecipeFor(99) != RecipeFor(Deepest) {
		t.Error("depths out of range should be clamped")
	}
}

func TestEmbersCanBeSeen(t *testing.T) {
	l := Generate(2, 5)
	if l.Embers < 40 {
		t.Fatalf("a level should have plenty of embers, got %d", l.Embers)
	}
	w := l.World
	open, total := 0, 0
	for y := range H {
		for x := range W {
			if w.At(x, y) != sim.Ember {
				continue
			}
			total++
			for _, d := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
				if !w.At(x+d[0], y+d[1]).Solid() {
					open++
					break
				}
			}
		}
	}
	if open*3 < total {
		t.Fatalf("most veins should show at a cave wall: %d of %d near open space", open, total)
	}
}

func TestPoolsSitInBasins(t *testing.T) {
	l := Generate(2, 11)
	w := l.World
	before := w.Count(sim.Water)
	if before == 0 {
		t.Skip("no water in this cave")
	}
	moved := 0
	snap := make([]sim.Mat, len(w.C))
	for i := range w.C {
		snap[i] = w.C[i].Mat
	}
	for range 120 {
		w.Step(0, H)
	}
	for i := range w.C {
		if (snap[i] == sim.Water) != (w.C[i].Mat == sim.Water) {
			moved++
		}
	}
	if moved > before/3 {
		t.Fatalf("pools should already be at rest: %d of %d water cells changed", moved, before)
	}
}

func TestRouteNeedsRoom(t *testing.T) {
	l := &Level{World: sim.New(W, H, 1), StartX: 50, StartY: 20, ShaftX0: 40, ShaftX1: 60, ShaftY: H - 10}
	if Route(l) == 0 {
		t.Fatal("an empty world should have a way through")
	}
	// A rock floor with a hole narrower than the drone.
	l.World.Fill(0, 400, W, 410, sim.Rock)
	l.World.Fill(100, 400, 100+Body-1, 410, sim.Empty)
	if Passable(l) {
		t.Fatal("a gap narrower than the drone should not count")
	}
	l.World.Fill(100, 400, 100+Body, 410, sim.Empty)
	if !Passable(l) {
		t.Fatal("a gap as wide as the drone should count")
	}
	// Dirt can be dug, lava can't be crossed.
	l.World.Fill(100, 400, 100+Body, 410, sim.Dirt)
	if !Passable(l) {
		t.Fatal("dirt can be dug through")
	}
	l.World.Fill(100, 400, 100+Body, 410, sim.Lava)
	if Passable(l) {
		t.Fatal("lava blocks the way")
	}
}

func TestForcedPathWorks(t *testing.T) {
	l := &Level{World: sim.New(W, H, 1), Seed: 3, StartX: 50, StartY: 20, ShaftX0: 200, ShaftX1: 220, ShaftY: H - 10}
	l.World.Fill(0, 0, W, H, sim.Rock)
	l.World.Fill(40, 10, 60, 30, sim.Empty)
	l.World.Fill(200, H-20, 220, H, sim.Empty)
	l.World.Fill(0, 500, W, 520, sim.Lava)
	l.forcePath()
	if !Passable(l) {
		t.Fatal("forcePath should always open a way")
	}
}
