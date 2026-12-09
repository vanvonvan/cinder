// Package game is the rules of Cinder: the drone, its tools, damage, the
// run from depth to depth, and the shop. It knows nothing about drawing.
package game

import (
	"math"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/sim"
)

// Tick is one step of the game: 60 a second.
const Tick = 1.0 / 60

// Tuning, in cells and ticks.
const (
	Gravity    = 0.045
	ThrustUp   = 0.115
	ThrustSide = 0.075
	ThrustDown = 0.03
	MaxSpeed   = 1.7
	AirDrag    = 0.965 // velocity kept per tick in air
	WaterDrag  = 0.86  // and in liquid
	Reach      = 18.0  // how far the drill and frost reach
	half       = cave.Body / 2
)

// Input is what the player is doing this tick.
type Input struct {
	Up, Down, Left, Right bool
	AimX, AimY            float64 // where the mouse points, in world cells
	Drill                 bool    // held
	Throw                 bool    // pressed this tick
	Frost                 bool    // held
}

// Drone is the player's machine. X, Y is its centre.
type Drone struct {
	X, Y, VX, VY   float64
	Hull, MaxHull  float64
	Heat           float64 // inside temperature, 0 to 100: over 100 the hull suffers
	Frost          float64 // frost left, in ticks of spraying
	Charges        int
	Buried         bool // stuck in sand or rubble until it digs out
	InLiquid       bool
	Drilling       bool // the drill hit something this tick
	DrillX, DrillY float64
	Spraying       bool
	hurtCool       int
}

// Charge is a thrown explosive.
type Charge struct {
	X, Y, VX, VY float64
	Fuse         int
}

// ChargeFuse is how long a charge takes to go off.
const ChargeFuse = 95

// Blast is the radius of a charge's explosion.
const Blast = 11

// solidAt reports whether the cell under a point blocks the drone.
func solidAt(w *sim.World, x, y int) bool { return w.At(x, y).Solid() }

// boxFree reports whether the drone fits with its centre at cell cx, cy.
func boxFree(w *sim.World, cx, cy int) bool {
	for y := cy - half; y <= cy+half; y++ {
		for x := cx - half; x <= cx+half; x++ {
			if solidAt(w, x, y) {
				return false
			}
		}
	}
	return true
}

// overlap counts solid cells inside the drone.
func overlap(w *sim.World, cx, cy int) int {
	n := 0
	for y := cy - half; y <= cy+half; y++ {
		for x := cx - half; x <= cx+half; x++ {
			if solidAt(w, x, y) {
				n++
			}
		}
	}
	return n
}

func cell(v float64) int { return int(math.Floor(v)) }

// fly moves the drone by its velocity one cell at a time, stopping at walls
// and stepping up small ledges, so it never passes through anything.
func (d *Drone) fly(w *sim.World, in Input) {
	cx, cy := cell(d.X), cell(d.Y)
	// Sand poured on top of us? Climb out if there is room close by,
	// otherwise we are buried until we dig.
	if overlap(w, cx, cy) > 0 {
		d.Buried = true
		for _, off := range [][2]int{{0, -1}, {0, -2}, {-1, 0}, {1, 0}, {-1, -1}, {1, -1}, {0, -3}, {0, 1}} {
			if boxFree(w, cx+off[0], cy+off[1]) {
				d.X += float64(off[0])
				d.Y += float64(off[1])
				d.Buried = false
				break
			}
		}
		if d.Buried {
			d.VX, d.VY = 0, 0
			return
		}
		cx, cy = cell(d.X), cell(d.Y)
	} else {
		d.Buried = false
	}
	d.InLiquid = w.At(cx, cy).P().Kind == sim.Liquid
	// Forces.
	ax, ay := 0.0, Gravity
	if in.Up {
		ay -= ThrustUp
	}
	if in.Down {
		ay += ThrustDown
	}
	if in.Left {
		ax -= ThrustSide
	}
	if in.Right {
		ax += ThrustSide
	}
	d.VX += ax
	d.VY += ay
	drag := AirDrag
	if d.InLiquid {
		drag = WaterDrag
		d.VY -= Gravity * 0.6 // it floats a little
	}
	if !in.Left && !in.Right {
		drag *= 0.93 // brake sideways when not steering
	}
	d.VX *= drag
	d.VY *= AirDrag
	if d.InLiquid {
		d.VY *= WaterDrag
	}
	if s := math.Hypot(d.VX, d.VY); s > MaxSpeed {
		d.VX, d.VY = d.VX/s*MaxSpeed, d.VY/s*MaxSpeed
	}
	// Move along x, then y, cell by cell.
	d.X = d.slide(w, d.X, d.VX, true)
	d.Y = d.slide(w, d.Y, d.VY, false)
}

