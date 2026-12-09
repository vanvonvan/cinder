// Package render draws the cave: cells coloured on the CPU, lit on the GPU
// by the drone's lamp with real shadows and by everything that glows.
package render

import (
	_ "embed"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/sim"
)

//go:embed light.kage
var lightSrc []byte

//go:embed blur.kage
var blurSrc []byte

//go:embed final.kage
var finalSrc []byte

// ViewW is how many cells fit across the screen. The cave is wider, so the
// camera follows the drone sideways as well as down.
const ViewW = 240

// cols is the width of the cell images: one more than fit, for scrolling.
const cols = ViewW + 1

var shaders struct {
	light, blur, final *ebiten.Shader
}

func loadShaders() {
	if shaders.final != nil {
		return
	}
	must := func(src []byte) *ebiten.Shader {
		s, err := ebiten.NewShader(src)
		if err != nil {
			panic(err)
		}
		return s
	}
	shaders.light = must(lightSrc)
	shaders.blur = must(blurSrc)
	shaders.final = must(finalSrc)
}

// Renderer keeps the images and the camera between frames.
type Renderer struct {
	vh                         int // rows of cells drawn (one more than fit, for scrolling)
	albedo, emit, occ, light   *ebiten.Image
	half, halfB, quart, quartB *ebiten.Image
	pa, pe, po                 []byte
	level                      *cave.Level
	back, grain                []float32 // per-level textures
	detail                     []uint8   // pebbles, cracks and veins

	CamX, CamY float64 // top left of the view, in cells
	camVX      float64
	camVY      float64
	shake      float64
	shakeX     float64
	shakeY     float64
	flash      float64
	parts      []particle
	rng        uint64
	Time       float64
	screenW    int
	screenH    int
	aimX, aimY float64
	fade       float64 // 0 = black, 1 = fully shown
	left       int     // first column in the cell images
	depth      []uint8
	lampX      float32
	lampY      float32
}

// New makes a renderer.
func New() *Renderer {
	loadShaders()
	return &Renderer{rng: 0x2545F4914F6CDD1D, fade: 0}
}

func (r *Renderer) rand() float64 {
	r.rng ^= r.rng << 13
	r.rng ^= r.rng >> 7
	r.rng ^= r.rng << 17
	return float64(r.rng>>11) / (1 << 53)
}

// Scale is screen pixels per cell.
func (r *Renderer) Scale() float64 { return float64(r.screenW) / ViewW }

// ToWorld turns a screen position into cells.
func (r *Renderer) ToWorld(sx, sy float64) (float64, float64) {
	s := r.Scale()
	if s == 0 {
		return 0, 0
	}
	return (sx-r.shakeX)/s + r.CamX, (sy-r.shakeY)/s + r.CamY
}

// ToScreen turns cells into a screen position.
func (r *Renderer) ToScreen(x, y float64) (float64, float64) {
	s := r.Scale()
	return (x-r.CamX)*s + r.shakeX, (y-r.CamY)*s + r.shakeY
}

// Resize sets the screen size before anything is drawn, for tests.
func (r *Renderer) Resize(w, h int) { r.resize(w, h) }

// viewRows is how many rows of cells the screen shows.
func (r *Renderer) viewRows() int {
	if r.screenW == 0 {
		return 200
	}
	return int(math.Ceil(float64(r.screenH)/r.Scale())) + 1
}

func (r *Renderer) resize(w, h int) {
	if w == r.screenW && h == r.screenH && r.albedo != nil {
		return
	}
	r.screenW, r.screenH = w, h
	vh := r.viewRows()
	if vh == r.vh && r.albedo != nil {
		return
	}
	r.vh = vh
	for _, im := range []*ebiten.Image{r.albedo, r.emit, r.occ, r.light, r.half, r.halfB, r.quart, r.quartB} {
		if im != nil {
			im.Deallocate()
		}
	}
	r.albedo = ebiten.NewImage(cols, vh)
	r.emit = ebiten.NewImage(cols, vh)
	r.occ = ebiten.NewImage(cols, vh)
	r.light = ebiten.NewImage(cols, vh)
	r.half = ebiten.NewImage((cols+1)/2, (vh+1)/2)
	r.halfB = ebiten.NewImage((cols+1)/2, (vh+1)/2)
	r.quart = ebiten.NewImage((cols+3)/4, (vh+3)/4)
	r.quartB = ebiten.NewImage((cols+3)/4, (vh+3)/4)
	n := cols * vh * 4
	r.pa, r.pe, r.po = make([]byte, n), make([]byte, n), make([]byte, n)
}

