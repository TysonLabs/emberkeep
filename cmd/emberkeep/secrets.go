package main

import (
	"fmt"
	"image/color"
	"math"
	"unicode"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Keep's secrets (#444, docs/keep.md "Secrets"). The server owns them:
// the game offers what the player stands at on the Tab prompt (pull the
// lever, push the cracked stone, unlock the door, take the key), asks the
// server with UseSecret, and shows what it says: toasts and a banner, the
// Codex entries found, and the tracker beside the small map in the Keep.
// Whether a door is open or a lever pulled it reads from the world's own
// blocks, which the server changes for everyone.

// secretNear is how near the player stands to a secret to use it: a block
// inside what the server allows, as for the hearth.
const secretNear = server.SecretReach - 1

// secretsTold is what the game knows of the Keep's secrets: where they
// are in this land, worked out once a land, and the keeper's own finds.
type secretsTold struct {
	of    worldgen.Land
	laid  bool
	at    worldgen.KeepSecrets
	finds keep.Finds
}

// keepSecrets gives the Keep's secrets in the game's land.
func (g *game) keepSecrets() worldgen.KeepSecrets {
	if !g.secrets.laid || g.secrets.of != g.land {
		g.secrets.of, g.secrets.at, g.secrets.laid = g.land, g.land.KeepSecrets(), true
	}
	return g.secrets.at
}

// secretAt gives the secret the player stands at and may use, the nearest
// if more than one: its id for UseSecret and the Tab prompt's words.
func (g *game) secretAt() (id, word string, ok bool) {
	if g.at.realm != proto.Land || g.flying || g.busy() || g.valley == nil {
		return "", "", false
	}
	sec := g.keepSecrets()
	best := secretNear
	try := func(c [3]int, i, w string) {
		dx := g.player.Pos[0] - (float64(c[0]) + 0.5)
		dy := g.player.Pos[1] + 1 - (float64(c[1]) + 0.5)
		dz := g.player.Pos[2] - (float64(c[2]) + 0.5)
		if d := math.Sqrt(dx*dx + dy*dy + dz*dz); d <= best {
			best, id, word, ok = d, i, w, true
		}
	}
	for _, l := range sec.Levers {
		w := "Pull the lever"
		if g.valley.At(l.At[0], l.At[1], l.At[2]) == world.LeverPulled {
			w = "Push the lever back"
		}
		try(l.At, l.ID, w)
	}
	for _, r := range sec.Rooms {
		if r.Opens == keep.OpenLever || len(r.Door) == 0 || g.valley.At(r.Door[0].X, r.Door[0].Y, r.Door[0].Z) == world.Air {
			continue
		}
		w := "Push the cracked stone"
		if r.Opens == keep.OpenKey {
			w = "Locked"
			if g.secrets.finds.Has(r.Key) {
				w = "Unlock"
			}
		}
		try(r.Front, r.ID, w)
	}
	for _, k := range sec.Rests {
		if g.secrets.finds.Has(k.Key) {
			continue
		}
		key, _ := sec.Key(k.Key)
		try(k.At, k.Key, "Take "+key.Name)
	}
	return id, word, ok
}

// useSecret asks the server to use the secret the player stands at, and
// says whether there was one.
func (g *game) useSecret() bool {
	id, _, ok := g.secretAt()
	if ok {
		g.tell(proto.UseSecret{ID: id})
	}
	return ok
}

// learnSecrets takes the keeper's finds: the Codex entries of every key
// and room in them are found.
func (g *game) learnSecrets(e proto.Secrets) {
	g.secrets.finds = e.Finds
	for _, id := range e.Finds.Keys {
		g.meet(codex.FindSecret, id)
	}
	for _, id := range e.Finds.Found {
		g.meet(codex.FindSecret, id)
	}
}

// Toast kinds of the secrets.
const (
	toastSecret = toastKind(100 + iota) // a door or a room: a sparkle
	toastKey                            // a key: a gold key
)

// keyHint is the line under a key's toast.
const keyHint = "It opens a locked door in the Keep"

// secretNote shows what the server says of a secret: the keeper's own
// doings and finds, and what friends near did.
func (g *game) secretNote(e proto.SecretNote) {
	sec := g.keepSecrets()
	mine := e.Who == me
	roomName := func() string {
		if r, ok := sec.Room(e.ID); ok {
			return r.Name
		}
		return "a hidden room"
	}
	keyName := func() string {
		if k, ok := sec.Key(e.ID); ok {
			return k.Name
		}
		return "its key"
	}
	toast := func(kind toastKind, words, hint string) {
		g.gear.toasts = append(g.gear.toasts, toast{kind: kind, words: words, hint: hint})
	}
	switch e.Note {
	case proto.SecretFound:
		if mine {
			g.gear.big, g.gear.bigAge = "Secret found! "+capital(roomName()), 0
			return
		}
		toast(toastSecret, e.Name+" found "+roomName(), "")
	case proto.SecretOpened:
		if mine {
			toast(toastSecret, "A hidden door opens!", "")
			return
		}
		toast(toastSecret, e.Name+" opened a hidden door", "")
	case proto.SecretClosed:
		if mine {
			g.say("The hidden door closes.")
			return
		}
		toast(toastSecret, e.Name+" closed a hidden door", "")
	case proto.SecretKey:
		toast(toastKey, "Key found! "+capital(keyName()), keyHint)
	case proto.SecretHave:
		g.say("You have " + keyName() + " already.")
	case proto.SecretNeedKey:
		g.say("Locked. " + capital(keyName()) + " opens it.")
	case proto.SecretInside:
		g.say("Someone is inside. The door stays open.")
	}
}

// capital gives words with a capital first letter.
func capital(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

// inKeep says whether the player is on the Keep's Crag, or under it.
func (g *game) inKeep() bool {
	if g.at.realm != proto.Land {
		return false
	}
	x, z, inner, _, _, _, ok := g.land.KeepMist()
	return ok && math.Hypot(g.player.Pos[0]-float64(x), g.player.Pos[2]-float64(z)) < float64(inner)
}

// The secrets tracker's size, in design units (docs/ui.md "HUD").
const (
	trackerWide = 168
	trackerTall = 64
	trackerGap  = 8 // from the small map
	trackerKey  = 18
)

// drawSecrets draws the secrets tracker beside the small map while the
// player is in the Keep: how many hidden rooms they have found of all of
// them, and a key for each of the Keep's keys, gold if they carry it.
func (s *scene) drawSecrets(g *game) {
	if !g.inKeep() {
		return
	}
	sec := g.keepSecrets()
	if len(sec.Rooms) == 0 {
		return
	}
	k := s.hud
	m := planSmallMap(k.W())
	r := ui.Rect{X: m.X - trackerGap - trackerWide, Y: m.Y, W: trackerWide, H: trackerTall}
	k.Panel(r)
	found := 0
	for _, room := range sec.Rooms {
		if g.secrets.finds.HasFound(room.ID) {
			found++
		}
	}
	k.Icon(r.X+12, r.Y+10, 18, ui.IconSearch, ui.Gold)
	k.Label(r.X+36, r.Y+10, fmt.Sprintf("Secrets %d / %d", found, len(sec.Rooms)), ui.Small, ui.Strong, ui.Text)
	x := r.X + 12
	for _, key := range sec.Keys {
		ink := ui.TextDim
		if g.secrets.finds.Has(key.ID) {
			ink = ui.Gold
		}
		drawKey(k.Scale(), x, r.Y+36, trackerKey, ink)
		x += trackerKey + 8
	}
}

// drawKey draws a key lying on its side: a ring, a shaft and two teeth, in
// design units.
func drawKey(scale, x, y, d float32, c color.RGBA) {
	cy := (y + d/2) * scale
	ring := d * 0.28 * scale
	rl.DrawRing(rl.NewVector2((x+d*0.28)*scale, cy), ring*0.45, ring, 0, 360, 16, c)
	rl.DrawRectangleRec(rl.NewRectangle((x+d*0.52)*scale, cy-d*0.07*scale, d*0.48*scale, d*0.14*scale), c)
	for _, t := range []float32{0.72, 0.88} {
		rl.DrawRectangleRec(rl.NewRectangle((x+d*t)*scale, cy, d*0.1*scale, d*0.24*scale), c)
	}
}

// drawLootSecretIcon draws a secret toast's icon: a sparkle for a door or
// a room, a gold key for a key.
func drawLootSecretIcon(kind toastKind, scale, x, y, side float32, alpha float64) {
	gold := ui.Gold
	gold.A = uint8(255 * alpha)
	if kind == toastKey {
		drawKey(scale, x, y, side, gold)
		return
	}
	drawSparkle(scale, x, y, side, gold)
}
