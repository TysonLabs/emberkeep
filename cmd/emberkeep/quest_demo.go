package main

import (
	"flag"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The -quest-screen flag (#464): with -screenshot, one of the quests'
// screens with a sample keeper's journal and sample quests, sent as the
// server would send them. The quest book is also in -menu.

var questWalk = flag.Int("quest-walk", 0, "with -quest-screen trail: stand this many blocks along the trail (#502)")

var questScreen = flag.String("quest-screen", "", "with -screenshot and -fight: a screen of the quests with a sample keeper (#464): "+strings.Join(questScreens, ", "))

var questScreens = []string{"objective", "tick", "count", "talk", "more", "answers", "bubble", "hint", "mark", "edge", "trail", "prop", "done", "weapon", "hall", "wakes", "lessons", "ready", "welcome_back", "banner", "carried", "pin", "pause", "far", "side", "glow", "ring", "hold", "mirrors", "turn", "sneeze", "corner", "arms", "worn", "rope", "looks", "looks_done", "any_order", "lasting", "told", "keepsake", "cape", "tracker"}

// demoQuests are the sample quests: not the game's own.
func demoQuests() *quest.Book {
	b := &quest.Book{Cast: quest.Built().Cast}
	add := func(id, name, chapter, giver, icon string, needs quest.Needs, w quest.Rewards, m ...quest.Memory) *quest.Quest {
		q := &quest.Quest{ID: id, Name: name, Chapter: chapter, Order: len(b.Quests) + 1, Giver: giver, Icon: icon, Needs: needs, Rewards: w, Memories: m}
		if w.XP == 0 {
			q.Rewards.XP, q.Rewards.Essence = 60, 10
		}
		q.Steps = []quest.Step{{ID: "ask", Kind: quest.KindTalk, Objective: "Talk to " + demoName(b, giver) + ".", Icon: "talk", Talk: &quest.TalkTo{Who: giver, Talk: "ask"}}}
		q.Talks = []quest.Talk{{ID: "ask", Lines: []quest.Line{{Who: giver, Text: "Can you help me?"}}}}
		b.Quests = append(b.Quests, q)
		return q
	}
	after := func(ids ...string) quest.Needs { return quest.Needs{Quests: ids} }
	seat := func(who string) quest.Rewards {
		return quest.Rewards{XP: 120, Essence: 15, Seats: []string{who}}
	}
	add("first_spark", "The First Spark", "lessons", "pip", "sword", quest.Needs{}, quest.Rewards{XP: 40, Weapon: "sword_shield"},
		quest.Memory{ID: "small_light", Name: "A Small Light", Text: "Pip was the last ember in the great fire. Pip says it was the best one."})
	add("straight_arrow", "Straight as an Arrow", "lessons", "pip", "bow", after("first_spark"), quest.Rewards{XP: 40, Weapon: "bow"})
	add("warm_hands", "Warm Hands", "lessons", "pip", "fire_staff", after("straight_arrow"), quest.Rewards{XP: 40, Weapon: "fire_staff"})
	add("sleepy_garden", "The Sleepy Garden", "household", "gardener", "flower", after("first_spark"), seat("gardener"),
		quest.Memory{ID: "last_night", Name: "The Last Night", Text: "The Gardener says everyone left quietly, in the evening, carrying the seeds."},
		quest.Memory{ID: "tall_flowers", Name: "Tall Flowers", Text: "The flowers grew this tall because someone read to them."})
	soup := add("missing_ladle", "The Missing Ladle", "household", "cook", "pot", after("first_spark"), seat("cook"),
		quest.Memory{ID: "loud_night", Name: "The Loud Night", Text: "The Cook says everyone left loudly, at breakfast, carrying the soup."},
		quest.Memory{ID: "big_spoon", Name: "The Big Spoon", Text: "The spoon was a door once. It is a long story, and it is about soup."})
	soup.Props = []quest.Prop{{ID: "herb", Name: "the herbs", Model: "herb"}}
	soup.Talks = []quest.Talk{
		{ID: "ask", Lines: []quest.Line{
			{Who: "cook", Text: "My soup is almost ready. It has been almost ready for 300 years."},
			{Who: "cook", Text: "It needs three herbs. I would go myself, but I am on a break.", Clip: "laugh"},
			{Who: "cook", Text: "The first soup was only hot water. People were very polite about it.", More: true},
			{Who: "cook", Text: "Will you help me?"},
		}, Choices: []quest.Choice{
			{ID: "yes", Text: "Yes! I like soup.", Then: "off"}, {ID: "how", Text: "How long is your break?", Then: "off"},
			{ID: "shoe", Text: "Is that a shoe in there?", Then: "off"}, {ID: "no", Text: "I am more of a cake person.", Then: "off"},
		}},
		{ID: "off", Lines: []quest.Line{{Who: "cook", Text: "Good answer. The herbs grow in the garden."}}},
	}
	soup.Steps = append(soup.Steps,
		quest.Step{ID: "herbs", Kind: quest.KindFind, Objective: "Find three herbs in the garden.", Icon: "herb", Find: &quest.Find{Prop: "herb", Count: 3},
			Hints: quest.Hints{Nudge: "I can smell herbs. Or it is my own foot.", Show: "The green herbs are by the gold mark. Follow the lights!"}},
		quest.Step{ID: "bring", Kind: quest.KindCarry, Objective: "Bring the herbs to the Cook.", Icon: "basket", Carry: &quest.Carry{Prop: "herb", Count: 3}},
		quest.Step{ID: "taste", Kind: quest.KindTalk, Objective: "Taste the soup.", Icon: "pot", Talk: &quest.TalkTo{Who: "cook", Talk: "off"}})
	add("late_again", "Slightly Overdue", "household", "librarian", "book", after("first_spark"), seat("librarian"),
		quest.Memory{ID: "the_fine", Name: "The Fine", Text: "The library never charged anyone. The Librarian only liked the letters."})
	add("nobody_said", "Nobody Said Stop", "household", "captain", "shield", quest.Needs{Quests: []string{"late_again"}, Level: 9, Weapon: "ember_censer"}, seat("captain"),
		quest.Memory{ID: "the_order", Name: "The Order", Text: "The Captain was told to wait one minute."})
	add("hide", "Hide and Seek", "household", "giant_child", "find", after("missing_ladle"), seat("giant_child"),
		quest.Memory{ID: "best_place", Name: "The Best Place", Text: "Nobody ever looked behind the waterfall."})
	add("night_light", "The Night Light", "odd_jobs", "ghost", "lantern", after("first_spark"), quest.Rewards{XP: 60, Essence: 10, Opens: []string{"night_light"}},
		quest.Memory{ID: "who_haunts", Name: "Who Haunts Whom", Text: "The ghost is afraid of the burglar. The burglar is afraid of the ghost."})
	add("moon", "The Moon Has Moved", "odd_jobs", "stargazer", "star", after("late_again"), seat("stargazer"),
		quest.Memory{ID: "old_map", Name: "An Old Map of the Sky", Text: "One star on it is a crumb."})
	add("warm_floor", "A Warm Floor", "warm_thing", "old_keeper", "ember", quest.Needs{Level: 12}, quest.Rewards{XP: 300, Essence: 40},
		quest.Memory{ID: "under", Name: "Under the Mountain", Text: "Something down there is warm, and it snores."})
	return b
}

func demoName(b *quest.Book, id string) string {
	if m, ok := b.Cast.Member(id); ok {
		return m.Name
	}
	return idWords(id)
}

// demoJournal gives the game the sample quests and the sample keeper's
// journal: some done, one on its way at step, some ready.
func demoJournal(g *game, step string, count int) {
	g.quests.book = demoQuests()
	c := sampleKeeper()
	c.Hand = progress.SwordShield
	c.Weapons[progress.FireStaff].Unlocked, c.Weapons[progress.EmberCenser].Unlocked = false, false
	g.progress.Character = c
	j := quest.Journal{Following: "missing_ladle"}
	for _, id := range []string{"first_spark", "sleepy_garden", "late_again"} {
		j = j.With(quest.Entry{ID: id, Done: true})
		for _, m := range g.quests.book.Quest(id).Memories {
			j, _ = j.Remember(m.ID)
		}
	}
	j, _ = j.Remember("loud_night")
	for _, who := range []string{"pip", "gardener", "librarian", "cook"} {
		j, _ = j.Meet(who)
	}
	if step != "" {
		j = j.With(quest.Entry{ID: "missing_ladle", Step: step, Count: count})
	}
	g.questHears(proto.Journal{Journal: j})
	g.quests.calmIn = 0
}

// showQuests shows what a -menu picture of the quest book names, and says
// whether it was one.
func showQuests(g *game, what string) bool {
	tab, ok := map[string]int{"quests": bookQuests, "story": bookStory, "greathall": bookHall}[what]
	if !ok {
		return false
	}
	demoJournal(g, "herbs", 1)
	g.toggleGuide()
	g.guide.board, g.guide.hearth.open = false, false
	g.openQuests()
	g.quests.log.tab = tab
	return true
}

// showQuestScreen shows what the -quest-screen flag names.
func showQuestScreen(g *game, what string) error {
	if !slices.Contains(questScreens, what) {
		return fmt.Errorf("-quest-screen %q: the screens are %s", what, strings.Join(questScreens, ", "))
	}
	if showStepScreen(g, what) {
		return nil // quest_demo_steps.go
	}
	q := &g.quests
	p := g.player.Pos
	fx, _, fz := g.cam.Forward()
	long := math.Hypot(float64(fx), float64(fz))
	ahead := func(far, side float64) [3]float64 {
		x, z := float64(fx)/long, float64(fz)/long
		at := [3]float64{p[0] + x*far - z*side, 0, p[2] + z*far + x*side}
		at[1] = floorUnder(g.valley, at[0], p[1]+6, at[2])
		return at
	}
	mark := func(marks ...[3]float64) {
		g.questHears(proto.QuestMarker{Quest: "missing_ladle", Step: "herbs", Marks: marks, Within: 3})
	}
	settle := func() {
		for range 400 { // the way is worked out a little a frame
			g.passTrail(questEyesEvery)
		}
	}
	demoJournal(g, "herbs", 1)
	switch what {
	case "tick":
		demoJournal(g, "bring", 0)
		q.doneLeft = questTickTime - 0.3
	case "count":
		g.questHears(proto.QuestNote{Note: proto.NoteQuestCounted, Quest: "missing_ladle", Step: "herbs", Count: 2, Of: 3, Who: me})
	case "talk", "more", "answers":
		g.questHears(proto.TalkOpened{Quest: "missing_ladle", Talk: "ask", Who: "cook"})
		if t := q.talk; what != "talk" {
			t.at = 1
			if what == "answers" {
				t.at = 3
			}
		}
		q.talk.age = 1
	case "pause", "far", "side", "glow": // quest_people.go, with a real quest
		q.book = quest.Written()
		demoTalk := func(id, step, talk, who string) {
			j := quest.Journal{Following: id}.With(quest.Entry{ID: id, Step: step})
			g.questHears(proto.Journal{Journal: j})
			g.questHears(proto.TalkOpened{Quest: id, Talk: talk, Who: who})
			q.doneLeft = 0
		}
		switch what {
		case "pause":
			demoTalk("last_brick", "zigzag", "cow", "pip")
			g.passQuests(1.4)
		case "far":
			demoTalk("last_brick", "corner", "shelf", "mason")
			g.passQuests(1.4)
			g.castAt(proto.CastAt{Who: "librarian", Shown: true, Awake: true, Pos: ahead(-120, 0)})
			q.talk.at, q.talk.age = 1, 2
		case "side", "glow":
			demoTalk("soup_of_the_century", "taste", "taste", "cook")
			t := q.talk
			t.at, t.age = len(t.talk.Lines)-1, 60
			q.shown = what == "glow"
			if what == "side" {
				g.others = map[int]*other{2: {name: "Bob"}, 3: {name: "Cat"}, 4: {name: "Dan"}}
				for i := range 3 {
					g.questHears(proto.TalkAnswered{Who: i + 2, Quest: t.of.Quest, Talk: t.of.Talk, Choice: t.talk.Choices[i%len(t.talk.Choices)].ID})
				}
			}
		}
	case "bubble", "hint":
		if what == "bubble" { // a small talk; a hint is in the tracker
			g.castAt(proto.CastAt{Who: "pip", Shown: true, Awake: true, Pos: ahead(7, 0), Yaw: math.Atan2(-float64(fz), -float64(fx))})
			q.bubbles = append(q.bubbles, questBubble{who: "pip", lines: []string{"I can smell herbs. Or it is my own foot."}, age: 1})
		} else {
			g.questHears(proto.QuestNote{Note: proto.NoteQuestShow, Quest: "missing_ladle", Step: "herbs"})
		}
	case "tracker": // all that can come up at once (quest_tracker.go)
		demoStep(g, "large_chair", "chair")
		g.quests.journal = g.quests.journal.With(quest.Entry{ID: "large_chair", Step: "chair", Count: 1, Marks: []string{"giant_seat"}})
		mark(ahead(16, 0))
		g.giveHint(g.questBook().Quest("large_chair").Steps[0].Hints.Nudge)
		g.addNews(g.questBook().Quest("late_book"), "New quest!")
		g.party.Members = []proto.PartyKeeper{{Who: me, Name: "Ann", Weapon: progress.SwordShield}, {Who: 2, Name: "Bob", Weapon: progress.EmberCenser}, {Who: 3, Name: "Cat", Weapon: progress.Bow}}
		settle()
	case "mark", "prop":
		mark(ahead(16, 0), ahead(24, 9))
		if what == "prop" {
			for i, at := range [][3]float64{ahead(14, -1.6), ahead(16, 1.4), ahead(20, -1)} {
				g.questHears(proto.QuestProp{Quest: "missing_ladle", Prop: "herb", Spot: i + 1, State: proto.PropHere, Pos: at})
			}
		}
		settle()
	case "edge":
		mark(ahead(-30, 12))
		settle()
	case "trail":
		if at, _, ok := oldKeepersPlace(g.valley, g.land); ok {
			mark(at) // beside the fire in the Great Hall
		}
		settle()
		if way := q.trail.path; *questWalk > 0 && way != nil { // so far along it
			i := min(*questWalk, len(way.way)-1)
			at, to := way.way[i].middle(), way.way[min(i+8, len(way.way)-1)].middle()
			yaw := math.Atan2(to[2]-at[2], to[0]-at[0])
			g.player.Pos, g.cam.Yaw, g.facing = at, float32(yaw), float32(yaw)
			settle()
		}
	case "wakes", "lessons": // a new keeper (quest_first.go)
		g.progress.Character = progress.Newcomer()
		g.wield(progress.NoWeapon)
		g.quests = questTold{heard: true}
		g.openWake(map[string]string{"wakes": wakeHello, "lessons": wakeWhich}[what])
		g.quests.talk.age = 1
	case "ready", "welcome_back": // a quest that waits, and Pip's hello to an old friend (quest_ready.go)
		j := quest.Journal{}
		if what == "ready" {
			j = j.With(quest.Entry{ID: "small_fire", Done: true})
		}
		g.quests = questTold{heard: true, sample: true, journal: j}
		if what == "welcome_back" {
			g.openWake(wakeBack)
			g.quests.talk.age = 1
			break
		}
		if !slices.ContainsFunc(g.folk, func(c castSpot) bool { return c.Key == "pip" }) {
			g.castAt(proto.CastAt{Who: "pip", Shown: true, Awake: true, Pos: ahead(14, 1), Yaw: math.Atan2(-float64(fz), -float64(fx))})
		}
		settle()
	case "banner": // by the hearth, and over the party's cards (quest_banner.go)
		j := q.journal
		j.Opens = append(slices.Clone(j.Opens), partyBanner)
		g.questHears(proto.Journal{Journal: j})
		g.party.Members = []proto.PartyKeeper{{Who: me, Name: "Ann", Weapon: progress.SwordShield}, {Who: 2, Name: "Bob", Weapon: progress.EmberCenser}, {Who: 3, Name: "Cat", Weapon: progress.Bow}}
	case "carried":
		demoJournal(g, "bring", 0)
		g.questHears(proto.QuestProp{Quest: "missing_ladle", Prop: "herb", Spot: 1, State: proto.PropCarried, Who: me, Pos: p})
		q.doneLeft = 0
	case "any_order": // three steps at once (quest_group.go)
		q.book = quest.Written()
		g.questHears(proto.Journal{Journal: quest.Journal{Following: "forgotten_song"}.With(quest.Entry{ID: "forgotten_song", Step: "low_note"})})
		q.done, q.doneLeft = objective{}, 0
	case "lasting": // all that quests give for good (quest_lasting.go)
		j := q.journal
		j.Opens = slices.Clone(quest.Lasting)
		g.questHears(proto.Journal{Journal: j})
		q.done, q.doneLeft = objective{}, 0
	case "cape": // on the player and three friends, one of them seen from behind (quest_cape.go)
		j := q.journal
		j.Opens = []string{quest.BlanketCape}
		g.questHears(proto.Journal{Journal: j})
		for i, name := range []string{"Bob", "Cy", "Di"} {
			yaw := math.Atan2(float64(fz), float64(fx)) + []float64{0, math.Pi / 2, math.Pi}[i]
			g.hear([]proto.Event{proto.Player{Who: me + 1 + i, Name: name, Pos: ahead(5, float64(i-1)*2.5), Yaw: yaw},
				proto.Outfit{Who: me + 1 + i, Keepsakes: []string{quest.BlanketCape}}})
		}
	case "told": // the ring of light over the Keep (quest_told.go)
		q.book, q.age = quest.Written(), 5
		g.hearTold(proto.QuestTold{Who: 2, Quest: "forgotten_song", Step: "bell_rings", At: 1})
		q.ring.from = q.age - ringTime*0.25
	case "pin": // no way there: the pin over it, and no lights
		mark([3]float64{p[0] + 60*float64(fx)/long, p[1] + 60, p[2] + 60*float64(fz)/long})
		settle()
	case "done", "weapon", "keepsake":
		id, t := "sleepy_garden", progress.NoWeapon
		if what != "done" {
			id, t = "first_spark", progress.SwordShield
			if l := quest.Written().Quest(*questLooks); *questLooks != questLooksFirst && l != nil {
				// -quest-looks says whose reward.
				q.book, id = quest.Written(), l.ID
				t, _ = progress.TypeByID(l.Rewards.Weapon)
			}
		}
		w := q.book.Quest(id).Rewards
		g.questHears(proto.QuestReward{Quest: id, XP: w.XP, Essence: w.Essence, Type: t})
		q.rewardAge = 0.7
		if what == "weapon" && g.progress.Character.Hand == t {
			g.progress.Character.Hand = progress.SwordShield // it is new to them
		}
		if t.Built() {
			g.progress.Character.Unlock(t)
		}
		if what == "keepsake" { // the second page
			q.rewardPage = min(1, len(g.rewardPages())-1)
		}
	case "hall":
		// Everyone is home but one, to see that all fit.
		j := q.journal
		for _, l := range q.book.Quests {
			j = j.With(quest.Entry{ID: l.ID, Done: true})
			for _, m := range l.Memories {
				j, _ = j.Remember(m.ID)
			}
		}
		for _, m := range q.book.Cast.Members {
			if m.Seat > 1 {
				l := q.book.Quests[0]
				l.Rewards.Seats = append(l.Rewards.Seats, m.ID)
			}
		}
		g.questHears(proto.Journal{Journal: j})
		q.done, q.doneLeft = objective{}, 0
		if at, yaw, ok := oldKeepersPlace(g.valley, g.land); ok {
			g.folk = append(g.folk, castSpot{Key: "old_keeper", Who: "old_keeper", At: at, Yaw: yaw, Rest: castmodel.Sit})
		}
	}
	return nil
}
