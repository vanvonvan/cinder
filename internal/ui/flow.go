package ui

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/store"
)

// Keys is one tick of input, already read from the keyboard and mouse, so
// the screens can be tested without a window.
type Keys struct {
	Up, Down, Left, Right bool // menu moves, just pressed
	Confirm, Back         bool // Enter or Space; Escape
	Mute, Full            bool
	Number                int // 1 to 9 just pressed, or 0
	Typed                 []rune
	Erase                 bool
	Pressed               []string // every key and mouse button that went down, by name
	MX, MY                float64  // the mouse, in screen pixels
	Moved, Click          bool
	Focused               bool
	Play                  game.Input
}

type screen int

const (
	scTitle screen = iota
	scPlay
	scPause
	scShop
	scOver
	scBest
	scHelp
	scSeed
	scControls
)

// What a menu row does.
const (
	idDescend = iota
	idDaily
	idSeed
	idBest
	idHelp
	idQuit
	idResume
	idSound
	idFull
	idAbandon
	idAgain
	idTitle
	idBack
	idStart
	idRepair
	idNext
	idControls
	idReset
	idPart       // idPart + a part
	idBind = 100 // idBind + action*2 + slot
)

type rect struct{ x, y, w, h float64 }

func (r rect) has(x, y float64) bool { return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h }

// item is one choice on a screen and where it is drawn.
type item struct {
	id  int
	r   rect
	off bool // shown but can't be chosen now
}

// Pauses between something happening and its screen appearing, in ticks.
const (
	clearWait = 55
	overWait  = 110
)

// flow is the game around the cave: which screen shows, the menus, the run
// and what gets saved.
type flow struct {
	st      *store.Store
	now     func() time.Time
	newSeed func() uint64

	screen  screen
	resume  screen // where pause goes back to
	back    screen // where help and best runs go back to
	sel     int
	run     *game.Run
	scenery *game.Run
	daily   bool
	seedIn  string
	result  store.Result
	place   int  // the result's place among the best, or 0
	dayBest bool // the result is today's best daily descent
	wait    int
	ticks   int // on the current screen

	w, h float64 // screen size in pixels

	quit     bool
	fullWant bool   // whether the window should be full screen
	saveErr  string // shown once on the title
	banner   int    // ticks since a depth began, for its title card

	binds   binds
	capture int    // the control slot waiting for a key, or -1
	refused string // a key that can't be given to an action, shown briefly
}

func newFlow(st *store.Store, now func() time.Time, newSeed func() uint64) *flow {
	f := &flow{st: st, now: now, newSeed: newSeed, w: 1440, h: 900, fullWant: st.Fullscreen,
		binds: loadBinds(st.Controls), capture: -1}
	f.scenery = game.NewScenery(0xC1D3, 6)
	return f
}

// k is the size of one design pixel: the screens are laid out for a 900
// pixel tall window and scaled.
func (f *flow) k() float64 { return math.Max(0.5, f.h/900) }

// volume is what the speakers should play at.
func (f *flow) volume() float64 {
	if f.st.Muted {
		return 0
	}
	return f.st.Volume
}

// scene is the run the screen shows behind everything.
func (f *flow) scene() *game.Run {
	switch f.screen {
	case scTitle, scBest, scSeed:
		return f.scenery
	case scHelp, scControls:
		if f.run == nil || f.back == scTitle {
			return f.scenery
		}
	}
	return f.run
}

func (f *flow) save() {
	if err := f.st.Save(); err != nil {
		f.saveErr = "Your runs couldn't be saved: " + err.Error()
	}
}

func (f *flow) go_(s screen) {
	f.screen, f.sel, f.ticks = s, 0, 0
}

// SeedCode writes a seed as the short code players can share.
func SeedCode(seed uint64) string { return strings.ToUpper(strconv.FormatUint(seed, 36)) }

// ParseSeed reads a code back. Anything typed makes some seed.
func ParseSeed(code string) (uint64, bool) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" {
		return 0, false
	}
	if v, err := strconv.ParseUint(code, 36, 64); err == nil {
		return v, true
	}
	return 0, false
}

// start begins a run. The first run ever opens with the controls.
func (f *flow) start(seed uint64, daily bool) {
	f.run = game.NewRun(seed)
	f.daily = daily
	f.wait = 0
	f.banner = 0
	f.go_(scPlay)
	if !f.st.SeenHelp {
		f.back = scPlay
		f.go_(scHelp)
	}
}

