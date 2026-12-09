package ui

import (
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/store"
)

// Stages are the screens the screenshot tool can set up.
var Stages = []string{"title", "help", "play", "pause", "shop", "over", "best", "seed", "controls"}

// Stage sets up a screen by playing a short script with no saving, and
// draws it into dst. It is for screenshots.
func Stage(name string, dst *ebiten.Image) error {
	st := store.Fresh("")
	st.SeenHelp = name != "help"
	a := NewApp(st, nil, nil)
	f := a.f
	f.now = func() time.Time { return time.Date(2026, 12, 9, 20, 0, 0, 0, time.UTC) }
	b := dst.Bounds()
	f.w, f.h = float64(b.Dx()), float64(b.Dy())
	on := Keys{Focused: true}
	run := func(n int, k Keys) {
		k.Focused = true
		for range n {
			a.advance(k)
		}
	}
	hover := func(n int) {
		for i := range n {
			k := on
			k.Play.Up = i%7 < 3
			k.Play.AimX, k.Play.AimY = f.run.Drone.X+30, f.run.Drone.Y+12
			a.advance(k)
		}
	}
	best := []store.Result{
		{Score: 7184, Depth: 7, Embers: 184, Seconds: 1312, Date: "2026-12-08", Cause: "Burned by a wisp"},
		{Score: 6150, Depth: 6, Embers: 150, Seconds: 1104, Daily: true, Date: "2026-12-09"},
		{Score: 5097, Depth: 5, Embers: 97, Seconds: 870, Date: "2026-12-07"},
		{Score: 4122, Depth: 4, Embers: 122, Seconds: 901, Date: "2026-12-09"},
		{Score: 3061, Depth: 3, Embers: 61, Seconds: 455, Date: "2026-12-06"},
		{Score: 2040, Depth: 2, Embers: 40, Seconds: 302, Date: "2026-12-06"},
	}
	switch name {
	case "title":
		for _, r := range best {
			st.Add(r)
		}
		run(150, on)
	case "help":
		f.start(0x4F2A9C, false)
		run(20, on)
	case "play", "pause", "shop":
		f.start(0x51C9, false)
		f.banner = 1000
		hover(200)
		f.run.Embers, f.run.Found = 37, 52
		f.run.Drone.Hull = f.run.Drone.MaxHull * 0.7
		f.run.Drone.Charges = 2
		f.run.Drone.Frost = 90
		if name == "pause" {
			run(1, Keys{Back: true})
		}
		if name == "shop" {
			f.run.Embers = 118
			f.run.Up.Lamp = 1
			f.run.Up.Drill = 2
			f.run.State = game.Cleared
			run(clearWait+30, on)
		}
	case "over":
		f.start(0x7A11, false)
		f.run.Up.Hull = 1
		for range 3 {
			f.run.State = game.Cleared
			f.run.Descend()
		}
		f.run.Found = 131
		f.run.Total = 60 * 754
		hover(60)
		f.run.Drone.Hull = 0.01
		f.run.Drone.Heat = 900
		run(overWait+40, on)
	case "best":
		for _, r := range best {
			st.Add(r)
		}
		f.go_(scBest)
		run(60, on)
	case "controls":
		f.binds.set(actThrow, 1, "F")
		f.back = scTitle
		f.go_(scControls)
		f.sel = int(actFrost)*2 + 1
		run(30, on)
		f.capture = int(actFrost)*2 + 1
	case "seed":
		f.go_(scSeed)
		run(40, Keys{})
		run(1, Keys{Typed: []rune("4F2A9C")})
		run(10, on)
	default:
		return fmt.Errorf("no stage %q; stages are %v", name, Stages)
	}
	a.Draw(dst)
	return nil
}
