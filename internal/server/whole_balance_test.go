package server

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The balance of the whole game's weapons (#475, #488): all sixteen in the
// end boss's fight and through the solo dungeons, alone, in twos and in
// fours, all played by one robot with one set of rules. The balance tests of
// each weapon compare it with the first of its family by a robot of its own;
// this one holds them side by side.
//
// The robot walks a dungeon from its first door to its last foe on the real
// server. It fights the nearest foe from where its weapon wants to stand,
// steps out of every shape on the ground a third of a second after it shows,
// and presses the first skill of its bar that would do something now. It is
// kidPace as fast as a perfect player. With miss it does not see every
// miss-th shape that is under it, so a party has somebody to mend.
//
//	EMBERKEEP_WHOLE_TABLE=1 go test ./internal/server -run TestWholeTable -v
//
// prints the tables of docs/balance.md.

// sees is how long a robot looks at a shape before it goes, in seconds.
const seesAfter = 0.3

// roleOf is how a weapon is played: how far from its foe it stands, past the
// foe's own girth, and which skills are on its bar, in the order they are
// pressed: alone, and with friends where that is another bar. They are the
// bars TestWholeBars found best. Below level 8 the open ones of them are on
// it, and the others that are open after them.
type roleOf struct {
	stand float64
	bar   []int
	team  []int
}

var roles = map[progress.Type]roleOf{
	progress.SwordShield:  {stand: 1.5, bar: []int{1, 5, 4, 3}},
	progress.GreatAxe:     {stand: 1.5, bar: []int{1, 5, 4, 3}},
	progress.TwinDaggers:  {stand: 1.5, bar: []int{5, 3, 1, 4}},
	progress.Spear:        {stand: 1.5, bar: []int{5, 3, 1, 4}},
	progress.Bow:          {stand: 4, bar: []int{1, 5, 4, 3}},
	progress.Sling:        {stand: 4, bar: []int{5, 4, 3, 1}},
	progress.ThrowingAxes: {stand: 2.5, bar: []int{5, 3, 1, 2}},
	progress.Crossbow:     {stand: 6, bar: []int{5, 4, 3, 1}},
	progress.FireStaff:    {stand: 4, bar: []int{1, 5, 4, 3}},
	progress.FrostStaff:   {stand: 6, bar: []int{5, 4, 1, 2}},
	progress.StoneWand:    {stand: 6, bar: []int{5, 4, 1, 2}},
	progress.StormRod:     {stand: 4, bar: []int{4, 3, 1, 2}},
	progress.EmberCenser:  {stand: 6, bar: []int{5, 4, 1, 2}, team: []int{5, 1, 3, 4}},
	progress.HerbSatchel:  {stand: 4, bar: []int{5, 3, 1, 2}, team: []int{5, 1, 4, 3}},
	progress.WardingBell:  {stand: 4, bar: []int{5, 4, 3, 2}, team: []int{5, 1, 4, 3}},
	progress.WarDrum:      {stand: 1.5, bar: []int{5, 4, 1, 2}, team: []int{5, 3, 4, 1}},
}

// kin are the sixteen by family, the first weapon first.
var kin = [4][4]progress.Type{
	{progress.SwordShield, progress.GreatAxe, progress.TwinDaggers, progress.Spear},
	{progress.Bow, progress.Sling, progress.ThrowingAxes, progress.Crossbow},
	{progress.FireStaff, progress.FrostStaff, progress.StoneWand, progress.StormRod},
	{progress.EmberCenser, progress.HerbSatchel, progress.WardingBell, progress.WarDrum},
}

// wholeBot is one keeper of a party.
type wholeBot struct {
	p     *player
	f     progress.Type
	w     *combat.Weapon
	bar   []int
	stand float64
	angle float64 // where round its foe it stands

	ready [combat.MaxSkills + 2]float64
	busy  float64
	step  int
	t0    float64
	press int     // the skill whose second press is due
	again float64 // and when

	shape  float64 // the start of the shape it last looked at
	seen   int     // how many were under it
	asleep bool    // it does not see this one
	goal   [3]float64
	was    int
	lost   int // the health that foes took
	downs  int
	lay    bool
}

