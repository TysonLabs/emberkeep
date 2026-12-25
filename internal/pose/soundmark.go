package pose

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/soundname"
)

// maxSoundMarks is the most sound marks of one clip.
const maxSoundMarks = 32

// SoundMark is a sound event that starts at a moment of a clip, a person's
// or a creature's (docs/audio.md, "Sounds in a clip").
type SoundMark struct {
	At    float64 // seconds from the clip's start, in the clip's own time
	Sound string  // a sound event's name, as weapons.sword_swing
}

// SoundMarkFile is one of a clip file's "events": a sound, or in a
// creature's clip an effect or a cue at a bone (creature.BoneMark). A
// person's clip has only sounds.
type SoundMarkFile struct {
	MS    float64 `json:"ms"`
	Sound string  `json:"sound,omitempty"`
	VFX   string  `json:"vfx,omitempty"`
	Cue   string  `json:"cue,omitempty"`
	Bone  string  `json:"bone,omitempty"`
	Where string  `json:"at,omitempty"` // "ground", in place of a bone
}

// ReadSoundMarks checks a clip's "events": times in order, inside the
// clip's length in seconds, and names well written. A loop's end is its
// start, so a loop has no mark there. That each name is a sound event is
// checked with the sound tables (internal/audio), which this package does
// not read.
func ReadSoundMarks(fs []SoundMarkFile, length float64, loop bool) ([]SoundMark, error) {
	if err := CheckEventTimes(fs, length, loop); err != nil {
		return nil, err
	}
	var out []SoundMark
	for i, f := range fs {
		if f.VFX != "" || f.Cue != "" || f.Bone != "" || f.Where != "" {
			return nil, fmt.Errorf("event %d: a person's clip has only sounds: vfx, cue, bone and at are for a creature's clip", i+1)
		}
		if f.Sound == "" {
			return nil, fmt.Errorf("event %d: no \"sound\"", i+1)
		}
		if err := soundname.Check(f.Sound); err != nil {
			return nil, fmt.Errorf("event %d: %w", i+1, err)
		}
		out = append(out, SoundMark{At: f.MS / 1000, Sound: f.Sound})
	}
	return out, nil
}

// CheckEventTimes checks how many events a clip has and when they are:
// in order, and inside the clip's length in seconds.
func CheckEventTimes(fs []SoundMarkFile, length float64, loop bool) error {
	if fs != nil && len(fs) == 0 {
		return errors.New("events is empty: leave it out")
	}
	if len(fs) > maxSoundMarks {
		return fmt.Errorf("%d events; the most is %d", len(fs), maxSoundMarks)
	}
	for i, f := range fs {
		at := f.MS / 1000
		switch {
		case !(f.MS >= 0) || math.IsInf(f.MS, 0):
			return fmt.Errorf("event %d: ms %v is not a time", i+1, f.MS)
		case at > length+1e-9 || loop && at >= length-1e-9:
			return fmt.Errorf("event %d: at %v ms, but the clip ends at %v ms", i+1, f.MS, length*1000)
		case i > 0 && f.MS < fs[i-1].MS:
			return fmt.Errorf("event %d: at %v ms, before the event before it", i+1, f.MS)
		}
	}
	return nil
}

// WriteSoundMarks writes a clip's "events" field, a line for each mark, or
// "" for none, so a clip with no marks is written as before.
func WriteSoundMarks(marks []SoundMark) string {
	if len(marks) == 0 {
		return ""
	}
	marks = append([]SoundMark(nil), marks...)
	sort.SliceStable(marks, func(i, j int) bool { return marks[i].At < marks[j].At })
	var lines []string
	for _, m := range marks {
		lines = append(lines, EventLine(m.At, "sound", m.Sound))
	}
	return EventLines(lines)
}

// EventLine writes one event of a clip's "events": when it is, then each
// field's name and its value.
func EventLine(at float64, fields ...string) string {
	line := "    {\"ms\": " + shortest(at*1000, func(v float64) float64 { return v / 1000 }, at)
	for i := 0; i+1 < len(fields); i += 2 {
		line += fmt.Sprintf(", %q: %q", fields[i], fields[i+1])
	}
	return line + "}"
}

// EventLines writes a clip's "events" field from its lines.
func EventLines(lines []string) string {
	return "  \"events\": [\n" + strings.Join(lines, ",\n") + "\n  ],\n"
}

// SoundsBetween gives the marks after from and up to to, in seconds of the
// clip's own time: what a frame that moved the clip from one to the other
// starts. A clip that has just started has from below 0, so a mark at 0 is
// heard. A loop that went round is asked twice: to its end, then from
// below 0.
func SoundsBetween(marks []SoundMark, from, to float64) []SoundMark {
	i := sort.Search(len(marks), func(i int) bool { return marks[i].At > from })
	j := sort.Search(len(marks), func(i int) bool { return marks[i].At > to })
	return marks[i:max(i, j)]
}

func (a *Action) readSounds(fs []SoundMarkFile) error {
	marks, err := ReadSoundMarks(fs, a.Length(), a.Loop)
	a.Sounds = marks
	return err
}
