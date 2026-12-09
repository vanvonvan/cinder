package game

import (
	"math"
	"testing"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/sim"
)

// room makes a run in a small hand-built cave: rock walls, a rock floor at
// y 100 and the shaft far away, with the drone at x, y.
func room(x, y float64) *Run {
	w := sim.New(120, 200, 1)
	w.Fill(0, 0, 3, 200, sim.Rock)
	w.Fill(117, 0, 120, 200, sim.Rock)
	w.Fill(0, 100, 120, 200, sim.Rock)
	r := &Run{Seed: 1, Depth: 1, Level: &cave.Level{World: w, Depth: 1, ShaftX0: 200, ShaftX1: 210, ShaftY: 1000}}
	r.Drone = Drone{X: x, Y: y, MaxHull: 100, Hull: 100, Charges: 3, Frost: 150}
	return r
}

func steps(r *Run, n int, in Input) {
	for range n {
		r.Step(in)
	}
}

func TestFallsAndLands(t *testing.T) {
	r := room(60.5, 40.5)
	steps(r, 200, Input{})
	if got := r.Drone.Y; got < 96 || got > 98 {
		t.Fatalf("the drone should rest on the floor at y 97.x, got %.2f", got)
	}
	if r.Drone.VY != 0 {
		t.Fatalf("resting drone should not be moving, vy %.3f", r.Drone.VY)
	}
}

func TestThrustLiftsAndSteers(t *testing.T) {
	r := room(60.5, 90.5)
	steps(r, 30, Input{Up: true})
	if r.Drone.Y >= 90 {
		t.Fatalf("holding up should lift the drone, y %.2f", r.Drone.Y)
	}
	x := r.Drone.X
	steps(r, 30, Input{Up: true, Right: true})
	if r.Drone.X <= x+5 {
		t.Fatal("right should move it right")
	}
	steps(r, 300, Input{Up: true, Right: true})
	if r.Drone.X > 117-half {
		t.Fatalf("the wall should stop it, x %.2f", r.Drone.X)
	}
	steps(r, 300, Input{Up: true})
	if r.Drone.Y < half {
		t.Fatalf("it should not leave the world, y %.2f", r.Drone.Y)
	}
}

func TestStepsUpLedges(t *testing.T) {
	r := room(40.5, 97.5)
	r.Level.World.Fill(50, 99, 120, 100, sim.Rock) // a ledge one cell high
	steps(r, 100, Input{Right: true})
	if r.Drone.X < 60 {
		t.Fatalf("the drone should climb a one-cell ledge, x %.2f", r.Drone.X)
	}
}

func TestNeverInsideRock(t *testing.T) {
	r := room(60.5, 50.5)
	w := r.Level.World
	// Some obstacles.
	w.Fill(30, 60, 50, 64, sim.Rock)
	w.Fill(70, 30, 74, 90, sim.Rock)
	inputs := []Input{{Up: true}, {Left: true}, {Right: true, Up: true}, {Down: true}, {Left: true, Down: true}, {}}
	for i := range 3000 {
		in := inputs[(i/23)%len(inputs)]
		r.Step(in)
		if !boxFree(w, cell(r.Drone.X), cell(r.Drone.Y)) {
			t.Fatalf("tick %d: the drone is inside something at %.2f, %.2f", i, r.Drone.X, r.Drone.Y)
		}
	}
}

func TestDrillDigsDirtAndFindsEmbers(t *testing.T) {
	r := room(60.5, 50.5)
	w := r.Level.World
	w.Fill(66, 40, 90, 60, sim.Dirt)
	w.Set(67, 50, sim.Ember)
	w.Set(68, 50, sim.Ember)
	in := Input{Drill: true, AimX: 80, AimY: 50.5, Up: true}
	dirt := w.Count(sim.Dirt)
	steps(r, 20, in)
	if w.Count(sim.Dirt) >= dirt {
		t.Fatal("the drill should dig dirt")
	}
	if r.Embers != 2 || r.Found != 2 {
		t.Fatalf("drilling ember ore should bank it: %d embers", r.Embers)
	}
	// Rock clinks and stays.
	r = room(60.5, 97.5)
	rock := r.Level.World.Count(sim.Rock)
	clinks := 0
	for range 40 {
		r.Step(Input{Drill: true, AimX: 60, AimY: 140})
		for _, n := range r.Notes {
			if n.What == Clinked {
				clinks++
			}
		}
	}
	if r.Level.World.Count(sim.Rock) != rock {
		t.Fatal("the drill must not dig rock")
	}
	if clinks == 0 {
		t.Fatal("drilling rock should clink")
	}
}

