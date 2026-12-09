package ui

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/vanvonvan/cinder/internal/game"
	"github.com/vanvonvan/cinder/internal/store"
)

var day = time.Date(2026, 12, 9, 20, 0, 0, 0, time.UTC)

func testFlow(t *testing.T) (*flow, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "cinder.json")
	st, err := store.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	n := uint64(100)
	f := newFlow(st, func() time.Time { return day }, func() uint64 { n++; return n })
	return f, p
}

// tick plays one tick with the window focused.
func tick(f *flow, k Keys) {
	k.Focused = true
	f.update(k)
}

// choose moves the selection to the row that does id and picks it with Enter.
func choose(t *testing.T, f *flow, id int) {
	t.Helper()
	for i, it := range f.items() {
		if it.id == id {
			f.sel = i
			tick(f, Keys{Confirm: true})
			return
		}
	}
	t.Fatalf("no row %d on screen %d", id, f.screen)
}

func TestFirstRunShowsHelpOnce(t *testing.T) {
	f, path := testFlow(t)
	if f.screen != scTitle || f.scene() != f.scenery {
		t.Fatal("the game opens on the title, over the scenery")
	}
	choose(t, f, idDescend)
	if f.screen != scHelp || f.run == nil {
		t.Fatal("the first run starts with the controls")
	}
	tick(f, Keys{Confirm: true})
	if f.screen != scPlay || !f.st.SeenHelp {
		t.Fatal("any key goes on to play, and the controls aren't forced again")
	}
	st, _ := store.Open(path)
	if !st.SeenHelp {
		t.Fatal("having seen the help is saved")
	}
	f.go_(scTitle)
	choose(t, f, idDescend)
	if f.screen != scPlay {
		t.Fatal("later runs start straight away")
	}
}

func TestTitleMenuWithKeysAndMouse(t *testing.T) {
	f, _ := testFlow(t)
	tick(f, Keys{Down: true})
	tick(f, Keys{Down: true})
	if f.items()[f.sel].id != idSeed {
		t.Fatal("down moves the choice")
	}
	tick(f, Keys{Up: true})
	tick(f, Keys{Up: true})
	tick(f, Keys{Up: true})
	if f.items()[f.sel].id != idQuit {
		t.Fatal("up from the top wraps to the bottom")
	}
	it := f.items()[3]
	tick(f, Keys{MX: it.r.x + 5, MY: it.r.y + 5, Moved: true})
	if f.sel != 3 {
		t.Fatal("hovering chooses a row")
	}
	tick(f, Keys{MX: it.r.x + 5, MY: it.r.y + 5, Click: true})
	if f.screen != scBest {
		t.Fatal("clicking a row picks it")
	}
	tick(f, Keys{Back: true})
	if f.screen != scTitle {
		t.Fatal("Escape goes back from best runs")
	}
	tick(f, Keys{MX: -100, MY: -100, Click: true})
	if f.screen != scTitle {
		t.Fatal("a click on nothing does nothing")
	}
	choose(t, f, idQuit)
	if !f.quit {
		t.Fatal("Quit quits")
	}
}

func playing(t *testing.T, f *flow) {
	t.Helper()
	f.st.SeenHelp = true
	choose(t, f, idDescend)
	if f.screen != scPlay {
		t.Fatal("should be playing")
	}
}

func TestPause(t *testing.T) {
	f, _ := testFlow(t)
	playing(t, f)
	tick(f, Keys{})
	ticks := f.run.Total
	tick(f, Keys{Back: true})
	if f.screen != scPause {
		t.Fatal("Escape pauses")
	}
	tick(f, Keys{})
	tick(f, Keys{})
	if f.run.Total != ticks {
		t.Fatal("nothing moves while paused")
	}
	tick(f, Keys{Back: true})
	if f.screen != scPlay {
		t.Fatal("Escape resumes")
	}
	f.update(Keys{Focused: false})
	if f.screen != scPause {
		t.Fatal("the game pauses when the window loses focus")
	}
}

