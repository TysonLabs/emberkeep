// Package combat holds the rules of fighting that need no window: what a
// weapon can do, which skill is aimed, when a click starts a blow, how
// long a skill waits before it can be used again, the ground a blow
// covers, and the ground a creature's attack covers (Area).
//
// A weapon has one basic attack and a few skills. A skill is used in two
// steps: its key aims it, which shows on the ground what it will reach,
// and a click confirms it. A click with nothing aimed is the basic attack.
package combat

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Skill is one thing a weapon can do.
type Skill struct {
	// ID and Level are a skill's (#371), not a basic attack's: its
	// snake-case id, and the weapon level that unlocks it (1 for the
	// signature skill).
	ID    string
	Level int
	Name  string
	Note  string       // one line for a tooltip: what it does
	Act   *pose.Action // how the body does it, and what it reaches
	Wait  float64      // seconds after a use before the next; 0 for none
	Harm  int          // the health it takes from what it hits
	// Shot is set for a skill that throws an arrow or a bolt, and Spot
	// for one placed at the reticule (#321). Such a skill's Act gives its
	// timing only: it hits nothing where the body stands.
	Shot *Shot
	Spot *Spot
	// Draw is set for a shot that is drawn (#341): the Bow's Arrow. The
	// attack button held draws it, and letting go looses it, at a power
	// from how long it was held (Drawn).
	Draw *Draw
	// Cast is set for a skill with a cast bar (#342): the Fire Staff's
	// Burning Ground. The bar fills over the clip's wind-up, to its hit,
	// where the skill lands; a dodge roll before then cancels it.
	Cast bool
	// Knock is how far a creature it hits is pushed away, in blocks
	// (knock_blocks).
	Knock float64
	// Self is set for a skill used at once by its key, with no aim
	// (#371): Spin Slash, Warm Glow. Around is the radius of a circle
	// round the body it hits once at its clip's hit (0 for none), and
	// Burn a burn after that hit.
	Self   bool
	Around float64
	Burn   *Burn
	// Guard is a raised shield (#371, S3: Raise Shield), and Taunt how
	// long, in seconds, the creatures an around hit reaches pick the user
	// as their target (Shield Bang). Knock above is also read from the
	// file's knock_blocks (Fire Ring's push).
	Guard *Guard
	Taunt float64
	// Move is a dash forward or back (#371, S4: Shield Charge, Leap
	// Back). A dash forward with harm hits the strip along its path, as
	// wide as its clip's shape, at the clip's hit.
	Move *Move
	// #480's shared parts (parts.go). Pull drags what a blow or an around
	// hit reaches to so many blocks from the user, Toss throws it so many
	// blocks up, and Haste speeds up the friends in the around circle.
	// The others are each a whole skill: a shape that travels, a stand
	// against thrown shots, a short-lived solid thing, a triangle from
	// three presses, and calling home what stuck.
	Pull, Toss float64
	Haste      *Haste
	Wave       *Wave
	Parry      *Parry
	Raise      *Raise
	Stars      *Stars
	Recall     *Recall
	Sip        *Sip // health bit by bit for the user, who may walk (#468, weapon_herb_satchel.go)
	// #481's (steel.go): a blow's own size, a second blow by itself, a
	// wall it leaves, and how often an around hit turns.
	Size      *Size
	After     *After
	Edge      *Edge
	turns     int
	turnEvery float64
	// What the later weapons share, and a weapon's own (#469: weaponshapes.go,
	// own.go).
	Shapes
	// Twist is the Twist or the mastery that made it what it is (#477):
	// the mastery when it has both. The file's own skills have none.
	Twist Pick
}

// Weapon is a weapon type: its basic attack and its skills, in the order
// of the keys that aim them.
type Weapon struct {
	Name string
	// Family is the weapon's family tag (#321 item 8): Melee, Ranged,
	// Magic or Support, for the one-family-per-party check (#326). Kind is
	// its starter family, as progress numbers them.
	Family string
	Kind   progress.Type
	Length float64 // how far the weapon reaches past the hand, in blocks
	Basic  Skill
	// Back is the basic attack's second blow in the one-button combo
	// (#235): slash up after slash down. Its harm, reach and shape are the
	// basic attack's. A weapon with no combo has none (a nil Act). Its
	// Act gives the shape only: the body plays the combo's clip (#243).
	Back Skill
	// Steps are the later blows of a basic attack whose blows follow each
	// other ("combo" in its file, #469): the next one at each click soon
	// enough after the last (Fighter.NextStep). The Sword & Shield has its
	// own combo instead (Back).
	Steps []Skill
	// Finisher names the combo's third blow, the shield finisher (#243).
	// Its harm and shape are in fluidity.json (Blow).
	Finisher string
	Skills   []Skill
	// Signature is the place of the skill key 1 has unless the keeper chose
	// another (#606: Volley), or 0 for a weapon whose first skill is that. It
	// is the last place, so that the others keep theirs, and open from
	// level 1 (loadout.go).
	Signature int
	// Twists are the two choices at each pick place, and Masteries those of
	// the last one (#477, twists.go). twisted holds the weapon with each
	// set of picks made so far.
	Twists    [][2]Twist
	Masteries []Twist
	twisted   *twistedWeapons
}

