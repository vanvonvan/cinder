// Cinder is a falling-sand descent game: fly a mining drone down through a
// cave where every grain is alive.
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/cinder/internal/ui"
)

// Version is set by the build.
var Version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("Cinder", Version)
		return
	}
	app := ui.NewApp(uint64(time.Now().UnixNano()))
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
