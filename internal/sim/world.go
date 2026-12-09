package sim

// Cell is one grain of the world.
type Cell struct {
	Mat   Mat
	Shade uint8 // a fixed random number per grain, so a material has texture
	Life  uint8 // steps left for things that don't last
	clock uint8 // the step this cell last moved in, so nothing moves twice
	Temp  float32
}

// World is the grid. Outside it is rock.
type World struct {
	W, H  int
	C     []Cell
	clock uint8
	rng   uint64
	frame int
	// Events collects what happened in the last steps that the game may want
	// to see or hear. The caller empties it.
	Events []Event
}

// EventKind is something worth a sound or a flash.
type EventKind uint8

const (
	Ignited  EventKind = iota // something caught fire
	Exploded                  // a gas pocket or a charge went off
	Hissed                    // water met lava or fire
	Froze                     // something froze
)

// Event happened at X, Y.
type Event struct {
	Kind     EventKind
	X, Y     int
	Strength float32
	R        int // the radius of a blast
}

// New makes an empty world at room temperature. The seed fixes every random
// choice the world makes.
func New(w, h int, seed uint64) *World {
	wd := &World{W: w, H: h, C: make([]Cell, w*h), rng: seed*0x9E3779B97F4A7C15 + 1}
	for i := range wd.C {
		wd.C[i].Temp = Ambient
		wd.C[i].Shade = uint8(wd.rand())
	}
	return wd
}

func (w *World) rand() uint32 {
	w.rng ^= w.rng << 13
	w.rng ^= w.rng >> 7
	w.rng ^= w.rng << 17
	return uint32(w.rng >> 32)
}

// chance is true with probability p.
func (w *World) chance(p float32) bool { return float32(w.rand()&0xFFFFFF) < p*float32(0x1000000) }

// In reports whether x, y is inside the world.
func (w *World) In(x, y int) bool { return x >= 0 && y >= 0 && x < w.W && y < w.H }

// At is the material at x, y. Outside the world it is rock.
func (w *World) At(x, y int) Mat {
	if !w.In(x, y) {
		return Rock
	}
	return w.C[y*w.W+x].Mat
}

// Cell gives the cell at x, y, or nil outside.
func (w *World) Cell(x, y int) *Cell {
	if !w.In(x, y) {
		return nil
	}
	return &w.C[y*w.W+x]
}

// Set puts a fresh grain of m at x, y.
func (w *World) Set(x, y int, m Mat) {
	if !w.In(x, y) {
		return
	}
	c := &w.C[y*w.W+x]
	c.Mat = m
	c.Shade = uint8(w.rand())
	p := m.P()
	if p.Heat != 0 {
		c.Temp = p.Heat
	} else if m == Empty || p.Kind == Vapour {
		// keeps its temperature: air warmed by fire stays warm
	} else {
		c.Temp = Ambient
	}
	c.Life = 0
	if p.Life > 0 {
		c.Life = p.Life/2 + uint8(w.rand()%uint32(p.Life))
	}
	c.clock = w.clock
}

// Fill sets every cell in the rectangle.
func (w *World) Fill(x0, y0, x1, y1 int, m Mat) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			w.Set(x, y, m)
		}
	}
}

// Count is how many cells hold m.
func (w *World) Count(m Mat) int {
	n := 0
	for i := range w.C {
		if w.C[i].Mat == m {
			n++
		}
	}
	return n
}

// Step moves and changes everything in rows y0 to y1 once. Rows outside are
// left alone, so only the part of the cave near the drone costs time.
func (w *World) Step(y0, y1 int) {
	y0, y1 = max(0, y0), min(w.H, y1)
	w.clock++
	w.frame++
	for y := y1 - 1; y >= y0; y-- {
		// Sweep each row the other way from the last one, and flip every
		// frame, so nothing drifts to one side.
		if (y+w.frame)&1 == 0 {
			for x := 0; x < w.W; x++ {
				w.update(x, y)
			}
		} else {
			for x := w.W - 1; x >= 0; x-- {
				w.update(x, y)
			}
		}
	}
	w.heat(y0, y1)
}

func (w *World) update(x, y int) {
	i := y*w.W + x
	c := &w.C[i]
	if c.clock == w.clock {
		return
	}
	p := c.Mat.P()
	if p.Life > 0 {
		if c.Life == 0 {
			w.expire(x, y)
			return
		}
		c.Life--
	}
	m := c.Mat
	w.react(x, y)
	if c.Mat != m {
		return // it became something else
	}
	switch p.Kind {
	case Powder:
		w.fall(x, y, p, false)
	case Liquid:
		if w.fall(x, y, p, true) {
			return
		}
		w.spread(x, y, p, 0)
	case Vapour:
		if m == Fire && (w.fuelNear(x, y) || !w.chance(0.5)) {
			return // flames cling to what they burn
		}
		w.rise(x, y, p)
	}
}

