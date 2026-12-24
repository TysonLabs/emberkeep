package detail

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// keptPlain is a place that dresses its stone and keeps its sand plain.
type keptPlain struct{ only }

func (k keptPlain) Plain(c *Context) bool { return c.Block == world.Sand }

// asReg runs a test on a registry of its own.
func asReg(t *testing.T) {
	t.Helper()
	registry.Lock()
	names, byBlock, places, realms := registry.names, registry.byBlock, registry.places, registry.realms
	registry.names, registry.byBlock, registry.places, registry.realms = map[string]bool{}, map[world.BlockID]Recipe{}, nil, nil
	registry.Unlock()
	t.Cleanup(func() {
		registry.Lock()
		defer registry.Unlock()
		registry.names, registry.byBlock, registry.places, registry.realms = names, byBlock, places, realms
	})
}

// TestAPlaceKeepsBlocksPlain: a block that a place says stays plain is
// dressed by nobody, neither by its type's recipe nor by a later place;
// outside the box its type's recipe has it as ever.
func TestAPlaceKeepsBlocksPlain(t *testing.T) {
	w := floor(world.Sand)
	o := floorCell.Origin()
	hi := [3]int{o[0] + 4, o[1] + 1, o[2] + 4}
	w.Set(o[0]+1, o[1], o[2]+1, world.Stone)
	first := keptPlain{only{full{"first", testRed}, o, hi, world.Stone}}
	later := only{full{"later", testRed}, o, hi, world.Sand}
	s := NewSetOf(map[world.BlockID]Recipe{world.Sand: full{"sand", Stone}, world.Stone: full{"stone", Stone}}, first, later)
	for _, c := range []struct {
		x, z int
		want string
	}{{1, 1, "first"}, {2, 2, ""}, {6, 6, "sand"}} {
		got := ""
		r, _ := s.For(w, o[0]+c.x, o[1], o[2]+c.z)
		if r != nil {
			got = r.Name()
		}
		if got != c.want {
			t.Errorf("the block at %d, %d has recipe %q, want %q", c.x, c.z, got, c.want)
		}
		if dressed := s.Dressing(w, o[0]+c.x, o[1], o[2]+c.z) != NotDressed; dressed != (c.want != "") {
			t.Errorf("the block at %d, %d: dressed %v", c.x, c.z, dressed)
		}
	}
	if m := Build(w, Inputs{Set: s}, floorCell, Fine); m.Blocks != CellSize*CellSize-15 {
		t.Errorf("%d blocks of the cell are dressed, want all but the 15 kept plain", m.Blocks)
	}
	// Keeping a block plain is owning it.
	if got := s.Claimers(w, o[0]+2, o[1], o[2]+2); len(got) != 2 {
		t.Errorf("the plain block's claimers are %v, want both places", got)
	}
}

// TestPlainReadsOnlyWhatClaimsMay: Plain splits a chunk's faces, as
// Claims does, so it may not read a diagonal.
func TestPlainReadsOnlyWhatClaimsMay(t *testing.T) {
	w := floor(world.Stone)
	o := floorCell.Origin()
	defer func() {
		if recover() == nil {
			t.Error("Plain read a block on a diagonal and was not stopped")
		}
	}()
	NewSetOf(nil, nosyPlain{only{full{"nosy", testRed}, o, [3]int{o[0] + 4, o[1] + 1, o[2] + 4}, world.Stone}}).For(w, o[0]+1, o[1], o[2]+1)
}

type nosyPlain struct{ only }

func (nosyPlain) Plain(c *Context) bool { return c.At(1, 1, 0) == world.Air }

// TestARealmHasItsOwnPlaces: a world that is not the land gets the places
// registered for its realm, made from its own blocks, and no other's; and
// it has the block types' recipes as the land does.
func TestARealmHasItsOwnPlaces(t *testing.T) {
	asReg(t)
	w := floor(world.Stone)
	o := floorCell.Origin()
	RegisterBlock(full{"planks", Plank}, world.Planks)
	RegisterPlace("house", func(Site) []Place {
		return []Place{only{full{"house", testRed}, o, [3]int{o[0] + 1, o[1] + 1, o[2] + 1}, world.Stone}}
	})
	made := 0
	at := func(name string) func(*world.World) []Place {
		return func(got *world.World) []Place {
			made++
			if got != w {
				t.Errorf("%s was handed another world", name)
			}
			Registered() // a maker may ask the registry: it is not locked
			if got.At(o[0], o[1], o[2]) != world.Stone {
				return nil
			}
			return []Place{only{full{name, testRed}, o, [3]int{o[0] + 4, o[1] + 1, o[2] + 4}, world.Stone}}
		}
	}
	RegisterRealm("b_grounds", RealmGrounds, at("b_grounds"))
	RegisterRealm("a_grounds", RealmGrounds, at("a_grounds"))
	RegisterRealm("rooms", RealmDungeon, at("rooms"))
	for _, c := range []struct {
		realm Realm
		want  []string
	}{
		{RealmLand, []string{"house"}},
		{RealmGrounds, []string{"a_grounds", "b_grounds"}},
		{RealmDungeon, []string{"rooms"}},
		{RealmWorkshop, nil},
		{RealmOther, nil},
	} {
		made = 0
		s := NewSetFor(c.realm, w, &Site{})
		var got []string
		for _, p := range s.Places() {
			got = append(got, p.Name())
		}
		if len(got) != len(c.want) {
			t.Errorf("realm %d has the places %v, want %v", c.realm, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("realm %d has the places %v, want %v", c.realm, got, c.want)
			}
		}
		if s.byBlock[world.Planks] == nil {
			t.Errorf("realm %d has no recipe for planks", c.realm)
		}
		if want := len(c.want); c.realm != RealmLand && made != want {
			t.Errorf("realm %d ran %d makers, want %d", c.realm, made, want)
		}
	}
	for _, r := range []Realm{RealmLand, RealmOther} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("RegisterRealm took realm %d", r)
				}
			}()
			RegisterRealm("wrong", r, at("wrong"))
		}()
	}
}
