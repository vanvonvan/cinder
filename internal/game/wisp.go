package game

import (
	"math"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/sim"
)

// Wisp is a fire creature. It drifts about until it sees the drone, then
// hunts it, steering round walls and away from water. It sets fuel alight as
// it passes and bursts into flame when it reaches the drone. Water, frost
// and blasts put it out.
type Wisp struct {
	X, Y, VX, VY float64
	Hunting      bool
	Heat         float64 // its life: frost and water take it away
	wander       float64 // the direction it drifts in, in radians
	sawFor       int     // ticks it has seen the drone
	lost         int     // ticks since it last saw the drone
}

// Wisp tuning.
const (
	WispSight  = 64.0
	WispHunt   = 0.95 // top speed when hunting, cells a tick
	WispDrift  = 0.35
	WispDamage = 14.0
)

// WispsFor is how many wisps a depth has.
func WispsFor(depth int) int {
	if depth < 3 {
		return 0
	}
	return min(2+(depth-3)*2, 14)
}

// spawnWisps puts wisps in open air far from the start, preferring the
// places near lava where they are born.
func (r *Run) spawnWisps(seed uint64) {
	r.Wisps = nil
	l := r.Level
	w := l.World
	rng := seed*0xD1B54A32D192ED03 + uint64(r.Depth)*0x9E3779B97F4A7C15 + 7
	next := func(n int) int {
		rng ^= rng << 13
		rng ^= rng >> 7
		rng ^= rng << 17
		return int(rng>>33) % n
	}
	want := WispsFor(r.Depth)
	for tries := 0; len(r.Wisps) < want && tries < 4000; tries++ {
		x, y := 8+next(cave.W-16), 150+next(cave.H-200)
		if w.At(x, y) != sim.Empty || math.Hypot(float64(x-l.StartX), float64(y-l.StartY)) < 140 {
			continue
		}
		// Near lava is better: accept other places only now and then.
		nearLava := false
		for dy := -12; dy <= 12 && !nearLava; dy += 3 {
			for dx := -12; dx <= 12; dx += 3 {
				if w.At(x+dx, y+dy) == sim.Lava {
					nearLava = true
					break
				}
			}
		}
		if !nearLava && next(4) != 0 {
			continue
		}
		r.Wisps = append(r.Wisps, Wisp{X: float64(x) + 0.5, Y: float64(y) + 0.5, Heat: 1, wander: float64(next(628)) / 100})
	}
}

// sees reports whether nothing solid lies between two points.
func sees(w *sim.World, x0, y0, x1, y1 float64) bool {
	d := math.Hypot(x1-x0, y1-y0)
	n := int(d) + 1
	for i := 1; i < n; i++ {
		t := float64(i) / float64(n)
		if w.At(cell(x0+(x1-x0)*t), cell(y0+(y1-y0)*t)).Solid() {
			return false
		}
	}
	return true
}