// wholeKit says who goes in, and how good they are.
type wholeKit struct {
	fs    []progress.Type
	l     loadout
	tw    progress.Twists
	miss  int
	seed  int
	limit float64
	role  *roleOf // nil for the weapon's own
}

// wholeRun is how it went.
type wholeRun struct {
	won     bool
	seconds float64
	left    float64 // what the boss has left
	lost    int     // the health they all lost
	downs   int
}

func (r wholeRun) String() string {
	out := clock(r.seconds)
	if !r.won {
		out = "lost " + out
	}
	if r.downs > 0 {
		out += fmt.Sprintf(" (%d down)", r.downs)
	}
	return out
}

func (b *wholeBot) open(n int) bool { return b.w.Pick(n).Level <= b.p.char.Weapons[b.f].Level }

// wholeMake makes a robot of a keeper, with its skills on its bar: the i-th of
// its party.
func (s *Server) wholeMake(p *player, i int, kit wholeKit) *wholeBot {
	f := p.char.Hand
	ro := roles[f]
	if kit.role != nil {
		ro = *kit.role
	}
	b := &wholeBot{p: p, f: f, w: s.held(p), stand: ro.stand, angle: -math.Pi/2 + []float64{0, -0.7, 0.7, 1.4}[i] + 0.25*float64(kit.seed%3), shape: -1}
	bar := ro.bar
	if len(kit.fs) > 1 && ro.team != nil {
		bar = ro.team
	}
	if kit.role == nil {
		bar = append(slices.Clone(bar), 1, 2, 3, 4, 5)
	}
	for _, n := range bar {
		if b.open(n) && len(b.bar) < progress.BarSlots && !slices.Contains(b.bar, n) {
			b.bar = append(b.bar, n)
		}
	}
	slots := [progress.BarSlots]uint8{}
	for j, n := range b.bar {
		slots[j] = uint8(b.w.Pick(n).Level)
	}
	p.char.Loadout[f] = slots
	return b
}

// wholePlay plays a dungeon to its end; arena starts it in its last room.
func wholePlay(t testing.TB, id string, arena bool, kit wholeKit) wholeRun {
	t.Helper()
	c := Config{OpenEnd: true, Seed: 7, Capacity: 4, Armed: true}
	if arena {
		c.SkipTo = 99
	}
	s, err := New(c)
	if err != nil {
		t.Fatal(err)
	}
	var bots []*wholeBot
	for i, f := range kit.fs {
		who, err := s.Join(hello(string(rune('A' + i))))
		if err != nil {
			t.Fatal(err)
		}
		p := s.at(who)
		p.char.Hand, p.char.Level = f, kit.l.keeper
		p.char.Weapons[f] = progress.Weapon{Level: kit.l.weapon, Unlocked: true, Twists: kit.tw}
		if kit.l.damage > 0 {
			p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: kit.l.damage}})
			p.kit.Worn[loot.MainHand] = 9000
		}
		s.levelHealth(p)
		b := s.wholeMake(p, i, kit)
		bots = append(bots, b)
	}
	s.rolls = rand.New(rand.NewPCG(uint64(kit.seed), 488)) // the clock's dice would play otherwise each time
	return s.wholeGo(t, id, bots, kit)
}

