package worldgen

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestEveryPlayerCanHaveCustomBlocks(t *testing.T) {
	if world.CustomOwners != MaxPlayers {
		t.Errorf("custom blocks are for %d owners, a land has %d players", world.CustomOwners, MaxPlayers)
	}
}
