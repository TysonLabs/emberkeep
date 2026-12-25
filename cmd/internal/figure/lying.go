package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Lying is a loot piece as it lies on the ground (#604), from its own .vox
// file of models/gear. What can stand, a helm and boots, stands; all else
// lies on its flat side.
type Lying struct {
	g    *grid
	mesh rl.Mesh
	at   rig.Mat // from the middle of the ground under it to the part
}

// LyingFile names the model file a piece lies as, and "" for one that has none:
// the legs, the gloves and the boots of a tier, an amulet, a ring, and a tier's
// weapon that is not a sword.
func LyingFile(it loot.Item) string {
	if it.Unique != "" {
		if uniqueOf(it.Unique) == nil {
			return ""
		}
		return "uniques/" + it.Unique
	}
	name := ""
	switch it.Slot {
	case loot.Helm:
		name = "helm"
	case loot.Chest:
		name = "chest"
	case loot.Cape:
		name = "cape"
	case loot.OffHand:
		name = "shield"
	case loot.MainHand:
		if it.Weapon == progress.SwordShield {
			name = "sword"
		}
	}
	if name == "" || it.Tier.ID() == "" {
		return ""
	}
	return "tiers/" + it.Tier.ID() + "/" + name
}

// NewLying makes a piece that has a file (LyingFile). With upload set it is
// put on the graphics card, which needs the window open; Unload frees it.
func NewLying(it loot.Item, upload bool) (*Lying, error) {
	f := map[loot.Slot]fit{loot.Helm: helmFit, loot.Chest: chestFit, loot.Cape: capeFit, loot.MainHand: swordFit, loot.OffHand: guardFit}[it.Slot]
	if u := uniqueOf(it.Unique); u != nil {
		f = u.fit
	}
	g, err := gearGrid(LyingFile(it), f)
	if err != nil {
		return nil, err
	}
	l := &Lying{g: g}
	turns := []rig.Mat{rig.Shift(0, 0, 0)}
	if it.Slot != loot.Helm && it.Slot != loot.Boots {
		turns = append(turns,
			rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: math.Pi / 2}),
			rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: math.Pi / 2}))
	}
	least := math.Inf(1)
	for _, turn := range turns {
		lo, hi := boundsOf(g.corners(turn))
		if tall := hi[1] - lo[1]; tall < least-1e-9 {
			least = tall
			l.at = rig.Shift(-(lo[0]+hi[0])/2, -lo[1], -(lo[2]+hi[2])/2).Then(turn)
		}
	}
	if upload {
		l.mesh = g.mesh()
	}
	return l, nil
}

func boundsOf(corners [][3]float64) (lo, hi [3]float64) {
	for k := range lo {
		lo[k], hi[k] = math.Inf(1), math.Inf(-1)
	}
	for _, p := range corners {
		for k := range p {
			lo[k], hi[k] = min(lo[k], p[k]), max(hi[k], p[k])
		}
	}
	return lo, hi
}

// Box gives the corners of the box it fits in, from the middle of the ground
// under it, in blocks.
func (l *Lying) Box() (lo, hi [3]float64) { return boundsOf(l.g.corners(l.at)) }

// Draw renders it at a place on the ground, turned by yaw and tumbled about
// its middle, lit by the sun and the sky. It must be called inside the 3D view.
func (l *Lying) Draw(at [3]float64, yaw, tumble float64) {
	lightFigure(1)
	rl.DrawRenderBatchActive()
	m := rig.Shift(at[0], at[1], at[2]).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: yaw}))
	if tumble != 0 {
		m = m.Then(rig.Shift(0, 0.2, 0)).Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: tumble})).Then(rig.Shift(0, -0.2, 0))
	}
	part(l.mesh, m.Then(l.at))
}

// Unload takes it off the graphics card.
func (l *Lying) Unload() { gpumesh.Free(&l.mesh) }