func TestDrillUpgradeDigsFaster(t *testing.T) {
	dug := func(level int) int {
		r := room(60.5, 50.5)
		r.Up.Drill = level
		w := r.Level.World
		w.Fill(64, 20, 117, 80, sim.Dirt)
		before := w.Count(sim.Dirt)
		steps(r, 10, Input{Drill: true, AimX: 100, AimY: 50.5, Up: true})
		return before - w.Count(sim.Dirt)
	}
	if dug(3) <= dug(0) {
		t.Fatalf("a better drill should dig more: %d vs %d", dug(3), dug(0))
	}
}

func TestChargeBreaksRockAndHurtsNearby(t *testing.T) {
	r := room(30.5, 97.5)
	rock := r.Level.World.Count(sim.Rock)
	r.Step(Input{Throw: true, AimX: 90, AimY: 70})
	if r.Drone.Charges != 2 || len(r.Charges) != 1 {
		t.Fatal("throwing should use a charge")
	}
	r.Step(Input{Throw: true, AimX: 90, AimY: 70}) // a second one
	steps(r, ChargeFuse+5, Input{})
	if len(r.Charges) != 0 {
		t.Fatal("charges should go off")
	}
	if r.Level.World.Count(sim.Rock) >= rock {
		t.Fatal("a charge should break rock")
	}
	if r.Drone.Hull < 100 {
		t.Fatalf("a charge thrown far should not hurt, hull %.1f", r.Drone.Hull)
	}
	// Dropped at its feet, it hurts.
	r = room(60.5, 97.5)
	r.Step(Input{Throw: true, AimX: 60.5, AimY: 99})
	steps(r, ChargeFuse+5, Input{})
	if r.Drone.Hull >= 80 {
		t.Fatalf("a charge at the drone's feet should hurt a lot, hull %.1f", r.Drone.Hull)
	}
	// No charges, no throw.
	r = room(60.5, 50.5)
	r.Drone.Charges = 0
	r.Step(Input{Throw: true, AimX: 90, AimY: 50})
	if len(r.Charges) != 0 {
		t.Fatal("can't throw without charges")
	}
}

func TestFrostFreezesAndRunsOut(t *testing.T) {
	r := room(30.5, 97.5)
	w := r.Level.World
	w.Fill(40, 90, 50, 100, sim.Water)
	w.Fill(40, 80, 50, 81, sim.Rock) // a lid, so the water stays
	in := Input{Frost: true, AimX: 45, AimY: 95}
	steps(r, 60, in)
	if w.Count(sim.Ice) == 0 {
		t.Fatal("frost should freeze water")
	}
	r.Drone.Frost = 1
	steps(r, 2, in)
	if r.Drone.Frost != 0 || r.Drone.Spraying {
		t.Fatal("the tank should run dry and stop spraying")
	}

	r = room(30.5, 97.5)
	w = r.Level.World
	w.Fill(40, 92, 50, 100, sim.Lava)
	steps(r, 50, Input{Frost: true, AimX: 45, AimY: 96})
	if w.Count(sim.Stone) == 0 {
		t.Fatal("frost should turn lava into stone")
	}

	r = room(30.5, 97.5)
	w = r.Level.World
	w.Fill(40, 90, 50, 100, sim.Fire)
	steps(r, 3, Input{Frost: true, AimX: 45, AimY: 95})
	if w.Count(sim.Fire) > 30 {
		t.Fatalf("frost should put fire out, %d left", w.Count(sim.Fire))
	}
}

func TestLavaKills(t *testing.T) {
	r := room(60.5, 60.5)
	r.Level.World.Fill(3, 70, 117, 100, sim.Lava)
	steps(r, 600, Input{})
	if r.State != Dead {
		t.Fatalf("falling into lava should destroy the drone, hull %.1f", r.Drone.Hull)
	}
	if r.Cause() == "" {
		t.Fatal("death should have a cause")
	}
	// A shield makes it last longer.
	life := func(shield int) int {
		r := room(60.5, 60.5)
		r.Up.Shield = shield
		r.Level.World.Fill(3, 70, 117, 100, sim.Lava)
		for i := range 2000 {
			r.Step(Input{})
			if r.State == Dead {
				return i
			}
		}
		return 2000
	}
	if life(3) <= life(0) {
		t.Fatal("a heat shield should help in lava")
	}
}

