package game

import (
	"math"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/sim"
)

// State is where a run is.
type State uint8

const (
	Playing State = iota
	Cleared       // reached the shaft: time for the shop
	Won           // cleared the last depth
	Dead
	Scenery // a cave to look at, with no drone: behind the title
)

// What the game tells the screen and the speakers about.
type Happening uint8

const (
	Drilled Happening = iota
	Clinked           // the drill met rock
	Picked            // an ember picked up
	Thrown
	Bounced
	Boom    // an explosion, anywhere near
	Hiss    // water met something hot
	Whoosh  // something caught fire
	Hurt    // the hull took damage
	Freeze  // frost sprayed
	Escaped // reached the shaft
	Wrecked // the drone was destroyed
	Buried
	WispSaw   // a wisp spotted the drone
	WispBurst // a wisp reached the drone
	WispDied  // a wisp was put out
	Landed    // the drone hit the ground hard
)

// Note is one happening, where it happened, and how strong it was.
type Note struct {
	What     Happening
	X, Y     float64
	Strength float64
}

// Run is one attempt, from depth 1 down.
type Run struct {
	Seed    uint64
	Depth   int
	Level   *cave.Level
	Drone   Drone
	Charges []Charge
	Wisps   []Wisp
	State   State
	Up      Upgrades
	Embers  int // in the bank, to spend
	Found   int // embers found this run in all
	Ticks   int // time on this depth
	Total   int // time on the whole run
	Notes   []Note
	cause   string
	buried  bool
}

// NewRun starts a run at depth 1.
func NewRun(seed uint64) *Run {
	r := &Run{Seed: seed}
	r.enter(1)
	r.Drone.Hull = r.Drone.MaxHull
	return r
}

// enter generates a depth and puts a refilled drone at its top.
func (r *Run) enter(depth int) {
	r.Depth = depth
	r.Level = cave.Generate(depth, r.Seed)
	hull := r.Drone.Hull
	r.Drone = Drone{
		X: float64(r.Level.StartX) + 0.5, Y: float64(r.Level.StartY) + 0.5,
		MaxHull: r.Up.MaxHull(), Charges: r.Up.MaxCharges(), Frost: r.Up.MaxFrost(),
	}
	r.Drone.Hull = min(hull, r.Drone.MaxHull)
	r.Charges = nil
	r.spawnWisps(r.Seed)
	r.State = Playing
	r.Ticks = 0
}

// NewScenery makes a cave to look at rather than play: a deep level with no
// drone, centred where it glows most. It sits behind the title.
func NewScenery(seed uint64, depth int) *Run {
	r := &Run{Seed: seed}
	r.enter(depth)
	r.Wisps = nil
	r.State = Scenery
	w := r.Level.World
	best, bx, by := -1.0, r.Drone.X, r.Drone.Y
	for y := 60; y < cave.H-60; y += 10 {
		for x := 70; x < cave.W-70; x += 10 {
			glow := 0.0
			for dy := -50; dy <= 50; dy += 5 {
				for dx := -60; dx <= 60; dx += 5 {
					switch w.At(x+dx, y+dy) {
					case sim.Lava:
						glow += 1
					case sim.Moss, sim.Ember:
						glow += 0.6
					case sim.Empty:
						glow += 0.08
					}
				}
			}
			if glow > best {
				best, bx, by = glow, float64(x), float64(y)
			}
		}
	}
	r.Drone.X, r.Drone.Y = bx, by
	return r
}

// Idle keeps the cave alive when nobody flies: after a depth is cleared,
// once the drone is lost, and behind the title. Charges in the air still
// fall and go off.
func (r *Run) Idle() {
	r.Notes = r.Notes[:0]
	w := r.Level.World
	r.stepCharges(w)
	y0, y1 := r.Band()
	w.Step(y0, y1)
	if r.State == Dead || r.State == Scenery {
		r.listen(w)
	}
}

