// Command cavemap paints generated levels as flat-coloured PNGs, side by side,
// to judge the generator by eye.
//
//	go run ./tools/cavemap -seed 1 -out build/caves.png 1 4 7 10
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/vanvonvan/cinder/internal/cave"
	"github.com/vanvonvan/cinder/internal/sim"
)

var colours = map[sim.Mat]color.RGBA{
	sim.Empty: {12, 12, 18, 255}, sim.Rock: {70, 74, 88, 255}, sim.Dirt: {98, 72, 52, 255},
	sim.Sand: {196, 168, 112, 255}, sim.Water: {40, 110, 200, 255}, sim.Oil: {60, 40, 70, 255},
	sim.Lava: {255, 110, 20, 255}, sim.Stone: {30, 24, 40, 255}, sim.Ice: {170, 230, 240, 255},
	sim.Steam: {200, 200, 210, 255}, sim.Gas: {110, 170, 80, 255}, sim.Fire: {255, 200, 60, 255},
	sim.Smoke: {60, 60, 60, 255}, sim.Wood: {120, 80, 40, 255}, sim.Ember: {255, 210, 80, 255},
	sim.Ash: {120, 120, 120, 255},
}

func main() {
	seed := flag.Uint64("seed", 1, "run seed")
	out := flag.String("out", "build/caves.png", "where to write the picture")
	flag.Parse()
	depths := []int{1, 4, 7, 10}
	if flag.NArg() > 0 {
		depths = depths[:0]
		for _, a := range flag.Args() {
			d, _ := strconv.Atoi(a)
			depths = append(depths, d)
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, len(depths)*(cave.W+8), cave.H))
	for i, d := range depths {
		t := time.Now()
		l := cave.Generate(d, *seed)
		fmt.Printf("depth %d: %v, route %d, embers %d\n", d, time.Since(t).Round(time.Millisecond), cave.Route(l), l.Embers)
		for y := range cave.H {
			for x := range cave.W {
				img.Set(i*(cave.W+8)+x, y, colours[l.World.At(x, y)])
			}
		}
	}
	os.MkdirAll("build", 0o755)
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, img)
}
