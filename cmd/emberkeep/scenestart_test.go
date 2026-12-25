package main

import "testing"

func TestSceneNamedFindsTheCatalogue(t *testing.T) {
	// A scene made in code, with no file.
	if s, err := sceneNamed("quest_one_boot"); err != nil || s.Quest != "one_boot" {
		t.Errorf("a made scene: %q, %v", s.Quest, err)
	}
	// One with a file has the gear that the commands give it.
	if s, err := sceneNamed("crystal_troll"); err != nil || len(s.Gear) == 0 {
		t.Errorf("the troll has %d pieces of gear, %v", len(s.Gear), err)
	}
	if _, err := sceneNamed("crystal_trol"); err == nil {
		t.Error("a wrong id gave a scene")
	}
}
