package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/flycam"
)

// Where the quests' screens meet the rest of the game: main.go, scene.go
// and menu.go call these.

// questScene is what the view keeps for the quests.
type questScene struct {
	world  questShown // for this frame
	faces  questFaces
	reward figure.Canvas
	bodies questBodies
	dragon dragonScene // quest_dragon.go
	pieces *setPieces  // its things, as a mesh (quest_props.go)
}

func (q *questScene) unload() {
	q.faces.unload()
	q.reward.Unload()
	q.pieces.unload()
	q.bodies.unload()
	q.dragon.unload()
	unloadQuestPainted()
}

// questKeys reads the keys of a talk or of the end of a quest. The keys are
// the kit's while Tab has put it on a button.
func questKeys(alt, onButton bool) questKey {
	var k questKey
	k.more = rl.IsKeyPressed(rl.KeyM)
	k.hold = rl.IsKeyPressed(rl.KeyU)
	// Space goes on also with a button marked: it never uses one.
	k.space = rl.IsKeyPressed(rl.KeySpace)
	k.next = k.space || !onButton && enterChooses(alt, rl.IsKeyPressed(rl.KeyEnter), rl.IsKeyPressed(rl.KeyKpEnter))
	for i := range int32(6) {
		if rl.IsKeyPressed(rl.KeyOne+i) || rl.IsKeyPressed(rl.KeyKp1+i) {
			k.answer = int(i) + 1
		}
	}
	return k
}

// spaceDown says whether Space is held to jump or to swim up, and not from the
// talk it has just ended.
func (g *game) spaceDown() bool { return rl.IsKeyDown(rl.KeySpace) && !g.quests.spaceKept }

// drawQuests draws what the quests put over the world: the pins, a small
// bubble, a talk or the end of a quest.
func (s *scene) drawQuests(g *game, cam *flycam.Camera) {
	s.drawQuestMarks(g, cam)
	s.drawQuestRings(g, cam)
	s.drawQuestBubble(g, cam)
	s.drawQuestPeople(g)
	s.drawFilm(g) // quest_film.go
	if g.talkOpen() {
		s.drawTalk(g)
	} else if g.rewardOpen() {
		s.drawQuestDone(g)
	}
}
