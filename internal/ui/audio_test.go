package ui

import (
	"testing"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/render"
	"github.com/vanvonvan/cinder/internal/sim"
	"github.com/vanvonvan/cinder/internal/sound"
)

type recorder struct {
	beds   []sound.Beds
	events []sound.Event
	master float64
}

func (r *recorder) SetBeds(b sound.Beds) { r.beds = append(r.beds, b) }
func (r *recorder) SetMaster(v float64)  { r.master = v }
func (r *recorder) Play(e sound.Event)   { r.events = append(r.events, e) }

func (r *recorder) count(k sound.Kind) int {
	n := 0
	for _, e := range r.events {
		if e.Kind == k {
			n++
		}
	}
	return n
}

func room() *game.Run {
	w := sim.New(cave.W, 300, 1)
	w.Fill(0, 200, cave.W, 300, sim.Rock)
	run := &game.Run{Seed: 1, Depth: 1, Level: &cave.Level{World: w, Depth: 1, ShaftX0: 900, ShaftX1: 910, ShaftY: 9000}}
	run.Drone = game.Drone{X: 100.5, Y: 197.5, MaxHull: 100, Hull: 100, Charges: 3, Frost: 100}
	return run
}

func TestEarsFollowTheDrone(t *testing.T) {
	rec := &recorder{}
	e := ears{p: rec}
	run := room()
	r := &render.Renderer{}
	in := game.Input{Up: true}
	run.Step(in)
	e.hear(run, in, r)
	if b := rec.beds[len(rec.beds)-1]; b.Thrust != 1 || b.Drill != 0 {
		t.Fatalf("thrusting should sound the thrusters only: %+v", b)
	}
	run.Level.World.Fill(110, 150, 200, 200, sim.Dirt)
	in = game.Input{Drill: true, AimX: 130, AimY: run.Drone.Y}
	for range 3 {
		run.Step(in)
		e.hear(run, in, r)
	}
	if b := rec.beds[len(rec.beds)-1]; b.Drill == 0 || b.Grind == 0 {
		t.Fatalf("drilling dirt should sound the drill: %+v", b)
	}
}

func TestEarsPlayEvents(t *testing.T) {
	rec := &recorder{}
	e := ears{p: rec}
	run := room()
	r := &render.Renderer{}
	run.Level.World.Explode(160, 150, 8, 1)
	run.Step(game.Input{})
	e.hear(run, game.Input{}, r)
	if rec.count(sound.Boom) != 1 {
		t.Fatal("a blast should boom")
	}
	// Embers in a row chime higher each time.
	for i := range 4 {
		run.Notes = []game.Note{{What: game.Picked, X: run.Drone.X, Y: run.Drone.Y, Strength: 1}}
		e.tick += 5
		e.hear(&game.Run{Level: run.Level, Drone: run.Drone, Notes: run.Notes}, game.Input{}, r)
		_ = i
	}
	var picks []float64
	for _, ev := range rec.events {
		if ev.Kind == sound.Pick {
			picks = append(picks, ev.Pitch)
		}
	}
	if len(picks) != 4 || picks[3] <= picks[0] {
		t.Fatalf("a run of embers should rise in pitch: %v", picks)
	}
}

func TestEarsPanAndDistance(t *testing.T) {
	rec := &recorder{}
	e := ears{p: rec}
	run := room()
	r := &render.Renderer{CamX: 0}
	run.Notes = []game.Note{{What: game.Whoosh, X: 10, Y: 197}, {What: game.Whoosh, X: 230, Y: 197}, {What: game.Whoosh, X: 100, Y: 10}}
	e.hear(&game.Run{Level: run.Level, Drone: run.Drone, Notes: run.Notes, State: game.Playing}, game.Input{}, r)
	if len(rec.events) != 3 {
		t.Fatal("three whooshes")
	}
	if rec.events[0].Pan >= 0 || rec.events[1].Pan <= 0 {
		t.Fatalf("left things sound left, right things right: %v %v", rec.events[0].Pan, rec.events[1].Pan)
	}
	if rec.events[2].Gain >= rec.events[0].Gain {
		t.Fatal("far things should be quieter")
	}
}

func TestNearbyLava(t *testing.T) {
	w := sim.New(cave.W, 300, 1)
	if n := nearby(w, 100, 100); n[0] != 0 || n[1] != 0 {
		t.Fatal("nothing near")
	}
	w.Fill(80, 110, 140, 130, sim.Lava)
	if n := nearby(w, 100, 100); n[0] < 0.5 {
		t.Fatalf("a lake of lava nearby should rumble loudly: %.2f", n[0])
	}
}
