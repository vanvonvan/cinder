package ui

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/render"
)

// caveShot renders the title's cave at width pixels, after letting it run a
// moment so lava moves and glows.
func caveShot(width, height int, seed uint64, depth int) *ebiten.Image {
	run := game.NewScenery(seed, depth)
	r := render.New()
	img := ebiten.NewImage(width, height)
	in := game.Input{AimX: run.Drone.X, AimY: run.Drone.Y + 10}
	for range 90 {
		run.Idle()
		r.Step(run, in)
	}
	r.Draw(img, run)
	return img
}

// hottest finds the middle of the brightest part of an image.
func hottest(img *ebiten.Image) (float64, float64) {
	b := img.Bounds()
	px := make([]byte, b.Dx()*b.Dy()*4)
	img.ReadPixels(px)
	var sx, sy, n float64
	for y := 0; y < b.Dy(); y += 2 {
		for x := 0; x < b.Dx(); x += 2 {
			i := (y*b.Dx() + x) * 4
			l := (float64(px[i]) + float64(px[i+1])) / 510
			if l > 0.75 {
				sx += float64(x) * l
				sy += float64(y) * l
				n += l
			}
		}
	}
	if n == 0 {
		return float64(b.Dx()) / 2, float64(b.Dy()) / 2
	}
	return sx / n, sy / n
}

// crop copies the w by h part of src whose point (fx, fy) lands at
// (ax, ay) in the result, as shares of its size, kept inside src.
func crop(dst, src *ebiten.Image, fx, fy, ax, ay float64) {
	d, b := dst.Bounds(), src.Bounds()
	w, h := float64(d.Dx()), float64(d.Dy())
	x := math.Max(0, math.Min(float64(b.Dx())-w, fx-w*ax))
	y := math.Max(0, math.Min(float64(b.Dy())-h, fy-h*ay))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-x, -y)
	dst.DrawImage(src, op)
}

// PaintIcon paints the app icon: a rounded square cut from a real cave,
// around its glowing lava.
func PaintIcon(dst *ebiten.Image) {
	s := float64(dst.Bounds().Dx())
	// Rendered big so each grain is chunky.
	big := caveShot(int(s*2.4), int(s*2), 0xC1D3, 6)
	fx, fy := hottest(big)
	tile := ebiten.NewImage(int(s), int(s))
	crop(tile, big, fx, fy, 0.5, 0.66)
	// Cut the rounded square, as macOS icons are, with a margin.
	m, side, corner := s*0.098, s*0.804, s*0.804*0.225
	mask := ebiten.NewImage(int(s), int(s))
	var p vector.Path
	p.MoveTo(float32(m+corner), float32(m))
	p.ArcTo(float32(m+side), float32(m), float32(m+side), float32(m+side), float32(corner))
	p.ArcTo(float32(m+side), float32(m+side), float32(m), float32(m+side), float32(corner))
	p.ArcTo(float32(m), float32(m+side), float32(m), float32(m), float32(corner))
	p.ArcTo(float32(m), float32(m), float32(m+side), float32(m), float32(corner))
	p.Close()
	vector.FillPath(mask, &p, nil, &vector.DrawPathOptions{AntiAlias: true})
	dst.Clear()
	for i := 6; i >= 1; i-- {
		so := &ebiten.DrawImageOptions{}
		so.GeoM.Translate(0, s*0.01*float64(i))
		so.ColorScale.Scale(0, 0, 0, 0.06)
		dst.DrawImage(mask, so)
	}
	cut := ebiten.NewImage(int(s), int(s))
	cut.DrawImage(mask, nil)
	cut.DrawImage(tile, &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceIn})
	dst.DrawImage(cut, nil)
}

// PaintBanner paints the README's banner from a real cave, with the name.
func PaintBanner(dst *ebiten.Image) {
	b := dst.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	big := caveShot(b.Dx(), b.Dx(), 0xC1D3, 6)
	fx, fy := hottest(big)
	crop(dst, big, fx, fy, 0.6, 0.62)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w*0.7/256, h)
	dst.DrawImage(leftShade, op)
	k := h / 720
	x := w * 0.07
	drawCaps(dst, "A descent through living rock", x+4*k, h*0.36, 22*k, left, cGold)
	drawText(dst, "Cinder", x-8*k, h*0.36+220*k, 250*k, serif, left, cInk)
	drawText(dst, "Fly a mining drone down ten depths of falling sand, fire and water.", x, h*0.36+290*k, 28*k, sans, left, cMuted)
}
