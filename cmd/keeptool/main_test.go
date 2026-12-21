package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
