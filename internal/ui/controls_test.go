package ui

import (
	"math"
	"testing"

	"github.com/vanvonvan/cinder/internal/render"
	"github.com/vanvonvan/cinder/internal/store"
)

func TestBindsSwapAndClear(t *testing.T) {
	b := defaultBinds()
	b.set(actThrow, 1, "E") // E was frost's
	if b[actThrow][1] != "E" || b[actFrost][0] != "Q" {
		t.Fatalf("taking a key gives the other action the old one: %v", b)
	}
	if !b.clear(actFrost, 1) || b[actFrost][1] != "" {
		t.Fatal("a second slot can be cleared")
	}
	if b.clear(actFrost, 0) {
		t.Fatal("an action's only input can't be cleared")
	}
	if !b.uses("Q") || b.uses("F") {
		t.Fatal("uses tells which inputs are taken")
	}
}

func TestBindsSaveAndLoad(t *testing.T) {
	b := defaultBinds()
	b.set(actUp, 0, "Space")
	b.set(actDrill, 1, "J")
	got := loadBinds(b.save())
	if got != b {
		t.Fatalf("controls come back as saved:\n%v\n%v", got, b)
	}
	broken := map[string][]string{
		"up":    {"NoSuchKey", "Escape", "I"}, // only I is usable
		"down":  {},                           // nothing usable: keep the default
		"frost": {"I"},                        // already taken by up
		"what":  {"K"},
	}
	l := loadBinds(broken)
	if l[actUp] != [2]string{"I", ""} || l[actDown] != defaultBinds()[actDown] {
		t.Fatalf("broken controls are repaired: %v", l)
	}
	if l[actFrost][0] == "I" {
		t.Fatal("one input does one thing")
	}
	if loadBinds(nil) != defaultBinds() {
		t.Fatal("nothing saved means the defaults")
	}
}

func TestBindLabels(t *testing.T) {
	b := defaultBinds()
	cases := map[string]string{mouseRight: "Right click", "ArrowUp": "↑", "ShiftLeft": "Shift", "Digit4": "4", "Q": "Q", "": "—"}
	for in, want := range cases {
		if got := bindLabel(in); got != want {
			t.Errorf("label of %q is %q, want %q", in, got, want)
		}
	}
	if b.label(actThrow) != "Right click or Q" || b.short(actFrost) != "E" {
		t.Fatal("actions are labelled with their inputs")
	}
	if rows := b.helpRows(); rows[0].keys != "W A S D  or  ↑ ← ↓ →" {
		t.Fatalf("the help shows the player's keys: %q", rows[0].keys)
	}
}

func controlsOpen(t *testing.T) *flow {
	t.Helper()
	f, _ := testFlow(t)
	choose(t, f, idControls)
	if f.screen != scControls {
		t.Fatal("Controls opens from the title")
	}
	return f
}

func TestControlsScreenRebinds(t *testing.T) {
	f := controlsOpen(t)
	// Down to "Throw a charge", second slot.
	for range int(actThrow) {
		tick(f, Keys{Down: true})
	}
	tick(f, Keys{Right: true})
	if f.items()[f.sel].id != idBind+int(actThrow)*2+1 {
		t.Fatalf("arrows move through the slots, got row %d", f.items()[f.sel].id)
	}
	tick(f, Keys{Confirm: true})
	if f.capture != int(actThrow)*2+1 {
		t.Fatal("Enter waits for a key")
	}
	tick(f, Keys{Pressed: []string{"Enter"}})
	if f.capture < 0 || f.refused != "Enter" {
		t.Fatal("a menu key is refused, and it goes on waiting")
	}
	tick(f, Keys{Pressed: []string{"F"}, Mute: true})
	if f.capture >= 0 || f.binds[actThrow][1] != "F" {
		t.Fatal("the next key is taken")
	}
	if f.st.Muted {
		t.Fatal("a key being set doesn't also mute")
	}
	if got := loadBinds(f.st.Controls); got[actThrow][1] != "F" {
		t.Fatal("new controls are saved")
	}
	// Escape while waiting cancels; Escape after goes back to the title.
	tick(f, Keys{Confirm: true})
	tick(f, Keys{Pressed: []string{"Escape"}, Back: true})
	if f.screen != scControls || f.binds[actThrow][1] != "F" {
		t.Fatal("Escape cancels waiting and keeps the old key")
	}
	tick(f, Keys{Back: true})
	if f.screen != scTitle || f.items()[f.sel].id != idControls {
		t.Fatal("Escape goes back, with Controls still chosen")
	}
}

func TestControlsMouseClearAndReset(t *testing.T) {
	f := controlsOpen(t)
	slot := f.items()[int(actDrill)*2+1] // drill's empty second slot
	tick(f, Keys{MX: slot.r.x + 4, MY: slot.r.y + 4, Click: true})
	if f.capture != int(actDrill)*2+1 {
		t.Fatal("clicking a slot waits for a key")
	}
	tick(f, Keys{Pressed: []string{mouseMiddle}})
	if f.binds[actDrill][1] != mouseMiddle {
		t.Fatal("a mouse button can be given to an action")
	}
	tick(f, Keys{Erase: true})
	if f.binds[actDrill][1] != "" {
		t.Fatal("Backspace clears the chosen slot")
	}
	f.sel = int(actUp) * 2
	tick(f, Keys{Pressed: []string{"Delete"}})
	if f.binds[actUp][0] != "" {
		t.Fatal("Delete clears too")
	}
	for i, it := range f.items() {
		if it.id == idReset {
			f.sel = i
		}
	}
	tick(f, Keys{Confirm: true})
	if f.binds != defaultBinds() || f.st.Controls != nil {
		t.Fatal("reset brings back the defaults")
	}
}

func TestControlsFromPause(t *testing.T) {
	f, _ := testFlow(t)
	playing(t, f)
	tick(f, Keys{Back: true})
	choose(t, f, idControls)
	if f.screen != scControls || f.scene() != f.run {
		t.Fatal("controls open over the paused cave")
	}
	tick(f, Keys{Back: true})
	if f.screen != scPause || f.items()[f.sel].id != idControls {
		t.Fatal("and go back to the pause menu")
	}
}

func TestSavedControlsAreUsed(t *testing.T) {
	st := store.Fresh("")
	st.Controls = map[string][]string{"throw": {"T"}}
	f := newFlow(st, nil, nil)
	if f.binds[actThrow] != [2]string{"T", ""} {
		t.Fatal("saved controls are loaded at start")
	}
}

// TestCursorAimsExactly checks that the point under the mouse is the point
// aimed at, on a Retina-sized screen.
func TestCursorAimsExactly(t *testing.T) {
	f, _ := testFlow(t)
	playing(t, f)
	a := &App{f: f, r: render.New(), scale: 2}
	a.r.Resize(2880, 1800)
	a.r.CamX, a.r.CamY = 30, 200
	defer func(c func() (float64, float64)) { cursor = c }(cursor)
	for _, p := range [][2]float64{{60, 250}, {200, 310}, {35, 205}} {
		sx, sy := a.r.ToScreen(p[0], p[1])
		cursor = func() (float64, float64) { return sx, sy }
		k := a.keys()
		if math.Abs(k.Play.AimX-p[0]) > 0.01 || math.Abs(k.Play.AimY-p[1]) > 0.01 {
			t.Errorf("mouse over %v aims at %.2f, %.2f", p, k.Play.AimX, k.Play.AimY)
		}
		if k.MX != sx || k.MY != sy {
			t.Error("menus see the mouse where it is")
		}
	}
}
