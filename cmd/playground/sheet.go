package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// A sheet is one picture made of cells: the same character seen from
// several sides, or at several moments of a movement, or several characters
// side by side. This file works out what goes in each cell. It does not
// draw, so it can be tested with no window.

// Limits on what can be asked for, so that a sheet fits in one texture.
const (
	minCell     = 64
	maxCell     = 1024
	maxFrames   = 64
	maxSheet    = 8192 // the longest side of a sheet, in points
	labelRoom   = 22   // the strip under each cell for its label
	titleRoom   = 30   // the strip along the top for the title
	fieldOfView = 30.0 // of the camera, up and down, in degrees
)

// view is one side to see a character from: how far round it the camera
// stands, in degrees. 0 is in front, 90 is on its right, 180 is behind.
type view struct {
	name  string
	angle float64
}

// rounds are the sides a character is shown from on a sheet of views.
var rounds = []view{{"front", 0}, {"three-quarter", 40}, {"right side", 90}, {"back", 180}, {"left three-quarter", 320}}

// focus is the part of the body a picture is of: where its middle is, as a
// height above the feet, and how tall a space it shows, both in blocks.
// along moves the middle ahead of the body, along +X: to see the ground
// an attack covers.
type focus struct {
	middle, span, along float64
}

// focusNames are the parts that can be asked for, in the order to list them.
var focusNames = []string{"body", "head", "torso", "hands", "legs"}

// focusOn works out the space to show for a part of a body.
func focusOn(part string, b pose.Body) (focus, error) {
	// A zero body means the standard human body to pose.Animator. Keep the
	// same meaning here: a line-up can be requested with a creature selected,
	// whose model has no human Body of its own, but is still framed for the
	// people standing beside it.
	if b == (pose.Body{}) {
		b = pose.Standard
	}
	hips := b.HipHeight()
	switch part {
	case "body":
		// Room above for a hat and a raised weapon, and below for the ground.
		return focus{middle: b.Height() * 0.52, span: b.Height() * 1.35}, nil
	case "head":
		return focus{middle: b.EyeHeight() + b.Head*0.1, span: b.Head * 2.4}, nil
	case "torso":
		return focus{middle: hips + b.Torso*0.5, span: b.Torso * 1.7}, nil
	case "hands":
		return focus{middle: hips, span: (b.UpperArm + b.Forearm) * 1.5}, nil
	case "legs":
		return focus{middle: hips * 0.5, span: hips * 1.35}, nil
	}
	return focus{}, fmt.Errorf("-focus must be one of %s", strings.Join(focusNames, ", "))
}

// swingRoom is the same for an action of a person: a swing reaches 4.5
// blocks, and a shield slam 6.
const swingRoom = 2.6

// wider gives the same middle with more space round it.
func (f focus) wider(by float64) focus {
	return focus{middle: f.middle, span: f.span * by, along: f.along}
}

// focusBox is the space to show for a thing that fits in a box standing
// on the ground: lo and hi are its corners, in blocks.
func focusBox(lo, hi [3]float64) focus {
	tall := hi[1] - lo[1]
	wide := math.Max(hi[0]-lo[0], hi[2]-lo[2])
	return focus{middle: tall / 2, span: math.Max(math.Max(tall, wide), 0.25) * 1.4}
}

// eye is where the camera stands to see a space from an angle, and what it
// looks at. The character stands at the origin and faces +X; its right is +Z.
func (f focus) eye(angle float64) (from, at [3]float32) {
	// A little above the middle, looking down: a level view hides the tops
	// of things, and the ground the shadow falls on.
	return f.eyeAt(angle, 0.18, 1)
}

// eyeAt is eye with the camera's height and distance chosen: rise is how
// far above the middle it stands, as a share of its distance, and zoom is
// its distance as a share of the one that just shows the whole space.
func (f focus) eyeAt(angle, rise, zoom float64) (from, at [3]float32) {
	return f.eyeFor(camera{angle: angle, rise: rise, zoom: zoom})
}

