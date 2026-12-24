package main

import (
	"flag"
	"fmt"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Pictures of the moments of a quest (#471): -quest-view stands the keeper of
// a -quest picture at a place of the step and looks at another, and
// -quest-talk opens one of the quest's talks for it.

var (
	questViewFlag = flag.String("quest-view", "", "with -quest and -screenshot: stand at a place of the step and look at another, as x,y,z,x,y,z: in the set piece the step is in, or else from the Keep's middle, or with \"home:\" before it from what the keeper built, and z straight out of its door")
	questWaitFlag = flag.Float64("quest-wait", questViewFor, "with -quest-view: seconds to stand there before the picture, for a moment of a scene")
	questTalkFlag = flag.String("quest-talk", "", `with -quest and -screenshot: the talk of the quest to show, and with ":2" after it the line of it, or "none" for no talk`)
)

// questViewFor is how long the keeper stands there before the picture, in
// seconds: for the light, the objective and the way to the mark.
const questViewFor = 3.0

// questViewed puts the picture's keeper where -quest-view says once the world
// of the step is drawn, and says whether the picture must still wait.
func (g *game) questViewed(waits, drawn bool) (bool, error) {
	if waits || !drawn || startQuest == "" || *questViewFlag == "" && *questTalkFlag == "" {
		return waits, nil
	}
	if *questViewFlag != "" {
		from, to, err := g.questViewAt(*questViewFlag)
		if err != nil {
			return false, err
		}
		g.player.Pos = from
		e := eye(&g.player)
		dx, dy, dz := to[0]-e[0], to[1]-e[1], to[2]-e[2]
		g.cam.Yaw = float32(math.Atan2(dz, dx))
		g.cam.Pitch = float32(math.Atan2(dy, math.Hypot(dx, dz)))
		g.facing, g.turned, g.bodyAim = g.cam.Yaw, float64(g.cam.Yaw), float64(g.cam.Yaw)
	}
	switch id, line, _ := strings.Cut(*questTalkFlag, ":"); {
	case id == "":
	case id == "none":
		g.quests.talk, g.quests.bubbles = nil, nil
	case g.quests.talk == nil || g.quests.talk.of.Talk != id:
		t, ok := g.questBook().Quest(startQuest).Talk(id)
		if !ok {
			return false, fmt.Errorf("-quest-talk: %s has no talk %q", startQuest, id)
		}
		g.quests.talk = nil
		g.openTalk(proto.TalkOpened{Quest: startQuest, Talk: id, Who: t.Lines[0].Who})
		if n := 0; line != "" {
			fmt.Sscan(line, &n)
			g.quests.talk.at = min(max(n, 1), len(t.Lines)) - 1
		}
		g.quests.talk.age = 30
	}
	if g.questViewFrom == 0 {
		g.questViewFrom = g.now()
	}
	return g.now()-g.questViewFrom < *questWaitFlag, nil
}

// questViewAt reads -quest-view, and gives both places in the world.
func (g *game) questViewAt(s string) (from, to [3]float64, err error) {
	s, home := strings.CutPrefix(s, "home:")
	if n, err := fmt.Sscanf(s, "%f,%f,%f,%f,%f,%f", &from[0], &from[1], &from[2], &to[0], &to[1], &to[2]); n != 6 {
		return from, to, fmt.Errorf("-quest-view %q is not x,y,z,x,y,z: %v", s, err)
	}
	add := [3]float64{}
	q := g.questBook().Quest(startQuest)
	if e, _ := g.quests.journal.Quest(startQuest); home {
		if e.At == ([3]int{}) {
			return from, to, fmt.Errorf("-quest-view: nothing was built for %s yet", startQuest)
		}
		add = [3]float64{float64(e.At[0]) + 0.5, float64(e.At[1]), float64(e.At[2]) + 0.5}
	} else if st := g.questBook().Stage(q.SceneOf(startQuestStep - 1)); g.at.realm == proto.Scene && st != nil {
		add = st.At([3]float64{})
	} else {
		x, y, z := g.land.KeepOrigin()
		add = [3]float64{float64(x), float64(y), float64(z)}
	}
	for a := range add {
		from[a] += add[a]
		to[a] += add[a]
	}
	return from, to, nil
}
