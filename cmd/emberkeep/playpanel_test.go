package main

import (
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// panelOn gives a panel on the plainest scene.
func panelOn(t *testing.T) *playPanel {
	t.Helper()
	s := playtest.Scene{Version: playtest.Version, ID: "try", Name: "Try", Do: "Try it.", Level: 6, Weapons: []playtest.Weapon{{ID: builtWeapons()[0]}}}
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	return &playPanel{first: s, draft: s.Clone(), have: true}
}

// panelGood fails when the scene is one the server would refuse.
func panelGood(t *testing.T, p *playPanel, what string) {
	t.Helper()
	if err := p.draft.Check(); err != nil {
		t.Errorf("%s: %v", what, err)
	}
}

// panelWorld makes this a playtest world for a test.
func panelWorld(t *testing.T) {
	t.Helper()
	was, addr := playtestServer, joinAddr
	playtestServer, joinAddr = new(server.Server), ""
	t.Cleanup(func() { playtestServer, joinAddr = was, addr })
}

func TestPanelOpensOnlyInAPlaytestWorld(t *testing.T) {
	press := func(g *game, key int32) { g.playtestKeys(func(k int32) bool { return k == key }) }
	g, _ := sparrer()
	was := playtestServer
	playtestServer = nil
	defer func() { playtestServer = was }()
	press(g, panelKey)
	g.openPanel()
	if g.rpg.open != rpgNone || g.rowShown(rowPlaytest) {
		t.Fatal("the panel is in an ordinary world")
	}
	panelWorld(t)
	joinAddr = "friend.example:7777"
	press(g, panelKey)
	if g.rpg.open != rpgNone || g.rowShown(rowPlaytest) {
		t.Fatal("the panel is in a world joined over a network")
	}
	joinAddr = ""
	press(g, panelKey)
	if g.rpg.open != rpgPlaytest || !g.rowShown(rowPlaytest) || !g.inMenu() {
		t.Fatal("the panel does not open in a playtest world")
	}
	g.panel.name.Focus()
	press(g, panelKey)
	if g.rpg.open != rpgPlaytest {
		t.Error("a key worked while a name was typed")
	}
	g.panel.name.Stop()
	press(g, panelKey)
	if g.rpg.open != rpgNone {
		t.Error("its key does not close it")
	}
	// From the game menu: the click that chose the row is not one on the panel.
	g.escape()
	g.choose(rowPlaytest)
	if g.menu.open || g.rpg.open != rpgPlaytest || g.rpgDraws() || !g.rpgDraws() {
		t.Error("the game menu's row does not open the panel a frame later")
	}
}

func TestPanelKeysAreItsOwn(t *testing.T) {
	keys := []int32{panelKey, levelDownKey, levelUpKey}
	for _, k := range keys {
		for _, other := range []int32{gearSetKey, rl.KeyF3, rl.KeyF5, rl.KeyF9, rl.KeyF11} {
			if k == other {
				t.Errorf("key %d is taken", k)
			}
		}
	}
}

func TestPanelWeaponsPicksAndBarStayGood(t *testing.T) {
	for _, id := range builtWeapons() {
		p := panelOn(t)
		p.setLevel(progress.MaxLevel)
		p.hold(id)
		if p.draft.Weapons[0].ID != id {
			t.Fatalf("%s is not in hand", id)
		}
		for at := range progress.Perks + 1 {
			p.pick(id, at, 1)
			if panelPick(p.draft.Weapons[0], at) != 1 {
				t.Errorf("%s: pick %d is not taken", id, at)
			}
		}
		p.pick(id, 0, 2)
		p.pick(id, 1, 1) // again: out
		if panelPick(p.draft.Weapons[0], 0) != 2 || panelPick(p.draft.Weapons[0], 1) != 0 {
			t.Errorf("%s: picks %v", id, p.draft.Weapons[0].Twists)
		}
		for slot := range progress.BarSlots {
			seen := map[int]bool{}
			for range 12 {
				p.turnBar(id, slot, 1)
				panelGood(t, p, id+" bar")
				seen[p.draft.Weapons[0].Bar[slot]] = true
			}
			if len(seen) < 3 {
				t.Errorf("%s: slot %d offers %v only", id, slot+1, seen)
			}
		}
		// Down to 1, nothing is left that is not open there.
		p.setWeaponLevel(id, 1)
		panelGood(t, p, id+" at level 1")
		if p.draft.Weapons[0].Mastery != 0 {
			t.Errorf("%s keeps its mastery at level 1", id)
		}
		p.drop(id)
		panelGood(t, p, id+" dropped")
	}
}

func TestPanelEveryPieceOfGearIsGood(t *testing.T) {
	lines := gear.Built().LineList
	for i := range gear.Slots {
		sl, p := gear.Slot(i), panelOn(t)
		for q := range gear.Qualities {
			piece := p.plainPiece(sl)
			piece.Quality = gear.Quality(q).ID()
			if sl == gear.Weapon {
				for _, id := range builtWeapons() {
					piece.Weapon = id
					p.wearPiece(piece)
					panelGood(t, p, sl.ID()+" "+id)
					if p.draft.Weapons[0].ID != id {
						t.Errorf("a %s is worn and not in hand", id)
					}
				}
				continue
			}
			for l := range lines {
				piece.Line, piece.Gild = gear.Line(l).ID(), gear.MaxGild
				p.wearPiece(piece)
				panelGood(t, p, sl.ID()+" "+piece.Line)
			}
		}
		if n := len(p.draft.Gear); sl != gear.Weapon && n != 1 {
			t.Errorf("%s: %d pieces after changing one", sl.ID(), n)
		}
		p.packOne(sl)
		panelGood(t, p, "a pack")
		if p.packed() == 0 {
			t.Errorf("%s: nothing in the pack", sl.ID())
		}
		p.takeOff(sl)
		p.emptyPack()
		if len(p.draft.Gear) != 0 {
			t.Errorf("%s: %v is left", sl.ID(), p.draft.Gear)
		}
	}
	p := panelOn(t)
	for range 2 {
		for _, k := range gear.Keepsakes() {
			p.wearPiece(playtest.Piece{Keepsake: k.ID})
			panelGood(t, p, k.ID)
		}
	}
}

// TestPanelSwapsWornWeapons: a weapon's gear goes in the pack with it, and is
// worn again when it comes back in the hand.
func TestPanelSwapsWornWeapons(t *testing.T) {
	p, ids := panelOn(t), builtWeapons()
	q := p.plainPiece(gear.Weapon)
	q.Quality, q.Gild = gear.EmberForged.ID(), 2
	p.wearPiece(q)
	p.hold(ids[1])
	if p.worn(gear.Weapon) >= 0 {
		t.Error("the first weapon's piece is worn with the second")
	}
	p.hold(ids[0])
	if i := p.worn(gear.Weapon); i < 0 || p.draft.Gear[i] != q {
		t.Errorf("the piece did not come back: %v", p.draft.Gear)
	}
	panelGood(t, p, "two weapons")
}

func TestPanelEveryPlaceCreatureAndStepIsGood(t *testing.T) {
	p := panelOn(t)
	for _, w := range playtest.Places() {
		p.setPlace(w.Place("", 0))
		panelGood(t, p, w.ID)
		if !samePlace(p.draft.Place, w) {
			t.Errorf("%s is not the place chosen", w.ID)
		}
		for _, k := range playtest.Creatures() {
			q := playPanel{draft: p.draft.Clone()}
			for range 50 {
				q.addFoe(k)
			}
			panelGood(t, &q, w.ID+" "+k.ID)
			if (len(q.draft.Creatures) == 1) != (w.Kind == playtest.InZone) {
				t.Errorf("%s at %s: %v", k.ID, w.ID, q.draft.Creatures)
			}
			q.clearFoes()
			panelGood(t, &q, "cleared")
			if !q.draft.NoCreatures {
				t.Error("cleared, and the site's own come")
			}
		}
	}
	zone := playtest.Creatures()
	for _, w := range playtest.Places() {
		if w.Kind == playtest.InZone {
			p.setPlace(w.Place("", 0))
		}
	}
	for _, k := range zone {
		p.addFoe(k)
		panelGood(t, p, "one of each")
	}
	for len(p.draft.Creatures) > 0 {
		p.countFoe(0, -1)
	}
	for _, q := range quest.Written().Quests {
		p.setQuest(q.ID)
		panelGood(t, p, q.ID)
		if p.stepNow(q) != 0 {
			t.Errorf("%s starts at step %d", q.ID, p.stepNow(q)+1)
		}
		for i, one := range q.Steps {
			p.draft.Step = one.ID
			panelGood(t, p, q.ID+" "+one.ID)
			if p.stepNow(q) != i {
				t.Errorf("%s: step %s is number %d", q.ID, one.ID, p.stepNow(q)+1)
			}
		}
	}
	p.setQuest("")
	panelGood(t, p, "no quest")
}

func TestPanelSavesASceneThatIsRead(t *testing.T) {
	p, dir := panelOn(t), filepath.Join(t.TempDir(), "scenes")
	p.saveScene(dir)
	if !p.bad {
		t.Error("a scene was saved with no name")
	}
	p.name.Text = " Two  Trolls_at noon "
	p.saveScene(dir)
	path := filepath.Join(dir, "two_trolls_at_noon.json")
	b, err := os.ReadFile(path)
	if err != nil || p.bad {
		t.Fatal(err, p.said)
	}
	s, err := playtest.Read(path, b)
	if err != nil || s.ID != "two_trolls_at_noon" || s.Level != 6 {
		t.Fatalf("read back %+v, %v", s, err)
	}
	p.setLevel(3)
	p.saveScene(dir)
	if after, _ := os.ReadFile(path); !p.bad || string(after) != string(b) {
		t.Error("a file was written over at the first press")
	}
	p.saveScene(dir)
	if after, _ := os.ReadFile(path); p.bad || string(after) == string(b) {
		t.Errorf("the second press did not write: %s", p.said)
	}
}

// TestPanelChangesTheKeeper: what is applied is what the server of a playtest
// world gives the game, and a refusal changes nothing.
func TestPanelChangesTheKeeper(t *testing.T) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 1, Playtest: true})
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.Local(s, proto.Hello{Version: proto.Version, Name: "Ann", Key: localKey})
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	old, scene := me, playtestScene
	defer func() { me, playtestScene = old, scene }()
	for _, e := range link.Events() {
		if w, ok := e.(proto.Welcome); ok {
			me = w.You
		}
	}
	panelWorld(t)
	playtestServer, playtestScene = s, panelOn(t).draft
	g := &game{valley: s.World(), land: s.Land(), link: link}
	g.playtestKeys(func(k int32) bool { return k == levelUpKey })
	g.hear(link.Events())
	g.openPanel()
	if g.panel.first.Level != 6 || g.panel.draft.Level != 7 {
		t.Errorf("after F8, Undo all has level %d and draft has %d", g.panel.first.Level, g.panel.draft.Level)
	}
	p, id := &g.panel, builtWeapons()[1]
	p.hold(id)
	p.setLevel(7)
	p.pick(id, 0, 2)
	q := p.plainPiece(gear.Head)
	q.Quality, q.Gild = gear.EmberForged.ID(), 3
	p.wearPiece(q)
	p.draft.Essence = 110
	if !p.changed() {
		t.Error("the panel does not say that it is changed")
	}
	g.applyPanel()
	g.hear(link.Events())
	c := g.progress.Character
	if p.bad || g.rpg.open != rpgNone || p.changed() {
		t.Fatalf("not applied: %s", p.said)
	}
	if c.Level != 7 || c.Hand.ID() != id || c.Weapons[c.Hand].Twists.Picks[0] != 2 {
		t.Errorf("level %d, %s in hand, picks %v", c.Level, c.Hand.ID(), c.Weapons[c.Hand].Twists.Picks)
	}
	if head, ok := g.gear.last.Kit.WornIn(gear.Head); !ok || head.Quality != gear.EmberForged || head.Gild != 3 || g.gear.last.Kit.Essence != 110 {
		t.Errorf("on the head %+v, essence %d", head, g.gear.last.Kit.Essence)
	}
	g.playtestKeys(func(k int32) bool { return k == levelUpKey })
	g.hear(link.Events())
	if g.progress.Character.Level != 8 || p.draft.Level != 8 {
		t.Errorf("the key gives level %d, and the panel %d", g.progress.Character.Level, p.draft.Level)
	}
	g.openPanel()
	t.Run("FailedApplyCancelsOverwrite", func(t *testing.T) {
		p, dir := &g.panel, t.TempDir()
		p.name.Text = "Try"
		p.saveScene(dir)
		p.saveScene(dir)
		p.draft.Place = &playtest.Place{Zone: "goblin_crags", Site: "arena"}
		p.addFoe(playtest.Creatures()[0])
		p.draft.Place.Nth = 999
		g.applyPanel()
		if !p.bad || g.rpg.open != rpgPlaytest {
			t.Fatal("Apply accepted a missing site")
		}
		p.draft.Place.Nth = 1
		p.setLevel(3)
		p.saveScene(dir)
		b, err := os.ReadFile(filepath.Join(dir, "try.json"))
		if err != nil {
			t.Fatal(err)
		}
		s, err := playtest.Read("try.json", b)
		if err != nil || s.Level != 8 || !p.bad {
			t.Fatalf("one press replaced the file: %s", p.said)
		}
	})
	p.draft.Level = 99
	g.applyPanel()
	if !p.bad || p.said == "" || g.rpg.open != rpgPlaytest || playtestScene.Level != 8 {
		t.Errorf("a bad scene: said %q, level %d applies", p.said, playtestScene.Level)
	}
}

