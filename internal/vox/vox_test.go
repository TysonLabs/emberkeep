package vox

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image/color"
	"reflect"
	"testing"
)

func sample() *File {
	f := &File{Models: []Model{{Size: [3]int{4, 3, 5}, Voxels: []Voxel{{0, 0, 0, 1}, {3, 2, 4, 7}, {1, 2, 3, 255}}}}}
	f.Palette[1] = color.RGBA{200, 100, 50, 255}
	f.Palette[7] = color.RGBA{255, 150, 40, 255}
	f.Palette[255] = color.RGBA{1, 2, 3, 255}
	f.Emit[7] = true
	return f
}

func encode(t testing.TB, f *File) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := Encode(&b, f); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAFileComesBackAsItWasWritten(t *testing.T) {
	want := sample()
	got, err := Decode(bytes.NewReader(encode(t, want)))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read back %+v, wrote %+v", got, want)
	}
}

// The layout is fixed by the editor, not by this package: check the bytes
// themselves, so that Encode and Decode cannot agree on a wrong layout.
func TestTheBytesAreTheEditorsLayout(t *testing.T) {
	data := encode(t, sample())
	if string(data[:4]) != "VOX " || binary.LittleEndian.Uint32(data[4:]) != 150 {
		t.Fatalf("header %q", data[:8])
	}
	if string(data[8:12]) != "MAIN" || binary.LittleEndian.Uint32(data[12:]) != 0 || int(binary.LittleEndian.Uint32(data[16:])) != len(data)-20 {
		t.Fatalf("the MAIN chunk does not hold the rest of the file")
	}
	at := 20
	want := []struct {
		id string
		n  int
	}{{"SIZE", 12}, {"XYZI", 4 + 3*4}, {"RGBA", 1024}, {"MATL", 8 + 4 + 5 + 4 + 5}}
	for _, c := range want {
		if string(data[at:at+4]) != c.id || int(binary.LittleEndian.Uint32(data[at+4:])) != c.n || binary.LittleEndian.Uint32(data[at+8:]) != 0 {
			t.Fatalf("at %d: chunk %q of %d bytes, want %q of %d", at, data[at:at+4], binary.LittleEndian.Uint32(data[at+4:]), c.id, c.n)
		}
		body := data[at+12 : at+12+c.n]
		switch c.id {
		case "SIZE":
			if binary.LittleEndian.Uint32(body) != 4 || binary.LittleEndian.Uint32(body[4:]) != 3 || binary.LittleEndian.Uint32(body[8:]) != 5 {
				t.Errorf("size bytes %v", body)
			}
		case "XYZI":
			if binary.LittleEndian.Uint32(body) != 3 || !bytes.Equal(body[4:8], []byte{0, 0, 0, 1}) || !bytes.Equal(body[8:12], []byte{3, 2, 4, 7}) {
				t.Errorf("voxel bytes %v", body)
			}
		case "RGBA":
			// Colour index 1 is the first entry, and index 7 the seventh.
			if !bytes.Equal(body[:4], []byte{200, 100, 50, 255}) || !bytes.Equal(body[24:28], []byte{255, 150, 40, 255}) {
				t.Errorf("palette starts %v", body[:28])
			}
		case "MATL":
			if binary.LittleEndian.Uint32(body) != 7 || !bytes.Contains(body, []byte("_type")) || !bytes.Contains(body, []byte("_emit")) {
				t.Errorf("material bytes %q", body)
			}
		}
		at += 12 + c.n
	}
	if at != len(data) {
		t.Errorf("%d bytes after the last chunk", len(data)-at)
	}
}

// Chunks this package does not know are passed over, with their children.
func TestUnknownChunksArePassedOver(t *testing.T) {
	data := encode(t, sample())
	extra := []byte("nTRN")
	extra = binary.LittleEndian.AppendUint32(extra, 3)
	extra = binary.LittleEndian.AppendUint32(extra, 2)
	extra = append(extra, 1, 2, 3, 9, 9)
	out := append([]byte{}, data[:20]...)
	out = append(out, extra...)
	out = append(out, data[20:]...)
	binary.LittleEndian.PutUint32(out[16:], uint32(len(out)-20))
	got, err := Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, sample()) {
		t.Error("an unknown chunk changed what was read")
	}
}

