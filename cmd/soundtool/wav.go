package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// wav gives a sound as a 16-bit .wav file.
func wav(s *synth.Sound) []byte {
	ears := [][]float32{s.L}
	if s.R != nil {
		ears = append(ears, s.R)
	}
	n := len(s.L) * len(ears) * 2
	b := make([]byte, 0, 44+n)
	le := binary.LittleEndian
	b = append(b, "RIFF"...)
	b = le.AppendUint32(b, uint32(36+n))
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint16(b, uint16(len(ears)))
	b = le.AppendUint32(b, synth.Rate)
	b = le.AppendUint32(b, uint32(synth.Rate*2*len(ears)))
	b = le.AppendUint16(b, uint16(2*len(ears)))
	b = le.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = le.AppendUint32(b, uint32(n))
	for i := range s.L {
		for _, e := range ears {
			v := math.Round(math.Max(-1, math.Min(1, float64(e[i]))) * 32767)
			b = le.AppendUint16(b, uint16(int16(v)))
		}
	}
	return b
}

// readWAV reads a 16-bit or 32-bit float .wav file at the synth's rate.
func readWAV(name string) (*synth.Sound, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	s, err := parseWAV(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return s, nil
}

func parseWAV(b []byte) (*synth.Sound, error) {
	le := binary.LittleEndian
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, fmt.Errorf("it is not a .wav file")
	}
	var form []byte
	for b = b[12:]; len(b) >= 8; {
		kind, n := string(b[:4]), int64(le.Uint32(b[4:]))
		b = b[8:]
		body := b[:min(n, int64(len(b)))]
		b = b[min(n+n&1, int64(len(b))):]
		if kind == "fmt " {
			form = body
		}
		if kind != "data" {
			continue
		}
		if len(form) < 16 {
			return nil, fmt.Errorf("it does not say how its samples are written")
		}
		code, ears, bits := le.Uint16(form), int(le.Uint16(form[2:])), le.Uint16(form[14:])
		if code == 0xfffe && len(form) >= 26 {
			code = le.Uint16(form[24:])
		}
		if rate := le.Uint32(form[4:]); rate != synth.Rate || ears < 1 || ears > 2 || !(code == 1 && bits == 16 || code == 3 && bits == 32) {
			return nil, fmt.Errorf("%d Hz, %d channels, %d bits: it takes 48000 Hz, 1 or 2 channels, 16 bits or 32-bit floats", rate, ears, bits)
		}
		wide := int(bits) / 8
		out := [2][]float32{}
		for i := 0; i+wide*ears <= len(body); i += wide * ears {
			for e := range ears {
				at := body[i+e*wide:]
				v := float32(int16(le.Uint16(at))) / 32767
				if code == 3 {
					v = math.Float32frombits(le.Uint32(at))
				}
				out[e] = append(out[e], v)
			}
		}
		return &synth.Sound{L: out[0], R: out[1]}, nil
	}
	return nil, fmt.Errorf("it has no samples")
}

func renderAll(items []item, dir string, w io.Writer) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	err := each(items, func(i int, s *synth.Sound) error {
		name := items[i].label()
		if items[i].recipe == nil {
			name = string(bytes.TrimSuffix([]byte(filepath.Base(name)), []byte(".wav")))
		}
		return os.WriteFile(filepath.Join(dir, name+".wav"), wav(s), 0o644)
	})
	if err == nil {
		fmt.Fprintf(w, "%d sounds in %s\n", len(items), dir)
	}
	return err
}
