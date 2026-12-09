package game

import "math"

// Part is something the shop can improve.
type Part int

const (
	PartHull    Part = iota // more hull, and blasts hurt less
	PartShield              // heat, fire and lava hurt less
	PartDrill               // digs faster and wider
	PartCharges             // carry more charges
	PartFrost               // a bigger frost tank
	PartLamp                // see further
	NumParts
)

// MaxLevel is the highest a part can be improved.
const MaxLevel = 3

// PartInfo describes a part for the shop.
type PartInfo struct {
	Name, Says string
	Base       int // the first level costs this; each next one costs more
}

// Parts lists every part, in shop order.
var Parts = [NumParts]PartInfo{
	PartHull:    {"Hull plating", "More hull, and blasts hurt less", 40},
	PartShield:  {"Heat shield", "Heat, fire and lava hurt less", 45},
	PartDrill:   {"Drill head", "Digs faster and wider", 35},
	PartCharges: {"Charge rack", "Carry two more charges", 30},
	PartFrost:   {"Frost tank", "Spray frost for longer", 30},
	PartLamp:    {"Lamp", "See further into the dark", 25},
}

// Upgrades are the levels bought so far.
type Upgrades struct {
	Hull, Shield, Drill, Charges, Frost, Lamp int
}

// Level gives a part's level.
func (u *Upgrades) Level(p Part) int {
	switch p {
	case PartHull:
		return u.Hull
	case PartShield:
		return u.Shield
	case PartDrill:
		return u.Drill
	case PartCharges:
		return u.Charges
	case PartFrost:
		return u.Frost
	case PartLamp:
		return u.Lamp
	}
	return 0
}

func (u *Upgrades) raise(p Part) {
	switch p {
	case PartHull:
		u.Hull++
	case PartShield:
		u.Shield++
	case PartDrill:
		u.Drill++
	case PartCharges:
		u.Charges++
	case PartFrost:
		u.Frost++
	case PartLamp:
		u.Lamp++
	}
}

// What the parts do.
func (u *Upgrades) MaxHull() float64    { return 100 + 30*float64(u.Hull) }
func (u *Upgrades) Armour() float64     { return 1 - 0.15*float64(u.Hull) }
func (u *Upgrades) HeatFactor() float64 { return 1 - 0.2*float64(u.Shield) }
func (u *Upgrades) MaxCharges() int     { return 3 + 2*u.Charges }
func (u *Upgrades) MaxFrost() float64   { return 150 + 110*float64(u.Frost) }
func (u *Upgrades) LampRange() float64  { return 1 + 0.3*float64(u.Lamp) }

// Cost of the next level of p, or 0 when it is at the top.
func (r *Run) Cost(p Part) int {
	l := r.Up.Level(p)
	if l >= MaxLevel || p < 0 || p >= NumParts {
		return 0
	}
	return Parts[p].Base * (l + 1)
}

// Buy improves p if the bank holds enough embers. It reports whether it did.
func (r *Run) Buy(p Part) bool {
	if r.State != Cleared {
		return false
	}
	c := r.Cost(p)
	if c == 0 || c > r.Embers {
		return false
	}
	r.Embers -= c
	before := r.Up.MaxHull()
	r.Up.raise(p)
	if p == PartHull {
		r.Drone.MaxHull = r.Up.MaxHull()
		r.Drone.Hull += r.Up.MaxHull() - before // new plating comes whole
	}
	return true
}

// RepairCost is what mending the whole hull costs: an ember for every 3
// points missing.
func (r *Run) RepairCost() int {
	missing := r.Drone.MaxHull - r.Drone.Hull
	return int(math.Ceil(missing / 3))
}

// Repair mends as much of the hull as the bank pays for.
func (r *Run) Repair() bool {
	if r.State != Cleared || r.Drone.Hull >= r.Drone.MaxHull || r.Embers == 0 {
		return false
	}
	pay := min(r.Embers, r.RepairCost())
	r.Embers -= pay
	r.Drone.Hull = min(r.Drone.MaxHull, r.Drone.Hull+float64(pay)*3)
	return true
}
