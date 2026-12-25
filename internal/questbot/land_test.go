package questbot

import (
	"sync"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

var (
	madeMu sync.Mutex
	made   = map[worldgen.Land]func() *world.World{}
)

// MadeLand gives a server a copy of its own of a world made once for its
// land, as the tests of internal/server do: the same seed and players always
// give the same world, and making it is most of the time of a short quest.
// The Keep a Home land's set pieces are cut from is made with it: the server
// makes it beside the game, and a robot's minutes pass in less time than that.
func MadeLand(l worldgen.Land) *world.World {
	if !l.HasKeep() {
		MadeLand(l.KeepPlan())
	}
	madeMu.Lock()
	once := made[l]
	if once == nil {
		once = sync.OnceValue(l.Generate)
		made[l] = once
	}
	madeMu.Unlock()
	return once().Clone()
}
