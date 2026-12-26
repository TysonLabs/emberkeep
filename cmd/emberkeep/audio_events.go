package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The sounds of what the server says (hears) and of what the player asks
// it for (told). Creatures, shots and bodies are not here: they are heard
// from how they are drawn.

// hears takes an event before the game does, so the game still is as it was
// before it.
func (d *director) hears(g *game, e proto.Event) {
	if d == nil {
		return
	}
	d.partsHears(g, e)
	d.questHears(g, e)
	d.togetherHears(g, e)
	d.laterHears(g, e)
	switch e := e.(type) {
	case proto.Entered:
		d.enters()
	case proto.Pinged:
		if g.pingHeard(e) {
			d.here(pingLooks[e.What].sound) // #609
		}
	case proto.Hurt:
		d.hurt(g, e)
	case proto.PlayerHurt:
		if at, ok := d.of(g, e.Who); ok {
			if g.shielded(e.Who, e.At) {
				d.stamped(g, "weapons.shield_block", up(at, 1.5), e.At)
			}
			d.stamped(g, "hits.player_hurt", up(at, 1.5), e.At)
		}
	case proto.Parried:
		if at, ok := d.of(g, e.Who); ok {
			d.stamped(g, "weapons.shield_block", up(at, 1.5), e.At)
			d.stamped(g, "quests.anvil_strike", up(at, 1.5), e.At) // the ring (#635)
		}
	case proto.Downed:
		if at, ok := d.of(g, e.Who); ok {
			d.stamped(g, "hits.downed", at, e.At)
		}
	case proto.Waystones:
		if e.New != "" {
			d.here("keep.secret_found") // the whole world hears it (#633)
		}
	case proto.WarpNote:
		d.here("menus.refuse")
	case proto.Up:
		if g.warps(e) {
			d.cue("codex.found", e.Pos) // the chime of fast travel (#633)
			break
		}
		if g.duel.round() {
			break // both sides are put in their places (#635)
		}
		d.cue("hits.revive", e.Pos)
	case proto.Mended:
		if at, ok := d.of(g, e.Who); ok && e.By != 0 && e.Heal > 0 { // a potion's parts are heard as one drink (stateComes)
			d.cue("hits.heal", up(at, 1.5))
		}
	case proto.Warded:
		// Only what a blow took is a hit: a ward that ran out ends as it is
		// seen to.
		if was, had := g.wards[e.Who]; had && e.Left < was.left && g.sclock.server(g.now()) < was.until {
			if at, ok := d.of(g, e.Who); ok {
				d.cue("hits.ward", up(at, 1.5))
				d.cue("skills.ember_ward_hit", up(at, 1.5))
			}
		}
	case proto.Cell:
		if g.at.arriving == 0 && len(d.cells) < 64 && world.InWorld(e.At[0], e.At[1], e.At[2]) {
			d.cells = append(d.cells, changedCell{e.At, g.valley.At(e.At[0], e.At[1], e.At[2])})
		}
	case proto.StepAside:
		d.here("building.refused")
	case proto.Carved:
		if e.World == g.at.realm && len(e.Cells) > 0 {
			c := e.Cells[len(e.Cells)/2].Block
			at := blockMiddle(c)
			d.cue("hits.ground", at)
			d.cue("hits."+hitGround(groundOf(g.valley.At(c[0], c[1], c[2]))), at)
			d.out.Cue(audio.Cue{Event: "hits.debris", Pos: at, Delay: 0.16})
		}
	case proto.Prop:
		if was, ok := g.props[e.ID]; ok && was.State == 0 && e.State == 1 {
			switch dungeon.PropKind(e.Kind) {
			case dungeon.Pane:
				d.cue("building.break_glass", up(e.Pos, 1.5))
			case dungeon.Lantern:
				d.cue("skills.burning_ground_end", up(e.Pos, 1.5))
			case dungeon.Chest:
				d.cue("keep.chest_open", up(e.Pos, 0.5))
			}
		}
	case proto.Progress:
		d.gained(g, e)
	case proto.Gear:
		d.geared(g, e)
	case proto.Potions:
		if e.Refused != proto.DrinkOK {
			d.here("menus.refuse") // #670
		}
	case proto.OrbGone:
		switch e.Why {
		case proto.OrbCharge:
			d.here("loot.pickup")
		case proto.OrbHeal:
			d.here("hits.heal")
		}
	case proto.LootNote:
		d.tookLoot(g, e)
	case proto.Found:
		d.found(e.Found)
	case proto.Party:
		d.party(g, e)
	case proto.Duel:
		if e.Phase == proto.DuelFighting {
			d.stamped(g, "progress.run_start", d.ears, e.From) // #635: the horn
		}
	case proto.SparState:
		d.sparred(g, e)
	case proto.Dodged:
		d.dodged(g, e)
	case proto.DungeonState:
		d.delved(g, e)
	case proto.DungeonNote:
		d.noted(g, e)
	case proto.SecretNote:
		d.secret(g, e)
	case proto.KeepNote:
		d.keepNote(g, e)
	}
}

