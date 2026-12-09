// Package cave builds the levels: one seeded cave per depth, harder the
// deeper you go, with a way through that is checked, not hoped for.
package cave

import (
	"math"

	"github.com/vanvonvan/cinder/internal/sim"
)

// Size of every level, in cells.
const (
	W = 320
	H = 900
)

// Deepest is the last depth of a run.
const Deepest = 10

// Level is one depth of the cave.
type Level struct {
	World          *sim.World
	Depth          int
	Seed           uint64
	StartX, StartY int // where the drone appears
	// The shaft down: reach the opening in the floor between ShaftX0 and
	// ShaftX1, below ShaftY, to finish the depth.
	ShaftX0, ShaftX1, ShaftY int
	Embers                   int // ember cells placed
}

// InShaft reports whether a point is in the way down.
func (l *Level) InShaft(x, y int) bool {
	return y >= l.ShaftY && x >= l.ShaftX0 && x < l.ShaftX1
}

// Recipe is how much of everything a depth gets.
type Recipe struct {
	Open                        float64 // share of the cave that starts open
	Dirt                        float64 // share of the solid ground that is diggable
	Water, Oil, Lava, Gas, Sand int     // pockets of each
	Ice, Roots, Veins           int
	Moss                        float64 // how much of the cave walls glow
}

// RecipeFor gives the mix for a depth from 1 to Deepest.
func RecipeFor(depth int) Recipe {
	depth = max(1, min(depth, Deepest))
	d := float64(depth)
	return Recipe{
		Open:  0.55 - 0.03*d,
		Dirt:  0.82 - 0.045*d,
		Water: 7 - depth/2,
		Oil:   1 + depth/3,
		Lava:  int(d*0.9) - 1,
		Gas:   depth / 2,
		Sand:  4 + depth/2,
		Ice:   max(0, 4-depth/2),
		Roots: max(0, 8-depth),
		Veins: 16 + depth,
		Moss:  1.05 - 0.07*d,
	}
}

// Generate builds depth's level from seed. The same seed and depth always
// give the same cave.
func Generate(depth int, seed uint64) *Level {
	for try := uint64(0); ; try++ {
		l := build(depth, seed, try)
		if !Passable(l) && try < 6 {
			continue
		}
		// Settling can move lava or sand into the way, so check again after.
		for range 3 {
			if Passable(l) {
				break
			}
			l.forcePath()
		}
		l.settle()
		if Passable(l) || try >= 8 {
			return l
		}
	}
}

type gen struct {
	l   *Level
	w   *sim.World
	rng uint64
	r   Recipe
}

func (g *gen) rand() uint32 {
	g.rng ^= g.rng << 13
	g.rng ^= g.rng >> 7
	g.rng ^= g.rng << 17
	return uint32(g.rng >> 32)
}

func (g *gen) intn(n int) int { return int(g.rand() % uint32(max(1, n))) }
func (g *gen) float() float64 { return float64(g.rand()) / (1 << 32) }

func build(depth int, seed, try uint64) *Level {
	mix := seed*0x9E3779B97F4A7C15 + uint64(depth)*0xBF58476D1CE4E5B9 + try*0x94D049BB133111EB + 1
	l := &Level{Depth: depth, Seed: seed, World: sim.New(W, H, mix)}
	g := &gen{l: l, w: l.World, rng: mix | 1, r: RecipeFor(depth)}
	g.caverns()
	g.ground()
	g.ends()
	g.tunnel()
	for range g.r.Sand {
		g.deposit(sim.Sand, 6+g.intn(8))
	}
	for range g.r.Roots {
		g.root()
	}
	for range g.r.Gas {
		g.gasPocket()
	}
	for range g.r.Water {
		g.pool(sim.Water, 300+g.intn(900))
	}
	for range g.r.Oil {
		g.pool(sim.Oil, 150+g.intn(400))
	}
	for range g.r.Lava {
		g.pool(sim.Lava, 200+30*depth+g.intn(400))
	}
	for range g.r.Ice {
		g.deposit(sim.Ice, 5+g.intn(6))
	}
	for range g.r.Veins {
		g.vein()
	}
	g.moss()
	g.walls()
	return l
}

