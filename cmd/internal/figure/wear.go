package figure

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
	voxfile "github.com/TysonLabs/emberkeep/internal/vox"
	"github.com/TysonLabs/emberkeep/models"
)

// The loot pieces (#604): what a keeper wears and holds, from the .vox files
// of models/gear. A Look names a piece for each slot, and Dress puts them on a
// character's own joints. Legs, boots and gloves have no .vox file of a tier:
// they are the built-in shapes in the tier's colours (tierSets).

// Look is what a keeper has on: the model's name for each slot that shows,
// "" for none. A tier's piece has the tier's id (loot.Tier.ID), and a boss's
// piece its own name (Uniques). Looks can be compared, so one can be a key.
type Look struct {
	Helm, Chest, Legs, Boots, Gloves, Cape string
	MainHand, OffHand                      string
}

// at gives the place of a slot in the look, or nil for a slot that does not
// show: an amulet and a ring are too small.
func (l *Look) at(slot loot.Slot) *string {
	switch slot {
	case loot.Helm:
		return &l.Helm
	case loot.Chest:
		return &l.Chest
	case loot.Legs:
		return &l.Legs
	case loot.Boots:
		return &l.Boots
	case loot.Gloves:
		return &l.Gloves
	case loot.Cape:
		return &l.Cape
	case loot.MainHand:
		return &l.MainHand
	case loot.OffHand:
		return &l.OffHand
	}
	return nil
}

// Put names the model for a slot, or takes it off with "". It refuses a slot
// that does not show and a model that is not made for the slot.
func (l *Look) Put(slot loot.Slot, model string) error {
	at := l.at(slot)
	if at == nil {
		return fmt.Errorf("slot %q does not show on a keeper", slot.ID())
	}
	if model != "" && !slices.Contains(ModelsFor(slot), model) {
		return fmt.Errorf("slot %s has no model %q", slot.ID(), model)
	}
	*at = model
	return nil
}

// LookOf is a look with one tier's piece in every slot.
func LookOf(tier loot.Tier) Look {
	id := tier.ID()
	return Look{Helm: id, Chest: id, Legs: id, Boots: id, Gloves: id, Cape: id, MainHand: id, OffHand: id}
}

// ShownSlots are the slots a keeper's look shows, in the slots' order.
func ShownSlots() []loot.Slot {
	var out []loot.Slot
	for s := range loot.Slots {
		if new(Look).at(s) != nil {
			out = append(out, s)
		}
	}
	return out
}

// Tiers are the tiers that have models, in their order.
func Tiers() []loot.Tier {
	var out []loot.Tier
	for t := range loot.Tiers {
		if t.ID() != "" {
			out = append(out, t)
		}
	}
	return out
}

// ModelsFor names every model a slot can show: the tiers' and the bosses'.
func ModelsFor(slot loot.Slot) []string {
	if new(Look).at(slot) == nil {
		return nil
	}
	var out []string
	for _, t := range Tiers() {
		out = append(out, t.ID())
	}
	for _, u := range uniques {
		if u.slot == slot {
			out = append(out, u.id)
		}
	}
	return out
}

// Uniques names the bosses' pieces.
func Uniques() []string {
	var out []string
	for _, u := range uniques {
		out = append(out, u.id)
	}
	return out
}

// SlotOfUnique gives the slot a boss's piece goes in.
func SlotOfUnique(id string) (loot.Slot, bool) {
	for _, u := range uniques {
		if u.id == id {
			return u.slot, true
		}
	}
	return 0, false
}

// fit says how a file's voxels sit on a keeper: how many make a block, and
// where in the editor's axes the joint is that the piece turns about.
type fit struct {
	perBlock int
	joint    [3]float64
}

// How the tiers' files fit. Every tier's file of a kind has the same size and
// the same places, so one fit does for all six.
//
// The armour is a little larger than the fine voxels of the body (1/32), as
// the body it is drawn for is narrower than a keeper's.
var (
	helmFit  = fit{22, [3]float64{11, 10, 3}}
	chestFit = fit{22, [3]float64{14, 8, 0}}
	capeFit  = fit{22, [3]float64{11, -2.5, 8}}
	swordFit = fit{24, [3]float64{8, 4, 7}}
	guardFit = fit{22, [3]float64{10, 3, 13}} // a tier's shield
)

// raised is a helm that sits higher than helmFit: Meadow Copper's is an open
// cap, whose rim is at the brow and whose straps are on the cheeks.
var raised = map[string]float64{loot.MeadowCopper.ID(): 5}

// The rows and columns the chest is cut at, in the editor's voxels: each
// shoulder piece goes with its upper arm.
const (
	pauldronWide = 7  // columns of a shoulder piece, from the outside
	pauldronLow  = 14 // its lowest row
)