// hitShare is how loud each of the two layers of a hit is.
const hitShare = 0.65

// hurt is a blow that landed on a creature or the straw target.
func (d *director) hurt(g *game, e proto.Hurt) {
	t := g.things[e.ID]
	if t == nil || e.Harm < 0 || e.Health < 0 || e.Health > t.most {
		return
	}
	at := up(t.pos, 1)
	if t.beast != nil {
		at = up(t.beast.shown, max(t.beast.top, 1)/2)
	}
	if e.Harm == 0 {
		d.cue("hits.shell", at)
		return
	}
	if ofPerk(e.Cause) {
		d.out.Cue(audio.Cue{Event: "hits.light", Pos: at, Gain: hitShare}) // a small knock, and none of a weapon's sounds
		return
	}
	now := g.sclock.server(g.now())
	name, how := d.howHit(g, e, t, now)
	if how == "burn" {
		d.cue("hits.burn", at)
	} else {
		// What it is and how hard it was struck are one sound: each is less
		// than the whole.
		d.out.Cue(audio.Cue{Event: surfaceOf(t.kind), Pos: at, Gain: hitShare})
		d.out.Cue(audio.Cue{Event: "hits." + how, Pos: at, Gain: hitShare})
	}
	if b := d.laterStruck(g, e, t, now); b != "" {
		d.later(g, b+"_hit", at)
	}
	switch name {
	case "shield_charge", "piercing_arrow":
		d.cue("skills."+name+"_hit", at)
	}
	if e.Weak {
		d.cue("hits.weak_spot", at)
		d.cue("skills.double_spark_hit", at)
	}
	if folder := voiceOf(t.kind); folder != "" && how != "burn" && e.Health > 0 {
		d.cue("creatures."+folder+"_hurt", at)
	}
}

// howHit gives which skill of the striker's hurt a thing, and how hard it
// is heard: burn, light, heavy or massive.
func (d *director) howHit(g *game, e proto.Hurt, t *seen, now float64) (name, how string) {
	for _, f := range g.flights {
		if f.shot.Who == e.By && shotCouldHit(f, t, now) {
			how = "light"
			if f.shot.Skill > 0 {
				how = "heavy"
			}
			return skillName(f.shot.Family, f.shot.Skill), how
		}
	}
	for _, s := range g.spots {
		if s.Who != e.By || s.Heal || s.Patch || now < s.From-shotHitWindow || now > s.Until+shotHitWindow {
			continue
		}
		inside := math.Hypot(t.pos[0]-s.At[0], t.pos[2]-s.At[2]) <= s.Radius+spotMargin
		if s.Length > 0 {
			area := combat.Area{Form: combat.Strip, At: s.At, Length: s.Length, Width: s.Width, Facing: s.Yaw}
			inside = footing.Inside(g.valley, area, t.pos, spotMargin)
		}
		if !inside {
			continue
		}
		switch {
		case s.Family != progress.FireStaff:
			return skillName(s.Family, s.Skill), "light"
		case now-s.From < shotHitWindow:
			return skillName(s.Family, s.Skill), "massive"
		}
		return skillName(s.Family, s.Skill), "burn"
	}
	b := d.bodies[e.By]
	if b == nil {
		return "", "light"
	}
	if b.act == nil {
		if b.weapon == progress.FireStaff {
			return "", "burn" // what a bolt left
		}
		return "", "light"
	}
	name = skillName(b.weapon, b.n)
	switch {
	case name == "shield_slam":
		return name, "massive"
	case b.n > 0 || b.step == combat.StepFinisher:
		return name, "heavy"
	}
	return name, "light"
}