// wholeGo sends robots who are on the server through a dungeon.
func (s *Server) wholeGo(t testing.TB, id string, bots []*wholeBot, kit wholeKit) wholeRun {
	t.Helper()
	for _, b := range bots[1:] {
		s.Handle(bots[0].p.number, proto.PartyAct{Act: proto.PartyInvite, Who: b.p.number})
		s.Handle(b.p.number, proto.PartyAct{Act: proto.PartyJoin, Who: bots[0].p.number})
	}
	s.Handle(bots[0].p.number, proto.DungeonAct{Act: proto.DungeonGo, ID: id})
	r := s.runOf(bots[0].p)
	if r == nil || r.delve == nil || len(r.players) != len(bots) {
		t.Fatalf("no run of %s for %d", id, len(bots))
	}
	for _, b := range bots {
		s.Handle(b.p.number, proto.Stance{Fighting: true})
		b.was = b.p.health
	}
	pass(s, dungeonBanner+sparCue+0.1)
	start := s.now
	out := wholeRun{}
	for s.now-start < kit.limit && r.phase != proto.DungeonWon && r.phase != proto.DungeonFell {
		for _, b := range bots {
			s.wholeHear(b, bots)
			s.wholeAct(b, r, kit.miss)
			switch p := b.p; {
			case p.down && !b.lay:
				b.lay, b.downs, b.lost = true, b.downs+1, b.lost+b.was
			case !p.down && !b.lay:
				b.lost += max(0, b.was-p.health)
			case !p.down:
				b.lay = false
			}
			b.was = b.p.health
		}
		s.Tick(simStep)
	}
	out.won, out.seconds = r.phase == proto.DungeonWon, s.now-start
	if bf := r.delve.boss; bf != nil {
		out.left = float64(bf.t.health) / float64(bf.t.most)
	}
	for _, b := range bots {
		out.lost, out.downs = out.lost+b.lost, out.downs+b.downs
	}
	return out
}

// wholeHear takes what the server says: a beat of a drum roll comes off this
// keeper's waits, as in their own game.
func (s *Server) wholeHear(b *wholeBot, _ []*wholeBot) {
	for _, e := range s.Events(b.p.number) {
		if e, ok := e.(proto.Spot); ok && e.Family == progress.WarDrum && e.Follow == b.p.number && e.Radius == combat.DrumMark {
			for n := 1; n < len(b.ready); n++ {
				if _, drums := combat.Own[combat.Hurry](b.w.Pick(n)); !drums {
					b.ready[n] -= combat.DrumGives(e.Twist/16, e.Twist%16)
				}
			}
		}
	}
}

// wholeAct is a robot's turn.
func (s *Server) wholeAct(b *wholeBot, r *run, miss int) {
	p := b.p
	if p.down || !r.has(p) {
		b.step, b.press = 0, 0
		return
	}
	if r.phase == proto.DungeonOpen { // on to the next room
		at := r.delve.lay.Rooms[min(r.delve.room+1, len(r.delve.lay.Rooms)-1)].Entry
		s.wholeWalk(b, [3]float64{at[0] + 1.2*math.Cos(b.angle), at[1], at[2] + 2}, at)
		return
	}
	if r.phase != proto.DungeonFight {
		return
	}
	foe := s.wholeFoe(b, r)
	if foe == nil {
		return
	}
	goal := s.wholeHome(b, r, foe)
	// A friend who is down comes first, once nothing is about to land.
	for _, o := range r.players {
		if o != p && o.down && s.wholeNearest(o, r) == p {
			goal = [3]float64{o.pos[0] + 1, o.pos[1], o.pos[2]}
		}
	}
	danger := func(at [3]float64, wide float64) bool {
		return slices.ContainsFunc(s.wholeShapes(r), func(o *brain) bool { return o.inside(at, wide) })
	}
	latest := -1.0
	for _, o := range s.wholeShapes(r) {
		if o.inside(p.pos, physics.HalfWidth) {
			latest = max(latest, o.start)
		}
	}
	if latest >= 0 && latest != b.shape {
		b.shape, b.goal = latest, [3]float64{math.NaN()}
		b.seen++
		b.asleep = miss > 0 && b.seen%miss == 0
	}
	near := 0.3
	switch {
	case b.asleep && latest >= 0:
	case latest >= 0 && s.now >= latest+seesAfter:
		if math.IsNaN(b.goal[0]) {
			b.goal = s.wholeSafe(r, p.pos, danger)
		}
		goal, near = b.goal, 0.01 // all the way out
	case latest >= 0:
	case danger(goal, physics.HalfWidth):
		goal = p.pos // it waits where it is safe
	}
	if flat(goal, p.pos) > near {
		s.wholeWalk(b, goal, foe.pos)
		b.step = 0
		if b.f == progress.Spear || b.f == progress.GreatAxe {
			s.Handle(p.number, proto.Hold{Skill: 4})
			b.busy = min(b.busy, s.now+0.2)
		}
		return
	}
	s.wholeStrike(b, r, foe)
}

