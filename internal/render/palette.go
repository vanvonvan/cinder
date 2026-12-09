package render

import (
	"math"

	"github.com/vanvonvan/cinder/internal/sim"
)

// rgb is a colour in linear light, 0 to 1 (emission may go higher).
type rgb struct{ r, g, b float32 }

func (c rgb) mul(k float32) rgb    { return rgb{c.r * k, c.g * k, c.b * k} }
func (c rgb) add(d rgb) rgb        { return rgb{c.r + d.r, c.g + d.g, c.b + d.b} }
func mixc(a, b rgb, t float32) rgb { return a.add(b.add(a.mul(-1)).mul(t)) }

// Base colours.
var (
	cBack   = rgb{0.050, 0.055, 0.080}
	cRock   = rgb{0.36, 0.38, 0.45}
	cDirt   = rgb{0.46, 0.31, 0.19}
	cSand   = rgb{0.70, 0.56, 0.34}
	cWater  = rgb{0.10, 0.34, 0.62}
	cFoam   = rgb{0.55, 0.80, 0.98}
	cOil    = rgb{0.10, 0.07, 0.13}
	cCrust  = rgb{0.22, 0.06, 0.03}
	cStone  = rgb{0.09, 0.075, 0.13}
	cGlass  = rgb{0.40, 0.34, 0.58}
	cIce    = rgb{0.58, 0.84, 0.92}
	cSteam  = rgb{0.80, 0.82, 0.86}
	cGas    = rgb{0.40, 0.62, 0.22}
	cSmoke  = rgb{0.13, 0.13, 0.14}
	cWood   = rgb{0.34, 0.21, 0.11}
	cOre    = rgb{0.55, 0.40, 0.12}
	cAsh    = rgb{0.36, 0.35, 0.34}
	eEmber  = rgb{1.00, 0.62, 0.20}
	cMoss   = rgb{0.12, 0.26, 0.20}
	eMoss   = rgb{0.10, 0.50, 0.40}
	eFireHi = rgb{1.60, 1.20, 0.55}
	eFireLo = rgb{1.00, 0.28, 0.05}
)

// blackbody gives the glow of something at temperature t (°C): dull red at
// 500, orange at 900, yellow-white above 1300.
func blackbody(t float32) rgb {
	k := (t - 480) / 900
	if k <= 0 {
		return rgb{}
	}
	k = min(k, 1.3)
	s := func(a, b float32) float32 {
		x := min(1, max(0, (k-a)/(b-a)))
		return x * x * (3 - 2*x)
	}
	return rgb{1.6 * s(0, 0.45), 1.05 * s(0.25, 0.95), 0.55 * s(0.7, 1.3)}
}

// look is how one cell is drawn.
type look struct {
	albedo rgb
	emit   rgb
	occ    float32 // how much it blocks the lamp
}

// shade turns a grain's random byte into a factor around 1.
func shade(s uint8, amount float32) float32 { return 1 + amount*(float32(s)/255-0.5) }

// cellLook works out a cell's colours. n tells which neighbours are open
// (above, below, left, right), back is the cave wall behind, grain is a
// slow texture for the rock, t is the time in seconds.
// Details baked into the ground's texture.
const (
	detailNone uint8 = iota
	detailPebble
	detailCrack
	detailVein
)

