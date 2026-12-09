package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/store"
)

// The interface palette: warm paper-white type on smoked glass, ember gold
// for what matters, a cold teal for frost.
var (
	cInk    = color.NRGBA{238, 228, 212, 255}
	cMuted  = color.NRGBA{160, 152, 142, 255}
	cFaint  = color.NRGBA{110, 104, 98, 255}
	cGold   = color.NRGBA{255, 178, 72, 255}
	cRed    = color.NRGBA{255, 92, 64, 255}
	cFrost  = color.NRGBA{120, 220, 230, 255}
	cGreen  = color.NRGBA{130, 230, 150, 255}
	cGlass  = color.NRGBA{9, 9, 13, 222}
	cLine   = color.NRGBA{255, 178, 72, 60}
	cShadow = color.NRGBA{0, 0, 0, 120}
)

func alpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(float64(c.A) * math.Max(0, math.Min(1, a)))
	return c
}

func fill(dst *ebiten.Image, r rect, c color.NRGBA) {
	vector.FillRect(dst, float32(r.x), float32(r.y), float32(r.w), float32(r.h), c, false)
}

func line(dst *ebiten.Image, x0, y0, x1, y1, w float64, c color.NRGBA) {
	vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(w), c, true)
}

func dot(dst *ebiten.Image, x, y, r float64, c color.NRGBA) {
	vector.FillCircle(dst, float32(x), float32(y), float32(r), c, true)
}

// ember draws the little glowing ember used as the money sign.
func ember(dst *ebiten.Image, x, y, r float64) {
	for i := 4; i >= 1; i-- {
		dot(dst, x, y, r*(1+float64(i)*0.55), alpha(cGold, 0.07))
	}
	dot(dst, x, y, r, cGold)
	dot(dst, x-r*0.25, y-r*0.25, r*0.45, color.NRGBA{255, 236, 190, 255})
}

// glass draws a panel: smoked dark glass, a hairline frame and a warm
// highlight along the top edge.
func glass(dst *ebiten.Image, r rect, k float64) {
	fill(dst, rect{r.x + 6*k, r.y + 10*k, r.w, r.h}, cShadow)
	fill(dst, r, cGlass)
	vector.StrokeRect(dst, float32(r.x), float32(r.y), float32(r.w), float32(r.h), float32(math.Max(1, k)), cLine, false)
	line(dst, r.x+r.w*0.2, r.y, r.x+r.w*0.8, r.y, math.Max(1, 1.5*k), alpha(cGold, 0.55))
}

// shade darkens what is behind a panel.
func shade(dst *ebiten.Image, a float64) {
	b := dst.Bounds()
	fill(dst, rect{0, 0, float64(b.Dx()), float64(b.Dy())}, color.NRGBA{4, 4, 8, uint8(255 * a)})
}

// row draws a menu row: a gold edge and a faint wash when chosen.
func row(dst *ebiten.Image, it item, chosen bool, k float64) {
	if chosen {
		fill(dst, it.r, alpha(cGold, 0.08))
		fill(dst, rect{it.r.x, it.r.y + 6*k, 3 * k, it.r.h - 12*k}, cGold)
	}
}

