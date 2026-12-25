package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// charmGame is a game on flat ground with a friend, Bo, who wears a
// keepsake.
func charmGame(t *testing.T, id string) (*game, int, *[]proto.Request) {
	t.Helper()
	g, asked := aimGame(t, true, 0)
	// A clock of its own: raylib's has no time before the window opens, and
	// on Windows it is not a number then.
	g.wall = func() float64 { return 100 }
	bo := me + 1
	at := g.player.Pos
	x, y, z := int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))
	for dx := -12; dx <= 12; dx++ {
		for dz := -12; dz <= 12; dz++ {
			g.valley.Set(x+dx, y-1, z+dz, world.Grass)
			for up := range 4 {
				g.valley.Set(x+dx, y+up, z+dz, world.Air)
			}
		}
	}
	at[1] = float64(y)
	g.hear([]proto.Event{proto.Player{Who: bo, Name: "Bo", Pos: at}, proto.Outfit{Who: bo, Keepsakes: []string{id, "not_one"}}})
	return g, bo, asked
}

func TestMenuCharmLampsKeepTheNearestWhenFull(t *testing.T) {
	g, bo, _ := charmGame(t, "night_light")
	g.eye = eye(&g.player)
	near, far := g.player.Pos, g.player.Pos
	near[0], far[0] = near[0]+2, far[0]+12
	g.others[bo].shown = far
	cy := bo + 1
	g.hear([]proto.Event{
		proto.Player{Who: cy, Name: "Cy", Pos: near},
		proto.Outfit{Who: cy, Keepsakes: []string{"night_light"}},
	})
	g.others[cy].shown = near

	seen := g.keepersNearFirst()
	if len(seen) < 3 || seen[1].who != cy || seen[2].who != bo {
		t.Fatalf("keepers are not nearest first: %+v", seen)
	}
	lights := g.charmLamps(make([]glow.Light, glow.Most-1), [3]float32{})
	if len(lights) != glow.Most || lights[glow.Most-1].At[0] != float32(near[0]) {
		t.Fatalf("the remaining light slot did not keep the nearest lamp: %+v", lights)
	}
}

// Each effect of a friend's keepsake is seen here.
func TestAFriendsKeepsakesAreSeen(t *testing.T) {
	use := func(g *game, who int, id string) {
		now := g.sclock.server(g.now())
		g.hear([]proto.Event{proto.CharmUsed{Who: who, Keepsake: id, At: [3]float64{5, 6, 7}, From: now, Until: now + 60}})
	}
	look := func(c charmsShown, show string) bool {
		for _, l := range c.looks {
			if l.show == show {
				return true
			}
		}
		return false
	}
	g, bo, _ := charmGame(t, "gardeners_boots")
	o := g.others[bo]
	for i := range 40 {
		o.shown[0] = o.pos[0] + 0.1*float64(i)
		g.passCharms(0.02)
	}
	if n := len(g.passCharms(0.02).flowers); n < 4 || n > 6 {
		t.Errorf("4 blocks grew %d flowers", n)
	}
	if n := len(g.passCharms(10).flowers); n != 0 {
		t.Errorf("%d flowers did not fade", n)
	}

	g, bo, _ = charmGame(t, "borrowed_boo")
	if look(g.passCharms(0.1), "ghost") {
		t.Error("a ghost that was not asked for")
	}
	use(g, bo, "borrowed_boo")
	if !look(g.passCharms(0.05), "ghost") || g.otherPose(bo, pose.Pose{}) == (pose.Pose{}) || g.ownPose(pose.Pose{}) != (pose.Pose{}) {
		t.Error("no ghost, or not the friend's")
	}
	g.settings.ReducedMotion = true
	if g.charmRoll(bo) != 0 {
		t.Error("a ghost wobbles with reduced motion")
	}

	g, _, _ = charmGame(t, "night_light")
	if l := g.charmLamps(nil, [3]float32{1, 1, 1}); len(l) != 0 {
		t.Error("a lamp by day")
	}
	l := g.charmLamps(make([]glow.Light, 2), [3]float32{0.2, 0.2, 0.3})
	if len(l) != 3 || !l[2].Lamp || l[2].Reach != 16 {
		t.Errorf("at night: %+v", l)
	}
	if l := g.charmLamps(make([]glow.Light, glow.Most), [3]float32{}); len(l) != glow.Most {
		t.Error("a lamp took a hit's light away")
	}

	g, bo, _ = charmGame(t, "lullaby")
	if len(g.charmsHeard()) != 0 {
		t.Error("a hum nobody hums")
	}
	use(g, bo, "lullaby")
	if h := g.charmsHeard(); len(h) != 1 || h[0].Blocks != 16 || h[0].At != g.others[bo].shown {
		t.Errorf("the animals hear %+v", h)
	}

	g, bo, _ = charmGame(t, "egg_warmer")
	if !look(g.passCharms(0.1), "warmth") {
		t.Error("no warmth")
	}
	use(g, bo, "captains_whistle")
	if !look(g.passCharms(0.1), "mark") {
		t.Error("no mark")
	}
	g.hear([]proto.Event{proto.CharmUsed{Who: bo, Keepsake: "captains_whistle", At: [3]float64{math.NaN()}}, proto.Gone{Who: bo}})
	if c := g.passCharms(0.1); len(c.looks) != 0 {
		t.Errorf("Bo is gone, and %+v shows", c.looks)
	}
}

