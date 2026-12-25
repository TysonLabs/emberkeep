package server

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// diaryServer gives a server that keeps a journal, a pack that is awake with
// Ann beside it, and what reads the journal when the server is done.
func diaryServer(t *testing.T) (s *Server, ann, bob *client, pk *pocket, lines func(event string, into any)) {
	t.Helper()
	path := filepath.Join(t.TempDir(), journal.Folder, journal.WorldFile)
	out := journal.Open(path, t.Logf)
	s = bogServer(t, 2, encounter.Pocket)
	s.KeepJournal(out)
	ann, bob = join(t, s, "Ann"), join(t, s, "Bob")
	pk = s.packs.pockets[0]
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, -1))
	stepTo(s, bob, offEdge(s, pk, -1))
	pass(s, 0.1)
	for _, sl := range pk.slots { // they stand still, and only the test hits
		if sl.thing != nil {
			sl.thing.brain = nil
		}
	}
	ended := false
	return s, ann, bob, pk, func(event string, into any) {
		t.Helper()
		if !ended {
			s.EndJournal()
			out.Close(10 * time.Second)
			ended = true
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		list := reflect.ValueOf(into).Elem()
		for sc := bufio.NewScanner(f); sc.Scan(); {
			var h journal.Head
			if err := json.Unmarshal(sc.Bytes(), &h); err != nil {
				t.Fatalf("a line is not JSON: %v: %s", err, sc.Bytes())
			}
			if h.Event == event {
				v := reflect.New(list.Type().Elem())
				if err := json.Unmarshal(sc.Bytes(), v.Interface()); err != nil {
					t.Fatal(err)
				}
				list.Set(reflect.Append(list, v.Elem()))
			}
		}
	}
}

func TestTheJournalTellsOfAFightThatWasWon(t *testing.T) {
	t.Parallel()
	s, ann, bob, pk, lines := diaryServer(t)
	a, b := s.at(ann.who), s.at(bob.who)
	foes := out(pk)
	one := first(pk)
	from := s.now
	s.diaryBlow(a, s.held(a).Blow(0, 0, nil))
	s.hurt(a, one, 1, s.now)
	s.harm(a, one, 10, s.now)
	lost := a.most() - a.health
	pass(s, 2)
	s.diaryDodge(b, one) // a friend comes to help: one fight
	s.diaryAttack(one, false)
	for x := first(pk); x != nil; x = first(pk) {
		s.hurt(b, x, x.health*50, s.now)
		s.defeat(x, s.now)
	}
	last := s.now
	pass(s, meleeDone+0.2)
	if len(s.diary.fights) != 0 {
		t.Fatal("the fight is not over")
	}
	var fs []journal.Fight
	lines(journal.EventFight, &fs)
	if len(fs) != 1 {
		t.Fatalf("%d fights, want one", len(fs))
	}
	f := fs[0]
	if f.End != journal.EndWon || f.Secs != tenth(last-from) || f.T != tenth(last) || f.Place == "" || len(f.Keepers) != 2 {
		t.Errorf("the fight is %+v", f)
	}
	if k := f.Keepers[0]; k.Keeper != "Ann" || k.Level != a.char.Level || k.Took != lost || lost == 0 || k.Lowest != a.most()-lost || k.Hits != 1 || k.Struck != 1 || len(k.Skills) != 1 {
		t.Errorf("Ann's part is %+v; she lost %d", k, lost)
	}
	if k := f.Keepers[1]; k.Keeper != "Bob" || k.Dodges != 1 || k.Took != 0 || k.Gave == 0 {
		t.Errorf("Bob's part is %+v", k)
	}
	count, beaten, attacks := 0, 0, 0
	for _, x := range f.Foes {
		count, beaten, attacks = count+x.Count, beaten+x.Beaten, attacks+x.Attacks
		if x.Level != pk.slots[0].level && x.Level == 0 || x.Name == "" || x.Left != 0 {
			t.Errorf("a creature is %+v", x)
		}
	}
	if count != foes || beaten != foes || attacks != 1 {
		t.Errorf("%d creatures, %d beaten, %d attacks, want %d, %d and 1", count, beaten, attacks, foes, foes)
	}
	var xp []journal.XP
	lines(journal.EventXP, &xp)
	if len(xp) == 0 || xp[0].XP <= 0 || xp[0].For != "enemy" {
		t.Errorf("the XP is %+v", xp)
	}
	var here []journal.Presence
	lines(journal.EventJoin, &here)
	lines(journal.EventLeave, &here)
	if len(here) != 4 {
		t.Errorf("%d lines of who came and went, want 4", len(here))
	}
}

