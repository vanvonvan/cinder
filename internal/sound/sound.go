// Package sound makes all of Cinder's sound, live, from noise, resonators and
// simple oscillators. There are no audio files.
//
// Steady sounds (thrusters, the drill, frost, the rumble of lava, fire, the
// cave itself) follow levels the game sets every tick. Single sounds (a
// blast, a hiss, an ember picked up) are played as events.
package sound

import (
	"encoding/binary"
	"math"
	"sync"
)

// Beds are the levels of the steady sounds, each 0 to 1.
type Beds struct {
	Thrust, Drill, Grind, Frost, Lava, Fire float64
}

// Kind is a single sound.
type Kind uint8

const (
	Boom Kind = iota
	Hiss
	Whoosh
	Hurt
	Clink
	Pick
	Throw
	Bounce
	Freeze
	Escape
	Wreck
	Screech
	Burst
	Fizzle
	Thud
	Click // a menu choice
	Drip
	numKinds
)

// Event is one single sound: where it is (pan -1 left to 1 right), how loud,
// and a pitch factor around 1.
type Event struct {
	Kind  Kind
	Pan   float64
	Gain  float64
	Pitch float64
}

const maxVoices = 48

// Engine makes the sound. Its setters are safe to call while it plays.
type Engine struct {
	mu    sync.Mutex
	beds  Beds
	vol   float64
	queue []Event

	r      rng
	cur    Beds
	sm     [6]smooth
	master smooth
	// thruster
	thrN   pink
	thrF   svf
	thrLow lowpass
	// drill
	drillPh float64
	drillF  svf
	grindF  svf
	// frost
	frostF svf
	// lava
	lavaN  brown
	lavaF  svf
	bubble float64
	// fire
	fireF   highpass
	crackle float64
	// the cave's own hum
	humPh     [3]float64
	dripT     float64
	voices    []voice
	limit     float64
	buf       []float32
	noAmbient bool // tests: no cave hum or drips
}

// New makes an engine. The same seed always makes the same sound.
func New(seed uint64) *Engine {
	e := &Engine{r: newRNG(seed), limit: 1}
	for i := range e.sm {
		e.sm[i] = newSmooth(0.06)
	}
	e.master = newSmooth(0.1)
	e.thrF.set(320, 0.9)
	e.thrLow.set(120)
	e.drillF.set(1800, 3)
	e.grindF.set(3200, 1.2)
	e.frostF.set(6500, 0.8)
	e.lavaF.set(90, 0.7)
	e.fireF.set(1500)
	e.dripT = 2
	return e
}

// SetBeds sets the steady sounds' levels.
func (e *Engine) SetBeds(b Beds) {
	e.mu.Lock()
	e.beds = b
	e.mu.Unlock()
}

// SetMaster sets the overall volume, 0 to 1. Zero is silence.
func (e *Engine) SetMaster(v float64) {
	e.mu.Lock()
	e.vol = v
	e.mu.Unlock()
}

// Play queues a single sound.
func (e *Engine) Play(ev Event) {
	e.mu.Lock()
	if len(e.queue) < 64 {
		e.queue = append(e.queue, ev)
	}
	e.mu.Unlock()
}

// Read gives sound as 32-bit float stereo: it lets the engine be the
// speaker's source.
func (e *Engine) Read(p []byte) (int, error) {
	n := len(p) / 8
	if cap(e.buf) < n*2 {
		e.buf = make([]float32, n*2)
	}
	b := e.buf[:n*2]
	e.Render(b)
	for i, v := range b {
		binary.LittleEndian.PutUint32(p[i*4:], math.Float32bits(v))
	}
	return n * 8, nil
}

// Render fills out with interleaved stereo samples.
func (e *Engine) Render(out []float32) {
	e.mu.Lock()
	e.cur = e.beds
	target := e.masterT()
	for _, ev := range e.queue {
		e.start(ev)
	}
	e.queue = e.queue[:0]
	e.mu.Unlock()
	levels := [6]float64{e.cur.Thrust, e.cur.Drill, e.cur.Grind, e.cur.Frost, e.cur.Lava, e.cur.Fire}
	for i := 0; i+1 < len(out); i += 2 {
		var lv [6]float64
		for k := range lv {
			lv[k] = e.sm[k].next(levels[k])
		}
		m := e.master.next(target)
		l, r := e.beds6(lv)
		if !e.noAmbient {
			hl, hr := e.ambient()
			l += hl
			r += hr
		}
		keep := e.voices[:0]
		for vi := range e.voices {
			v := &e.voices[vi]
			s, done := v.next(&e.r)
			l += s * v.gl
			r += s * v.gr
			if !done {
				keep = append(keep, *v)
			}
		}
		e.voices = keep
		l, r = e.limiter(l*m, r*m)
		out[i], out[i+1] = float32(l), float32(r)
	}
}