// stepWisps moves every wisp, and burns, hurts or kills as needed.
func (r *Run) stepWisps() {
	w := r.Level.World
	d := &r.Drone
	keep := r.Wisps[:0]
	for _, k := range r.Wisps {
		cx, cy := cell(k.X), cell(k.Y)
		here := w.At(cx, cy)
		// Water and cold put it out.
		if here.P().Kind == sim.Liquid && here != sim.Lava && here != sim.Oil {
			k.Heat -= 0.2
		}
		if c := w.Cell(cx, cy); c != nil && c.Temp < -10 {
			k.Heat -= 0.06
		}
		if k.Heat <= 0 {
			r.note(WispDied, k.X, k.Y, 1)
			w.Set(cx, cy, sim.Steam)
			continue
		}
		k.Heat = math.Min(1, k.Heat+0.002)
		// Look for the drone.
		dist := math.Hypot(d.X-k.X, d.Y-k.Y)
		if dist < WispSight && r.State == Playing && sees(w, k.X, k.Y, d.X, d.Y) {
			k.sawFor++
			k.lost = 0
			if !k.Hunting && k.sawFor > 20 {
				k.Hunting = true
				r.note(WispSaw, k.X, k.Y, 1)
			}
		} else {
			k.sawFor = 0
			k.lost++
			if k.lost > 240 {
				k.Hunting = false
			}
		}
		// Steering: a wish to go somewhere, then pushes away from walls and water.
		var ax, ay, top float64
		if k.Hunting {
			ax, ay = (d.X-k.X)/math.Max(dist, 0.1), (d.Y-k.Y)/math.Max(dist, 0.1)
			top = WispHunt
		} else {
			k.wander += (float64((cx*31+cy*17+r.Ticks)%7) - 3) * 0.02
			ax, ay = math.Cos(k.wander), math.Sin(k.wander)*0.5
			top = WispDrift
		}
		for _, a := range [8]float64{0, 0.785, 1.571, 2.356, 3.142, 3.927, 4.712, 5.498} {
			px, py := k.X+math.Cos(a)*4, k.Y+math.Sin(a)*4
			m := w.At(cell(px), cell(py))
			if m.Solid() {
				ax -= math.Cos(a) * 0.6
				ay -= math.Sin(a) * 0.6
				if !k.Hunting {
					k.wander = a + math.Pi // turn away
				}
			} else if m == sim.Water {
				ax -= math.Cos(a) * 1.2
				ay -= math.Sin(a) * 1.2
			}
		}
		k.VX += ax * 0.06
		k.VY += ay * 0.06
		k.VY += math.Sin(float64(r.Ticks)*0.15+k.X) * 0.01 // it bobs
		if s := math.Hypot(k.VX, k.VY); s > top {
			k.VX, k.VY = k.VX/s*top, k.VY/s*top
		}
		nx, ny := k.X+k.VX, k.Y+k.VY
		if w.At(cell(nx), cell(ny)).Solid() {
			k.VX, k.VY = -k.VX*0.5, -k.VY*0.5
		} else {
			k.X, k.Y = nx, ny
		}
		// It sets fuel alight and warms the air it passes through.
		for oy := -2; oy <= 2; oy++ {
			for ox := -2; ox <= 2; ox++ {
				if ox*ox+oy*oy > 5 {
					continue
				}
				c := w.Cell(cell(k.X)+ox, cell(k.Y)+oy)
				if c == nil {
					continue
				}
				if c.Mat == sim.Water {
					k.Heat -= 0.03 // water nearby drains it
					continue
				}
				c.Temp = float32(math.Max(float64(c.Temp), 450))
			}
		}
		// Reaching the drone, it bursts.
		if r.State == Playing && dist < 3.5 {
			r.note(WispBurst, k.X, k.Y, 1)
			r.damage(WispDamage*r.Up.HeatFactor(), "caught by a wisp")
			d.VX += (d.X - k.X) * 0.5
			d.VY += (d.Y - k.Y) * 0.5
			for _, o := range [6][2]int{{0, 0}, {2, 0}, {-2, 0}, {0, -2}, {1, 2}, {-1, 2}} {
				if w.At(cell(k.X)+o[0], cell(k.Y)+o[1]) == sim.Empty {
					w.Set(cell(k.X)+o[0], cell(k.Y)+o[1], sim.Fire)
				}
			}
			continue
		}
		keep = append(keep, k)
	}
	r.Wisps = keep
}

// blastWisps kills wisps caught in an explosion.
func (r *Run) blastWisps(x, y float64, radius int) {
	keep := r.Wisps[:0]
	for _, k := range r.Wisps {
		if math.Hypot(k.X-x, k.Y-y) < float64(radius)*1.3 {
			r.note(WispDied, k.X, k.Y, 1)
			continue
		}
		keep = append(keep, k)
	}
	r.Wisps = keep
}
