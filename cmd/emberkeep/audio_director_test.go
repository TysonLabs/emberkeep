package main

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/soundstage"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// heardList stands in for the stage: it writes down what it is told, and a
// name that is in no table fails the test.
type heardList struct {
	t     testing.TB
	cues  []audio.Cue
	loops map[string]string // by key, in this frame
	ended []audio.Handle
	last  soundstage.Scene

	// What was said and read ahead; unread are the lines not read yet, and
	// silent those with no recording.
	spoken         []spokenAt
	fetched        []string
	unread, silent map[string]bool
	clear          int
}

type spokenAt struct {
	who, id string
	pos     [3]float64
}

func (h *heardList) known(event string) {
	if audio.Built().Events[event] == nil {
		h.t.Helper()
		h.t.Errorf("there is no event %q", event)
	}
}

func (h *heardList) Cue(c audio.Cue) audio.Handle {
	h.known(c.Event)
	if c.Delay < -audio.Late {
		return 0 // as the stage does
	}
	h.cues = append(h.cues, c)
	return audio.Handle(len(h.cues))
}
func (h *heardList) Move(audio.Handle, [3]float64)               {}
func (h *heardList) End(a audio.Handle, _ float64)               { h.ended = append(h.ended, a) }
func (h *heardList) Say(string, string, [3]float64) audio.Handle { return 0 }
func (h *heardList) Speak(who, id string, pos [3]float64) (audio.Handle, float64) {
	if h.unread[id] || h.silent[id] {
		return 0, 0
	}
	h.spoken = append(h.spoken, spokenAt{who, id, pos})
	return audio.Handle(1000 + len(h.spoken)), 6
}
func (h *heardList) Fetch(_, id string)    { h.fetched = append(h.fetched, id) }
func (h *heardList) Has(event string) bool { return audio.Built().Events[event] != nil }
func (h *heardList) Clear(float64)         { h.clear++ }
func (h *heardList) Loop(key, event string, _ [3]float64, _ float64) {
	h.known(event)
	h.loops[key] = event
}

func (h *heardList) Frame(_ float64, sc soundstage.Scene) {
	h.last = sc
}

// take gives the events since the last take.
func (h *heardList) take() []string {
	var out []string
	for _, c := range h.cues {
		out = append(out, c.Event)
	}
	h.cues = nil
	return out
}

// listening gives a game a director that writes down, over a first frame:
// what is there already is no news.
func listening(t testing.TB, g *game) (*heardList, func(dt float64)) {
	if g.wall == nil {
		setNow(g, 100)
	}
	if g.land.Players == 0 {
		g.land = fighter().land
	}
	h := &heardList{t: t, loops: map[string]string{}}
	g.snd = newDirector(h)
	frame := func(dt float64) {
		h.loops = map[string]string{}
		if c := testClocks[g]; c != nil {
			*c += dt
		}
		g.snd.hear(g, nil, g.volleyNow(nil), true, dt)
	}
	frame(1.0 / 60)
	h.take()
	return h, frame
}

func wants(t *testing.T, got []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("%s was not heard: %v", w, got)
		}
	}
}

func TestAGameWithNoDirectorIsSilent(t *testing.T) {
	g := fighter()
	g.snd.frame(g, nil, volley{}, true, 0.1)
	g.snd.told(g, proto.Undo{})
	g.snd.hears(g, proto.Up{Who: me})
	g.snd.stop()
}