// button draws a framed button with a label in capitals.
func button(dst *ebiten.Image, it item, label string, chosen, primary bool, k float64) {
	c := cMuted
	if chosen {
		c = cInk
	}
	if primary {
		fill(dst, it.r, alpha(cGold, 0.10+0.12*b2f(chosen)))
	} else if chosen {
		fill(dst, it.r, alpha(cGold, 0.07))
	}
	edge := alpha(cGold, 0.25+0.5*b2f(chosen))
	if it.off {
		c, edge = cFaint, alpha(cFaint, 0.3)
	}
	vector.StrokeRect(dst, float32(it.r.x), float32(it.r.y), float32(it.r.w), float32(it.r.h), float32(math.Max(1, k)), edge, false)
	drawCaps(dst, label, it.r.x+it.r.w/2, it.r.y+it.r.h/2+5*k, 14*k, center, c)
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// leftShade is a soft dark band down the left side, so the title reads over
// the bright cave.
var leftShade = func() *ebiten.Image {
	img := ebiten.NewImage(256, 1)
	px := make([]byte, 256*4)
	for i := range 256 {
		t := float64(i) / 255
		a := math.Pow(1-t, 1.6) * 0.9
		px[i*4+3] = uint8(a * 255)
	}
	img.WritePixels(px)
	return img
}()

func (a *App) drawScreens(dst *ebiten.Image) {
	f := a.f
	k := f.k()
	switch f.screen {
	case scTitle:
		a.drawTitle(dst, k)
	case scPlay:
		a.drawHUD(dst, k)
	case scPause:
		a.drawHUD(dst, k)
		a.drawPause(dst, k)
	case scShop:
		a.drawShop(dst, k)
	case scOver:
		a.drawOver(dst, k)
	case scBest:
		a.drawSide(dst, k, 0.75)
		a.drawBest(dst, k)
	case scSeed:
		a.drawSide(dst, k, 0.75)
		a.drawSeed(dst, k)
	case scControls:
		if f.scene() == f.scenery {
			a.drawSide(dst, k, 0.75)
		} else {
			shade(dst, 0.5)
		}
		a.drawControls(dst, k)
	case scHelp:
		if f.scene() == f.scenery {
			a.drawSide(dst, k, 0.6)
		} else {
			shade(dst, 0.45)
		}
		a.drawHelp(dst, k)
	}
	if f.st.Muted && f.screen != scTitle {
		drawCaps(dst, "Muted · M", f.w-28*k, f.h-24*k, 11*k, right, cFaint)
	}
}

func (a *App) drawSide(dst *ebiten.Image, k, s float64) {
	shade(dst, s*0.6)
}

func (a *App) drawTitle(dst *ebiten.Image, k float64) {
	f := a.f
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(f.w*0.75/256, f.h)
	dst.DrawImage(leftShade, op)
	x := f.w * 0.085
	fade := math.Min(1, float64(f.ticks)/50)
	drawCaps(dst, "A descent through living rock", x+4*k, f.h*0.255, 13*k, left, alpha(cGold, fade))
	drawText(dst, "Cinder", x-6*k, f.h*0.255+150*k, 170*k, serif, left, alpha(cInk, fade))
	drawText(dst, "Ten depths of fire, water and falling stone. Drill, blast and freeze your way to the bottom.", x, f.h*0.255+196*k, 18*k, sans, left, alpha(cMuted, fade))
	today := store.Today(f.now())
	labels := map[int]string{
		idDescend: "Descend", idDaily: "Daily descent", idSeed: "Play a seed",
		idBest: "Best runs", idHelp: "How to play", idControls: "Controls", idQuit: "Quit",
	}
	for i, it := range f.items() {
		chosen := i == f.sel
		row(dst, it, chosen, k)
		c := cMuted
		if chosen {
			c = cInk
		}
		drawText(dst, labels[it.id], it.r.x+22*k, it.r.y+it.r.h/2+9*k, 25*k, serif, left, c)
		note := ""
		switch it.id {
		case idDaily:
			note = f.now().Format("2 Jan")
			if b, ok := f.st.DailyBest(today); ok {
				note += fmt.Sprintf(" · best %d", b.Score)
			}
		case idBest:
			if len(f.st.Best) > 0 {
				note = fmt.Sprintf("%d", f.st.Best[0].Score)
			}
		}
		drawText(dst, note, it.r.x+it.r.w-12*k, it.r.y+it.r.h/2+6*k, 14*k, sans, right, cFaint)
	}
	help := "↑ ↓ and Enter, or the mouse   ·   M mute   ·   F11 full screen"
	drawText(dst, help, x, f.h-36*k, 13*k, sans, left, cFaint)
	if f.saveErr != "" {
		drawText(dst, f.saveErr, x, f.h-62*k, 14*k, sans, left, cRed)
	}
	drawText(dst, "v"+Version, f.w-28*k, f.h-36*k, 12*k, sans, right, cFaint)
}

// Version is set by main.
var Version = "dev"

// depthNames give each depth a feeling, shown on its title card.
var depthNames = [cave.Deepest + 1]string{
	"", "The upper galleries", "Root cellars", "Where the wisps stir", "Oil and old wood",
	"The warm dark", "Glass rivers", "Gas pockets", "The furnace halls", "Near the heart", "The heart of the mountain",
}

func (a *App) drawHUD(dst *ebiten.Image, k float64) {
	f, r := a.f, a.f.run
	d := &r.Drone
	m := 30 * k
	corner(dst, 0, 0, 340*k, 150*k, false)
	corner(dst, f.w-340*k, 0, 340*k, 150*k, true)
	// Depth, top left.
	drawCaps(dst, "Depth", m, m+12*k, 11*k, left, cMuted)
	drawText(dst, fmt.Sprint(r.Depth), m-2*k, m+60*k, 50*k, serif, left, cInk)
	drawText(dst, fmt.Sprintf("of %d", cave.Deepest), m+textWidth(fmt.Sprint(r.Depth), 50*k, serif)+8*k, m+60*k, 18*k, serif, left, cMuted)
	sub := "Seed " + SeedCode(r.Seed)
	if f.daily {
		sub = "Daily descent · " + f.now().Format("2 Jan")
	}
	drawText(dst, sub, m, m+84*k, 13*k, sans, left, cFaint)
	// Embers, top right.
	drawCaps(dst, "Embers", f.w-m, m+12*k, 11*k, right, cMuted)
	n := fmt.Sprint(r.Embers)
	drawText(dst, n, f.w-m, m+60*k, 50*k, serif, right, cGold)
	ember(dst, f.w-m-textWidth(n, 50*k, serif)-16*k, m+44*k, 6*k)
	drawText(dst, fmt.Sprintf("%d found this run", r.Found), f.w-m, m+84*k, 13*k, sans, right, cFaint)
	// Tools, bottom middle.
	cx, by := f.w/2, f.h-m
	chg := r.Up.MaxCharges()
	gap := 16 * k
	x0 := cx - 40*k - float64(chg-1)*gap
	for i := range chg {
		x := x0 + float64(i)*gap
		if i < d.Charges {
			dot(dst, x, by-24*k, 5*k, cRed)
		} else {
			vector.StrokeCircle(dst, float32(x), float32(by-24*k), float32(5*k), float32(k), alpha(cMuted, 0.5), true)
		}
	}
	drawCaps(dst, "Charges · "+f.binds.short(actThrow), cx-40*k, by, 10*k, right, cMuted)
	fw := 150 * k
	fr := d.Frost / math.Max(1, r.Up.MaxFrost())
	fill(dst, rect{cx + 40*k, by - 27*k, fw, 6 * k}, alpha(cMuted, 0.2))
	fill(dst, rect{cx + 40*k, by - 27*k, fw * fr, 6 * k}, cFrost)
	drawCaps(dst, "Frost · "+f.binds.short(actFrost), cx+40*k, by, 10*k, left, cMuted)
	// Hull and heat, under the drone.
	if r.State == game.Playing || r.State == game.Cleared {
		sx, sy := a.r.ToScreen(d.X, d.Y)
		u := a.r.Scale()
		bw := 8 * u
		hf := d.Hull / math.Max(1, d.MaxHull)
		hc := cGreen
		switch {
		case hf < 0.3:
			hc = cRed
		case hf < 0.6:
			hc = cGold
		}
		y := sy + 4.2*u
		fill(dst, rect{sx - bw/2 - k, y - k, bw + 2*k, 4*k + 2*k}, color.NRGBA{0, 0, 0, 150})
		fill(dst, rect{sx - bw/2, y, bw * hf, 4 * k}, hc)
		if d.Heat > 15 {
			hk := math.Min(1, d.Heat/150)
			fill(dst, rect{sx - bw/2 - k, y + 6*k, bw + 2*k, 3*k + 2*k}, color.NRGBA{0, 0, 0, 150})
			fill(dst, rect{sx - bw/2, y + 7*k, bw * hk, 3 * k}, color.NRGBA{255, uint8(170 - 110*hk), 40, 255})
		}
	}
	// How far down: a thin gauge on the right edge, with the shaft at its foot.
	gx, g0, g1 := f.w-18*k, f.h*0.25, f.h*0.75
	line(dst, gx, g0, gx, g1, math.Max(1, k), alpha(cMuted, 0.35))
	sy := g0 + (g1-g0)*float64(r.Level.ShaftY)/cave.H
	line(dst, gx-6*k, sy, gx+6*k, sy, 2*k, cGold)
	py := g0 + (g1-g0)*d.Y/cave.H
	dot(dst, gx, py, 4*k, cInk)
	// The way to the shaft, when it is off screen.
	a.shaftPointer(dst, k)
	// The depth's title card as it begins.
	if f.banner < 240 && r.State == game.Playing {
		t := float64(f.banner)
		al := math.Min(1, t/40) * math.Min(1, (240-t)/60)
		drawCaps(dst, fmt.Sprintf("Depth %d", r.Depth), f.w/2, f.h*0.3, 14*k, center, alpha(cGold, al))
		drawText(dst, depthNames[r.Depth], f.w/2, f.h*0.3+50*k, 44*k, serif, center, alpha(cInk, al))
		if r.Depth == 1 && f.st.Runs == 0 {
			drawText(dst, "Find the shaft at the bottom. Drill gold embers on the way.", f.w/2, f.h*0.3+82*k, 16*k, sans, center, alpha(cMuted, al))
		}
	}
	if r.State == game.Cleared {
		drawText(dst, "Into the shaft", f.w/2, f.h*0.35, 44*k, serif, center, alpha(cInk, float64(f.wait)/30))
	}
}

// corner darkens a top corner softly, so numbers read over bright rock.
func corner(dst *ebiten.Image, x, y, w, h float64, flip bool) {
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(256, 0)
	}
	op.GeoM.Scale(w/256, h)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleAlpha(0.55)
	dst.DrawImage(leftShade, op)
}

