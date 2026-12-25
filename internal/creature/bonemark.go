package creature

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// BoneMark is an effect or a cue that starts at a bone at a moment of a
// clip (docs/animation.md, "Effects and cues at a bone"). It is only
// shown: no hit, no hurt and no telegraph comes from it, and the server
// does nothing with it.
type BoneMark struct {
	At float64 // seconds from the clip's start, in the clip's own time
	// VFX is an effect's name, or Cue is one of CueNames: one of the two.
	// That an effect has the name is checked with the effect files, which
	// this package does not read (playground -validate).
	VFX, Cue string
	Bone     string // the name of one of the kind's bones
}

// CueNames are the cues a clip may name: each says "watch this part" a
// moment before the creature uses it.
var CueNames = []string{
	"glint", // a small pale star
	"flare", // a warm glow with a few sparks: stronger
}

// Name is the mark's effect or cue, and which of the two it is.
func (m BoneMark) Name() (field, name string) {
	if m.Cue != "" {
		return "cue", m.Cue
	}
	return "vfx", m.VFX
}

// readEvents reads a clip's "events": its sounds, and its effects and cues
// at the kind's bones.
func (k *Kind) readEvents(c *Clip, fs []pose.SoundMarkFile) error {
	if err := pose.CheckEventTimes(fs, c.Length(), c.Loop); err != nil {
		return err
	}
	for i, f := range fs {
		bad := func(format string, a ...any) error {
			return fmt.Errorf("event %d: %s", i+1, fmt.Sprintf(format, a...))
		}
		var has []string
		for _, v := range [][2]string{{"sound", f.Sound}, {"vfx", f.VFX}, {"cue", f.Cue}} {
			if v[1] != "" {
				has = append(has, v[0])
			}
		}
		switch {
		case len(has) == 0:
			return bad(`no "sound", "vfx" or "cue": an event has one of them`)
		case len(has) > 1:
			return bad("it has %s: an event has one of them, so write an event for each", strings.Join(has, " and "))
		case f.Sound != "" && f.Bone != "":
			return bad("a sound has no bone: %q is for a vfx or a cue", f.Bone)
		case f.Sound != "":
			marks, err := pose.ReadSoundMarks(fs[i:i+1], c.Length(), c.Loop)
			if err != nil {
				return bad("%s", strings.TrimPrefix(err.Error(), "event 1: "))
			}
			c.Sounds = append(c.Sounds, marks...)
			continue
		case f.Bone == "":
			return bad(`no "bone": the %s starts at one of %s`, has[0], k.boneNames())
		}
		if _, ok := k.Rig.Find(f.Bone); !ok {
			return bad("there is no bone %q: the bones are %s", f.Bone, k.boneNames())
		}
		if f.Cue != "" && !slices.Contains(CueNames, f.Cue) {
			return bad("there is no cue %q: the cues are %s", f.Cue, strings.Join(CueNames, ", "))
		}
		c.Marks = append(c.Marks, BoneMark{At: f.MS / 1000, VFX: f.VFX, Cue: f.Cue, Bone: f.Bone})
	}
	return nil
}

// boneNames lists the kind's bones, for messages.
func (k *Kind) boneNames() string {
	names := make([]string, len(k.Rig.Bones))
	for i, b := range k.Rig.Bones {
		names[i] = b.Name
	}
	return strings.Join(names, ", ")
}

// writeEvents writes the clip's "events" field in time order, a sound
// before an effect of the same moment, or "" for none.
func (c *Clip) writeEvents() string {
	if len(c.Marks) == 0 {
		return pose.WriteSoundMarks(c.Sounds)
	}
	type event struct {
		at   float64
		line string
	}
	var all []event
	for _, s := range c.Sounds {
		all = append(all, event{s.At, pose.EventLine(s.At, "sound", s.Sound)})
	}
	for _, m := range c.Marks {
		field, name := m.Name()
		all = append(all, event{m.At, pose.EventLine(m.At, field, name, "bone", m.Bone)})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].at < all[j].at })
	lines := make([]string, len(all))
	for i, e := range all {
		lines[i] = e.line
	}
	return pose.EventLines(lines)
}
