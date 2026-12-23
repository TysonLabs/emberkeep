package main

import (
	"fmt"
	"os"

	"github.com/TysonLabs/emberkeep/internal/detail"
	_ "github.com/TysonLabs/emberkeep/internal/detail/dress" // the recipes register themselves
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// OWNER: ENGINE. The fine detail of #459 (docs/detail.md) in the client:
// this file and the other cmd/emberkeep/detail*.go.
//
//   - detail.go: detail's inputs from a world, the one function that says
//     how a chunk is meshed, the Detail setting and the -detail flag.
//   - detail_view.go: the cells, their levels by distance, what to make
//     next, what to forget after an edit and what to free.
//   - detail_jobs.go: the background jobs, calling them off, and sending
//     their meshes to the graphics card within a frame's budget.
//   - detail_fittings.go: the pieces players put on their builds.
//   - detail_draw.go: the graphics card: the palette, drawing, F3's line
//     and the bench's numbers.

// readPiecesEarly starts reading the game's pieces in the background, on
// every core. Call it first thing: they are there by the time the land has
// come, so newDetail, which waits for them, waits for nothing, and no
// piece is missing from the first picture.
func readPiecesEarly() {
	go func() { _, _ = detail.ShippedPieces() }() // newDetail reports a mistake in them
}

// detailInputs gives what detail.Build needs for world w on land l: the
// recipes of the land (with the Keep's places, if it has a Keep), the
// game's pieces, and the light of the lit look. Call it before
// detail.Palette.
func detailInputs(w *world.World, l worldgen.Land) (detail.Inputs, error) {
	pieces, err := detail.ShippedPieces()
	if err != nil {
		return detail.Inputs{}, err
	}
	return detail.Inputs{
		Set:    detailSet(proto.Land, w, l),
		Pieces: pieces,
		Light:  func(cx, cy, cz int) detail.Light { return mesh.NewLighter(w, cx, cy, cz) },
	}, nil
}

// detailRealm gives detail's name of a world of the protocol's.
func detailRealm(world int) detail.Realm {
	switch world {
	case proto.Land:
		return detail.RealmLand
	case proto.Grounds:
		return detail.RealmGrounds
	case proto.Dungeon:
		return detail.RealmDungeon
	case proto.Workshop:
		return detail.RealmWorkshop
	}
	return detail.RealmOther
}

// detailSet gives the recipes of world w, which is realm of the
// protocol's (proto.Land and the others): the land's have the Keep's
// places, where l has a Keep; a dungeon's and the grounds' have those the
// recipes find in w itself, so w must have come whole.
func detailSet(realm int, w *world.World, l worldgen.Land) *detail.Set {
	var site *detail.Site
	if realm == proto.Land {
		if _, _, _, _, ok := l.KeepFar(); ok {
			x, y, z := l.KeepOrigin()
			site = &detail.Site{Plan: keep.MustShipped(), X: x, Y: y, Z: z}
		}
	}
	return detail.NewSetFor(detailRealm(realm), w, site)
}

// detailDresser gives the chunk mesher's question for a Set: the faces of
// the blocks it dresses go to mesh.ChunkMesh.Dressed (mesh.BuildLitWith).
// A nil Set gives nil: every face stays in Opaque, as with detail off.
// The mesher hands it the world it is meshing, which for the workshop's
// chunk is the copy without its hidden layers (chunkBuilder).
func detailDresser(s *detail.Set) mesh.Dresser {
	if s == nil {
		return nil
	}
	return func(w *world.World, x, y, z int) mesh.Dressing { return mesh.Dressing(s.Dressing(w, x, y, z)) }
}

// chunkBuilder is the ONE function that says how a chunk is meshed, for
// every place the client meshes chunks (docs/detail.md, "Every way a chunk
// is meshed"): the look's way; in the lit look with the Dresser, so the
// faces of dressed blocks go to the chunk's Dressed parts; and the
// workshop's room from a copy without its hidden layers while some are
// hidden (the toolbar's slicer, #296). The copy is made where the chunk is
// meshed, which may be in the background.
//
// A nil dressed, or the plain look, dresses no block, with Split false: of
// the cells of such a chunk only the fittings are made and drawn.
//
// The mixed and chipped blocks come apart from the others in both looks, at
// two finenesses (mesh.Options.Apart).
func chunkBuilder(l look, shown int, dressed mesh.Dresser) mesh.Builder {
	return stoppedBuilder(l, shown, dressed, nil)
}

// stoppedBuilder is chunkBuilder for a job that may be called off: stop is
// mesh.Options.Stop.
func stoppedBuilder(l look, shown int, dressed mesh.Dresser, stop func() bool) mesh.Builder {
	o := mesh.Options{Plain: l != lit, Apart: true, Stop: stop}
	if l == lit {
		o.Dressed = dressed
	}
	b := func(w *world.World, cx, cy, cz int) *mesh.ChunkMesh { return mesh.BuildWith(w, cx, cy, cz, o) }
	if shown == 0 {
		return b
	}
	return func(w *world.World, cx, cy, cz int) *mesh.ChunkMesh {
		if [3]int{cx, cy, cz} == workshop.Chunk {
			w = workshop.Sliced(w, shown)
		}
		return b(w, cx, cy, cz)
	}
}

// detailDescription is the dim line under the Detail setting.
const detailDescription = "How finely the world is drawn. Ultra is for a fast computer, Low for a slow one."

// detailNames are the Detail setting's buttons, left to right: the finest
// first, as Effects has them.
var detailNames = []string{"Ultra", "High", "Medium", "Low", "Off"}

// detailChoice gives the button of a quality, and detailOf the quality of
// a button.
func detailChoice(q detail.Quality) int { return int(detail.Ultra - q) }
func detailOf(button int) detail.Quality {
	return detail.Ultra - detail.Quality(min(max(button, 0), int(detail.Ultra)))
}

// detailOverride is the -detail flag: the quality of this run whatever
// the settings file says, for a picture or a bench. nil without the flag.
// Picking a quality in Settings ends it.
var detailOverride *detail.Quality

// parseDetailFlag reads -detail. An empty flag is no override.
func parseDetailFlag(s string) error {
	if s == "" {
		return nil
	}
	q, err := detail.ParseQuality(s)
	if err != nil {
		return fmt.Errorf("-detail must be off, low, medium, high or ultra")
	}
	detailOverride = &q
	return nil
}

// detailQuality gives the Detail quality the settings pick: High for one
// that is missing or not known.
func (s settings) detailQuality() detail.Quality {
	q, err := detail.ParseQuality(s.Detail)
	if err != nil {
		return detail.High
	}
	return q
}

// detailQuality gives the quality detail is drawn at now: -detail's, or
// the setting's.
func (g *game) detailQuality() detail.Quality {
	if detailOverride != nil {
		return *detailOverride
	}
	return g.settings.detailQuality()
}

// setDetail picks the Detail quality and keeps the choice. The scene
// takes it up in its next frame (detailView.setQuality).
func (g *game) setDetail(q detail.Quality) {
	detailOverride = nil
	if g.settings.detailQuality() == q && g.settings.Detail != "" {
		return
	}
	g.settings.Detail = q.String()
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// startDetail gives the quality the land is first meshed with, before the
// window opens: -detail's, or what the settings file holds for a player's
// run (a picture and a bench read no settings), or High.
func startDetail(playing bool) detail.Quality {
	if detailOverride != nil {
		return *detailOverride
	}
	if playing {
		return loadSettings(settingsPath()).detailQuality()
	}
	return detail.High
}

// warnDetail says on the error stream why detail is off, when its data
// could not be read.
func warnDetail(err error) {
	fmt.Fprintln(os.Stderr, "emberkeep: fine detail is off:", err)
	glog.Printf("fine detail is off: %v", err)
}

// changesBlocks reports whether taking what the server says will write to
// the world: a chunk, one block, a carve, or another world entered. The game
// calls the jobs of fine detail off before it takes such a batch
// (detailView.callOff): they read the world. Anything else the server
// says leaves them running.
func changesBlocks(events []proto.Event) bool {
	for _, e := range events {
		switch e.(type) {
		case proto.Chunk, proto.Cell, proto.Carved, proto.Entered:
			return true
		}
	}
	return false
}
