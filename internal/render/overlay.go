package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/cinder/internal/game"
)

var cBlack = color.RGBA{0, 0, 0, 255}

func rgba(r, g, b, a float64) color.RGBA {
	return color.RGBA{uint8(r * a * 255), uint8(g * a * 255), uint8(b * a * 255), uint8(a * 255)}
}

// circle fills a circle, optionally adding light instead of painting over.
func circle(dst *ebiten.Image, x, y, rad float64, c color.RGBA, add bool) {
	var p vector.Path
	p.Arc(float32(x), float32(y), float32(rad), 0, 2*math.Pi, vector.Clockwise)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	if add {
		op.Blend = ebiten.BlendLighter
	}
	vector.FillPath(dst, &p, nil, op)
}

// glowDot is a soft light: a few circles of falling strength.
func glowDot(dst *ebiten.Image, x, y, rad float64, r, g, b, a float64) {
	for i := 4; i >= 1; i-- {
		k := float64(i) / 4
		circle(dst, x, y, rad*k, rgba(r, g, b, a*0.22), true)
	}
}

// drawOverlay draws what needs the screen's full sharpness: the drone, the
// charges and the drill beam.
func (r *Renderer) drawOverlay(dst *ebiten.Image, run *game.Run) {
	u := r.Scale()
	d := &run.Drone
	for _, c := range run.Charges {
		x, y := r.ToScreen(c.X, c.Y)
		circle(dst, x, y, 0.95*u, rgba(0.08, 0.08, 0.1, 1), false)
		circle(dst, x-0.25*u, y-0.25*u, 0.45*u, rgba(0.3, 0.3, 0.34, 1), false)
		// Blinks faster as the fuse burns down.
		rate := 3 + 14*(1-float64(c.Fuse)/game.ChargeFuse)
		if math.Sin(r.Time*rate*math.Pi) > 0 {
			glowDot(dst, x, y, 1.6*u, 1, 0.25, 0.15, 1)
			circle(dst, x, y, 0.35*u, rgba(1, 0.5, 0.4, 1), false)
		}
	}
	for _, k := range run.Wisps {
		x, y := r.ToScreen(k.X, k.Y)
		fl := 0.85 + 0.25*math.Sin(r.Time*19+k.Y)
		rad := (1.5 + 0.25*math.Sin(r.Time*11+k.X)) * u * k.Heat
		glowDot(dst, x, y, rad*2.6, 1, 0.45, 0.12, 0.8*fl)
		circle(dst, x, y, rad, rgba(1, 0.62, 0.22, 1), false)
		circle(dst, x, y-0.2*u, rad*0.62, rgba(1, 0.93, 0.7, 1), false)
		// Eyes, turned to the drone when it hunts.
		ex, ey := 0.0, 0.0
		if k.Hunting {
			dx, dy := d.X-k.X, d.Y-k.Y
			l := math.Max(0.1, math.Hypot(dx, dy))
			ex, ey = dx/l*0.35*u, dy/l*0.35*u
		}
		for _, s := range []float64{-1, 1} {
			circle(dst, x+s*0.42*u+ex, y-0.1*u+ey, 0.2*u, rgba(0.25, 0.06, 0.02, 1), false)
		}
	}
	if run.State == game.Dead || run.State == game.Scenery {
		return
	}
	sx, sy := r.ToScreen(d.X, d.Y)
	ax, ay := r.aimX-d.X, r.aimY-d.Y
	if l := math.Hypot(ax, ay); l > 0.01 {
		ax, ay = ax/l, ay/l
	} else {
		ax, ay = 0, 1
	}
	if d.Drilling {
		ex, ey := r.ToScreen(d.DrillX, d.DrillY)
		jx, jy := (r.rand()-0.5)*0.6*u, (r.rand()-0.5)*0.6*u
		lx, ly := sx+ax*1.4*u, sy+ay*1.4*u
		vector.StrokeLine(dst, float32(lx), float32(ly), float32(ex+jx), float32(ey+jy), float32(1.3*u), rgba(1, 0.45, 0.1, 0.35), true)
		vector.StrokeLine(dst, float32(lx), float32(ly), float32(ex+jx), float32(ey+jy), float32(0.4*u), rgba(1, 0.9, 0.7, 1), true)
		glowDot(dst, ex+jx, ey+jy, 2.2*u, 1, 0.7, 0.35, 1)
	}
	// Thruster pods.
	for _, s := range []float64{-1, 1} {
		px := sx + s*2.35*u
		vector.FillRect(dst, float32(px-0.6*u), float32(sy-0.5*u), float32(1.2*u), float32(2.0*u), rgba(0.13, 0.14, 0.17, 1), true)
		vector.FillRect(dst, float32(px-0.6*u), float32(sy-0.5*u), float32(1.2*u), float32(0.35*u), rgba(0.32, 0.34, 0.4, 1), true)
	}
	// Hull: a dark rim, a body, a lit top.
	circle(dst, sx, sy, 2.45*u, rgba(0.05, 0.05, 0.07, 1), false)
	circle(dst, sx, sy, 2.15*u, rgba(0.20, 0.22, 0.27, 1), false)
	circle(dst, sx-0.35*u, sy-0.45*u, 1.55*u, rgba(0.30, 0.33, 0.40, 1), false)
	circle(dst, sx-0.6*u, sy-0.8*u, 0.8*u, rgba(0.42, 0.46, 0.55, 1), false)
	// Heat shows as a red glow on the hull.
	if d.Heat > 40 {
		k := math.Min(1, (d.Heat-40)/70)
		circle(dst, sx, sy, 2.15*u, rgba(1, 0.25, 0.05, 0.55*k), true)
	}
	// The lamp turret, turned to the mouse.
	tx, ty := sx+ax*1.0*u, sy+ay*1.0*u
	circle(dst, tx, ty, 1.15*u, rgba(0.06, 0.06, 0.08, 1), false)
	circle(dst, tx+ax*0.35*u, ty+ay*0.35*u, 0.7*u, rgba(1, 0.95, 0.85, 1), false)
	glowDot(dst, tx+ax*0.5*u, ty+ay*0.5*u, 2.6*u, 1, 0.9, 0.75, 0.9)
	// Status light: green, amber, red; blinking when nearly gone.
	f := d.Hull / math.Max(1, d.MaxHull)
	lr, lg, lb := 0.3, 1.0, 0.5
	switch {
	case f < 0.3:
		lr, lg, lb = 1, 0.2, 0.15
	case f < 0.6:
		lr, lg, lb = 1, 0.7, 0.2
	}
	if f >= 0.3 || math.Sin(r.Time*12) > 0 {
		lx, ly := sx-ax*1.3*u, sy-ay*1.3*u
		circle(dst, lx, ly, 0.32*u, rgba(lr, lg, lb, 1), false)
		glowDot(dst, lx, ly, 1.1*u, lr, lg, lb, 0.6)
	}
}