// Every name written in the director's files is an event, and every skill
// of every weapon starts with a sound of its own.
func TestTheDirectorsNamesAreEvents(t *testing.T) {
	files, err := filepath.Glob("audio_*.go")
	if err != nil || len(files) < 5 {
		t.Fatal(files, err)
	}
	families := map[string]bool{}
	for e := range audio.Built().Events {
		f, _, _ := strings.Cut(e, ".")
		families[f] = true
	}
	name := regexp.MustCompile(`"([a-z]+)\.([a-z0-9_]*[a-z0-9])"`)
	call := regexp.MustCompile(`menu\("([a-z_]+)"\)`)
	n := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range name.FindAllStringSubmatch(string(b), -1) {
			if e := m[1] + "." + m[2]; families[m[1]] {
				n++
				if audio.Built().Events[e] == nil {
					t.Errorf("%s: no event %s", f, e)
				}
			}
		}
		for _, m := range call.FindAllStringSubmatch(string(b), -1) {
			if audio.Built().Events["menus."+m[1]] == nil {
				t.Errorf("%s: no event menus.%s", f, m[1])
			}
		}
	}
	if n < 60 {
		t.Errorf("only %d names found: the pattern is wrong", n)
	}
	for f := progress.Type(0); f < progress.Types; f++ {
		for i := range combat.Of(f).Skills {
			for _, w := range blowSounds(f, i+1, 0) {
				if audio.Built().Events[w.event] == nil && audio.Built().Events[w.event+"_1"] == nil { // or the first of a row (later)
					t.Errorf("%s of %v: no event %s", combat.Of(f).Skills[i].ID, f, w.event)
				}
			}
		}
	}
	for kind, folder := range creatureFolders {
		if folder == "" || kind == proto.Seedling { // it only stands there
			continue
		}
		folder = voiceOf(kind)
		for _, m := range []string{"_spawn", "_hurt", "_defeat", "_windup", "_attack", "_dizzy"} {
			if audio.Built().Events["creatures."+folder+m] == nil {
				t.Errorf("creature %v: no event creatures.%s%s", kind, folder, m)
			}
		}
	}
	for _, s := range []int{proto.ElementalSlam, proto.ElementalSweep, proto.ThornWalls, proto.BloomBlast, proto.FallingPetals} {
		for _, m := range []string{"_windup", "_attack"} {
			if audio.Built().Events["bosses."+bossAttack(s)+m] == nil {
				t.Errorf("no bosses.%s%s", bossAttack(s), m)
			}
		}
	}
}

func TestEveryBlockHasAGround(t *testing.T) {
	for b := world.Air + 1; b < world.CustomBase && b.Known(); b++ {
		if !b.Liquid() && grounds[b] == "" {
			t.Errorf("%v has no ground: add it to grounds", b)
		}
		for _, what := range []string{"movement.step_", "movement.land_", "movement.jump_", "building.place_", "building.break_"} {
			if e := what + groundOf(b); audio.Built().Events[e] == nil {
				t.Errorf("%v: no event %s", b, e)
			}
		}
		if e := "building.chip_" + dry(groundOf(b)); audio.Built().Events[e] == nil {
			t.Errorf("%v: no event %s", b, e)
		}
		if e := "hits." + hitGround(groundOf(b)); audio.Built().Events[e] == nil {
			t.Errorf("%v: no event %s", b, e)
		}
	}
}

// Someone who joins a fight under way hears what comes next, and not what
// is long over.
func TestJoiningIsNotNews(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	setNow(g, 500)
	h := &heardList{t: t, loops: map[string]string{}}
	g.snd = newDirector(h)
	at := [3]float64{ownX, 11, ownZ + 3}
	g.hear([]proto.Event{
		proto.PlayerHurt{Who: 7, At: 500}, // the server's clock is this game's
		proto.Thing{ID: 5, Kind: proto.Sproutling, Pos: at, Health: 30, Most: 30, Since: 480},
		proto.WindUp{ID: 5, Attack: proto.SeedlingHop, Form: proto.Circle, At: at, Radius: 1.5, Start: 490, WindUp: 1},
		proto.Player{Who: 7, Pos: at},
		proto.Warded{Who: me, Left: 10, Until: 520},
		proto.Progress{Character: progress.Character{Level: 5}},
	})
	for range 30 {
		h.loops = map[string]string{}
		*testClocks[g] += 1.0 / 60
		g.herd(g.now(), 1.0/60)
		g.snd.hear(g, nil, g.volleyNow(nil), true, 1.0/60)
	}
	if got := h.take(); len(got) != 0 {
		t.Errorf("joining sounded: %v", got)
	}
	if h.loops["ember_ward 1 false"] == "" {
		t.Errorf("the ward that is still up is not heard: %v", h.loops)
	}
}

