package render

import (
	"math"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/sim"
)

type partKind uint8

const (
	spark   partKind = iota // hot, bounces, glows
	exhaust                 // thruster flame
	mist                    // frost
	glint                   // an ember picked up: drifts to the drone
	grit                    // dust from the drill
)

type particle struct {
	x, y, vx, vy float64
	life, max    float64
	kind         partKind
	col          rgb
}

const maxParts = 2500

func (r *Renderer) spawn(p particle) {
	if len(r.parts) < maxParts {
		p.max = p.life
		r.parts = append(r.parts, p)
	}
}

// particles adds new ones for what the drone and the world did, and moves
// the rest.
func (r *Renderer) particles(run *game.Run, in game.Input) {
	d := &run.Drone
	w := run.Level.World
	if run.State == game.Playing && !d.Buried {
		if in.Up {
			for range 3 {
				r.spawn(particle{x: d.X + (r.rand()-0.5)*3, y: d.Y + 2.6, vx: d.VX*0.5 + (r.rand()-0.5)*0.3,
					vy: 0.9 + r.rand()*0.8 + math.Max(0, d.VY), life: 6 + r.rand()*8, kind: exhaust})
			}
		}
		if in.Left || in.Right {
			s := 1.0
			if in.Left {
				s = -1
			}
			r.spawn(particle{x: d.X - s*2.8, y: d.Y + (r.rand()-0.5)*1.5, vx: -s * (0.8 + r.rand()*0.6), vy: (r.rand() - 0.5) * 0.2,
				life: 4 + r.rand()*5, kind: exhaust})
		}
	}
	if d.Drilling {
		ux, uy := d.DrillX-d.X, d.DrillY-d.Y
		l := math.Max(0.01, math.Hypot(ux, uy))
		ux, uy = ux/l, uy/l
		for range 3 {
			a := (r.rand() - 0.5) * 2.4
			ca, sa := math.Cos(a), math.Sin(a)
			vx, vy := -(ux*ca - uy*sa), -(ux*sa + uy*ca)
			sp := 0.6 + r.rand()*1.6
			r.spawn(particle{x: d.DrillX, y: d.DrillY, vx: vx * sp, vy: vy*sp - 0.3, life: 10 + r.rand()*18, kind: spark})
		}
		r.spawn(particle{x: d.DrillX + (r.rand()-0.5)*3, y: d.DrillY + (r.rand()-0.5)*3, vx: (r.rand() - 0.5) * 0.6, vy: -r.rand() * 0.4,
			life: 20 + r.rand()*20, kind: grit, col: cDirt.mul(0.8 + 0.6*float32(r.rand()))})
	}
	if d.Spraying {
		ux, uy := r.aimX-d.X, r.aimY-d.Y
		l := math.Max(0.01, math.Hypot(ux, uy))
		ux, uy = ux/l, uy/l
		for range 7 {
			a := (r.rand() - 0.5) * 0.9
			ca, sa := math.Cos(a), math.Sin(a)
			sp := 1.2 + r.rand()*1.4
			r.spawn(particle{x: d.X + ux*3, y: d.Y + uy*3, vx: (ux*ca - uy*sa) * sp, vy: (ux*sa + uy*ca) * sp,
				life: 10 + r.rand()*10, kind: mist})
		}
	}
	for _, k := range run.Wisps {
		if r.rand() < 0.7 {
			r.spawn(particle{x: k.X + (r.rand()-0.5)*2, y: k.Y + (r.rand()-0.5)*2, vx: -k.VX*0.3 + (r.rand()-0.5)*0.2, vy: -0.25 - r.rand()*0.3,
				life: 8 + r.rand()*12, kind: spark})
		}
	}
	for _, n := range run.Notes {
		switch n.What {
		case game.Landed:
			for range int(4 + 6*n.Strength) {
				r.spawn(particle{x: n.X + (r.rand()-0.5)*5, y: n.Y - 0.5, vx: (r.rand() - 0.5) * 1.4, vy: -r.rand() * 0.5,
					life: 15 + r.rand()*15, kind: grit, col: cDirt.mul(0.9 + 0.5*float32(r.rand()))})
			}
		case game.WispBurst:
			for range 40 {
				a := r.rand() * 2 * math.Pi
				sp := 0.5 + r.rand()*2
				r.spawn(particle{x: n.X, y: n.Y, vx: math.Cos(a) * sp, vy: math.Sin(a)*sp - 0.5, life: 15 + r.rand()*25, kind: spark})
			}
		case game.WispDied:
			for range 18 {
				a := r.rand() * 2 * math.Pi
				r.spawn(particle{x: n.X, y: n.Y, vx: math.Cos(a) * 0.5, vy: math.Sin(a)*0.5 - 0.3, life: 20 + r.rand()*20, kind: mist})
			}
		case game.Boom:
			k := int(30 + 40*n.Strength)
			for range k {
				a := r.rand() * 2 * math.Pi
				sp := 0.8 + r.rand()*3.5*n.Strength
				r.spawn(particle{x: n.X, y: n.Y, vx: math.Cos(a) * sp, vy: math.Sin(a)*sp - 0.8, life: 20 + r.rand()*40, kind: spark})
			}
		case game.Picked:
			for range int(n.Strength) * 3 {
				r.spawn(particle{x: n.X + (r.rand()-0.5)*3, y: n.Y + (r.rand()-0.5)*3, vx: (r.rand() - 0.5) * 0.8, vy: -0.3 - r.rand()*0.6,
					life: 30 + r.rand()*20, kind: glint})
			}
		case game.Hurt:
			for range 4 {
				a := r.rand() * 2 * math.Pi
				r.spawn(particle{x: d.X, y: d.Y, vx: math.Cos(a) * 1.2, vy: math.Sin(a) * 1.2, life: 12 + r.rand()*10, kind: spark})
			}
		}
	}
	// Move.
	keep := r.parts[:0]
	for _, p := range r.parts {
		p.life--
		if p.life <= 0 {
			continue
		}
		switch p.kind {
		case spark:
			p.vy += 0.06
			p.vx *= 0.985
		case exhaust:
			p.vx *= 0.85
			p.vy *= 0.85
		case mist:
			p.vx *= 0.92
			p.vy = p.vy*0.92 + 0.01
		case glint:
			// Drift towards the drone.
			dx, dy := d.X-p.x, d.Y-p.y
			l := math.Max(1, math.Hypot(dx, dy))
			p.vx = p.vx*0.9 + dx/l*0.25
			p.vy = p.vy*0.9 + dy/l*0.25
			if l < 2.5 {
				continue
			}
		case grit:
			p.vy += 0.05
		}
		nx, ny := p.x+p.vx, p.y+p.vy
		if (p.kind == spark || p.kind == grit) && w.At(int(math.Floor(nx)), int(math.Floor(ny))).Solid() {
			// Bounce.
			if w.At(int(math.Floor(nx)), int(math.Floor(p.y))).Solid() {
				p.vx *= -0.4
			} else {
				p.vy *= -0.35
				p.vx *= 0.7
			}
			nx, ny = p.x, p.y
			if p.kind == grit {
				p.life = math.Min(p.life, 6)
			}
		}
		p.x, p.y = nx, ny
		if p.y < 0 || p.y > cave.H {
			continue
		}
		keep = append(keep, p)
	}
	r.parts = keep
}

