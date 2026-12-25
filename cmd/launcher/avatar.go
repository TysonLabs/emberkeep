package main

import (
	"strings"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The player's picture: one of the game's keepers, or just the name
// (issue #540). It is never a photo: there is no way to give one. It is
// only the launcher's: how a keeper looks in the game is chosen there.

// The pictures a player can choose, as the settings keep them. The first
// is the one a player starts with, and justName shows no keeper.
var avatars = []string{"wayfarer", "ironbound", "emberforged", justName}

const justName = "name"

// avatarOf gives a picture the launcher has: the first for one it does
// not know, such as one of a newer launcher.
func avatarOf(id string) string {
	for _, a := range avatars {
		if a == id {
			return a
		}
	}
	return avatars[0]
}

// avatarIn draws a player's picture in a square: the keeper, or the first
// letter of the name.
func (u *ui) avatarIn(r kit.Rect, id, name string) {
	k := u.kit
	if id = avatarOf(id); id != justName {
		k.Picture(r, u.art["keepers/"+id])
		return
	}
	k.Box(r, slate.Active, slate.Edge, kit.BorderWidth)
	first := "?"
	if l := []rune(strings.TrimSpace(name)); len(l) > 0 {
		first = strings.ToUpper(string(l[:1]))
	}
	k.LabelIn(r, first, kit.Size(r.H*0.5), kit.Strong, slate.Gold)
}

// avatarRow draws the pictures to choose from, from a point, and gives
// the one that is chosen now.
func (u *ui) avatarRow(x, y, size float32, chosen, name string) string {
	k := u.kit
	now := avatarOf(chosen)
	for i, id := range avatars {
		r := kit.Rect{X: x + float32(i)*(size+avatarGap), Y: y, W: size, H: size}
		used, over, ringed := k.Part(r, true)
		edge, width := slate.Edge, float32(kit.BorderWidth)
		switch {
		case id == now:
			edge, width = slate.Gold, 3
		case over:
			edge = slate.Gold
		}
		k.Box(r, slate.Raised, edge, width)
		u.avatarIn(kit.Rect{X: r.X + 5, Y: r.Y + 5, W: size - 10, H: size - 10}, id, name)
		if ringed {
			k.Ring(r)
		}
		if used {
			chosen = id
		}
	}
	return chosen
}

const avatarGap = 12

// avatarRowW gives how wide the pictures are together.
func avatarRowW(size float32) float32 {
	return float32(len(avatars))*(size+avatarGap) - avatarGap
}
