package figure

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The bodies of the skills of the Herb Satchel, the Frost Staff, the Great
// Axe and the War Drum (#469). Their clips wait in later/ beside the
// stances. The sheets are drawn by the processor, with no window:
//
//	OUTFIT_SKILL_SHEETS=/tmp/sheets go test -run TestDrawOutfitSkillSheets ./cmd/internal/figure

// outfitSkill is a clip of an outfit's, and how it is looked at.
type outfitSkill struct {
	clip string
	// at is the moment its shape is taken at, in milliseconds: its hit,
	// but for a skill whose board shows its shape at another moment.
	at   float64
	prop PropKind
	// from and to are when the prop is in hand.
	from, to float64
	// both says two fists are on the weapon at the shape.
	both bool
	// loop is the part that repeats while the skill is held.
	loop [2]float64
}

func outfitSkills() map[string][]outfitSkill {
	return map[string][]outfitSkill{
		"herb-satchel": {
			{clip: "seed-toss", at: 300},
			{clip: "tea-time", at: 500, prop: TeapotProp, from: 330, to: 560},
			{clip: "quick-sip", at: 350, prop: TeacupProp, from: 0, to: 850},
			{clip: "stinky-cloud", at: 250, prop: StinkJarProp, from: 130, to: 400},
			{clip: "vine-hug", at: 450},
			{clip: "big-bloom", at: 850},
			{clip: "whole-garden", at: 1150},
		},
		"frost-staff": {
			{clip: "ice-shard", at: 280, both: true},
			{clip: "frost-path", at: 400, both: true},
			{clip: "cold-snap", at: 260, both: true},
			{clip: "shush", at: 450},
			{clip: "snow-globe", at: 500},
			{clip: "overdue", at: 500, both: true},
			{clip: "final-notice", at: 850, both: true},
		},
		"great-axe": {
			{clip: "sweep", at: 330, both: true},
			{clip: "sweep-back", at: 330, both: true},
			{clip: "big-chop", at: 420, both: true},
			{clip: "second-helping", at: 360, both: true},
			{clip: "hook-and-haul", at: 620, both: true},
			{clip: "round-and-round", at: 811, both: true, loop: [2]float64{561, 1061}},
			{clip: "ground-breaker", at: 560, both: true},
			{clip: "biggest-spoon", at: 500, both: true},
		},
		"war-drum": {
			{clip: "boom", at: 330},
			{clip: "march", at: 450},
			{clip: "back-off", at: 340},
			{clip: "drum-roll", at: 375, prop: BeaterProp, from: 100, to: 1400, loop: [2]float64{250, 750}},
			{clip: "stomp", at: 400},
			{clip: "grand-parade", at: 700},
			{clip: "whole-parade", at: 1000},
		},
	}
}

func outfitCalled(rest string) *Outfit {
	for _, row := range outfitsInEveryLook() {
		if row[0].Rest == rest {
			return row[0]
		}
	}
	return nil
}

// lowestSole gives how high the lowest part of both soles is over the
// ground, in blocks; below 0 it is in the ground.
func lowestSole(p *pose.Pose) float64 {
	low := math.Inf(1)
	at := p.Body.Rig().Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil)
	for _, foot := range [2][2]int{{pose.BoneFootR, pose.BoneToeR}, {pose.BoneFootL, pose.BoneToeL}} {
		low = min(low,
			at[foot[0]].Apply([3]float64{-0.1, -p.Body.Foot, 0})[1],
			at[foot[0]].Apply([3]float64{0, -p.Body.Foot, 0})[1],
			at[foot[1]].Apply([3]float64{0.25, 0, 0})[1])
	}
	return low
}

// skillBody gives a skill's pose at a moment, over its weapon's stance, in
// third person, as the game does for a skill that moves its own feet: none
// is planted, and a sole that would go into the ground is lifted out.
func skillBody(t testing.TB, rest, clip string, body pose.Body, ms float64) pose.Pose {
	t.Helper()
	act, _ := outfitClip(t, rest+"-"+clip)
	under, _, _ := outfitPose(t, rest+"-ready", body, 0)
	p := act.Laid(ms/1000, under)
	if low := lowestSole(&p); low < 0 {
		p.Hips -= low
	}
	return p
}

// skillEyes gives a skill's pose at a moment as first person shows it.
func skillEyes(t testing.TB, rest, clip string, body pose.Body, ms float64) (pose.Pose, pose.Offsets) {
	t.Helper()
	act, _ := outfitClip(t, rest+"-"+clip)
	stance, _ := outfitClip(t, rest+"-ready")
	for _, c := range []*pose.Action{act, stance} {
		pose.Moves[c.Name] = c
		defer delete(pose.Moves, c.Name)
	}
	a := pose.Animator{Body: body}
	in := pose.Input{Ground: true, Ready: true}
	a.Settle(pose.Motion{Lead: in, Then: in, Still: 30, Stance: stance})
	a.Start(act)
	for i := 0.0; i < ms; i++ {
		a.Advance(in, 0.001)
	}
	return a.FirstPerson()
}