func (a *App) shaftPointer(dst *ebiten.Image, k float64) {
	f, r := a.f, a.f.run
	l := r.Level
	tx, ty := a.r.ToScreen(float64(l.ShaftX0+l.ShaftX1)/2, float64(l.ShaftY))
	in := 60 * k
	if tx > in && tx < f.w-in && ty > in && ty < f.h-in {
		return
	}
	cx, cy := f.w/2, f.h/2
	dx, dy := tx-cx, ty-cy
	bottom := 110 * k // keep clear of the tools
	ext := f.h/2 - in
	if dy > 0 {
		ext = f.h/2 - bottom
	}
	s := math.Min((f.w/2-in)/math.Max(1e-6, math.Abs(dx)), ext/math.Max(1e-6, math.Abs(dy)))
	px, py := cx+dx*s, cy+dy*s
	ang := math.Atan2(dy, dx)
	ux, uy := math.Cos(ang), math.Sin(ang)
	vx, vy := -uy, ux
	sz := 9 * k
	pulse := 0.55 + 0.25*math.Sin(float64(f.ticks)*0.08)
	c := alpha(cGold, pulse)
	line(dst, px-ux*sz+vx*sz, py-uy*sz+vy*sz, px, py, 2*k, c)
	line(dst, px-ux*sz-vx*sz, py-uy*sz-vy*sz, px, py, 2*k, c)
	drawCaps(dst, "Shaft", px-ux*26*k, py-uy*26*k+4*k, 9*k, center, c)
}

