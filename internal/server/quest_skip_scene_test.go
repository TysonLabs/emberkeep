package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// -quest and -quest-step put a keeper by the way into every set piece of
// every written quest, and from there they come into it.
func TestASkipToASceneStandsAtItsWayIn(t *testing.T) {
	t.Parallel()
	b := quest.Written()
	for _, q := range b.Quests {
		for i := range q.Steps {
			if q.SceneOf(i) == "" {
				continue
			}
			s := newServer(t, 1)
			s.quests = b
			ann := newRobot(t, s, "Ann")
			s.Leave(ann.who)
			at, err := s.SkipToStep(ann.who, b, q.ID, i+1)
			if err != nil {
				t.Fatal(err)
			}
			ann.enter(s)
			for n := 0; n < 100 && ann.p().q.scene == nil; n++ {
				if ann.talk != nil {
					ann.play()
				}
				if len(ann.marker.Marks) > 0 && math.Hypot(ann.marker.Marks[0][0]-at[0], ann.marker.Marks[0][2]-at[2]) < 12 && ann.p().in < sceneBase {
					ann.walk(ann.marker.Marks[0])
				}
				pass(s, 0.1)
				ann.hear()
			}
			if c := ann.p().q.scene; c == nil || c.stage.ID != q.SceneOf(i) {
				t.Errorf("%s, step %d %s: from %.0f, with the marks at %.0f, they do not come into %s", q.ID, i+1, q.Steps[i].ID, at, ann.marker.Marks, q.SceneOf(i))
			}
		}
	}
}
