package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// What a crowd of creatures costs (#627): -bench-herd stands 100 of them and
// a boss before a still camera, all moving. See "Measuring a creature's
// bones" in docs/models.md.
var benchHerdFlag = flag.String("bench-herd", "", "with -bench or -screenshot, and no -join: 100 creatures and a boss before a still camera, each playing its attack (#627). "+
	"Creatures with commas between them, the last the boss: a built-in one by its folder's name, or a folder such as cmd/emberkeep/testdata/herd/mob_20")

// herdMobs is how many creatures there are besides the boss, and herdAcross
// how many stand in a row, herdGap blocks apart.
const (
	herdMobs   = 100
	herdAcross = 10
	herdGap    = 1.8
)

// benchHerd is the herd -bench-herd asks for.
type benchHerd struct {
	names  []string
	kinds  []*creature.Kind
	models []figure.Model
	them   []herdOne
	sent   int // bytes of the models on the graphics card
	draws  int // figure.MeshDraws when the measuring began
}

type herdOne struct {
	anim   creature.Animator
	at     float64 // seconds into its clip
	stance rig.Stance
	body   figure.Figure
}

var herdAsked benchHerd

func (h *benchHerd) on() bool { return len(h.names) > 0 }

// parse checks the flag.
func (h *benchHerd) parse(list string, pictured bool, join string) error {
	*h = benchHerd{}
	if list == "" {
		return nil
	}
	names := strings.Split(list, ",")
	switch {
	case !pictured:
		return errors.New("-bench-herd needs -bench or -screenshot")
	case join != "":
		return errors.New("-bench-herd is for a game of your own: not with -join")
	case len(names) < 2 || slices.Contains(names, ""):
		return fmt.Errorf("-bench-herd %q: it is two creatures or more with commas between them, the last the boss", list)
	}
	h.names = names
	for _, n := range names {
		k, err := herdKind(n)
		if err != nil {
			return fmt.Errorf("-bench-herd: %w", err)
		}
		h.kinds = append(h.kinds, k)
	}
	return nil
}

// herdKind finds a built-in creature by its folder's name, or reads one from
// a folder laid out as the playground's -creature-dir is. What a creature
// from a folder does is its first clip by name.
func herdKind(name string) (*creature.Kind, error) {
	k := creature.Named(name)
	if k == nil {
		clips := filepath.Join(name, "animation")
		read, err := creature.ReadKind(os.DirFS(name), filepath.ToSlash(name), os.DirFS(clips), filepath.ToSlash(clips))
		if err != nil {
			return nil, err
		}
		first := ""
		for n := range read.Clips {
			if first == "" || n < first {
				first = n
			}
		}
		if first == "" {
			return nil, fmt.Errorf("%s has no clip in %s", name, clips)
		}
		k = read
		k.AttackClip = k.Clips[first]
		k.Attack = &creature.Attack{RecoverEnd: k.AttackClip.Length()}
	}
	if k.Attack == nil || k.AttackClip == nil {
		return nil, fmt.Errorf("%s has no attack to play", name)
	}
	return k, nil
}

// load puts the herd's models on the graphics card, its own copies of the
// built-in ones too, so that their size is known.
func (h *benchHerd) load() error {
	_, _, before := gpumesh.Count()
	for _, k := range h.kinds {
		m, err := figure.LoadCreature(k)
		if err != nil {
			return fmt.Errorf("-bench-herd: %w", err)
		}
		h.models = append(h.models, m)
	}
	_, _, after := gpumesh.Count()
	h.sent = after - before
	return nil
}

func (h *benchHerd) unload() { figure.Unload(h.models) }

