package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The quest engine (#462, docs/quests.md "How the server plays a quest").
//
// The rules of a step are package quest's: a Did goes in and an entry comes
// out. This file and the other quest_*.go feed them. What lasts is the
// keeper's journal, which is saved; everything here (player.q) is of the
// moment, and is made again from the journal: after a restart a keeper is on
// the same step, with every thing back at its place.
//
// Nothing a keeper does, and no order of things, may leave a quest stuck, and
// nothing in a quest changes a block of the world. A request that may not be
// done changes nothing.
//
// The parts: quest_talk.go (talks), quest_place.go (where things are),
// quest_props.go (things to take, carry and use), quest_walk.go (walking with
// someone, and catching them), quest_fight.go (creatures of a step),
// quest_scene.go (set pieces), quest_build.go (what a house needs),
// quest_view.go (what each keeper is told) and quest_give.go (rewards).

const (
	questEvery  = 0.1  // seconds between two looks at the quests
	questShare  = 32.0 // friends of a party this near move on together, in blocks
	questNudge  = 90.0 // seconds without progress until the first hint
	questShow   = 180.0
	questWait   = 60.0 // the longest a talk that is open holds a scene up
	questAnswer = 300  // a talk nobody ended is over after this
)

// questing is what the server keeps of a keeper's quests besides their
// journal: nothing of it is saved.
type questing struct {
	// helps is the friend they help, on a quest they have done themselves.
	helps struct {
		quest string
		who   int
	}
	talks  []questTalk // the first is open
	talkAt float64     // when it opened
	// prize is the quest whose end is on their screen, until prizeTo at the
	// latest, and breathTo when the breath after a talk is over
	// (quest_peace.go).
	prize             string
	prizeTo, breathTo float64

	// key is the step looked at last, stepAt when it began, idle the seconds
	// since anything of it was done, hinted the last hint shown for that
	// (1, 2), and helped whether its answer was shown at all.
	key    string
	stepAt float64
	idle   float64
	hinted int
	helped bool
	drawn  float64 // how far the blow that is being counted was drawn

	hand    *questHand // the thing in hand
	dropped map[questThing][3]float64
	hops    map[questThing]*questHop
	walk    *questWalk
	people  questPeople // quest_people.go

	// What they were told, in world toldIn: only a change is told.
	toldIn int
	props  map[questThing]proto.QuestProp
	cast   map[string]proto.CastAt
	marker proto.QuestMarker

	pendingSupper bool        // they wait for the hall to be made (quest_scene_plan.go)
	scene         *questScene // the set piece they are in
	// left is the step whose scene they walked out of: they come in again
	// when they come up to the way in anew, or a while after leftAt. homeAt is when the engine takes
	// them home from a scene that is over at the latest.
	left   string
	leftAt float64
	homeAt float64

	more  questMore // what the steps of 2.4 keep (quest_more.go)
	slip  questSlip // how far along a way with slips they are (quest_trail.go)
	doors []bool    // which doors of the scene they were told are open (quest_doors.go)

	home questHome // what they built for the quest (quest_home.go)
	film questFilm // the scene in the world they see (quest_film.go)
	tour questTour
	call questCall // who drops in (quest_visit.go)

	room    [3]int // a cell of the room they built, as last found
	checked float64
}

// questThing names one of a quest's things.
type questThing struct {
	quest, prop string
	spot        int
}

// questView is a step as a keeper sees it: their own, or that of the friend
// they help.
type questView struct {
	q  *quest.Quest
	i  int
	s  *quest.Step
	e  quest.Entry
	of *player
}

// key names the step. All steps of a group that may be done in any order are
// one step to it, that of the entry.
func (v questView) key() string {
	if v.s.AnyOrder != "" && v.e.Step != "" {
		return v.q.ID + "/" + v.e.Step
	}
	return v.q.ID + "/" + v.s.ID
}

// questBook gives the quests the server plays: the game's, or a test's, and
// in a Home world with its own marks (quest.HomeWords).
func (s *Server) questBook() *quest.Book {
	b := s.quests
	if b == nil {
		b = quest.Built()
	}
	if !s.land.HasKeep() {
		return b.Home()
	}
	return b
}

// ownView gives the step a keeper is on in a quest they took.
func (s *Server) ownView(p *player, id string) (questView, bool) {
	q := s.questBook().Quest(id)
	e, ok := p.journal.Quest(id)
	if q == nil || !ok || e.Done {
		return questView{}, false
	}
	i := q.Step(e.Step)
	if i < 0 {
		return questView{}, false
	}
	return questView{q: q, i: i, s: &q.Steps[i], e: e, of: p}, true
}

// helpView gives the step of the friend a keeper helps.
func (s *Server) helpView(p *player) (questView, bool) {
	if p.q.helps.quest == "" {
		return questView{}, false
	}
	o := s.at(p.q.helps.who)
	if o == nil || o == p || !slices.Contains(partyOf(p), o) {
		return questView{}, false
	}
	return s.ownView(o, p.q.helps.quest)
}

// current gives the one step a keeper is looking at: their friend's while
// they help, else that of the quest they follow.
func (s *Server) current(p *player) (questView, bool) {
	if v, ok := s.helpView(p); ok {
		return v, true
	}
	return s.ownView(p, p.journal.Following)
}

// views gives every step a keeper has a part in, the current one first.
func (s *Server) views(p *player) []questView {
	var out []questView
	cur, ok := s.current(p)
	if ok {
		out = append(out, cur.open()...)
	}
	for _, e := range p.journal.Quests {
		if v, is := s.ownView(p, e.ID); is && (!ok || v.q != cur.q) {
			out = append(out, v.open()...)
		}
	}
	return out
}

// view gives a keeper's step in a quest by its id.
func (s *Server) view(p *player, id string) (questView, bool) {
	for _, v := range s.views(p) {
		if v.q.ID == id {
			return v, true
		}
	}
	return questView{}, false
}

// shares says whether friend o is by keeper p and on the same step: then
// what one does counts for both.
func (s *Server) shares(p, o *player, v questView) bool {
	if v.s.Own || o == p || !o.here || o.in != p.in || !slices.Contains(partyOf(p), o) || flat(p.pos, o.pos) > questShare {
		return false
	}
	e, ok := o.journal.Quest(v.q.ID)
	return ok && opened(v.q, e, v.i)
}

// credit does what keeper p did to their step, and to that of each friend
// who shares it. A friend never loses anything by it.
func (s *Server) credit(p *player, v questView, d quest.Did) quest.Outcome {
	var friends []*player
	for _, o := range partyOf(p) {
		if s.shares(p, o, v) {
			friends = append(friends, o)
		}
	}
	out := quest.Nothing
	if v.of == p {
		out = s.apply(p, p, v, d)
	}
	for _, o := range friends {
		out = max(out, s.apply(o, p, v, d))
	}
	return out
}

// apply does something keeper by did to keeper p's own entry, which is on
// step v. It tells p of any change.
func (s *Server) apply(p, by *player, v questView, d quest.Did) quest.Outcome {
	e, ok := p.journal.Quest(v.q.ID)
	if !ok || !opened(v.q, e, v.i) {
		return quest.Nothing
	}
	n, out := v.q.Do(e, v.i, d, p.q.helped && p.q.key == v.key())
	count := v.q.Part(n, v.i).Count
	who := 0
	if by != p {
		who = by.number
		if out == quest.Again {
			return quest.Nothing // a friend's slip is no slip of theirs
		}
	}
	if !d.Quiet {
		s.sayMid(p, v, v.s.For(p.journal).SaysAt(d, v.q.Part(e, v.i).Count, count, out))
	}
	note := proto.QuestNote{Quest: v.q.ID, Step: v.s.ID, Of: v.s.Of(), Who: who, At: s.now}
	switch out {
	case quest.Nothing:
		return out
	case quest.Again, quest.Counted:
		note.Note, note.Count = proto.NoteQuestCounted, count
		if out == quest.Again {
			note.Note, note.Prop, note.Spot = proto.NoteQuestAgain, d.Prop, d.Spot
		}
		if had, of, ok := v.s.RoundOf(n, s.questBook().There(v.q, v.i, p.journal)); ok {
			note.Count, note.Of = had, of
		}
		s.setJournal(p, p.journal.With(n))
		p.out = append(p.out, note)
	case quest.StepDone:
		s.stepDone(p, v, n, who)
	}
	if p.q.key == v.key() {
		p.q.idle, p.q.hinted = 0, 0
	}
	return out
}

// setJournal keeps a keeper's journal and tells them.
func (s *Server) setJournal(p *player, j quest.Journal) {
	p.journal, s.dirty = j, true
	p.out = append(p.out, proto.Journal{Journal: j})
}

// stepDone moves a keeper on from a step that is done: to the next, or to the
// end of the quest and its rewards. Both are kept in the same moment, so a
// connection that drops gives neither twice, and loses neither.
func (s *Server) stepDone(p *player, v questView, e quest.Entry, who int) {
	was := v.q.Opened(e)
	e = v.q.Pass(v.q.After(e, v.i), p.journal)
	if v.s.TellAll {
		s.tellAll(p, v)
	}
	if e.Done {
		s.say(p, v.q, v.s.After, "")
		s.questDone(p, v.q, e, who)
		return
	}
	j := p.journal.With(e)
	i := v.q.Step(e.Step)
	next := &v.q.Steps[i]
	s.setJournal(p, meetAll(j.Awake(v.q, i), next))
	p.out = append(p.out, proto.QuestNote{Note: proto.NoteQuestStep, Quest: v.q.ID, Step: next.ID, Of: next.Of(), Who: who, At: s.now})
	s.diaryQuest(p, v.q.ID, next.ID, journal.QuestStep) // #622
	s.say(p, v.q, v.s.After, "")
	if u := next.Use; u != nil && u.Hit != nil && u.Hit.Draw > 0 && p.q.drawn >= u.Hit.Draw {
		return // they drew it all the way already: nothing "only wobbled"
	}
	s.sayOpened(p, v.q, e, was)
}

// questDone ends a quest: the journal keeps what lasts, and its rewards are
// given. Another quest they took is followed next.
func (s *Server) questDone(p *player, q *quest.Quest, e quest.Entry, who int) {
	j := p.journal.With(e)
	followed := j.Following == q.ID
	j = j.Finish(q)
	if followed {
		for _, o := range s.questBook().Quests {
			if x, ok := j.Quest(o.ID); ok && !x.Done {
				j.Following = o.ID
				break
			}
		}
	}
	j = s.questBook().Mend(j) // a step of another may not be theirs any more (quest.When)
	got := s.questGive(p, q)
	s.prizeShown(p, q.ID)
	s.setJournal(p, j)
	s.diaryQuest(p, q.ID, "", journal.QuestDone) // #622
	p.out = append(p.out, proto.QuestNote{Note: proto.NoteQuestDone, Quest: q.ID, Who: who, At: s.now}, got)
	if followed && q.LeadsTo != "" {
		s.takeQuest(p, q.LeadsTo)
	}
}

// stepWho gives the one of the cast a step is about, or "".
func stepWho(st *quest.Step) string {
	switch {
	case st.Talk != nil:
		return st.Talk.Who
	case st.Protect != nil:
		return st.Protect.Who
	case st.Follow != nil:
		return st.Follow.Who
	case st.Chase != nil:
		return st.Chase.Who
	case st.Choose != nil:
		return st.Choose.Who
	}
	return ""
}

// meetAll wakes the one a step is about, for this keeper.
func meetAll(j quest.Journal, st *quest.Step) quest.Journal {
	if who := stepWho(st); who != "" && len(j.Met) < quest.MaxMet {
		j, _ = j.Meet(who)
	}
	return j
}

// questRequest does what a keeper asks of their quests, if it may be done.
// "I know all this!" is knowAll's (unlock.go).
// An id that is none is not answered: nothing of it can be told.
func (s *Server) questRequest(p *player, r proto.QuestAct) {
	if r.Quest != "" && !quest.IDOK(r.Quest) {
		return
	}
	ok := false
	switch r.Act {
	case proto.QuestTake:
		ok = s.takeQuest(p, r.Quest)
	case proto.QuestFollow:
		ok = s.followQuest(p, r.Quest)
	case proto.QuestJoin:
		ok = s.joinQuest(p, r.Quest, r.Who)
	default:
		return
	}
	if !ok {
		s.refuseQuest(p, r.Quest)
	}
}

func (s *Server) refuseQuest(p *player, id string) {
	p.out = append(p.out, proto.QuestNote{Note: proto.NoteQuestRefused, Quest: id, At: s.now})
}

func (p *player) questKeeper() quest.Keeper {
	return quest.Keeper{Level: p.char.Level, Has: p.char.Has}
}

// takeQuest gives a keeper a quest that is open to them, and follows it.
func (s *Server) takeQuest(p *player, id string) bool {
	b := s.questBook()
	q := b.Quest(id)
	if q == nil || !b.Open(q, p.journal, p.questKeeper()) || len(p.journal.Quests) >= quest.MaxQuests {
		return false
	}
	s.beginQuest(p, q, q.Start(), proto.QuestNote{Note: proto.NoteQuestTaken, Quest: q.ID, At: s.now})
	return true
}

// beginQuest puts a keeper on a quest at an entry's step.
func (s *Server) beginQuest(p *player, q *quest.Quest, e quest.Entry, note proto.QuestNote) {
	e = q.Pass(e, p.journal)
	if note.Step != "" {
		note.Step = e.Step
	}
	j := p.journal.With(e)
	j.Following = q.ID
	i := q.Step(e.Step)
	j = j.Awake(q, i)
	st := &q.Steps[i]
	p.stopHelping()
	p.q.left = ""
	s.setJournal(p, meetAll(j, st))
	s.diaryQuest(p, q.ID, st.ID, journal.QuestTaken) // #622
	p.out = append(p.out, note)
	s.sayOpened(p, q, e, nil)
}

func (p *player) stopHelping() { p.q.helps.quest, p.q.helps.who = "", 0 }

// followQuest shows another quest's objective. Following a quest again also
// opens the way into its scene again.
func (s *Server) followQuest(p *player, id string) bool {
	if id != "" {
		if _, ok := s.ownView(p, id); !ok {
			return false
		}
	}
	p.stopHelping()
	p.q.left = ""
	j := p.journal
	j.Following = id
	s.setJournal(p, j)
	return true
}

// joinQuest goes along on a quest of a friend of the party. A keeper who is
// not on it, or is behind, comes to the friend's step; one who has done it
// helps, with nothing to win but the fun.
func (s *Server) joinQuest(p *player, id string, who int) bool {
	o := s.at(who)
	if o == nil || o == p || !slices.Contains(partyOf(p), o) {
		return false
	}
	v, ok := s.ownView(o, id)
	if !ok {
		return false
	}
	mine, has := p.journal.Quest(id)
	switch {
	case has && mine.Done:
		p.q.helps.quest, p.q.helps.who = id, o.number
		p.q.left = ""
		p.out = append(p.out, proto.Journal{Journal: p.journal}, proto.QuestNote{Note: proto.NoteQuestJoined, Quest: id, Step: v.s.ID, Who: o.number, At: s.now})
	case has && v.q.Step(mine.Step) > v.i:
		return false // they are ahead: their friend can come after them
	case !has && len(p.journal.Quests) >= quest.MaxQuests:
		return false
	default:
		e := v.e
		e.Choices = mine.Choices
		if has && mine.Step == v.e.Step {
			e = mine // on the same step what they did of it stays
		}
		s.beginQuest(p, v.q, e, proto.QuestNote{Note: proto.NoteQuestJoined, Quest: id, Step: v.s.ID, Who: o.number, At: s.now})
	}
	o.out = append(o.out, proto.QuestNote{Note: proto.NoteQuestJoined, Quest: id, Step: v.s.ID, Who: p.number, At: s.now})
	return true
}

// questJoined puts a keeper's quests right as they come on to the server: a
// quest's file may have changed since, and a reward that could not be given
// then may be there now.
func (s *Server) questJoined(p *player) {
	p.q = questing{toldIn: -1}
	s.toldBefore(p)
	if j := s.questBook().Mend(p.journal); !j.Equal(p.journal) {
		p.journal, s.dirty = j, true
	}
	s.questOwed(p)
}

// questGone forgets everything of the moment as a keeper leaves the server.
func (s *Server) questGone(p *player) {
	s.questMoves(p)
	p.q = questing{toldIn: -1}
}

// questTick moves every keeper's quests on to now.
func (s *Server) questTick() {
	if s.now < s.questNext {
		return
	}
	dt := s.now - s.questLast
	s.questLast, s.questNext = s.now, s.now+questEvery-1e-9
	for _, p := range s.players {
		if p.here {
			s.questKeeper(p, dt)
		}
	}
	s.passPeace(dt)
	s.questFightTick()
	s.forgetLands()
	for _, p := range s.players {
		if p.here {
			s.tellQuests(p)
		}
	}
}

// questKeeper moves one keeper's quests on.
func (s *Server) questKeeper(p *player, dt float64) {
	if p.q.helps.quest != "" {
		if _, ok := s.helpView(p); !ok {
			p.stopHelping() // the friend is done, or gone
		}
	}
	s.questLending(p)
	s.staleTalk(p)
	s.dropIn(p)
	for _, v := range s.views(p) {
		s.questThings(p, v)
	}
	s.goSoftly(p) // quest_feast.go
	if s.supping(p) {
		return // no step goes on up there
	}
	v, ok := s.current(p)
	if !ok {
		p.q.key, p.q.walk = "", nil
		s.questScenes(p, questView{}, false)
		return
	}
	if k := v.key(); p.q.key != k {
		p.q.key, p.q.stepAt, p.q.idle, p.q.hinted, p.q.helped, p.q.walk = k, s.now, 0, 0, false, nil
		p.q.checked = 0
	}
	if !s.watchHome(p, v) {
		return // what they built is still being found
	}
	if s.questScenes(p, v, true) {
		return // they went somewhere else
	}
	// What a step is about in a scene begins as they are in it.
	if !p.down && p.isWhere(v) {
		s.walkPeople(p, v, dt)
		for _, o := range v.open() {
			s.questWatch(p, o, dt)
		}
	}
	s.questHints(p, v, dt)
}

// questWatch looks for what a step wants and no request says: that the keeper
// is somewhere, holds something or has built something.
func (s *Server) questWatch(p *player, v questView, dt float64) {
	s.watchMore(p, v, dt) // quest_more.go
	s.sayGone(p, v)
	switch {
	case v.s.Scene != nil && v.s.Scene.At != nil:
		s.film(p, v)
	case v.s.Go != nil:
		s.goes(p, v, dt)
	case v.s.Follow != nil:
		s.walkWith(p, v, dt)
	case v.s.Chase != nil && !runaways(v):
		s.runAway(p, v, dt)
	case v.of != p:
	case v.s.WearOrHold != nil:
		if s.holdsIt(p, v.s.WearOrHold) {
			s.apply(p, p, v, quest.Did{What: quest.DidHold})
		}
	case v.s.Build != nil && v.s.Build.Whole():
		s.watchBuild(p, v)
	case v.s.Build != nil:
		if s.now >= p.q.checked+1 {
			p.q.checked = s.now
			s.apply(p, p, v, quest.Did{What: quest.DidBuild, N: s.builtOf(p, v.s.Build)})
		}
	}
}

// holdsIt says whether a keeper holds the weapon type or wears the keepsake a
// step asks for. A lent weapon is held too. One who has no such thing, and
// was shown the answer, is not kept waiting for it.
func (s *Server) holdsIt(p *player, w *quest.WearOrHold) bool {
	if w.Weapon != "" {
		f, ok := progress.TypeByID(w.Weapon)
		return ok && (p.char.Hand == f || p.q.helped && !p.char.Has(f))
	}
	for _, id := range p.kit.Worn {
		if g, ok := p.kit.Piece(id); ok && g.Keepsake == w.Keepsake {
			return true
		}
	}
	_, has := p.kit.Keepsake(w.Keepsake)
	return p.q.helped && !has
}

// questHints shows the hints of the step a keeper looks at by themselves:
// time in a workshop, in a dungeon that is not the step's, or in a talk does
// not count.
func (s *Server) questHints(p *player, v questView, dt float64) {
	if len(p.q.talks) > 0 || workshopOwner(p.in) > 0 || inDungeon(p.in) || p.q.key != v.key() {
		return
	}
	p.q.idle += dt
	note := proto.QuestNote{Quest: v.q.ID, Step: v.s.ID, At: s.now}
	switch {
	case p.q.idle >= questShow && p.q.hinted < 2:
		p.q.hinted, p.q.helped = 2, true
		s.diaryQuest(p, v.q.ID, v.s.ID, journal.QuestShow) // #622
		note.Note = proto.NoteQuestShow
	case p.q.idle >= questNudge && p.q.hinted < 1:
		p.q.hinted = 1
		s.diaryQuest(p, v.q.ID, v.s.ID, journal.QuestNudge)
		note.Note = proto.NoteQuestNudge
	default:
		return
	}
	p.out = append(p.out, note)
}
