// Package vox reads and writes MagicaVoxel .vox files: small models made of
// coloured cubes, drawn in a voxel editor.
//
// Only what a model needs is kept: the size of each model in the file, its
// filled cells, the palette, and which palette entries glow. Everything
// else in a file (the scene, layers, cameras, the look of materials) is
// passed over.
//
// A file comes from outside the program, so Decode trusts nothing in it:
// every length is checked against what is left of the file, and against
// the limits below.
package vox

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image/color"
	"io"
)

const (
	// MaxBytes is the largest file Decode reads.
	MaxBytes = 16 << 20
	// MaxSide is the longest side a model may have, in voxels. The format
	// stores a voxel's place in one byte for each axis.
	MaxSide = 256
	// MaxModels is the most models one file may hold.
	MaxModels = 64
)

// Voxel is one filled cell: its place in the editor's axes, where Z is up,
// and its colour as an index into the palette, from 1 to 255.
type Voxel struct {
	X, Y, Z, Colour uint8
}

// Model is one block of voxels.
type Model struct {
	Size   [3]int // along X, Y and Z, each from 1 to MaxSide
	Voxels []Voxel
}

// File is the content of a .vox file.
type File struct {
	Models []Model
	// Palette gives the colour for each colour index. Index 0 is not used.
	Palette [256]color.RGBA
	// Emit marks the colour indexes whose material gives off light.
	Emit [256]bool
}

// ErrFormat is wrapped by every error Decode returns for a file that is not
// a well-formed .vox file.
var ErrFormat = errors.New("vox: not a valid .vox file")

func bad(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrFormat, fmt.Sprintf(format, args...))
}

// Decode reads a .vox file. It reads at most MaxBytes, and returns an error
// that wraps ErrFormat if the file is longer, damaged or not a .vox file.
func Decode(r io.Reader) (*File, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxBytes {
		return nil, bad("the file is larger than %d bytes", MaxBytes)
	}
	if len(data) < 8 || string(data[:4]) != "VOX " {
		return nil, bad("it does not begin with \"VOX \"")
	}
	id, content, children, _, err := chunk(data[8:])
	if err != nil {
		return nil, err
	}
	if id != "MAIN" {
		return nil, bad("the first chunk is %q, not MAIN", id)
	}
	_ = content
	f := &File{}
	var size *[3]int
	havePalette := false
	for rest := children; len(rest) > 0; {
		id, content, _, next, err := chunk(rest)
		if err != nil {
			return nil, err
		}
		rest = next
		switch id {
		case "SIZE":
			if len(content) < 12 {
				return nil, bad("a SIZE chunk is %d bytes, not 12", len(content))
			}
			var s [3]int
			for a := range s {
				n := binary.LittleEndian.Uint32(content[a*4:])
				if n < 1 || n > MaxSide {
					return nil, bad("a model is %d voxels along one side; the most is %d", n, MaxSide)
				}
				s[a] = int(n)
			}
			size = &s
		case "XYZI":
			if size == nil {
				return nil, bad("a model's voxels come before its size")
			}
			if len(f.Models) == MaxModels {
				return nil, bad("more than %d models", MaxModels)
			}
			if len(content) < 4 {
				return nil, bad("an XYZI chunk is too short")
			}
			n := binary.LittleEndian.Uint32(content)
			cells := content[4:]
			if uint64(n)*4 > uint64(len(cells)) {
				return nil, bad("a model says it has %d voxels, and the file holds fewer", n)
			}
			m := Model{Size: *size, Voxels: make([]Voxel, 0, n)}
			for i := 0; i < int(n); i++ {
				v := Voxel{cells[i*4], cells[i*4+1], cells[i*4+2], cells[i*4+3]}
				if int(v.X) >= m.Size[0] || int(v.Y) >= m.Size[1] || int(v.Z) >= m.Size[2] {
					return nil, bad("a voxel at %d,%d,%d is outside its model of %v", v.X, v.Y, v.Z, m.Size)
				}
				if v.Colour == 0 {
					continue // index 0 is empty
				}
				m.Voxels = append(m.Voxels, v)
			}
			f.Models = append(f.Models, m)
			size = nil
		case "RGBA":
			if len(content) < 256*4 {
				return nil, bad("the palette is %d bytes, not 1024", len(content))
			}
			// The file's first entry is colour index 1; its last is not used.
			for i := 1; i < 256; i++ {
				p := content[(i-1)*4:]
				f.Palette[i] = color.RGBA{p[0], p[1], p[2], p[3]}
			}
			havePalette = true
		case "MATL":
			index, emits, err := material(content)
			if err != nil {
				return nil, err
			}
			if emits && index >= 1 && index <= 255 {
				f.Emit[index] = true
			}
		}
	}
	if len(f.Models) == 0 {
		return nil, bad("it holds no model")
	}
	if !havePalette {
		return nil, bad("it holds no palette")
	}
	return f, nil
}