// props are the things held for one skill, made once.
var props = map[PropKind]*Prop{}

func (s *outfitSkill) propAt(ms float64) *Prop {
	if s.prop == NoProp || ms < s.from || ms > s.to {
		return nil
	}
	if props[s.prop] == nil {
		props[s.prop] = NewProp(s.prop, false)
	}
	return props[s.prop]
}

// skill paints a keeper with an outfit on in the middle of a skill.
func (p *painter) skill(f *Figure, o *Outfit, prop *Prop) {
	placed := f.place()
	for bone, g := range f.Model.sculpt.parts() {
		p.part(g, placed[bone], true)
	}
	if !prop.HidesWeapon() {
		p.part(o.main.grid(), placed[MainHand.bone()].Then(f.main().at), true)
	}
	for _, w := range o.Worn {
		at := f.wornAt(w, placed)
		if !w.Hangs {
			at = placed[w.bone].Then(w.atIn(&f.Pose))
		}
		p.part(w.of.grid(), at, true)
	}
	if prop != nil {
		p.part(prop.of.grid(), prop.at(placed), true)
	}
}

// skillEyes paints what the keeper's own eyes see in the middle of a skill.
func (p *painter) skillEyes(f *FirstPerson, o *Outfit, prop *Prop) {
	placed := f.place()
	for bone, g := range f.Model.sculpt.parts() {
		if f.Drawn(bone) {
			p.part(g, placed[bone], false)
		}
	}
	if !prop.HidesWeapon() {
		p.part(o.main.grid(), placed[MainHand.bone()].Then(f.main().at), false)
	}
	for _, w := range o.Worn {
		if w.View != nil {
			p.part(w.of.grid(), f.Camera().Then(*w.View), false)
		}
	}
	if prop != nil {
		p.part(prop.of.grid(), prop.at(placed), false)
	}
}

// shape is a skill's black shape at its moment, seen from round it.
func (s *outfitSkill) shape(t testing.TB, o *Outfit, m *Model, w, h int, yaw, pitch float64) *painter {
	p := newPainter(w, h, [3]float64{0.1, 2.2, 0}, yaw, pitch, 60, 6.8)
	p.black = true
	p.skill(&Figure{Model: m, Pose: skillBody(t, o.Rest, s.clip, m.Body, s.at), Main: o.Main}, o, s.propAt(s.at))
	return p
}

