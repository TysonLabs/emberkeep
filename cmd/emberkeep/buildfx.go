package main

import "github.com/TysonLabs/emberkeep/internal/world"

// The feedback of a place or a break: an arm swing, the bits of a break and
// the pop of a place (#280, decisions 4 and 5). work calls buildFeedback
// once for each edit the player makes, right after the game's own copy of
// the world has changed.

// buildEdit is the kind of edit the player made.
type buildEdit int

const (
	buildPlace buildEdit = iota // blocks were placed
	buildBreak                  // blocks were broken
)

// buildFeedback shows that an edit was made. cells are the cells that
// changed, in the edit's order. block is the block placed, or for a break
// the block that was aimed at, as it was before the break.
func (g *game) buildFeedback(kind buildEdit, cells [][3]int, block world.BlockID) {}