func (a *App) drawPause(dst *ebiten.Image, k float64) {
	f := a.f
	shade(dst, 0.5)
	p := f.pausePanel()
	glass(dst, p, k)
	drawCaps(dst, "Paused", p.x+48*k, p.y+52*k, 12*k, left, cGold)
	r := f.run
	drawText(dst, fmt.Sprintf("Depth %d · %d embers · %s", r.Depth, r.Embers, clock(r.Seconds())), p.x+48*k, p.y+86*k, 20*k, serif, left, cMuted)
	for i, it := range f.items() {
		chosen := i == f.sel
		row(dst, it, chosen, k)
		c := cMuted
		if chosen {
			c = cInk
		}
		label, value := "", ""
		switch it.id {
		case idResume:
			label = "Resume"
		case idSound:
			label = "Sound"
			if f.st.Muted {
				value = "muted"
			} else {
				value = fmt.Sprintf("%d%%", int(math.Round(f.st.Volume*100)))
			}
			if chosen {
				value = "‹  " + value + "  ›"
			}
		case idFull:
			label, value = "Full screen", map[bool]string{true: "on", false: "off"}[f.fullWant]
		case idHelp:
			label = "How to play"
		case idControls:
			label = "Controls"
		case idAbandon:
			label = "Abandon this run"
		}
		drawText(dst, label, it.r.x+20*k, it.r.y+it.r.h/2+8*k, 22*k, serif, left, c)
		drawText(dst, value, it.r.x+it.r.w-14*k, it.r.y+it.r.h/2+6*k, 15*k, sans, right, cMuted)
	}
	drawText(dst, "Esc to resume", p.x+p.w/2, p.y+p.h-26*k, 13*k, sans, center, cFaint)
}

