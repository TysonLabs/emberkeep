package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Keep's wards (#443, docs/keep.md "Monsters in the open world"). The
// server says which ward the keeper stands in (WardState); there they
// fight its creatures on the land as in a dungeon: going down and getting
// up, and friends helping each other up. Coming in shows the ward's name
// and its enemy levels; waking in the Hearthyard after a fall says so.

// wardShown is the ward the keeper stands in.
type wardShown struct {
	name    string
	levels  [2]int
	body    sparring // going down and getting up, as in Sparring
	revives map[int]reviveShown
	since   float64 // when the keeper came in
}

// wardWait is the -ward-wait flag: a picture waits until the keeper is in
// a ward, then this many seconds more.
var wardWait float64

// wardWaitMost is how long a -ward-wait picture waits, once the land is
// drawn, for the keeper to be in a ward before it gives up: a start on a
// roof or a wall top is in no ward, and the keeper never walks (#451).
const wardWaitMost = 20.0

// wardWaitOver says why a -ward-wait picture cannot be taken: the land has
// been drawn for wardWaitMost seconds and the keeper is still in no ward.
// drawn says whether the land is drawn; the wait starts then.
func (g *game) wardWaitOver(drawn bool) error {
	if wardWait <= 0 || !drawn || g.ward != nil {
		return nil
	}
	if g.wardWaitFrom == 0 {
		g.wardWaitFrom = g.now()
	}
	if g.now()-g.wardWaitFrom < wardWaitMost {
		return nil
	}
	p := g.player.Pos
	return fmt.Errorf("-ward-wait: after %.0f s the keeper at %.1f, %.1f, %.1f is in no ward of the Keep: start on a ward's ground with -x and -z, for example -x 736 -z 861 in the Garden Ward of seed 1", wardWaitMost, p[0], p[1], p[2])
}

// maxWardLevel bounds the levels a WardState may name.
const maxWardLevel = 100

// wardState takes the ward the keeper stands in, or that they left it.
func (g *game) wardState(e proto.WardState) {
	if e.Name == "" {
		g.ward = nil
		if e.Home {
			g.wardBanners = append(g.wardBanners, dungeonBanner{kind: wardHome, at: g.now()})
		}
		return
	}
	lo, hi := e.Levels[0], e.Levels[1]
	if lo < 0 || hi < lo || hi > maxWardLevel {
		return
	}
	if g.ward != nil && g.ward.name == e.Name {
		return
	}
	g.ward = &wardShown{name: e.Name, levels: e.Levels, since: g.now()}
	g.wardBanners = append(g.wardBanners, dungeonBanner{kind: wardEnter, say: e.Name, line: wardLine(lo, hi), at: g.now()})
}

// tellKeepRose shows the name of the Home Keep's new stage, once (#549). A
// stage often comes as a dungeon is cleared, so it waits until the player is
// on the land and the land is there, with no menu over it. The stage a world
// has as they join it is no news.
func (g *game) tellKeepRose() {
	if !g.keepRose || g.at.realm != proto.Land || g.busy() || g.dungeon != nil || g.inMenu() {
		return
	}
	g.keepRose = false
	g.wardBanners = append(g.wardBanners, dungeonBanner{kind: homeKeepRose, say: homeKeepStage(g.land.KeepStage), line: "The Home Keep", at: g.now()})
}

// wardLine is a ward banner's second line: its enemy levels.
func wardLine(lo, hi int) string {
	if lo == hi {
		return fmt.Sprintf("Enemy level %d", lo)
	}
	return fmt.Sprintf("Enemy levels %d to %d", lo, hi)
}

// revivesShown gives how far each downed friend is helped up: in the
// dungeon run, or in the ward; nil in neither.
func (g *game) revivesShown() map[int]reviveShown {
	switch {
	case g.dungeon != nil:
		return g.dungeon.revives
	case g.ward != nil:
		return g.ward.revives
	}
	return nil
}

// drawWardOver draws what a ward shows over the world: its banners, the
// marks over friends who are down, and the keeper's own "Hang on!" and
// "Up you get!".
func (s *scene) drawWardOver(g *game, cam *flycam.Camera) {
	g.tellKeepRose()
	now, still := g.now(), g.settings.ReducedMotion
	keep := g.wardBanners[:0]
	for _, b := range g.wardBanners {
		if now < b.at+bannerSpan {
			keep = append(keep, b)
		}
	}
	g.wardBanners = keep
	if g.dungeon != nil {
		return // a dungeon's own screens
	}
	for _, b := range g.wardBanners {
		if now >= b.at {
			s.drawDungeonBanner(g, b, now, still)
			break
		}
	}
	w := g.ward
	if w == nil {
		return
	}
	if cam != nil {
		s.drawFallen(g, cam)
		s.drawReviveMarks(g, cam)
	}
	if w.body.wasDowned {
		alpha := upLook(now, w.body.downAt, w.body.upAt)
		if w.body.downed {
			s.drawHangOn(g, alpha)
		} else {
			s.drawUpYouGet(alpha)
		}
	}
}