// Blow gives the skill of a blow, by its place (as Pick) and its combo
// step: the basic attack at StepSlashBack is Back, and at StepFinisher the
// finisher, with the harm and the ground of fluidity.json's finisher
// block. It gives nil for a place the weapon does not have, a step that
// is not one of the combo's, and a skill's blow at a later step: only the
// basic attack chains.
func (w *Weapon) Blow(n, step int, f *fluidity.Fluidity) *Skill {
	switch {
	case step == StepSlash:
		return w.Pick(n)
	case n != 0 || w == nil:
		return nil
	case w.Back.Act == nil:
		if step >= 1 && step <= len(w.Steps) {
			return &w.Steps[step-1]
		}
		return nil
	case step == StepSlashBack:
		return &w.Back
	case step == StepFinisher && w.Finisher != "":
		return &Skill{Name: w.Finisher, Note: "A smack of the shield that ends the combo.", Act: FinisherShape(f), Harm: f.Finisher.Damage}
	}
	return nil
}

// FinisherShape gives the ground the shield finisher hits (#243): a
// rectangle in front, as the slam's, of fluidity.json's length and width.
// It is the shield's: the sword adds nothing to it. It is a shape only;
// the body plays the combo's clip.
func FinisherShape(f *fluidity.Fluidity) *pose.Action {
	return &pose.Action{Name: "finisher", Reach: f.Finisher.LengthBlocks, Wide: f.Finisher.WidthBlocks}
}

// Pick gives a skill by its place: 0 is the basic attack, and the skills
// are from 1. It gives nil for a place the weapon does not have.
func (w *Weapon) Pick(n int) *Skill {
	switch {
	case w == nil || n < 0 || n > len(w.Skills):
		return nil
	case n == 0:
		return &w.Basic
	}
	return &w.Skills[n-1]
}

// Heals says whether a skill of the weapon heals or wards friends (#371
// S3; a shot that mends, #480): its weapon level then makes those more, as it does harm.
func (w *Weapon) Heals() bool {
	for _, s := range w.Skills {
		if s.Spot != nil && s.Spot.Friendly() || s.Shot != nil && s.Shot.Mend > 0 {
			return true
		}
	}
	return false
}

// Shape gives the ground a skill's blow covers, for a game to show: a
// dash forward's strip along its path, as wide as its clip's shape (#371
// S4: Shield Charge), a blow's own size, or its clip's.
func (s *Skill) Shape() *pose.Action {
	if m := s.Move; m != nil && !m.Back && s.Act != nil && s.across() > 0 {
		return &pose.Action{Name: s.Act.Name, Reach: m.Blocks, Wide: s.across()}
	}
	if z := s.shaped(); z != nil {
		return z // The Whole Keep (#481)
	}
	return s.Act
}

// across gives how wide the strip of a dash is, in blocks: its own width,
// or its clip's.
func (s *Skill) across() float64 {
	if s.Move != nil && s.Move.Width > 0 {
		return s.Move.Width
	}
	return s.Act.Wide
}

// Across is how wide the strip of a dash is, in blocks.
func (s *Skill) Across() float64 { return s.across() }

// Reach gives how far a skill of this weapon reaches, in blocks.
func (w *Weapon) Reach(s *Skill) float64 {
	if z := s.shaped(); z != nil {
		return z.Reach
	}
	return s.Act.ReachWith(w.Length)
}

// SwordAndShield is the first weapon. Its basic attack, combo and
// finisher are here; its name, family tag, length (the arming sword: a
// test in the figure package holds the two together) and skills are read
// from data/weapons as the program starts (#371, families.go).
var SwordAndShield = &Weapon{
	Kind:     progress.SwordShield,
	Basic:    Skill{Name: "Swing", Note: "Swing your sword. Three swings make a combo! Hold the right mouse button to block.", Act: pose.Slash, Harm: 10},
	Back:     Skill{Name: "Swing", Note: "A sweep of the sword back up, after a swing.", Act: pose.Slash, Harm: 10},
	Finisher: "Shield finisher",
}

// Tall is how far above or below the striker's feet a blow still lands,
// in blocks.
const Tall = 3.0