// textures makes the slow per-level noise: the cave wall behind and the
// grain of the rock.
func (r *Renderer) textures(l *cave.Level) {
	if r.level == l {
		return
	}
	r.level = l
	r.back = make([]float32, cave.W*cave.H)
	r.grain = make([]float32, cave.W*cave.H)
	r.detail = make([]uint8, cave.W*cave.H)
	seed := float64(l.Seed%1000) + float64(l.Depth)*17
	for y := range cave.H {
		for x := range cave.W {
			fx, fy := float64(x), float64(y)
			// The back wall: big dim blocks with cracks.
			b := fbm(fx/22+seed, fy/16)
			crack := math.Abs(fbm(fx/9, fy/9+seed)-0.5) < 0.025
			v := 0.6 + 0.9*b
			if crack {
				v *= 0.55
			}
			r.back[y*cave.W+x] = float32(v)
			// Rock strata: bands that bend.
			s := 0.5 + 0.5*math.Sin(fy*0.22+fbm(fx/40, fy/40+seed)*9)
			r.grain[y*cave.W+x] = float32(0.6*s + 0.4*fbm(fx/5+seed, fy/5))
			switch {
			case noise(fx/1.6+seed, fy/1.5) > 0.9:
				r.detail[y*cave.W+x] = detailPebble
			case math.Abs(fbm(fx/14+seed, fy/11)-0.5) < 0.012:
				r.detail[y*cave.W+x] = detailCrack
			case math.Abs(fbm(fx/31, fy/19+seed)-0.5) < 0.007:
				r.detail[y*cave.W+x] = detailVein
			}
		}
	}
	r.parts = r.parts[:0]
}

// Step moves the camera, particles and effects by one tick.
func (r *Renderer) Step(run *game.Run, in game.Input) {
	r.Time += game.Tick
	r.textures(run.Level)
	d := &run.Drone
	// The camera keeps the drone a little above the middle and looks ahead
	// in the direction of travel.
	rows := float64(r.viewRows() - 1)
	want := d.Y - rows*0.45 + d.VY*18
	want = math.Max(0, math.Min(float64(cave.H)-rows, want))
	if r.fade == 0 {
		r.CamY = want
	}
	wantX := d.X - ViewW/2 + d.VX*14
	wantX = math.Max(0, math.Min(float64(cave.W-ViewW), wantX))
	if r.fade == 0 {
		r.CamX = wantX
	}
	r.camVX += (wantX - r.CamX) * 0.014
	r.camVX *= 0.82
	r.CamX = math.Max(0, math.Min(float64(cave.W-ViewW), r.CamX+r.camVX))
	r.camVY += (want - r.CamY) * 0.012
	r.camVY *= 0.82
	r.CamY += r.camVY
	r.CamY = math.Max(0, math.Min(float64(cave.H)-rows, r.CamY))
	r.fade = math.Min(1, r.fade+0.04)
	r.aimX, r.aimY = in.AimX, in.AimY
	r.particles(run, in)
	for _, n := range run.Notes {
		switch n.What {
		case game.Boom:
			dist := math.Hypot(n.X-d.X, n.Y-d.Y)
			k := n.Strength * math.Max(0, 1-dist/160)
			r.shake = math.Max(r.shake, 9*k)
			r.flash = math.Max(r.flash, 0.5*k)
		case game.Hurt:
			r.shake = math.Max(r.shake, math.Min(4, 1+n.Strength))
		case game.Landed:
			r.shake = math.Max(r.shake, math.Min(3, n.Strength*1.5))
		case game.WispBurst:
			r.shake = math.Max(r.shake, 5)
			r.flash = math.Max(r.flash, 0.15)
		}
	}
	r.shake *= 0.88
	r.flash *= 0.86
	s := r.Scale() / 4
	r.shakeX = (r.rand()*2 - 1) * r.shake * s
	r.shakeY = (r.rand()*2 - 1) * r.shake * s
}

// Cut makes the next frame start dark and jump straight to the drone,
// for a new depth.
func (r *Renderer) Cut() { r.fade = 0; r.camVY = 0; r.camVX = 0 }