// wholeShapes are the shapes on the ground that have not landed yet.
func (s *Server) wholeShapes(r *run) (out []*brain) {
	for _, o := range r.foes {
		if b := o.brain; b != nil && b.attack != nil && !b.landed && s.now < b.hitAt() {
			out = append(out, b)
		}
	}
	return out
}

// wholeFoe is whom a robot goes for: the nearest who is awake, a seedling of
// the boss's left alone.
func (s *Server) wholeFoe(b *wholeBot, r *run) (near *thing) {
	for _, only := range []bool{true, false} {
		for _, o := range r.foes {
			if o.brain == nil || only && o.asleep(s.now) {
				continue
			}
			if near == nil || flat(o.pos, b.p.pos) < flat(near.pos, b.p.pos) {
				near = o
			}
		}
		if near != nil {
			return near
		}
	}
	return nil
}

// wholeNearest is who of a run stands nearest one who is down.
func (s *Server) wholeNearest(o *player, r *run) (near *player) {
	for _, q := range r.players {
		if !q.down && (near == nil || flat(q.pos, o.pos) < flat(near.pos, o.pos)) {
			near = q
		}
	}
	return near
}

// wholeHome is where a robot stands to fight a foe: at its angle round one
// that is rooted, else on its own side of it.
func (s *Server) wholeHome(b *wholeBot, r *run, foe *thing) [3]float64 {
	place := r.delve.lay.Rooms[r.delve.room]
	d := b.stand + foe.girth
	if foe.brain.rooted {
		return place.Keep([3]float64{foe.pos[0] + d*math.Cos(b.angle), foe.pos[1], foe.pos[2] + d*math.Sin(b.angle)}, 0.6)
	}
	far := flat(foe.pos, b.p.pos)
	if far <= d+0.5 {
		return b.p.pos // near enough: nobody runs from a small one
	}
	dir, _ := toward(foe.pos, b.p.pos)
	return place.Keep([3]float64{foe.pos[0] + dir[0]*d, b.p.pos[1], foe.pos[2] + dir[2]*d}, 0.6)
}

// wholeSafe is the nearest ground out of every shape.
func (s *Server) wholeSafe(r *run, from [3]float64, danger func([3]float64, float64) bool) [3]float64 {
	place := r.delve.lay.Rooms[r.delve.room]
	best, bestD := from, math.Inf(1)
	for x := place.Lo[0] + 0.75; x < place.Hi[0]-0.5; x += 0.5 {
		for z := place.Lo[1] + 0.75; z < place.Hi[1]-0.5; z += 0.5 {
			c := [3]float64{x, from[1], z}
			d := flat(c, from)
			if d >= bestD || danger(c, physics.HalfWidth+0.1) || slices.ContainsFunc(r.foes, func(o *thing) bool { return flat(c, o.pos) < o.girth+physics.HalfWidth+0.2 }) {
				continue
			}
			best, bestD = c, d
		}
	}
	return best
}

func (s *Server) wholeWalk(b *wholeBot, goal, face [3]float64) {
	p := b.p
	to, step := goal, simWalk*simStep*p.hasteOf(s.now)
	if d := flat(goal, p.pos); d > step {
		to = [3]float64{p.pos[0] + (goal[0]-p.pos[0])*step/d, goal[1], p.pos[2] + (goal[2]-p.pos[2])*step/d}
	}
	yaw := math.Atan2(face[2]-to[2], face[0]-to[0])
	s.Handle(p.number, proto.Moved{Pos: to, Yaw: yaw, Aim: yaw})
}