// DummyGirth is half the width of the training dummy, in blocks: a blow
// that reaches this far from its middle reaches it.
const DummyGirth = 0.6

// Lands says whether a blow reaches a body. The striker's feet are at
// from and it faces yaw; the body's feet are at to, and it is as wide as
// twice its girth. The blow reaches the body if it reaches the nearest
// part of it.
func Lands(act *pose.Action, reach float64, from [3]float64, yaw float64, to [3]float64, girth float64) bool {
	if act == nil || !(reach > 0) || math.Abs(to[1]-from[1]) > Tall || !(girth >= 0) {
		return false
	}
	dx, dz := to[0]-from[0], to[2]-from[2]
	far := math.Hypot(dx, dz)
	if far <= girth {
		return true // the striker stands in it
	}
	sin, cos := math.Sincos(yaw)
	forward, right := dx*cos+dz*sin, -dx*sin+dz*cos
	if act.Wide > 0 {
		// A rectangle: the blow lands if the nearest point of it to the
		// middle of the body is within girth.
		return offRect(forward, right, reach, act.Wide) <= girth
	}
	// The nearest part of the body is girth nearer, along the same line.
	near := (far - girth) / far
	return act.Hits(reach, forward*near, right*near)
}

// Fighter is one player's fighting: the weapon, the skill that is aimed,
// and the waits that run. The zero Fighter has no weapon and does nothing.
type Fighter struct {
	weapon *Weapon
	aimed  int       // the skill that is aimed, from 1; 0 for none
	waits  []float64 // seconds left for each skill

	// stars is the skill whose stars are going down (#480: Stars), how many
	// are, and the seconds left for the others.
	stars struct {
		n, down int
		left    float64
	}
	again again // a second press (#469, weaponshapes.go)
	steps int   // the next blow of the weapon's combo
}

// Hold gives the fighter a weapon. Nothing is aimed, and nothing waits.
func (f *Fighter) Hold(w *Weapon) {
	f.weapon, f.aimed, f.waits = w, 0, nil
	f.stars.n, f.stars.down, f.stars.left = 0, 0, 0
	f.again, f.steps = again{}, 0
	if w != nil {
		f.waits = make([]float64, len(w.Skills))
	}
}

// Change gives the fighter the weapon in hand with other Twists: what was
// aimed is let go, and the waits run on.
func (f *Fighter) Change(w *Weapon) {
	waits := f.waits
	f.Hold(w)
	copy(f.waits, waits)
}

// Weapon gives the weapon held, or nil.
func (f *Fighter) Weapon() *Weapon { return f.weapon }

// Advance lets time pass for the waits.
func (f *Fighter) Advance(dt float64) {
	if !(dt > 0) {
		return
	}
	for i := range f.waits {
		f.waits[i] = math.Max(0, f.waits[i]-dt)
	}
	if f.again.left -= dt; f.again.left <= 0 {
		f.again = again{}
	}
	if f.stars.left -= dt; f.stars.left <= 0 {
		f.stars.n, f.stars.down, f.stars.left = 0, 0, 0 // too late: they are gone
	}
}

// Ready ends the wait of every skill, for a playtest scene without cooldowns.
func (f *Fighter) Ready() { clear(f.waits) }

// Aim aims a skill, by its place from 1, and reports whether it is now
// aimed. A skill that waits is not aimed, nor a self skill, which is used
// at once (#371). Aiming the skill that is aimed already puts it away, and
// aiming another takes its place.
func (f *Fighter) Aim(n int) bool {
	if f.weapon == nil || n < 1 || n > len(f.weapon.Skills) || f.weapon.Skills[n-1].Self {
		return false
	}
	if f.aimed == n {
		f.aimed = 0
		return false
	}
	if f.waits[n-1] > 0 {
		return false
	}
	f.aimed = n
	return true
}

// PutAway stops aiming.
func (f *Fighter) PutAway() { f.aimed = 0 }

// Aimed gives the skill that is aimed and its place from 1, or nil and 0.
func (f *Fighter) Aimed() (*Skill, int) {
	if f.weapon == nil || f.aimed == 0 {
		return nil, 0
	}
	return &f.weapon.Skills[f.aimed-1], f.aimed
}

// Click is a click of the attack button. It gives the skill to start now:
// the one that is aimed, or with none aimed the basic attack. free says
// whether the body can start a blow. If it cannot, nothing starts, and
// what is aimed stays aimed.
func (f *Fighter) Click(free bool) *Skill {
	s, _ := f.Use(free)
	return s
}

// Use is Click, and gives the place of the skill as well: 0 for the basic
// attack. A server is told the place.
func (f *Fighter) Use(free bool) (*Skill, int) {
	return f.UseSkill(f.aimed, free)
}