// caverns carves open space from smooth noise: the ridges of one noise make
// long winding galleries, the peaks of another make big chambers, and a
// third bends both so nothing looks machine-made. Galleries run more across
// than down, which makes the descent a choice of routes.
func (g *gen) caverns() {
	o1, o2, o3 := g.float()*500, g.float()*500, g.float()*500
	gallery := 0.022 + g.r.Open*0.06
	chamber := 0.70 - g.r.Open*0.2
	for y := range H {
		for x := range W {
			fx, fy := float64(x), float64(y)
			// Warp the space a little.
			wx := fx + 28*(fbm(fx/70+o3, fy/70)-0.5)
			wy := fy + 28*(fbm(fx/70, fy/70+o3)-0.5)
			rough := 0.012 * (fbm(fx/5, fy/5+o1) - 0.5)
			ridge := math.Abs(fbm(wx/60+o1, wy/34)-0.5) + rough
			peak := fbm(wx/80+o2, wy/55+o2) - rough
			if ridge < gallery || peak > chamber {
				continue
			}
			g.w.Set(x, y, sim.Rock)
		}
	}
}

// ground turns some rock into diggable dirt in broad bands, by a smooth noise.
func (g *gen) ground() {
	off := g.float() * 1000
	for y := range H {
		for x := range W {
			if g.w.At(x, y) != sim.Rock {
				continue
			}
			n := fbm(float64(x)/38+off, float64(y)/26)
			if n < g.r.Dirt {
				g.w.Set(x, y, sim.Dirt)
			}
		}
	}
}

// ends makes the start chamber at the top and the shaft at the bottom.
func (g *gen) ends() {
	l := g.l
	l.StartX = 40 + g.intn(W-80)
	l.StartY = 18
	g.blob(l.StartX, l.StartY+4, 26, 16, sim.Empty)
	l.ShaftX0 = 30 + g.intn(W-80)
	l.ShaftX1 = l.ShaftX0 + 20
	l.ShaftY = H - 10
	g.w.Fill(0, H-14, W, H, sim.Rock)
	g.blob((l.ShaftX0+l.ShaftX1)/2, H-24, 22, 12, sim.Empty)
	g.w.Fill(l.ShaftX0, H-26, l.ShaftX1, H, sim.Empty)
}

// tunnel winds a way from the start to the shaft. Where it passes rock it
// leaves dirt, so the way exists but must often be dug.
func (g *gen) tunnel() {
	l := g.l
	x, y := float64(l.StartX), float64(l.StartY)
	tx := float64(l.ShaftX0+l.ShaftX1) / 2
	for y < float64(H-20) {
		// Wander, drawn gently towards the shaft as the bottom gets near.
		pull := (tx - x) / math.Max(40, float64(H-20)-y) * 4
		x += (g.float()-0.5)*7 + pull
		x = math.Max(12, math.Min(W-12, x))
		y += 2 + g.float()*2
		r := 4 + g.intn(3)
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx*dx+dy*dy > r*r {
					continue
				}
				px, py := int(x)+dx, int(y)+dy
				if g.w.At(px, py) == sim.Rock && py < H-14 {
					g.w.Set(px, py, sim.Dirt)
				}
			}
		}
	}
}

// blob fills a rough ellipse.
func (g *gen) blob(cx, cy, rx, ry int, m sim.Mat) {
	off := g.float() * 100
	for y := cy - ry - 3; y <= cy+ry+3; y++ {
		for x := cx - rx - 3; x <= cx+rx+3; x++ {
			fx, fy := float64(x-cx)/float64(rx), float64(y-cy)/float64(ry)
			d := fx*fx + fy*fy
			if d < 0.75+0.5*fbm(float64(x)/7+off, float64(y)/7) && g.w.In(x, y) {
				g.w.Set(x, y, m)
			}
		}
	}
}

// solidAt picks a random spot inside dirt or rock below the start.
func (g *gen) solidAt(want func(sim.Mat) bool) (int, int, bool) {
	for range 200 {
		x, y := 8+g.intn(W-16), 50+g.intn(H-90)
		if want(g.w.At(x, y)) {
			return x, y, true
		}
	}
	return 0, 0, false
}

func isGround(m sim.Mat) bool { return m == sim.Dirt || m == sim.Rock }

