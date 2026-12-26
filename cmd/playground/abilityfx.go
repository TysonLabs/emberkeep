package main

import (
	"errors"
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The ability effects of data/effects/abilities.json (#355), each played
// again and again on the stage as the game plays it: a shot flies from
// the character to the dummy, a circle lies round the dummy, the boss's
// glow wraps the dummy. Their speeds, sizes and lives are the weapons'
// own (data/weapons). -vfx NAME shows one; -data reloads
// abilities.json while the window is open.

// abilityShow is one ability effect -vfx can show.
type abilityShow struct {
	name    string // its -vfx name
	ability string // its name in abilities.json
	about   string
}

// abilityShows are the ability effects, in the order -vfx lists them.
var abilityShows = []abilityShow{
	{"arrow", "arrow", "the Bow's arrow: a thin streak of cream and gold in flight, and its pop where it hits the dummy"},
	{"power-shot", "power_shot", "the Bow's power shot: the arrow's streak, thicker"},
	{"volley", "volley", "Volley: an arrow's gold line, the small gold ring at the bow, and its star on the dummy"},
	{"bow-draw", "bow_draw", "the Bow's full draw: a little star of light at the nock"},
	{"rain-of-arrows", "rain_of_arrows", "Rain of Arrows: gold streaks fall on the dummy's circle, each leaving an arrow of light that stands about a second"},
	{"fire-bolt", "fire_bolt", "the Fire Staff's Lantern Bolt: its ribbon, embers and glowing head in flight, and its pop where it hits the dummy"},
	{"burning-ground", "burning_ground", "Burning Ground: a gold rune circle round the dummy, golden flames and rising embers, for its whole life"},
	{"hearth-mend", "hearth_mend", "the Ember Censer's Hearth-Mend: a crescent of gold light that sweeps through the dummy, with embers that drift up"},
	{"ring-of-embers", "ring_of_embers", "Ring of Embers: a sky-blue rune circle in front of the character, with sky motes that rise, for its whole life"},
	{"weak-glow", "weak_glow", "the Nature Elemental's weak glow, shown on the dummy: a gold rune circle, gold light rising round it and its core shining"},
	{"double-spark", "double_spark", "the ×2 spark of a blow in the weak glow, shown on the dummy: a gold star burst, twice a playing"},
	{"level-up", "level_up", "a level gained, on the character: a flash of gold light, a gold ring at the feet and gold motes rising round them"},
	// The weapon skills of levels 2 to 8 (#371 S5), sized and timed from
	// their skills in data/weapons (skillStages).
	{"shield-raise", "shield_raise", "Raise Shield: a door of gold light opens out of the shield, stands while it is up and folds small"},
	{"shield-bang", "shield_bang", "Shield Bang: squares above the hat, a star, and square rings of noise out over the ground"},
	{"spin-slash", "spin_slash", "Spin Slash: four bars of light turn like a mill round the character, sparks flying off the edge"},
	{"shield-charge", "shield_charge", "Shield Charge: a plate of light runs ahead, streaks and dust behind; three plates stack at the end"},
	{"leap-back", "leap_back", "Leap Back: dust where the feet leave the ground, a cream arc behind, and a small skid where they land"},
	{"triple-shot", "triple_shot", "Triple Shot: an arrow's gold line, and its star on the dummy"},
	{"piercing-arrow", "piercing_arrow", "Piercing Arrow: one bright line with rings along it, which hangs as a thread and fades"},
	{"snare", "snare", "Snare Arrow's hold: pale vines curling up out of a dark ring round the dummy's feet"},
	{"fire-ring", "fire_ring", "Fire Ring: gold flames standing up round the character's circle, and a wave out"},
	{"sanctuary-pulse", "sanctuary_pulse", "Sanctuary Pulse: a sky and a cream ring that run out round the character, and cream sparks rising"},
	{"arcane-nova", "arcane_nova", "Arcane Nova: a gold and a cream ring that run out round the character, and sparks rising"},
	{"flame-line", "flame_line", "Flame Line: low gold flames, one circle of the strip, on the dummy"},
	{"fireball", "fireball", "Fireball in flight: the fire bolt at twice its size"},
	{"fireball-burst", "fireball_burst", "Fireball's burst on the dummy: a gold blast of flames and sparks"},
	{"meteor-fall", "meteor_fall", "Meteor's fall: a falling star from the sky to the dummy's circle over the cast"},
	{"meteor", "meteor", "Meteor's landing on the dummy: a flash, a wave, sparks and dust, then burning ground"},
	{"warm-glow", "warm_glow", "Warm Glow: a warm glow at the character's feet, sky motes rising"},
	{"ember-shield", "ember_shield", "Ember Shield: a sky flash over its circle as the wards are given"},
	{"ember-ward", "ember_ward", "a ward: a shell of sky motes round the character, cracking into sparks when it ends"},
	{"drowsy-smoke", "drowsy_smoke", "Drowsy Smoke: slow violet puffs low over the dummy's circle"},
	{"rekindle", "rekindle", "Rekindle: a sky burst, a column of light and sparks rising in front of the character"},
	// The gathers (#479): the first of an effect's four beats.
	{"gather-sword-shield", "gather_sword_shield", "the gather of a Sword & Shield skill: light drawn to the hand while the body winds up"},
	{"gather-bow", "gather_bow", "the gather of a Bow skill: light drawn to the hand while the body winds up"},
	{"gather-fire-staff", "gather_fire_staff", "the gather of a Fire Staff skill: small flames drawn to the hand while the body winds up"},
	{"gather-ember-censer", "gather_ember_censer", "the gather of an Ember Censer skill: light drawn to the hand while the body winds up"},
}

// skillStage is where and how long a weapon skill's effect plays on the
// stage (#371 S5): on the character, on the dummy, or in front of the
// character as a healing circle is; a shot flies from the chest to the
// dummy; a fall drops from the sky.
type skillStage struct {
	skill  string // the skill's id in data/weapons, for its sizes
	where  string // "self", "dummy", "front", "shot", "fall", "dash" or "gather"
	radius float64
	life   float64
}

// skillStages are the skill effects' stagings. Sizes and times come from
// the skill where it has them (skillRadius, skillLife); these are for the
// rest.
var skillStages = map[string]skillStage{
	"shield_raise":    {skill: "raise_shield", where: "self", radius: 2},
	"shield_bang":     {skill: "shield_bang", where: "self", life: 0.35},
	"spin_slash":      {skill: "spin_slash", where: "self", life: 0.35},
	"shield_charge":   {skill: "shield_charge", where: "dash", radius: 1},
	"leap_back":       {skill: "leap_back", where: "self", radius: 1},
	"volley":          {skill: "volley", where: "shot"},
	"triple_shot":     {skill: "triple_shot", where: "shot"},
	"piercing_arrow":  {skill: "piercing_arrow", where: "shot"},
	"snare":           {skill: "snare_arrow", where: "dummy", radius: 1},
	"fire_ring":       {skill: "fire_ring", where: "self", life: 0.35},
	"arcane_nova":     {skill: "arcane_nova", where: "self", life: 0.35},
	"sanctuary_pulse": {skill: "sanctuary_pulse", where: "self", life: 0.35},
	"flame_line":      {skill: "flame_line", where: "dummy", radius: 1},
	"fireball":        {skill: "fireball", where: "shot"},
	"fireball_burst":  {skill: "fireball", where: "dummy", life: 0.35},
	"meteor_fall":     {skill: "meteor", where: "fall"},
	"meteor":          {skill: "meteor", where: "dummy"},
	"warm_glow":       {skill: "warm_glow", where: "self"},
	"ember_shield":    {skill: "ember_shield", where: "front", life: 0.5},
	"ember_ward":      {skill: "ember_shield", where: "self", radius: 0.9},
	"drowsy_smoke":    {skill: "drowsy_smoke", where: "dummy"},
	"rekindle":        {skill: "rekindle", where: "front", life: 1.5},

	"gather_sword_shield": {skill: "spin_slash", where: "gather", radius: 1},
	"gather_bow":          {skill: "triple_shot", where: "gather", radius: 1},
	"gather_fire_staff":   {skill: "meteor", where: "gather", radius: 1},
	"gather_ember_censer": {skill: "warm_glow", where: "gather", radius: 1},
}

// skillByID gives a starter weapon's skill by its id, or nil.
func skillByID(id string) *combat.Skill {
	for _, f := range progress.AllBuilt() {
		if w := combat.Of(f); w != nil {
			for i := range w.Skills {
				if w.Skills[i].ID == id {
					return &w.Skills[i]
				}
			}
		}
	}
	return nil
}

// stageOf gives a skill effect's staging with its sizes and times filled
// in from its skill: the radius of its circle round the body, its spot or
// its burst; its spot's, guard's, ward's or pin's time; and its shot.
func stageOf(ability string) (skillStage, combat.Shot) {
	st := skillStages[ability]
	shot := combat.Shot{Speed: 30, Range: 20, Width: 1}
	sk := skillByID(st.skill)
	if sk == nil {
		return st, shot
	}
	if sk.Shot != nil {
		shot = *sk.Shot
	}
	if st.radius == 0 {
		switch {
		case sk.Around > 0:
			st.radius = sk.Around
		case sk.Shot != nil && sk.Shot.Burst != nil:
			st.radius = sk.Shot.Burst.Radius
		case sk.Spot != nil && sk.Spot.Radius > 0:
			st.radius = sk.Spot.Radius
		case sk.Skips != nil:
			st.radius = sk.Skips.Radius
		default:
			st.radius = 1
		}
	}
	if st.life == 0 {
		switch {
		case st.where == "gather":
			st.life = sk.Act.HitTime()
		case sk.Guard != nil:
			st.life = sk.Guard.Seconds
		case sk.Spot != nil && sk.Spot.Ward != nil:
			st.life = sk.Spot.Ward.Seconds
		case sk.Spot != nil && ability != "meteor_fall":
			st.life = sk.Spot.Seconds
		case sk.Shot != nil && sk.Shot.Pin > 0:
			st.life = sk.Shot.Pin
		case sk.Move != nil:
			st.life = sk.Move.Seconds
		case sk.Held != nil:
			st.life = sk.Held.Most
		case ability == "meteor_fall":
			st.life = sk.Act.HitTime()
		default:
			st.life = 1
		}
	}
	return st, shot
}

// skillLoop gives how long one playing of a skill effect lasts.
func skillLoop(ability string) float64 {
	st, shot := stageOf(ability)
	if st.where == "shot" {
		return shotLeaves + (dummyAt[0]-shotFrom[0])/shot.Speed + 1
	}
	return spotFrom + st.life + 0.9
}

// skillStageAt gives a skill effect's runs at time t of playing n.
func skillStageAt(ability string, t float64, n int) []stagedRun {
	st, shot := stageOf(ability)
	switch st.where {
	case "shot":
		gone := (t - shotLeaves) * shot.Speed
		end := dummyAt[0] - 0.25 - shotFrom[0]
		if gone < 0 || (gone-end)/shot.Speed > boltLinger {
			return nil
		}
		gone = math.Min(gone, end)
		at := [3]float64{shotFrom[0] + shotDir[0]*gone, shotFrom[1], shotFrom[2] + shotDir[2]*gone}
		return []stagedRun{{id: n, at: impact.Anchor{At: at, Dir: shotDir, Width: shot.Width}, hit: gone >= end}}
	}
	age := t - spotFrom
	if age < 0 || age >= st.life {
		return nil
	}
	at := dummyAt
	switch st.where {
	case "self":
		at = [3]float64{}
	case "front":
		at = [3]float64{1.5, 0, 0}
	case "dash":
		at = [3]float64{age / st.life * 3, 0, 0}
	case "fall":
		// From high and behind the circle, down to it, over the cast.
		u := age / st.life
		at = [3]float64{dummyAt[0] - 6*(1-u), 24 * (1 - u), dummyAt[2]}
		return []stagedRun{{id: n, at: impact.Anchor{At: at, Dir: [3]float64{6, -24, 0}, Width: 1.5}}}
	}
	hand := [3]float64{0.5, 1.2, -0.3}
	a := impact.Anchor{At: at, Dir: shotDir, Radius: st.radius, Age: age, Life: st.life, Tip: hand, Hand: hand, Sockets: true}
	if st.where == "gather" {
		a.At, a.Timed, a.Since, a.HitAt = [3]float64{}, true, age, st.life
	}
	return []stagedRun{{id: n, at: a}}
}

// weaponShows adds the effects of the weapons' own files
// (data/effects/weapons, #469), each staged as its file says.
func weaponShows(names []string, all map[string]impact.WeaponAbility) {
	for _, name := range names {
		a := all[name]
		abilityShows = append(abilityShows, abilityShow{strings.ReplaceAll(name, "_", "-"), name, a.About})
		skillStages[name] = skillStage{skill: a.Stage.Skill, where: a.Stage.Where, radius: a.Stage.Radius, life: a.Stage.Life}
		sheetAt[name] = a.Stage.Best
	}
}

func init() {
	if err := impact.UseBuiltIn(); err != nil {
		panic(err) // the files are built in
	}
	names, _, all := impact.WeaponAbilities()
	weaponShows(names, all)
	for _, a := range abilityShows {
		registerEffect(effect{name: a.name, motion: "stand", effects: true, ability: a.ability, about: a.about})
	}
}

// Where the ability effects play on the stage: shots leave from in front
// of the character's chest, toward the dummy.
var (
	shotFrom = [3]float64{0.6, 1.4, 0}
	shotDir  = [3]float64{1, 0, 0}
	nockAt   = [3]float64{0.8, 1.3, 0.3}
)

// Moments of a playing, in seconds.
const (
	shotLeaves  = 0.3  // a shot leaves
	arrowLinger = 0.15 // an arrow is seen where it hit, as in the game
	boltLinger  = 0.35 // a fire bolt's pop plays where it hit, as in the game
	spotFrom    = 0.2  // a circle is placed
	drawFull    = 0.4  // the draw is full
	drawGlint   = 0.35 // and glints this long
	sparkTime   = 0.35 // a ×2 spark shows this long
	levelUpTime = 1.4  // a level-up burst lasts this long, as levelBurstTime in the game
)

// sparkAt are the moments of a playing each ×2 spark bursts.
var sparkAt = []float64{0.4, 1.4}

// abilityLoop gives how long one playing of an ability effect lasts.
func abilityLoop(ability string) float64 {
	switch ability {
	case "rain_of_arrows", "burning_ground", "ring_of_embers":
		return spotFrom + spotOf(ability).Seconds + 0.8
	case "hearth_mend":
		s := shotOf(progress.EmberCenser)
		return shotLeaves + s.Range/s.Speed + 0.6
	case "weak_glow":
		return 3
	case "double_spark", "bow_draw":
		return 2
	case "level_up":
		return 2.5
	}
	if _, ok := skillStages[ability]; ok {
		return skillLoop(ability)
	}
	return 1.5
}

// shotOf gives a family's basic shot, as the weapons file has it.
func shotOf(f progress.Type) combat.Shot {
	if w := combat.Of(f); w != nil && w.Basic.Shot != nil {
		return *w.Basic.Shot
	}
	return combat.Shot{Speed: 30, Range: 12, Width: 1}
}

// spotOf gives the circle an ability's skill places, as the weapons file
// has it.
func spotOf(ability string) combat.Spot {
	f := map[string]progress.Type{"rain_of_arrows": progress.Bow, "burning_ground": progress.FireStaff, "ring_of_embers": progress.EmberCenser}[ability]
	if w := combat.Of(f); w != nil {
		for _, s := range w.Skills {
			if s.Spot != nil {
				return *s.Spot
			}
		}
	}
	return combat.Spot{Radius: 2.5, Seconds: 2}
}

// stagedRun is one run of an ability effect at a moment: where it is,
// and whether it has just hit.
type stagedRun struct {
	id  int
	at  impact.Anchor
	hit bool
}

// shotShown is the arrow drawn on the stage at a moment, if any.
type shotShown struct {
	at [3]float64
	on bool
}

// abilityStage gives the runs of an ability effect at time t of playing
// n, and the arrow to draw. It depends on nothing else, so any moment of
// the time line is the same however it was reached.
func abilityStage(ability string, t float64, n int) ([]stagedRun, shotShown) {
	switch ability {
	case "arrow", "power_shot", "fire_bolt", "hearth_mend":
		f := map[string]progress.Type{"arrow": progress.Bow, "power_shot": progress.Bow, "fire_bolt": progress.FireStaff, "hearth_mend": progress.EmberCenser}[ability]
		s := shotOf(f)
		gone := (t - shotLeaves) * s.Speed
		if gone < 0 {
			return nil, shotShown{}
		}
		end, linger, hits := s.Range, 0.0, ability != "hearth_mend"
		if hits {
			end = dummyAt[0] - 0.25 - shotFrom[0] // its front face
			linger = arrowLinger
			if ability == "fire_bolt" {
				linger = boltLinger
			}
		}
		stopped := gone >= end
		if stopped && (!hits || (gone-end)/s.Speed > linger) {
			return nil, shotShown{} // gone: the run ends
		}
		gone = math.Min(gone, end)
		at := [3]float64{shotFrom[0] + shotDir[0]*gone, shotFrom[1], shotFrom[2] + shotDir[2]*gone}
		run := stagedRun{id: n, at: impact.Anchor{At: at, Dir: shotDir, Width: s.Width}, hit: stopped}
		return []stagedRun{run}, shotShown{at: at, on: ability == "arrow" || ability == "power_shot"}
	case "rain_of_arrows", "burning_ground", "ring_of_embers":
		sp := spotOf(ability)
		age := t - spotFrom
		if age < 0 || age >= sp.Seconds {
			return nil, shotShown{}
		}
		at := dummyAt
		if ability == "ring_of_embers" {
			at = [3]float64{1.5, 0, 0} // a healing circle round the character's front, so first person sees it too
		}
		return []stagedRun{{id: n, at: impact.Anchor{At: at, Radius: sp.Radius, Age: age, Life: sp.Seconds}}}, shotShown{}
	case "weak_glow":
		core := [3]float64{dummyAt[0] - 0.3, 1.2, dummyAt[2]}
		return []stagedRun{{id: n, at: impact.Anchor{At: [3]float64{dummyAt[0], 0.9, dummyAt[2]}, Radius: 0.75,
			Tip: core, Hand: core, Sockets: true, Age: t, Life: abilityLoop(ability)}}}, shotShown{}
	case "double_spark":
		var out []stagedRun
		for k, from := range sparkAt {
			if t >= from && t < from+sparkTime {
				out = append(out, stagedRun{id: n*len(sparkAt) + k, at: impact.Anchor{At: [3]float64{dummyAt[0], 1.1, dummyAt[2]}, Radius: 0.6}})
			}
		}
		return out, shotShown{}
	case "level_up":
		if t < levelUpTime {
			return []stagedRun{{id: n, at: impact.Anchor{At: [3]float64{0, 0, 0}, Radius: 1, Age: t, Life: levelUpTime}}}, shotShown{}
		}
	case "bow_draw":
		if t >= drawFull && t < drawFull+drawGlint {
			return []stagedRun{{id: n, at: impact.Anchor{At: nockAt, Tip: nockAt, Hand: nockAt, Sockets: true}}}, shotShown{}
		}
	}
	if _, ok := skillStages[ability]; ok {
		return skillStageAt(ability, t, n), shotShown{}
	}
	return nil, shotShown{}
}

// stageAbility tells a moment's effects where the ability's runs are at
// a time on the clip, as the game does each frame: each run, a hit, and
// the end of those not told of.
func (p preview) stageAbility(mo *moment, at float64) {
	if p.ability == "" {
		return
	}
	loop := abilityLoop(p.ability)
	n := int(math.Floor(at/loop + nearly))
	runs, shown := abilityStage(p.ability, at-float64(n)*loop, n)
	for _, r := range runs {
		k := impact.AbilityKey{Ability: p.ability, ID: r.id}
		mo.thrown.Track(k, r.at)
		if r.hit {
			mo.thrown.Strike(k, r.at.At)
		}
	}
	mo.thrown.Sweep()
	mo.shot = shown
}

// drawArrow draws the arrow on the stage, as the game does: its shaft,
// tip and feathers.
func drawArrow(s shotShown) {
	if !s.on {
		return
	}
	v := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	back := [3]float64{s.at[0] - shotDir[0]*1.1, s.at[1], s.at[2] - shotDir[2]*1.1}
	rl.DrawCylinderEx(v(back), v(s.at), 0.05, 0.05, 6, rl.NewColor(0x9A, 0x6A, 0x3E, 255))
	rl.DrawSphere(v(s.at), 0.08, rl.NewColor(0xF2, 0xEC, 0xDC, 255))
}

// sheetAt is each ability effect's clearest moment, for -vfx-sheet: in
// flight, at its hit, or with its circle full, in ms of a playing.
var sheetAt = map[string]float64{
	"arrow": 0.36, "power_shot": 0.36, "volley": 0.36, "bow_draw": 0.5, "rain_of_arrows": 1.0, "fire_bolt": 0.36, "burning_ground": 1.2,
	"hearth_mend": 0.5, "ring_of_embers": 1.4, "weak_glow": 1.5, "double_spark": 0.5,
	"level_up": 0.35,
	// The weapon skills' (#371 S5): just after the hit, or with the
	// circle full.
	"shield_raise": 1, "shield_bang": 0.3, "spin_slash": 0.3, "shield_charge": 0.45, "leap_back": 0.3,
	"triple_shot": 0.36, "piercing_arrow": 0.36, "snare": 1, "fire_ring": 0.35, "arcane_nova": 0.35, "sanctuary_pulse": 0.35, "flame_line": 1.2,
	"fireball": 0.36, "fireball_burst": 0.3, "meteor_fall": 0.6, "meteor": 1, "warm_glow": 1.2,
	"ember_shield": 0.4, "ember_ward": 1.2, "drowsy_smoke": 1.6, "rekindle": 0.6,
	"gather_sword_shield": 0.4, "gather_bow": 0.4, "gather_fire_staff": 0.6, "gather_ember_censer": 0.4,
}

// vfxSheetShots gives -vfx-sheet's pictures: each ability effect at its
// clearest moment, in third person and then in first person.
func vfxSheetShots() []shot {
	var out []shot
	for _, a := range abilityShows {
		t := sheetAt[a.ability]
		for _, view := range []int{thirdView, firstView} {
			out = append(out, shot{t: t, ability: a.ability, view: view,
				label: fmt.Sprintf("%s, %s, %d ms", a.name, viewNames[view], int(math.Round(t*1000)))})
		}
	}
	return out
}

// vfxSheetTitle is -vfx-sheet's title.
func vfxSheetTitle() string {
	return fmt.Sprintf("The ability effects of abilities.json, %s effects", impact.CurrentQuality())
}

// checkVFXSheet refuses what -vfx-sheet does not go with: it picks the
// effects, the moments and the views itself, and saves its own picture.
func checkVFXSheet(given func(string) bool) error {
	for _, o := range []string{"vfx", "move", "motion", "at", "snap", "out", "frames-out", "view", "cam", "check", "list"} {
		if given(o) {
			return errors.New("-vfx-sheet picks the effects, moments and views itself: leave out -" + o)
		}
	}
	return nil
}