// wholeStrike is a robot's next press.
func (s *Server) wholeStrike(b *wholeBot, r *run, foe *thing) {
	p, w := b.p, b.w
	yaw := math.Atan2(foe.pos[2]-p.pos[2], foe.pos[0]-p.pos[0])
	pos := p.pos
	if s.gathers(p) { // the Storm Rod's socks: shuffle on the spot
		pos[0] += 0.2 * float64(1-2*(int(s.now*5)%2))
	}
	s.Handle(p.number, proto.Moved{Pos: pos, Yaw: yaw, Aim: yaw})
	if b.press > 0 && s.now >= b.again {
		n := b.press
		b.press = 0
		s.robotStrikes(p.number, proto.Strike{Skill: n, Press: 1, Yaw: yaw, Point: foe.pos})
		if a := w.Pick(n).Again; a != nil {
			b.busy = s.now + a.Skill.Act.Length()/kidPace
		}
		return
	}
	if s.now < b.busy {
		return
	}
	if b.step == 0 {
		for _, n := range b.bar {
			k := w.Pick(n)
			point, ok := foe.pos, false
			if s.now >= b.ready[n] {
				point, ok = s.wholeWants(b, r, k, foe)
			}
			if !ok {
				continue
			}
			before := len(p.blows)
			s.robotStrikes(p.number, proto.Strike{Skill: n, Yaw: yaw, Point: point})
			if len(p.blows) == before {
				continue
			}
			b.ready[n], b.busy = s.now+k.Wait, s.now+k.Act.Length()/kidPace
			if k.Held != nil {
				b.busy = s.now + (k.Act.HitTime()+k.Held.Most+0.4)/kidPace
			}
			if k.Again != nil {
				b.press, b.again = n, s.now+k.Act.Length()+0.3
			}
			if k.Stars != nil && (s.starsUp(p))%combat.StarCount != 0 {
				b.ready[n] = 0
			}
			return
		}
	}
	switch {
	case w.Back.Act != nil:
		f := fluidity.Tuned()
		if b.step == 0 {
			b.t0 = s.now
		}
		s.robotStrikes(p.number, proto.Strike{Combo: b.step, At: int(f.StepStartMS(b.step)), Yaw: yaw})
		if b.step++; b.step < 3 {
			b.busy = b.t0 + f.StepStartMS(b.step)/1000
			return
		}
		b.step, b.busy = 0, b.t0+pose.Combo.Length()/kidPace
	case len(w.Steps) > 0:
		s.robotStrikes(p.number, proto.Strike{Combo: b.step, Yaw: yaw})
		k := w.Basic
		if b.step > 0 {
			k = w.Steps[b.step-1]
		}
		b.step = (b.step + 1) % (1 + len(w.Steps))
		b.busy = s.now + k.Act.Length()/kidPace
	case w.Basic.Draw != nil:
		d := w.Basic.Draw.Full
		s.robotStrikes(p.number, proto.Strike{Yaw: yaw, Draw: int(d * 1000)})
		b.busy = s.now + (d+w.Basic.Act.Length()-w.Basic.Act.WindUp)/kidPace
	default:
		if b.f == progress.WarDrum {
			if off := combat.DrumOff(s.now); off < 0 && off > -0.35 && off < -0.1 {
				return // it waits for the beat
			}
		}
		s.robotStrikes(p.number, proto.Strike{Yaw: yaw})
		b.busy = s.now + w.Basic.Act.Length()/kidPace
	}
}