// canEnter reports whether a grain with density d may swap into x, y,
// sinking (down) or rising (up) through what is there.
func (w *World) canEnter(x, y int, d float32, up bool) bool {
	if !w.In(x, y) {
		return false
	}
	t := w.C[y*w.W+x]
	if t.clock == w.clock && t.Mat != Empty {
		return false
	}
	if t.Mat == Empty {
		return true
	}
	if !t.Mat.Fluid() {
		return false
	}
	if up {
		return t.Mat.P().Density > d
	}
	return t.Mat.P().Density < d
}

func (w *World) swap(x0, y0, x1, y1 int) {
	a, b := &w.C[y0*w.W+x0], &w.C[y1*w.W+x1]
	*a, *b = *b, *a
	a.clock, b.clock = w.clock, w.clock
}

// fall moves a powder or liquid grain down, or down a slope. Grains sink
// slowly through liquids. It reports whether the grain moved.
func (w *World) fall(x, y int, p *Props, liquid bool) bool {
	d := p.Density
	sinkSlow := func(tx, ty int) bool {
		t := w.At(tx, ty)
		return t != Empty && t.P().Kind == Liquid && !w.chance(0.3)
	}
	if w.canEnter(x, y+1, d, false) {
		if sinkSlow(x, y+1) {
			return true
		}
		w.swap(x, y, x, y+1)
		return true
	}
	dx := 1
	if w.rand()&1 == 0 {
		dx = -1
	}
	for _, s := range [2]int{dx, -dx} {
		// A grain slides off a slope only if the side is open too, so it
		// doesn't pass through a diagonal crack.
		if w.canEnter(x+s, y+1, d, false) && (liquid || w.canEnter(x+s, y, d, false)) {
			if sinkSlow(x+s, y+1) {
				return true
			}
			w.swap(x, y, x+s, y+1)
			return true
		}
	}
	return false
}

// spread runs a liquid or vapour sideways along row y+dy, up to its Spread.
func (w *World) spread(x, y int, p *Props, dy int) bool {
	dir := 1
	if w.rand()&1 == 0 {
		dir = -1
	}
	up := p.Kind == Vapour
	for _, s := range [2]int{dir, -dir} {
		best := 0
		for k := 1; k <= p.Spread; k++ {
			tx := x + s*k
			if !w.In(tx, y) {
				break
			}
			t := w.C[y*w.W+tx].Mat
			if t != Empty && !(up && t.Fluid() && t.P().Density > p.Density) {
				break
			}
			if t.P().Kind == Liquid && !up {
				break
			}
			best = k
			// Stop at the first cell with a drop below: the liquid falls there next.
			if !up && w.canEnter(tx, y+1, p.Density, false) {
				break
			}
		}
		if best > 0 {
			w.swap(x, y, x+s*best, y)
			return true
		}
	}
	return false
}

// rise moves a vapour up, or up and sideways, or along.
func (w *World) rise(x, y int, p *Props) {
	d := p.Density
	// Vapours wander: sometimes they stay or drift instead of rising.
	if w.chance(0.15) {
		w.spread(x, y, p, 0)
		return
	}
	if w.canEnter(x, y-1, d, true) {
		w.swap(x, y, x, y-1)
		return
	}
	dx := 1
	if w.rand()&1 == 0 {
		dx = -1
	}
	for _, s := range [2]int{dx, -dx} {
		if w.canEnter(x+s, y-1, d, true) {
			w.swap(x, y, x+s, y-1)
			return
		}
	}
	w.spread(x, y, p, 0)
}

// fuelNear reports whether something that burns touches x, y.
func (w *World) fuelNear(x, y int) bool {
	for _, d := range around {
		if w.At(x+d[0], y+d[1]).P().Ignite != 0 {
			return true
		}
	}
	return false
}

// expire ends a short-lived grain.
func (w *World) expire(x, y int) {
	c := w.Cell(x, y)
	t := c.Temp
	switch c.Mat {
	case Fire:
		if w.chance(0.35) {
			w.Set(x, y, Smoke)
		} else {
			w.Set(x, y, Empty)
		}
	case Steam:
		if w.chance(0.5) {
			w.Set(x, y, Water) // condensed, and cool again
			return
		}
		w.Set(x, y, Empty)
	default:
		w.Set(x, y, Empty)
	}
	c.Temp = t
}