// Abandon ends the run where it stands.
func (r *Run) Abandon() {
	if r.State == Playing || r.State == Cleared {
		r.State = Dead
		r.cause = "Abandoned"
	}
}

// Seconds is the time the run has been played.
func (r *Run) Seconds() int { return int(float64(r.Total) * Tick) }

// Cause says what destroyed the drone, in a few words.
func (r *Run) Cause() string { return r.cause }

// Band is the rows the world is simulated in: the ones near the drone.
func (r *Run) Band() (int, int) {
	y := int(r.Drone.Y)
	return y - 170, y + 170
}

// Step plays one tick.
func (r *Run) Step(in Input) {
	r.Notes = r.Notes[:0]
	if r.State != Playing {
		return
	}
	r.Ticks++
	r.Total++
	w := r.Level.World
	d := &r.Drone
	fall := d.VY
	d.fly(w, in)
	if fall > 1.0 && d.VY == 0 && !d.Buried {
		r.note(Landed, d.X, d.Y+half, fall)
	}
	if d.Buried && !r.buried {
		r.note(Buried, d.X, d.Y, 1)
	}
	r.buried = d.Buried
	// Tools.
	d.Drilling = false
	if in.Drill {
		if d.Buried {
			d.digOut(w)
		}
		got, clink := d.drill(w, in, r.Up.Drill)
		if got > 0 {
			r.Embers += got
			r.Found += got
			r.note(Picked, d.DrillX, d.DrillY, float64(got))
		}
		if d.Drilling {
			r.note(Drilled, d.DrillX, d.DrillY, 1)
		} else if clink && r.Ticks%8 == 0 {
			r.note(Clinked, d.DrillX, d.DrillY, 1)
		}
	}
	d.Spraying = false
	if in.Frost && d.Frost > 0 {
		d.spray(w, in)
		d.Frost--
		d.Spraying = true
		if r.Ticks%6 == 0 {
			r.note(Freeze, d.X, d.Y, 1)
		}
	}
	if in.Throw && d.Charges > 0 {
		ux, uy := d.aim(in)
		r.Charges = append(r.Charges, Charge{X: d.X + ux*3, Y: d.Y + uy*3, VX: d.VX + ux*2.3, VY: d.VY + uy*2.3, Fuse: ChargeFuse})
		d.Charges--
		r.note(Thrown, d.X, d.Y, 1)
	}
	r.stepCharges(w)
	r.stepWisps()
	// The world.
	y0, y1 := r.Band()
	w.Step(y0, y1)
	r.listen(w)
	r.harm(w)
	if d.hurtCool > 0 {
		d.hurtCool--
	}
	// Done?
	if r.Level.InShaft(cell(d.X), cell(d.Y)) {
		r.note(Escaped, d.X, d.Y, 1)
		if r.Depth >= cave.Deepest {
			r.State = Won
		} else {
			r.State = Cleared
		}
	}
	if d.Hull <= 0 {
		d.Hull = 0
		r.State = Dead
		r.note(Wrecked, d.X, d.Y, 1)
	}
}

func (r *Run) note(h Happening, x, y, s float64) {
	r.Notes = append(r.Notes, Note{h, x, y, s})
}

// stepCharges flies the charges, bounces them and sets them off.
func (r *Run) stepCharges(w *sim.World) {
	keep := r.Charges[:0]
	for _, c := range r.Charges {
		c.Fuse--
		if c.Fuse <= 0 {
			w.Explode(cell(c.X), cell(c.Y), Blast, 1)
			continue
		}
		c.VY += Gravity * 1.4
		if w.At(cell(c.X), cell(c.Y)).P().Kind == sim.Liquid {
			c.VX *= 0.9
			c.VY *= 0.9
		}
		// Bounce off whatever it would enter, one axis at a time.
		if nx := c.X + c.VX; solidAt(w, cell(nx), cell(c.Y)) {
			if math.Abs(c.VX) > 0.4 {
				r.note(Bounced, c.X, c.Y, math.Abs(c.VX))
			}
			c.VX *= -0.45
		} else {
			c.X = nx
		}
		if ny := c.Y + c.VY; solidAt(w, cell(c.X), cell(ny)) {
			if math.Abs(c.VY) > 0.4 {
				r.note(Bounced, c.X, c.Y, math.Abs(c.VY))
			}
			c.VY *= -0.4
			c.VX *= 0.8
		} else {
			c.Y = ny
		}
		keep = append(keep, c)
	}
	r.Charges = keep
}