// capeRim is the row of a cape's file the cloth hangs from, under the collar.
const capeRim = 25

// unique is a boss's piece.
type unique struct {
	id, name string
	slot     loot.Slot
	fit      fit
	// For a weapon held in both hands: how the body rests with it, and the
	// part of its haft, in blocks from the right hand along its length, that
	// the left hand takes.
	rest pose.Rest
	haft *[2]float64
}

var uniques = []unique{
	{id: "bog_walker_boots", name: "Bog-Walker Boots", slot: loot.Boots, fit: fit{28, [3]float64{0, 9.5, 21}}},
	{id: "crystal_troll_maul", name: "Crystal Troll's Heavy Maul", slot: loot.MainHand, fit: fit{24, [3]float64{13, 8, 10}},
		rest: "great-axe", haft: &[2]float64{0.2, 0.75}},
	{id: "amber_lantern_staff", name: "Amber Lantern Staff", slot: loot.MainHand, fit: fit{24, [3]float64{10, 7, 17}},
		rest: pose.RestStaff, haft: &[2]float64{0.2, 0.6}},
	{id: "dread_knight_ashen_blade", name: "Dread Knight's Ashen Blade", slot: loot.MainHand, fit: fit{24, [3]float64{10, 4, 9}},
		rest: "great-axe", haft: &[2]float64{-0.21, -0.15}},
	{id: "heartfire_greatsword", name: "Heartfire Greatsword", slot: loot.MainHand, fit: fit{24, [3]float64{12, 4, 11}},
		rest: "great-axe", haft: &[2]float64{-0.25, -0.18}},
	{id: "heartfire_dragon_scale_shield", name: "Heartfire Dragon Scale Shield", slot: loot.OffHand, fit: fit{24, [3]float64{13, 5, 17}}},
}

func uniqueOf(id string) *unique {
	for i := range uniques {
		if uniques[i].id == id {
			return &uniques[i]
		}
	}
	return nil
}

// tierNames are the tiers' names of data/gear/catalogue.json, for an item's name.
var tierNames = map[string]string{
	"meadow_copper": "Meadow Copper", "crag_crystal": "Crag Crystal", "bog_hide": "Bog-Hide",
	"amber_gilt": "Amber-Gilt", "ashen_obsidian": "Ashen Obsidian", "heartfire_dragonscale": "Heartfire Dragonscale",
}

// gearGrid reads a file of models/gear, with each colour as it was painted.
func gearGrid(path string, f fit) (*grid, error) {
	b, err := fs.ReadFile(models.Gear, "gear/"+path+".vox")
	if err != nil {
		return nil, err
	}
	v, err := voxfile.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	g, err := fromVox(v, f.joint, nil, f.perBlock, true)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return g, nil
}

// keep gives the part with only the cells of some of the editor's columns and
// rows: x0 up to but not including x1, and z0 up to but not including z1.
func (g *grid) keep(x0, x1, z0, z1 int) *grid {
	out := *g
	out.cells = make([]rl.Color, len(g.cells))
	for y := max(0, z0); y < min(g.ny, z1); y++ {
		for z := range g.nz {
			if x := g.nz - 1 - z; x < x0 || x >= x1 {
				continue
			}
			row := (y*g.nz + z) * g.nx
			copy(out.cells[row:row+g.nx], g.cells[row:row+g.nx])
		}
	}
	return &out
}

// about gives the part turning about another joint, in the editor's axes.
func (g *grid) about(joint [3]float64) *grid {
	f := *g
	f.px, f.py, f.pz = float32(float64(g.nx)-joint[1]), float32(joint[2]), float32(float64(g.nz)-joint[0])
	return &f
}

// quarter turns the part a quarter about its up: what looked forwards looks to
// the left. A held thing is drawn in the editor with its flat to the front, and
// in the hand a blade's edge is ahead and a shield's face to the outside.
func (g *grid) quarter() *grid {
	t := newGrid(g.nz, g.ny, g.nx, g.pz, g.py, float32(g.nx)-g.px)
	t.size, t.exact = g.size, g.exact
	for y := range g.ny {
		for z := range g.nz {
			for x := range g.nx {
				t.cells[(y*t.nz+(g.nx-1-x))*t.nx+z] = g.cells[(y*g.nz+z)*g.nx+x]
			}
		}
	}
	return t
}

// layer is a piece worn over a bone, besides the body's own part there.
type layer struct {
	bone int
	g    *grid
	body bool // it is the body showing past a piece, and no part of the piece
}

// layerMesh is a layer on the graphics card.
type layerMesh struct {
	bone int
	mesh rl.Mesh
}

