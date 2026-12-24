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

// SoundMarkFile is a sound mark as a clip file writes it, in "events".
type SoundMarkFile struct {
	MS    float64 `json:"ms"`
	Sound string  `json:"sound"`
}

// ReadSoundMarks checks a clip's "events": times in order, inside the
// clip's length in seconds, and names well written. A loop's end is its
// start, so a loop has no mark there. That each name is a sound event is
// checked with the sound tables (internal/audio), which this package does
// not read.
func ReadSoundMarks(fs []SoundMarkFile, length float64, loop bool) ([]SoundMark, error) {
	if fs != nil && len(fs) == 0 {
		return nil, errors.New("events is empty: leave it out")
	}
	if len(fs) > maxSoundMarks {
		return nil, fmt.Errorf("%d events; the most is %d", len(fs), maxSoundMarks)
	}
	var out []SoundMark
	for i, f := range fs {
		at := f.MS / 1000
		switch {
		case !(f.MS >= 0) || math.IsInf(f.MS, 0):
			return nil, fmt.Errorf("event %d: ms %v is not a time", i+1, f.MS)
		case at > length+1e-9 || loop && at >= length-1e-9:
			return nil, fmt.Errorf("event %d: at %v ms, but the clip ends at %v ms", i+1, f.MS, length*1000)
		case i > 0 && at < out[i-1].At:
			return nil, fmt.Errorf("event %d: at %v ms, before the event before it", i+1, f.MS)
		}
		if err := soundname.Check(f.Sound); err != nil {
			return nil, fmt.Errorf("event %d: %w", i+1, err)
		}
		out = append(out, SoundMark{At: at, Sound: f.Sound})
	}
	return out, nil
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
		ms := shortest(m.At*1000, func(v float64) float64 { return v / 1000 }, m.At)
		lines = append(lines, fmt.Sprintf("    {\"ms\": %s, \"sound\": %q}", ms, m.Sound))
	}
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
