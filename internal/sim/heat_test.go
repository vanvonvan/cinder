package sim

import "testing"

func has(w *World, k EventKind) bool {
	for _, e := range w.Events {
		if e.Kind == k {
			return true
		}
	}
	return false
}

func TestHeatSpreadsAndFades(t *testing.T) {
	w := New(30, 30, 1)
	w.Fill(0, 0, 30, 30, Rock)
	w.Cell(15, 15).Temp = 2000
	run(w, 20)
	if w.Cell(16, 15).Temp <= Ambient+1 {
		t.Fatal("heat should reach the neighbours")
	}
	if w.Cell(15, 15).Temp >= 2000 {
		t.Fatal("the hot cell should cool")
	}
	run(w, 3000)
	for _, c := range w.C {
		if c.Temp > Ambient+5 {
			t.Fatalf("everything should cool back to the cave's temperature, found %v", c.Temp)
		}
	}
}

func TestLavaAndWaterMakeStoneAndSteam(t *testing.T) {
	w := box(40, 40)
	w.Fill(1, 25, 39, 39, Water) // a pool
	w.Fill(15, 2, 25, 8, Lava)   // lava poured in from above
	run(w, 400)
	if w.Count(Stone) == 0 {
		t.Fatal("lava falling into water should cool into stone")
	}
	if !has(w, Hissed) {
		t.Fatal("water meeting lava should hiss")
	}
	if w.Count(Water) >= 38*14 {
		t.Fatal("some water should have boiled away")
	}
}

func TestLavaStaysHotAndGlows(t *testing.T) {
	w := box(30, 20)
	w.Fill(1, 10, 29, 19, Lava)
	run(w, 600)
	if w.Count(Lava) < 200 {
		t.Fatalf("a pool of lava on its own should stay liquid, %d cells left", w.Count(Lava))
	}
	if Lava.P().Glow == 0 {
		t.Fatal("lava should glow")
	}
}

func TestOilBurnsAway(t *testing.T) {
	w := box(30, 30)
	w.Fill(1, 20, 29, 29, Oil)
	w.Set(15, 19, Fire)
	w.Cell(15, 19).Temp = 1200
	saw := false
	for range 2000 {
		run(w, 1)
		if w.Count(Smoke) > 0 {
			saw = true
		}
		w.Events = w.Events[:0]
	}
	if n := w.Count(Oil); n > 10 {
		t.Fatalf("lit oil should burn away, %d cells left", n)
	}
	if !saw {
		t.Fatal("burning should make smoke")
	}
}

func TestOilIgnitionIsHeard(t *testing.T) {
	w := box(30, 30)
	w.Fill(1, 20, 29, 29, Oil)
	w.Fill(10, 19, 20, 20, Fire)
	ok := false
	for range 400 {
		run(w, 1)
		if has(w, Ignited) {
			ok = true
			break
		}
	}
	if !ok {
		t.Fatal("oil catching fire should send an event")
	}
}

func TestGasPocketExplodes(t *testing.T) {
	w := box(60, 60)
	w.Fill(1, 1, 59, 30, Dirt)
	w.Fill(15, 10, 45, 22, Gas) // a pocket in the dirt
	w.Set(30, 22, Fire)
	dirt := w.Count(Dirt)
	for range 200 {
		run(w, 1)
	}
	if !has(w, Exploded) {
		t.Fatal("lit gas should explode")
	}
	if w.Count(Gas) > 5 {
		t.Fatalf("the gas should burn up, %d cells left", w.Count(Gas))
	}
	if w.Count(Dirt) >= dirt {
		t.Fatal("the blast should break some of the dirt around the pocket")
	}
}

func TestWaterPutsOutFire(t *testing.T) {
	w := box(20, 20)
	w.Fill(1, 10, 19, 19, Water)
	w.Fill(5, 9, 15, 10, Fire)
	run(w, 3)
	if w.Count(Fire) > 2 {
		t.Fatalf("fire touching water should go out, %d cells burning", w.Count(Fire))
	}
	if !has(w, Hissed) {
		t.Fatal("fire meeting water should hiss")
	}
}

func TestIceMeltsAndWaterFreezes(t *testing.T) {
	w := box(30, 30)
	w.Fill(5, 20, 25, 29, Ice)
	w.Fill(5, 15, 25, 20, Lava)
	run(w, 300)
	if w.Count(Ice) == 20*9 {
		t.Fatal("ice under lava should melt")
	}

	w = box(10, 10)
	w.Fill(1, 5, 9, 9, Water)
	for i := range w.C {
		if w.C[i].Mat == Water {
			w.C[i].Temp = -60
		}
	}
	run(w, 2)
	if w.Count(Ice) == 0 {
		t.Fatal("very cold water should freeze")
	}
}

func TestWoodBurnsToAsh(t *testing.T) {
	w := box(30, 30)
	w.Fill(10, 15, 20, 29, Wood)
	w.Fill(10, 13, 20, 15, Fire)
	for range 3000 {
		run(w, 1)
		w.Events = w.Events[:0]
	}
	if w.Count(Wood) > 60 {
		t.Fatalf("wood should burn, %d of 140 left", w.Count(Wood))
	}
	if w.Count(Ash) == 0 {
		t.Fatal("burnt wood should leave ash")
	}
}

func TestSteamCondenses(t *testing.T) {
	w := box(20, 40)
	w.Fill(1, 0, 19, 1, Rock)
	w.Fill(5, 30, 15, 35, Steam)
	run(w, 1500)
	if w.Count(Steam) > 0 {
		t.Fatalf("steam should not last, %d left", w.Count(Steam))
	}
	if w.Count(Water) == 0 {
		t.Fatal("some steam should turn back into water")
	}
}

func TestExplosionBreaksByHardness(t *testing.T) {
	w := New(60, 60, 5)
	w.Fill(0, 0, 60, 60, Dirt)
	w.Fill(0, 0, 60, 20, Rock)
	w.Set(30, 28, Ember)
	w.Explode(30, 22, 10, 1)
	if !has(w, Exploded) {
		t.Fatal("an explosion should send an event")
	}
	if w.At(30, 22) == Dirt || w.At(30, 18) == Rock {
		t.Fatal("the middle of the blast should be cleared")
	}
	if w.At(30, 28) != Ember {
		t.Fatal("ember ore should survive a blast")
	}
	if w.At(30, 40) != Dirt || w.At(30, 5) != Rock {
		t.Fatal("things far from the blast should be untouched")
	}
	sand := w.Count(Sand)
	if sand == 0 {
		t.Fatal("broken rock should fall as rubble")
	}
	// A weak burst breaks dirt but not rock.
	w = New(40, 40, 6)
	w.Fill(0, 0, 40, 40, Rock)
	w.Explode(20, 20, 6, 0.3)
	if w.Count(Rock) < 40*40-3 {
		t.Fatalf("a weak blast should hardly scratch rock, %d broken", 40*40-w.Count(Rock))
	}
}

func TestBlastLightsNearbyOil(t *testing.T) {
	w := box(40, 40)
	w.Fill(1, 25, 39, 39, Oil)
	w.Explode(20, 22, 5, 1)
	run(w, 30)
	if w.Count(Fire) == 0 {
		t.Fatal("a blast should set oil alight")
	}
}
