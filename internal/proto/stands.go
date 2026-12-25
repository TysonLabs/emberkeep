package proto

import (
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Armour stands (#604): a fitting on a keeper's land, that shows gear of
// theirs (gear.Stand).

// StandDo is what a StandAct does.
type StandDo int

const (
	StandShow  StandDo = iota // put Piece on the stand
	StandTake                 // take Piece off it
	StandClear                // take everything off it
	// StandDos is how many there are.
	StandDos
)

// StandAct asks to change what is on a stand on the asker's own land. The
// answer is a Gear with ActStand, as to every gear request.
type StandAct struct {
	Do    StandDo
	At    gear.Place
	Piece uint32
}

// Stand tells a game what a stand of keeper Who's shows, whatever world its
// player is in: for each stand with gear on when they join, and when one
// changes. One with no Gear and no Weapon is bare. A stand that is gone is told
// of as bare.
type Stand struct {
	Who  int
	At   gear.Place
	Gear [loot.Slots]gear.Shown
	// Weapon is the type of the weapon on it, NoWeapon for none.
	Weapon progress.Type
}

func (StandAct) request() {}
func (Stand) event()      {}
