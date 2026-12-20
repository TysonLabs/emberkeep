package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func readGuide(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func quotedNames(names []string) string { return "`" + strings.Join(names, "`, `") + "`" }

func TestEffectDataGuideNamesTheStrictEmitterKeys(t *testing.T) {
	doc := readGuide(t, "animation.md")
	words := strings.Join(strings.Fields(doc), " ")
	for what, names := range map[string][]string{
		"moves":     impact.MoveNames[:],
		"materials": impact.MaterialNames,
	} {
		if want := quotedNames(names); !strings.Contains(words, want) {
			t.Errorf("the effect data guide does not give the strict %s keys %s", what, want)
		}
	}
	if strings.Count(doc, "there is no default") < 2 {
		t.Error("the effect data guide does not say that moves and materials have no default")
	}
}

func TestAnimationGuideSaysWhenAStanceLoopPlays(t *testing.T) {
	words := strings.Join(strings.Fields(readGuide(t, "animation.md")), " ")
	want := "the keys play round and round while the body stands still; while it moves on foot, the stance holds its first key"
	if !strings.Contains(words, want) {
		t.Errorf("the animation guide does not say %q", want)
	}
}

func TestToolingGuideNamesTheReadersThatAreNotStrict(t *testing.T) {
	words := strings.Join(strings.Fields(readGuide(t, "tooling.md")), " ")
	if !strings.Contains(words, "Except for the Codex and challenge files, the readers are strict") {
		t.Error("the tooling guide claims the Codex and challenge readers reject unknown and duplicate fields")
	}
}

func TestQualityHelpNamesTheFilesThatOwnTheCaps(t *testing.T) {
	if !strings.Contains(qualityUsage, "emitters.json") || !strings.Contains(qualityUsage, "impact.json") || strings.Contains(qualityUsage, "vfx.json") {
		t.Errorf("-quality help says %q", qualityUsage)
	}
}

func TestQualityHelpNamesTheMarksCaps(t *testing.T) {
	if !strings.Contains(qualityUsage, "marks.json") {
		t.Errorf("-quality help leaves out the trail, ripple and ember caps: %q", qualityUsage)
	}
}

func TestServerGuideNamesTheCurrentProtocol(t *testing.T) {
	doc := readGuide(t, "server.md")
	want := fmt.Sprintf("version is protocol %d", proto.Version)
	if !strings.Contains(doc, want) {
		t.Errorf("the server guide does not say %q", want)
	}
	example := regexp.MustCompile(`emberkeep-server [0-9.]+, protocol ([0-9]+)`).FindStringSubmatch(doc)
	if example == nil || example[1] != fmt.Sprint(proto.Version) {
		t.Errorf("the server guide's startup example says %q, want protocol %d", example, proto.Version)
	}
}

func TestPlaytestGuideNamesTheCurrentProtocol(t *testing.T) {
	doc := readGuide(t, "playtest.md")
	want := fmt.Sprintf("0.8.3 is protocol %d", proto.Version)
	if !strings.Contains(doc, want) {
		t.Errorf("the current playtest guide does not say %q", want)
	}
}

func TestDebrisGuideGivesTheCreatureParticleLifetime(t *testing.T) {
	doc := readGuide(t, "ui.md")
	for _, move := range []string{"Sproutling land", "Cinderhound skid"} {
		line := "| " + move + " |"
		at := strings.Index(doc, line)
		if at < 0 {
			t.Errorf("the debris table has no %s row", move)
			continue
		}
		end := strings.IndexByte(doc[at:], '\n')
		if end < 0 || !strings.Contains(doc[at:at+end], "1000 ms (300)") {
			t.Errorf("the %s row does not give its 1000 ms life and 300 ms shrink", move)
		}
	}
}