// slide moves one axis and returns the new coordinate.
func (d *Drone) slide(w *sim.World, pos, v float64, horizontal bool) float64 {
	target := pos + v
	for {
		from, to := cell(pos), cell(target)
		if from == to {
			return target
		}
		step := 1
		if to < from {
			step = -1
		}
		nx, ny := cell(d.X), cell(d.Y)
		if horizontal {
			nx = from + step
		} else {
			ny = from + step
		}
		if !boxFree(w, nx, ny) {
			// Step up a ledge one or two cells high when moving sideways.
			if horizontal {
				for up := 1; up <= 2; up++ {
					if boxFree(w, nx, ny-up) {
						d.Y -= float64(up)
						ny -= up
						goto moved
					}
				}
			}
			if horizontal {
				d.VX = 0
			} else {
				d.VY = 0
			}
			// Stop just inside the current cell.
			if step > 0 {
				return float64(from) + 0.999
			}
			return float64(from)
		}
	moved:
		pos = float64(from + step)
		if step < 0 {
			pos = float64(from+step) + 0.999
		}
		if horizontal {
			d.X = pos
		} else {
			d.Y = pos
		}
		if cell(pos) == to {
			return target
		}
	}
}

// aim gives the unit vector from the drone to the mouse.
func (d *Drone) aim(in Input) (float64, float64) {
	dx, dy := in.AimX-d.X, in.AimY-d.Y
	l := math.Hypot(dx, dy)
	if l < 0.01 {
		return 0, 1
	}
	return dx / l, dy / l
}

// ray walks from the drone towards the aim and returns the first solid cell
// within Reach, or the end of the reach.
func (d *Drone) ray(w *sim.World, in Input) (float64, float64, bool) {
	ux, uy := d.aim(in)
	for t := float64(half); t <= Reach; t += 0.5 {
		x, y := d.X+ux*t, d.Y+uy*t
		if solidAt(w, cell(x), cell(y)) {
			return x, y, true
		}
	}
	return d.X + ux*Reach, d.Y + uy*Reach, false
}

// drill digs at the first solid thing the drone points at. It returns the
// number of embers picked up and whether it hit something it can't dig.
func (d *Drone) drill(w *sim.World, in Input, power int) (embers int, clink bool) {
	x, y, hit := d.ray(w, in)
	d.DrillX, d.DrillY = x, y
	d.Drilling = false
	if !hit {
		return 0, false
	}
	r := 2.5 + 0.5*float64(power)
	n := 4 + 3*power // cells it can take each tick
	cx, cy := cell(x), cell(y)
	any := false
	for dy := -3 - power; dy <= 3+power && n > 0; dy++ {
		for dx := -3 - power; dx <= 3+power && n > 0; dx++ {
			if float64(dx*dx+dy*dy) > r*r {
				continue
			}
			m := w.At(cx+dx, cy+dy)
			if !m.P().Diggable {
				continue
			}
			any = true
			// Ice and wood are tougher.
			if (m == sim.Ice || m == sim.Wood) && (cx+dx+cy+dy+power)%2 == 0 {
				continue
			}
			if m == sim.Ember {
				embers++
			}
			w.Set(cx+dx, cy+dy, sim.Empty)
			n--
		}
	}
	d.Drilling = any
	if !any {
		m := w.At(cx, cy)
		return 0, m == sim.Rock || m == sim.Stone
	}
	return embers, false
}

// digOut clears soft ground inside and just around a buried drone, a few
// cells a tick, so it can always work itself free.
func (d *Drone) digOut(w *sim.World) {
	cx, cy := cell(d.X), cell(d.Y)
	n := 6
	for y := cy - half - 1; y <= cy+half && n > 0; y++ {
		for x := cx - half; x <= cx+half && n > 0; x++ {
			if w.At(x, y).P().Diggable && w.At(x, y) != sim.Ember {
				w.Set(x, y, sim.Empty)
				n--
			}
		}
	}
}

// spray freezes a cone in front of the drone.
func (d *Drone) spray(w *sim.World, in Input) {
	ux, uy := d.aim(in)
	R := int(Reach) + 4
	cx, cy := cell(d.X), cell(d.Y)
	for dy := -R; dy <= R; dy++ {
		for dx := -R; dx <= R; dx++ {
			dist := math.Hypot(float64(dx), float64(dy))
			if dist < 2 || dist > float64(R) {
				continue
			}
			// Inside a cone of about 30 degrees.
			if (float64(dx)*ux+float64(dy)*uy)/dist < 0.86 {
				continue
			}
			c := w.Cell(cx+dx, cy+dy)
			if c == nil {
				continue
			}
			f := 1 - dist/float64(R)
			c.Temp -= float32(90 * f)
			if c.Mat == sim.Fire {
				w.Set(cx+dx, cy+dy, sim.Smoke)
			}
			if c.Mat == sim.Lava {
				c.Temp -= float32(250 * f) // lava needs a lot of cold
			}
		}
	}
}