// wholeWants says whether a skill would do something now, and where it is put.
func (s *Server) wholeWants(b *wholeBot, r *run, k *combat.Skill, foe *thing) (point [3]float64, ok bool) {
	p, far := b.p, flat(foe.pos, b.p.pos)-foe.girth
	hurt := func(share float64) (worst *player, n int) {
		for _, o := range r.players {
			if o.down || float64(o.health) >= share*float64(o.most()) {
				continue
			}
			n++
			if worst == nil || o.health*worst.most() < worst.health*o.most() {
				worst = o
			}
		}
		return worst, n
	}
	awake, throws := 0, false
	for _, o := range r.foes {
		if o.brain == nil {
			continue
		}
		if !o.asleep(s.now) {
			awake++
		}
		if c := o.brain; c.winding() && c.attack.Lob > 0 && c.hitAt() > s.now+k.Act.HitTime() && c.hitAt() < s.now+1.5 {
			throws = true
		}
	}
	g := k.Spot
	// One foe is not worth a skill that does less than the basic attack does
	// meanwhile: jam, or a snare.
	if g != nil && !g.Friendly() && g.FirstHarm+k.Harm > 0 && awake == 1 && foe.brain.rooted && k.Whole() < b.w.Basic.Harm {
		return point, false
	}
	if _, stones := combat.Own[combat.WandSteps](k); stones {
		return point, false // it does not climb
	}
	if v, tower := combat.Own[combat.WandTower](k); tower {
		return foe.pos, far+foe.girth > v.Ahead && far <= v.Ahead+v.Length
	}
	if _, drums := combat.Own[combat.Hurry](k); drums && len(r.players) == 1 {
		return point, false // a drum roll is for friends
	}
	if k.Around > 0 && k.Knock >= 4 && !foe.brain.winding() {
		return point, false // who fights close keeps a push for when it is needed
	}
	switch {
	case k.Raise != nil && k.Harm == 0:
		return point, false
	case k.Guard != nil || k.Move != nil && k.Harm == 0:
		return point, false // it steps out of what the ground shows instead
	case k.Parry != nil:
		return p.pos, throws
	case k.Sip != nil:
		return p.pos, 4*p.health < 3*p.most()
	case g != nil && g.Sleep != nil:
		return foe.pos, awake > 1
	case g != nil && g.Revive:
		for _, o := range r.players {
			if o.down && flat(o.pos, p.pos) < max(g.Range, g.Radius) {
				return o.pos, true
			}
		}
		o, n := hurt(0.6)
		if n == 0 {
			return point, false
		}
		return o.pos, n > 1 || 2*o.health < o.most()
	case g != nil && g.Heal > 0:
		o, _ := hurt(0.75)
		if o == nil || g.AtSelf && flat(o.pos, p.pos) > g.Radius || !g.AtSelf && flat(o.pos, p.pos) > g.Range {
			return point, false
		}
		return o.pos, true
	case g != nil && g.Friendly():
		// A shield goes on whoever has the least, as something is coming.
		o, _ := hurt(1.01)
		if o == nil {
			o = p
		}
		return o.pos, len(s.wholeShapes(r)) > 0
	case g != nil && g.Fan != nil:
		return p.pos, far <= g.Fan.Reach
	case g != nil && g.Strip != nil:
		return p.pos, far <= g.Strip.Length
	case g != nil && !g.AtSelf && g.Range > 0:
		return foe.pos, far+foe.girth <= g.Range
	case g != nil && g.AtSelf:
		return p.pos, far <= g.Radius
	case k.Around > 0:
		return p.pos, far <= k.Around || k.Harm == 0
	case k.Fan != nil:
		return p.pos, far <= k.Fan.Reach
	case k.Move != nil:
		return foe.pos, far <= k.Move.Blocks
	case k.Recall != nil:
		out := 0
		for _, m := range s.parts.marks {
			if m.by == p {
				out++
			}
		}
		return p.pos, out > 1
	case k.Skips != nil:
		return foe.pos, far <= float64(k.Skips.Count)*k.Skips.Apart+k.Skips.Radius
	case k.Wave != nil:
		return foe.pos, far <= k.Wave.Length
	}
	return foe.pos, true
}