func cellLook(c *sim.Cell, x, y int, open [4]bool, back, grain float32, detail uint8, t float32) look {
	wall := cBack.mul(back)
	var l look
	switch c.Mat {
	case sim.Empty:
		l.albedo = wall
	case sim.Rock:
		l.albedo = cRock.mul((0.72 + 0.45*grain) * shade(c.Shade, 0.16))
		switch detail {
		case detailCrack:
			l.albedo = l.albedo.mul(0.45)
		case detailVein:
			l.albedo = rgb{0.62, 0.60, 0.58}.mul(shade(c.Shade, 0.2))
		}
		l.occ = 1
	case sim.Dirt:
		k := shade(c.Shade, 0.16)
		if c.Shade > 250 {
			k = 1.45 // a pebble
		}
		l.albedo = cDirt.mul(k * (0.7 + 0.45*grain))
		switch detail {
		case detailPebble:
			l.albedo = rgb{0.50, 0.44, 0.38}.mul(shade(c.Shade, 0.3))
		case detailCrack:
			l.albedo = l.albedo.mul(0.6)
		}
		l.occ = 1
	case sim.Sand:
		l.albedo = cSand.mul(shade(c.Shade, 0.35) * (0.8 + 0.3*grain))
		l.occ = 1
	case sim.Water:
		ripple := float32(math.Sin(float64(t)*2.2+float64(x)*0.45+float64(y)*0.3)) * 0.06
		l.albedo = mixc(wall, cWater, 0.78).mul(1 + ripple)
		if open[0] {
			l.albedo = cFoam
		}
		l.occ = 0.12
	case sim.Oil:
		l.albedo = cOil.mul(shade(c.Shade, 0.2))
		if open[0] {
			l.albedo = rgb{0.35, 0.22, 0.45} // a sheen on top
		}
		l.occ = 0.6
	case sim.Lava:
		// Bright veins flow through a darker crust.
		v := math.Sin(float64(x)*0.31+float64(y)*0.17+float64(t)*0.9) + math.Sin(float64(x)*0.13-float64(y)*0.29-float64(t)*1.3)
		vein := float32(math.Pow(1-math.Min(1, math.Abs(v)*0.9), 3))
		churn := 0.45 + 0.9*vein + 0.12*float32(c.Shade)/255
		l.albedo = cCrust
		l.emit = blackbody(c.Temp).mul(churn * 1.1)
		if open[0] {
			l.emit = l.emit.mul(1.25)
		}
		l.occ = 1
	case sim.Stone:
		l.albedo = cStone.mul(shade(c.Shade, 0.3))
		if c.Shade > 232 {
			l.albedo = cGlass // glassy flecks
		}
		l.occ = 1
	case sim.Ice:
		l.albedo = cIce.mul(shade(c.Shade, 0.18))
		if open[0] || open[2] {
			l.albedo = l.albedo.mul(1.18)
		}
		l.occ = 0.35
	case sim.Steam:
		f := float32(c.Life) / 240
		l.albedo = mixc(wall, cSteam, 0.15+0.3*min(1, f*1.5))
		l.occ = 0.08
	case sim.Gas:
		wob := float32(0.5 + 0.5*math.Sin(float64(t)*1.3+float64(x)*0.2+float64(y)*0.15))
		l.albedo = mixc(wall, cGas, 0.12+0.12*wob)
		l.occ = 0.03
	case sim.Fire:
		f := float32(c.Life) / 22
		l.albedo = wall
		l.emit = mixc(eFireLo, eFireHi, min(1, f)).mul(0.8 + 0.4*float32(c.Shade)/255)
		l.occ = 0.05
	case sim.Smoke:
		f := float32(c.Life) / 120
		l.albedo = mixc(wall, cSmoke, 0.3+0.4*min(1, f))
		l.occ = 0.2 * min(1, f+0.2)
	case sim.Wood:
		l.albedo = cWood.mul(0.8 + 0.35*float32((x*7+int(c.Shade)/32)%5)/5)
		l.occ = 1
	case sim.Ember:
		tw := float32(0.75 + 0.35*math.Sin(float64(t)*2.6+float64(c.Shade)*0.1))
		l.albedo = cOre
		l.emit = eEmber.mul(tw * 0.85)
		l.occ = 1
	case sim.Moss:
		pulse := float32(0.8 + 0.25*math.Sin(float64(t)*0.9+float64(x)*0.13+float64(y)*0.07))
		l.albedo = cMoss.mul(shade(c.Shade, 0.4))
		l.emit = eMoss.mul(pulse * (0.15 + 0.35*float32(c.Shade)/255))
		if open[0] {
			l.emit = l.emit.mul(1.6) // the tips glow brightest
		}
		l.occ = 0.8
	case sim.Ash:
		l.albedo = cAsh.mul(shade(c.Shade, 0.25))
		l.occ = 0.9
	}
	p := c.Mat.P()
	if p.Kind == sim.Static || p.Kind == sim.Powder {
		// Light from above and the left: lit tops, dark undersides, so the
		// cave has relief.
		k := float32(1)
		if open[0] {
			k *= 1.45
		}
		if open[1] {
			k *= 0.7
		}
		if open[2] {
			k *= 1.15
		}
		if open[3] {
			k *= 0.92
		}
		l.albedo = l.albedo.mul(k)
		// Hot ground glows.
		if c.Temp > 480 && c.Mat != sim.Lava {
			l.emit = l.emit.add(blackbody(c.Temp).mul(0.8))
		}
	} else if c.Mat == sim.Empty || p.Kind == sim.Vapour {
		// Hot air near lava has a faint glow too.
		if c.Temp > 300 && c.Mat != sim.Fire {
			l.emit = l.emit.add(blackbody(c.Temp + 300).mul(0.12))
		}
	}
	return l
}
