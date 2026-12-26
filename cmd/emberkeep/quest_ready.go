package main

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A quest that waits (#467, docs/ui.md "Quests"): while a keeper is on none
// and one is ready, the way to its giver shows as the way of a quest does: a
// gold star over them and on the Map, the trail, and in the place of
// the objective a soft line. So the end of one quest is never the end of the
// marks.

// pointedAt is the quest that waits, and who offers it, where: its giver, or
// Pip while the giver sleeps. With no quest it is the Starter Weapon Rack.
type pointedAt struct {
	quest *quest.Quest
	who   string
	at    [3]float64
}

// readyOf gives the first quest a keeper may take now that is one of some, or
// nil. One who knows all the lessons is offered them last, and of the lessons
// the one of a weapon they have, as from the rack (rack.go), after the others.
func (g *game) readyOf(some func(*quest.Quest) bool) *quest.Quest {
	var lesson *quest.Quest
	for _, l := range g.questLines() {
		if l.quest == nil || !some(l.quest) || g.standing(l.quest).state != questReady {
			continue
		}
		first, knows := l.quest.Chapter == quest.Chapters[0].ID, g.quests.journal.KnowsAll
		if !first && !knows && lesson != nil {
			break // no other lesson waits
		}
		if f, ok := progress.TypeByID(l.quest.Rewards.Weapon); !first || !knows && ok && !g.progress.Character.Has(f) {
			return l.quest
		}
		if lesson == nil {
			lesson = l.quest
		}
	}
	return lesson
}

// pointed gives the quest to point at, and false when there is none: the
// keeper follows one, put one aside on purpose, is away from the land, or
// knows all that is left. Pictures and benches, whose keeper starts armed,
// have none but the one that is of it.
func (g *game) pointed() (pointedAt, bool) {
	q := &g.quests
	if !q.heard || startArmed && !q.sample || g.at.realm != proto.Land || q.doneLeft > 0 || g.spar != nil || g.dungeon != nil || g.ward != nil {
		return pointedAt{}, false
	}
	if q.journal.Following != "" || slices.ContainsFunc(q.journal.Quests, func(e quest.Entry) bool { return !e.Done && g.questBook().Quest(e.ID) != nil }) {
		return pointedAt{}, false
	}
	if g.rackFirst() {
		at, ok := g.land.StarterRack()
		return pointedAt{at: at}, ok // the first weapon, before any quest (rack.go)
	}
	where := func(who string) int {
		return slices.IndexFunc(g.folk, func(c castSpot) bool { return c.Key == who })
	}
	next := g.readyOf(func(l *quest.Quest) bool { return where(l.OfferedBy(q.journal)) >= 0 })
	if next == nil || q.journal.KnowsAll && next.Chapter == quest.Chapters[0].ID {
		return pointedAt{}, false
	}
	who := next.OfferedBy(q.journal)
	return pointedAt{quest: next, who: who, at: g.folk[where(who)].At}, true
}

// lineNow gives what the line at the top left says: the objective, the one
// just done with its tick, or the quest that waits.
func (g *game) lineNow() (objective, bool) {
	if g.quests.doneLeft > 0 {
		return g.quests.done, true
	}
	if o, ok := g.objective(); ok {
		if key, ok := g.keyFirst(o); ok {
			st := *o.step
			st.Objective, st.Icon = "First take "+key+".", "key_gold"
			o.step, o.count, o.of = &st, 0, 1
		}
		return o, true
	}
	p, ok := g.pointed()
	if !ok || g.hushed() {
		return objective{}, false
	}
	if p.quest == nil {
		return objective{step: &quest.Step{Objective: rackFind, Icon: "sword_shield", Kind: quest.KindTalk}, of: 1, soft: true}, true
	}
	words := g.castName(p.who) + " needs your help."
	if p.who != p.quest.Giver {
		words = g.castName(p.who) + " knows who needs your help."
	}
	if p.quest.Chapter == quest.Chapters[0].ID {
		words = g.castName(p.who) + " has a lesson for you."
	}
	return objective{quest: p.quest, step: &quest.Step{Objective: words, Icon: p.quest.Icon, Kind: quest.KindTalk}, of: 1, soft: true}, true
}

// keyFirst gives the name of the key a keeper has yet to take before their
// objective can be done: the server marks where it lies in place of the shut
// lock (quest_keep.go there).
func (g *game) keyFirst(o objective) (string, bool) {
	m := g.quests.marker
	if g.at.realm != proto.Land || len(m.Marks) == 0 || m.Quest != o.quest.ID || m.Step != o.step.ID {
		return "", false
	}
	if f := o.step.Find; f != nil {
		if pr, _ := o.quest.Prop(f.Prop); pr.Keep == "key" {
			return "", false // that is the objective itself
		}
	}
	sec := g.keepSecrets()
	for _, r := range sec.Rests {
		at := [3]float64{float64(r.At[0]) + 0.5, float64(r.At[1]), float64(r.At[2]) + 0.5}
		if k, ok := sec.Key(r.Key); ok && !g.secrets.finds.Has(r.Key) && slices.Contains(m.Marks, at) {
			return k.Name, true
		}
	}
	return "", false
}

// hushed says whether the keeper put Pip's offer away: the star stays, and
// the line and the trail do not.
func (g *game) hushed() bool { return g.quests.notNow && g.oldFriend() }

// oldFriend says whether the keeper has weapons from before the lessons, and
// was never on one: Pip says hello to them too, once, and offers the lessons.
func (g *game) oldFriend() bool {
	j := g.quests.journal
	return g.quests.heard && (!startArmed || g.quests.sample) && len(j.Quests) == 0 && !j.KnowsAll && !g.unarmed() && len(g.firstLessons()) > 0
}

// seenPip keeps that Pip has said hello, as the Sparring card is kept.
func (g *game) seenPip() {
	g.settings.SeenPip = true
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}
