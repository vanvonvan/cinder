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
	app := ui.NewApp(seed, p)
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
