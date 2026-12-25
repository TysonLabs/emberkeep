package server

import (
	"os"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// TestMain has every test's server start from a copy of a world made once
// for its land, instead of generating the land again (#439): the same
// seed and players always give the same world (TestANewServer checks a
// server's world against a fresh one). Each server gets a copy of its
// own, so a test that changes its world changes no other test's.
func TestMain(m *testing.M) {
	generate = madeLand
	planBlocks = func(l worldgen.Land) *world.World { return madeLand(l.KeepPlan()) }
	os.Exit(m.Run())
}

var (
	madeMu sync.Mutex
	made   = map[worldgen.Land]*sync.Once{}
	worlds sync.Map // worldgen.Land → *world.World, never changed once stored
)

func madeLand(l worldgen.Land) *world.World {
	madeMu.Lock()
	once := made[l]
	if once == nil {
		once = new(sync.Once)
		made[l] = once
	}
	madeMu.Unlock()
	once.Do(func() { worlds.Store(l, l.Generate()) })
	w, _ := worlds.Load(l)
	return w.(*world.World).Clone()
}