func TestPauseSettings(t *testing.T) {
	f, path := testFlow(t)
	playing(t, f)
	tick(f, Keys{Back: true})
	for i, it := range f.items() {
		if it.id == idSound {
			f.sel = i
		}
	}
	tick(f, Keys{Left: true})
	tick(f, Keys{Left: true})
	if f.st.Volume != 0.6 || f.volume() != 0.6 {
		t.Fatalf("left turns the sound down: %.2f", f.st.Volume)
	}
	tick(f, Keys{Confirm: true})
	if !f.st.Muted || f.volume() != 0 {
		t.Fatal("choosing Sound mutes")
	}
	tick(f, Keys{Mute: true})
	if f.st.Muted {
		t.Fatal("M unmutes anywhere")
	}
	choose(t, f, idFull)
	if !f.fullWant {
		t.Fatal("full screen can be turned on")
	}
	st, _ := store.Open(path)
	if st.Volume != 0.6 || !st.Fullscreen {
		t.Fatal("settings are saved as they change")
	}
	f.sel = 1 // Sound
	for range 11 {
		tick(f, Keys{Right: true})
	}
	if f.st.Volume != 1 {
		t.Fatal("the volume stops at full")
	}
}

func TestAbandonRecordsTheRun(t *testing.T) {
	f, path := testFlow(t)
	playing(t, f)
	for range 30 {
		tick(f, Keys{})
	}
	tick(f, Keys{Back: true})
	choose(t, f, idAbandon)
	for range overWait + 1 {
		tick(f, Keys{})
	}
	if f.screen != scOver || f.result.Cause != "Abandoned" || f.result.Depth != 1 {
		t.Fatalf("abandoning ends the run and shows the result: screen %d %+v", f.screen, f.result)
	}
	if f.place != 1 || f.result.Date != "2026-12-09" {
		t.Fatal("the first run is the best so far")
	}
	st, _ := store.Open(path)
	if len(st.Best) != 1 || st.Runs != 1 {
		t.Fatal("the run is saved")
	}
	choose(t, f, idAgain)
	if f.screen != scPlay || f.run.Depth != 1 || f.run.State != game.Playing {
		t.Fatal("Again starts a fresh run")
	}
}

func TestDeathShowsResult(t *testing.T) {
	f, _ := testFlow(t)
	playing(t, f)
	f.run.Drone.Hull = 0.01
	f.run.Drone.Heat = 900
	for range 5 {
		tick(f, Keys{})
	}
	if f.run.State != game.Dead {
		t.Fatal("the drone should be lost")
	}
	if f.screen != scPlay {
		t.Fatal("the wreck is seen for a moment first")
	}
	for range overWait {
		tick(f, Keys{})
	}
	if f.screen != scOver || f.st.Runs != 1 {
		t.Fatal("then the result")
	}
	tick(f, Keys{Back: true})
	if f.screen != scTitle {
		t.Fatal("Escape goes to the title")
	}
}

func TestShop(t *testing.T) {
	f, _ := testFlow(t)
	playing(t, f)
	r := f.run
	r.Embers = 100
	r.Drone.Hull = 50
	r.State = game.Cleared
	for range clearWait {
		tick(f, Keys{})
	}
	if f.screen != scShop || f.items()[f.sel].id != idNext {
		t.Fatal("the shop opens with Descend chosen")
	}
	tick(f, Keys{Number: 6})
	if r.Up.Lamp != 1 || r.Embers != 75 {
		t.Fatal("6 buys the lamp")
	}
	choose(t, f, idPart+int(game.PartHull))
	if r.Up.Hull != 1 || r.Embers != 35 {
		t.Fatal("Enter on a part buys it")
	}
	if !f.items()[int(game.PartShield)].off {
		t.Fatal("a part that costs too much can't be chosen")
	}
	choose(t, f, idPart+int(game.PartShield))
	if r.Up.Shield != 0 || r.Embers != 35 {
		t.Fatal("an unaffordable part isn't bought")
	}
	choose(t, f, idRepair)
	if r.Embers != 18 || r.Drone.Hull != r.Drone.MaxHull {
		t.Fatalf("repair mends the hull for an ember per 3 points: %d embers, hull %.0f", r.Embers, r.Drone.Hull)
	}
	tick(f, Keys{Back: true})
	if f.screen != scPause || f.resume != scShop {
		t.Fatal("Escape in the shop opens the menu")
	}
	tick(f, Keys{Back: true})
	if f.screen != scShop {
		t.Fatal("and back")
	}
	choose(t, f, idNext)
	if f.screen != scPlay || r.Depth != 2 || r.State != game.Playing || f.banner != 0 {
		t.Fatal("Descend goes to the next depth")
	}
}