func TestDrawOutfitSkillSheets(t *testing.T) {
	dir := os.Getenv("OUTFIT_SKILL_SHEETS")
	if dir == "" {
		t.Skip("OUTFIT_SKILL_SHEETS is not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const w, h, fine, films = 260, 260, 2, 10
	models := Shapes()
	m := &models[0]
	for rest, skills := range outfitSkills() {
		o := outfitCalled(rest)
		shapes := image.NewNRGBA(image.Rect(0, 0, len(skills)*w, 5*h))
		film := image.NewNRGBA(image.Rect(0, 0, films*w, 2*len(skills)*h))
		put := func(on *image.NRGBA, col, row int, p *painter) {
			small := image.NewNRGBA(image.Rect(0, 0, w-2, h-2))
			for y := range h - 2 {
				for x := range w - 2 {
					var r, g, b int
					for i := range fine * fine {
						c := p.img.NRGBAAt(x*fine+i%fine, y*fine+i/fine)
						r, g, b = r+int(c.R), g+int(c.G), b+int(c.B)
					}
					small.SetNRGBA(x, y, color.NRGBA{uint8(r / (fine * fine)), uint8(g / (fine * fine)), uint8(b / (fine * fine)), 255})
				}
			}
			at := image.Pt(col*w, row*h)
			draw.Draw(on, image.Rectangle{Min: at, Max: at.Add(image.Pt(w-2, h-2))}, small, image.Point{}, draw.Src)
		}
		colour := func(s *outfitSkill, ms, yaw float64) *painter {
			p := newPainter(w*fine, h*fine, [3]float64{0.1, 1.9, 0}, yaw, 9, 8.6, 40)
			p.floor()
			p.skill(&Figure{Model: m, Pose: skillBody(t, rest, s.clip, m.Body, ms), Main: o.Main}, o, s.propAt(ms))
			return p
		}
		eyes := func(s *outfitSkill, ms float64) *painter {
			first, off := skillEyes(t, rest, s.clip, m.Body, ms)
			f := &FirstPerson{Model: m, Pose: first, Main: o.Main, View: viewmodel.Tuned().Moved(off)}
			p := &painter{cam: f.Camera(), zoom: float64(w*fine) * 9 / 16 / 2 / math.Tan(35*math.Pi/180)}
			p.clear(w*fine, h*fine)
			p.skillEyes(f, o, s.propAt(ms))
			bar := h * fine * 7 / 32
			draw.Draw(p.img, image.Rect(0, 0, w*fine, bar), image.Black, image.Point{}, draw.Src)
			draw.Draw(p.img, image.Rect(0, h*fine-bar, w*fine, h*fine), image.Black, image.Point{}, draw.Src)
			return p
		}
		for i := range skills {
			s := &skills[i]
			put(shapes, i, 0, s.shape(t, o, m, w*fine, h*fine, 90, 0))
			put(shapes, i, 1, s.shape(t, o, m, w*fine, h*fine, 55, 8))
			put(shapes, i, 2, s.shape(t, o, m, w*fine, h*fine, 180, 12))
			put(shapes, i, 3, colour(s, s.at, 50))
			put(shapes, i, 4, eyes(s, s.at))
			act, _ := outfitClip(t, rest+"-"+s.clip)
			for k := range films {
				ms := math.Round(act.Length() * 1000 * (float64(k) + 0.5) / films)
				put(film, k, 2*i, colour(s, ms, 70))
				put(film, k, 2*i+1, eyes(s, ms))
			}
		}
		for name, img := range map[string]image.Image{rest + "-shapes.png": shapes, rest + "-film.png": film} {
			var b bytes.Buffer
			if err := png.Encode(&b, img); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), b.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Every clip reads, is written as the editor writes it, starts and ends as
// the body was, and has a key at its hit in both views, with one before to
// draw back and one after to follow through (docs/animation.md).
func TestTheOutfitsSkillClips(t *testing.T) {
	for rest, skills := range outfitSkills() {
		for _, s := range skills {
			act, b := outfitClip(t, rest+"-"+s.clip)
			if !bytes.Equal(pose.WriteClip(act), b) {
				t.Errorf("%s is not written as WriteClip writes it", act.Name)
			}
			if !act.Full || act.Loop || act.NoHit {
				t.Errorf("%s: a skill's clip is a full one that hits once", act.Name)
			}
			for view, keys := range map[string][]pose.Key{"third": act.Keys, "first": act.FP} {
				hit := -1
				for i := range keys {
					if math.Abs(keys[i].At-act.HitTime()) < 1e-6 {
						hit = i
					}
				}
				if hit < 2 || hit > len(keys)-3 {
					t.Errorf("%s, %s person: key %d of %d is at the hit; it needs one to draw back and one to follow through", act.Name, view, hit, len(keys))
				}
				for _, i := range []int{0, len(keys) - 1} {
					for j := range pose.Joints {
						if _, ok := keys[i].Value(j); ok {
							t.Errorf("%s, %s person: key %d sets %s; the ends leave the body as it was", act.Name, view, i, pose.Joints[j].Name)
						}
					}
				}
			}
			if s.loop[1] > 0 && (!pose.KeyedAt(act, s.loop[0]/1000) || !pose.KeyedAt(act, s.loop[1]/1000)) {
				t.Errorf("%s: no key at an end of the part that repeats", act.Name)
			}
		}
	}
}

// A skill's feet are on the ground but for its leap, no foot, drum or bag
// goes into it, and both fists stay on a weapon that takes two.
func TestTheOutfitsSkillsStandAndHold(t *testing.T) {
	leaps := map[string][2]float64{ // when both feet are off the ground
		"whole-garden": {800, 1320}, "final-notice": {650, 1060}, "ground-breaker": {230, 800},
	}
	m := &Shapes()[0]
	for rest, skills := range outfitSkills() {
		o := outfitCalled(rest)
		for _, s := range skills {
			act, _ := outfitClip(t, rest+"-"+s.clip)
			under, _, _ := outfitPose(t, rest+"-ready", m.Body, 0)
			var deep, high, worn float64
			for ms := 0.0; ms < act.Length()*1000; ms += 10 {
				p := act.Laid(ms/1000, under)
				low := lowestSole(&p)
				deep = min(deep, low)
				if l := leaps[s.clip]; ms <= l[0] || ms >= l[1] {
					high = max(high, low)
				}
				if low < 0 {
					p.Hips -= low
				}
				f := &Figure{Model: m, Pose: p, Main: o.Main}
				placed := f.place()
				for _, w := range o.Worn {
					at := f.wornAt(w, placed)
					if !w.Hangs {
						at = placed[w.bone].Then(w.atIn(&p))
					}
					for c := range 8 {
						q := at.Apply([3]float64{[2]float64{w.Lo[0], w.Hi[0]}[c&1], [2]float64{w.Lo[1], w.Hi[1]}[c>>1&1], [2]float64{w.Lo[2], w.Hi[2]}[c>>2]})
						worn = min(worn, q[1])
					}
				}
			}
			t.Logf("%s: soles %.2f in, %.2f over; worn %.2f", act.Name, deep, high, worn)
			if deep < -0.15 || high > 0.1 {
				t.Errorf("%s: a sole goes %.2f into the ground, or both %.2f over it", act.Name, -deep, high)
			}
			if worn < -0.12 {
				t.Errorf("%s: a worn thing goes %.2f into the ground", act.Name, -worn)
			}
			f := &Figure{Model: m, Pose: skillBody(t, rest, s.clip, m.Body, s.at), Main: o.Main}
			low, tip, _ := f.BladeLine()
			off := fromLine(f.Fist(OffHand), low, tip)
			if s.both && off > 0.25 {
				t.Errorf("%s: the left fist is %.2f blocks from the weapon", act.Name, off)
			}
		}
	}
}

// The part of a held skill that repeats ends in the pose it began in, in
// both views, whichever way round the body has turned.
func TestTheHeldSkillsRepeat(t *testing.T) {
	m := &Shapes()[0]
	for rest, skills := range outfitSkills() {
		o := outfitCalled(rest)
		for _, s := range skills {
			if s.loop[1] == 0 {
				continue
			}
			var hands [2][3][3]float64
			for i, ms := range s.loop {
				f := &Figure{Model: m, Pose: skillBody(t, rest, s.clip, m.Body, ms), Main: o.Main}
				_, tip, _ := f.BladeLine()
				first, off := skillEyes(t, rest, s.clip, m.Body, ms)
				e := &FirstPerson{Model: m, Pose: first, Main: o.Main, View: viewmodel.Tuned().Moved(off)}
				hands[i] = [3][3]float64{tip, f.Fist(OffHand), e.place()[pose.BoneGripR].Origin()}
			}
			for k := range hands[0] {
				for c := range 3 {
					if math.Abs(hands[0][k][c]-hands[1][k][c]) > 0.02 {
						t.Errorf("%s: %v at the start of the part that repeats, %v at its end", s.clip, hands[0][k], hands[1][k])
						break
					}
				}
			}
		}
	}
}

// First person shows the hand that does the skill at the moment it hits.
func TestTheSkillsShowInFirstPerson(t *testing.T) {
	m := &Shapes()[0]
	for rest, skills := range outfitSkills() {
		o := outfitCalled(rest)
		for _, s := range skills {
			act, _ := outfitClip(t, rest+"-"+s.clip)
			first, off := skillEyes(t, rest, s.clip, m.Body, act.HitTime()*1000)
			f := &FirstPerson{Model: m, Pose: first, Main: o.Main, View: viewmodel.Tuned().Moved(off)}
			at := f.place()[pose.BoneGripR].Origin()
			up, right := at[1]/at[0]/math.Tan(35*math.Pi/180), at[2]/at[0]/math.Tan(35*math.Pi/180)*9/16
			if at[0] < 0.4 || math.Abs(up) > 1 || math.Abs(right) > 1 {
				t.Errorf("%s: at the hit the fist is %.2f ahead, %.2f up and %.2f across the picture", act.Name, at[0], up, right)
			}
		}
	}
}

// Each skill has a shape of its own: from the side no two of a weapon's
// share much of their black, and from behind, as the game's camera sees
// them, none is another's. The two Sweeps are one skill.
func TestTheOutfitsSkillsHaveShapesOfTheirOwn(t *testing.T) {
	m := &Shapes()[0]
	for _, c := range []struct {
		name       string
		yaw, pitch float64
		most       float64
	}{{"the side", 90, 0, 0.62}, {"behind", 180, 12, 0.8}} {
		for rest, skills := range outfitSkills() {
			o := outfitCalled(rest)
			shapes := make([]*painter, len(skills))
			for i := range skills {
				shapes[i] = skills[i].shape(t, o, m, 200, 200, c.yaw, c.pitch)
				for j := range i {
					both, either := 0, 0
					for k, d := range shapes[i].depth {
						a, b := !math.IsInf(d, 1), !math.IsInf(shapes[j].depth[k], 1)
						if a && b {
							both++
						}
						if a || b {
							either++
						}
					}
					got := float64(both) / float64(either)
					t.Logf("%s from %s: %s and %s share %.2f", rest, c.name, skills[j].clip, skills[i].clip, got)
					if got > c.most && !(skills[j].clip == "sweep" && skills[i].clip == "sweep-back") {
						t.Errorf("%s from %s: %s and %s share %.2f of their shapes, more than %.2f", rest, c.name, skills[j].clip, skills[i].clip, got, c.most)
					}
				}
			}
		}
	}
}
