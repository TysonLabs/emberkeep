package main

import (
	"bytes"
	"image/jpeg"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Each choice of the choice screen has its picture, of one shape, and no
// picture is left over.
func TestEveryTwistHasAPicture(t *testing.T) {
	files, err := twistPictures.ReadDir("art/twists")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for f := progress.Type(0); f < progress.Types; f++ {
		for at := range progress.TwistMastery + 1 {
			for _, tw := range combat.Of(f).Choices(at) {
				n++
				b, err := twistPictures.ReadFile("art/twists/" + tw.ID + ".jpg")
				if err != nil {
					t.Errorf("%s: %v", tw.ID, err)
					continue
				}
				pic, err := jpeg.Decode(bytes.NewReader(b))
				if err != nil || pic.Bounds().Dx() != 440 || pic.Bounds().Dy() != 290 {
					t.Errorf("%s: %v", tw.ID, err)
				}
			}
		}
	}
	if len(files) != n {
		t.Errorf("%d pictures for %d choices", len(files), n)
	}
}

// How each place stands, its words, and why a choice cannot be picked.
func TestTheTwistRows(t *testing.T) {
	tu := progress.Built()
	c := progress.New()
	c.Weapons[progress.Bow].Level = 7
	c.Weapons[progress.Bow].Twists.Picks[0] = 2 // Downpour
	rows := twistRows(tu, c, progress.Bow)
	if len(rows) != progress.TwistMastery+1 {
		t.Fatalf("%d rows", len(rows))
	}
	for i, want := range []struct {
		level         int
		state         twistState
		words, button string
	}{
		{3, twistPicked, "Downpour", "Change"},
		{5, twistDue, "Parting Gift or Eagle Hop?", "Choose!"},
		{7, twistDue, "Boomerangs or Fan of Five?", "Choose!"},
		{9, twistLocked, "Ricochet or Light Path", "Look"},
		{10, twistLocked, "Encore!", "Look"},
	} {
		words, button := rows[i].says()
		if r := rows[i]; r.level != want.level || r.state != want.state || words != want.words || button != want.button {
			t.Errorf("row %d: level %d, state %d, %q, %q; want %+v", i, r.level, r.state, words, button, want)
		}
	}
	coming := twistRow{level: 3, state: twistComing, choices: []combat.Twist{{Name: "A"}, {Name: "B"}}}
	if words, button := coming.says(); words != "A or B" || button != "Look" {
		t.Errorf("one with nothing built says %q, %q", words, button)
	}
	for _, x := range []struct {
		say    string
		row    twistRow
		choice int
		busy   string
		hearth bool
		want   string
	}{
		{"a change away from a hearth", rows[0], 0, "", false, "Change it at a hearth"},
		{"a change at a hearth", rows[0], 0, "", true, ""},
		{"a first pick anywhere", rows[2], 1, "", false, ""},
		{"in a fight", rows[2], 1, "Finish your fight first", true, "Finish your fight first"},
		{"not built", coming, 0, "", true, "Coming soon!"},
		{"above the level", rows[4], 0, "", true, "Reach Level 10"},
	} {
		if got := x.row.twistWhy(x.choice, x.busy, x.hearth); got != x.want {
			t.Errorf("%s: %q, want %q", x.say, got, x.want)
		}
	}
	// An old perk's place is open below its level.
	c.Weapons[progress.EmberCenser].Perks[3] = 1
	if r := twistRows(tu, c, progress.EmberCenser)[3]; r.state != twistDue {
		t.Errorf("a free pick from an old perk stands as %d", r.state)
	}
}

// The game fights with the Twists as Progress says them: the weapon in
// hand has them, and a change of them does not end a skill's wait.
func TestTheWeaponInHandHasItsTwists(t *testing.T) {
	g := fighter()
	c := progress.New()
	c.Hand, c.Weapons[progress.Bow].Level = progress.Bow, 7
	g.hear([]proto.Event{proto.Progress{Character: c}})
	if n := g.fight.Weapon().Pick(3).Shot.Count; n != 3 {
		t.Fatalf("Triple Shot looses %d", n)
	}
	g.fight.UseSkill(1, true)
	g.fight.Advance(1)
	left, _ := g.fight.Waiting(1)
	c.Weapons[progress.Bow].Twists.Picks[2] = 2
	g.hear([]proto.Event{proto.Progress{Character: c}})
	if n := g.fight.Weapon().Pick(3).Shot.Count; n != 5 || g.inHand() != progress.Bow {
		t.Errorf("Fan of Five looses %d, from the %v", n, g.inHand())
	}
	if now, _ := g.fight.Waiting(1); left <= 0 || math.Abs(now-left) > 1e-9 {
		t.Errorf("the rain waited %v and now waits %v", left, now)
	}
	if got := twistNames(g.fight.Weapon(), c.Weapons[progress.Bow].Twists, 3); got != "Fan of Five" {
		t.Errorf("its tile says %q", got)
	}
}

// Another keeper's Twists come with Outfit, and their blows are drawn with
// them: a Giant Swing hits its wider ground.
func TestAnotherKeepersTwistsAreKnown(t *testing.T) {
	g := fighter()
	g.others = map[int]*other{2: {weapon: progress.SwordShield}}
	spin := func() float64 {
		g.blowSpots = nil
		g.hear([]proto.Event{proto.Blow{Who: 2, Family: progress.SwordShield, Skill: 4, Seed: 1}})
		var rings []float64 // the light it gathers is no ground it hits (#479)
		for _, s := range g.blowSpots {
			if !s.look.fxOnly {
				rings = append(rings, s.look.radius)
			}
		}
		if len(rings) != 1 {
			t.Fatalf("a spin lights %d circles", len(rings))
		}
		return rings[0]
	}
	was := spin()
	tw := progress.Twists{Picks: [progress.Perks]uint8{0, 0, 0, 2}}
	g.hear([]proto.Event{proto.Outfit{Who: 2, Twists: tw}, proto.Outfit{Who: 9, Twists: tw}})
	if g.others[2].twists != tw || len(g.others) != 1 {
		t.Fatalf("the others are %+v", g.others)
	}
	if now := spin(); was <= 0 || now <= was {
		t.Errorf("a Spin Slash reaches %v, a Giant Swing %v", was, now)
	}
}

// Esc goes from the choice screen back to Talents & Abilities, then to
// play; a pick is asked of the server.
func TestTheChoiceScreen(t *testing.T) {
	g := fighter()
	link := &said{}
	g.link = link
	if !showTwist(g, "twist") || g.rpg.open != rpgTalents || !g.rpg.skills.choosing {
		t.Fatal("the choice screen is not open")
	}
	g.pickTwist(progress.Bow, 0, 2)
	if len(link.asked) != 1 || link.asked[0] != (proto.PickTwist{Type: progress.Bow, At: 0, Choice: 2}) {
		t.Errorf("asked %+v", link.asked)
	}
	g.escape()
	if g.rpg.open != rpgTalents || g.rpg.skills.choosing {
		t.Fatal("Esc did not go back to Talents & Abilities")
	}
	g.escape()
	if g.rpg.open != rpgNone {
		t.Error("the second Esc did not close it")
	}
}

// A Twist is changed beside any hearth: the game's rule is the server's.
func TestByHearth(t *testing.T) {
	g := fighter()
	x, z := g.land.Grid().Centre(hexgrid.Place(me))
	g.player.Pos = [3]float64{x + 2, 0, z}
	if !g.byHearth() {
		t.Error("not beside her own hearth")
	}
	if x, _, z, ok := g.land.KeepHearth(); ok {
		if g.player.Pos = [3]float64{float64(x), 0, float64(z)}; !g.byHearth() {
			t.Error("not beside the Hearthyard's hearth")
		}
	}
	g.player.Pos = [3]float64{x + 30, 0, z}
	if g.byHearth() {
		t.Error("beside a hearth 30 blocks off")
	}
	g.player.Pos = [3]float64{x, 0, z}
	g.at.realm = proto.Grounds
	if g.byHearth() {
		t.Error("beside a hearth in the training grounds")
	}
}

// The cards stay in their room, side by side, with room for a picture, in
// the smallest window and the largest, for one choice to six.
func TestTheCardsFit(t *testing.T) {
	for _, size := range [][2]float32{{1024, 600}, {1280, 720}, {1920, 1080}} {
		p := paneRect(size[0], size[1])
		room := ui.Rect{X: p.X + rpgPad, Y: p.Y + rpgHead + 64, W: p.W - 2*rpgPad, H: p.H - rpgHead - 64 - rpgFoot - 12}
		for n := 1; n <= progress.MaxMasteries; n++ {
			cards := twistCards(room, n)
			for i, c := range cards {
				if c.X < room.X-0.1 || c.X+c.W > room.X+room.W+0.1 || c.Y < room.Y-0.1 || c.Y+c.H > room.Y+room.H+0.1 {
					t.Errorf("%v: card %d of %d is %+v, outside %+v", size, i+1, n, c, room)
				}
				if i > 0 && c.X < cards[i-1].X+cards[i-1].W {
					t.Errorf("%v: card %d of %d covers the one before", size, i+1, n)
				}
				if n <= 2 && c.H-twistCardFoot < 120 {
					t.Errorf("%v: a picture is %v tall", size, c.H-twistCardFoot)
				}
			}
		}
	}
}