// fours are sixteen parties, one weapon of each family in each, so that each
// weapon goes with each one of every other family exactly once.
func fours() (out [][]progress.Type) {
	twice := [4]int{0, 2, 3, 1} // times two in the field of four
	for a := range 4 {
		for b := range 4 {
			out = append(out, []progress.Type{kin[0][a], kin[1][b], kin[2][a^b], kin[3][a^twice[b]]})
		}
	}
	return out
}

func names(fs []progress.Type) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.ID())
	}
	return strings.Join(out, " + ")
}

// wholeWhere are the dungeons, and the levels a player has in each: the ones
// their bands say.
var wholeWhere = []struct {
	id    string
	arena bool
	l     loadout
}{
	{"root_cellar", false, loadout{1, 1, 0}},
	{"glasshouse", false, loadout{4, 4, 0}},
	{"old_tree_hollow", false, loadout{6, 6, 10}},
	{garden, true, expected},
}

// TestWholeBars looks for the bar and the place each weapon does best with.
func TestWholeBars(t *testing.T) {
	t.Parallel()
	if os.Getenv("EMBERKEEP_WHOLE_TABLE") == "" {
		t.Skip("set EMBERKEEP_WHOLE_TABLE=1 to print the tables")
	}
	for _, fam := range kin {
		for _, f := range fam {
			t.Run(f.ID(), func(t *testing.T) {
				for _, stand := range []float64{1.5, 2.5, 4, 6, 8} {
					if (fam == kin[0]) != (stand == 1.5) && f != progress.WarDrum {
						continue
					}
					for _, bar := range [][]int{{5, 4, 3, 1}, {5, 4, 1, 2}, {5, 3, 1, 2}, {5, 4, 3, 2}, {4, 3, 1, 2}, {1, 5, 4, 3}, {}} {
						ro := roleOf{stand: stand, bar: bar}
						a := wholePlay(t, garden, true, wholeKit{fs: []progress.Type{f}, l: expected, limit: 900, role: &ro})
						b := wholePlay(t, "old_tree_hollow", false, wholeKit{fs: []progress.Type{f}, l: loadout{8, 8, 10}, limit: 900, role: &ro})
						t.Logf("%-14s stand %3.1f %v: %v | %v", f.ID(), stand, bar, a, b)
					}
				}
			})
		}
	}
}

// wholeMean plays a dungeon a few times, each a little different, and takes
// the mean of them.
func wholeMean(t testing.TB, id string, arena bool, kit wholeKit, times int) (out wholeRun) {
	t.Helper()
	out.won = true
	for i := range times {
		kit.seed = i
		got := wholePlay(t, id, arena, kit)
		out.won = out.won && got.won
		out.seconds += got.seconds / float64(times)
		out.lost += got.lost
		out.downs += got.downs
	}
	out.lost /= times
	return out
}

// wholeBand is how far a weapon may be from the first of its family, alone:
// at the end boss, and in the dungeons on the way there.
const wholeBand = 0.15

// Every weapon does its family's job: alone, at the levels a player has it,
// it takes within wholeBand as long as the first weapon of its family, both
// through the Glasshouse and the Hollow and at the Nature Elemental.
func TestEveryWeaponDoesItsJob(t *testing.T) {
	t.Parallel()
	for _, fam := range kin {
		t.Run(fam[0].ID(), func(t *testing.T) {
			t.Parallel()
			var first [2]float64
			for i, f := range fam {
				var took [2]float64
				for j, at := range wholeWhere[1:] {
					got := wholeMean(t, at.id, at.arena, wholeKit{fs: []progress.Type{f}, l: at.l, limit: 600}, 24)
					if !got.won {
						t.Errorf("%s alone in %s: %v", f.ID(), at.id, got)
					}
					took[j/2] += got.seconds
				}
				if i == 0 {
					first = took
				}
				for n, where := range []string{"the dungeons", "the end boss"} {
					by := took[n]/first[n] - 1
					t.Logf("%s, %s: %s, %+.0f%%", f.ID(), where, clock(took[n]), 100*by)
					if math.Abs(by) > wholeBand {
						t.Errorf("%s alone takes %s for %s, and %s %s: %+.0f%%", f.ID(), clock(took[n]), where, fam[0].ID(), clock(first[n]), 100*by)
					}
				}
			}
		})
	}
}

