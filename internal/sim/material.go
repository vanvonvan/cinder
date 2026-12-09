// Package sim is the living matter of the cave: a grid of cells, each one a
// material with a temperature, moved and changed one step at a time.
package sim

// Mat is a material.
type Mat uint8

const (
	Empty Mat = iota
	Rock      // the cave itself: only charges break it
	Dirt      // diggable earth that stays where it is
	Sand      // falls and piles up
	Water     // flows
	Oil       // flows, floats on water, burns
	Lava      // a slow, very hot liquid
	Stone     // lava cooled by water: hard and glassy
	Ice       // melts near heat
	Steam     // rises and turns back into water as it cools
	Gas       // rises, and explodes when lit
	Fire      // burns briefly and spreads
	Smoke     // drifts up and fades
	Wood      // old roots: burn
	Ember     // glowing ore, what you came for
	Ash       // what burnt things leave: a light powder
	Moss      // glows a cool blue-green, and burns
	numMats
)

// Kind says how a material moves.
type Kind uint8

const (
	Static Kind = iota // stays put
	Powder             // falls, slides off slopes
	Liquid             // falls and spreads sideways
	Vapour             // rises and spreads sideways
	Blank              // empty space
)

// Props are what a material is like.
type Props struct {
	Name     string
	Kind     Kind
	Density  float32 // heavier things sink through lighter fluids
	Spread   int     // how far a liquid or vapour may run sideways in one step
	Diggable bool    // the drill can remove it
	Conduct  float32 // how quickly it shares heat, 0 to 1
	// Heat behaviour: 0 means none.
	Ignite   float32 // catches fire at this temperature
	Melt     float32 // turns into MeltTo at or above this temperature
	MeltTo   Mat
	Freeze   float32 // turns into FreezeTo at or below this temperature
	FreezeTo Mat
	Heat     float32 // a temperature it keeps itself at (lava, fire), or 0
	Life     uint8   // vapours and fire live this many steps on average, 0 = forever
	Glow     float32 // light it gives out, 0 to 1
	Hard     float32 // how much a blast needs to break it, 0 to 1; above 1 it never breaks
}

// Table of every material, indexed by Mat.
var Table = [numMats]Props{
	Empty: {Name: "air", Kind: Blank, Conduct: 0.02},
	Rock:  {Name: "rock", Kind: Static, Density: 100, Conduct: 0.05, Hard: 0.55},
	Dirt:  {Name: "dirt", Kind: Static, Density: 100, Diggable: true, Conduct: 0.04, Hard: 0.15},
	Sand:  {Name: "sand", Kind: Powder, Density: 16, Diggable: true, Conduct: 0.05, Melt: 1400, MeltTo: Lava, Hard: 0.05},
	Water: {Name: "water", Kind: Liquid, Density: 10, Spread: 5, Conduct: 0.25,
		Melt: 100, MeltTo: Steam, Freeze: -5, FreezeTo: Ice},
	Oil: {Name: "oil", Kind: Liquid, Density: 8, Spread: 3, Conduct: 0.1, Ignite: 220},
	Lava: {Name: "lava", Kind: Liquid, Density: 14, Spread: 1, Conduct: 0.2,
		Heat: 1200, Freeze: 700, FreezeTo: Stone, Glow: 1},
	Stone: {Name: "obsidian", Kind: Static, Density: 100, Conduct: 0.1, Melt: 1100, MeltTo: Lava, Hard: 0.75},
	Ice: {Name: "ice", Kind: Static, Density: 100, Diggable: true, Conduct: 0.2,
		Melt: 2, MeltTo: Water, Hard: 0.25},
	Steam: {Name: "steam", Kind: Vapour, Density: 0.6, Spread: 3, Conduct: 0.1,
		Freeze: 60, FreezeTo: Water, Life: 240},
	Gas: {Name: "gas", Kind: Vapour, Density: 0.8, Spread: 2, Conduct: 0.05, Ignite: 150, Life: 0},
	Fire: {Name: "fire", Kind: Vapour, Density: 0.3, Spread: 1, Conduct: 0.6, Heat: 900,
		Life: 22, Glow: 0.9},
	Smoke: {Name: "smoke", Kind: Vapour, Density: 0.5, Spread: 2, Conduct: 0.02, Life: 120},
	Wood:  {Name: "wood", Kind: Static, Density: 100, Diggable: true, Conduct: 0.08, Ignite: 300, Hard: 0.25},
	Ember: {Name: "ember", Kind: Static, Density: 100, Diggable: true, Conduct: 0.05, Glow: 0.55, Hard: 2},
	Moss:  {Name: "glow moss", Kind: Static, Density: 100, Diggable: true, Conduct: 0.05, Ignite: 260, Glow: 0.4, Hard: 0.1},
	Ash:   {Name: "ash", Kind: Powder, Density: 6, Diggable: true, Conduct: 0.03, Hard: 0.01},
}

// P returns the properties of m.
func (m Mat) P() *Props { return &Table[m] }

// Fluid is true for things that others can sink or rise through.
func (m Mat) Fluid() bool { k := Table[m].Kind; return k == Liquid || k == Vapour || k == Blank }

// Solid is true for things the drone can't pass: anything not fluid.
func (m Mat) Solid() bool { return !m.Fluid() }

func (m Mat) String() string {
	if int(m) < len(Table) {
		return Table[m].Name
	}
	return "?"
}

// Ambient is the temperature cells drift back to.
const Ambient = 20
