// Package ui is the window: input, screens, and the game around the cave.
package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/render"
)

// App is the whole program as Ebitengine sees it.
type App struct {
	run   *game.Run
	r     *render.Renderer
	seed  uint64
	scale float64
}

// NewApp starts a run from seed.
func NewApp(seed uint64) *App {
	ebiten.SetWindowTitle("Cinder")
	ebiten.SetWindowSize(1440, 900)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	a := &App{seed: seed, r: render.New()}
	a.run = game.NewRun(seed)
	a.r.Cut()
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

// Update reads the keys and mouse and plays one tick.
func (a *App) Update() error {
	mx, my := ebiten.CursorPosition()
	wx, wy := a.r.ToWorld(float64(mx)*a.scale, float64(my)*a.scale)
	in := game.Input{
		Up:    pressed(ebiten.KeyW, ebiten.KeyArrowUp),
		Down:  pressed(ebiten.KeyS, ebiten.KeyArrowDown),
		Left:  pressed(ebiten.KeyA, ebiten.KeyArrowLeft),
		Right: pressed(ebiten.KeyD, ebiten.KeyArrowRight),
		AimX:  wx, AimY: wy,
		Drill: ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		Throw: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || justPressed(ebiten.KeyQ),
		Frost: pressed(ebiten.KeyE, ebiten.KeyShiftLeft, ebiten.KeyShiftRight),
	}
	switch a.run.State {
	case game.Cleared:
		if justPressed(ebiten.KeyEnter, ebiten.KeySpace) {
			a.run.Descend()
			a.r.Cut()
		}
	case game.Dead, game.Won:
		if justPressed(ebiten.KeyEnter, ebiten.KeySpace) {
			a.seed++
			a.run = game.NewRun(a.seed)
			a.r.Cut()
		}
	}
	a.run.Step(in)
	a.r.Step(a.run, in)
	return nil
}

// Draw paints the cave.
func (a *App) Draw(screen *ebiten.Image) {
	a.r.Draw(screen, a.run)
}

// LayoutF asks for every pixel the display has.
func (a *App) LayoutF(w, h float64) (float64, float64) {
	a.scale = ebiten.Monitor().DeviceScaleFactor()
	return w * a.scale, h * a.scale
}

// Layout is not used: LayoutF is.
func (a *App) Layout(int, int) (int, int) { panic("LayoutF is used instead") }