func TestDaily(t *testing.T) {
	f, _ := testFlow(t)
	f.st.SeenHelp = true
	choose(t, f, idDaily)
	if !f.daily || f.run.Seed != store.DailySeed("2026-12-09") {
		t.Fatal("the daily descent uses the day's seed")
	}
	f.run.Abandon()
	for range overWait {
		tick(f, Keys{})
	}
	if !f.dayBest || !f.result.Daily {
		t.Fatal("the first daily of the day is the day's best")
	}
	choose(t, f, idAgain)
	if f.run.Seed != store.DailySeed("2026-12-09") {
		t.Fatal("again replays the same day")
	}
	f.run.Abandon()
	for range overWait {
		tick(f, Keys{})
	}
	if f.dayBest {
		t.Fatal("a score that doesn't beat the day's best isn't called the best")
	}
}

func TestSeedEntry(t *testing.T) {
	f, _ := testFlow(t)
	f.st.SeenHelp = true
	choose(t, f, idSeed)
	if f.screen != scSeed || !f.items()[0].off {
		t.Fatal("an empty seed can't be started")
	}
	tick(f, Keys{Typed: []rune("4f-2a!"), Mute: false})
	if f.seedIn != "4F2A" {
		t.Fatalf("letters and digits are taken, in capitals: %q", f.seedIn)
	}
	tick(f, Keys{Erase: true})
	tick(f, Keys{Typed: []rune("b")})
	tick(f, Keys{Typed: []rune("0123456789")})
	if len(f.seedIn) != 10 {
		t.Fatal("seeds are at most ten letters")
	}
	f.seedIn = "4F2B"
	f.sel = 0
	tick(f, Keys{Confirm: true})
	want, _ := ParseSeed("4F2B")
	if f.screen != scPlay || f.run.Seed != want {
		t.Fatal("Enter starts the typed seed")
	}
	if SeedCode(want) != "4F2B" {
		t.Fatal("codes go both ways")
	}
	if _, ok := ParseSeed("  "); ok {
		t.Fatal("blank is no seed")
	}
}

func TestHelpFromPauseReturns(t *testing.T) {
	f, _ := testFlow(t)
	playing(t, f)
	tick(f, Keys{Back: true})
	choose(t, f, idHelp)
	if f.screen != scHelp || f.scene() != f.run {
		t.Fatal("help shows over the paused cave")
	}
	tick(f, Keys{Click: true})
	if f.screen != scPause {
		t.Fatal("and goes back to the menu")
	}
}

func TestLayoutsFitTheScreen(t *testing.T) {
	f, _ := testFlow(t)
	playing(t, f)
	f.run.State = game.Cleared
	for _, size := range [][2]float64{{1600, 1000}, {2880, 1800}, {800, 500}, {3840, 2160}} {
		f.w, f.h = size[0], size[1]
		for _, s := range []screen{scTitle, scPause, scShop, scOver, scBest, scSeed} {
			f.screen = s
			for _, it := range f.items() {
				if it.r.x < 0 || it.r.y < 0 || it.r.x+it.r.w > f.w || it.r.y+it.r.h > f.h {
					t.Errorf("screen %d at %.0fx%.0f: row %d is off screen %+v", s, f.w, f.h, it.id, it.r)
				}
			}
		}
	}
}
