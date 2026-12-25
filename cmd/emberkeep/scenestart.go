package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/playtest/catalogue"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// -scene ID starts the game in a playtest scene (#624,
// docs/playtest-scenes.md): a world of the game's own server that is never
// kept, with the keeper set up and in place. F5 starts the scene again.

// sceneKey starts the scene again.
const sceneKey = rl.KeyF5

var (
	startSceneID     string
	startSceneLevel  int
	startSceneWeapon string

	// playtestServer is the server of a playtest world, or nil: with it nil
	// there are no scenes. Only enter sets it.
	playtestServer *server.Server
	// playtestScene is the scene that applies.
	playtestScene playtest.Scene
	// sceneWaits is set while the scene is in another world than the land,
	// and the land is still loading.
	sceneWaits bool
)

// sceneFlags adds the flags.
func sceneFlags() {
	flag.StringVar(&startSceneID, "scene", "", "start in this playtest scene (an id from make playtest, or a path that ends in .json), in a world that is not kept (#624)")
	flag.IntVar(&startSceneLevel, "scene-level", 0, "with -scene: the keeper's level, and their weapons'")
	flag.StringVar(&startSceneWeapon, "scene-weapon", "", "with -scene: the weapon in hand, by its id (bow)")
}

// sceneAsked reports whether the game starts in a scene.
func sceneAsked() bool { return startSceneID != "" }

// readSceneFlags reads the scene the flags ask for, or says what is wrong
// with them, before a window opens.
func readSceneFlags(join string) error {
	if !sceneAsked() {
		if startSceneLevel != 0 || startSceneWeapon != "" {
			return errors.New("-scene-level and -scene-weapon need -scene")
		}
		return nil
	}
	if join != "" {
		return errors.New("-scene is for the game's own server, not with -join")
	}
	if startQuest != "" {
		return errors.New("-scene and -quest do not go together: a scene names its own quest")
	}
	scene, err := sceneNamed(startSceneID)
	if err != nil {
		return fmt.Errorf("-scene: %w", err)
	}
	if startSceneLevel != 0 {
		scene = scene.AtLevel(startSceneLevel)
	}
	if startSceneWeapon != "" {
		scene = scene.WithWeapon(startSceneWeapon)
	}
	if err := scene.Check(); err != nil {
		return fmt.Errorf("-scene: %w", err)
	}
	playtestScene = scene
	return nil
}

// sceneNamed gives a scene of the game's catalogue by its id, or the one in a file.
func sceneNamed(id string) (playtest.Scene, error) {
	if strings.HasSuffix(id, ".json") {
		b, err := os.ReadFile(id)
		if err != nil {
			return playtest.Scene{}, err
		}
		scene, err := playtest.Read(filepath.Base(id), b)
		if err != nil {
			return playtest.Scene{}, err
		}
		return *scene, nil
	}
	e, err := catalogue.Find(id)
	if err != nil {
		return playtest.Scene{}, err
	}
	return e.Scene.Clone(), nil
}

// mustSceneFlags stops the game when the flags are wrong.
func mustSceneFlags(join string) {
	if err := readSceneFlags(join); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
}

// sceneWeapon gives the weapon a scene starts with in hand.
func sceneWeapon() (progress.Type, bool) {
	if !sceneAsked() || len(playtestScene.Weapons) == 0 {
		return 0, false
	}
	return progress.TypeByID(playtestScene.Weapons[0].ID)
}

// startScene puts the keeper of h into the scene of the flags, before they
// join. A scene in another world than the land waits for the land to be drawn.
func startScene(s *server.Server, h proto.Hello) error {
	if !sceneAsked() {
		return nil
	}
	who, err := s.Join(h)
	if err != nil {
		return err
	}
	first := playtestScene.Clone()
	if at := first.Place; at != nil && (at.Dungeon != "" || at.Spot == playtest.TrainingGrounds) {
		first.Place, sceneWaits = nil, true
	}
	if err := s.ApplyScene(who, first); err != nil {
		return err
	}
	at, yaw := s.SceneStart(who)
	s.Leave(who)
	if startAtWelcome && math.IsNaN(startY) {
		startY = at[1]
		if startFace == nil {
			startFace = &[2]float64{at[0] + 8*math.Cos(yaw), at[2] + 8*math.Sin(yaw)}
		}
	}
	playtestServer = s
	logScene(playtestScene)
	return nil
}

func logScene(s playtest.Scene) {
	glog.Printf("playtest scene %q (%s), level %d; this world is not kept", s.ID, s.Name, s.Level)
}

// applyScene puts the player into a scene, at any time. Nothing changes when
// it gives an error.
func (g *game) applyScene(scene playtest.Scene) error {
	if playtestServer == nil {
		return server.ErrNoPlaytest
	}
	if err := playtestServer.ApplyScene(me, scene); err != nil {
		return err
	}
	playtestScene = scene.Clone()
	g.forgetScene()
	if len(scene.Weapons) > 0 {
		g.mode = fighting // as a scene starts
	}
	g.tell(proto.Stance{Fighting: g.mode == fighting}) // the server put the weapon away
	logScene(scene)
	return nil
}

// forgetScene lets go of what the game itself keeps of the scene before: the
// server says the rest anew, and does not name what it forgot.
func (g *game) forgetScene() {
	g.dropBlow()
	g.lowerGuard()
	g.fight.Hold(g.fight.Weapon()) // its waits, combo and second press
	g.chain.Clear()
	g.stepping.Stop()
	g.hold, g.skillKey, g.target = [2]holdRepeat{}, skillKey{}, target{}
	g.endBuildSwing()
	delete(g.charms.used, me)
	q := &g.quests
	q.enterWorld(q.entered)
	q.lasts, q.talk, q.bubbles, q.rewards = nil, nil, nil, nil
	q.done, q.doneLeft = objective{}, 0
}

// sceneAgain sets the scene back to its start.
func (g *game) sceneAgain() {
	if playtestServer == nil {
		return
	}
	if err := g.applyScene(playtestScene); err != nil {
		g.say(err.Error())
	}
}

// sceneLine gives the line that says what to do, or "" with no scene.
func sceneLine() string {
	if playtestServer == nil {
		return ""
	}
	return strings.TrimSpace(playtestScene.Do + "  F5: start again")
}
