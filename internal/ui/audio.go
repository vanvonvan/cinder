package ui

import (
	"math"

	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/render"
	"github.com/vanvonvan/cinder/internal/sim"
	"github.com/vanvonvan/cinder/internal/sound"
)

// Player is what the game needs from the sound engine.
type Player interface {
	SetBeds(sound.Beds)
	SetMaster(float64)
	Play(sound.Event)
}

// silent is used when there is no sound device.
type silent struct{}

func (silent) SetBeds(sound.Beds) {}
func (silent) SetMaster(float64)  {}
func (silent) Play(sound.Event)   {}

// ears turns what happens in the game into sound.
type ears struct {
	p        Player
	combo    int // embers picked up in a row, for a rising chime
	lastPick int
	lastHiss int
	near     [2]float64 // lava and fire near the drone, measured now and then
	tick     int
}

// hear sets the steady sounds and plays this tick's single sounds.
func (e *ears) hear(run *game.Run, in game.Input, r *render.Renderer) {
	e.tick++
	d := &run.Drone
	playing := run.State == game.Playing
	if e.tick%10 == 0 {
		e.near = nearby(run.Level.World, d.X, d.Y)
	}
	b := sound.Beds{Lava: e.near[0], Fire: e.near[1]}
	if playing && !d.Buried {
		if in.Up {
			b.Thrust = 1
		} else if in.Left || in.Right || in.Down {
			b.Thrust = 0.45
		}
	}
	if playing && d.Drilling {
		b.Drill, b.Grind = 1, 0.8
	}
	if playing && d.Spraying {
		b.Frost = 1
	}
	e.p.SetBeds(b)
	cx := r.CamX + render.ViewW/2
	for _, n := range run.Notes {
		ev := sound.Event{Pan: (n.X - cx) / (render.ViewW / 2), Gain: 1 / (1 + math.Hypot(n.X-d.X, n.Y-d.Y)/70), Pitch: 1}
		switch n.What {
		case game.Boom:
			ev.Kind = sound.Boom
			ev.Gain *= 0.6 + n.Strength
			ev.Pitch = 1.2 - 0.3*math.Min(1, n.Strength)
		case game.Hiss:
			if e.tick-e.lastHiss < 8 {
				continue
			}
			e.lastHiss = e.tick
			ev.Kind, ev.Gain = sound.Hiss, ev.Gain*0.6
		case game.Whoosh:
			ev.Kind = sound.Whoosh
		case game.Hurt:
			ev.Kind, ev.Pan = sound.Hurt, 0
			ev.Pitch = 0.9 + 0.2*math.Sin(float64(e.tick))
		case game.Clinked:
			ev.Kind, ev.Gain = sound.Clink, 0.5
		case game.Picked:
			if e.tick-e.lastPick > 40 {
				e.combo = 0
			}
			e.combo++
			e.lastPick = e.tick
			ev.Kind, ev.Gain = sound.Pick, 0.55
			ev.Pitch = math.Pow(2, float64(min(e.combo-1, 12))/12) // up a semitone each time
		case game.Thrown:
			ev.Kind, ev.Pan = sound.Throw, 0
		case game.Bounced:
			ev.Kind, ev.Gain = sound.Bounce, ev.Gain*math.Min(1, n.Strength)
		case game.Freeze:
			ev.Kind, ev.Gain = sound.Freeze, 0.5
		case game.Escaped:
			ev.Kind, ev.Pan, ev.Gain = sound.Escape, 0, 0.8
		case game.Wrecked:
			ev.Kind, ev.Pan, ev.Gain = sound.Wreck, 0, 1
		case game.WispSaw:
			ev.Kind = sound.Screech
		case game.WispBurst:
			ev.Kind = sound.Burst
		case game.WispDied:
			ev.Kind = sound.Fizzle
		case game.Landed:
			ev.Kind, ev.Gain = sound.Thud, math.Min(1, n.Strength*0.6)
		case game.Buried:
			ev.Kind, ev.Pitch = sound.Thud, 0.6
		default:
			continue
		}
		e.p.Play(ev)
	}
}

// nearby measures how much lava and fire is around a point, 0 to 1 each.
func nearby(w *sim.World, x, y float64) [2]float64 {
	var lava, fire float64
	cx, cy := int(x), int(y)
	for dy := -48; dy <= 48; dy += 3 {
		for dx := -60; dx <= 60; dx += 3 {
			k := 1 / (1 + math.Hypot(float64(dx), float64(dy))/20)
			switch w.At(cx+dx, cy+dy) {
			case sim.Lava:
				lava += k
			case sim.Fire:
				fire += k * 3
			}
		}
	}
	return [2]float64{math.Min(1, lava/25), math.Min(1, fire/12)}
}
