// Package ui is the window: input, screens, and the game around the cave.
package ui

import (
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/render"
	"github.com/vanvonvan/cinder/internal/sound"
	"github.com/vanvonvan/cinder/internal/store"
)

// App is the whole program as Ebitengine sees it.
type App struct {
	f         *flow
	ears      ears
	r         *render.Renderer
	scale     float64
	lastLevel any
	lastMX    int
	lastMY    int
	full      bool
	typed     []rune
}

// NewApp opens the game. st holds the settings and best runs; p plays the
// sound, or is nil for silence. startErr, if any, is shown on the title.
func NewApp(st *store.Store, p Player, startErr error) *App {
	ebiten.SetWindowTitle("Cinder")
	w, h := 1440, 900
	if st.Width > 0 && st.Height > 0 {
		w, h = st.Width, st.Height
	}
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowSizeLimits(800, 500, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	if p == nil {
		p = silent{}
	}
	f := newFlow(st, time.Now, func() uint64 { return rand.Uint64N(2176782336) }) // six seed letters
	if startErr != nil {
		f.saveErr = startErr.Error()
	}
	a := &App{f: f, r: render.New(), ears: ears{p: p}}
	a.full = st.Fullscreen
	ebiten.SetFullscreen(a.full)
	return a
}

func pressed(keys ...ebiten.Key) bool {
	for _, k := range keys {
		if ebiten.IsKeyPressed(k) {
			return true
		}
	}
	return false
}

func justPressed(keys ...ebiten.Key) bool {
	for _, k := range keys {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

// cursor is where the mouse is, in screen pixels. Tests replace it.
var cursor = ebiten.CursorPositionF

// keys reads this tick's input.
func (a *App) keys() Keys {
	// With LayoutF giving every device pixel, the cursor is already in those
	// pixels: it must not be scaled again.
	sx, sy := cursor()
	mx, my := int(sx), int(sy)
	wx, wy := a.r.ToWorld(sx, sy)
	typing := a.f.screen == scSeed
	k := Keys{
		Up:      justPressed(ebiten.KeyArrowUp) || !typing && justPressed(ebiten.KeyW),
		Down:    justPressed(ebiten.KeyArrowDown) || !typing && justPressed(ebiten.KeyS),
		Left:    justPressed(ebiten.KeyArrowLeft) || !typing && justPressed(ebiten.KeyA),
		Right:   justPressed(ebiten.KeyArrowRight) || !typing && justPressed(ebiten.KeyD),
		Confirm: justPressed(ebiten.KeyEnter, ebiten.KeyNumpadEnter) || !typing && justPressed(ebiten.KeySpace),
		Back:    justPressed(ebiten.KeyEscape) || !typing && justPressed(ebiten.KeyP) && !a.f.binds.uses("P"),
		Mute:    !typing && justPressed(ebiten.KeyM) && !a.f.binds.uses("M"),
		Pressed: justPressedNames(),
		Full: justPressed(ebiten.KeyF11) ||
			pressed(ebiten.KeyAlt) && justPressed(ebiten.KeyEnter) ||
			pressed(ebiten.KeyMeta) && pressed(ebiten.KeyControl) && justPressed(ebiten.KeyF),
		Erase:   inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || repeat(ebiten.KeyBackspace),
		MX:      sx,
		MY:      sy,
		Moved:   mx != a.lastMX || my != a.lastMY,
		Click:   inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Focused: ebiten.IsFocused(),
	}
	if k.Full {
		k.Confirm = false
	}
	for i, key := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9} {
		if justPressed(key) {
			k.Number = i + 1
		}
	}
	a.typed = ebiten.AppendInputChars(a.typed[:0])
	k.Typed = a.typed
	if a.f.screen == scHelp {
		// Any key moves on from the controls.
		k.Confirm = k.Confirm || len(inpututil.AppendJustPressedKeys(nil)) > 0
		k.Click = k.Click || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	}
	a.lastMX, a.lastMY = mx, my
	b := a.f.binds
	cmd := pressed(ebiten.KeyMeta) // ⌘Q quits; it mustn't also throw
	k.Play = game.Input{
		Up:    b.held(actUp),
		Down:  b.held(actDown),
		Left:  b.held(actLeft),
		Right: b.held(actRight),
		AimX:  wx, AimY: wy,
		Drill: b.held(actDrill),
		Throw: b.hit(actThrow) && !cmd,
		Frost: b.held(actFrost),
	}
	return k
}

// repeat is true now and then while a key is held, like typing.
func repeat(key ebiten.Key) bool {
	d := inpututil.KeyPressDuration(key)
	return d > 30 && d%4 == 0
}

// Update reads the keys and mouse and plays one tick.
func (a *App) Update() error {
	if ebiten.IsWindowBeingClosed() || pressed(ebiten.KeyMeta) && justPressed(ebiten.KeyQ) {
		a.close()
		return ebiten.Termination
	}
	// The green window button changes full screen too: follow it.
	if full := ebiten.IsFullscreen(); full != a.full {
		a.full = full
		a.f.fullWant = full
		a.f.st.Fullscreen = full
		a.f.save()
	}
	return a.advance(a.keys())
}

// advance plays one tick with the given input.
func (a *App) advance(k Keys) error {
	f := a.f
	f.update(k)
	if f.quit {
		a.close()
		return ebiten.Termination
	}
	if f.fullWant != a.full {
		a.full = f.fullWant
		ebiten.SetFullscreen(a.full)
	}
	a.ears.p.SetMaster(f.volume())
	run := f.scene()
	if run.Level != a.lastLevel {
		a.lastLevel = run.Level
		a.r.Cut()
	}
	in := k.Play
	if f.screen != scPlay || run.State != game.Playing {
		in = game.Input{AimX: run.Drone.X, AimY: run.Drone.Y + 10}
	}
	if f.screen != scPause {
		a.r.Step(run, in)
		a.ears.hear(run, in, a.r)
	} else {
		a.ears.p.SetBeds(sound.Beds{})
	}
	return nil
}

// close remembers the window size before the program ends.
func (a *App) close() {
	if !a.full {
		a.f.st.Width, a.f.st.Height = ebiten.WindowSize()
	}
	a.f.save()
}

// Draw paints the cave and the screen on top of it.
func (a *App) Draw(screen *ebiten.Image) {
	b := screen.Bounds()
	a.f.w, a.f.h = float64(b.Dx()), float64(b.Dy())
	a.r.Draw(screen, a.f.scene())
	a.drawScreens(screen)
}

// LayoutF asks for every pixel the display has.
func (a *App) LayoutF(w, h float64) (float64, float64) {
	a.scale = ebiten.Monitor().DeviceScaleFactor()
	return w * a.scale, h * a.scale
}

// Layout is not used: LayoutF is.
func (a *App) Layout(int, int) (int, int) { panic("LayoutF is used instead") }