// Dress gives a character with a look on: its body, its weapon and shield
// (Model.Weapon and Shield) and its cape (Model.Cape). A slot with no model
// leaves what the character came with. A weapon for both hands leaves the off
// hand empty. With upload set it is put on the graphics card, which needs the
// window open; Unload frees it.
func Dress(m *Model, look Look, upload bool) (Model, error) {
	if m.sculpt == nil {
		return Model{}, errors.New("only a person can wear gear")
	}
	for _, slot := range ShownSlots() {
		if err := new(Look).Put(slot, *look.at(slot)); err != nil {
			return Model{}, err
		}
	}
	c, err := m.sculpt.dressed(look)
	if err != nil {
		return Model{}, err
	}
	main, off, err := heldBy(look)
	if err != nil {
		return Model{}, err
	}
	cape, err := capeOf(look.Cape)
	if err != nil {
		return Model{}, err
	}
	out := newModel(m.Name, m.Note, c, upload)
	out.Body, out.Cape = m.Body, cape
	out.wield(main, off)
	if upload {
		for _, it := range []*Item{main, off} {
			if it != nil {
				it.mesh = it.shape.mesh()
			}
		}
		if cape != nil {
			cape.collar.mesh, cape.cloth.mesh = cape.collar.of.grid().mesh(), cape.cloth.of.grid().mesh()
		}
	}
	return out, nil
}

// dressed gives the sculpt with the pieces of a look on it, but for what the
// hands hold and the cape.
func (c *sculpt) dressed(look Look) (*sculpt, error) {
	d := *c
	d.swap, d.over = map[int]*grid{}, nil
	for _, wear := range []func(*sculpt, Look) error{wearLegs, wearBoots, wearGloves, wearChest, wearHelm} {
		if err := wear(&d, look); err != nil {
			return nil, err
		}
	}
	return &d, nil
}

// wield changes what the character came with for what a look holds.
func (m *Model) wield(main, off *Item) {
	m.wornMain, m.wornOff = main, off
	if main != nil {
		m.Weapon.unload()
		m.Weapon = main
	}
	if off != nil || m.Weapon != nil && m.Weapon.Alone {
		m.Shield.unload()
		m.Shield = off
	}
}

// Hands gives what a character's hands hold when the game gives them main and
// off, the things of their weapon type: a worn piece of loot goes in the place
// of its hand's, so a worn shield replaces a sword's own and a keeper never has
// two (#604). A weapon for both hands leaves no room for a shield.
func (m *Model) Hands(main, off *Item) (_, _ *Item) {
	if m.wornMain != nil {
		main = m.wornMain
		if main.Alone {
			return main, nil
		}
	}
	if m.wornOff != nil && (main == nil || !main.Alone) && (off == nil || !off.Alone) {
		off = m.wornOff
	}
	return main, off
}

func take(c *sculpt, from *sculpt, bones ...int) {
	parts := from.parts()
	for _, b := range bones {
		c.swap[b] = parts[b]
	}
}

func wearLegs(c *sculpt, look Look) error {
	if look.Legs != "" {
		take(c, tierSet(look.Legs), pose.BonePelvis, pose.BoneThighR, pose.BoneThighL)
	}
	return nil
}

func wearGloves(c *sculpt, look Look) error {
	if look.Gloves != "" {
		take(c, tierSet(look.Gloves), pose.BoneForearmR, pose.BoneHandR, pose.BoneForearmL, pose.BoneHandL)
	}
	return nil
}

func wearBoots(c *sculpt, look Look) error {
	u := uniqueOf(look.Boots)
	if u == nil {
		if look.Boots != "" {
			take(c, tierSet(look.Boots), pose.BoneShinR, pose.BoneFootR, pose.BoneToeR, pose.BoneShinL, pose.BoneFootL, pose.BoneToeL)
		}
		return nil
	}
	pair, err := gearGrid("uniques/"+u.id, u.fit)
	if err != nil {
		return err
	}
	// The file holds the pair, the right one at the low X. The leg inside
	// shows only above the filled part of the boot.
	const middle, ankleDeep = 14, 17
	own := c.parts()
	for i, side := range []struct{ shin, foot, toe, x0, x1 int }{
		{pose.BoneShinR, pose.BoneFootR, pose.BoneToeR, 0, middle},
		{pose.BoneShinL, pose.BoneFootL, pose.BoneToeL, middle, 2 * middle},
	} {
		joint := u.fit.joint
		joint[0] = []float64{7, 21}[i]
		boot := pair.keep(side.x0, side.x1, 0, pair.ny).about(joint)
		c.swap[side.shin], c.swap[side.foot], c.swap[side.toe] = cutLeg(boot)
		if leg := own[side.shin]; leg != nil {
			_, top := leg.split(float32((ankleDeep - joint[2]) / float64(u.fit.perBlock) / float64(leg.voxel())))
			c.over = append(c.over, layer{side.shin, top, true})
		}
	}
	return nil
}

