package sim

import "math"

// heat shares temperature between neighbours, lets things drift back towards
// the cave's own temperature, and changes materials that got too hot or cold.
func (w *World) heat(y0, y1 int) {
	W := w.W
	for y := y0; y < y1; y++ {
		row := y * W
		for x := 0; x < W; x++ {
			a := &w.C[row+x]
			ka := Table[a.Mat].Conduct
			if x+1 < W {
				b := &w.C[row+x+1]
				share(a, b, ka, Table[b.Mat].Conduct)
			}
			if y+1 < y1 {
				b := &w.C[row+W+x]
				share(a, b, ka, Table[b.Mat].Conduct)
			}
		}
	}
	for y := y0; y < y1; y++ {
		row := y * W
		for x := 0; x < W; x++ {
			c := &w.C[row+x]
			p := &Table[c.Mat]
			switch {
			case c.Mat == Fire:
				c.Temp = max(c.Temp, p.Heat)
			case p.Heat != 0:
				c.Temp += (p.Heat - c.Temp) * 0.004 // lava warms itself again, slowly
			default:
				c.Temp += (Ambient - c.Temp) * 0.003
			}
			w.change(x, y, c, p)
		}
	}
}

// share moves heat between two cells, as much as the poorer conductor allows.
func share(a, b *Cell, ka, kb float32) {
	d := b.Temp - a.Temp
	if d > -0.5 && d < 0.5 {
		return
	}
	f := d * min(ka, kb) * 0.5
	a.Temp += f
	b.Temp -= f
}

// change turns a cell into something else when its temperature passes one of
// its thresholds.
func (w *World) change(x, y int, c *Cell, p *Props) {
	switch {
	case p.Ignite != 0 && c.Temp >= p.Ignite:
		w.ignite(x, y, c)
	case p.Melt != 0 && c.Temp >= p.Melt:
		t := c.Temp
		if c.Mat == Water && w.chance(0.05) {
			w.event(Hissed, x, y, 0.4)
		}
		w.Set(x, y, p.MeltTo)
		c.Temp = t
	case p.Freeze != 0 && c.Temp <= p.Freeze:
		t := c.Temp
		if c.Mat == Water && w.chance(0.1) {
			w.event(Froze, x, y, 0.3)
		}
		w.Set(x, y, p.FreezeTo)
		c.Temp = t
	}
}

// ignite sets a hot, flammable cell alight.
func (w *World) ignite(x, y int, c *Cell) {
	switch c.Mat {
	case Gas:
		// Gas flashes: every lit cell burns very hot, and some of them burst,
		// so a big pocket makes a big blast.
		w.Set(x, y, Fire)
		c.Temp = 1600
		if w.chance(0.07) {
			w.Explode(x, y, 4, 0.5)
		} else if w.chance(0.05) {
			w.event(Ignited, x, y, 0.6)
		}
	case Wood:
		// Wood smoulders: it throws out flames for a while, then falls to ash.
		c.Temp = max(c.Temp, 700)
		if w.chance(0.03) {
			if w.chance(0.5) {
				w.Set(x, y, Ash)
			} else {
				w.Set(x, y, Fire)
			}
			return
		}
		w.flameNear(x, y)
	default:
		if w.chance(0.03) {
			w.event(Ignited, x, y, 0.4)
		}
		w.Set(x, y, Fire)
	}
}

// flameNear lights the air next to x, y.
func (w *World) flameNear(x, y int) {
	dx, dy := int(w.rand()%3)-1, -int(w.rand()%2)
	if w.At(x+dx, y+dy) == Empty {
		w.Set(x+dx, y+dy, Fire)
	}
}

func (w *World) event(k EventKind, x, y int, s float32) {
	if len(w.Events) < 512 {
		w.Events = append(w.Events, Event{Kind: k, X: x, Y: y, Strength: s})
	}
}

// react handles things that happen at once when two materials touch.
func (w *World) react(x, y int) {
	c := w.Cell(x, y)
	switch c.Mat {
	case Lava:
		// Lava and water: the water flashes to steam, the lava skins over.
		for _, d := range around {
			nx, ny := x+d[0], y+d[1]
			if w.At(nx, ny) == Water {
				w.Set(nx, ny, Steam)
				w.Cell(nx, ny).Temp = 140
				c.Temp -= 260
				if w.chance(0.15) {
					w.event(Hissed, nx, ny, 0.7)
				}
			}
		}
	case Fire:
		// Water puts fire out; fire licks at what burns next to it.
		for _, d := range around {
			nx, ny := x+d[0], y+d[1]
			switch m := w.At(nx, ny); {
			case m == Water:
				w.Set(x, y, Steam)
				c.Temp = 110
				if w.chance(0.5) {
					w.event(Hissed, x, y, 0.4)
				}
				return
			case m.P().Ignite != 0:
				n := w.Cell(nx, ny)
				n.Temp += 40
			}
		}
	}
}

// around is the four neighbours.
var around = [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

// Explode bursts at x, y. Radius is in cells; force from 0 to 1 says what it
// can break: a charge is 1, a gas pocket's burst less. Things that burn catch
// fire, broken rock falls as sand, and everything nearby heats up.
func (w *World) Explode(cx, cy, r int, force float32) {
	w.event(Exploded, cx, cy, force*float32(r)/8)
	if n := len(w.Events); n > 0 && w.Events[n-1].Kind == Exploded {
		w.Events[n-1].R = r
	}
	for y := cy - r - 2; y <= cy+r+2; y++ {
		for x := cx - r - 2; x <= cx+r+2; x++ {
			if !w.In(x, y) {
				continue
			}
			d := float32(math.Hypot(float64(x-cx), float64(y-cy))) / float32(r)
			if d > 1.25 {
				continue
			}
			c := &w.C[y*w.W+x]
			// Heat reaches a little past the hole.
			c.Temp += 900 * force * max(0, 1.25-d)
			if d > 1 {
				continue
			}
			p := c.Mat.P()
			// The edge is ragged: hard things near the rim may survive.
			hit := force * (1.15 - d*d*0.6) * (0.8 + 0.4*float32(w.rand()&255)/255)
			switch {
			case c.Mat == Empty:
				if d < 0.7 && w.chance(0.5) {
					w.Set(x, y, Fire)
				}
			case p.Kind == Static || p.Kind == Powder:
				if hit < p.Hard {
					continue
				}
				switch {
				case c.Mat == Rock || c.Mat == Stone:
					if w.chance(0.35) {
						w.Set(x, y, Sand) // rubble
					} else {
						w.Set(x, y, Empty)
					}
				case d < 0.6:
					w.Set(x, y, Fire)
				default:
					w.Set(x, y, Empty)
				}
				c.Temp += 400 * force
			case p.Kind == Liquid && d < 0.5 && c.Mat != Lava:
				w.Set(x, y, Empty) // splashed away
			}
		}
	}
}
