package sound

import "math"

type vkind uint8

const (
	boomV vkind = iota
	hissV
	whooshV
	hurtV
	clinkV
	pickV
	throwV
	bounceV
	freezeV
	escapeV
	wreckV
	screechV
	burstV
	fizzleV
	thudV
	clickV
	drip
	blub
	crack
)

// voiceFor maps a played event to the voice that sounds it.
var voiceFor = [numKinds]vkind{
	Boom: boomV, Hiss: hissV, Whoosh: whooshV, Hurt: hurtV, Clink: clinkV, Pick: pickV,
	Throw: throwV, Bounce: bounceV, Freeze: freezeV, Escape: escapeV, Wreck: wreckV,
	Screech: screechV, Burst: burstV, Fizzle: fizzleV, Thud: thudV, Click: clickV, Drip: drip,
}

// lengths in seconds.
var voiceLen = map[vkind]float64{
	boomV: 2.4, hissV: 0.7, whooshV: 0.5, hurtV: 0.5, clinkV: 0.18, pickV: 0.7, throwV: 0.2,
	bounceV: 0.1, freezeV: 0.3, escapeV: 1.6, wreckV: 2.6, screechV: 0.45, burstV: 1.0,
	fizzleV: 0.7, thudV: 0.3, clickV: 0.04, drip: 0.25, blub: 0.25, crack: 0.04,
}

// voice is one single sound playing.
type voice struct {
	kind             vkind
	pitch, gain, pan float64
	gl, gr           float64
	t, dur           int
	f                svf
	res              [3]resonator
	ph, ph2          float64
	n                brown
	lp               lowpass
}

func (v *voice) init(r *rng) {
	v.dur = int(voiceLen[v.kind] * Rate)
	p := v.pitch
	switch v.kind {
	case hurtV:
		v.res[0].strike(420*p, 0.25)
		v.res[1].strike(1130*p, 0.18)
		v.res[2].strike(2350*p, 0.1)
	case clinkV:
		v.res[0].strike(2400*p, 0.08)
		v.res[1].strike(3900*p, 0.06)
		v.res[2].strike(5600*p, 0.04)
	case bounceV:
		v.res[0].strike(900*p, 0.05)
	case drip:
		v.res[0].strike(1500*p, 0.09)
	case crack:
		v.res[0].strike(2600*p, 0.012)
	case hissV:
		v.f.set(4200*p, 0.7)
	case fizzleV:
		v.f.set(3000*p, 0.8)
	case freezeV:
		v.res[0].strike(5200*p, 0.01)
	case boomV, burstV, wreckV, thudV:
		v.lp.set(260 * p)
	}
}

func env(t, attack, decay float64) float64 {
	if t < attack {
		return t / attack
	}
	return math.Exp(-(t - attack) / decay)
}

// next gives one sample, and whether the voice has finished.
func (v *voice) next(r *rng) (float64, bool) {
	t := float64(v.t) / Rate
	v.t++
	done := v.t >= v.dur
	p := v.pitch
	var s float64
	switch v.kind {
	case boomV, burstV, wreckV:
		// A thump that falls in pitch, a rolling rumble, and a sharp crack.
		f := (38 + 50*math.Exp(-t*7)) * p
		v.ph += f / Rate
		thump := math.Sin(2*math.Pi*v.ph) * env(t, 0.004, 0.35)
		rumble := v.lp.next(v.n.next(r.white())*6) * env(t, 0.01, 0.9)
		crackle := r.white() * env(t, 0.001, 0.025)
		s = thump*0.9 + rumble*0.9 + crackle*0.5
		if v.kind == burstV {
			s *= 0.15
			v.f.set(400+1600*math.Exp(-t*4), 0.8)
			_, b := v.f.next(r.white())
			s += b * env(t, 0.01, 0.25) * 0.5
		}
		if v.kind == wreckV {
			// A falling, gritty wail of the drone giving out.
			v.ph2 += (420*math.Exp(-t*1.4) + 50) / Rate
			saw := 2*(v.ph2-math.Floor(v.ph2)) - 1
			s += math.Tanh(saw*3) * 0.25 * env(t, 0.02, 0.9)
		}
	case hissV:
		_, b := v.f.next(r.white())
		s = b * env(t, 0.012, 0.22)
	case fizzleV:
		v.f.set((3000-2000*t)*p, 0.8)
		_, b := v.f.next(r.white())
		s = b * env(t, 0.005, 0.25) * (0.7 + 0.3*math.Sin(t*90))
	case whooshV, throwV:
		span := 0.4
		if v.kind == throwV {
			span = 0.15
		}
		v.f.set((300+1900*t/span)*p, 1.2)
		_, b := v.f.next(r.white())
		x := t / span
		s = b * math.Sin(math.Pi*math.Min(1, x)) * 0.8
	case hurtV, clinkV, bounceV, drip, crack:
		in := 0.0
		if v.t < 24 {
			in = r.white() * (1 - float64(v.t)/24)
		}
		if v.kind == drip {
			// The drop's note falls as it settles: a bloop.
			v.res[0].strike(1500*p*(1-0.35*math.Min(1, t*8)), 0.09)
			if v.t > 1 {
				in = 0
			} else {
				in = 1
			}
		}
		for i := range v.res {
			s += v.res[i].next(in)
		}
		if v.kind == hurtV {
			s += math.Sin(2*math.Pi*90*t) * env(t, 0.002, 0.08)
		}
		s *= map[vkind]float64{hurtV: 0.35, clinkV: 0.25, bounceV: 2.2, drip: 0.5, crack: 0.5}[v.kind]
	case pickV:
		a := env(t, 0.004, 0.22)
		s = (math.Sin(2*math.Pi*1320*p*t) + 0.6*math.Sin(2*math.Pi*1980*p*t) + 0.25*math.Sin(2*math.Pi*2640*p*t)) * a * 0.35
	case freezeV:
		// Ice crackling: sparse clicks through a high resonator.
		in := 0.0
		if r.float() < 0.004 {
			in = r.white() * 2
		}
		s = v.res[0].next(in) * (1 - t/0.3) * 0.4
	case escapeV:
		// A rising, bell-like arpeggio.
		notes := [4]float64{440, 554.4, 659.3, 880}
		for i, n := range notes {
			on := float64(i) * 0.22
			if t >= on {
				tt := t - on
				s += (math.Sin(2*math.Pi*n*p*tt) + 0.3*math.Sin(2*math.Pi*n*2.01*p*tt)) * env(tt, 0.006, 0.5) * 0.22
			}
		}
	case screechV:
		f := (1450 - 600*t/0.45 + 60*math.Sin(t*70)) * p
		v.ph += f / Rate
		v.ph2 += f * 1.5 / Rate
		s = math.Sin(2*math.Pi*v.ph+2.2*math.Sin(2*math.Pi*v.ph2)) * env(t, 0.02, 0.18) * 0.8
	case thudV:
		f := (80 - 30*math.Min(1, t*6)) * p
		v.ph += f / Rate
		s = (math.Sin(2*math.Pi*v.ph)*env(t, 0.002, 0.07) + v.lp.next(v.n.next(r.white()))*env(t, 0.002, 0.06)) * 0.5
	case clickV:
		s = math.Sin(2*math.Pi*1050*p*t) * env(t, 0.001, 0.012) * 0.3
	case blub:
		f := (120 + 140*math.Min(1, t*5)) * p
		v.ph += f / Rate
		s = math.Sin(2*math.Pi*v.ph) * math.Sin(math.Pi*math.Min(1, t/0.25)) * 0.6
	}
	return s, done
}
