package progress

import "fmt"

// Family is a weapon family: the job a weapon does in a party. A family
// has the armour line of its kind (gear.Line), and a party brings at most
// one weapon of each. Levels, picks and the fighting bar are not a
// family's but a weapon Type's.
type Family int

const (
	Melee Family = iota
	Ranged
	Magic
	Support
	// Families is how many there are.
	Families
)

// familyIDs are the families' ids, in Family order.
var familyIDs = [Families]string{"melee", "ranged", "magic", "support"}

// ID gives a family's id, or "" for none.
func (f Family) ID() string {
	if f < 0 || f >= Families {
		return ""
	}
	return familyIDs[f]
}

// Basic gives a family's basic weapon type: the one every keeper may learn
// from Pip.
func (f Family) Basic() Type { return Type(f) }

// Type is a weapon type: the Sword & Shield, the Bow and so on. A keeper's
// weapon levels, Twists and fighting bar are a type's. Its number is saved
// and sent: every type the design has is in the list already, in the order
// they are built, and a new one goes at the end.
type Type int

const (
	SwordShield Type = iota
	Bow
	FireStaff
	EmberCenser
	HerbSatchel // the first that a quest brings (#468)
	// Planned (#469), in the order of their quests.
	FrostStaff
	GreatAxe
	WarDrum
	Sling
	WardingBell
	TwinDaggers
	ThrowingAxes
	Crossbow
	StoneWand
	StormRod
	Spear
	// AllTypes is how many types there are, built and planned.
	AllTypes
)

// Types is how many types are built: the first of the list. The rest are
// planned: they have a number, an id and a family, so that a quest may name
// one, but no keeper has one. To build the next, move Types past it, and
// add it to data/progress/progress.json and data/weapons/weapons.json. The
// saved record needs no new form for it (Character.Append).
const Types = HerbSatchel + 1

// NoWeapon is the Type of empty hands: a keeper who has no weapon yet
// (#466). It is never an index.
const NoWeapon Type = -1

// Basics is how many basic types there are: the first of the list, one of
// each family, which every keeper of a world from before quests has.
const Basics = 4

// types are each type's id and family, in Type order.
var types = [AllTypes]struct {
	id     string
	family Family
}{
	SwordShield:  {"sword_shield", Melee},
	Bow:          {"bow", Ranged},
	FireStaff:    {"fire_staff", Magic},
	EmberCenser:  {"ember_censer", Support},
	HerbSatchel:  {"herb_satchel", Support},
	FrostStaff:   {"frost_staff", Magic},
	GreatAxe:     {"great_axe", Melee},
	WarDrum:      {"war_drum", Support},
	Sling:        {"sling", Ranged},
	WardingBell:  {"warding_bell", Support},
	TwinDaggers:  {"twin_daggers", Melee},
	ThrowingAxes: {"throwing_axes", Ranged},
	Crossbow:     {"crossbow", Ranged},
	StoneWand:    {"stone_wand", Magic},
	StormRod:     {"storm_rod", Magic},
	Spear:        {"spear", Melee},
}

// ID gives a type's id, as the data files name it.
func (t Type) ID() string {
	if t < 0 || t >= AllTypes {
		return fmt.Sprintf("type(%d)", int(t))
	}
	return types[t].id
}

// Family gives a type's family, and false for NoWeapon and a number that
// is no type.
func (t Type) Family() (Family, bool) {
	if t < 0 || t >= AllTypes {
		return 0, false
	}
	return types[t].family, true
}

// Built says whether a type is in the game: not planned, and not NoWeapon.
func (t Type) Built() bool { return t >= 0 && t < Types }

// TypeByID gives the type of an id, built or planned, and false for none.
func TypeByID(id string) (Type, bool) {
	for t, d := range types {
		if d.id == id {
			return Type(t), true
		}
	}
	return NoWeapon, false
}