func (e *Engine) masterT() float64 { return e.vol }

// beds6 makes the steady sounds for one frame.
func (e *Engine) beds6(lv [6]float64) (float64, float64) {
	var l, r float64
	// Thrusters: a breathy roar with a low throb.
	if lv[0] > 0.001 {
		n := e.thrN.next(e.r.white())
		_, band := e.thrF.next(n)
		low := e.thrLow.next(n * 3)
		s := (band*0.5 + low*0.35) * lv[0]
		l += s
		r += s
	}
	// The drill: a whining tone that wavers, and grinding grit.
	if lv[1] > 0.001 {
		e.drillPh += (780 + 60*math.Sin(e.drillPh*0.0007)) / Rate
		saw := 2*(e.drillPh-math.Floor(e.drillPh)) - 1
		_, b := e.drillF.next(saw*0.4 + e.r.white()*0.3)
		s := b * 0.35 * lv[1]
		l += s
		r += s
	}
	if lv[2] > 0.001 {
		_, b := e.grindF.next(e.r.white())
		g := b * lv[2] * 0.45 * (0.6 + 0.4*math.Abs(e.r.white()))
		l += g
		r += g
	}
	// Frost: a cold hiss.
	if lv[3] > 0.001 {
		_, b := e.frostF.next(e.r.white())
		s := b * 0.3 * lv[3]
		l += s * 0.9
		r += s
	}
	// Lava: a deep rumble, with slow bubbles.
	if lv[4] > 0.001 {
		low, _ := e.lavaF.next(e.lavaN.next(e.r.white()))
		s := low * 0.13 * lv[4]
		e.bubble -= 1
		if e.bubble <= 0 {
			e.bubble = Rate * (0.15 + e.r.float()*0.8)
			if e.r.float() < lv[4] {
				e.addVoice(voice{kind: blub, pitch: 0.7 + e.r.float()*0.8, gain: 0.12 * lv[4], pan: e.r.white() * 0.6})
			}
		}
		l += s
		r += s
	}
	// Fire: crackles over a soft rush.
	if lv[5] > 0.001 {
		s := e.fireF.next(e.r.white()) * 0.05 * lv[5]
		e.crackle -= 1
		if e.crackle <= 0 {
			e.crackle = Rate * (0.01 + e.r.float()*0.12/(0.3+lv[5]))
			e.addVoice(voice{kind: crack, pitch: 0.6 + e.r.float()*1.2, gain: 0.3 * lv[5] * e.r.float(), pan: e.r.white() * 0.8})
		}
		l += s
		r += s
	}
	return l, r
}

// ambient is the cave itself: a low, slowly beating hum and the odd drip.
func (e *Engine) ambient() (float64, float64) {
	f := [3]float64{55, 82.4, 110.3}
	var s float64
	for i := range f {
		e.humPh[i] += f[i] / Rate
		s += math.Sin(2*math.Pi*e.humPh[i]) * (0.012 / float64(i+1))
	}
	s *= 0.7 + 0.3*math.Sin(2*math.Pi*e.humPh[0]*0.0021)
	e.dripT -= 1.0 / Rate
	if e.dripT <= 0 {
		e.dripT = 1.5 + e.r.float()*5
		e.addVoice(voice{kind: drip, pitch: 0.8 + e.r.float()*0.6, gain: 0.03 + e.r.float()*0.04, pan: e.r.white() * 0.9})
	}
	return s, s
}

// limiter keeps peaks under 1 smoothly.
func (e *Engine) limiter(l, r float64) (float64, float64) {
	peak := math.Max(math.Abs(l), math.Abs(r))
	want := 1.0
	if peak*e.limit > 0.9 {
		want = 0.9 / peak
	}
	if want < e.limit {
		e.limit = want
	} else {
		e.limit += (want - e.limit) * 0.0005
	}
	return math.Tanh(l * e.limit), math.Tanh(r * e.limit)
}

func (e *Engine) addVoice(v voice) {
	if len(e.voices) >= maxVoices {
		e.voices = e.voices[1:]
	}
	v.gl, v.gr = pan(v.pan)
	v.gl *= v.gain
	v.gr *= v.gain
	v.init(&e.r)
	e.voices = append(e.voices, v)
}

// start turns a played event into a voice.
func (e *Engine) start(ev Event) {
	p := ev.Pitch
	if p == 0 {
		p = 1
	}
	g := ev.Gain
	if g == 0 {
		g = 1
	}
	e.addVoice(voice{kind: voiceFor[ev.Kind], pitch: p, gain: g, pan: math.Max(-1, math.Min(1, ev.Pan))})
}