// stand makes the herd: the mobs in rows, of each kind in turn, and the boss
// behind them. Each is at its own moment of its clip.
func (h *benchHerd) stand(place func(ahead, right float64) (x, y, z float64), yaw float64) {
	boss := len(h.kinds) - 1
	for i := range herdMobs + 1 {
		which, row := i%boss, i/herdAcross
		ahead, right := 7+herdGap*float64(row), herdGap*(float64(i%herdAcross)-(herdAcross-1)/2.0)
		if i == herdMobs {
			which, right = boss, 0
			ahead += 5
		}
		k := h.kinds[which]
		x, y, z := place(ahead, right)
		h.them = append(h.them, herdOne{
			anim: creature.Animator{Kind: k},
			at:   math.Mod(float64(i)*0.37, k.Attack.RecoverEnd),
			body: figure.Figure{Model: &h.models[which], X: float32(x), Y: float32(y), Z: float32(z), Yaw: float32(yaw), Sun: 1},
		})
	}
}

// move takes one on by dt seconds, as game.herd does a creature the server
// tells of. It stays in its place, with none of an attack's leap: the bones
// cost the same, and the view does not change.
func (o *herdOne) move(dt float64) {
	o.at = math.Mod(o.at+dt, o.anim.Kind.Attack.RecoverEnd)
	o.anim.Advance(creature.Input{}, dt)
	o.anim.AttackAt(o.at, 0)
	o.stance, o.body.Lift = o.anim.Stance(o.stance)
	o.body.Stance, o.body.Squash = o.stance, float32(o.anim.Squash())
}

// update gives the herd's bodies for this frame, once the land is drawn.
func (h *benchHerd) update(g *game, ready bool, dt float64) (out []*figure.Figure) {
	if !h.on() || !ready || g.busy() {
		return nil
	}
	if h.them == nil {
		fx, _, fz := g.cam.Forward()
		long := math.Max(1e-6, math.Hypot(float64(fx), float64(fz)))
		ax, az := float64(fx)/long, float64(fz)/long
		h.stand(func(ahead, right float64) (x, y, z float64) {
			x, z = g.player.Pos[0]+ax*ahead-az*right, g.player.Pos[2]+az*ahead+ax*right
			return x, floorUnder(g.valley, x, g.player.Pos[1]+3, z), z
		}, math.Atan2(-az, -ax))
	}
	for i := range h.them {
		h.them[i].move(math.Max(0, dt))
		out = append(out, &h.them[i].body)
	}
	return out
}

// begin starts the count of what is drawn, with the first frame measured.
func (h *benchHerd) begin() { h.draws = figure.MeshDraws() }

// herdPasses is how often the herd is posed again to time it.
const herdPasses = 500

// posing times the herd's posing by itself: every clip read and every bone
// placed, with nothing drawn. It gives the median pass, in milliseconds.
func (h *benchHerd) posing() float64 {
	took := make([]float32, 0, herdPasses)
	for range herdPasses {
		from := time.Now()
		for i := range h.them {
			h.them[i].move(1.0 / 60)
			h.them[i].body.Where("root") // places every bone, as Draw does
		}
		took = append(took, float32(time.Since(from).Seconds()))
	}
	return measure(took).median
}

// report is what -bench prints of the herd.
func (h *benchHerd) report(frames int) string {
	if !h.on() {
		return ""
	}
	var b strings.Builder
	drawn := figure.MeshDraws() - h.draws
	for i, k := range h.kinds {
		fmt.Fprintf(&b, "herd %s: %d bones, %d joints\n", h.names[i], len(k.Rig.Bones), len(k.Joints))
	}
	fmt.Fprintf(&b, "herd of %d and a boss: %.0f parts drawn a frame, each a draw call (the player's own with them)\n", herdMobs, float64(drawn)/float64(max(1, frames)))
	bones := 0
	for i := range h.them {
		bones += len(h.them[i].anim.Kind.Rig.Bones)
	}
	ms := h.posing()
	fmt.Fprintf(&b, "herd posed in %.3f ms, the median of %d passes: %d bones, %.2f us a creature\n", ms, herdPasses, bones, ms*1000/float64(max(1, len(h.them))))
	fmt.Fprintf(&b, "herd models %.2f MB on the graphics card\n", float64(h.sent)/(1<<20))
	return b.String()
}
