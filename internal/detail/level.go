package detail

import "fmt"

// Level is how fine a cell is drawn.
type Level uint8

// The levels, coarsest first.
const (
	// Plain is today's drawing: the chunk's own faces, no detail.
	Plain Level = iota
	// Coarse is the small cubes at half fineness: 12 cm. No pieces.
	Coarse
	// Fine is the small cubes, 6 cm, and each piece at half fineness.
	Fine
	// Full is the small cubes, 6 cm, and the pieces at 3 cm.
	Full
	levels
)

func (l Level) String() string {
	if l < levels {
		return [levels]string{"plain", "coarse", "fine", "full"}[l]
	}
	return fmt.Sprintf("level %d", uint8(l))
}

// Quality is the Detail setting (docs/detail.md, "Settings").
type Quality uint8

// The qualities. Off draws the world as before #459.
const (
	Off Quality = iota
	Low
	Medium
	High
	qualities
)

var qualityNames = [qualities]string{"off", "low", "medium", "high"}

func (q Quality) String() string {
	if q < qualities {
		return qualityNames[q]
	}
	return fmt.Sprintf("quality %d", uint8(q))
}

// ParseQuality reads a quality as the settings file writes it.
func ParseQuality(s string) (Quality, error) {
	for q, n := range qualityNames {
		if s == n {
			return Quality(q), nil
		}
	}
	return Off, fmt.Errorf("detail quality %q: want off, low, medium or high", s)
}

// Policy is the distances and the budgets of detail. The numbers of
// PolicyFor are a first proposal, to be set from part 1's measurements
// (#459): none is measured yet.
type Policy struct {
	// Reach is how far from the eye each level is drawn, in blocks, to
	// the nearest point of a cell: Reach[Full] <= Reach[Fine] <=
	// Reach[Coarse]. Past Reach[Coarse] a cell is Plain. Reach[Plain] is
	// not used.
	Reach [levels]int
	// Margin is how far past a level's reach a cell keeps it, in blocks,
	// so a keeper who walks along a boundary does not make cells again
	// and again.
	Margin int
	// MaxQuads is the most Quads the client holds at once, drawn or not.
	// Over it, the cells farthest from the eye are freed first, and the
	// farthest wanted cells are not made.
	MaxQuads int
	// BatchCells is the most cells made in one background job. Nothing
	// writes to the world while a job runs (Light reads it), so a batch
	// is how long an edit may have to wait.
	BatchCells int
	// HeldPlain is how many freed cells the client remembers as empty or
	// over budget, so it does not ask for them every frame.
	HeldPlain int
}

// PolicyFor gives the policy of a quality. High is the fixed distances of
// #459: 3 cm to 48 blocks, 6 cm to 96, 12 cm to 192.
func PolicyFor(q Quality) Policy {
	switch q {
	case High:
		return Policy{Reach: [levels]int{Coarse: 192, Fine: 96, Full: 48}, Margin: 8, MaxQuads: 1_500_000, BatchCells: 4, HeldPlain: 4096}
	case Medium:
		return Policy{Reach: [levels]int{Coarse: 128, Fine: 64, Full: 32}, Margin: 8, MaxQuads: 800_000, BatchCells: 2, HeldPlain: 4096}
	case Low:
		return Policy{Reach: [levels]int{Coarse: 64, Fine: 32, Full: 0}, Margin: 8, MaxQuads: 300_000, BatchCells: 1, HeldPlain: 4096}
	}
	return Policy{}
}

// LevelAt gives the level of a cell whose nearest point is dist blocks
// from the eye and which is drawn at now: finer at once when the eye
// comes inside a level's reach, coarser only when it is Margin past the
// reach of the level it has.
func (p Policy) LevelAt(dist float64, now Level) Level {
	want := Plain
	for l := Full; l > Plain; l-- {
		if p.Reach[l] > 0 && dist <= float64(p.Reach[l]) {
			want = l
			break
		}
	}
	if want >= now || now >= levels {
		return want
	}
	for now > want && (p.Reach[now] == 0 || dist > float64(p.Reach[now]+p.Margin)) {
		now--
	}
	return now
}