// O uses the charm worn, once until it may be used again, and the whistle
// at a place it reaches.
func TestTheCharmWornIsUsed(t *testing.T) {
	g, _, asked := charmGame(t, "")
	put := func(id string) {
		kit, p, _ := gear.StartBare(gear.Built()).GiveKeepsake(gear.Built(), id)
		k, _ := gear.KeepsakeOf(id)
		kit.Worn[k.Slot] = p.ID
		g.gear.last.Kit = kit
	}
	uses := func() (out []proto.UseCharm) {
		*asked = nil
		g.useCharm()
		for _, r := range *asked {
			if u, ok := r.(proto.UseCharm); ok {
				out = append(out, u)
			}
		}
		return out
	}
	if put("night_light"); g.charmUse() != nil || len(uses()) != 0 {
		t.Error("the Night-Light has a button")
	}
	put("lullaby")
	if u := uses(); len(u) != 1 || u[0].Keepsake != "lullaby" {
		t.Errorf("asked %+v", u)
	}
	now := g.sclock.server(g.now())
	g.hear([]proto.Event{proto.CharmUsed{Who: me, Keepsake: "lullaby", From: now, Until: now + 10}})
	if len(uses()) != 0 {
		t.Error("used again too soon")
	}
	g.charms.used = nil
	put("captains_whistle")
	u := uses()
	if len(u) != 1 {
		t.Fatalf("asked %+v", u)
	}
	if d := math.Hypot(u[0].At[0]-g.player.Pos[0], u[0].At[2]-g.player.Pos[2]); d > 64 {
		t.Errorf("the mark is %v blocks away", d)
	}
}

// Bare hands: the game holds nothing, and every reader of the hand copes.
func TestBareHandsInTheGame(t *testing.T) {
	g, asked := aimGame(t, true, 0)
	c := progress.Newcomer()
	g.hear([]proto.Event{proto.Progress{Character: c}})
	if g.fight.Weapon() != nil || g.inHand() != progress.NoWeapon {
		t.Fatalf("holds %v", g.inHand())
	}
	if main, off := arms(nil, g.inHand()); main != nil || off != nil {
		t.Error("something is in bare hands")
	}
	*asked = nil
	g.click()
	g.tryAim(1)
	g.fightWorkNothing()
	for _, r := range *asked {
		if _, ok := r.(proto.Strike); ok {
			t.Error("bare hands struck")
		}
	}
	if stripWeapon(c, g.inHand()) != "No weapon yet" || len(g.row()) != 1 {
		t.Errorf("the strip says %q", stripWeapon(c, g.inHand()))
	}
	g.openHearth()
	if g.guide.hearth.line >= gear.Cloth {
		t.Error("the hearth opened at cloth")
	}
	g.hear([]proto.Event{proto.Progress{Character: progress.New()}})
	if g.fight.Weapon() != combat.SwordAndShield {
		t.Error("the sword is not in hand")
	}
}