// deposit buries a lump of m in the ground: sand that pours out when you dig
// under it, or ice.
func (g *gen) deposit(m sim.Mat, r int) {
	x, y, ok := g.solidAt(isGround)
	if !ok {
		return
	}
	off := g.float() * 100
	for py := y - r; py <= y+r; py++ {
		for px := x - r*2; px <= x+r*2; px++ {
			fx, fy := float64(px-x)/float64(2*r), float64(py-y)/float64(r)
			if fx*fx+fy*fy < 0.25+1.3*fbm(float64(px)/5+off, float64(py)/4) && isGround(g.w.At(px, py)) {
				g.w.Set(px, py, m)
			}
		}
	}
}

// gasPocket hollows a bubble in the ground and fills it with gas.
func (g *gen) gasPocket() {
	x, y, ok := g.solidAt(func(m sim.Mat) bool { return m == sim.Dirt })
	if !ok {
		return
	}
	g.blob(x, y, 10+g.intn(10), 5+g.intn(5), sim.Gas)
}

// root grows a branching line of wood down through dirt.
func (g *gen) root() {
	x, y, ok := g.solidAt(func(m sim.Mat) bool { return m == sim.Dirt })
	if !ok {
		return
	}
	g.branch(float64(x), float64(y), (g.float()-0.5)*0.8, 30+g.intn(50), 2)
}

func (g *gen) branch(x, y, dx float64, n, thick int) {
	for i := range n {
		for t := 0; t < thick; t++ {
			px, py := int(x)+t, int(y)
			if m := g.w.At(px, py); m == sim.Dirt || m == sim.Empty {
				g.w.Set(px, py, sim.Wood)
			}
		}
		x += dx + (g.float()-0.5)*0.9
		y += 1
		if thick > 1 && i > 6 && g.intn(14) == 0 {
			g.branch(x, y, dx+(g.float()-0.5)*1.5, n/2, thick-1)
		}
	}
}

// moss grows glowing cushions on cave floors, a few cells thick with tufts
// on top, and lets strands hang from ceilings. It is the cave's own dim light.
func (g *gen) moss() {
	off := g.float() * 300
	cut := 0.73 - 0.08*g.r.Moss
	for y := 3; y < H-14; y++ {
		for x := 3; x < W-3; x++ {
			m := g.w.At(x, y)
			if m != sim.Dirt && m != sim.Rock {
				continue
			}
			floor := g.w.At(x, y-1) == sim.Empty
			ceiling := g.w.At(x, y+1) == sim.Empty
			if !floor && !ceiling {
				continue
			}
			patch := fbm(float64(x)/18+off, float64(y)/14)
			if patch < cut || g.float() > g.r.Moss {
				continue
			}
			thick := 1 + int((patch-cut)*30)
			if floor {
				for k := 0; k < min(thick, 4); k++ {
					if t := g.w.At(x, y+k); t == sim.Dirt || t == sim.Rock {
						g.w.Set(x, y+k, sim.Moss)
					}
				}
				// Tufts.
				for k := 1; k <= g.intn(1+thick/2) && g.w.At(x, y-k) == sim.Empty; k++ {
					g.w.Set(x, y-k, sim.Moss)
				}
			} else {
				g.w.Set(x, y, sim.Moss)
				if g.intn(40) == 0 {
					for k := 1; k <= 1+g.intn(3) && g.w.At(x, y+k) == sim.Empty; k++ {
						g.w.Set(x, y+k, sim.Moss)
					}
				}
			}
		}
	}
}

// vein puts a small cluster of ember ore in the ground next to open space,
// so it can be seen glowing from a cave.
func (g *gen) vein() {
	for range 300 {
		x, y := 8+g.intn(W-16), 60+g.intn(H-100)
		if !isGround(g.w.At(x, y)) || !g.nearOpen(x, y, 3) {
			continue
		}
		n := 4 + g.intn(8)
		for range n {
			if isGround(g.w.At(x, y)) {
				g.w.Set(x, y, sim.Ember)
				g.l.Embers++
			}
			x += g.intn(3) - 1
			y += g.intn(3) - 1
		}
		return
	}
}

func (g *gen) nearOpen(x, y, r int) bool {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if g.w.At(x+dx, y+dy) == sim.Empty {
				return true
			}
		}
	}
	return false
}