func TestTheJournalTellsWhatAKeeperFellTo(t *testing.T) {
	t.Parallel()
	s, ann, _, pk, lines := diaryServer(t)
	p, foe := s.at(ann.who), first(pk)
	level := foe.level
	s.harm(p, foe, 100000, s.now)
	if !p.down {
		t.Fatal("Ann is still up")
	}
	pass(s, meleeQuiet+0.2)
	var falls []journal.Fall
	lines(journal.EventFall, &falls)
	if len(falls) != 1 || falls[0].Keeper != "Ann" || falls[0].By != foeName(foe.kind) || falls[0].ByLevel != level || falls[0].Harm == 0 {
		t.Errorf("the falls are %+v", falls)
	}
	var fs []journal.Fight
	lines(journal.EventFight, &fs)
	if len(fs) != 1 || fs[0].End != journal.EndFell || fs[0].Keepers[0].Falls != 1 || fs[0].Foes[0].Left == 0 {
		t.Errorf("the fights are %+v", fs)
	}
}

// Two fights that never meet are two, and one that goes on as the server
// stops is written too.
func TestFightsApartAreFightsOfTheirOwn(t *testing.T) {
	t.Parallel()
	s, ann, bob, pk, lines := diaryServer(t)
	var up []*thing
	for _, sl := range pk.slots {
		if sl.thing != nil {
			up = append(up, sl.thing)
		}
	}
	if len(up) < 2 {
		t.Skip("one creature alone")
	}
	s.hurt(s.at(ann.who), up[0], 1, s.now)
	s.hurt(s.at(bob.who), up[1], 1, s.now)
	if n := len(s.diary.fights); n != 2 {
		t.Fatalf("%d fights, want 2", n)
	}
	s.hurt(s.at(bob.who), up[0], 1, s.now) // now they meet
	if n := len(s.diary.fights); n != 1 {
		t.Fatalf("%d fights after they met, want 1", n)
	}
	var fs []journal.Fight
	lines(journal.EventFight, &fs)
	if len(fs) != 1 || fs[0].End != journal.EndLeft || len(fs[0].Keepers) != 2 {
		t.Errorf("the fights are %+v", fs)
	}
}

func TestTheJournalTellsOfQuestSteps(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), journal.WorldFile)
	out := journal.Open(path, t.Logf)
	s := questServer(t, 2)
	ann := newRobot(t, s, "Ann")
	ann.onStep("grand_tour", "t_order")
	s.KeepJournal(out) // Ann is here, and on a step already
	pass(s, questNudge+1)
	pass(s, questShow-questNudge)
	p := ann.p()
	v, ok := s.current(p)
	if !ok {
		t.Fatal("Ann is on no quest")
	}
	e, _ := p.journal.Quest("grand_tour")
	s.stepDone(p, v, e, p.number)
	s.EndJournal()
	out.Close(10 * time.Second)
	var got []string
	var next string
	data, _ := os.ReadFile(path)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var q journal.Quest
		if err := json.Unmarshal([]byte(line), &q); err != nil {
			t.Fatal(err)
		}
		if q.Event == journal.EventQuest {
			got = append(got, q.Act)
			next = q.Step
			if q.Quest != "grand_tour" || q.Keeper != "Ann" || (q.Step == "t_order") == (q.Act == journal.QuestStep) {
				t.Errorf("a line is %+v", q)
			}
		}
	}
	want := []string{journal.QuestOn, journal.QuestNudge, journal.QuestShow, journal.QuestStep}
	if !slices.Equal(got, want) || next != stepNow(p) {
		t.Errorf("the lines are %v, the last on %q", got, next)
	}
}