func (a *App) drawShop(dst *ebiten.Image, k float64) {
	f, r := a.f, a.f.run
	shade(dst, 0.35)
	p := f.shopPanel()
	glass(dst, p, k)
	drawCaps(dst, fmt.Sprintf("Depth %d cleared", r.Depth), p.x+40*k, p.y+50*k, 12*k, left, cGold)
	drawText(dst, "The workshop", p.x+38*k, p.y+100*k, 44*k, serif, left, cInk)
	n := fmt.Sprint(r.Embers)
	drawText(dst, n, p.x+p.w-40*k, p.y+100*k, 44*k, serif, right, cGold)
	ember(dst, p.x+p.w-40*k-textWidth(n, 44*k, serif)-16*k, p.y+86*k, 6*k)
	drawText(dst, "embers to spend", p.x+p.w-40*k, p.y+124*k, 13*k, sans, right, cFaint)
	for i, it := range f.items() {
		chosen := i == f.sel
		row(dst, it, chosen, k)
		ty := it.r.y + it.r.h/2
		switch {
		case it.id >= idPart:
			part := game.Part(it.id - idPart)
			info := game.Parts[part]
			lvl := r.Up.Level(part)
			c := cInk
			if !chosen {
				c = alpha(cInk, 0.85)
			}
			drawText(dst, fmt.Sprintf("%d", int(part)+1), it.r.x+20*k, ty+6*k, 14*k, sans, left, cFaint)
			drawText(dst, info.Name, it.r.x+44*k, ty-1*k, 22*k, serif, left, c)
			drawText(dst, info.Says, it.r.x+44*k, ty+19*k, 13*k, sans, left, cMuted)
			for j := range game.MaxLevel {
				x := it.r.x + it.r.w - 190*k + float64(j)*18*k
				if j < lvl {
					dot(dst, x, ty, 5*k, cGold)
				} else {
					vector.StrokeCircle(dst, float32(x), float32(ty), float32(5*k), float32(k), alpha(cMuted, 0.6), true)
				}
			}
			cost := r.Cost(part)
			switch {
			case cost == 0:
				drawCaps(dst, "Best", it.r.x+it.r.w-16*k, ty+5*k, 11*k, right, cMuted)
			default:
				cc := cGold
				if cost > r.Embers {
					cc = cFaint
				}
				drawText(dst, fmt.Sprint(cost), it.r.x+it.r.w-16*k, ty+8*k, 22*k, serif, right, cc)
			}
		case it.id == idRepair:
			d := &r.Drone
			drawText(dst, "Mend the hull", it.r.x+44*k, ty+7*k, 22*k, serif, left, alpha(cInk, 0.85+0.15*b2f(chosen)))
			bw := 110 * k
			bx := it.r.x + it.r.w - 190*k - 5*k
			hf := d.Hull / math.Max(1, d.MaxHull)
			fill(dst, rect{bx, ty - 3*k, bw, 6 * k}, alpha(cMuted, 0.2))
			fill(dst, rect{bx, ty - 3*k, bw * hf, 6 * k}, cGreen)
			drawText(dst, fmt.Sprintf("%d / %d", int(math.Ceil(d.Hull)), int(d.MaxHull)), bx, ty+22*k, 12*k, sans, left, cFaint)
			cost := r.RepairCost()
			if cost == 0 {
				drawCaps(dst, "Whole", it.r.x+it.r.w-16*k, ty+5*k, 11*k, right, cMuted)
			} else {
				cc := cGold
				if r.Embers == 0 {
					cc = cFaint
				}
				drawText(dst, fmt.Sprint(min(cost, max(r.Embers, cost))), it.r.x+it.r.w-16*k, ty+8*k, 22*k, serif, right, cc)
			}
		case it.id == idNext:
			label := fmt.Sprintf("Descend to depth %d", r.Depth+1)
			button(dst, it, label, chosen, true, k)
		}
	}
	drawText(dst, "Click or press 1 to 6 to buy  ·  Enter to choose  ·  Esc for the menu", p.x+p.w/2, p.y+p.h-24*k, 13*k, sans, center, cFaint)
}