// pool fills a basin with a liquid: it finds open space, drops to the floor,
// and floods upwards until it has about n cells or would spill.
func (g *gen) pool(m sim.Mat, n int) {
	for range 60 {
		x, y := 8+g.intn(W-16), 60+g.intn(H-110)
		if g.w.At(x, y) != sim.Empty {
			continue
		}
		for y < H-1 && g.w.At(x, y+1) == sim.Empty {
			y++
		}
		if y >= H-30 {
			continue
		}
		if cells := g.basin(x, y, n); cells != nil {
			for _, c := range cells {
				g.w.Set(c[0], c[1], m)
			}
			return
		}
	}
}

// basin raises a water line from the floor at x, y, one row at a time, and
// returns the cells under the highest line that still holds about n cells and
// doesn't spill over an edge. Nil when even the first row spills.
func (g *gen) basin(x, floor, n int) [][2]int {
	var best [][2]int
	for line := floor; line > floor-40; line-- {
		cells, ok := g.flood(x, floor, line, n*2)
		if !ok {
			break
		}
		best = cells
		if len(cells) >= n {
			break
		}
	}
	return best
}

// flood collects the open cells connected to x, y that are at or below line.
// It fails if it reaches more than limit cells, which means the basin has no
// sides and the liquid would run away.
func (g *gen) flood(x, y, line, limit int) ([][2]int, bool) {
	seen := map[int]bool{y*W + x: true}
	stack := [][2]int{{x, y}}
	var out [][2]int
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		out = append(out, c)
		if len(out) > limit {
			return nil, false
		}
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := c[0]+d[0], c[1]+d[1]
			if ny < line || !g.w.In(nx, ny) || seen[ny*W+nx] || g.w.At(nx, ny) != sim.Empty {
				continue
			}
			seen[ny*W+nx] = true
			stack = append(stack, [2]int{nx, ny})
		}
	}
	return out, true
}

// walls keeps a band of rock down both sides.
func (g *gen) walls() {
	for y := range H {
		for x := range 3 {
			g.w.Set(x, y, sim.Rock)
			g.w.Set(W-1-x, y, sim.Rock)
		}
	}
	g.w.Fill(0, 0, W, 2, sim.Rock)
}

// settle runs the world a little so that nothing starts in mid-air.
func (l *Level) settle() {
	for range 100 {
		l.World.Step(0, H)
	}
	l.World.Events = l.World.Events[:0]
}

// forcePath is the last resort when no generated cave had a way through: it
// digs the tunnel again through everything except the walls.
func (l *Level) forcePath() {
	g := &gen{l: l, w: l.World, rng: l.Seed | 1}
	x := float64(l.StartX)
	tx := float64(l.ShaftX0+l.ShaftX1) / 2
	for y := l.StartY; y < H-16; y += 2 {
		x += (tx - x) / math.Max(20, float64(H-16-y)) * 4
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				px, py := int(x)+dx, y+dy
				if m := l.World.At(px, py); px > 3 && px < W-4 && (m.Solid() && !m.P().Diggable || m == sim.Lava) {
					l.World.Set(px, py, sim.Dirt)
				}
			}
		}
	}
	_ = g
}

// fbm is smooth noise from 0 to 1.
func fbm(x, y float64) float64 {
	sum, amp, tot := 0.0, 1.0, 0.0
	for range 4 {
		sum += amp * noise(x, y)
		tot += amp
		x, y = x*2.03, y*2.03
		amp *= 0.5
	}
	return sum / tot
}

func noise(x, y float64) float64 {
	xi, yi := math.Floor(x), math.Floor(y)
	fx, fy := x-xi, y-yi
	ux, uy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	h := func(i, j float64) float64 {
		n := uint64(int64(i)*374761393+int64(j)*668265263) ^ 0x5bd1e995
		n = (n ^ (n >> 13)) * 1274126177
		return float64(n&0xFFFF) / 0xFFFF
	}
	a, b := h(xi, yi), h(xi+1, yi)
	c, d := h(xi, yi+1), h(xi+1, yi+1)
	return a + (b-a)*ux + (c-a)*uy + (a-b-c+d)*ux*uy
}
