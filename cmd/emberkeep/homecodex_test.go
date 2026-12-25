package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// codexIn opens the Codex in a land.
func codexIn(l worldgen.Land) *game {
	g := newGame(l, new(world.World), ownX+0.5, ownZ+0.5)
	g.openCodex()
	return g
}

// The Codex of a Home world (#549) has no page that only the giant Keep
// could give: neither shown, counted nor found by a search, and every page
// it has can be found. An Old world's is the whole book, as it was.
func TestTheCodexOfAHomeWorldCanBeFilled(t *testing.T) {
	const secrets = "keep_secrets"
	old := codexIn(worldgen.FreshOld(7, 4))
	if v := &old.menu.codex; v.shown() != codexBook || !slices.ContainsFunc(v.shown().Categories, func(c *codex.Category) bool { return c.ID == secrets && len(c.Entries) == 15 }) {
		t.Error("an Old world's Codex is not the whole book")
	}

	g := codexIn(worldgen.FreshHome(7, 4))
	home := g.menu.codex.shown()
	if len(home.Categories) != len(codexBook.Categories)-1 {
		t.Errorf("a Home world's Codex has %d categories of %d", len(home.Categories), len(codexBook.Categories))
	}
	end := dungeon.Built().End
	foes := map[string]bool{"seedling": end.Boss.Seedlings > 0}
	for _, d := range append(slices.Clone(dungeon.Built().Dungeons), &end.Dungeon) {
		for _, r := range d.Rooms {
			for _, f := range r.Foes {
				foes[f.Kind] = true
			}
		}
	}
	found := codex.Found{}
	for _, c := range home.Categories {
		for _, e := range c.Entries {
			if e.Unlock.Type == codex.FindSecret {
				t.Errorf("%s is found only in the giant Keep", e.ID)
			}
			if e.Echo != nil && !foes[e.Echo.Creature] {
				t.Errorf("%s is learned from %s, which is in no dungeon", e.ID, e.Echo.Creature)
			}
			for _, id := range e.SeeAlso {
				if home.Entry(id) == nil {
					t.Errorf("%s links to %s, which this Codex has not", e.ID, id)
				}
			}
			found[e.ID] = true
		}
		if n, all := c.Count(found); n != all {
			t.Errorf("with all its pages found, %s reads %d / %d", c.ID, n, all)
		}
	}

	// A keeper who has found a room in an Old world does not find its page by
	// a search here.
	for _, c := range codexBook.Categories {
		if c.ID != secrets {
			continue
		}
		e := c.Entries[0]
		f := codex.Found{e.ID: true}
		if len(codexBook.Search(f, e.Name)) == 0 {
			t.Fatalf("the whole book does not find %q", e.Name)
		}
		if got := home.Search(f, e.Name); len(got) != 0 {
			t.Errorf("a search for %q finds %s", e.Name, got[0].ID)
		}
	}
}

// The board's words in an Old world are as they were, and in a Home world
// they name no place of the giant Keep.
func TestTheBoardsWordsByLand(t *testing.T) {
	groups, where := boardWords(worldgen.FreshOld(7, 4))
	if !slices.Equal(groups, []string{"Near the Hearthyard", "The middle wards", "High in the Keep"}) ||
		where != "Take and claim bounties at the quest board in the Keep's Hearthyard." {
		t.Errorf("an Old world's board reads %q, %q", groups, where)
	}
	_, b := keepLootRules()
	groups, where = boardWords(worldgen.FreshHome(7, 4))
	if len(groups) != b.Groups {
		t.Errorf("%d group words for %d groups", len(groups), b.Groups)
	}
	for _, s := range append(slices.Clone(groups), where) {
		for _, no := range []string{"Keep", "ward", "Hearthyard"} {
			if strings.Contains(s, no) {
				t.Errorf("a Home world's board reads %q", s)
			}
		}
	}
}

// The quest board by the Central Hearth of a Home world opens as the
// Hearthyard's does, and only near it.
func TestTheHomeBoardIsReached(t *testing.T) {
	g := codexIn(worldgen.FreshHome(7, 4))
	x, y, z, _, ok := g.land.KeepBoard()
	if !ok {
		t.Fatal("a Home land has no quest board")
	}
	g.player.Pos = [3]float64{float64(x) + 2.5, float64(y), float64(z) + 0.5}
	if !g.atBoard() {
		t.Error("beside the board the game does not offer it")
	}
	g.player.Pos[0] += 40
	if g.atBoard() {
		t.Error("40 blocks from the board the game offers it")
	}
}

// The tracker names each Home bounty by its zone or its creature.
func TestAHomeBountysShortGoal(t *testing.T) {
	_, b := keepLootRules()
	for id, want := range map[string]string{"meadow_sprouts": "Sproutlings", "elder_owlbear": "Elder owlbear"} {
		if bt, _ := b.Bounty(id); shortGoal(bt) != want {
			t.Errorf("%s reads %q, want %q", id, shortGoal(bt), want)
		}
	}
	for _, bt := range b.Home {
		if s := shortGoal(bt); s == "" || s == bt.Text {
			t.Errorf("%s has no short goal: %q", bt.ID, s)
		}
	}
	if bt, _ := b.Bounty("bog_sweep"); shortGoal(bt) != landZoneName("bubbling_bog") {
		t.Errorf("bog_sweep reads %q", shortGoal(bt))
	}
}