// eyeFor is eye with the camera given whole: with its distance in blocks
// when it has one.
func (f focus) eyeFor(c camera) (from, at [3]float32) {
	angle, rise := c.angle, c.rise
	back := f.span / 2 / math.Tan(fieldOfView/2*math.Pi/180) * c.zoom
	if c.dist > 0 {
		// back is the distance along level ground. dist is the distance
		// from the eye to what it looks at.
		back = c.dist / math.Sqrt(1+rise*rise)
	}
	a := angle * math.Pi / 180
	at = [3]float32{float32(f.along), float32(f.middle), 0}
	from = [3]float32{float32(f.along + back*math.Cos(a)), float32(f.middle + back*rise), float32(back * math.Sin(a))}
	return from, at
}

// grid is how the cells of a sheet are laid out.
type grid struct {
	cols, rows   int
	cellW, cellH int
}

// layout arranges n cells of a size in rows, as near to a wide page as it
// can, within the longest side a sheet may have.
func layout(n, cellW, cellH int) (grid, error) {
	if n < 1 {
		return grid{}, fmt.Errorf("a sheet needs at least one cell")
	}
	if cellW < minCell || cellW > maxCell || cellH < minCell || cellH > maxCell {
		return grid{}, fmt.Errorf("-cell must be from %dx%d to %dx%d", minCell, minCell, maxCell, maxCell)
	}
	most := maxSheet / cellW
	cols := n
	if cols > 8 {
		cols = int(math.Ceil(math.Sqrt(float64(n) * 2))) // about twice as wide as tall
	}
	cols = min(cols, most, n)
	rows := (n + cols - 1) / cols
	g := grid{cols: cols, rows: rows, cellW: cellW, cellH: cellH}
	if _, h := g.size(); h > maxSheet {
		return grid{}, fmt.Errorf("%d cells of %dx%d do not fit on one sheet; ask for fewer or smaller", n, cellW, cellH)
	}
	return g, nil
}

// size is the width and height of the whole sheet, in points.
func (g grid) size() (w, h int) {
	return g.cols * g.cellW, titleRoom + g.rows*(g.cellH+labelRoom)
}

// place is the top left corner of cell i on the sheet.
func (g grid) place(i int) (x, y int) {
	return (i % g.cols) * g.cellW, titleRoom + (i/g.cols)*(g.cellH+labelRoom)
}

// parseCell reads a cell size such as 360x480.
func parseCell(s string) (w, h int, err error) {
	a, b, ok := strings.Cut(strings.ToLower(s), "x")
	if ok {
		w, err = strconv.Atoi(a)
		if err == nil {
			h, err = strconv.Atoi(b)
		}
	}
	if !ok || err != nil {
		return 0, 0, fmt.Errorf("-cell must be a width and a height in points, such as 360x480")
	}
	return w, h, nil
}

// pick finds the character asked for: by its number, from 1, or by its
// name, in any case.
func pick(asked string, names []string) (int, error) {
	return pickFrom(asked, names, "-model", "character")
}

// What -hold can be besides an item.
const (
	ownItems = -1 // what the character came with
	noItems  = -2 // empty hands
)

// pickItem finds the item asked for, as pick does. For what is held, "own"
// and "none" are answers too.
func pickItem(asked string, names []string, flag string) (int, error) {
	if flag == "-hold" {
		switch asked {
		case "", "own":
			return ownItems, nil
		case "none":
			return noItems, nil
		}
	}
	return pickFrom(asked, names, flag, "item")
}

