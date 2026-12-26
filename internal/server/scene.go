package server

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Playtest scenes (#624, docs/playtest-scenes.md): a server made with
// Config.Playtest puts a keeper into a playtest.Scene.

// ErrNoPlaytest is what ApplyScene answers on a server for players.
var ErrNoPlaytest = errors.New("server: scenes are for a playtest world only")

// ApplyScene puts keeper who into a scene, and into it again as it was at its
// start: at any time, also from a dungeon or another world. Nothing is changed
// when it gives an error, which says in words what is wrong.
//
// Only a server made with Config.Playtest does it. It is a call of the game
// that runs the server itself, and there is no request for it: nobody can ask
// a server for it over the network.
//
// Call it as every method of a Server, never at the same time as another: a
// Server has no lock of its own. The game alone has its server on the frame
// thread, which ticks it as it asks the link for events, so the frame thread
// may call this between frames.
func (s *Server) ApplyScene(who int, scene playtest.Scene) error {
	if !s.playtest {
		return ErrNoPlaytest
	}
	p := s.at(who)
	if p == nil {
		return fmt.Errorf("server: keeper %d is not here", who)
	}
	scene = scene.Clone() // the caller's may change
	if err := scene.Check(); err != nil {
		return err
	}
	if s.land.Layout != hexgrid.Home && scene.HomeStage > 0 {
		return errors.New("server: this world has no Home Keep to rise")
	}
	at := playtest.Place{}
	if scene.Place != nil {
		at = *scene.Place
	}
	// The sites are where they are at every stage of the Home Keep.
	s.makePockets()
	var site *pocket
	var kinds []pocketKind
	var start [3]float64
	var yaw float64
	if at.Zone != "" {
		var err error
		if site, err = s.sceneSite(at); err != nil {
			return err
		}
		if kinds, err = s.sceneKinds(site, scene.Creatures); err != nil {
			return err
		}
		var ok bool
		if at.Banner {
			start, yaw, ok = s.sceneBanner(site)
		} else {
			start, yaw, ok = s.sceneStart(site)
		}
		if !ok {
			return fmt.Errorf("server: there is no open ground before the %s of %s", at.Site, site.zone.name)
		}
	}

	// Nothing below fails.
	defer s.diaryRestart(p)() // #622
	s.scene = scene
	s.sceneLeaves(p)
	if int(s.land.KeepStage) != scene.HomeStage {
		s.setHome(uint8(scene.HomeStage))
	}
	if scene.Hour != nil {
		s.day = daytime.Built().Phase(*scene.Hour)
	} else {
		s.day = startPhase()
	}
	s.tellClock()
	s.sceneSites(site, kinds)
	s.openEnd, s.skipTo = true, 0
	if at.LastRoom {
		s.skipTo = dungeon.MaxRooms
	}
	stood := s.sceneKeeper(p, scene)
	p.resetVitals()
	s.potionsJoin(p) // the new scene has its own deeds and clock for rest

	home := s.hearthside(p)
	g := s.land.Grid()
	hx, hz := g.Centre(s.land.Layout.Place(p.number))
	homeYaw := math.Atan2(hz-home[2], hx-home[0]) // to their hearth
	in := proto.Land
	switch {
	case site != nil:
	case at.Spot == playtest.CentralHearth:
		start, yaw = home, homeYaw
		if x, z, ok := s.land.KeepLanding(); ok {
			start = physics.Spawn(s.world, x, z).Pos
			mx, mz := g.Centre(hexgrid.Hex{})
			yaw = math.Atan2(mz-z, mx-x)
		}
	case at.Spot == playtest.TrainingGrounds:
		start, yaw, in = home, homeYaw, proto.Grounds
	case scene.Place == nil && stood != nil:
		start, yaw = *stood, p.yaw
	default:
		start, yaw = home, homeYaw
	}
	d := s.tier().Any(at.Dungeon) // nil but for a dungeon
	switch {
	case p.in == proto.Land:
		s.putAt(p, start, yaw)
	case d == nil && in == proto.Land:
		p.left, p.leftYaw = start, yaw
		s.move(p, proto.Land, proto.Land, s.world, start, yaw)
	default: // from one other world to another
		p.left, p.leftYaw = start, yaw
	}
	p.aim, p.loadsUntil = p.yaw, 0
	s.sceneTells(p)
	switch {
	case d != nil:
		s.startDungeon(d, []*player{p}, nil)
	case in == proto.Grounds && p.in == proto.Grounds:
		s.putAt(p, GroundsStart, GroundsStartYaw)
	case in == proto.Grounds:
		s.move(p, proto.Grounds, proto.Grounds, s.grounds, GroundsStart, GroundsStartYaw)
	}
	return nil
}

// SceneStart gives where a keeper stands and the way they face, for the game
// to start there.
func (s *Server) SceneStart(who int) (at [3]float64, yaw float64) {
	if p := s.at(who); p != nil {
		return p.pos, p.yaw
	}
	return at, 0
}

// sceneLeaves takes a keeper out of everything they are in the middle of. They
// stay in the world they are in.
func (s *Server) sceneLeaves(p *player) {
	for _, g := range p.drops { // the last scene's: not for the new kit (#604)
		p.out = append(p.out, proto.LootNote{Note: proto.LootNone, ID: g.id})
	}
	p.drops = nil
	s.dropBlows(p)
	s.stance(p, false)
	s.quitDungeon(p)
	s.leaveRun(p)
	s.takeBack(p)
	p.trying = false
	s.questGone(p)
	s.dropOwn(p)
	s.unward(p)
	if p.in == proto.Land {
		s.leaveWard(p)
		for _, kw := range s.wardsOnLand() {
			if kw.run != nil { // their game is told that the creatures go
				s.setWatch(kw, slices.DeleteFunc(slices.Clone(kw.watch), func(o *player) bool { return o == p }))
			}
		}
	}
	s.echoStop(p)
	s.questTold = nil // so that a step everybody hears of is told again
	p.echo, p.charm = echoes{}, proto.CharmUsed{}
	s.dropOrbs(p)
	p.charmAgain, p.helpAt = 0, 0
	p.packXP, p.packRemainder = nil, 0 // the last scene's
}

// sceneKeeper makes a keeper as the scene has them. It gives where the quest's
// step starts, or nil. Nothing is told.
func (s *Server) sceneKeeper(p *player, scene playtest.Scene) (stood *[3]float64) {
	t := s.gearTuning()
	p.char, p.kit = progress.Newcomer(), gear.StartBare(t)
	p.deeds, p.finds, p.ledger = sceneDeeds(scene.HomeStage), keepplan.Finds{}, keepplan.Ledger{}
	book := s.questBook()
	if quest.Waits(scene.Quest) || slices.ContainsFunc(scene.Done, quest.Waits) {
		book = quest.Written() // one that is not offered yet
		s.quests = book
	}
	var more []*quest.Quest
	add := func(q *quest.Quest) {
		if q != nil && !slices.Contains(more, q) {
			more = append(more, q)
		}
	}
	for _, id := range scene.Done {
		q := book.Quest(id)
		if q == nil {
			continue
		}
		for _, b := range book.Before(q) {
			add(b)
		}
		add(q)
	}
	if scene.Quest != "" {
		was := p.pos
		p.pos = s.hearthside(p)
		n, _ := scene.StepNumber(book)
		if at, err := s.skipToStep(p, book, scene.Quest, n, scene.AllQuests, more); err == nil {
			stood = &at
		}
		p.pos = was
	} else {
		if scene.AllQuests {
			for _, q := range book.Quests {
				add(q)
			}
		}
		p.journal, _ = s.questsDone(p, more)
		p.journal.KnowsAll = true // nobody asks them to take a lesson
	}
	p.char.Level, p.char.XP = scene.Level, 0
	for f := range progress.Types {
		if p.char.Has(f) {
			p.char.Weapons[f].Level = scene.Level // what a quest gave
		}
	}
	for i, w := range scene.Weapons {
		f, _ := progress.TypeByID(w.ID)
		p.char.Unlock(f)
		p.kit, _ = p.kit.FirstWeapon(t, f)
		of := &p.char.Weapons[f]
		of.Level = scene.WeaponLevel(w)
		for k, choice := range w.Twists {
			of.Twists.Picks[k] = uint8(choice)
		}
		of.Twists.Mastery = uint8(w.Mastery)
		p.char.Loadout[f], _ = w.Slots()
		if i == 0 {
			p.char.Hand = f
			p.kit = p.kit.HoldType(t, f)
		}
	}
	for _, g := range scene.Gear {
		if g.Keepsake != "" {
			kit, piece, _ := p.kit.GiveKeepsake(t, g.Keepsake)
			if p.kit = kit; !g.Pack {
				p.kit, _ = p.kit.Equip(piece.ID)
			}
			continue
		}
		piece, _ := g.Made() // Check has seen it
		p.kit, _ = p.kit.Put(piece, !g.Pack)
	}
	p.kit.Essence, p.kit.Fragments, p.kit.Embers = scene.Essence, scene.Fragments, scene.Embers
	for id, n := range scene.Materials {
		if n > 0 {
			p.kit.Materials[id] = n
		}
	}
	s.fit(p)
	return stood
}

// hearthside gives where a keeper first stands: beside their own hearth.
func (s *Server) hearthside(p *player) [3]float64 {
	x, z := s.home(p.number)
	return physics.Spawn(s.world, x, z).Pos
}

// sceneDeeds gives the deeds that brought the Home Keep to a stage.
func sceneDeeds(stage int) (d dungeon.Deeds) {
	for _, st := range homekeep.Built().Stages {
		if st.Stage > stage || st.Needs == nil {
			continue
		}
		if st.Needs.Dungeon != "" {
			d, _ = d.Clear(st.Needs.Dungeon)
		}
		if st.Needs.Do == homekeep.BringEmber {
			d, _ = d.Upgrade()
		}
	}
	return d
}

// sceneTells tells a keeper all that a scene may have changed of them, as they
// hear it when they join.
func (s *Server) sceneTells(p *player) {
	if p.in == proto.Land { // else the land comes whole when they are back
		for _, c := range build.ChangedIn(s.world, s.sampled, true) {
			p.out = append(p.out, proto.Chunk{At: c, Data: s.world.AppendChunk(nil, c[0], c[1], c[2])})
		}
	}
	s.sampled = nil
	s.questJoined(p)
	p.toldProgress(0, p.char.Hand)
	p.toldGear(proto.ActNone, 0, proto.Kept)
	p.out = append(p.out, proto.Deeds{Deeds: p.deeds}, proto.Secrets{Finds: p.finds})
	s.tellKeep(p)
	s.toldRecords(p)
	p.out = append(p.out, p.vitals())
	s.partyNews = true
}

// sceneSite gives the encounter site a place names.
func (s *Server) sceneSite(at playtest.Place) (*pocket, error) {
	var of []*pocket
	if s.packs != nil {
		for _, pk := range s.packs.pockets {
			if pk.zone.tune.Zone == at.Zone && pk.Role == at.Site {
				of = append(of, pk)
			}
		}
	}
	nth := max(1, at.Nth)
	if nth > len(of) {
		return nil, fmt.Errorf("server: %s has %d sites that are a %s, and no number %d", at.Zone, len(of), at.Site, nth)
	}
	return of[nth-1], nil
}

// sceneKinds gives the creatures of a scene as a site has its own, or the
// site's own with none given.
func (s *Server) sceneKinds(pk *pocket, creatures []playtest.Creature) ([]pocketKind, error) {
	if len(creatures) == 0 {
		return pk.own, nil
	}
	var out []pocketKind
	all := playtest.Creatures()
	for _, c := range creatures {
		i := slices.IndexFunc(all, func(k playtest.Kind) bool { return k.ID == c.ID })
		kind, ok := s.creatureKind(c.ID)
		if i < 0 || !ok {
			return nil, fmt.Errorf("server: the game cannot put a %q out", c.ID)
		}
		as := all[i].As
		as.Count = [2]int{max(1, c.Count), max(1, c.Count)}
		as.NightExtra, as.Share, as.ByParty = 0, "", false
		as.Levels = [2]int{all[i].Levels[0], all[i].Levels[0]}
		if c.Level > 0 {
			as.Levels = [2]int{c.Level, c.Level}
		}
		out = append(out, pocketKind{as, kind})
	}
	return out, nil
}

// sceneSites makes every encounter site as in a new world, with the scene's
// creatures at its own, or with none anywhere. They come out at the next Tick.
func (s *Server) sceneSites(site *pocket, kinds []pocketKind) {
	if s.packs == nil {
		return
	}
	for _, pk := range s.packs.pockets {
		s.pocketEmpty(pk)
		s.bannerOff(pk)
		pk.fills, pk.again, pk.wait, pk.party, pk.dawn = 0, 0, 0, 0, false
		pk.kind = pk.own
		if s.scene.NoCreatures {
			pk.cleared, pk.wait = true, math.Inf(1)
		}
	}
	if site != nil {
		site.kind = kinds
	}
}

// sceneBanner gives where a keeper starts before a site's Heroic Challenge
// banner, and the way to it.
func (s *Server) sceneBanner(site *pocket) (at [3]float64, yaw float64, ok bool) {
	for _, b := range s.land.Banners() {
		if b.Site != site.ID {
			continue
		}
		for out := 6.0; out >= 1; out-- { // as far as the ground is open
			if at, ok = s.sceneGround(b.Pos[0]+out*math.Cos(b.Facing), b.Pos[2]+out*math.Sin(b.Facing)); ok {
				return at, math.Atan2(b.Pos[2]-at[2], b.Pos[0]-at[0]), true
			}
		}
	}
	return at, 0, false
}

// sceneStart gives where a keeper starts at a site, and the way to its middle:
// on open ground just out of its clear reach, so that its creatures come out
// at once, by the way in that is easiest to walk.
func (s *Server) sceneStart(site *pocket) (at [3]float64, yaw float64, ok bool) {
	const ways = 48
	type way struct {
		at   [3]float64
		cost float64
	}
	var found []way
	tune := site.zone.tune
	for out := tune.ClearReach + 2; out < tune.WakeReach-1; out += 3 {
		for k := range ways {
			a := 2 * math.Pi * float64(k) / ways
			dx, dz := math.Cos(a), math.Sin(a)
			far := site.Radius + out
			feet, open := s.sceneGround(site.X+dx*far, site.Z+dz*far)
			if !open {
				continue
			}
			w := way{at: feet}
			// The walk in, a block at a time: a step up is a jump, a higher
			// one and water are a way round.
			last := feet[1]
			for d := far - 1; d > 0; d-- {
				step, open := s.sceneGround(site.X+dx*d, site.Z+dz*d)
				if !open {
					w.cost += 4
					continue
				}
				switch rise := step[1] - last; {
				case rise > 1, rise < -3:
					w.cost += 6
				case rise != 0:
					w.cost++
				}
				last = step[1]
			}
			for _, o := range s.packs.pockets {
				if o != site && o.away(feet) < o.zone.tune.ClearReach {
					w.cost += 8 // its creatures would not be out, or be at them
				}
			}
			found = append(found, w)
		}
	}
	if len(found) == 0 {
		return at, 0, false
	}
	best := slices.MinFunc(found, func(a, b way) int { return cmp.Compare(a.cost, b.cost) })
	return best.at, math.Atan2(site.Z-best.at[2], site.X-best.at[0]), true
}

// sceneGround gives where feet are on dry open ground at a place of the wild,
// or false.
func (s *Server) sceneGround(x, z float64) ([3]float64, bool) {
	cx, cz := int(math.Floor(x)), int(math.Floor(z))
	if !s.wild(cx, cz) {
		return [3]float64{}, false
	}
	ground := s.land.Ground(cx, cz)
	for _, dy := range [...]int{0, 1, -1, 2, -2} {
		y := ground + dy
		if s.standable(cx, y, cz) && !s.world.At(cx, y, cz).Liquid() {
			return [3]float64{float64(cx) + 0.5, float64(y), float64(cz) + 0.5}, true
		}
	}
	return [3]float64{}, false
}
