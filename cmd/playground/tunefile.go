package main

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
)

// The rows of data/effects/emitters.json and marks.json (issue #207,
// design's rank 11) are not listed by hand: they are found in the files'
// types, so a field added to a file shows in the panel with no change
// here. Each number, each colour and each on/off of a file is a row; the
// words (kind, from, aim, extras, the blocks of a material) stay in the
// file. A row's group is the place in the file of the object it is in,
// such as "emitters: moves.slam.emitters[1] (debris)", and its name is
// the field's name. A list's items count from 1, as the readers' messages
// do. See "Tuning the effects" in docs/playground.md.

// step is one step from a value into a part of it: a field, a map's
// entry or a list's item.
type step struct {
	field int    // a struct's field
	key   string // a map's entry
	index int    // a list's or an array's item
}

// visit calls f with the part of v at the end of the steps. With write,
// a map's entry is copied out, changed by f and put back, as a map's
// entry cannot be changed in place; without it nothing is written. It
// reports false when the part is not there (a list shorter than the one
// the steps were found in).
func visit(v reflect.Value, steps []step, write bool, f func(reflect.Value)) bool {
	if len(steps) == 0 {
		f(v)
		return true
	}
	st, rest := steps[0], steps[1:]
	switch v.Kind() {
	case reflect.Struct:
		return visit(v.Field(st.field), rest, write, f)
	case reflect.Array, reflect.Slice:
		if st.index >= v.Len() {
			return false
		}
		return visit(v.Index(st.index), rest, write, f)
	case reflect.Map:
		key := reflect.ValueOf(st.key)
		e := v.MapIndex(key)
		if !e.IsValid() {
			return false
		}
		c := reflect.New(e.Type()).Elem()
		c.Set(e)
		ok := visit(c, rest, write, f)
		if write && ok {
			v.SetMapIndex(key, c)
		}
		return ok
	}
	return false
}

// tuneFile is a file whose rows are found in its type.
type tuneFile struct {
	name string // as the groups start: "emitters"
	of   func(s *tunables) any
}

// tuneFiles are the files found in their types, in the panel's order.
var tuneFiles = []tuneFile{
	{"emitters", func(s *tunables) any { return &s.Emit }},
	{"marks", func(s *tunables) any { return &s.Marks }},
}

// fileRows gives the rows of a file, in the order of the file.
func fileRows(f tuneFile, s *tunables) []setting {
	var rows []setting
	var walk func(v reflect.Value, group, path string, steps []step)
	walk = func(v reflect.Value, group, path string, steps []step) {
		// leaf adds the row of a number, a colour or an on/off.
		leaf := func(v reflect.Value, name, key string, steps []step, colour bool) {
			at := func(s *tunables, write bool, fn func(reflect.Value)) bool {
				return visit(reflect.ValueOf(f.of(s)).Elem(), steps, write, fn)
			}
			r := setting{group: group, name: name, path: joinPath(path, key), at: at}
			switch {
			case colour:
				r.colour = true
			case v.Kind() == reflect.Bool:
				r.whole, r.toggle, r.hi = true, true, 1
			default:
				r.whole = v.Kind() == reflect.Int
				r.lo, r.hi = sliderEnds(key, r.whole, builtInValue(f, steps, v))
			}
			rows = append(rows, r)
		}
		t := v.Type()
		for i := range t.NumField() {
			ft := t.Field(i)
			key, opts, _ := strings.Cut(ft.Tag.Get("json"), ",")
			if !ft.IsExported() || key == "" || key == "-" || strings.HasPrefix(key, "$") {
				continue
			}
			fv := v.Field(i)
			at := append(slices.Clip(steps), step{field: i})
			name := strings.ReplaceAll(key, "_", " ")
			switch fv.Kind() {
			case reflect.Float64, reflect.Int, reflect.Bool:
				leaf(fv, name, key, at, false)
			case reflect.String:
				// A colour, unless it is left out of the file: a tail on
				// a puff is not a colour that can be set.
				if isColourKey(key) && (fv.String() != "" || !strings.Contains(opts, "omitempty")) {
					leaf(fv, name, key, at, true)
				}
			case reflect.Array, reflect.Slice:
				for j := range fv.Len() {
					item := fv.Index(j)
					in := append(slices.Clip(at), step{index: j})
					n := fmt.Sprintf("%s[%d]", key, j+1)
					switch item.Kind() {
					case reflect.Float64, reflect.Int, reflect.Bool:
						leaf(item, fmt.Sprintf("%s [%d]", name, j+1), n, in, false)
					case reflect.Struct:
						p := joinPath(path, n)
						walk(item, f.name+": "+p+kindOf(item), p, in)
					}
				}
			case reflect.Map:
				keys := fv.MapKeys()
				names := make([]string, len(keys))
				for j, k := range keys {
					names[j] = k.String()
				}
				slices.Sort(names) // as the file is written
				for _, k := range names {
					item := fv.MapIndex(reflect.ValueOf(k))
					if item.Kind() != reflect.Struct {
						continue
					}
					p := joinPath(path, key+"."+k)
					walk(item, f.name+": "+p, p, append(slices.Clip(at), step{key: k}))
				}
			case reflect.Struct:
				p := joinPath(path, key)
				walk(fv, f.name+": "+p+kindOf(fv), p, at)
			}
		}
	}
	walk(reflect.ValueOf(f.of(s)).Elem(), f.name, "", nil)
	return rows
}