func TestACreaturesFightIsHeardOnTheServersTime(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	setNow(g, 100)
	h, frame := listening(t, g)
	at := [3]float64{ownX, 11, ownZ + 3}
	now := g.now()
	g.hear([]proto.Event{proto.Thing{ID: 5, Kind: proto.Sproutling, Pos: at, Health: 30, Most: 30, Since: now}})
	step := func(seconds float64) []string {
		for s := 0.0; s < seconds; s += 1.0 / 60 {
			g.herd(g.now(), 1.0/60)
			frame(1.0 / 60)
		}
		return h.take()
	}
	wants(t, step(0.5), "creatures.sproutling_spawn")
	start := g.sclock.server(g.now())
	g.hear([]proto.Event{proto.WindUp{ID: 5, Attack: proto.SeedlingHop, Form: proto.Circle, At: at, Radius: 1.5, Start: start, WindUp: 1}})
	got := step(0.9)
	wants(t, got, "creatures.sproutling_windup")
	if slices.Contains(got, "creatures.sproutling_attack") {
		t.Error("the hop is heard before it lands")
	}
	if h.last.Mood != "fight" {
		t.Errorf("a sproutling winds up, and the mood is %q", h.last.Mood)
	}
	wants(t, step(0.2), "creatures.sproutling_attack")
	g.hear([]proto.Event{proto.Hurt{ID: 5, By: me, Harm: 10, Health: 20}})
	wants(t, step(0.02), "hits.soft", "hits.light", "creatures.sproutling_hurt")
	g.hear([]proto.Event{proto.Hurt{ID: 5, By: me, Harm: 0, Health: 20}})
	if got := step(0.02); !slices.Contains(got, "hits.shell") || slices.Contains(got, "hits.soft") {
		t.Errorf("a blow that did nothing sounds %v", got)
	}
	g.hear([]proto.Event{proto.Vanished{ID: 5, At: g.sclock.server(g.now()), Fade: true}})
	wants(t, step(0.1), "creatures.sproutling_defeat")
	step(1)
	if h.last.Mood != "fight" {
		t.Error("the fight's music stops the moment the last one falls")
	}
	step(fightLasts + 1)
	if h.last.Mood != "calm" {
		t.Errorf("long after the fight the mood is %q", h.last.Mood)
	}
}

func TestWalkingAndLandingAreHeard(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	h, frame := listening(t, g)
	walk := func(speed float64, in physics.Input) []string {
		for range 120 {
			g.tick(in)
			g.animate(physics.Tick)
			frame(physics.Tick)
		}
		return h.take()
	}
	g.tick(physics.Input{})
	if got := walk(0, physics.Input{}); len(got) != 0 {
		t.Errorf("standing sounds %v", got)
	}
	got := walk(1, physics.Input{Forward: 1})
	steps := 0
	for _, e := range got {
		if e == "movement.step_stone" {
			steps++
		}
	}
	if steps < 3 || steps > 12 {
		t.Errorf("two seconds of walking has %d steps: %v", steps, got)
	}
	g.player.Pos, g.player.Vel = [3]float64{ownX + 0.5, 11, ownZ + 0.5}, [3]float64{}
	walk(0, physics.Input{})
	wants(t, walk(0, physics.Input{Jump: true}), "movement.jump_stone", "movement.land_stone")
	g.player.Pos, g.player.Vel = [3]float64{ownX + 0.5, 19, ownZ + 0.5}, [3]float64{}
	wants(t, walk(0, physics.Input{}), "movement.land_stone")
}

func TestABlowGivenUpStops(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	h, frame := listening(t, g)
	g.changeMode()
	frame(1.0 / 60)
	wants(t, h.take(), "weapons.take_out")
	g.attack()
	g.pass(0.02)
	frame(1.0 / 60)
	if len(h.cues) != 1 || h.cues[0].Event != "weapons.sword_chop" || !(h.cues[0].Delay > 0) {
		t.Fatalf("a swing sounds %+v", h.cues)
	}
	if want := g.blowHit - 0.12; math.Abs(h.cues[0].Delay-want) > 0.06 {
		t.Errorf("the swish is loudest %v s off the hit", h.cues[0].Delay-want)
	}
	g.dropBlow()
	g.pass(0.02)
	frame(1.0 / 60)
	if len(h.ended) != 1 {
		t.Errorf("a blow that was given up goes on: ended %v", h.ended)
	}
}