// gained is XP, and the levels it gives.
func (d *director) gained(g *game, e proto.Progress) {
	if !g.levels.seen || e.For == proto.XPNone && e.XP == 0 {
		if g.levels.seen && e.Character.Level == g.progress.Character.Level && picked(g.progress.Character, e.Character) {
			d.here("menus.pick")
		}
		return // the join tells what is, not what came
	}
	switch was := g.progress.Character; {
	case e.Character.Level > was.Level:
		d.here("progress.level_up")
	case weaponsRose(was, e.Character):
		d.here("progress.weapon_level")
	case e.XP > 0:
		d.here("progress.xp")
	}
}

func weaponsRose(was, now progress.Character) bool {
	for f := range now.Weapons {
		if now.Weapons[f].Level > was.Weapons[f].Level {
			return true
		}
	}
	return false
}

// picked says whether a perk, a mastery or the bar changed.
func picked(was, now progress.Character) bool {
	return was.Hand == now.Hand && (was.Weapons != now.Weapons || was.Loadout != now.Loadout)
}

// geared is the answer to what the player asked of their gear.
func (d *director) geared(g *game, e proto.Gear) {
	if e.Act == proto.ActNone {
		return
	}
	if e.Refused != proto.Kept {
		d.here("menus.refuse")
		return
	}
	switch e.Act {
	case proto.ActEquip:
		if e.Kit.IsWorn(e.Piece) {
			d.here("menus.equip")
		} else {
			d.here("menus.unequip")
		}
	case proto.ActStand:
		if e.Kit.OnStand(e.Piece) {
			d.here("loot.stand_place")
		} else {
			d.here("menus.unequip")
		}
	case proto.ActCraft:
		d.here("menus.craft")
	case proto.ActUpgrade:
		d.here("menus.upgrade")
	case proto.ActForge:
		d.here("menus.forge")
	case proto.ActBreakDown:
		d.here("menus.break_down")
	case proto.ActGild:
		d.here("menus.gild")
	case proto.ActHearth:
		d.here("menus.upgrade_hearth")
	}
}

// foundApart is how long after one thing found the next is heard.
const foundApart = 0.28

// found is what a win gave: the best of the pieces, then the rest, one
// after the other and not all at once.
func (d *director) found(f gear.Found) {
	var say []string
	best := -1
	if !d.loots.taken { // else it was heard as it was picked up (tookLoot)
		for _, p := range f.Pieces {
			best = max(best, int(p.Rarity))
		}
	}
	d.loots.taken = false
	switch {
	case best >= int(loot.Epic):
		say = append(say, "loot_ember_forged")
	case best >= int(loot.Uncommon):
		say = append(say, "loot_uncommon")
	case best >= 0:
		say = append(say, "loot_common")
	}
	if f.Embers > 0 {
		say = append(say, "loot_ember")
	}
	if f.Fragments > 0 {
		say = append(say, "loot_fragment")
	}
	if len(f.Materials) > 0 {
		say = append(say, "loot_material")
	}
	if f.Essence > 0 {
		say = append(say, "loot_essence")
	}
	for i, s := range say[:min(len(say), 3)] {
		d.out.Cue(audio.Cue{Event: "progress." + s, Pos: d.ears, Delay: foundApart * float64(i)})
	}
}

// party is a call from a friend, and who came and went.
func (d *director) party(g *game, e proto.Party) {
	was := g.party
	if len(was.Members) == 0 {
		return // the first word of it, on joining
	}
	switch {
	case len(e.Members) > len(was.Members):
		d.here("progress.party_join")
	case len(e.Members) < len(was.Members):
		d.here("progress.party_leave")
	case len(e.Invites) > len(was.Invites):
		d.here("progress.party_invite")
	}
}

// sparred is a run in the training grounds.
func (d *director) sparred(g *game, e proto.SparState) {
	old := 0
	if g.spar != nil && g.spar.run == e.Run {
		old = g.spar.phase
	}
	if old == e.Phase || e.Run > 0 && e.Run == g.sparUI.left {
		return
	}
	switch {
	case e.Phase == proto.SparBanner && e.Wave == 1:
		d.stamped(g, "progress.run_start", d.ears, e.From)
	case e.Phase == proto.SparBanner:
		d.stamped(g, "progress.wave_next", d.ears, e.From)
	case e.Phase == proto.SparClear:
		d.stamped(g, "progress.wave_clear", d.ears, e.From+clearDelay) // with its words
	case e.Phase == proto.SparWon:
		d.stamped(g, "progress.run_won", d.ears, e.From)
		d.won = g.now() + wonFor
	}
}