// update plays one tick.
func (f *flow) update(k Keys) {
	f.ticks++
	if f.screen == scControls && f.capture >= 0 {
		k.Mute, k.Full = false, false // the key is for the control being set
	}
	if k.Mute {
		f.st.Muted = !f.st.Muted
		f.save()
	}
	if k.Full {
		f.fullWant = !f.fullWant
		f.st.Fullscreen = f.fullWant
		f.save()
	}
	if f.scene() == f.scenery {
		f.drift()
	}
	switch f.screen {
	case scPlay:
		f.play(k)
		return
	case scSeed:
		f.typeSeed(k)
	case scControls:
		f.controls(k)
		return
	case scHelp:
		if k.Confirm || k.Back || k.Click {
			if f.back == scPlay {
				f.st.SeenHelp = true
				f.save()
			}
			s := f.back
			f.go_(s)
			if s == scPause {
				f.sel = 3
			}
		}
		return
	}
	if f.screen == scShop || f.screen == scOver {
		f.run.Idle()
	}
	if f.screen == scShop && k.Number >= 1 && int(k.Number) <= int(game.NumParts) {
		f.act(idPart+k.Number-1, k)
		return
	}
	f.menu(k)
}

// drift moves the title's view slowly through the cave.
func (f *flow) drift() {
	s := f.scenery
	s.Idle()
	t := float64(f.ticks)
	s.Drone.VX = 0.5 * math.Cos(t*0.004)
	s.Drone.X += s.Drone.VX * 0.12
}

func (f *flow) play(k Keys) {
	r := f.run
	if r.State == game.Playing {
		if k.Back || !k.Focused {
			f.pause(scPlay)
			return
		}
		f.banner++
		r.Step(k.Play)
		return
	}
	// Cleared, won or lost: let it be seen a moment, then the next screen.
	f.wait++
	r.Idle()
	if f.wait == 1 && r.State != game.Cleared {
		f.record()
	}
	switch {
	case r.State == game.Cleared && f.wait >= clearWait:
		f.go_(scShop)
		f.sel = int(game.NumParts) + 1 // on "Descend"
	case r.State != game.Cleared && f.wait >= overWait:
		f.go_(scOver)
	}
}

func (f *flow) pause(from screen) {
	f.resume = from
	f.go_(scPause)
}

// record saves a finished run among the best.
func (f *flow) record() {
	r := f.run
	f.result = store.Result{
		Score: r.Score(), Depth: r.Depth, Embers: r.Found, Seconds: r.Seconds(),
		Won: r.State == game.Won, Daily: f.daily, Date: store.Today(f.now()),
		Seed: r.Seed, Cause: r.Cause(),
	}
	before, had := f.st.DailyBest(f.result.Date)
	f.place = f.st.Add(f.result)
	f.dayBest = f.daily && (!had || f.result.Score > before.Score)
	f.save()
}

func (f *flow) typeSeed(k Keys) {
	for _, c := range k.Typed {
		c = []rune(strings.ToUpper(string(c)))[0]
		if len(f.seedIn) < 10 && (c >= '0' && c <= '9' || c >= 'A' && c <= 'Z') {
			f.seedIn += string(c)
		}
	}
	if k.Erase && f.seedIn != "" {
		f.seedIn = f.seedIn[:len(f.seedIn)-1]
	}
}

// menu moves the selection and acts on a choice.
func (f *flow) menu(k Keys) {
	items := f.items()
	if len(items) == 0 {
		return
	}
	f.sel = max(0, min(f.sel, len(items)-1))
	if k.Moved {
		for i, it := range items {
			if it.r.has(k.MX, k.MY) {
				f.sel = i
			}
		}
	}
	if k.Up {
		f.sel = (f.sel + len(items) - 1) % len(items)
	}
	if k.Down {
		f.sel = (f.sel + 1) % len(items)
	}
	cur := items[f.sel]
	if k.Click {
		hit := false
		for i, it := range items {
			if it.r.has(k.MX, k.MY) {
				f.sel, cur, hit = i, it, true
			}
		}
		if hit && !cur.off {
			f.act(cur.id, k)
		}
		return
	}
	if (k.Left || k.Right) && cur.id == idSound {
		d := 0.1
		if k.Left {
			d = -0.1
		}
		f.st.Volume = math.Round(math.Max(0, math.Min(1, f.st.Volume+d))*10) / 10
		f.st.Muted = false
		f.save()
		return
	}
	if k.Back {
		f.escape()
		return
	}
	if k.Confirm && !cur.off {
		f.act(cur.id, k)
	}
}

