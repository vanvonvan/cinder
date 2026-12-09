package sound

import (
	"math"
	"testing"
)

// loud renders seconds of sound and returns its RMS and peak.
func loud(e *Engine, seconds float64) (rms, peak float64) {
	buf := make([]float32, int(seconds*Rate)*2)
	e.Render(buf)
	var sum float64
	for _, v := range buf {
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return math.NaN(), math.NaN()
		}
		sum += f * f
		peak = math.Max(peak, math.Abs(f))
	}
	return math.Sqrt(sum / float64(len(buf))), peak
}

func quiet() *Engine {
	e := New(1)
	e.noAmbient = true
	e.SetMaster(1)
	loud(e, 0.5) // let the master volume settle
	return e
}

func TestSilentUntilAsked(t *testing.T) {
	e := quiet()
	if rms, _ := loud(e, 0.5); rms > 1e-6 {
		t.Fatalf("no beds and no events should be silent, rms %g", rms)
	}
	e = New(1)
	e.SetMaster(0)
	e.SetBeds(Beds{Thrust: 1, Lava: 1})
	e.Play(Event{Kind: Boom})
	if rms, _ := loud(e, 0.5); rms > 1e-4 {
		t.Fatalf("master at zero should be silent, rms %g", rms)
	}
}

func TestEveryBedSounds(t *testing.T) {
	for i, b := range []Beds{{Thrust: 1}, {Drill: 1}, {Grind: 1}, {Frost: 1}, {Lava: 1}, {Fire: 1}} {
		e := quiet()
		e.SetBeds(b)
		rms, peak := loud(e, 1)
		if rms < 0.003 {
			t.Errorf("bed %d is too quiet: rms %.4f", i, rms)
		}
		if peak > 1 {
			t.Errorf("bed %d clips", i)
		}
	}
}

func TestEveryEventSounds(t *testing.T) {
	for k := Kind(0); k < numKinds; k++ {
		e := quiet()
		e.Play(Event{Kind: k, Gain: 1, Pitch: 1})
		rms, peak := loud(e, 0.3)
		if math.IsNaN(rms) {
			t.Fatalf("event %d made a broken sample", k)
		}
		if peak < 0.01 {
			t.Errorf("event %d is silent (peak %.4f)", k, peak)
		}
		if voiceLen[voiceFor[k]] == 0 {
			t.Errorf("event %d has no length", k)
		}
	}
}

func TestVoicesEnd(t *testing.T) {
	e := quiet()
	e.Play(Event{Kind: Boom})
	e.Play(Event{Kind: Pick})
	loud(e, 3)
	if len(e.voices) != 0 {
		t.Fatalf("all voices should finish, %d left", len(e.voices))
	}
}

func TestPanning(t *testing.T) {
	e := quiet()
	e.Play(Event{Kind: Hurt, Pan: -1})
	buf := make([]float32, Rate/4*2)
	e.Render(buf)
	var l, r float64
	for i := 0; i < len(buf); i += 2 {
		l += math.Abs(float64(buf[i]))
		r += math.Abs(float64(buf[i+1]))
	}
	if l < r*4 {
		t.Fatalf("a sound panned left should be in the left ear: left %.2f, right %.2f", l, r)
	}
}

func TestBigBlastsDontClip(t *testing.T) {
	e := quiet()
	e.SetBeds(Beds{Thrust: 1, Drill: 1, Grind: 1, Lava: 1, Fire: 1})
	for range 20 {
		e.Play(Event{Kind: Boom, Gain: 2})
	}
	if _, peak := loud(e, 2); peak > 1 {
		t.Fatalf("the limiter should keep peaks under 1, got %.3f", peak)
	}
}

func TestTooManyVoices(t *testing.T) {
	e := quiet()
	for range 200 {
		e.Play(Event{Kind: Pick})
	}
	loud(e, 0.01)
	if len(e.voices) > maxVoices {
		t.Fatalf("voices should be capped at %d, got %d", maxVoices, len(e.voices))
	}
}

func TestReadGivesFloatStereo(t *testing.T) {
	e := New(2)
	e.SetMaster(1)
	p := make([]byte, 800)
	n, err := e.Read(p)
	if err != nil || n != 800 {
		t.Fatalf("Read should fill the buffer: %d, %v", n, err)
	}
}

func TestCaveHums(t *testing.T) {
	e := New(3)
	e.SetMaster(1)
	if rms, _ := loud(e, 6); rms < 0.002 {
		t.Fatalf("the cave should have a faint sound of its own, rms %.4f", rms)
	}
}

func BenchmarkBusySecond(b *testing.B) {
	e := New(1)
	e.SetMaster(1)
	e.SetBeds(Beds{Thrust: 1, Drill: 1, Grind: 0.5, Lava: 0.7, Fire: 0.5})
	buf := make([]float32, Rate*2)
	for range b.N {
		for range 10 {
			e.Play(Event{Kind: Hiss})
		}
		e.Render(buf)
	}
}