func TestSkillsAreHeardWhereTheyAre(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	h, frame := listening(t, g)
	now := g.sclock.server(g.now())
	g.spots = append(g.spots, proto.Spot{ID: 3, Who: 9, Family: progress.FireStaff, Skill: 1, At: [3]float64{ownX, 11, ownZ + 4}, Radius: 3, From: now, Until: now + 1})
	frame(1.0 / 60)
	wants(t, h.take(), "skills.burning_ground_hit")
	if !slices.Contains(values(h.loops), "skills.burning_ground_loop") {
		t.Errorf("the fire is not heard to burn: %v", h.loops)
	}
	for range 70 {
		frame(1.0 / 60)
	}
	wants(t, h.take(), "skills.burning_ground_end")
}

// The effects are told of a skill round the feet from its blow's start, for
// its gather (#479). It is heard to hit when it hits, and not before.
func TestASkillRoundTheFeetIsHeardWhenItHits(t *testing.T) {
	checked := 0
	for _, f := range []progress.Type{progress.SwordShield, progress.FireStaff} {
		w := combat.Of(f)
		for i := range w.Skills {
			s := &w.Skills[i]
			if !(s.Around > 0) {
				continue
			}
			checked++
			g := fighter()
			setNow(g, 100)
			h, frame := listening(t, g)
			frame(1.0 / 60)
			h.take()
			hit := "skills." + skillLooks[s.ID].around + "_hit"
			g.flashAround(me, 7, g.player.Pos, s)
			for at := 0.0; at < s.Act.HitTime()-0.05; at += 1.0 / 60 {
				frame(1.0 / 60)
			}
			if early := h.take(); slices.Contains(early, hit) {
				t.Errorf("%s is heard before the blow hits", hit)
			}
			for range 6 {
				frame(1.0 / 60)
			}
			wants(t, h.take(), hit)
		}
	}
	if checked == 0 {
		t.Fatal("no skill is round the feet")
	}
}

