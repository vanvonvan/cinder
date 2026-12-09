package game

import (
	"math"
	"testing"

	"github.com/vanvonvan/cinder/internal/sim"
)

func noted(r *Run, h Happening) bool {
	for _, n := range r.Notes {
		if n.What == h {
			return true
		}
	}
	return false
}

func TestWispsComeDeeper(t *testing.T) {
	if WispsFor(1) != 0 || WispsFor(2) != 0 {
		t.Fatal("the first depths have no wisps")
	}
	for d := 3; d < 10; d++ {
		if WispsFor(d+1) < WispsFor(d) {
			t.Fatal("deeper should never have fewer wisps")
		}
	}
	r := NewRun(4)
	r.enter(6)
	if len(r.Wisps) != WispsFor(6) {
		t.Fatalf("depth 6 should have %d wisps, got %d", WispsFor(6), len(r.Wisps))
	}
	for _, k := range r.Wisps {
		if r.Level.World.At(cell(k.X), cell(k.Y)) != sim.Empty {
			t.Fatal("wisps start in open air")
		}
		if math.Hypot(k.X-float64(r.Level.StartX), k.Y-float64(r.Level.StartY)) < 140 {
			t.Fatal("wisps start far from the drone")
		}
	}
}

func TestWispHuntsAndBursts(t *testing.T) {
	r := room(30.5, 90.5)
	r.Wisps = []Wisp{{X: 90, Y: 60, Heat: 1}}
	saw, burst := false, false
	for range 400 {
		r.Step(Input{Up: r.Drone.Y > 90})
		saw = saw || noted(r, WispSaw)
		burst = burst || noted(r, WispBurst)
		if burst {
			break
		}
	}
	if !saw || !burst {
		t.Fatalf("a wisp in sight should hunt and reach the drone: saw %v, burst %v", saw, burst)
	}
	if r.Drone.Hull >= 100 || len(r.Wisps) != 0 {
		t.Fatalf("the burst should hurt and use the wisp up: hull %.1f, wisps %d", r.Drone.Hull, len(r.Wisps))
	}
}

func TestWispCantSeeThroughRock(t *testing.T) {
	r := room(20.5, 90.5)
	r.Level.World.Fill(50, 3, 54, 100, sim.Rock) // a wall to the ceiling
	r.Wisps = []Wisp{{X: 90, Y: 80, Heat: 1}}
	for range 300 {
		r.Step(Input{Up: r.Drone.Y > 90})
	}
	if len(r.Wisps) == 0 || r.Wisps[0].Hunting {
		t.Fatal("a wisp behind rock should not hunt")
	}
	if r.Wisps[0].X < 54 {
		t.Fatal("a wisp should not pass through rock")
	}
}

func TestWaterPutsWispsOut(t *testing.T) {
	r := room(20.5, 40.5)
	r.Level.World.Fill(60, 80, 117, 100, sim.Water)
	r.Wisps = []Wisp{{X: 90, Y: 92, Heat: 1}}
	died := false
	for range 30 {
		r.Step(Input{Up: true})
		died = died || noted(r, WispDied)
	}
	if len(r.Wisps) != 0 || !died {
		t.Fatal("a wisp in water should go out")
	}
}

func TestFrostKillsWisps(t *testing.T) {
	r := room(30.5, 90.5)
	r.Wisps = []Wisp{{X: 45, Y: 90, Heat: 1}}
	for range 60 {
		r.Step(Input{Frost: true, AimX: r.Wisps0X(), AimY: 90, Up: r.Drone.Y > 90})
		if len(r.Wisps) == 0 {
			return
		}
	}
	t.Fatal("frost should put a wisp out")
}

// Wisps0X is where the first wisp is, or far away when there is none.
func (r *Run) Wisps0X() float64 {
	if len(r.Wisps) == 0 {
		return 1000
	}
	return r.Wisps[0].X
}

func TestBlastKillsWisps(t *testing.T) {
	r := room(20.5, 90.5)
	r.Wisps = []Wisp{{X: 80, Y: 50, Heat: 1}, {X: 110, Y: 20, Heat: 1}}
	r.Level.World.Explode(80, 52, 10, 1)
	r.Step(Input{})
	if len(r.Wisps) != 1 || r.Wisps[0].X < 100 {
		t.Fatalf("only the wisp in the blast should die, %d left", len(r.Wisps))
	}
}

func TestWispSetsOilAlight(t *testing.T) {
	r := room(10.5, 20.5)
	r.Level.World.Fill(4, 30, 10, 100, sim.Rock) // keep the drone out of sight
	r.Level.World.Fill(40, 88, 117, 100, sim.Oil)
	r.Wisps = []Wisp{{X: 80, Y: 85, Heat: 1}}
	lit := false
	for range 200 {
		r.Step(Input{Up: r.Drone.Y > 20})
		if r.Level.World.Count(sim.Fire) > 0 {
			lit = true
			break
		}
	}
	if !lit {
		t.Fatal("a wisp over oil should set it alight")
	}
}

func TestWispsStayOutOfRock(t *testing.T) {
	r := NewRun(11)
	r.enter(8)
	for range 600 {
		r.Step(Input{Up: r.Drone.Y > float64(r.Level.StartY)})
		for _, k := range r.Wisps {
			if r.Level.World.At(cell(k.X), cell(k.Y)).Solid() {
				t.Fatalf("a wisp is inside %v", r.Level.World.At(cell(k.X), cell(k.Y)))
			}
		}
	}
}

func TestHardLandingIsFelt(t *testing.T) {
	r := room(60.5, 20.5)
	landed := false
	for range 200 {
		r.Step(Input{})
		landed = landed || noted(r, Landed)
	}
	if !landed {
		t.Fatal("falling onto the floor should be noted")
	}
}