// Draw paints the whole scene into screen.
func (r *Renderer) Draw(screen *ebiten.Image, run *game.Run) {
	b := screen.Bounds()
	r.resize(b.Dx(), b.Dy())
	r.textures(run.Level)
	top, left := int(math.Floor(r.CamY)), int(math.Floor(r.CamX))
	r.left = left
	r.paintCells(run.Level.World, top)
	r.addParticles(top)
	r.addWisps(run, top)
	r.albedo.WritePixels(r.pa)
	r.emit.WritePixels(r.pe)
	r.occ.WritePixels(r.po)
	r.lamp(run, top)
	r.bloom()
	r.compose(screen, top)
	r.drawOverlay(screen, run)
}

// margin is how far past the view the depth into the ground is measured,
// so normals at the edges of the screen are right.
const margin = 8

// depthField measures, for every cell around the view, how many cells it
// lies inside the ground (0 for open cells, capped at margin). Two sweeps of
// a chamfer distance.
func (r *Renderer) depthField(w *sim.World, top int) {
	dw, dh := cols+2*margin, r.vh+2*margin
	if len(r.depth) != dw*dh {
		r.depth = make([]uint8, dw*dh)
	}
	d := r.depth
	for y := range dh {
		for x := range dw {
			if w.At(r.left+x-margin, top+y-margin).Solid() {
				d[y*dw+x] = margin
			} else {
				d[y*dw+x] = 0
			}
		}
	}
	for y := 1; y < dh; y++ {
		for x := 1; x < dw; x++ {
			i := y*dw + x
			d[i] = min(d[i], d[i-1]+1, d[i-dw]+1)
		}
	}
	for y := dh - 2; y >= 0; y-- {
		for x := dw - 2; x >= 0; x-- {
			i := y*dw + x
			d[i] = min(d[i], d[i+1]+1, d[i+dw]+1)
		}
	}
}

// paintCells colours every cell in view, and packs each cell's surface
// direction into the spare alpha of the colour and glow images.
func (r *Renderer) paintCells(w *sim.World, top int) {
	t := float32(r.Time)
	r.depthField(w, top)
	dw := cols + 2*margin
	at := func(vx, vy int) float32 { return float32(r.depth[(vy+margin)*dw+vx+margin]) }
	for vy := 0; vy < r.vh; vy++ {
		y := top + vy
		for vx := 0; vx < cols; vx++ {
			x := r.left + vx
			i := (vy*cols + vx) * 4
			c := w.Cell(x, y)
			if c == nil {
				put(r.pa, i, rgb{}, 0.5)
				put(r.pe, i, rgb{}, 0.5)
				put(r.po, i, rgb{1, 1, 1}, 1)
				continue
			}
			open := [4]bool{!w.At(x, y-1).Solid(), !w.At(x, y+1).Solid(), !w.At(x-1, y).Solid(), !w.At(x+1, y).Solid()}
			k := y*cave.W + x
			back := r.back[k]
			if !c.Mat.Solid() {
				// Contact shadow where open space meets the ground.
				n := 0
				for _, o := range open {
					if !o {
						n++
					}
				}
				back *= 1 - 0.13*float32(n)
			}
			l := cellLook(c, x, y, open, back, r.grain[k], r.detail[k], t)
			nx, ny := float32(0), float32(0)
			if c.Mat.Solid() {
				// The ground's surface points away from its depth.
				dep := at(vx, vy)
				gx := at(vx+1, vy) - at(vx-1, vy)
				gy := at(vx, vy+1) - at(vx, vy-1)
				if g := float32(math.Hypot(float64(gx), float64(gy))); g > 0 && dep < 5 {
					f := (1 - (dep-1)/4) / g
					nx, ny = -gx*f, -gy*f
				}
				// Deep inside, the ground is darker: it has volume.
				l.albedo = l.albedo.mul(0.5 + 0.5*float32(math.Exp(-float64(dep-1)/2.5)))
			}
			put(r.pa, i, l.albedo, nx*0.5+0.5)
			put(r.pe, i, l.emit.mul(0.5), ny*0.5+0.5)
			put(r.po, i, rgb{l.occ, l.occ, l.occ}, l.occ)
		}
	}
}

func put(p []byte, i int, c rgb, a float32) {
	p[i] = byte(min(1, max(0, c.r)) * 255)
	p[i+1] = byte(min(1, max(0, c.g)) * 255)
	p[i+2] = byte(min(1, max(0, c.b)) * 255)
	p[i+3] = byte(min(1, max(0, a)) * 255)
}