// No party is the only sensible one, and none is useless: sixteen parties of
// four, in which every two weapons of different families meet once, all calm
// the Elemental, the slowest in at most a quarter more than the fastest.
func TestNoPartyIsTheOnlyOne(t *testing.T) {
	t.Parallel()
	quick, slow := wholeRun{seconds: math.Inf(1)}, wholeRun{}
	for _, fs := range fours() {
		got := wholePlay(t, garden, true, wholeKit{fs: fs, l: expected, miss: 4, limit: 600})
		if !got.won {
			t.Errorf("%s: %v", names(fs), got)
		}
		if got.seconds < quick.seconds {
			quick = got
		}
		if got.seconds > slow.seconds {
			slow = got
		}
	}
	if slow.seconds > 1.25*quick.seconds {
		t.Errorf("the parties take %v to %v", quick, slow)
	}
}

// TestWholeTable prints the tables of docs/balance.md.
func TestWholeTable(t *testing.T) {
	t.Parallel()
	if os.Getenv("EMBERKEEP_WHOLE_TABLE") == "" {
		t.Skip("set EMBERKEEP_WHOLE_TABLE=1 to print the tables")
	}
	row := func(t *testing.T, name string, fs []progress.Type, miss, times int) {
		line := ""
		for _, at := range wholeWhere {
			got := wholeMean(t, at.id, at.arena, wholeKit{fs: fs, l: at.l, miss: miss, limit: 900}, times)
			line += fmt.Sprintf(" %v, %d |", got, got.lost)
		}
		t.Logf("| %s |%s", name, line)
	}
	t.Run("alone", func(t *testing.T) {
		for _, miss := range []int{0, 4} {
			for _, fam := range kin {
				for _, f := range fam {
					row(t, fmt.Sprintf("%d %s", miss, f.ID()), []progress.Type{f}, miss, 5)
				}
			}
		}
	})
	t.Run("pairs", func(t *testing.T) {
		// Each weapon with every one of the other families, in the middle.
		type sum struct {
			n, lost, downs, fell int
			seconds, worst, best float64
		}
		for _, at := range wholeWhere[1:] {
			all := map[progress.Type]*sum{}
			for a, one := range kin {
				for _, two := range kin[a+1:] {
					for _, f := range one {
						for _, g := range two {
							got := wholePlay(t, at.id, at.arena, wholeKit{fs: []progress.Type{f, g}, l: at.l, miss: 4, limit: 900})
							for _, w := range []progress.Type{f, g} {
								if all[w] == nil {
									all[w] = &sum{best: 1e9}
								}
								v := all[w]
								v.n, v.lost, v.downs, v.seconds = v.n+1, v.lost+got.lost, v.downs+got.downs, v.seconds+got.seconds
								v.worst, v.best = max(v.worst, got.seconds), min(v.best, got.seconds)
								if !got.won {
									v.fell++
								}
							}
						}
					}
				}
			}
			for _, fam := range kin {
				for _, f := range fam {
					v := all[f]
					t.Logf("| %s | %s | %s | %s to %s | %d lost | %d down | %d fell |", at.id, f.ID(), clock(v.seconds/float64(v.n)), clock(v.best), clock(v.worst), v.lost/v.n, v.downs, v.fell)
				}
			}
		}
	})
	t.Run("fours", func(t *testing.T) {
		for _, fs := range fours() {
			row(t, names(fs), fs, 4, 2)
		}
	})
}
