package main

import (
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The mixes' pictures (#484) for -skill-fx: mix- and the mix's id with
// dashes puts it before the player as a server would tell of it, and
// mix-straws shows the straw keepers (with -grounds).
var mixFXNames = func() (out []string) {
	for _, m := range combat.BuiltMixes() {
		out = append(out, "mix-"+strings.ReplaceAll(m.ID, "_", "-"))
	}
	return append(out, "mix-straws")
}()

// showMix stages a picture of a mix, and says whether the name is one.
func showMix(g *game, name string, now float64, at, chest func(d, right float64) [3]float64) bool {
	id, ok := strings.CutPrefix(name, "mix-")
	if !ok {
		return false
	}
	if id == "straws" {
		for _, l := range g.parts.straws {
			if l.Type == progress.FireStaff && l.Skill == 1 {
				sin, cos := math.Sincos(l.Yaw)
				g.player.Pos = [3]float64{l.Pos[0] + 2.3*cos, l.Pos[1], l.Pos[2] + 2.3*sin}
				g.turned = l.Yaw + math.Pi
				g.cam.Yaw = float32(g.turned)
			}
		}
		return true
	}
	id = strings.ReplaceAll(id, "-", "_")
	yaw := g.turned
	sin, cos := math.Sincos(yaw)
	way := [3]float64{-sin, 0, cos} // across the view
	const n = 1<<30 + 300
	for i, p := range [][2]float64{{8, -1.5}, {9, 2.5}} {
		g.sees(proto.Thing{ID: n + 50 + i, Kind: []int{proto.Sproutling, proto.MireNewt}[i], Pos: at(p[0], p[1]), Yaw: yaw + math.Pi, Health: 60, Most: 60})
	}
	spot := proto.Spot{ID: n, Who: me, Patch: true, Mix: id, At: at(8, 0), From: now - 0.4, Until: now + 0.4}
	shot := proto.Shot{ID: n, Who: me, Family: progress.Bow, Skill: 2, From: chest(4.5, -7), Dir: way, Speed: 30, Range: 20, At: now - 0.15, Mix: id}
	es := []proto.Event{
		proto.Mixed{Mix: id, Who: me, With: me, Pos: at(8, 0), At: now - 0.3},
		proto.CodexNote{What: proto.CodexFound, Entry: id, At: now},
	}
	switch id {
	case "golden_arrow", "flock_of_arrows":
		es = append(es, shot)
	case "special_delivery":
		shot.Mends = true
		es = append(es, shot)
	case "smoke_ring":
		spot.Form, spot.Radius, spot.Thick = proto.Ring, 7, 1.5
		es = append(es, spot)
	case "rolling_fire":
		spot.At, spot.Yaw, spot.Radius, spot.Length, spot.Width, spot.Thick = at(3, -6), yaw+0.5, 0, 16, 2, 1.5
		es = append(es, spot)
	case "one_keeper_band", "the_long_slide":
		spot.At, spot.Yaw, spot.Length, spot.Width = at(2, 0), yaw, 8, 3
		es = append(es, spot)
	case "rocket_boot":
		shot.Family, shot.Skill, shot.Speed, shot.Range = progress.Crossbow, 3, 22, 28 // #469
		es = append(es, shot)
	case "warm_blanket":
	case "bowling", "the_giant_snowball", "the_ghost_parade", "ding_a_zap", "little_thundercloud":
		stageLater(g, spot, now, yaw, at) // mixes_later.go
	case "the_garden_fence", "room_service", "tucked_in":
		stageHerb(g, spot, now, yaw, at) // mixes_herb.go
	default:
		spot.Radius = combat.BuiltMixes().Of(id).Burst.Radius
		es = append(es, spot)
	}
	g.hear(es)
	g.gear.bigAge = 1 // faded in
	return true
}
