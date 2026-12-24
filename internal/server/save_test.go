package server

import (
	"bytes"
	"errors"
	"testing"
)

func TestReadLand(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 4242, Capacity: 3, AllWeapons: true})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	saved := buf.Bytes()
	land, err := ReadLand(bytes.NewReader(saved))
	if err != nil || land.Seed != 4242 || land.Players != 3 {
		t.Fatalf("read %+v, %v", land, err)
	}
	for _, bad := range [][]byte{nil, []byte("EMBERKEEP-WORLD\n"), saved[:len(saveMagic)+5], append([]byte("NOT-A-WORLD-FILE\n"), saved[len(saveMagic):]...)} {
		if _, err := ReadLand(bytes.NewReader(bad)); !errors.Is(err, ErrSave) {
			t.Errorf("%q read as a world: %v", bad, err)
		}
	}
}
