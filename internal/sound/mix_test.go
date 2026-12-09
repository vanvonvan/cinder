package sound

import "testing"

// TestMixLevels prints how loud each sound is, to balance the mix by numbers.
func TestMixLevels(t *testing.T) {
	if !testing.Verbose() {
		t.Skip("run with -v to see the levels")
	}
	names := []string{"thrust", "drill", "grind", "frost", "lava", "fire"}
	for i, b := range []Beds{{Thrust: 1}, {Drill: 1}, {Grind: 1}, {Frost: 1}, {Lava: 1}, {Fire: 1}} {
		e := quiet()
		e.SetBeds(b)
		rms, peak := loud(e, 2)
		t.Logf("bed %-8s rms %.3f peak %.3f", names[i], rms, peak)
	}
	for k := Kind(0); k < numKinds; k++ {
		e := quiet()
		e.Play(Event{Kind: k})
		rms, peak := loud(e, voiceLen[voiceFor[k]])
		t.Logf("event %2d rms %.3f peak %.3f", k, rms, peak)
	}
	e := New(1)
	e.SetMaster(1)
	rms, peak := loud(e, 8)
	t.Logf("cave hum rms %.4f peak %.3f", rms, peak)
}