// A playtest scene that starts again ends the fight before it, and what it
// sets a keeper up with is told as nothing they did.
func TestTheJournalTellsOfScenes(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	out := journal.Open(path, t.Logf)
	s, p := sceneServer(t)
	troll := sceneTroll(t)
	scene := troll.AtLevel(4)
	scene = scene.WithWeapon("bow")
	scene.AllQuests = true
	s.KeepJournal(out)
	if err := s.ApplyScene(p.number, scene); err != nil {
		t.Fatal(err)
	}
	_, foes := sceneOut(t, s, scene)
	s.hurt(p, foes[0], 5, s.now)
	if err := s.ApplyScene(p.number, scene); err != nil {
		t.Fatal(err)
	}
	if n := len(s.diary.fights); n != 0 {
		t.Errorf("%d fights go on after the scene started again", n)
	}
	s.EndJournal()
	out.Close(10 * time.Second)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for l := range bytes.Lines(b) {
		var e journal.SceneLine
		if err := json.Unmarshal(l, &e); err != nil {
			t.Fatal(err)
		}
		got = append(got, e.Event)
		if e.Event == journal.EventScene && (e.Scene.ID != "crystal_troll" || e.Scene.Level != 4 || e.Scene.Weapon != "bow" || e.Keeper != "Ann" || e.Level != 4) {
			t.Errorf("the scene is %s", l)
		}
	}
	got = slices.DeleteFunc(got, func(e string) bool {
		return e == journal.EventQuest || e == journal.EventJoin || e == journal.EventLeave
	})
	if want := []string{journal.EventStart, journal.EventScene, journal.EventFight, journal.EventScene, journal.EventStop}; !slices.Equal(got, want) {
		t.Errorf("the lines are %v, want %v", got, want)
	}
}

func stepNow(p *player) string {
	e, _ := p.journal.Quest("grand_tour")
	return e.Step
}

// The journal only listens: the players are told the same with it and
// without it, also when it cannot be written.
func TestTheJournalChangesNothing(t *testing.T) {
	t.Parallel()
	play := func(keep func(*Server)) []proto.Event {
		s := bogServer(t, 1, encounter.Pocket)
		keep(s)
		ann := join(t, s, "Ann")
		pk := s.packs.pockets[0]
		approach(t, s, ann, pk)
		stepTo(s, ann, offEdge(s, pk, -1))
		p := s.at(ann.who)
		pass(s, 1)
		s.hurt(p, first(pk), 3, s.now)
		pass(s, 6)
		return s.Events(ann.who)
	}
	want := play(func(*Server) {})
	taken := filepath.Join(t.TempDir(), "taken")
	os.WriteFile(taken, nil, 0o644) // a file where the folder should be
	out := journal.Open(filepath.Join(taken, journal.Folder, journal.WorldFile), nil)
	defer out.Close(time.Second)
	if got := play(func(s *Server) { s.KeepJournal(out) }); !reflect.DeepEqual(got, want) {
		t.Errorf("%d events with a journal, %d without, or not the same", len(got), len(want))
	}
}

func TestTheJournalClosesTwoSeparateFights(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.SwordShield)
	r.KeepJournal(nil)
	r.hurt(r.ann, r.foe, 1, r.now)
	r.hurt(r.bob, r.other(0, 4, 0), 1, r.now)
	if len(r.diary.fights) != 2 {
		t.Fatal("expected independent fights")
	}
	r.EndJournal()
}

