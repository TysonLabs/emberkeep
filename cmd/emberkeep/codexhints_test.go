package main

import (
	"bytes"
	"image/jpeg"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/hints"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Every shape of a hint can be drawn, each picture is of an entry, and
// every Echo has one.
func TestEveryHintCanBeDrawn(t *testing.T) {
	all, _ := codex.Load(data.Codex, "codex")
	files, err := hintPhotos.ReadDir("art/codex")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		id := strings.TrimSuffix(f.Name(), ".jpg")
		if e := all.Entry(id); e == nil || !e.Hinted() {
			t.Errorf("%s is a picture of no entry", f.Name())
		}
		b, _ := hintPhotos.ReadFile("art/codex/" + f.Name())
		if pic, err := jpeg.Decode(bytes.NewReader(b)); err != nil || pic.Bounds().Dx() != 576 {
			t.Errorf("%s: %v", f.Name(), err)
		}
	}
	icons := laterIcons() // the later weapons', and the first four's (icons.go)
	maps.Copy(icons, iconArt)
	n := 0
	for _, c := range codexBook.Categories {
		for _, e := range c.Entries {
			switch {
			case e.Mix != nil:
				n++
				for _, h := range []codex.Half{e.Mix.First, e.Mix.Second} {
					if icons[hints.Skill(h).Name] == nil {
						t.Errorf("%s: no picture of %s", e.ID, hints.Skill(h).Name)
					}
				}
			case e.Echo != nil:
				n++
				if !hasPhoto(e.ID) {
					t.Errorf("%s has no picture", e.ID)
				}
				k := creature.Named(e.Echo.Creature)
				if _, ok := creatureMoments[e.Echo.Creature]; ok != (k.Attack != nil) {
					t.Errorf("%s: a moment of its attack %v, an attack %v", k.Name, ok, k.Attack != nil)
				}
			}
			if e.Hinted() != c.Entries[0].Hinted() {
				t.Errorf("%s: hints and other entries in one category", c.ID)
			}
		}
	}
	if want := len(combat.BuiltMixes()) + 10; n != want {
		t.Errorf("%d hints in the game, want the mixes and 10 Echoes: %d", n, want)
	}
}

// What the server keeps is found again, what this game met before it spoke
// is told, and later only what is new.
func TestTheServerFillsTheCodex(t *testing.T) {
	g := newGame(worldgen.New(1, 1), new(world.World), ownX+0.5, ownZ+0.5)
	var met []string
	g.link = linkFunc(func(r proto.Request) {
		if m, ok := r.(proto.CodexMet); ok {
			met = append(met, m.Entry)
		}
	})
	g.hear([]proto.Event{proto.Codex{Known: codex.Known{Found: []string{"block_sand", "golden_arrow", "place_your_land"}}}})
	if !g.found["block_sand"] || !g.found["golden_arrow"] || len(g.gear.toasts) != 0 {
		t.Error("what was found before is not found, or is news")
	}
	if !slices.Contains(met, "sword_and_shield") || slices.Contains(met, "place_your_land") || slices.Contains(met, "golden_arrow") {
		t.Errorf("told of %v", met)
	}
	met = nil
	g.meet(codex.HitEnemy, "dummy")
	g.meet(codex.HitEnemy, "dummy")
	g.meet(codex.PlaceBlock, "sand")
	if !slices.Equal(met, []string{"training_dummy"}) {
		t.Errorf("told of %v", met)
	}
}

// A mix is named on the screen once; a half and a try change its hint only.
func TestAMixIsNamedOnce(t *testing.T) {
	g := newGame(worldgen.New(1, 1), new(world.World), ownX+0.5, ownZ+0.5)
	m := codexBook.Entry("golden_arrow").Mix
	g.hear([]proto.Event{
		proto.CodexNote{What: proto.CodexHalf, Entry: "fire_staff_burning_ground"},
		proto.CodexNote{What: proto.CodexTry, Entry: "sprout_hop", Leaves: 2},
		proto.CodexNote{What: proto.CodexFound, Entry: "training_dummy"},
	})
	if g.gear.big != "" || g.found["golden_arrow"] || !hints.Seen(g.kept.known, m.First) || g.kept.tries("sprout_hop") != 2 {
		t.Fatalf("banner %q, kept %+v", g.gear.big, g.kept)
	}
	if got := halfWord(m.First, true) + "+" + halfWord(m.Second, false); got != "Burning Ground+???" {
		t.Errorf("the halves read %s", got)
	}
	if got := halfWord(m.Second, true); got != "Any arrow" {
		t.Errorf("any arrow reads %q", got)
	}
	found := proto.CodexNote{What: proto.CodexFound, Entry: "golden_arrow", First: true}
	g.hear([]proto.Event{found})
	if g.gear.big != "New mix! Golden Arrow" || !g.found["golden_arrow"] {
		t.Errorf("banner %q", g.gear.big)
	}
	g.gear.big = ""
	g.hear([]proto.Event{found, proto.Firsts{Firsts: codex.Firsts{{ID: "golden_arrow", Who: "Ann"}}}})
	if g.gear.big != "" || g.kept.first("golden_arrow") != "Ann" || g.kept.first("smoke_ring") != "" {
		t.Errorf("banner %q, firsts %v", g.gear.big, g.kept.firsts)
	}
}

// "Do it now" asks for an Echo that is learned, and closes the menu.
func TestDoItNow(t *testing.T) {
	g := inCodex(t)
	var asked []proto.Request
	g.link = linkFunc(func(r proto.Request) { asked = append(asked, r) })
	g.echoNow("sprout_hop")
	if len(asked) != 0 || !g.menu.open {
		t.Fatal("an Echo not learned was done")
	}
	g.hear([]proto.Event{proto.CodexNote{What: proto.CodexFound, Entry: "sprout_hop"}})
	// It is told once: the banner, with the key under it, and nothing beside.
	if ts := g.gear.toasts; g.gear.big != "New Echo! Sprout Hop" || g.said != "" || len(ts) != 1 || ts[0].hint != "Press Y to do it." {
		t.Errorf("a new Echo: banner %q, said %q, toasts %+v", g.gear.big, g.said, ts)
	}
	g.echoNow("sprout_hop")
	if g.menu.open || g.at.menu || len(asked) != 1 || asked[0] != (proto.Emote{Echo: "sprout_hop"}) || g.echoes.asked == 0 {
		t.Errorf("menu %v, asked %v at %v", g.menu.open, asked, g.echoes.asked)
	}
	// While the player travels it is not asked for, and the game says so.
	g.at.asked = 1
	g.echoNow("sprout_hop")
	if len(asked) != 1 || g.said != "Not just now!" {
		t.Errorf("while busy: asked %v, said %q", asked, g.said)
	}
}