// lamp lights the view from the drone.
func (r *Renderer) lamp(run *game.Run, top int) {
	d := &run.Drone
	ax, ay := r.aimX-d.X, r.aimY-d.Y
	if l := math.Hypot(ax, ay); l > 0.01 {
		ax, ay = ax/l, ay/l
	} else {
		ax, ay = 0, 1
	}
	rng := 70 * run.Up.LampRange()
	power := float32(1.8)
	if run.State == game.Dead || run.State == game.Scenery {
		power = 0 // the lamp went with the drone
	}
	op := &ebiten.DrawRectShaderOptions{}
	op.Images[0] = r.occ
	op.Uniforms = map[string]any{
		"Lamp":  []float32{float32(d.X - float64(r.left)), float32(d.Y - float64(top))},
		"Aim":   []float32{float32(ax), float32(ay)},
		"Cone":  float32(math.Cos(0.62)),
		"Range": float32(rng),
		"Power": power,
	}
	r.light.DrawRectShader(cols, r.vh, shaders.light, op)
	r.lampX, r.lampY = float32(d.X-float64(r.left)), float32(d.Y-float64(top))
}

// bloom blurs the glow at half and quarter size and adds the two.
func (r *Renderer) bloom() {
	down := func(dst, src *ebiten.Image) {
		dst.Clear()
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		sx := float64(dst.Bounds().Dx()) / float64(src.Bounds().Dx())
		sy := float64(dst.Bounds().Dy()) / float64(src.Bounds().Dy())
		op.GeoM.Scale(sx, sy)
		dst.DrawImage(src, op)
	}
	blur := func(img, tmp *ebiten.Image, step float32) {
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		op := &ebiten.DrawRectShaderOptions{}
		op.Images[0] = img
		op.Uniforms = map[string]any{"Dir": []float32{step, 0}}
		tmp.Clear()
		tmp.DrawRectShader(w, h, shaders.blur, op)
		op.Images[0] = tmp
		op.Uniforms = map[string]any{"Dir": []float32{0, step}}
		img.Clear()
		img.DrawRectShader(w, h, shaders.blur, op)
	}
	down(r.half, r.emit)
	blur(r.half, r.halfB, 1.2)
	blur(r.half, r.halfB, 2.2)
	down(r.quart, r.half)
	blur(r.quart, r.quartB, 1.5)
	blur(r.quart, r.quartB, 3)
	// half += quarter, scaled up.
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
	op.GeoM.Scale(2, 2)
	op.ColorScale.Scale(1.4, 1.4, 1.4, 1)
	r.half.DrawImage(r.quart, op)
}

// compose draws the lit scene over the whole screen.
func (r *Renderer) compose(screen *ebiten.Image, top int) {
	s := float32(r.Scale())
	frac := float32(r.CamY - float64(top))
	fx := float32(r.CamX - float64(r.left))
	w, h := float32(r.screenW), float32(r.screenH)
	sx, sy := float32(r.shakeX), float32(r.shakeY)
	// Screen corners, and the cell positions they show.
	v := []ebiten.Vertex{
		{DstX: sx, DstY: sy, SrcX: fx, SrcY: frac},
		{DstX: w + sx, DstY: sy, SrcX: fx + w/s, SrcY: frac},
		{DstX: sx, DstY: h + sy, SrcX: fx, SrcY: frac + h/s},
		{DstX: w + sx, DstY: h + sy, SrcX: fx + w/s, SrcY: frac + h/s},
	}
	for i := range v {
		v[i].ColorR, v[i].ColorG, v[i].ColorB, v[i].ColorA = 1, 1, 1, 1
	}
	op := &ebiten.DrawTrianglesShaderOptions{}
	op.Images = [4]*ebiten.Image{r.albedo, r.light, r.emit, r.half}
	op.Uniforms = map[string]any{
		"Time":     float32(r.Time),
		"Exposure": float32(1.35 * r.fade),
		"Flash":    float32(r.flash),
		"Shimmer":  float32(0.35),
		"Vignette": float32(0.55),
		"Ambient":  []float32{0.19, 0.21, 0.29},
		"Lamp":     []float32{r.lampX, r.lampY},
	}
	screen.Fill(cBlack)
	screen.DrawTrianglesShader(v, []uint16{0, 1, 2, 1, 3, 2}, shaders.final, op)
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

// Debug returns the inner images, for tools that look at each stage.
func (r *Renderer) Debug() map[string]*ebiten.Image {
	return map[string]*ebiten.Image{"albedo": r.albedo, "light": r.light, "emit": r.emit, "occ": r.occ, "glow": r.half}
}