// listen turns what the world did into notes, and blasts into damage.
func (r *Run) listen(w *sim.World) {
	d := &r.Drone
	for _, e := range w.Events {
		x, y := float64(e.X)+0.5, float64(e.Y)+0.5
		dist := math.Hypot(x-d.X, y-d.Y)
		if dist > 200 {
			continue
		}
		switch e.Kind {
		case sim.Exploded:
			r.note(Boom, x, y, float64(e.Strength))
			r.blastWisps(x, y, e.R)
			reach := float64(e.R) * 1.6
			if dist < reach {
				dmg := 55 * float64(e.Strength) * (1 - dist/reach) * r.Up.Armour()
				r.damage(dmg, "caught in a blast")
				// The blast throws the drone.
				if dist > 0.5 {
					push := 2.5 * (1 - dist/reach)
					d.VX += (d.X - x) / dist * push
					d.VY += (d.Y - y) / dist * push
				}
			}
		case sim.Hissed:
			r.note(Hiss, x, y, float64(e.Strength))
		case sim.Ignited:
			r.note(Whoosh, x, y, float64(e.Strength))
		}
	}
	w.Events = w.Events[:0]
}

// harm applies heat: the drone soaks up the temperature around it, and
// lava and flames burn it directly.
func (r *Run) harm(w *sim.World) {
	d := &r.Drone
	cx, cy := cell(d.X), cell(d.Y)
	hot := float64(sim.Ambient)
	lava, fire := 0, 0
	for y := cy - half - 1; y <= cy+half+1; y++ {
		for x := cx - half - 1; x <= cx+half+1; x++ {
			c := w.Cell(x, y)
			if c == nil {
				continue
			}
			hot = math.Max(hot, float64(c.Temp))
			switch c.Mat {
			case sim.Lava:
				lava++
			case sim.Fire:
				fire++
			}
		}
	}
	shield := r.Up.HeatFactor()
	// The inside warms towards what is outside, and cools when it can.
	target := math.Max(0, (hot-60)/6) * shield
	if d.InLiquid && lava == 0 {
		target = 0
	}
	rate := 0.02
	if target < d.Heat {
		rate = 0.012
		if d.InLiquid {
			rate = 0.06
		}
	}
	d.Heat += (target - d.Heat) * rate
	if d.Heat > 100 {
		r.damage((d.Heat-100)*0.004, "cooked by the heat")
	}
	if lava > 0 {
		r.damage(0.25*float64(min(lava, 6))*shield, "melted in lava")
	}
	if fire > 0 {
		r.damage(0.03*float64(min(fire, 10))*shield, "burnt up")
	}
}

// damage takes hull points and remembers what did it.
func (r *Run) damage(n float64, cause string) {
	if n <= 0 {
		return
	}
	d := &r.Drone
	d.Hull -= n
	if d.Hull <= 0 && r.cause == "" {
		r.cause = cause
	}
	if d.hurtCool == 0 && n > 0.05 {
		r.note(Hurt, d.X, d.Y, n)
		d.hurtCool = 12
	}
}

// Descend leaves the shop for the next depth.
func (r *Run) Descend() {
	if r.State != Cleared {
		return
	}
	r.enter(r.Depth + 1)
}

// Score is how a run ranks: depth counts most, then embers found.
func (r *Run) Score() int {
	reached := r.Depth
	if r.State == Won {
		reached++
	}
	return reached*1000 + r.Found
}