func TestWaterCools(t *testing.T) {
	r := room(60.5, 90.5)
	r.Level.World.Fill(3, 80, 117, 100, sim.Water)
	r.Drone.Heat = 90
	steps(r, 120, Input{})
	if r.Drone.Heat > 20 {
		t.Fatalf("water should cool the drone, heat %.1f", r.Drone.Heat)
	}
	if !r.Drone.InLiquid {
		t.Fatal("the drone should know it is in water")
	}
}

func TestHotAirHurtsSlowly(t *testing.T) {
	r := room(60.5, 97.5)
	for range 400 {
		for i := range r.Level.World.C {
			r.Level.World.C[i].Temp = 900
		}
		r.Step(Input{})
	}
	if r.Drone.Heat < 100 {
		t.Fatalf("the drone should heat up in a hot cave, heat %.1f", r.Drone.Heat)
	}
	if r.Drone.Hull >= 100 || r.Drone.Hull < 40 {
		t.Fatalf("heat should wear the hull down slowly, hull %.1f", r.Drone.Hull)
	}
}

func TestBuriedThenDigsOut(t *testing.T) {
	r := room(60.5, 97.5)
	w := r.Level.World
	w.Fill(45, 85, 76, 100, sim.Sand)
	r.Step(Input{})
	if !r.Drone.Buried {
		t.Fatal("sand all around should bury the drone")
	}
	for range 120 {
		r.Step(Input{Drill: true, AimX: 60.5, AimY: 40, Up: true})
	}
	if r.Drone.Buried {
		t.Fatal("drilling should dig the drone free")
	}
}

func TestReachingTheShaft(t *testing.T) {
	r := room(60.5, 90.5)
	r.Level.ShaftX0, r.Level.ShaftX1, r.Level.ShaftY = 50, 70, 95
	steps(r, 60, Input{})
	if r.State != Cleared {
		t.Fatalf("the drone should clear the depth at the shaft, state %d", r.State)
	}
	hull := r.Drone.Hull
	r.Step(Input{Left: true})
	if r.Drone.Hull != hull || r.Ticks > 100 {
		t.Fatal("nothing should happen after clearing")
	}
	r = room(60.5, 90.5)
	r.Depth = cave.Deepest
	r.Level.ShaftX0, r.Level.ShaftX1, r.Level.ShaftY = 50, 70, 95
	steps(r, 60, Input{})
	if r.State != Won {
		t.Fatal("clearing the last depth wins")
	}
	if r.Score() <= (cave.Deepest)*1000 {
		t.Fatalf("a win should score above any loss, %d", r.Score())
	}
}

func TestShop(t *testing.T) {
	r := room(60.5, 90.5)
	r.Embers = 100
	if r.Buy(PartDrill) {
		t.Fatal("can't shop while playing")
	}
	r.State = Cleared
	c := r.Cost(PartDrill)
	if c != Parts[PartDrill].Base {
		t.Fatalf("first level costs the base, got %d", c)
	}
	if !r.Buy(PartDrill) || r.Up.Drill != 1 || r.Embers != 100-c {
		t.Fatal("buying should raise the level and take the embers")
	}
	if r.Cost(PartDrill) != 2*c {
		t.Fatal("each level costs more")
	}
	r.Embers = 0
	if r.Buy(PartLamp) {
		t.Fatal("can't buy without embers")
	}
	r.Embers = 10000
	for range 10 {
		r.Buy(PartCharges)
	}
	if r.Up.Charges != MaxLevel || r.Cost(PartCharges) != 0 {
		t.Fatal("parts stop at the top level")
	}
	r.Drone.Hull = 50
	before := r.Drone.MaxHull
	r.Buy(PartHull)
	if r.Drone.MaxHull <= before || r.Drone.Hull <= 50 {
		t.Fatal("new plating raises the hull")
	}
	r.Embers = 2
	r.Drone.Hull = 10
	if !r.Repair() || r.Drone.Hull != 16 || r.Embers != 0 {
		t.Fatalf("repair spends what the bank has: hull %.0f, embers %d", r.Drone.Hull, r.Embers)
	}
	r.Embers = 1000
	r.Repair()
	if r.Drone.Hull != r.Drone.MaxHull {
		t.Fatal("enough embers repair it all")
	}
	if r.Repair() {
		t.Fatal("nothing to repair")
	}
	for p := Part(0); p < NumParts; p++ {
		if Parts[p].Name == "" || Parts[p].Says == "" {
			t.Errorf("part %d needs words for the shop", p)
		}
	}
}