func capital(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

func clock(s int) string { return fmt.Sprintf("%d:%02d", s/60, s%60) }

func (a *App) drawOver(dst *ebiten.Image, k float64) {
	f := a.f
	res := f.result
	shade(dst, 0.4)
	p := f.overPanel()
	glass(dst, p, k)
	kicker, head := "The drone was lost", capital(res.Cause)
	if res.Cause == "" {
		head = "Lost in the dark"
	}
	if res.Won {
		kicker, head = "Ten depths down", "You reached the heart"
	}
	if f.daily {
		kicker = "Daily descent · " + kicker
	}
	drawCaps(dst, kicker, p.x+p.w/2, p.y+56*k, 12*k, center, cGold)
	drawText(dst, head, p.x+p.w/2, p.y+112*k, 46*k, serif, center, cInk)
	// The score, big, with its parts beneath.
	drawText(dst, fmt.Sprint(res.Score), p.x+p.w/2, p.y+218*k, 84*k, serif, center, cGold)
	stats := []struct{ v, l string }{
		{fmt.Sprint(res.Depth), "depth"}, {fmt.Sprint(res.Embers), "embers"}, {clock(res.Seconds), "time"},
	}
	for i, s := range stats {
		x := p.x + p.w*(float64(i)+0.5)/3
		drawText(dst, s.v, x, p.y+292*k, 28*k, serif, center, cInk)
		drawCaps(dst, s.l, x, p.y+316*k, 10*k, center, cMuted)
	}
	msg := ""
	switch {
	case f.dayBest && f.daily:
		msg = "Your best descent today"
	case f.st.Runs == 1:
		msg = "Your first descent"
	case f.place == 1:
		msg = "A new best run"
	case f.place > 0:
		msg = fmt.Sprintf("Number %d of your best runs", f.place)
	}
	drawText(dst, msg, p.x+p.w/2, p.y+366*k, 18*k, serif, center, cGold)
	if !f.daily {
		drawText(dst, "Seed "+SeedCode(res.Seed), p.x+p.w/2, p.y+392*k, 13*k, sans, center, cFaint)
	}
	for i, it := range f.items() {
		label := map[int]string{idAgain: "Descend again", idTitle: "Title"}[it.id]
		button(dst, it, label, i == f.sel, it.id == idAgain, k)
	}
}

func (a *App) drawBest(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.bestPanel()
	glass(dst, p, k)
	drawCaps(dst, fmt.Sprintf("%d runs played", f.st.Runs), p.x+48*k, p.y+50*k, 12*k, left, cGold)
	drawText(dst, "Best runs", p.x+46*k, p.y+102*k, 44*k, serif, left, cInk)
	y := p.y + 150*k
	cols := []float64{0, 60, 190, 300, 400, 520}
	heads := []string{"", "Score", "Depth", "Embers", "Time", "When"}
	for i, h := range heads {
		drawCaps(dst, h, p.x+48*k+cols[i]*k, y, 10*k, left, cMuted)
	}
	y += 14 * k
	line(dst, p.x+48*k, y, p.x+p.w-48*k, y, math.Max(1, k), alpha(cMuted, 0.25))
	if len(f.st.Best) == 0 {
		drawText(dst, "No runs yet. The cave is waiting.", p.x+p.w/2, y+80*k, 20*k, serif, center, cMuted)
	}
	for i, b := range f.st.Best {
		y += 38 * k
		c := cInk
		if i > 0 {
			c = alpha(cInk, 0.8)
		}
		depth := fmt.Sprint(b.Depth)
		if b.Won {
			depth = "the heart"
		}
		when := b.Date
		if b.Daily {
			when += " · daily"
		}
		vals := []string{fmt.Sprint(i + 1), fmt.Sprint(b.Score), depth, fmt.Sprint(b.Embers), clock(b.Seconds), when}
		for j, v := range vals {
			cc := c
			if j == 0 {
				cc = cFaint
			}
			if j == 1 {
				cc = cGold
			}
			drawText(dst, v, p.x+48*k+cols[j]*k, y, 19*k, serif, left, cc)
		}
	}
	for i, it := range f.items() {
		button(dst, it, "Back", i == f.sel, false, k)
	}
}

func (a *App) drawSeed(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.seedPanel()
	glass(dst, p, k)
	drawCaps(dst, "Play a seed", p.x+48*k, p.y+50*k, 12*k, left, cGold)
	drawText(dst, "Type a seed code: the same code always makes the same caves.", p.x+48*k, p.y+80*k, 15*k, sans, left, cMuted)
	box := rect{p.x + 48*k, p.y + 104*k, p.w - 96*k, 66 * k}
	fill(dst, box, color.NRGBA{0, 0, 0, 120})
	vector.StrokeRect(dst, float32(box.x), float32(box.y), float32(box.w), float32(box.h), float32(math.Max(1, k)), alpha(cGold, 0.5), false)
	s := f.seedIn
	if s == "" {
		drawText(dst, "e.g. 4F2A9C", box.x+20*k, box.y+46*k, 34*k, serif, left, cFaint)
	} else {
		drawText(dst, s, box.x+20*k, box.y+46*k, 34*k, serif, left, cInk)
	}
	if (f.ticks/30)%2 == 0 {
		cx := box.x + 20*k + textWidth(s, 34*k, serif) + 3*k
		fill(dst, rect{cx, box.y + 16*k, 2 * k, 36 * k}, cGold)
	}
	for i, it := range f.items() {
		label := map[int]string{idStart: "Descend", idBack: "Back"}[it.id]
		button(dst, it, label, i == f.sel, it.id == idStart, k)
	}
}

// helpRows are the controls, in the player's own keys.
func (b binds) helpRows() []struct{ keys, does string } {
	fly := b.short(actUp) + " " + b.short(actLeft) + " " + b.short(actDown) + " " + b.short(actRight)
	if alt := []string{b[actUp][1], b[actLeft][1], b[actDown][1], b[actRight][1]}; alt[0] != "" && alt[1] != "" && alt[2] != "" && alt[3] != "" {
		fly += "  or  " + bindLabel(alt[0]) + " " + bindLabel(alt[1]) + " " + bindLabel(alt[2]) + " " + bindLabel(alt[3])
	}
	return []struct{ keys, does string }{
		{fly, "Fly. Up is the main thruster."},
		{"Mouse", "Aim the lamp and the tools."},
		{b.label(actDrill), "Drill dirt, sand, ice, wood and moss. Gold embers pay for upgrades."},
		{b.label(actThrow), "Throw a charge. It breaks rock and sets gas and oil alight."},
		{b.label(actFrost), "Spray frost: water freezes, lava turns to glass, fire and wisps go out."},
		{"Esc", "Pause.   M  mute.   F11  full screen.   Change keys in Controls."},
	}
}

func (a *App) drawControls(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.controlsPanel()
	glass(dst, p, k)
	drawCaps(dst, "Controls", p.x+48*k, p.y+52*k, 12*k, left, cGold)
	drawText(dst, "Choose a slot, then press a key or click", p.x+46*k, p.y+100*k, 34*k, serif, left, cInk)
	for i, it := range f.items() {
		chosen := i == f.sel
		if it.id >= idBind {
			b := it.id - idBind
			act, slot := action(b/2), b%2
			if slot == 0 {
				drawText(dst, actionLabels[act], p.x+48*k, it.r.y+it.r.h/2+8*k, 22*k, serif, left, alpha(cInk, 0.85+0.15*b2f(chosen)))
			}
			waiting := f.capture == b
			fill(dst, it.r, color.NRGBA{0, 0, 0, 90})
			edge := alpha(cMuted, 0.3)
			if chosen {
				edge = alpha(cGold, 0.8)
				fill(dst, it.r, alpha(cGold, 0.08))
			}
			vector.StrokeRect(dst, float32(it.r.x), float32(it.r.y), float32(it.r.w), float32(it.r.h), float32(math.Max(1, k)), edge, false)
			label, c := bindLabel(f.binds[act][slot]), cInk
			if f.binds[act][slot] == "" {
				c = cFaint
			}
			if waiting {
				label, c = "Press a key…", alpha(cGold, 0.6+0.4*math.Sin(float64(f.ticks)*0.15))
			}
			drawText(dst, label, it.r.x+it.r.w/2, it.r.y+it.r.h/2+6*k, 17*k, sans, center, c)
			continue
		}
		label := map[int]string{idReset: "Reset to defaults", idBack: "Back"}[it.id]
		button(dst, it, label, chosen, false, k)
	}
	hint := "Enter or click to change  ·  Delete to clear a slot  ·  Esc to go back"
	if f.capture >= 0 {
		hint = "Press the key or mouse button to use  ·  Esc to cancel"
		if f.refused != "" {
			hint = bindLabel(f.refused) + " is kept for the menus. Choose another key."
		}
	}
	drawText(dst, hint, p.x+p.w/2, p.y+p.h-118*k, 14*k, sans, center, cFaint)
}

func (a *App) drawHelp(dst *ebiten.Image, k float64) {
	f := a.f
	p := f.helpPanel()
	glass(dst, p, k)
	drawCaps(dst, "How to play", p.x+56*k, p.y+54*k, 12*k, left, cGold)
	drawText(dst, "Fly the drone down ten depths", p.x+54*k, p.y+106*k, 40*k, serif, left, cInk)
	intro := "Each depth ends in a shaft at the bottom. Lava, fire, steam and hot air wear down the hull, and fire wisps hunt by sight. Between depths, spend embers on repairs and better parts. Rock is too hard to drill: blast it, or find a way round."
	y := p.y + 144*k
	for _, l := range wrap(intro, 16*k, sans, p.w-112*k) {
		drawText(dst, l, p.x+56*k, y, 16*k, sans, left, cMuted)
		y += 24 * k
	}
	y += 24 * k
	for _, c := range f.binds.helpRows() {
		drawCaps(dst, c.keys, p.x+56*k, y, 11*k, left, cGold)
		drawText(dst, c.does, p.x+300*k, y+1*k, 17*k, sans, left, cInk)
		y += 44 * k
	}
	drawText(dst, "Press any key or click to go on", p.x+p.w/2, p.y+p.h-30*k, 14*k, sans, center, cFaint)
}