// chunk splits the first chunk off data: its name, its content, its child
// chunks, and what follows it.
func chunk(data []byte) (id string, content, children, rest []byte, err error) {
	if len(data) < 12 {
		return "", nil, nil, nil, bad("a chunk header is cut short")
	}
	id = string(data[:4])
	n, m := uint64(binary.LittleEndian.Uint32(data[4:])), uint64(binary.LittleEndian.Uint32(data[8:]))
	body := data[12:]
	if n+m > uint64(len(body)) {
		return "", nil, nil, nil, bad("chunk %q says it is %d bytes, and %d are left", id, n+m, len(body))
	}
	return id, body[:n], body[n : n+m], body[n+m:], nil
}

// material reads a MATL chunk: which colour index it is for, and whether
// its type is one that gives off light.
func material(content []byte) (index int, emits bool, err error) {
	if len(content) < 8 {
		return 0, false, bad("a MATL chunk is too short")
	}
	index = int(int32(binary.LittleEndian.Uint32(content)))
	pairs := binary.LittleEndian.Uint32(content[4:])
	rest := content[8:]
	text := func() (string, error) {
		if len(rest) < 4 {
			return "", bad("a MATL chunk is cut short")
		}
		n := uint64(binary.LittleEndian.Uint32(rest))
		if n > uint64(len(rest)-4) {
			return "", bad("a MATL chunk holds a text of %d bytes, and %d are left", n, len(rest)-4)
		}
		s := string(rest[4 : 4+n])
		rest = rest[4+n:]
		return s, nil
	}
	for i := uint32(0); i < pairs; i++ {
		key, err := text()
		if err != nil {
			return 0, false, err
		}
		value, err := text()
		if err != nil {
			return 0, false, err
		}
		if key == "_type" && value == "_emit" {
			emits = true
		}
	}
	return index, emits, nil
}

// Encode writes a .vox file that MagicaVoxel opens. Every model must fit
// the limits Decode checks.
func Encode(w io.Writer, f *File) error {
	if len(f.Models) == 0 || len(f.Models) > MaxModels {
		return fmt.Errorf("vox: %d models; a file holds 1 to %d", len(f.Models), MaxModels)
	}
	var body bytes.Buffer
	put := func(id string, content []byte) {
		body.WriteString(id)
		binary.Write(&body, binary.LittleEndian, uint32(len(content)))
		binary.Write(&body, binary.LittleEndian, uint32(0))
		body.Write(content)
	}
	u32 := func(b []byte, v int) []byte { return binary.LittleEndian.AppendUint32(b, uint32(v)) }
	for _, m := range f.Models {
		var size []byte
		for _, s := range m.Size {
			if s < 1 || s > MaxSide {
				return fmt.Errorf("vox: a model is %d voxels along one side; the most is %d", s, MaxSide)
			}
			size = u32(size, s)
		}
		put("SIZE", size)
		cells := u32(nil, len(m.Voxels))
		for _, v := range m.Voxels {
			if int(v.X) >= m.Size[0] || int(v.Y) >= m.Size[1] || int(v.Z) >= m.Size[2] || v.Colour == 0 {
				return fmt.Errorf("vox: voxel %+v does not fit a model of %v", v, m.Size)
			}
			cells = append(cells, v.X, v.Y, v.Z, v.Colour)
		}
		put("XYZI", cells)
	}
	palette := make([]byte, 0, 1024)
	for i := 1; i < 256; i++ {
		c := f.Palette[i]
		palette = append(palette, c.R, c.G, c.B, c.A)
	}
	put("RGBA", append(palette, 0, 0, 0, 0))
	for i := 1; i < 256; i++ {
		if !f.Emit[i] {
			continue
		}
		content := u32(u32(nil, i), 1)
		for _, s := range []string{"_type", "_emit"} {
			content = append(u32(content, len(s)), s...)
		}
		put("MATL", content)
	}
	var out bytes.Buffer
	out.WriteString("VOX ")
	binary.Write(&out, binary.LittleEndian, uint32(150))
	out.WriteString("MAIN")
	binary.Write(&out, binary.LittleEndian, uint32(0))
	binary.Write(&out, binary.LittleEndian, uint32(body.Len()))
	out.Write(body.Bytes())
	_, err := w.Write(out.Bytes())
	return err
}
