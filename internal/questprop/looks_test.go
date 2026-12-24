package questprop

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A thing shows the parts for the state it is in, and those that name none
// when no part is for it.
func TestAThingLooksAsItIs(t *testing.T) {
	t.Parallel()
	q := &quest.Quest{Steps: []quest.Step{{ID: "one"}}}
	m := Models{"book": {Here: []Part{{Piece: "shut"}, {Piece: "up", Frames: []string{"down"}, When: Moves}, {Piece: "eyes", Nth: 2}}}}
	for _, c := range []struct {
		now  Now
		want string
	}{{Now{}, "shut"}, {Now{State: Moves}, "up"}, {Now{State: Dizzy}, "shut"}, {Now{Nth: 2}, "shuteyes"}, {Now{State: Moves, Nth: 2}, "up"}} {
		parts, ok := m.Looks(q, "book", c.now)
		got := ""
		for _, p := range parts {
			got += p.Piece
		}
		if !ok || got != c.want {
			t.Errorf("%+v looks like %q, not %q", c.now, got, c.want)
		}
	}
	p := m["book"].Here[1]
	if a, b, c := p.Shown(0), p.Shown(FrameTime*1.1), p.Shown(FrameTime*2.1); a != "up" || b != "down" || c != "up" {
		t.Errorf("its wings go %s, %s, %s", a, b, c)
	}
}

// Every thing of models/props a quest shows can be read, and its faces are
// on its voxels: each looks out of the shape, none is outside it.
func TestTheShapesCanBeRead(t *testing.T) {
	t.Parallel()
	n := 0
	for id, m := range Built() {
		for _, part := range append(append([]Part(nil), m.Here...), m.Done...) {
			for _, name := range part.Names() {
				if !IsShape(name) {
					continue
				}
				n++
				s, err := ReadShape(name)
				if err != nil {
					t.Errorf("%s: %v", id, err)
					continue
				}
				sides := [6]int{}
				for _, f := range s.Faces {
					look := detail.Sides[f.Side]
					sides[f.Side]++
					long := [3]int{}
					long[look.RightAxis], long[look.UpAxis] = int(f.W), int(f.H)
					for a, v := range long {
						if int(f.At[a]) < 0 || int(f.At[a])+v > s.Size[a] {
							t.Fatalf("%s: a face at %v is outside %v", name, f.At, s.Size)
						}
					}
				}
				for side, k := range sides {
					if k == 0 {
						t.Errorf("%s has nothing on side %d", name, side)
					}
				}
			}
		}
	}
	if n < 15 {
		t.Errorf("only %d things of models/props are shown", n)
	}
}