// dodged is the player's own clean dodge, as the "+1" shows it, and each
// time "Nice moves!" shows a small lift in place of it.
func (d *director) dodged(g *game, e proto.Dodged) {
	s := g.fightRun()
	if e.Who != me || s == nil || !finite(e.At) {
		return
	}
	if (s.streak+1)%niceEvery == 0 {
		d.stamped(g, "progress.nice_moves", d.ears, e.At)
		return
	}
	d.stamped(g, "progress.clean_dodge", d.ears, e.At)
}

// delved is a dungeon run.
func (d *director) delved(g *game, e proto.DungeonState) {
	if g.dungeon != nil && g.dungeon.run == e.Run && g.dungeon.phase == e.Phase {
		return
	}
	at := g.sclock.server(g.now())
	if e.From > 0 {
		at = e.From
	}
	switch e.Phase {
	case proto.DungeonStart:
		d.stamped(g, "progress.run_start", d.ears, at)
	case proto.DungeonWon:
		d.stamped(g, "progress.run_won", d.ears, at)
		d.won = g.now() + wonFor
	}
}

// noted is one of a run's notes. Those that the game also shows from the
// boss or a prop are heard from there.
func (d *director) noted(g *game, e proto.DungeonNote) {
	switch e.Note {
	case proto.NoteLocked:
		d.stamped(g, "keep.lock_shut", d.ears, e.At)
	case proto.NoteOpen:
		d.stamped(g, "keep.door_open", d.ears, e.At)
	case proto.NoteChallenge:
		d.stamped(g, "progress.challenge", d.ears, e.At)
	case proto.NoteEmber:
		d.stamped(g, "progress.loot_ember", d.ears, e.At)
	case proto.NoteCalmed:
		d.stamped(g, "bosses.fight_won", d.ears, e.At)
	case proto.NoteHome:
		d.stamped(g, "progress.party_leave", d.ears, e.At)
	case proto.NoteFamily, proto.NoteStarted:
		d.here("menus.refuse")
	}
}

// secret is a door, a lever or a key of the Keep. It comes to everyone near.
func (d *director) secret(g *game, e proto.SecretNote) {
	sec := g.keepSecrets()
	room, isRoom := sec.Room(e.ID)
	at := d.ears
	if isRoom && len(room.Door) > 0 {
		c := room.Door[len(room.Door)/2]
		at = blockMiddle([3]int{c.X, c.Y, c.Z})
	}
	switch e.Note {
	case proto.SecretOpened, proto.SecretClosed:
		if isRoom && room.Opens == keep.OpenLever {
			for _, l := range sec.Levers {
				if l.Room == room.ID {
					d.cue("keep.lever", blockMiddle(l.At))
				}
			}
		}
		wait := 0.0
		if isRoom && room.Opens == keep.OpenKey && e.Note == proto.SecretOpened {
			d.cue("keep.lock_open", at)
			wait = 0.5
		}
		d.out.Cue(audio.Cue{Event: "keep.door_open", Pos: at, Delay: wait})
	case proto.SecretFound:
		if e.Who == me {
			d.here("keep.secret_found")
		}
	case proto.SecretKey:
		d.here("keep.key_take")
	case proto.SecretNeedKey, proto.SecretInside, proto.SecretHave:
		d.here("keep.lock_shut")
	}
}

// keepNote is a chest or a bounty of the Keep.
func (d *director) keepNote(g *game, e proto.KeepNote) {
	at := d.ears
	for _, c := range g.keepLoot.chests {
		if c.ID == e.ID {
			at = up(c.Pos, 0.5)
		}
	}
	switch e.Note {
	case proto.NoteChestOpened:
		d.cue("keep.chest_open", at)
	case proto.NoteChestEmpty:
		d.cue("keep.chest_empty", at)
	case proto.NoteTook:
		d.here("keep.bounty_take")
	case proto.NoteCounted:
		d.here("keep.bounty_count")
	case proto.NoteDone:
		d.here("keep.bounty_done")
	case proto.NoteClaimed:
		d.here("keep.bounty_claim")
	case proto.NoteNotOffered, proto.NoteNotDone, proto.NoteFar:
		d.here("menus.refuse")
	}
}

func blockMiddle(c [3]int) [3]float64 {
	return [3]float64{float64(c[0]) + 0.5, float64(c[1]) + 0.5, float64(c[2]) + 0.5}
}