func values(m map[string]string) (out []string) {
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func TestTheServersWordsAreHeard(t *testing.T) {
	g := keeperOnTheLand(t)
	setNow(g, 100)
	g.valley.Set(10, 5, 10, world.Planks)
	h, frame := listening(t, g)
	g.hear([]proto.Event{proto.Progress{Character: progress.Character{Level: 1}}})
	at := g.sclock.server(g.now())
	for _, c := range []struct {
		say  proto.Event
		want string
	}{
		{proto.PlayerHurt{Who: me, Harm: 5, Health: 90, At: at}, "hits.player_hurt"},
		{proto.Progress{Character: progress.Character{Level: 1, XP: 5}, XP: 5, For: proto.XPEnemy}, "progress.xp"},
		{proto.Progress{Character: progress.Character{Level: 2}, XP: 50, For: proto.XPEnemy}, "progress.level_up"},
		{proto.Gear{Act: proto.ActCraft}, "menus.craft"},
		{proto.Gear{Act: proto.ActCraft, Refused: proto.Kept + 1}, "menus.refuse"},
		{proto.KeepNote{Note: proto.NoteDone}, "keep.bounty_done"},
		{proto.SecretNote{Note: proto.SecretFound, Who: me}, "keep.secret_found"},
		{cellOf([3]int{10, 5, 10}, world.Air), "building.break_wood"},
		{cellOf([3]int{10, 5, 10}, world.Grass), "building.place_grass"},
	} {
		h.take()
		g.hear([]proto.Event{c.say})
		frame(1.0 / 60)
		wants(t, h.take(), c.want)
	}
	g.hear([]proto.Event{proto.Entered{World: proto.Grounds}})
	if h.clear != 1 {
		t.Error("the old world is still heard in the new one")
	}
}

// A run in the training grounds says each thing it shows: the waves, and
// above all the clean dodge it teaches.
func TestASparringRunIsHeard(t *testing.T) {
	g := keeperOnTheLand(t)
	setNow(g, 100)
	h, frame := listening(t, g)
	say := func(want string, not ...string) {
		t.Helper()
		got := h.take()
		wants(t, got, want)
		for _, n := range not {
			if slices.Contains(got, n) {
				t.Errorf("%s was heard too: %v", n, got)
			}
		}
	}
	hear := func(e proto.Event) { g.hear([]proto.Event{e}); frame(1.0 / 60) }
	at := func() float64 { return g.sclock.server(g.now()) }
	hear(proto.SparState{Run: 1, Phase: proto.SparBanner, Wave: 1, Waves: 3, From: at(), Until: at() + 2})
	say("progress.run_start", "progress.wave_next")
	for n := 1; n <= 6; n++ {
		hear(proto.Dodged{Who: me, ID: 7, Count: n, At: at()})
		if n%3 == 0 {
			say("progress.nice_moves", "progress.clean_dodge")
		} else {
			say("progress.clean_dodge", "progress.nice_moves")
		}
	}
	hear(proto.Dodged{Who: me + 1, ID: 7, Count: 1, At: at()})
	if got := h.take(); len(got) != 0 {
		t.Errorf("a friend's dodge sounds %v", got)
	}
	hear(proto.SparState{Run: 1, Phase: proto.SparClear, Wave: 1, Waves: 3, From: at(), Until: at() + 2})
	say("progress.wave_clear")
	hear(proto.SparState{Run: 1, Phase: proto.SparBanner, Wave: 2, Waves: 3, From: at(), Until: at() + 2})
	say("progress.wave_next", "progress.run_start")
}

func TestBuildingIsHeardOnce(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	h, frame := listening(t, g)
	g.target = target{ok: true, hit: [3]int{ownX, 10, ownZ}}
	frame(1.0 / 60)
	g.valley.Set(ownX, 10, ownZ, world.Air) // the game's own copy first
	for range 4 {
		g.tell(proto.Break{Cell: [3]int{ownX, 10, ownZ}, Size: 1})
	}
	if got := h.take(); len(got) != 1 || got[0] != "building.break_stone" {
		t.Errorf("one break of a stone sounds %v", got)
	}
	frame(1.0 / 60)
	g.tell(proto.Place{Cell: [3]int{ownX, 10, ownZ}, Size: 1, Block: world.Planks})
	wants(t, h.take(), "building.place_wood")
	// What a stamp lays is not a friend building.
	g.tell(proto.Stamp{At: [3]int{ownX, 11, ownZ}})
	g.hear([]proto.Event{cellOf([3]int{ownX, 12, ownZ}, world.Brick)})
	frame(1.0 / 60)
	if got := h.take(); len(got) != 1 || got[0] != "building.stamp" {
		t.Errorf("a stamp sounds %v", got)
	}
}

func TestMenusAreHeard(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	h, frame := listening(t, g)
	do := func(want string, f func()) {
		t.Helper()
		f()
		frame(0.1)
		if got := h.take(); !slices.Equal(got, []string{want}) {
			t.Errorf("want %s, heard %v", want, got)
		}
	}
	do("menus.open", func() { g.menu.open = true })
	do("menus.move", func() { g.menu.row++ })
	do("menus.tab", func() { g.menu.pane = paneSettings })
	do("menus.toggle", func() { g.settings.ReducedMotion = true })
	do("menus.toggle", func() { g.settings.Sound.Off = true })
	do("menus.slider", func() { g.settings.Sound.Music = loudness{true, 40} })
	do("menus.close", func() { g.menu.open = false })
}

func TestZonesAndWalls(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	h, frame := listening(t, g)
	g.at.realm = proto.Workshop
	for range 60 {
		frame(1.0 / 60)
	}
	if !slices.Equal(h.last.Zones, []string{"workshop"}) {
		t.Errorf("in the workshop the zones are %v", h.last.Zones)
	}
	from, to := [3]float64{100.5, 20.5, 100.5}, [3]float64{110.5, 20.5, 100.5}
	w := new(world.World)
	if m := wallsBetween(w, from, to); m != 0 {
		t.Errorf("open air muffles by %v", m)
	}
	w.Set(105, 20, 100, world.Stone)
	one := wallsBetween(w, from, to)
	w.Set(106, 20, 100, world.Stone)
	w.Set(107, 20, 100, world.Stone)
	if all := wallsBetween(w, from, to); !(one > 0.2 && one < 0.5) || all != 1 {
		t.Errorf("one block muffles by %v and three by %v", one, all)
	}
	for _, z := range []string{"great_hall", "chapel", "great_cavern", "cavern", "hearth", "keep", "shore", "friend", "land", "grounds"} {
		if !slices.Contains(audio.Zones, z) {
			t.Errorf("there is no zone %s", z)
		}
	}
	wards, err := keep.ShippedWards()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range wards.Wards {
		if !slices.Contains(audio.Zones, zoneName(a.Name)) {
			t.Errorf("%s has no zone", a.Name)
		}
	}
	for _, tier := range []string{"root_cellar", "glasshouse", "old_tree_hollow", dungeonTier().End.ID} {
		if !slices.Contains(audio.Zones, tier) {
			t.Errorf("the dungeon %s has no zone", tier)
		}
	}
}

// Each leveling zone is heard on its own hexagons, before the shore that its
// pools would make and after a cave and a hearth; not in a dungeon, a workshop
// or on the grounds; and only when the sounds' list of zones has it.
func TestTheLevelingZonesAreHeardOnTheirHexagons(t *testing.T) {
	g := fighter()
	g.land, g.valley = guidesHome(t, 4, 0), new(world.World)
	p := new(placesHeard)
	p.make(g)
	p.wet = shoreCells + 1
	all, grid := mapZones(g.land).All(), g.land.Grid()
	for i := range all {
		z := &all[i]
		p.names[z.ID] = false
		for _, h := range z.Hexes {
			x, zz := grid.Centre(h)
			at := [3]float64{x, float64(g.land.Ground(int(x), int(zz))) + 2, zz}
			if got := p.zonesNow(g, at); !slices.Equal(got, []string{"shore", "land"}) {
				t.Errorf("%s has no sounds yet, and at %v it is %v", z.ID, h, got)
			}
			p.names[z.ID] = true
			if got := p.zonesNow(g, at); !slices.Equal(got, []string{z.ID, "shore", "land"}) {
				t.Errorf("on %v of %s it is %v", h, z.ID, got)
			}
			under := at
			under[1] -= 20
			g.valley.Set(int(math.Floor(x)), int(under[1])+4, int(math.Floor(zz)), world.Stone)
			if got := p.zonesNow(g, under); got[0] != "cavern" {
				t.Errorf("in a cave under %v it is %v", h, got)
			}
			for _, r := range [...]int{proto.Dungeon, proto.Workshop, proto.Grounds} {
				g.at.realm = r
				if got := p.zonesNow(g, at); slices.Contains(got, z.ID) {
					t.Errorf("realm %v sounds like %s", r, z.ID)
				}
			}
			g.at.realm = proto.Land
			p.names[z.ID] = false
		}
		p.names[z.ID] = true
	}
	for _, id := range []string{bog.ZoneID, meadow.ZoneID, crags.ZoneID, amberwood.ZoneID, mountain.ZoneID} {
		if i := slices.IndexFunc(all, func(z zones.Zone) bool { return z.ID == id }); i < 0 || !all[i].Placed() {
			t.Errorf("%s has no hexagon to be heard on", id)
		}
	}
	for _, h := range g.land.Hearths() {
		at := [3]float64{h[0], float64(g.land.Ground(int(h[0]), int(h[1]))) + 2, h[1]}
		if got := p.zonesNow(g, at); got[0] != "hearth" {
			t.Errorf("by a hearth it is %v", got)
		}
	}
}

// The recipes of the Keep lay each piece that is heard where the director
// thinks it is, and the fires and the zones of the real Keep are found.
func TestTheKeepsThingsAreWhereTheyAreHeard(t *testing.T) {
	g := newGame(worldgen.New(1, 1), worldgen.New(1, 1).Generate(), 0, 0)
	setNow(g, 100)
	site := keepSiteOf(g.land)
	set := detail.NewSet(site)
	for _, k := range keepThings {
		found := false
		for dx := -3; dx <= 3 && !found; dx++ {
			for dy := -3; dy <= 2 && !found; dy++ {
				for dz := -3; dz <= 3 && !found; dz++ {
					x, y, z := site.X+int(math.Floor(k.at[0]))+dx, site.Y+int(math.Floor(k.at[1]))+dy, site.Z+int(math.Floor(k.at[2]))+dz
					r, c := set.For(g.valley, x, y, z)
					if r == nil {
						continue
					}
					b := detail.NewBlock(x, y, z)
					r.Dress(c, b)
					for _, p := range b.Places() {
						found = found || p.Piece == k.piece
					}
				}
			}
		}
		if !found {
			t.Errorf("%s is not at %v of the Keep", k.piece, k.at)
		}
	}
	h, frame := listening(t, g)
	for _, c := range []struct {
		at     [3]float64
		zone   string
		heard  string
		second float64
	}{
		{[3]float64{0, 68, -35}, "great_hall", "keep.great_fire", 1},
		{[3]float64{112, 35, -28}, "chapel", "", 1},
		{[3]float64{0, 3, 160}, "hearth", "keep.fountain", 1},
		{[3]float64{0, 3, 173}, "hearth", "places.fire", 1},
	} {
		g.player.Pos = [3]float64{float64(site.X) + c.at[0], float64(site.Y) + c.at[1], float64(site.Z) + c.at[2]}
		g.eye = eye(&g.player)
		for range 150 {
			frame(1.0 / 60)
		}
		if len(h.last.Zones) == 0 || h.last.Zones[0] != c.zone {
			t.Errorf("at %v the zones are %v, not %s first", c.at, h.last.Zones, c.zone)
		}
		if c.heard != "" && !slices.Contains(values(h.loops), c.heard) {
			t.Errorf("at %v there is no %s: %v", c.at, c.heard, h.loops)
		}
	}
	// The bell, once a quest gave it its song back: six tolls as the clock
	// passes six, and none for a jump.
	g.quests.lasts = map[string]bool{"keep.bell": true}
	was := fixedHour
	defer func() { fixedHour = was }()
	fixedHour = 5.99
	h.take()
	frame(1.0 / 60)
	h.take()
	fixedHour = 6.01
	tolls := 0
	for range 60 * 20 {
		frame(1.0 / 60)
		for _, e := range h.take() {
			if e == "keep.bell" {
				tolls++
			}
		}
	}
	if tolls != 6 {
		t.Errorf("the bell tolls %d times", tolls)
	}
	fixedHour = 17
	frame(1.0 / 60)
	fixedHour = 19
	frame(1.0 / 60)
	if got := h.take(); slices.Contains(got, "keep.bell") {
		t.Error("the bell tolls when the hour jumps")
	}
}

// One frame of the director over a real stage and mixer, in the Hearthyard.
func BenchmarkDirectorFrame(b *testing.B) {
	g := newGame(worldgen.New(1, 1), worldgen.New(1, 1).Generate(), 0, 0)
	setNow(g, 100)
	h := &heardList{t: b, loops: map[string]string{}}
	g.snd = newDirector(h)
	x, y, z := g.land.KeepOrigin()
	g.player.Pos = [3]float64{float64(x), float64(y) + 1, float64(z) + 160}
	g.eye = eye(&g.player)
	b.ReportAllocs()
	for b.Loop() {
		*testClocks[g] += 1.0 / 60
		h.cues = h.cues[:0]
		g.snd.hear(g, nil, volley{}, true, 1.0/60)
	}
}

// cellOf is a block as the server sends it.
func cellOf(at [3]int, b world.BlockID) proto.Cell {
	w := new(world.World)
	w.Set(at[0], at[1], at[2], b)
	return proto.Cell{At: at, Data: w.AppendCell(nil, at[0], at[1], at[2])}
}

// Only a game that is played opens the loudspeaker: the one call of
// startSound stands in what run does for a window that can be resized,
// which a picture and a measurement never have.
func TestOnlyAPlayedGameOpensTheLoudspeaker(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	calls := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := strings.ReplaceAll(string(b), "func startSound()", "")
		calls += strings.Count(src, "startSound()") + strings.Count(src, "sound.Start(") - strings.Count(src, "p := sound.Start(t")
		if f != "main.go" {
			continue
		}
		i := strings.Index(src, "startSound()")
		if i < 0 {
			t.Fatal("main.go does not start the sound")
		}
		opened := strings.LastIndex(src[:i], "\n	if resizable {\n")
		if opened < 0 || strings.Contains(src[opened+2:i], "\n	}\n") {
			t.Error("startSound is not inside `if resizable`")
		}
		if !strings.Contains(src, `resizable := screenshot == "" && benchSeconds == 0`) {
			t.Error("resizable is not what it was: look again who opens the loudspeaker")
		}
	}
	if calls != 1 {
		t.Errorf("%d calls open the loudspeaker, not 1", calls)
	}
}
