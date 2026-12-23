package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What was said, and the offer after a save, never hide why the small thing
// in hand does not go where it is aimed.
func TestTheReasonNowComesBeforeAnOlderLine(t *testing.T) {
	g, _, _ := smallGame(t, testLantern)
	g.say("Copied. Click Paste to place the copy")
	g.offer = barOffer{item: proto.BarSlot{Kind: proto.BarBlueprint}, name: "Hut", left: offerTime}
	why := &preview{why: "Try a wall"}
	if offer, line := g.lineShown(why); offer || line != "Try a wall" {
		t.Errorf("over a wrong side: offer %v, line %q", offer, line)
	}
	if offer, line := g.lineShown(nil); !offer || line != "" {
		t.Errorf("with nothing wrong: offer %v, line %q; want the offer", offer, line)
	}
	g.offer.left = 0
	if _, line := g.lineShown(new(preview)); line != g.said {
		t.Errorf("after the offer the line is %q", line)
	}
	g.passLines(sayTime)
	if offer, line := g.lineShown(nil); offer || line != "" {
		t.Errorf("after its time: offer %v, line %q", offer, line)
	}
}

// Opening the Library takes an older line away, and one said while it is
// open shows.
func TestAnOldLineIsNotOverTheLibrary(t *testing.T) {
	g, _, _ := smallGame(t, testLantern)
	g.said, g.saidFor = weaponsCueText, weaponsCueTime
	g.toggleLibrary()
	if !g.library.open {
		t.Fatal("the Library did not open")
	}
	if _, line := g.lineShown(&preview{why: "Try a wall"}); line != "" {
		t.Errorf("over the open Library: %q", line)
	}
	g.say("All 48 My Blocks are painted")
	if _, line := g.lineShown(nil); line == "" {
		t.Error("a line said in the Library does not show")
	}
}

// The main loop ages the lines in every frame of play: not in a branch for
// walking only, which kept them for ever while flying (#459). update and
// animate leave them alone, so they do not go twice as fast either.
func TestTheLoopAgesTheLinesOnceAFrame(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	calls, inBranch := 0, 0
	is := func(n ast.Node, name string) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return false
		}
		s, ok := c.Fun.(*ast.SelectorExpr)
		return ok && s.Sel.Name == name
	}
	has := func(in ast.Node, name string) (found bool) {
		ast.Inspect(in, func(n ast.Node) bool { found = found || is(n, name); return !found })
		return found
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if n != nil && is(n, "passLines") {
			calls++
		}
		// The statement that chooses between update and a menu.
		if s, ok := n.(*ast.IfStmt); ok && s.Else != nil && has(s.Body, "update") && has(s, "passLines") {
			inBranch++
		}
		return true
	})
	if calls != 1 || inBranch != 0 {
		t.Errorf("main.go ages the lines %d times, %d in a branch of one way to play; want once, in none", calls, inBranch)
	}
}