// controls runs the screen where actions get their keys.
func (f *flow) controls(k Keys) {
	items := f.items()
	nb := int(numActions) * 2 // the slots come first, then Reset and Back
	if f.capture >= 0 {
		if len(k.Pressed) == 0 {
			return
		}
		name := k.Pressed[0]
		switch {
		case name == "Escape":
		case validBind(name):
			f.binds.set(action(f.capture/2), f.capture%2, name)
			f.st.Controls = f.binds.save()
			f.save()
			f.refused = ""
		default:
			f.refused = name
			return // keep waiting for a key that can be used
		}
		f.capture = -1
		return
	}
	f.sel = max(0, min(f.sel, len(items)-1))
	if k.Moved {
		for i, it := range items {
			if it.r.has(k.MX, k.MY) {
				f.sel = i
			}
		}
	}
	switch {
	case k.Up:
		if f.sel >= nb {
			f.sel = nb - 2 + (f.sel - nb)
		} else if f.sel >= 2 {
			f.sel -= 2
		}
	case k.Down:
		if f.sel < nb-2 {
			f.sel += 2
		} else if f.sel < nb {
			f.sel = nb + f.sel%2
		}
	case k.Left, k.Right:
		f.sel ^= 1 // the other slot, or between Reset and Back
	}
	use := k.Confirm
	if k.Click {
		use = false
		for i, it := range items {
			if it.r.has(k.MX, k.MY) {
				f.sel, use = i, true
			}
		}
	}
	id := items[f.sel].id
	clear := k.Erase
	for _, n := range k.Pressed {
		clear = clear || n == "Delete"
	}
	switch {
	case clear && id >= idBind:
		b := id - idBind
		if f.binds.clear(action(b/2), b%2) {
			f.st.Controls = f.binds.save()
			f.save()
		}
	case k.Back:
		f.go_(f.back)
		f.sel = map[screen]int{scTitle: 5, scPause: 4}[f.back]
	case use && id >= idBind:
		f.capture = id - idBind
		f.refused = ""
	case use && id == idReset:
		f.binds = defaultBinds()
		f.st.Controls = nil
		f.save()
	case use && id == idBack:
		f.go_(f.back)
		f.sel = map[screen]int{scTitle: 5, scPause: 4}[f.back]
	}
}

// escape is what the Escape key does on each screen.
func (f *flow) escape() {
	switch f.screen {
	case scPause:
		f.go_(f.resume)
		if f.resume == scShop {
			f.sel = int(game.NumParts) + 1
		}
	case scShop:
		f.pause(scShop)
	case scBest, scSeed:
		f.go_(scTitle)
	case scOver:
		f.go_(scTitle)
	}
}

func (f *flow) act(id int, k Keys) {
	switch {
	case id == idDescend:
		f.start(f.newSeed(), false)
	case id == idDaily:
		d := store.Today(f.now())
		f.start(store.DailySeed(d), true)
	case id == idSeed:
		f.seedIn = ""
		f.go_(scSeed)
	case id == idStart:
		if v, ok := ParseSeed(f.seedIn); ok {
			f.start(v, false)
		}
	case id == idBest:
		f.back = scTitle
		f.go_(scBest)
	case id == idHelp:
		f.back = f.screen
		f.go_(scHelp)
	case id == idControls:
		f.back = f.screen
		f.capture = -1
		f.go_(scControls)
	case id == idQuit:
		f.quit = true
	case id == idResume:
		f.escape()
	case id == idSound:
		if f.st.Muted || f.st.Volume == 0 {
			f.st.Muted = false
			if f.st.Volume == 0 {
				f.st.Volume = 0.8
			}
		} else {
			f.st.Muted = true
		}
		f.save()
	case id == idFull:
		f.fullWant = !f.fullWant
		f.st.Fullscreen = f.fullWant
		f.save()
	case id == idAbandon:
		f.run.Abandon()
		f.go_(scPlay)
		f.wait = 0
	case id == idAgain:
		if f.daily {
			f.start(store.DailySeed(store.Today(f.now())), true)
		} else {
			f.start(f.newSeed(), false)
		}
	case id == idTitle, id == idBack:
		f.go_(scTitle)
	case id == idRepair:
		f.run.Repair()
	case id == idNext:
		f.run.Descend()
		f.banner = 0
		f.go_(scPlay)
	case id >= idPart && id < idPart+int(game.NumParts):
		f.run.Buy(game.Part(id - idPart))
		f.sel = id - idPart
	}
}