func TestRealRunDescends(t *testing.T) {
	r := NewRun(7)
	if r.Depth != 1 || r.Drone.Hull != 100 || r.Drone.Charges != 3 {
		t.Fatalf("a new run starts full at depth 1: %+v", r.Drone)
	}
	if !boxFree(r.Level.World, cell(r.Drone.X), cell(r.Drone.Y)) {
		t.Fatal("the drone should start in open air")
	}
	steps(r, 60, Input{})
	if r.Drone.Buried || r.State != Playing {
		t.Fatal("the start should be safe")
	}
	r.State = Cleared
	r.Drone.Hull = 60
	r.Drone.Charges = 0
	r.Up.Charges = 1
	r.Descend()
	if r.Depth != 2 || r.State != Playing {
		t.Fatal("descend should enter depth 2")
	}
	if r.Drone.Hull != 60 || r.Drone.Charges != 5 {
		t.Fatalf("damage carries over, tools refill: hull %.0f, charges %d", r.Drone.Hull, r.Drone.Charges)
	}
	r.Descend()
	if r.Depth != 2 {
		t.Fatal("can only descend from the shop")
	}
}

func TestStartsAreSafeEverywhere(t *testing.T) {
	for seed := uint64(1); seed <= 4; seed++ {
		for _, depth := range []int{1, 5, 10} {
			r := NewRun(seed)
			r.enter(depth)
			r.Drone.Hull = 100
			steps(r, 120, Input{})
			if r.State != Playing || r.Drone.Hull < 100 {
				t.Errorf("seed %d depth %d: the first two seconds should be safe (hull %.1f)", seed, depth, r.Drone.Hull)
			}
		}
	}
}

func TestBlastThrowsTheDrone(t *testing.T) {
	r := room(60.5, 50.5)
	r.Level.World.Explode(50, 50, 8, 1)
	r.Step(Input{})
	if r.Drone.VX <= 0 {
		t.Fatal("a blast on the left should push the drone right")
	}
	if math.IsNaN(r.Drone.X) {
		t.Fatal("bad position")
	}
}

func TestSceneryHasNoDroneAndGlows(t *testing.T) {
	r := NewScenery(7, 6)
	if r.State != Scenery || len(r.Wisps) != 0 {
		t.Fatal("scenery has no drone and no wisps")
	}
	w := r.Level.World
	hot := 0
	for dy := -60; dy <= 60; dy++ {
		for dx := -80; dx <= 80; dx++ {
			if m := w.At(int(r.Drone.X)+dx, int(r.Drone.Y)+dy); m == sim.Lava || m == sim.Moss {
				hot++
			}
		}
	}
	if hot < 50 {
		t.Fatalf("the view should be on something glowing, found %d cells", hot)
	}
	r.Step(Input{Up: true})
	if r.Ticks != 0 {
		t.Fatal("scenery can't be flown")
	}
	r.Idle()
}

func TestIdleKeepsTheWorldGoing(t *testing.T) {
	r := room(60.5, 97.5)
	r.Level.World.Set(30, 50, sim.Sand)
	r.State = Cleared
	for range 30 {
		r.Idle()
	}
	if r.Level.World.At(30, 50) == sim.Sand {
		t.Fatal("sand should still fall after the depth is cleared")
	}
}

func TestIdleChargesStillGoOff(t *testing.T) {
	r := room(60.5, 97.5)
	r.Charges = []Charge{{X: 30, Y: 90, Fuse: 3}}
	r.State = Dead
	boomed := false
	for range 10 {
		r.Idle()
		for _, n := range r.Notes {
			boomed = boomed || n.What == Boom
		}
	}
	if !boomed {
		t.Fatal("a charge thrown before the end should still go off")
	}
}

func TestAbandon(t *testing.T) {
	r := room(60.5, 97.5)
	r.Total = 600
	r.Abandon()
	if r.State != Dead || r.Cause() != "Abandoned" || r.Seconds() != 10 {
		t.Fatal("abandoning ends the run")
	}
	r2 := room(60.5, 97.5)
	r2.State = Won
	r2.Abandon()
	if r2.State != Won {
		t.Fatal("a won run stays won")
	}
}