func TestPanelLeavesModalInputAlone(t *testing.T) {
	panelWorld(t)
	g, _ := sparrer()
	g.sparShow(modalReady)
	g.playtestKeys(func(k int32) bool { return k == panelKey })
	if g.rpg.open != rpgNone {
		t.Error("F4 opened over Ready to spar")
	}
	g.closeRPG()
	g.sparClose()
	g.echoes.wheel = true
	g.playtestKeys(func(k int32) bool { return k == panelKey })
	if g.rpg.open != rpgNone {
		t.Error("F4 opened over the wheel")
	}
}

func TestPanelLookKey(t *testing.T) {
	g, _ := sparrer()
	g.at.menu = true
	g.shop.name.Focus()
	if !g.lookPressed(true) {
		t.Error("L stopped working in the workshop")
	}
	g.at.menu = false
	g.rpg.open = rpgPlaytest
	g.panel.name.Focus()
	if g.lookPressed(true) {
		t.Error("typing L changed the look")
	}
}

func TestPanelSiteRows(t *testing.T) {
	p, kinds := panelOn(t), playtest.Creatures()
	p.draft.Place = &playtest.Place{Zone: "goblin_crags", Site: "arena"}
	for _, k := range kinds {
		p.addFoe(k)
	}
	panelGood(t, p, "crowded site")
	last := len(p.draft.Creatures) - 1
	if last < 9 {
		t.Fatal("need more creatures than visible rows")
	}
	p.draft.Creatures[last].Level = 0
	rows := p.siteRows(kinds, 9, last)
	if p.siteFirst != last-8 || rows[8].ID != kinds[last].ID || rows[8].Level != kinds[last].Levels[0] || p.draft.Creatures[last].Level != 0 {
		t.Fatalf("last row %+v, want %v", rows[8], kinds[last])
	}
	p.countFoe(last, -1)
	if len(p.siteRows(kinds, 9, 0)) != 9 || p.siteFirst != last-9 {
		t.Error("missing row after removal")
	}
}

func TestPanelCreatureWithoutLevel(t *testing.T) {
	p, kinds := panelOn(t), playtest.Creatures()
	p.draft.Place = &playtest.Place{Zone: "goblin_crags", Site: "arena"}
	for _, k := range kinds {
		if k.Levels[0] <= 1 {
			continue
		}
		p.draft.Creatures = []playtest.Creature{{ID: k.ID}}
		panelGood(t, p, k.ID)
		if got := p.siteRows(kinds, 1, 0)[0].Level; got != k.Levels[0] {
			t.Errorf("%s shows level %d, want %d", k.ID, got, k.Levels[0])
		}
	}
}
