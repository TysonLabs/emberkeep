package main

import (
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// demoMap sets the Map for a -menu picture: some of every mark, and what the
// name asks for.
func demoMap(g *game, what string) {
	x, z := g.player.Pos[0], g.player.Pos[2]
	kx, _, kz := g.land.KeepOrigin()
	shot := mapShot{on: true, x: x, z: z, blocks: mapRegion}
	g.others = map[int]*other{2: {name: "Bo", shown: [3]float64{x + 60, 200, z - 40}}}
	journal := &g.quests.journal
	g.quests.heard = true
	journal.Quests = []quest.Entry{
		{ID: "careful_scratches", Done: true},
		{ID: "nobody_said_stop", Done: true},
		{ID: "polite_weeds", Done: true},
		{ID: "statue_blinked", Step: "lamp"},
		{ID: "the_lullaby", Step: "last_line"},
	}
	journal.Following = "the_lullaby"
	journal.Met = []string{"bell_ringer", "gardener", "librarian", "smith"}
	journal.Opens = []string{mapKey + "librarians_key", mapKey + "smiths_key"}
	g.progress.Character.Level = 10
	rooms := g.keepSecrets().Rooms
	for _, r := range rooms[:min(2, len(rooms))] { // the Home layout has none
		g.secrets.finds.Found = append(g.secrets.finds.Found, r.ID)
	}
	slices.Sort(g.secrets.finds.Found)
	for _, m := range g.questBook().Cast.Members {
		if _, ok := g.folkAt(m.ID); ok || m.Place == nil || m.Place.At == nil || m.Place.In != quest.InKeep {
			continue
		}
		if at, ok := g.land.KeepPlace(*m.Place.At); ok {
			g.folk = append(g.folk, castSpot{Key: m.ID, Who: m.ID, At: at})
		}
	}
	keep := func(blocks float64) { shot.x, shot.z, shot.blocks = float64(kx), float64(kz), blocks }
	switch name := strings.TrimPrefix(what, "map-"); name {
	case "world", "zones":
		shot.blocks = math.Inf(1)
	case "local":
		shot.blocks = mapNearest
	case "tip":
		shot.tip = mapMark{kind: mapNew, id: "burn_the_soup"}.key()
	case "card":
		keep(mapRegion)
		g.rpg.world.chosen = mapMark{kind: mapDone, id: "the_lullaby"}.key()
	case "waypoint":
		g.putWaypoint("", x+90, 0, z+40)
		g.rpg.world.chosen = mapMark{kind: mapWaypoint}.key()
	case "waystone":
		demoWaystones(g)
		w := g.land.Waystones()[0]
		shot.x, shot.z, shot.blocks = w.Pos[0], w.Pos[2], math.Inf(1)
		g.rpg.world.chosen = mapMark{kind: mapWaystone, id: append(g.waystones.lit, "")[0]}.key()
	case "spot":
		g.rpg.world.chosen, g.rpg.world.spot = spotKey, [2]float64{x + 90, z + 40}
	case "friends":
		g.others[3] = &other{name: "Ada", shown: [3]float64{x - 90, 200, z + 50}}
		g.others[4] = &other{name: "Wilhelmina", shown: [3]float64{float64(kx), 200, float64(kz)}}
	case "friend":
		g.party.Members = []proto.PartyKeeper{{Who: me, Name: "Ann"}, {Who: 2, Name: "Bo"}}
		g.rpg.world.chosen = mapMark{kind: mapFriend, id: "2"}.key()
	case "no-quests", "no-family", "no-secrets", "no-danger":
		keep(mapRegion)
		g.rpg.world.off[map[string]mapGroup{"no-quests": mapQuests, "no-family": mapFamily, "no-secrets": mapSecrets, "no-danger": mapDanger}[name]] = true
	}
	g.rpg.world.shot = shot
}

// demoWaypoint puts a waypoint ahead of the keeper, with its trail there
// already, for a picture: "-menu waypoint".
func demoWaypoint(g *game) {
	fx, _, fz := g.cam.Forward()
	d := math.Hypot(float64(fx), float64(fz))
	g.putWaypoint("", g.player.Pos[0]+45*float64(fx)/d, 0, g.player.Pos[2]+45*float64(fz)/d)
	for range 180 {
		g.passTrail(1.0 / 60)
	}
}
