<p align="center">
  <img src="assets/banner.png" alt="Cinder" width="100%">
</p>

<p align="center">
  <b>Fly a mining drone down through a cave where every grain is alive.</b><br>
  Sand falls, water flows, oil burns, gas explodes, and lava turns water to steam and itself to glass.
  Drill, blast and freeze your way down ten depths to the heart of the mountain.
</p>

<p align="center">
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-ffb248">
  <img alt="Ebitengine 2.10" src="https://img.shields.io/badge/Ebitengine-2.10-a9bce0">
  <img alt="macOS and Linux" src="https://img.shields.io/badge/macOS%20%7C%20Linux-ready%20to%20run-d8f27a">
  <img alt="No art or audio files" src="https://img.shields.io/badge/Art%20%26%20audio%20files-none-e8eeff">
  <img alt="License GPL-2.0-or-later" src="https://img.shields.io/badge/License-GPL--2.0--or--later-blue">
</p>

---

## The cave

<p align="center">
  <img src="assets/lava.png" alt="The drone hovers between two pools of lava that light the rock around them orange" width="100%">
</p>

<p align="center">
  <img src="assets/blast.png" alt="A charge goes off beside the drone, throwing sparks and lighting the cave" width="49%">
  <img src="assets/wisps.png" alt="Three fire wisps hunt the drone through a dark cave, lighting the rock they pass" width="49%">
  <img src="assets/ui-title.png" alt="The title: the name over a slowly drifting cave with a lava lake" width="49%">
  <img src="assets/ui-shop.png" alt="The workshop between depths: six parts to improve, hull repair, and the way down" width="49%">
</p>

<p align="center">
  <sub>Taken by <code>tools/shot</code>, which runs the real game without a window.</sub>
</p>

## Features

- 🔥 **A living cave.** Every cell is one of seventeen materials, simulated sixty times a second.
  Sand and ash pile up, water and oil find their level, heat spreads through rock, wood and moss
  catch fire, gas pockets explode, and lava meets water in a burst of steam and cools to obsidian.
- ⛏️ **Three tools, many answers.** Drill soft ground. Throw charges that break rock and set gas
  alight. Spray frost that freezes water into bridges, turns lava to glass and puts out fire. Most
  dangers have more than one way past.
- 🕳️ **Ten depths, never the same.** Each cave is grown from a seed and gets hotter, tighter and
  stranger the deeper you go. A path finder checks that every one can be got through.
- 👁️ **Fire wisps** from depth 3. They wander near lava, spot you if they can see you, steer round
  rock to reach you, and burst into flame. Water, frost and blasts put them out.
- 🛠️ **A workshop between depths.** Spend the embers you drill on hull, heat shield, drill, charge
  rack, frost tank and lamp, or on repairs. What you buy decides how you play the next depth.
- 📅 **A daily descent** that is the same for everyone each day, seed codes to share a run, and your
  ten best runs kept.
- 💡 **Lit by what burns.** Lava, fire, moss and embers light the cave, and the drone's lamp casts
  real shadows. Bloom, heat shimmer, sparks, steam and smoke.
- 🔊 **Sound made live** for everything: thrusters, the drill's whine, lava's rumble and bubbles,
  crackling fire, booms that roll, and a chime that climbs as you drill embers in a row.
- 🖥️ **Sharp at any size**, from a small window to full screen on a Retina display.

## Download