func wearChest(c *sculpt, look Look) error {
	if look.Chest == "" {
		return nil
	}
	g, err := gearGrid("tiers/"+look.Chest+"/chest", chestFit)
	if err != nil {
		return err
	}
	k := float64(chestFit.perBlock)
	wide := g.nz
	// The body of it, cut at the chest's joint as the torso is.
	trunk := g.keep(pauldronWide-1, wide-pauldronWide+1, 0, g.ny)
	up := float32(pose.ChestUp * k)
	belly, chest := trunk.split(up)
	c.swap[pose.BoneTorso], c.swap[pose.BoneChest] = belly, chest.from(up)
	// The neck of the character's own body stands in it.
	_, neck := c.torso.split(float32(voxBody.Torso / float64(c.torso.voxel())))
	c.over = append(c.over, layer{pose.BoneChest, neck.from(float32(pose.ChestUp / float64(c.torso.voxel()))), true})
	// Each shoulder piece, on the sleeve under it.
	shoulder := (voxBody.Torso - shoulderDrop) * k
	arms := tierSet(look.Chest).parts()
	low := (pauldronLow - shoulder) / k // below the joint, in blocks
	for _, side := range []struct {
		bone, x0, x1 int
		mid          float64
	}{
		{pose.BoneUpperArmR, 0, pauldronWide, pauldronWide / 2.0},
		{pose.BoneUpperArmL, wide - pauldronWide, wide, float64(wide) - pauldronWide/2.0},
	} {
		sleeve, _ := arms[side.bone].split(float32(low / float64(arms[side.bone].voxel())))
		c.swap[side.bone] = sleeve
		piece := g.keep(side.x0, side.x1, pauldronLow, g.ny).about([3]float64{side.mid, chestFit.joint[1], shoulder})
		c.over = append(c.over, layer{side.bone, piece, false})
	}
	return nil
}

// shoulderDrop is how far the shoulder joints are below the top of the torso,
// as the person's rig has them (package pose).
const shoulderDrop = 2 * vox

func wearHelm(c *sculpt, look Look) error {
	if look.Helm == "" {
		return nil
	}
	f := helmFit
	up, open := raised[look.Helm]
	f.joint[2] -= up
	g, err := gearGrid("tiers/"+look.Helm+"/helm", f)
	if err != nil {
		return err
	}
	c.swap[pose.BoneHead] = g
	if open {
		c.over = append(c.over, layer{pose.BoneHead, bareHead(), true})
	}
	return nil
}

// heldBy makes what the hands of a look hold.
func heldBy(look Look) (main, off *Item, err error) {
	if id := look.MainHand; id != "" {
		u, path, f, name := uniqueOf(id), "tiers/"+id+"/sword", swordFit, tierNames[id]+" sword"
		if u != nil {
			path, f, name = "uniques/"+id, u.fit, u.name
		}
		g, err := gearGrid(path, f)
		if err != nil {
			return nil, nil, err
		}
		main = newItem(name, MainHand, g.quarter(), 0)
		if u != nil && u.haft != nil {
			main.Alone, main.haft, main.Rest = true, u.haft, u.rest
		}
	}
	if id := look.OffHand; id != "" && (main == nil || !main.Alone) {
		u, path, f, name := uniqueOf(id), "tiers/"+id+"/shield", guardFit, tierNames[id]+" shield"
		if u != nil {
			path, f, name = "uniques/"+id, u.fit, u.name
		}
		g, err := gearGrid(path, f)
		if err != nil {
			return nil, nil, err
		}
		off = newItem(name, OffHand, g.quarter(), 0)
	}
	return main, off, nil
}

// capeOf makes a tier's cape: its collar lies still on the shoulders, and the
// cloth hangs from under it.
func capeOf(tier string) (*Cape, error) {
	if tier == "" {
		return nil, nil
	}
	g, err := gearGrid("tiers/"+tier+"/cape", capeFit)
	if err != nil {
		return nil, err
	}
	hinge := [3]float64{capeFit.joint[0], 4, capeRim}
	worn := func(name string, g *grid) *WornItem {
		w := &WornItem{Name: name, bone: wornBack, of: &sculpture{made: g}}
		w.Lo, w.Hi = boxOf(g)
		return w
	}
	k := float64(capeFit.perBlock)
	return &Cape{
		collar: worn("Collar", g.keep(0, g.nz, capeRim, g.ny)),
		cloth:  worn("Cloth", g.keep(0, g.nz, 0, capeRim).about(hinge)),
		hinge:  rig.Shift((capeFit.joint[1]-hinge[1])/k, (hinge[2]-capeFit.joint[2])/k, 0),
	}, nil
}