// fightWorkNothing runs what fighting mode asks of the hand each frame.
func (g *game) fightWorkNothing() {
	g.followTrack()
	g.skillBar()
	g.cover()
	g.guardSkill(me)
	g.progress.Character.TwistsOn(progress.Built(), g.inHand())
	keeperStats(gear.Built(), progress.Built(), g.kit(), g.progress.Character, g.inHand())
	powerOf(gear.Built(), progress.Built(), g.kit(), g.progress.Character, g.inHand())
}

// A dungeon start refused for bare hands opens Weapons with the offer, and
// the game no longer waits for the dungeon; a friend's bare hands are said.
func TestARefusedStartOffersTheLesson(t *testing.T) {
	g, _ := aimGame(t, true, 0)
	refused := proto.QuestNote{Note: proto.NoteQuestRefused}
	if q := firstWeaponQuest(); q != nil {
		refused.Quest = q.ID
	}
	g.at.asked = 1
	g.hear([]proto.Event{refused})
	if g.rpg.open != rpgNone {
		t.Error("a keeper with a weapon is offered one")
	}
	bo := me + 1
	g.party.Members = []proto.PartyKeeper{{Who: me}, {Who: bo, Name: "Bo", Weapon: progress.NoWeapon}}
	friend := refused
	friend.Who = bo
	g.hear([]proto.Event{friend})
	if g.said != "Bo needs a weapon first! Pip has one." || g.at.asked != 0 {
		t.Errorf("said %q, asked %v", g.said, g.at.asked)
	}
	g.at.asked = 1
	g.hear([]proto.Event{proto.Progress{Character: progress.Newcomer()}, refused})
	if g.rpg.open != rpgWeapons || g.at.asked != 0 {
		t.Error("no offer")
	}
}

// The menu's facts: 4 types in each family, a shape for every one, and what
// the hearth makes.
func TestTheWeaponTypesOfTheMenu(t *testing.T) {
	for m := progress.Family(0); m < progress.Families; m++ {
		if l := typesOf(m); len(l) != 4 || l[0] != m.Basic() {
			t.Errorf("%s has %v", m.ID(), l)
		}
	}
	for f := range weaponShapes {
		if len(weaponShapes[f].strokes) < 3 {
			t.Errorf("%s has no shape", progress.Type(f).ID())
		}
	}
	c := progress.Newcomer()
	c.Unlock(progress.Bow)
	if madeType(c, gear.Ranged) != progress.Bow || madeType(c, gear.Melee) != progress.NoWeapon {
		t.Error("the wrong type is made")
	}
	if !lockedMake(c, loot.MainHand, gear.Magic) || lockedMake(c, loot.Helm, gear.Magic) || lockedMake(c, loot.MainHand, gear.Ranged) {
		t.Error("the wrong pieces are locked")
	}
}

// Keepsakes are not offered to salvage.
func TestAKeepsakeIsNotOfferedToSalvage(t *testing.T) {
	kit, p, _ := gear.Start(gear.Built(), progress.Bow).GiveKeepsake(gear.Built(), "lullaby")
	g := fighter()
	g.gear.last.Kit = kit
	v := g.kitLoot()
	list := v.breakable()
	if len(list) != len(kit.Pack())-1 {
		t.Errorf("%d of %d", len(list), len(kit.Pack()))
	}
	for _, q := range list {
		if q.Keepsake || q.ID == fmt.Sprint(p.ID) {
			t.Error("the Lullaby is offered")
		}
	}
	if it := v.packed(fmt.Sprint(p.ID)); it == nil || it.Does == "" {
		t.Error("it says nothing of what it does")
	}
}
