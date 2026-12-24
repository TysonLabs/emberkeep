package main

import (
	"bytes"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestPlanDrawsTheShippedKeep(t *testing.T) {
	out := filepath.Join(t.TempDir(), "keep.png")
	var report bytes.Buffer
	if err := run("", out, &report); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil || img.Bounds().Dx() < 1000 {
		t.Fatalf("the picture: %v, %v", img.Bounds(), err)
	}
	if !strings.Contains(report.String(), "Rev ") || !strings.Contains(report.String(), "the highest block at 510 (161.5 m over the land)") {
		t.Errorf("report %q", report.String())
	}
}

func TestPlanRefusesABadPlan(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "keep.json")
	os.WriteFile(bad, []byte(`{"$schema_version": 1, "crag": {"radius": 262}}`), 0o644)
	out := filepath.Join(dir, "keep.png")
	err := run(bad, out, new(bytes.Buffer))
	if err == nil || !strings.Contains(err.Error(), "keep.json") {
		t.Errorf("a bad plan gave %v", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a picture was drawn of a bad plan")
	}
}

// export writes the room a keeper built in their workshop as a piece the
// plan can name (K6, #430), and refuses a keeper the world does not have.
func TestExportTakesAWorkshopRoomAsAPiece(t *testing.T) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.Local(s, proto.Hello{Version: proto.Version, Name: "Ann", Key: [32]byte{'k'}})
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	link.Events()
	link.Send(proto.Travel{To: proto.Workshop})
	link.Events()
	at := [3]int{workshop.Min + 4, workshop.Floor, workshop.Min + 4}
	pos := [3]float64{float64(at[0]) + 2.5, float64(at[1]), float64(at[2]) + 2.5}
	link.Send(proto.Moved{Pos: pos})
	link.Send(proto.Place{Cell: at, Size: 1, Block: world.Brick})
	link.Events()
	out := filepath.Join(t.TempDir(), "piece.bp")
	var report strings.Builder
	if err := exportFrom(s, "Ann", out, &report); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	shape, err := build.ReadBlueprint(b)
	if err != nil || shape == nil || shape.World().At(at[0]-workshop.Min, at[1]-workshop.Floor+workshop.Floor%world.ChunkSize, at[2]-workshop.Min) != world.Brick {
		t.Fatalf("the piece is %v (%v); report %q", shape, err, report.String())
	}
	if b[0] != 5 {
		t.Errorf("the piece is in chunk form %d, want 5", b[0])
	}
	if err := exportFrom(s, "Bo", out, io.Discard); err == nil || !strings.Contains(err.Error(), "Bo") {
		t.Errorf("a keeper the world does not have: %v", err)
	}
}

// A player's painted block only has pixels in that saved world. A Keep piece
// is stamped in every world, so export must not make one whose look is missing
// or changes when an unrelated keeper paints the same slot.
func TestExportRefusesAPlayersOwnBlock(t *testing.T) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.Local(s, proto.Hello{Version: proto.Version, Name: "Ann", Key: [32]byte{'k'}})
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	link.Events()
	link.Send(proto.Travel{To: proto.Workshop})
	link.Events()
	w := s.Workshop(s.KeeperNumber("Ann"))
	w.Set(workshop.Min+4, workshop.Floor, workshop.Min+4, world.CustomBase)
	out := filepath.Join(t.TempDir(), "piece.bp")
	err = exportFrom(s, "Ann", out, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "player's own block") {
		t.Fatalf("export with a player's own block: %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("the refused piece was written: %v", err)
	}
}

// Keep pieces are reduced to runs of whole blocks. Refuse a chipped workshop
// block instead of exporting a blueprint that the generator silently repairs
// to a whole block.
func TestExportRefusesAChippedBlock(t *testing.T) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.Local(s, proto.Hello{Version: proto.Version, Name: "Ann", Key: [32]byte{'k'}})
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	link.Events()
	link.Send(proto.Travel{To: proto.Workshop})
	link.Events()
	w := s.Workshop(s.KeeperNumber("Ann"))
	x, y, z := workshop.Min+4, workshop.Floor, workshop.Min+4
	w.Set(x, y, z, world.Brick)
	if n := w.Carve(x, y, z, func(sx, sy, sz int) bool { return sx == 0 && sy == 0 && sz == 0 }); n != 1 {
		t.Fatalf("carved %d pieces, want 1", n)
	}
	out := filepath.Join(t.TempDir(), "piece.bp")
	err = exportFrom(s, "Ann", out, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "chipped block") {
		t.Fatalf("export with a chipped block: %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("the refused piece was written: %v", err)
	}
}