func TestDamagedFilesAreRefused(t *testing.T) {
	good := encode(t, sample())
	change := func(f func(b []byte) []byte) []byte { return f(append([]byte{}, good...)) }
	cases := map[string][]byte{
		"empty":      nil,
		"wrong name": change(func(b []byte) []byte { copy(b, "VOXX"); return b }),
		"not MAIN":   change(func(b []byte) []byte { copy(b[8:], "MEAN"); return b }),
		"a side of 0": change(func(b []byte) []byte {
			binary.LittleEndian.PutUint32(b[32:], 0)
			return b
		}),
		"a side of 257": change(func(b []byte) []byte {
			binary.LittleEndian.PutUint32(b[32:], 257)
			return b
		}),
		"more voxels than bytes": change(func(b []byte) []byte {
			binary.LittleEndian.PutUint32(b[56:], 1<<30)
			return b
		}),
		"a voxel outside its model": change(func(b []byte) []byte { b[60] = 4; return b }),
		"a chunk longer than the file": change(func(b []byte) []byte {
			binary.LittleEndian.PutUint32(b[24:], 1<<31)
			return b
		}),
		"children longer than the file": change(func(b []byte) []byte {
			binary.LittleEndian.PutUint32(b[16:], uint32(len(b)))
			return b
		}),
	}
	for name, data := range cases {
		if _, err := Decode(bytes.NewReader(data)); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: error %v, want one that wraps ErrFormat", name, err)
		}
	}
	// Cut short at every length: an error each time, and never a panic.
	for n := 0; n < len(good); n++ {
		if _, err := Decode(bytes.NewReader(good[:n])); err == nil {
			t.Fatalf("a file cut to %d of %d bytes was read without an error", n, len(good))
		}
	}
	if _, err := Decode(bytes.NewReader(make([]byte, MaxBytes+1))); !errors.Is(err, ErrFormat) {
		t.Errorf("a file over the limit: error %v", err)
	}
}

func TestAFileNeedsAModelAndAPalette(t *testing.T) {
	good := encode(t, sample())
	// Rename the palette chunk so it is passed over.
	noPalette := append([]byte{}, good...)
	copy(noPalette[bytes.Index(noPalette, []byte("RGBA")):], "XXXX")
	if _, err := Decode(bytes.NewReader(noPalette)); !errors.Is(err, ErrFormat) {
		t.Errorf("no palette: error %v", err)
	}
	noModel := append([]byte{}, good...)
	copy(noModel[bytes.Index(noModel, []byte("XYZI")):], "XXXX")
	if _, err := Decode(bytes.NewReader(noModel)); !errors.Is(err, ErrFormat) {
		t.Errorf("no model: error %v", err)
	}
}

func TestEncodeRefusesWhatDoesNotFit(t *testing.T) {
	for name, f := range map[string]*File{
		"no model":        {},
		"a side too long": {Models: []Model{{Size: [3]int{257, 1, 1}}}},
		"a voxel outside": {Models: []Model{{Size: [3]int{2, 2, 2}, Voxels: []Voxel{{2, 0, 0, 1}}}}},
		"colour 0":        {Models: []Model{{Size: [3]int{2, 2, 2}, Voxels: []Voxel{{0, 0, 0, 0}}}}},
	} {
		if err := Encode(&bytes.Buffer{}, f); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func FuzzDecode(f *testing.F) {
	f.Add(encode(f, sample()))
	f.Add([]byte("VOX \x96\x00\x00\x00MAIN\x00\x00\x00\x00\x00\x00\x00\x00"))
	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := Decode(bytes.NewReader(data))
		if err != nil {
			return
		}
		for _, m := range file.Models {
			for _, v := range m.Voxels {
				if int(v.X) >= m.Size[0] || int(v.Y) >= m.Size[1] || int(v.Z) >= m.Size[2] || v.Colour == 0 {
					t.Fatalf("voxel %+v outside a model of %v", v, m.Size)
				}
			}
		}
		// What was read can be written and read again.
		again, err := Decode(bytes.NewReader(encode(t, file)))
		if err != nil || !reflect.DeepEqual(again, file) {
			t.Fatalf("writing and reading again changed the file: %v", err)
		}
	})
}