func pickFrom(asked string, names []string, flag, what string) (int, error) {
	if n, err := strconv.Atoi(asked); err == nil {
		if n < 1 || n > len(names) {
			return 0, fmt.Errorf("%s must be from 1 to %d, or a name", flag, len(names))
		}
		return n - 1, nil
	}
	for i, name := range names {
		if strings.EqualFold(name, asked) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("there is no %s called %q; the %ss are %s", what, asked, what, strings.Join(names, ", "))
}

// cell is what one cell of a sheet shows.
type cell struct {
	alone int // the item shown on its own, or -1 for a character
	// act is the action the character is in the middle of, if any, and hit
	// says its hit lands at this moment.
	act   *pose.Action
	hit   bool
	model int
	pose  pose.Pose
	angle float64
	label string
	// beast is how a creature stands, when the model is one.
	beast *beast
	// mo is the moment of the time line the cell shows, with the hit's
	// look, for a sheet of moments picked with -at; since is how long
	// since the action under way started.
	mo    *moment
	since float64
	// clock is the time into the movement the cell shows, in seconds.
	clock float64
}

// beast is how a creature stands at one moment: how far each bone is
// turned, how high its root is, how far its attack has carried it
// forwards, and how far the attack squashes it.
type beast struct {
	stance              rig.Stance
	lift, shift, squash float64
}

func standing(a *creature.Animator) *beast {
	s, lift := a.Stance(nil)
	return &beast{stance: s, lift: lift, shift: a.Shift(), squash: a.Squash()}
}

// lineRoom is how much wider a line-up is seen when a creature is in it.
const lineRoom = 1.3

// focusKind gives the part of a creature to look at. A creature is looked
// at whole.
func focusKind(part string, k *creature.Kind) (focus, error) {
	if part != "body" {
		return focus{}, fmt.Errorf("a creature is looked at whole: -focus %s is for a character", part)
	}
	return focus{middle: k.Tall * 0.45, span: math.Max(k.Long*1.25, k.Tall*1.6)}, nil
}

// checkCreatureOptions checks the character-only choices for a creature.
// Sheet and window mode share this check so neither silently ignores a
// command-line choice that it cannot draw.
func checkCreatureOptions(k *creature.Kind, part string, held int, effects bool) error {
	if k == nil {
		return nil
	}
	if effects {
		return errors.New("-effects is for a character's movement: a creature's are not shown yet")
	}
	if held != ownItems {
		return fmt.Errorf("a creature holds nothing: leave out -hold")
	}
	_, err := focusKind(part, k)
	return err
}

// request is everything asked for on the command line.
type request struct {
	kind   string // views, motion or lineup
	model  int
	motion string  // the movement, or the pose to hold
	frames int     // moments of a movement to show
	every  float64 // seconds between them
	angle  float64 // the side to see a movement or a line-up from
	item   int     // the item to show on its own, or -1
	// kinds is the kind of each model that is a creature, by the model's
	// place. It may be short: a model past its end is a character.
	kinds []*creature.Kind
	at    []string // the moments of a movement to show, by name or in ms
	fx    preview  // how a hit is shown
	// telegraph shows a creature's attack as the game's ground telegraph,
	// in place of the red mark of its reach.
	telegraph bool
	// cam is -cam's camera: its height and distance for every cell. Nil
	// for the sheet's own.
	cam *camera
	// fit asks for a creature's views to be framed by what it fills
	// (-out-sheet), and sights is then the camera of each cell.
	fit    bool
	sights []sight
}

func (r request) kindOf(model int) *creature.Kind {
	if model < 0 || model >= len(r.kinds) {
		return nil
	}
	return r.kinds[model]
}

// moments checks how many moments of a movement are asked for, and how
// far apart.
func (r request) moments() error {
	if r.frames < 1 || r.frames > maxFrames {
		return fmt.Errorf("-frames must be from 1 to %d", maxFrames)
	}
	if !(r.every >= pose.StrikeFrame && r.every <= 1) {
		return fmt.Errorf("-every must be from %.4f to 1 second", pose.StrikeFrame)
	}
	return nil
}

// viewCells gives a creature that stands one way, from every side.
func (r request) viewCells(b *beast) []cell {
	out := make([]cell, 0, len(rounds))
	for _, v := range rounds {
		out = append(out, cell{alone: -1, model: r.model, beast: b, angle: v.angle, label: v.name})
	}
	return out
}

// beastCells gives the cells of a sheet of one creature.
func (r request) beastCells(k *creature.Kind) ([]cell, string, error) {
	if r.kind == "views" && clipOf(k, r.motion) != nil {
		b := standing(heldMoment(k, r.motion))
		return r.viewCells(b), fmt.Sprintf("%s: %s", k.Name, r.motion), nil
	}
	m, known := creature.Motions[r.motion]
	if !known {
		return nil, "", fmt.Errorf("a creature has no movement called %q; its movements are %s", r.motion, strings.Join(creature.MotionNames(), ", "))
	}
	if m.Attack && k.Attack == nil {
		if isExternal(k) {
			return nil, "", fmt.Errorf("%s has no attack in the game to draw key by key: save its clip with -anim attack and -out-gif", k.Name)
		}
		return nil, "", fmt.Errorf("%s has no attack", k.Name)
	}
	a := creature.Animator{Kind: k}
	if r.kind == "views" {
		a.Strike(m)
		return r.viewCells(standing(&a)), fmt.Sprintf("%s: %s", k.Name, r.motion), nil
	}
	if err := r.moments(); err != nil {
		return nil, "", err
	}
	out := make([]cell, 0, r.frames)
	was := -1.0 // when the moment before was, in an attack
	a.Watch(m, r.frames, r.every, func(i int) {
		c := cell{alone: -1, model: r.model, beast: standing(&a), angle: r.angle, clock: float64(i) * r.every}
		c.label = fmt.Sprintf("%d  %.2f s", i+1, float64(i)*r.every)
		if r.fx.defeat { // -vfx defeat: the time into the defeat, played again and again
			c.since = float64(i) * r.every
			c.label += fmt.Sprintf("  defeat %d ms", int(math.Round(1000*math.Mod(c.since, defeatLoop))))
		}
		if act, _, since := a.Attacking(); act != nil {
			c.act, c.since = act, since
			c.clock = since // attack cells are sampled at non-uniform moments
			c.label = fmt.Sprintf("%d  %.2f s  %s", i+1, since, attackPart(k.Attack, since))
			if c.hit = act.Lands(was, since); c.hit {
				c.label += "  HIT"
			}
			was = since
		}
		out = append(out, c)
	})
	step := fmt.Sprintf("every %.3g s", r.every)
	if m.Attack {
		step = fmt.Sprintf("%s, start to end, %.2f s; the hit lands at %.2f s", k.Attack.Name, k.Attack.RecoverEnd, k.Attack.WindUp)
	}
	return out, fmt.Sprintf("%s: %s, %s", k.Name, r.motion, step), nil
}

// cells works out every cell of the sheet asked for, and its title.
func (r request) cells(names, items []string, body pose.Body) ([]cell, string, error) {
	if r.item >= 0 {
		if r.kind != "views" || r.item >= len(items) {
			return nil, "", fmt.Errorf("-item shows an item on its own from every side: it does not go with -motion or -lineup")
		}
		out := make([]cell, 0, len(rounds))
		for _, v := range rounds {
			out = append(out, cell{alone: r.item, angle: v.angle, label: v.name})
		}
		return out, items[r.item], nil
	}
	if k := r.kindOf(r.model); k != nil && (r.kind == "views" || r.kind == "motion") {
		if r.fx.on {
			return nil, "", errors.New("-effects is for a character's movement: a creature's are not shown yet")
		}
		if len(r.at) > 0 {
			if r.fx.defeat {
				return r.defeatAtCells(k)
			}
			return r.attackAtCells(k)
		}
		return r.beastCells(k)
	}
	if r.fx.on && r.kind != "motion" {
		return nil, "", errors.New("-effects shows a hit: it goes with -motion")
	}
	m, known := pose.Motions[r.motion]
	if !known {
		return nil, "", fmt.Errorf("there is no movement called %q; the movements are %s", r.motion, strings.Join(pose.MotionNames(), ", "))
	}
	held := func() pose.Pose {
		a := pose.Animator{Body: body}
		a.Strike(m)
		return a.Pose()
	}
	switch r.kind {
	case "views":
		p := held()
		out := make([]cell, 0, len(rounds))
		for _, v := range rounds {
			out = append(out, cell{alone: -1, model: r.model, pose: p, angle: v.angle, label: v.name})
		}
		return out, fmt.Sprintf("%s: %s", names[r.model], r.motion), nil
	case "lineup":
		p := held()
		out := make([]cell, 0, len(names))
		for i, name := range names {
			c := cell{alone: -1, model: i, pose: p, angle: r.angle, label: fmt.Sprintf("%d %s", i+1, name)}
			if k := r.kindOf(i); k != nil {
				// A creature is in the line when it has the movement too.
				cm, has := creature.Motions[r.motion]
				if !has || (cm.Attack && k.Attack == nil) {
					continue
				}
				a := creature.Animator{Kind: k}
				a.Strike(cm)
				c.beast = standing(&a)
			}
			out = append(out, c)
		}
		return out, fmt.Sprintf("every character: %s", r.motion), nil
	case "motion":
		if len(r.at) > 0 {
			return r.atCells(m, body, names[r.model])
		}
		if r.fx.on {
			return nil, "", errors.New("-effects in a sheet needs the moments to show: pick them with -at")
		}
		if err := r.moments(); err != nil {
			return nil, "", err
		}
		out := make([]cell, 0, r.frames)
		a := pose.Animator{Body: body}
		was := -1.0 // when the moment before was, in an action
		a.Watch(m, r.frames, r.every, func(i int, p pose.Pose) {
			c := cell{alone: -1, model: r.model, pose: p, angle: r.angle, clock: float64(i) * r.every}
			c.label = fmt.Sprintf("%d  %.2f s", i+1, float64(i)*r.every)
			if r.fx.defeat { // -vfx defeat: the time into the defeat, played again and again
				c.since = float64(i) * r.every
				c.label += fmt.Sprintf("  defeat %d ms", int(math.Round(1000*math.Mod(c.since, defeatLoop))))
			}
			if m.Through {
				c.label = fmt.Sprintf("%d  %d%%", i+1, int(math.Round(100*float64(i)/float64(max(r.frames-1, 1)))))
			}
			if act, phase, _, since := a.Acting(); act != nil {
				c.act = act
				c.label = fmt.Sprintf("%d  %.2f s  %s", i+1, since, phase)
				// The hit lands in the first moment at or after its time:
				// each hit of the combo's clips (#243).
				if c.hit = act.Lands(was, since) || laterLands(act, was, since); c.hit {
					c.label += "  HIT"
					if a.Tucked() { // a dodge roll cancelled it before its hit (#202)
						c.hit, c.label = false, c.label[:len(c.label)-len("  HIT")]+"  CANCELLED"
					}
				}
				was = since
			}
			out = append(out, c)
		})
		step := fmt.Sprintf("every %.3g s", r.every)
		if m.Through {
			step = "start to end"
		}
		if m.Act != nil {
			step = fmt.Sprintf("start to end, %.2f s; the hit lands at %.2f s", m.Act.Length(), m.Act.HitTime())
			if later := laterHits(m.Act); len(later) > 0 {
				hits := []string{fmt.Sprintf("%.2f", m.Act.HitTime())}
				for _, h := range later {
					hits = append(hits, fmt.Sprintf("%.2f", h))
				}
				step = fmt.Sprintf("start to end, %.2f s; the hits land at %s s", m.Act.Length(), strings.Join(hits, ", "))
			}
			if !m.Act.ShowsHit() {
				step = fmt.Sprintf("start to end, %.2f s", m.Act.Length())
			}
		}
		return out, fmt.Sprintf("%s: %s, %s", names[r.model], r.motion, step), nil
	}
	return nil, "", fmt.Errorf("unknown kind of sheet %q", r.kind)
}

// atCells works out the cells of a sheet of a movement's moments picked by
// name or time, from the time line the window uses.
func (r request) atCells(m pose.Motion, body pose.Body, name string) ([]cell, string, error) {
	c := newClipWith(m, body, r.fx)
	out := make([]cell, 0, len(r.at))
	for i, asked := range r.at {
		t, said, err := c.timeNamed(asked)
		if err != nil {
			return nil, "", err
		}
		mo := c.at(t).clone()
		cl := cell{alone: -1, model: r.model, pose: mo.anim.Pose(), angle: r.angle, mo: &mo, clock: t}
		cl.label, cl.hit = c.momentLabel(i, t, said)
		if act, _, _, since := mo.anim.Acting(); act != nil {
			cl.act, cl.since = act, since
		}
		out = append(out, cl)
	}
	title := fmt.Sprintf("%s: %s at %s", name, r.motion, strings.Join(r.at, ", "))
	if r.fx.on {
		title += ", " + r.fx.describe()
	}
	return out, title, nil
}

// momentLabel is how a sheet labels the i'th moment, at t, that -at named
// said: its number, its time, its name, its phase and HIT on the hit.
func (c *clip) momentLabel(i int, t float64, said string) (label string, hit bool) {
	label = fmt.Sprintf("%d  %d ms", i+1, int(math.Round(t*1000)))
	if said != "" {
		label += "  " + said
	}
	phase, hit := c.phaseAt(t)
	if phase != "" && phase != said {
		label += ", " + phase
	}
	if hit {
		label += "  HIT"
	}
	return label, hit
}