// addWisps paints each wisp's fire into the glow, so it lights the cave.
func (r *Renderer) addWisps(run *game.Run, top int) {
	for _, k := range run.Wisps {
		flick := float32(0.8 + 0.3*math.Sin(r.Time*23+k.X))
		hot := float32(1100)
		if k.Hunting {
			hot = 1450
		}
		for oy := -2; oy <= 2; oy++ {
			for ox := -2; ox <= 2; ox++ {
				d2 := ox*ox + oy*oy
				if d2 > 2 {
					continue
				}
				x, y := int(math.Floor(k.X))+ox-r.left, int(math.Floor(k.Y))+oy-top
				if x < 0 || x >= cols || y < 0 || y >= r.vh {
					continue
				}
				addEmit(r.pe, (y*cols+x)*4, blackbody(hot-float32(d2)*150).mul(0.7*flick*float32(k.Heat)))
			}
		}
	}
}

// addParticles paints the particles into the cell images: glowing ones add
// light, so a spark lights the rock it bounces off.
func (r *Renderer) addParticles(top int) {
	for _, p := range r.parts {
		x, y := int(math.Floor(p.x))-r.left, int(math.Floor(p.y))-top
		if x < 0 || x >= cols || y < 0 || y >= r.vh {
			continue
		}
		i := (y*cols + x) * 4
		f := float32(p.life / p.max)
		switch p.kind {
		case spark:
			addEmit(r.pe, i, blackbody(700+900*f).mul(0.9))
		case exhaust:
			addEmit(r.pe, i, rgb{0.55, 0.75, 1.3}.mul(0.3+0.6*f))
		case mist:
			put(r.pa, i, mixc(get(r.pa, i), rgb{0.75, 0.92, 1}, 0.5*f), 1)
			addEmit(r.pe, i, rgb{0.12, 0.22, 0.3}.mul(f))
		case glint:
			addEmit(r.pe, i, eEmber.mul(0.5+0.6*f))
		case grit:
			put(r.pa, i, p.col, 1)
		}
	}
}

// addEmit adds glow to a pixel (stored at half strength).
func addEmit(p []byte, i int, c rgb) {
	add := func(j int, v float32) {
		p[j] = byte(min(255, float32(p[j])+max(0, v)*0.5*255))
	}
	add(i, c.r)
	add(i+1, c.g)
	add(i+2, c.b)
}

func get(p []byte, i int) rgb {
	return rgb{float32(p[i]) / 255, float32(p[i+1]) / 255, float32(p[i+2]) / 255}
}

var _ = sim.Empty