Get the file for your computer from the [latest release](https://github.com/vanvonvan/cinder/releases/latest).
There is nothing else to install.

| Computer | File |
|---|---|
| Mac, Apple Silicon or Intel, macOS 13 or newer | `Cinder-…-macos.zip` |
| Linux, most PCs | `Cinder-…-linux-x86_64.tar.gz` |
| Linux on ARM | `Cinder-…-linux-arm64.tar.gz` |

**On a Mac**

1. Double-click the zip, and drag **Cinder** to your Applications folder.
2. Open it. The first time, macOS says it can't check the app, because it isn't registered with Apple.
   Click **Done**.
3. Open **System Settings → Privacy & Security**, scroll down, and click **Open Anyway** next to Cinder.
   You only do this once.

**On Linux**

```sh
tar xzf Cinder-*-linux-*.tar.gz
cd Cinder-*-linux-*/
./cinder
```

Cinder needs a desktop with OpenGL, which nearly all have. Without working sound it plays silently.

<sub>Tested on an Apple Silicon Mac, with the Intel version run through Rosetta, and on Debian 13 in a virtual machine: the ARM version with sound, and the x86-64 version under emulation.</sub>

## Build it yourself

You need [Go](https://go.dev/dl) 1.27 or newer and `make`. On a Mac, `brew install go` and
`xcode-select --install` provide them.

```sh
git clone https://github.com/vanvonvan/cinder.git
cd cinder

make run                              # play without installing
make install                          # put Cinder.app in /Applications (macOS)
make install APPDIR=~/Applications    # or somewhere else
```

To update, run `git pull` and `make install` again. Your settings and best runs are kept.

## How to play

Each depth ends in a shaft at the bottom. When it is out of sight, a gold arrow at the edge of the
screen points to it. Lava, fire, steam and hot air wear down the hull, and so do your own blasts. Rock
is too hard to drill: blast it, or find a way round. Gold embers in the walls pay for the workshop.

| Key or mouse | |
|---|---|
| W A S D or arrows | Fly. Up is the main thruster |
| Mouse | Aim the lamp and the tools |
| Left button | Drill dirt, sand, ice, wood, moss and embers |
| Right button or Q | Throw a charge |
| E or Shift | Spray frost |
| Esc or P | Pause, with sound and full screen settings |
| M | Mute |
| F11, or Ctrl ⌘ F | Full screen |
| 1 to 6 | Buy a part, in the workshop |

Every action can be given other keys or mouse buttons, two each, under **Controls** on the title or in
the pause menu. Your choices are saved, and the help and the screen show your keys.

Your score is a thousand for each depth reached, plus every ember found.

## Uninstall

On a Mac, drag Cinder from Applications to the Trash, or run `make uninstall`. On Linux, delete the folder.

Your settings and best runs stay in `~/Library/Application Support/Cinder` on a Mac and
`~/.config/Cinder` on Linux. Delete that folder to forget them.

## How it works

**The simulation** (`internal/sim`) is a grid of cells, 320 wide and 900 deep for each depth. Each step
walks the rows near the drone from the bottom up, in alternating directions so nothing drifts sideways,
and moves each cell at most once. Powders fall and slide, liquids spread by density, and gases rise.
Every cell has a temperature. Heat flows between neighbours as fast as each material conducts it, and
crossing a threshold melts, freezes, boils or ignites it. Reactions run before movement, so fire stays
on its fuel. A busy step takes about 2 ms.

**The caves** (`internal/cave`) are grown from warped noise: ridges become galleries and peaks become
chambers. Pools fill real basins found by flood fill. Then the cave settles for a moment, so sand and
water lie where they would. A breadth-first search the size of the drone checks there is a way to the
shaft. If settling blocked it, a tunnel is cut.

**The picture** (`internal/render`) is made in four shader passes. The cells are painted into colour,
light and solidity images with a little noise per grain. Edge normals come from a distance field, so
the rock has relief. The lamp marches rays through the solidity image for soft shadows. What glows is
blurred at two sizes for bloom. A last pass at screen resolution blends it all, adds heat shimmer, tone
maps it and adds grain. The drone, wisps and tools are drawn on top at full sharpness. A frame at
3200×2000 takes about 4 ms.

**The sound** (`internal/sound`) is a small synthesiser. Steady sounds follow what the drone is doing
and what is near it. Single sounds are voices made from noise, filters, resonators and oscillators,
panned to where they happen and quieter with distance. A limiter keeps it from clipping. It reaches the
speakers through oto, so a computer without sound just plays silently.

Cinder doesn't use the network. Its settings and best runs are one JSON file, and a damaged one is set
aside, not deleted.

## Development

```sh
make test         # simulation, caves, rules, sound, saving and every screen, driven through its input
make e2e          # start the finished game, play it with real keys, look at it and listen to it
make check        # formatting, vet, and the tests with the race detector
make dist         # make the downloads for a release (on macOS)
make screenshot   # take the README's pictures again
make art          # paint the icon, banner and social preview
```

`go run ./tools/shot -perf lava` times a frame. `go run ./tools/cavemap` paints whole levels as flat
maps. The tests use temporary folders and never touch your runs. Set `CINDER_DATA` to a folder to make
the game keep its file there.

## Project layout

```
main.go              starts the game
internal/sim         the falling-sand world: materials, movement, heat and reactions
internal/cave        the cave generator and its path finder
internal/game        the drone, tools, wisps, damage, the workshop and the run
internal/render      textures, light, bloom, the final shader, particles and the drone
internal/sound       the synthesiser
internal/speaker     sends the sound to the speakers, and stays quiet without them
internal/store       settings and best runs
internal/ui          the screens, menus, input, and the icon and banner
tools/               screenshots and art, cave maps, end-to-end test
packaging/           scripts that make the Mac app and the downloads
assets/              README art and the app icon
```

## License

GPL-2.0-or-later. See [LICENSE](LICENSE). The fonts, Instrument Serif and Instrument Sans, are under the
SIL Open Font License, included in `internal/ui/fonts`.