func TestTheJournalCountsAnOpeningAttackOnce(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.SwordShield)
	r.KeepJournal(nil)
	r.stand(r.bob, 0, 0)
	r.foe.pos = r.by(1, 0)
	r.landAttackOn(r.foe, r.ann)
	if len(r.diary.fights) != 1 || len(r.diary.fights[0].keepers) != 2 {
		t.Fatal("expected a hit on both keepers")
	}
	c := r.diary.fights[0].foes[r.foe]
	if c.attacks != 1 || c.landed != 1 {
		t.Fatalf("one attack counted as %+v", c)
	}
	r.ann.safeUntil, r.bob.safeUntil = r.now+1, r.now+1
	r.landAttackOn(r.foe, r.ann)
	if c.attacks != 2 || c.landed != 1 {
		t.Fatalf("attack against safe keepers: %+v", c)
	}
}

func TestTheJournalForgetsPendingBlows(t *testing.T) {
	t.Parallel()
	s, ann, bob, _, lines := diaryServer(t)
	a, b := s.at(ann.who), s.at(bob.who)
	for _, p := range []*player{a, b} {
		s.diaryBlow(p, s.held(p).Blow(0, 0, nil))
	}
	s.Leave(ann.who)
	s.diaryRestart(b)()
	if len(s.diary.last) != 0 {
		t.Fatal("discarded blows carry into the next fight")
	}
	var fs []journal.Fight
	lines(journal.EventFight, &fs)
}

func TestTheJournalCountsMendingBeforeTheFightEnds(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	path := filepath.Join(t.TempDir(), journal.WorldFile)
	w := journal.Open(path, t.Logf)
	s.KeepJournal(w)
	bf := r.delve.boss
	s.hurt(s.at(ann.who), bf.t, 50, s.now)
	after := bf.t.health
	s.blossomMending(bf.t)
	s.now = bf.mend[1]
	s.mendOn(bf)
	if bf.t.health <= after {
		t.Fatal("boss did not mend")
	}
	s.EndJournal()
	w.Close(5 * time.Second)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for line := range bytes.Lines(b) {
		var fight journal.Fight
		if json.Unmarshal(line, &fight) == nil && fight.Event == journal.EventFight {
			if fight.Foes[0].Left != bf.t.health {
				t.Fatal(fight.Foes)
			}
			return
		}
	}
	t.Fatal("missing fight")
}

// A creature that is whole again once the keepers are gone does not hide how
// far they came.
func TestTheJournalKeepsHowFarAFightCame(t *testing.T) {
	t.Parallel()
	s, ann, _, pk, lines := diaryServer(t)
	foe := first(pk)
	s.hurt(s.at(ann.who), foe, 5, s.now)
	after := foe.health
	foe.health = foe.most // as healWard does
	var fs []journal.Fight
	lines(journal.EventFight, &fs)
	if len(fs) != 1 || fs[0].Foes[0].Left != after || after == foe.most {
		t.Errorf("the fights are %+v, want %d health left", fs, after)
	}
}

// What lay on the ground is in the journal when it is a keeper's: picked up,
// left lying, and a tier's material (#604).
func TestTheJournalTellsOfLootFromTheGround(t *testing.T) {
	t.Parallel()
	s, ann, _, pk, lines := diaryServer(t)
	drops := lay(t, s, ann, 2).Drops
	pass(s, 1)
	s.Handle(ann.who, proto.TakeLoot{ID: drops[0].ID})
	s.sweepLoot(s.at(ann.who))
	s.rollDrops(s.at(ann.who), first(pk), loot.FromBoss, loot.BogHide, 0, func(_, _, _ int) bool { return false })
	var got []journal.Loot
	lines(journal.EventLoot, &got)
	if len(got) < 3 {
		t.Fatalf("%d lines of loot: %+v", len(got), got)
	}
	for _, l := range got[:2] {
		if want := []string{"Rare Bog-Hide Hood"}; l.Keeper != "Ann" || !slices.Equal(l.Items, want) {
			t.Errorf("%+v, want %v", l, want)
		}
	}
	if !slices.ContainsFunc(got, func(l journal.Loot) bool {
		return slices.ContainsFunc(l.Items, func(i string) bool { return strings.HasSuffix(i, " bog_hide_moss_iron") })
	}) {
		t.Errorf("no material in %+v", got)
	}
}