// UseSkill uses a particular selection: 0 is the basic attack, and the
// skills are from 1. A kept press uses the selection it had when pressed,
// even if the player changes what is aimed before the blow can start.
func (f *Fighter) UseSkill(n int, free bool) (*Skill, int) {
	if f.weapon == nil || !free {
		return nil, 0
	}
	if n == 0 {
		return &f.weapon.Basic, 0
	}
	if _, ok := f.Pressing(n); ok && n <= len(f.weapon.Skills) {
		f.again = again{}
		return f.weapon.Skills[n-1].Again.Skill, n
	}
	if n < 0 || n > len(f.weapon.Skills) || f.waits[n-1] > 0 {
		return nil, 0
	}
	if st := f.weapon.Skills[n-1].Stars; st != nil && !f.lastStar(n, st) {
		return f.weapon.Skills[n-1].Poked(), n // still aimed, for the next star
	}
	if f.aimed == n {
		f.aimed = 0
	}
	if a := f.weapon.Skills[n-1].Again; a != nil {
		f.again = again{n: n, left: f.weapon.Skills[n-1].Act.HitTime() + a.Within}
	}
	f.waits[n-1] = f.weapon.Skills[n-1].Wait
	return &f.weapon.Skills[n-1], n
}

// lastStar counts a press of skill n that puts a star down (#480), and
// says whether it is the last of its shape: only that one starts the wait.
func (f *Fighter) lastStar(n int, st *Stars) bool {
	if f.stars.n != n || f.stars.down == 0 {
		f.stars.n, f.stars.down, f.stars.left = n, 0, st.Seconds
	}
	f.stars.down++
	if f.stars.down < StarCount {
		return false
	}
	f.stars.n, f.stars.down, f.stars.left = 0, 0, 0
	return true
}

// Refund takes back the wait of a skill, by its place from 1, whose blow
// was cancelled before its hit: a dodge roll cancels it (#202), and a
// skill whose hit lands nothing costs no wait.
func (f *Fighter) Refund(n int) {
	if f.weapon != nil && n >= 1 && n <= len(f.waits) {
		f.waits[n-1] = 0
		if f.again.n == n {
			f.again = again{}
		}
	}
}

// Forgo takes back the second press of a skill, by its place from 1, whose
// blow was given up before its hit but had done something already
// (Skill.SpentAt): it keeps its wait.
func (f *Fighter) Forgo(n int) {
	if f.again.n == n {
		f.again = again{}
	}
}

// Waiting gives how long a skill, by its place from 1, has still to wait,
// in seconds and as a share of its whole wait from 0 to 1.
func (f *Fighter) Waiting(n int) (left, share float64) {
	if f.weapon == nil || n < 1 || n > len(f.weapon.Skills) {
		return 0, 0
	}
	left = f.waits[n-1]
	if whole := f.weapon.Skills[n-1].Wait; whole > 0 {
		share = math.Min(1, left/whole)
	}
	return left, share
}

// Turn gives where a point is in the world's directions, for a body that
// faces yaw: forward and right are in the body's own. It is the other way
// round from what pose.Action.Hits takes. Yaw 0 faces +X, and a growing
// yaw turns towards +Z.
func Turn(yaw, forward, right float64) (dx, dz float64) {
	sin, cos := math.Sincos(yaw)
	return forward*cos - right*sin, forward*sin + right*cos
}

// Cover gives the ground a blow covers, as the squares of a grid whose
// middle the blow reaches: see pose.Action.Hits. The body stands at x, z
// and faces yaw; act gives the shape, and reach is how far it reaches, in
// blocks. A square has sides of step, and is given by the place of its
// lowest corner.
func Cover(x, z, yaw float64, act *pose.Action, reach, step float64) [][2]float64 {
	if act == nil || !(reach > 0) || !(step > 0) {
		return nil
	}
	// How far from the body the shape can go, in any direction.
	bound := reach
	switch {
	case act.Wide > 0:
		bound = math.Hypot(reach, act.Wide/2)
	case !(act.Arc > 0):
		return nil
	}
	if !(bound/step <= 400) {
		return nil
	}
	sin, cos := math.Sincos(yaw)
	var out [][2]float64
	for cz := math.Floor((z-bound)/step) * step; cz <= z+bound; cz += step {
		for cx := math.Floor((x-bound)/step) * step; cx <= x+bound; cx += step {
			dx, dz := cx+step/2-x, cz+step/2-z
			if act.Hits(reach, dx*cos+dz*sin, -dx*sin+dz*cos) {
				out = append(out, [2]float64{cx, cz})
			}
		}
	}
	return out
}
