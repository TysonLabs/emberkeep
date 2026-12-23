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
	High // the default
	Ultra
	qualities
)

var qualityNames = [qualities]string{"off", "low", "medium", "high", "ultra"}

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
	return Off, fmt.Errorf("detail quality %q: want off, low, medium, high or ultra", s)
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
	// MaxQuads is the most Quads the client holds at once, drawn or not:
	// QuadBytes each on the graphics card. Over it, the cells farthest
	// from the eye are freed first (Fits).
	MaxQuads int
	// Refill is the share of MaxQuads, in hundredths, that the quads
	// held must fall under before a cell as far as one freed for the
	// budget is made again (Fits, Refilled). It keeps a cell at the
	// budget's edge from being made and freed frame after frame.
	Refill int
	// Jobs is the most background jobs (BuildChunk: one chunk's cells on
	// one worker) that run at once.
	Jobs int
	// UploadBytes is the most vertex data sent to the graphics card for
	// detail in one frame of play, the frame's first upload included.
	// It is at least one Arrays (ArrayQuads * QuadBytes), so every frame
	// can send something.
	UploadBytes int
}

// PolicyFor gives the policy of a quality. High is the fixed distances of
// #459: 3 cm to 48 blocks, 6 cm to 96, 12 cm to 192. Ultra is for a strong
// machine: 6 cm and 3 cm all the way to 192 blocks, and nothing at 12 cm.
func PolicyFor(q Quality) Policy {
	switch q {
	case Ultra:
		return Policy{Reach: [levels]int{Coarse: 192, Fine: 192, Full: 192}, Margin: 8, MaxQuads: 6_000_000, Refill: 90, Jobs: 8, UploadBytes: 8 << 20}
	case High:
		return Policy{Reach: [levels]int{Coarse: 192, Fine: 96, Full: 48}, Margin: 8, MaxQuads: 2_400_000, Refill: 90, Jobs: 4, UploadBytes: 2 << 20}
	case Medium:
		return Policy{Reach: [levels]int{Coarse: 128, Fine: 64, Full: 32}, Margin: 8, MaxQuads: 1_000_000, Refill: 90, Jobs: 2, UploadBytes: 1 << 20}
	case Low:
		return Policy{Reach: [levels]int{Coarse: 64, Fine: 32, Full: 0}, Margin: 8, MaxQuads: 320_000, Refill: 90, Jobs: 1, UploadBytes: 1 << 20}
	}
	return Policy{}
}

// BarePolicy is the policy where nothing is dressed: with detail off, and in
// the plain look. What players put up is theirs, and is drawn all the same,
// at half fineness, to 32 blocks (PartFittings).
func BarePolicy() Policy {
	return Policy{Reach: [levels]int{Fine: 32}, Margin: 8, MaxQuads: 320_000, Refill: 90, Jobs: 1, UploadBytes: 1 << 20}
}

// CubesReach is how far from the eye the chipped and mixed blocks of a cell
// are drawn with every small cube, in blocks: as far as Fine, whose cubes are
// as large. Further they are at half fineness (mesh.ChunkMesh.Coarse). With
// detail off it is High's: the picture near by is that of before #459.
func CubesReach(q Quality) int {
	if q == Off {
		q = High
	}
	return PolicyFor(q).Reach[Fine]
}

// ShellBudget is the most quads a shell may have for each side of a
// dressed block that can be seen (Dressed.Faces, CellMesh.Faces), as the
// mean over a cell, after joining: a hard limit that the mesher's and
// every recipe's tests hold on walls as the Keep has them, not on a flat
// floor of one material. A plain block's face is 1 before the chunk
// mesher joins it. Proposed, not measured (docs/detail.md, "Budgets").
var ShellBudget = [levels]int{Coarse: 2, Fine: 8, Full: 8}

// Fits reports whether a cell dist blocks from the eye may be made.
// frontier is the distance of the nearest cell that was freed, or not
// made, for the budget (MaxQuads) since the quads held were last under
// the refill mark (Refilled); +Inf if none was.
//
// A cell nearer than the frontier is made: it is worth more than what
// the budget dropped, and making it frees the farthest cells held, which
// moves the frontier in. A cell at the frontier or past it is not made
// until Refilled. So at the budget's edge no cell is made and freed
// again and again.
func (p Policy) Fits(dist, frontier float64) bool {
	return p.MaxQuads > 0 && dist < frontier
}

// Refilled reports whether the quads held are under the refill mark: the
// client then forgets its frontier (Fits), and cells past it are made
// again.
func (p Policy) Refilled(held int) bool {
	return held*100 < p.MaxQuads*p.Refill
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
