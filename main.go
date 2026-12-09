// Cinder is a falling-sand descent game: fly a mining drone down through a
// cave where every grain is alive.
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/cinder/internal/sound"
	"github.com/vanvonvan/cinder/internal/speaker"
	"github.com/vanvonvan/cinder/internal/store"
	"github.com/vanvonvan/cinder/internal/ui"
)

// Version is set by the build.
var Version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("Cinder", Version)
		return
	}
	seed := uint64(time.Now().UnixNano())
	engine := sound.New(seed)
	var p ui.Player = engine
	if err := speaker.Start(engine, sound.Rate, "Cinder"); err != nil {
		p = nil // no sound device: play silently
	}
	ui.Version = Version
	var st *store.Store
	var openErr error
	if path, err := store.Path(); err == nil {
		st, openErr = store.Open(path)
	} else {
		st, openErr = store.Fresh(""), fmt.Errorf("There is no folder to save runs in, so nothing will be saved.")
	}
	app := ui.NewApp(st, p, openErr)
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