// items lists the choices on the current screen, laid out for its size.
func (f *flow) items() []item {
	k := f.k()
	switch f.screen {
	case scTitle:
		ids := []int{idDescend, idDaily, idSeed, idBest, idHelp, idControls, idQuit}
		return column(f.w*0.085, f.h*0.53, 380*k, 44*k, ids...)
	case scPause:
		ids := []int{idResume, idSound, idFull, idHelp, idControls, idAbandon}
		p := f.pausePanel()
		return column(p.x+48*k, p.y+120*k, p.w-96*k, 46*k, ids...)
	case scShop:
		p := f.shopPanel()
		var out []item
		y := p.y + 150*k
		for i := range game.NumParts {
			c := f.run.Cost(i)
			out = append(out, item{id: idPart + int(i), r: rect{p.x + 40*k, y, p.w - 80*k, 58 * k}, off: c == 0 || c > f.run.Embers})
			y += 58 * k
		}
		y += 14 * k
		out = append(out, item{id: idRepair, r: rect{p.x + 40*k, y, p.w - 80*k, 50 * k}, off: f.run.RepairCost() == 0 || f.run.Embers == 0})
		y += 66 * k
		out = append(out, item{id: idNext, r: rect{p.x + 40*k, y, p.w - 80*k, 56 * k}})
		return out
	case scOver:
		p := f.overPanel()
		bw := (p.w - 96*k - 16*k) / 2
		y := p.y + p.h - 92*k
		return []item{
			{id: idAgain, r: rect{p.x + 48*k, y, bw, 52 * k}},
			{id: idTitle, r: rect{p.x + 48*k + bw + 16*k, y, bw, 52 * k}},
		}
	case scBest:
		p := f.bestPanel()
		return []item{{id: idBack, r: rect{p.x + p.w/2 - 120*k, p.y + p.h - 84*k, 240 * k, 50 * k}}}
	case scControls:
		p := f.controlsPanel()
		var out []item
		for a := range numActions {
			y := p.y + 150*k + float64(a)*50*k
			for sl := range 2 {
				x := p.x + p.w - 48*k - float64(2-sl)*170*k + float64(sl)*10*k
				out = append(out, item{id: idBind + int(a)*2 + sl, r: rect{x, y, 160 * k, 42 * k}})
			}
		}
		bw := (p.w - 96*k - 16*k) / 2
		y := p.y + p.h - 92*k
		out = append(out, item{id: idReset, r: rect{p.x + 48*k, y, bw, 52 * k}},
			item{id: idBack, r: rect{p.x + 48*k + bw + 16*k, y, bw, 52 * k}})
		return out
	case scSeed:
		p := f.seedPanel()
		bw := (p.w - 96*k - 16*k) / 2
		_, ok := ParseSeed(f.seedIn)
		y := p.y + p.h - 88*k
		return []item{
			{id: idStart, r: rect{p.x + 48*k, y, bw, 52 * k}, off: !ok},
			{id: idBack, r: rect{p.x + 48*k + bw + 16*k, y, bw, 52 * k}},
		}
	}
	return nil
}

func column(x, y, w, rh float64, ids ...int) []item {
	out := make([]item, len(ids))
	for i, id := range ids {
		out[i] = item{id: id, r: rect{x, y + float64(i)*rh, w, rh}}
	}
	return out
}

// The panels each screen draws in, centred.
func (f *flow) panel(w, h float64) rect {
	k := f.k()
	w, h = math.Min(w*k, f.w-32*k), math.Min(h*k, f.h-32*k)
	return rect{(f.w - w) / 2, (f.h - h) / 2, w, h}
}

func (f *flow) pausePanel() rect    { return f.panel(520, 470) }
func (f *flow) controlsPanel() rect { return f.panel(760, 700) }
func (f *flow) shopPanel() rect     { return f.panel(760, 690) }
func (f *flow) overPanel() rect     { return f.panel(640, 520) }
func (f *flow) bestPanel() rect     { return f.panel(760, 720) }
func (f *flow) seedPanel() rect     { return f.panel(560, 320) }
func (f *flow) helpPanel() rect     { return f.panel(900, 580) }
