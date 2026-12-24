package main

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The party banner (#467): what Better Together gives. It stands by the
// keeper's own hearth from then on, and a small one hangs over the party's
// cards with a sign for each of the four jobs: those the party has are
// bright, so four who cannot read see who is missing.

// partyBanner is its id in a quest's rewards (quest.Lasting).
const partyBanner = "party_banner"

// bannerSigns are the pictures of the four jobs, by gear.Line from Melee.
var bannerSigns = [...]string{"job_shield", "job_arrow", "job_flame", "job_plus"}

// bannerCloth is the red of the banner's edge, darker: the signs shine on it.
var bannerCloth = rl.NewColor(0x6E, 0x2A, 0x24, 0xE6)

// bannerAt is where it stands, from the middle of the hearth, in blocks:
// clear of the signpost and the anvil.
var bannerAt = [2]float64{-2.6, -3.4}

func (g *game) hasBanner() bool {
	return slices.Contains(g.quests.journal.Opens, partyBanner)
}

// bannerPieces gives the banner by the keeper's hearth, while they are near.
func (g *game) bannerPieces() []setPiece {
	if !g.hasBanner() || g.at.realm != proto.Land || g.valley == nil {
		return nil
	}
	x, z := g.land.Grid().Centre(hexgrid.Place(me))
	at := [3]float64{x + bannerAt[0], 0, z + bannerAt[1]}
	if dx, dz := at[0]-float64(g.cam.X), at[2]-float64(g.cam.Z); dx*dx+dz*dz > questThingSeen*questThingSeen {
		return nil
	}
	ground := float64(g.land.Ground(int(x), int(z)) + 1)
	at[1] = floorUnder(g.valley, at[0], ground+3, at[2])
	return []setPiece{{name: "lesson_party_banner", at: at}}
}

// partyJobs says which of the four jobs a party has.
func partyJobs(members []proto.PartyKeeper) (has [len(bannerSigns)]bool) {
	for _, m := range members {
		if !m.Weapon.Built() {
			continue
		}
		if i := int(gear.LineOf(m.Weapon) - gear.Melee); i >= 0 && i < len(has) {
			has[i] = true
		}
	}
	return has
}

// partyBannerTall is how much room the small banner takes over the cards.
const partyBannerTall = 52

// drawPartyBanner draws the small banner over the cards of a party, at x, y,
// and gives how much room it took: none without a banner or a friend.
func (s *scene) drawPartyBanner(g *game, x, y float32) float32 {
	if !g.hasBanner() || len(g.party.Members) < 2 {
		return 0
	}
	k := s.hud
	const side, gap = 34, 8
	r := ui.Rect{X: x, Y: y, W: 4*side + 5*gap, H: partyBannerTall - 8}
	k.Box(ui.Rect{X: r.X - 4, Y: r.Y - 3, W: r.W + 8, H: 5}, ui.WarmGold, ui.Ground, 1) // its pole
	k.Box(r, bannerCloth, ui.Gold, 1)
	for i, has := range partyJobs(g.party.Members) {
		sx, alpha := r.X+gap+float32(i)*(side+gap), float32(0.22)
		if has {
			alpha = 1
		}
		drawQuestPicture(k, questPicture(bannerSigns[i], "star"), sx, r.Y+5, side, alpha, 1)
	}
	return partyBannerTall
}
