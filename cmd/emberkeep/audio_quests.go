package main

import (
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The sounds of the quests, their talks and the charms (docs/audio.md,
// "Quests"). The server's notes say what is done; a talk and the end of a
// quest are heard as menus are, from what the screen shows (audio_menus.go).

// answeredFor is how long after an answer the talk it leads to is the same
// talk going on, in seconds.
const answeredFor = 1.0

// noteSounds are what the notes of the quests sound like. The nudges are
// Pip's small bubbles.
var noteSounds = map[int]string{
	proto.NoteQuestTaken:   "quests.taken",
	proto.NoteQuestStep:    "quests.step_done",
	proto.NoteQuestCounted: "quests.step_count",
	proto.NoteQuestDone:    "quests.done",
	proto.NoteQuestRefused: "menus.refuse",
	proto.NoteQuestAgain:   "quests.note_wrong",
	proto.NoteQuestJoined:  "progress.party_join",
}

// propSounds are what a quest's things sound like as they are done, by the
// end of their model's name. The others are heard as the blow that does them
// and the count that goes up.
var propSounds = []struct{ model, event string }{
	{"_lantern", "quests.brazier_lit"},
	{"_brazier", "quests.brazier_lit"},
	{"_pot", "skills.burning_ground_hit"},
	{"_bucket", "skills.burning_ground_hit"},
	{"_log", "building.break_wood"},
	{"_wall", "building.break_wood"},
	{"_branch", "building.break_wood"},
	{"_bramble", "building.break_leaves"},
	{"_thirsty", "movement.splash_small"},
	{"_wheel", "building.place_wood"},
	{"_flower_moon", "building.place_leaves"},
	{"_flower_sun", "building.place_leaves"},
	{"_flower_drop", "building.place_leaves"},
}

func propSound(model string) string {
	if strings.Contains(model, "_take_") {
		return "quests.prop_take"
	}
	for _, p := range propSounds {
		if strings.HasSuffix(model, p.model) {
			return p.event
		}
	}
	return ""
}

// questHears takes what the server says of the quests, before the game does.
// What it tells on the way into a world was so before.
func (d *director) questHears(g *game, e proto.Event) {
	if d.first {
		return
	}
	switch e := e.(type) {
	case proto.QuestNote:
		if n := noteSounds[e.Note]; n != "" {
			d.stamped(g, n, d.ears, e.At)
		}
	case proto.Journal:
		was := g.quests.journal
		switch {
		case !g.quests.heard:
		case len(e.Journal.Memories) > len(was.Memories):
			d.here("quests.memory_found")
		case e.Journal.KnowsAll && !was.KnowsAll:
			d.here("quests.keepsake") // four weapons at once
		}
	case proto.QuestProp:
		d.propChanged(g, e)
	case proto.CastAt:
		for _, s := range g.folk {
			if s.Key == e.Who && s.Asleep && e.Shown && e.Awake {
				d.cue("quests.brazier_lit", up(e.Pos, 1))
				d.cue("quests.giant_wakes", up(e.Pos, 3))
			}
		}
	case proto.QuestTold:
		d.toldHeard(g, e) // quest_told.go
	case proto.CharmUsed:
		d.charmed(g, e)
	}
}

// waypointSounds is the soft chime of coming to the waypoint (waypoint.go).
func (d *director) waypointSounds(g *game) {
	if n := g.waypoint.reached; n != d.reached {
		d.reached = n
		d.here("codex.found")
	}
}

// propChanged hears one of a quest's things picked up or done. One that was
// not known is there, and is no news.
func (d *director) propChanged(g *game, e proto.QuestProp) {
	was, known := g.quests.props[questThing{e.Quest, e.Prop, e.Spot}]
	if !known || was.State == e.State || !finite(e.Pos[0], e.Pos[1], e.Pos[2]) {
		return
	}
	event := ""
	switch e.State {
	case proto.PropCarried:
		event = "quests.prop_take"
	case proto.PropDone:
		if q := g.questBook().Quest(e.Quest); q != nil {
			if p, ok := q.Prop(e.Prop); ok {
				event = propSound(p.Model)
			}
		}
		if event == "" && was.State == proto.PropCarried {
			event = "building.place_small"
		}
	}
	if event != "" {
		d.cue(event, up(e.Pos, 0.5))
	}
}

// charmSounds are the cues of the keepsakes (data/gear/keepsakes.json), each
// so many times, seconds apart.
var charmSounds = map[string]struct {
	event string
	times int
	every float64
}{
	"boo":     {"quests.charm_boo", 1, 0},
	"lullaby": {"quests.lullaby_charm", 3, 3.2},
	"whistle": {"quests.charm_whistle", 1, 0},
}

// charmed is a charm that is used: heard from its keeper, or for a mark whose
// keeper is not here, from the mark.
func (d *director) charmed(g *game, e proto.CharmUsed) {
	k, ok := gear.KeepsakeOf(e.Keepsake)
	if !ok || !finite(e.From, e.At[0], e.At[1], e.At[2]) {
		return
	}
	at, here := d.of(g, e.Who)
	if !here {
		at = e.At
	}
	if g.sclock.server(g.now())-e.From > audio.Late {
		return // it was used before the player came
	}
	for _, f := range k.Effects {
		s, ok := charmSounds[f.Cue]
		if !ok {
			continue
		}
		for i := range s.times {
			d.stamped(g, s.event, up(at, 1.5), e.From+s.every*float64(i))
		}
	}
}

// answered is an answer in a talk, or a lesson picked.
func (d *director) answered(g *game) {
	d.answer = g.now()
	d.here("menus.confirm")
}

// goesOn says whether a talk that opens or closes now does it for an answer
// a moment ago.
func (d *director) goesOn(g *game) bool {
	return d.answer > 0 && math.Abs(g.now()-d.answer) < answeredFor
}

// talkSeen is what a talk and the end of a quest show.
type talkSeen struct {
	talk   string // the talk on the screen, or ""
	line   int
	reward int // how many ends of quests wait, with one on the screen
}

func talkNow(g *game) (n talkSeen) {
	if g.talkOpen() {
		t := g.quests.talk
		n.talk, n.line = t.of.Quest+" "+t.talk.ID, t.at
	}
	if g.rewardOpen() {
		n.reward = len(g.quests.rewards)
	}
	return n
}

// leadsTo gives the talks that the answers of Pip's own talk go to
// (quest_first.go); the server's are told by a TalkAct.
func leadsTo(g *game) (out []string) {
	if t := g.quests.talk; t != nil && t.wake {
		for _, c := range t.talk.Choices {
			out = append(out, " "+c.ID)
		}
	}
	return out
}

// bubbleShows says whether a small bubble shows over a speaker.
func bubbleShows(g *game) bool {
	b := g.quests.bubbles
	return len(b) > 0 && !g.questModal() && !g.busy() && !b[0].waiting()
}

// bubbleNow names the small bubble that shows, or gives "".
func bubbleNow(g *game) string {
	if b := g.quests.bubbles; bubbleShows(g) {
		return b[0].speaker() + " " + strings.Join(b[0].lines[len(b[0].lines)-1:], "")
	}
	if h := g.quests.tracked.hint; h != "" && g.questLineShown() && !g.questModal() {
		return "pip " + h // his hint, in the tracker
	}
	return ""
}

// rewardShown is the end of a quest coming on the screen.
func (d *director) rewardShown(g *game) {
	if r := g.quests.rewards[0]; r.Piece != 0 || r.Type.Built() {
		d.here("quests.keepsake")
		return
	}
	d.here("menus.open")
}