func joinPath(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// isColourKey says whether a field of a file is a colour by its name.
func isColourKey(key string) bool {
	return key == "colour" || strings.HasSuffix(key, "_colour")
}

// kindOf names what an emitter throws, for its group.
func kindOf(v reflect.Value) string {
	if f, ok := v.Type().FieldByName("Kind"); ok && f.Type.Kind() == reflect.String {
		if k := v.FieldByIndex(f.Index).String(); k != "" {
			return " (" + k + ")"
		}
	}
	return ""
}

// builtIn is the files built into the program, read once: a slider's
// ends come from the built-in value, so they stay put while it is dragged.
var builtIn = sync.OnceValue(func() *tunables {
	var s tunables
	s.Emit, _ = impact.BuiltInEmitters()
	s.Marks, _ = impact.BuiltInMarks()
	return &s
})

// builtInValue gives the built-in value at the steps, or the value in use
// when the built-in file has no such place.
func builtInValue(f tuneFile, steps []step, now reflect.Value) float64 {
	v := number(now)
	visit(reflect.ValueOf(f.of(builtIn())).Elem(), steps, false, func(b reflect.Value) { v = number(b) })
	return v
}

// number gives a number's value as a float64.
func number(v reflect.Value) float64 {
	switch v.Kind() {
	case reflect.Float64:
		return v.Float()
	case reflect.Int:
		return float64(v.Int())
	case reflect.Bool:
		if v.Bool() {
			return 1
		}
	}
	return 0
}

// sliderEnds gives the ends of a number's slider from its name's unit and
// its built-in value: a share runs from 0 to 1 and an angle to 180; else
// the slider reaches past twice the built-in value, at a round number.
// A place or an upward speed may be below 0.
func sliderEnds(key string, whole bool, b float64) (lo, hi float64) {
	key, _, _ = strings.Cut(key, "[")
	for _, s := range []string{"_share", "_shares", "_shade", "opacity", "_jitter", "_most"} {
		if strings.HasSuffix(key, s) {
			return 0, 1
		}
	}
	if strings.HasSuffix(key, "_degrees") {
		return 0, 180
	}
	least := 1.0
	switch {
	case whole:
		least = 10
	case strings.HasSuffix(key, "_ms"):
		least = 1000
	case strings.HasSuffix(key, "_blocks"):
		least = 2
	case strings.HasSuffix(key, "_blocks_s"):
		least = 10
	case strings.HasSuffix(key, "_s2"):
		least = 50
	case strings.HasSuffix(key, "_degrees_s"):
		least = 720
	case strings.HasSuffix(key, "_turns_s"):
		least = 5
	}
	hi = roundAbove(math.Max(least, 2*math.Abs(b)))
	if b < 0 || key == "at_blocks" || key == "up_blocks_s" {
		lo = -hi
	}
	return lo, hi
}

// roundAbove gives the least of 1, 2 or 5 times a power of ten that is
// not below x.
func roundAbove(x float64) float64 {
	p := math.Pow(10, math.Floor(math.Log10(x)))
	for _, m := range []float64{1, 2, 5, 10} {
		if m*p >= x {
			return m * p
		}
	}
	return 10 * p
}

// cloneFile copies a file's value, sharing no map or list with it.
func cloneFile[T any](v T) T {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // the files hold only numbers, words and lists
	}
	var c T
	if err := json.Unmarshal(b, &c); err != nil {
		panic(err)
	}
	return c
}
