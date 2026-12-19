package carving

import (
	"image"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/carve"
)

// The faces a carve lays bare show the inside of the block: for sand, dirt
// and stone a tile of their own, the block's tile a little darker or
// lighter (spec section 3.3). The tints are in data/effects/carve.json
// (materials.*.exposed_percent) and the atlas paints them. With design's
// -data they change while the game runs; Tint paints the atlas again.

// Tint keeps a block atlas on the graphics card painted with the tints of
// the rules in use (carve.Tuned). The zero value paints at its first Keep.
type Tint struct {
	rules *carve.Rules // the rules the atlas was painted by
}

// Atlas paints the block atlas with the tints of the rules in use, and
// gives the Tint that knows it was painted so.
func Atlas() (*image.RGBA, Tint) {
	r := carve.Tuned()
	return atlas.Image(r.ExposedShares()), Tint{rules: r}
}

// stale says whether the rules in use paint the atlas differently from
// those it was painted by, and gives the rules in use.
func (t *Tint) stale() (*carve.Rules, bool) {
	r := carve.Tuned()
	if r == t.rules {
		return r, false
	}
	if t.rules == nil {
		return r, true
	}
	old, now := t.rules.ExposedShares(), r.ExposedShares()
	if len(old) != len(now) {
		return r, true
	}
	for k, v := range now {
		if w, ok := old[k]; !ok || w != v {
			return r, true
		}
	}
	return r, false
}

// Keep paints the texture again when the rules in use tint the atlas
// differently from those it was painted by, and makes its mipmaps again
// if it has them. over, when not nil, paints on the new atlas before it
// is put on the card (the game's custom block tiles, #297), and keeps
// it. Call it once a frame, before drawing with the texture. The window
// must be open.
func (t *Tint) Keep(texture *rl.Texture2D, over func(*image.RGBA)) {
	r, stale := t.stale()
	t.rules = r
	if !stale || texture.ID == 0 {
		return
	}
	img := atlas.Image(r.ExposedShares())
	if over != nil {
		over(img)
	}
	rl.UpdateTexture(*texture, img)
	if texture.Mipmaps > 1 {
		rl.GenTextureMipmaps(texture)
	}
}
