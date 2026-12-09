// Command shot runs the real game without a visible window, plays scripted
// scenes and saves pictures of them.
//
//	go run ./tools/shot -out build/shots            every scene
//	go run ./tools/shot -out build/shots lava blast just these
//	go run ./tools/shot -perf lava                  time a frame at Retina size
//	go run ./tools/shot title shop over             the game's screens
//	go run ./tools/shot -out assets icon banner     the icon and banner
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/render"
	"github.com/vanvonvan/cinder/internal/sim"
	"github.com/vanvonvan/cinder/internal/ui"
)

type host struct {
	out   string
	w, h  int
	perf  bool
	debug bool
	only  []string
	done  bool
	err   error
}

// scene is a run, its renderer and the player's input.
type scene struct {
	run *game.Run
	r   *render.Renderer
	in  game.Input
}

func (s *scene) wait(n int) {
	for range n {
		s.run.Step(s.in)
		s.r.Step(s.run, s.in)
		s.in.Throw = false
	}
}

// hover keeps the drone at its height for n ticks.
func (s *scene) hover(n int) {
	y := s.run.Drone.Y
	for range n {
		s.in.Up = s.run.Drone.Y > y || s.run.Drone.VY > 0.2
		s.wait(1)
	}
	s.in.Up = false
}

// aim points the lamp at a spot dx, dy cells from the drone.
func (s *scene) aim(dx, dy float64) {
	s.in.AimX, s.in.AimY = s.run.Drone.X+dx, s.run.Drone.Y+dy
}

// place puts the drone in open air above the first cell of m found below
// row from, and returns false if there is none.
func (s *scene) place(m sim.Mat, from int) bool {
	w := s.run.Level.World
	for y := from; y < cave.H-20; y++ {
		for x := 10; x < cave.W-10; x++ {
			if w.At(x, y) != m {
				continue
			}
			// Find open air 10 to 30 cells above.
			for up := 12; up < 40; up++ {
				ok := true
				for dy := -3; dy <= 3 && ok; dy++ {
					for dx := -3; dx <= 3; dx++ {
						if w.At(x+dx, y-up+dy).Solid() || w.At(x+dx, y-up+dy).P().Kind == sim.Liquid {
							ok = false
							break
						}
					}
				}
				if ok {
					s.run.Drone.X, s.run.Drone.Y = float64(x)+0.5, float64(y-up)+0.5
					s.r.Cut()
					return true
				}
			}
		}
	}
	return false
}

func newScene(seed uint64, depth int) *scene {
	run := game.NewRun(seed)
	if depth > 1 {
		run.State = game.Cleared
		for run.Depth < depth {
			run.State = game.Cleared
			run.Descend()
		}
	}
	s := &scene{run: run, r: render.New()}
	s.aim(10, 20)
	return s
}

var scenes = []string{"start", "drill", "lava", "blast", "water", "deep", "wisps"}

func (h *host) play(name string) *scene {
	switch name {
	case "start":
		s := newScene(3, 1)
		s.wait(60)
		s.in.Up = true
		s.wait(14)
		s.in.Up = false
		s.aim(-30, 14)
		s.wait(10)
		return s
	case "drill":
		s := newScene(3, 1)
		s.in.Down = true
		s.wait(150)
		s.in.Down = false
		s.aim(4, 30)
		s.in.Drill = true
		s.wait(60)
		return s
	case "lava":
		s := newScene(5, 7)
		if !s.place(sim.Lava, 100) {
			log.Print("no lava found")
		}
		s.aim(-14, 22)
		s.hover(48)
		return s
	case "blast":
		s := newScene(4, 3)
		s.wait(60)
		s.aim(30, 30)
		s.in.Throw = true
		s.wait(game.ChargeFuse + 3)
		return s
	case "water":
		s := newScene(2, 2)
		if !s.place(sim.Water, 100) {
			log.Print("no water found")
		}
		s.aim(10, 25)
		s.hover(50)
		return s
	case "wisps":
		s := newScene(6, 6)
		// Bring the wisps close, as if they had found the drone.
		for i := range s.run.Wisps {
			if i < 3 {
				s.run.Wisps[i].X = s.run.Drone.X + 18 + float64(i)*9
				s.run.Wisps[i].Y = s.run.Drone.Y + 4 - float64(i)*5
				s.run.Wisps[i].Hunting = true
			}
		}
		s.aim(25, 2)
		s.hover(12)
		return s
	case "deep":
		s := newScene(9, 10)
		if !s.place(sim.Lava, 300) {
			log.Print("no lava found")
		}
		s.aim(20, 10)
		s.in.Drill = true
		s.wait(40)
		return s
	}
	return nil
}

