package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"time"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// -quest ID -quest-step N starts the game's own server with the keeper on
// that step of that quest, where the step starts (#465): for playtests and
// pictures. Every quest before it is done.

var (
	startQuest     string
	startQuestStep int
	startQuestAll  bool
)

// questFlags adds the flags.
func questFlags() {
	flag.StringVar(&startQuest, "quest", "", "start on this quest (data/quests/<id>.json), with the quests before it done, on the game's own server: for playtests and pictures (#465)")
	flag.IntVar(&startQuestStep, "quest-step", 1, "with -quest: the step to start on, from 1")
	flag.BoolVar(&startQuestAll, "quest-all", false, "with -quest: every other quest that can be done by then is done too, for the feast of quest 25 with everybody at the table")
}

// checkQuestFlags says what is wrong with the flags, before a window opens.
func checkQuestFlags(join string) error {
	if startQuest == "" {
		if startQuestStep != 1 {
			return errors.New("-quest-step needs -quest")
		}
		if startQuestAll {
			return errors.New("-quest-all needs -quest")
		}
		return nil
	}
	if join != "" {
		return errors.New("-quest is for the game's own server, not with -join")
	}
	q := startBook().Quest(startQuest)
	if q == nil {
		return errors.New("-quest: there is no quest " + startQuest + " in data/quests")
	}
	if startQuestStep < 1 || startQuestStep > len(q.Steps) {
		return errors.New("-quest-step: " + startQuest + " has no such step")
	}
	return nil
}

// skipToQuest puts the keeper of h on the step asked for, before they join.
// Unless -x, -z or -y say otherwise, the game starts where the step does.
func skipToQuest(s *server.Server, h proto.Hello, book *quest.Book) error {
	if startQuest == "" {
		return nil
	}
	who, err := s.Join(h)
	if err != nil {
		return err
	}
	s.Leave(who)
	skip := s.SkipToStep
	if startQuestAll {
		skip = s.SkipToStepOfAll
	}
	at, err := skip(who, book, startQuest, startQuestStep)
	if err == nil && startAtWelcome && math.IsNaN(startY) {
		startY = at[1]
	}
	return err
}

// startBook gives the quests of this run: those the game offers, and every one
// that is written when -quest names one that waits (quest.Waiting), or a playtest scene does.
func startBook() *quest.Book {
	if quest.Waits(startQuest) || quest.Waits(playtestScene.Quest) || slices.ContainsFunc(playtestScene.Done, quest.Waits) {
		return quest.Written()
	}
	return quest.Built()
}

// mustQuestFlags stops the game when the flags are wrong.
func mustQuestFlags(join string) {
	if err := checkQuestFlags(join); err != nil {
		os.Stderr.WriteString("emberkeep: " + err.Error() + "\n")
		os.Exit(2)
	}
}

// placeLine tells where the player stands, as a quest file's place says it
// (docs/quests.md): F3 shows it to who writes one.
func placeLine(l worldgen.Land, realm int, pos [3]float64) string {
	switch realm {
	case proto.Land:
		x, y, z := l.KeepOrigin()
		if !l.HasKeep() {
			return fmt.Sprintf("from the Home Hex's middle: %.1f, %.1f, %.1f", pos[0]-float64(x), pos[1]-float64(y), pos[2]-float64(z))
		}
		return fmt.Sprintf("in the Keep's numbers: %.1f, %.1f, %.1f", pos[0]-float64(x), pos[1]-float64(y), pos[2]-float64(z))
	case proto.Grounds:
		return fmt.Sprintf("in the grounds: %.1f, %.1f, %.1f", pos[0], pos[1], pos[2])
	}
	return ""
}

// questSceneWait is how long a picture waits for the set piece its step is
// in, in seconds.
const questSceneWait = 20.0

// supperFills is when the one who comes to the hall at supper is there, in
// seconds after the keeper (guestAfter in internal/server).
const supperFills = 2.5

// questSceneComes says whether a picture of a step in a set piece must still
// wait (#467): it reads the talk before the step to its end, and puts the
// keeper on the way in. drawn says that the world is.
func (g *game) questSceneComes(drawn bool) (waits bool, err error) {
	q := g.questBook().Quest(startQuest)
	if q == nil || q.SceneOf(startQuestStep-1) == "" {
		return false, nil
	}
	if g.at.realm == proto.Scene {
		// One who comes to it (hall_seat) is there, and sits, in the picture.
		if st := g.questBook().Stage(q.SceneOf(startQuestStep - 1)); st != nil {
			if st.Seats {
				return g.quests.age-g.quests.came < supperFills+arriveSits+2, nil
			}
			if c, ok := st.Comes(); ok {
				return g.quests.age-g.quests.came < c.After+arriveSits+2, nil
			}
		}
		// The Old Keeper of a lesson has come, and kneels (#485).
		if c := q.Steps[startQuestStep-1].Choose; c != nil && c.Who == "old_keeper" && g.quests.age-g.quests.came < questSceneWait {
			e := g.giant.said
			return e == nil || e.Phase != proto.OldKeeperStands || g.sclock.server(g.now()) < e.From+4, nil
		}
		return false, nil
	}
	if !drawn || g.busy() {
		return true, nil
	}
	if g.questPictureFrom == 0 {
		g.questPictureFrom = g.now()
	}
	if g.now()-g.questPictureFrom > questSceneWait {
		return true, fmt.Errorf("-quest %s -quest-step %d: its scene did not come in %.0f s", startQuest, startQuestStep, questSceneWait)
	}
	if g.talkOpen() {
		g.skipTalk()
	} else if m := g.quests.marker; len(m.Marks) > 0 {
		g.player.Pos = [3]float64{m.Marks[0][0], g.player.Pos[1], m.Marks[0][2] - 3}
	}
	return true, nil
}

// questSceneWaits says whether a -quest run is not yet in the set piece its
// step is in: a bench of it starts there.
func (g *game) questSceneWaits() bool {
	q := g.questBook().Quest(startQuest)
	return q != nil && q.SceneOf(startQuestStep-1) != "" && (g.at.realm != proto.Scene || g.busy())
}

// sceneLoad times how long a -bench waits for a set piece: from the word that
// the keeper is in it until its blocks are drawn, and until all of its fine
// detail and grass is there too.
type sceneLoad struct {
	from           time.Time
	drawn, settled float64 // seconds; 0 is not yet
}

func (l *sceneLoad) look(g *game, done, settled bool) {
	if g.at.realm != proto.Scene {
		return
	}
	if l.from.IsZero() {
		l.from = time.Now()
	}
	since := time.Since(l.from).Seconds()
	if done && !g.busy() && l.drawn == 0 {
		l.drawn = since
	}
	if l.drawn > 0 && settled && l.settled == 0 {
		l.settled = since
	}
}

func (l *sceneLoad) report() string {
	if l.from.IsZero() {
		return ""
	}
	return fmt.Sprintf("set piece drawn in %.2f s, with all its detail in %.2f s\n", l.drawn, l.settled)
}