func (h *host) Update() error {
	if h.done {
		return ebiten.Termination
	}
	h.done = true
	names := scenes
	if len(h.only) > 0 {
		names = h.only
	}
	for _, name := range names {
		if art, ok := map[string][3]int{"icon": {1024, 1024}, "banner": {2400, 720}, "social-preview": {1280, 640}}[name]; ok {
			img := ebiten.NewImage(art[0], art[1])
			if name == "icon" {
				ui.PaintIcon(img)
			} else {
				ui.PaintBanner(img)
			}
			if err := save(img, filepath.Join(h.out, name+".png")); err != nil {
				h.err = err
				return ebiten.Termination
			}
			continue
		}
		if slices.Contains(ui.Stages, name) {
			img := ebiten.NewImage(h.w, h.h)
			if err := ui.Stage(name, img); err != nil {
				h.err = err
				return ebiten.Termination
			}
			if err := save(img, filepath.Join(h.out, "ui-"+name+".png")); err != nil {
				h.err = err
				return ebiten.Termination
			}
			continue
		}
		if !slices.Contains(scenes, name) {
			h.err = fmt.Errorf("no scene %q; scenes are %v", name, scenes)
			return ebiten.Termination
		}
		s := h.play(name)
		img := ebiten.NewImage(h.w, h.h)
		if h.perf {
			h.time(name, s, img)
			continue
		}
		s.r.Draw(img, s.run)
		if h.debug {
			for k, im := range s.r.Debug() {
				save(im, filepath.Join(h.out, name+"-"+k+".png"))
			}
		}
		if err := save(img, filepath.Join(h.out, name+".png")); err != nil {
			h.err = err
			return ebiten.Termination
		}
	}
	return ebiten.Termination
}

func (h *host) time(name string, s *scene, img *ebiten.Image) {
	px := make([]byte, 4)
	sync := func() { img.SubImage(image.Rect(0, 0, 1, 1)).(*ebiten.Image).ReadPixels(px) }
	s.r.Draw(img, s.run)
	sync()
	const n = 30
	start := time.Now()
	for range n {
		s.r.Draw(img, s.run)
	}
	sync()
	draw := time.Since(start) / n
	start = time.Now()
	for range n {
		s.run.Step(s.in)
		s.r.Step(s.run, s.in)
	}
	step := time.Since(start) / n
	log.Printf("%s at %dx%d: draw %.2f ms, game step %.2f ms", name, h.w, h.h, ms(draw), ms(step))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func save(img *ebiten.Image, path string) error {
	b := img.Bounds()
	pix := image.NewRGBA(b)
	img.ReadPixels(pix.Pix)
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, pix)
}

func (h *host) Draw(*ebiten.Image)          {}
func (h *host) Layout(w, h2 int) (int, int) { return w, h2 }

func main() {
	h := &host{}
	flag.StringVar(&h.out, "out", "build/shots", "folder for the pictures")
	flag.IntVar(&h.w, "w", 1600, "width in pixels")
	flag.IntVar(&h.h, "h", 1000, "height in pixels")
	flag.BoolVar(&h.perf, "perf", false, "time drawing instead of saving pictures")
	flag.BoolVar(&h.debug, "debug", false, "also save each stage of drawing")
	flag.Parse()
	h.only = flag.Args()
	ebiten.SetWindowVisible(false)
	if err := ebiten.RunGame(h); err != nil {
		log.Fatal(err)
	}
	if h.err != nil {
		log.Fatal(h.err)
	}
}

var _ = math.Pi
