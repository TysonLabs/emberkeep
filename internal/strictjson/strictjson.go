// Package strictjson reads a JSON document into a Go value strictly, for
// data files a person edits by hand: a mistake stops the read with a
// message rather than being read as something else. On top of what
// encoding/json checks it refuses:
//
//   - a name written twice in one object (encoding/json keeps the last);
//   - a field name that matches a struct field only without regard to
//     case (encoding/json takes "Hit_ms" for "hit_ms");
//   - a field the struct does not have;
//   - a struct field left out, unless its tag says omitempty (a field
//     left out is not read as 0). Every field left out is named at once
//     (MissingError), so a person fixes a file in one pass;
//   - null for a required field or a Go value that cannot be nil;
//   - the wrong number of values for a fixed-size array;
//   - anything after the document.
package strictjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
)

// Decode reads b into v, which points to a struct, strictly.
func Decode(b []byte, v any) error {
	if err := noTwins(b); err != nil {
		return err
	}
	var doc any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if err := d.Decode(&doc); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("more after the document")
	}
	var missing MissingError
	if err := check(doc, reflect.TypeOf(v).Elem(), "", &missing); err != nil {
		return err
	}
	if len(missing.Fields) > 0 {
		// Missing fields themselves do not make encoding/json fail. Decode
		// into a throwaway value so that a type mistake elsewhere still wins,
		// as every other mistake does, without changing v on an invalid file.
		other := reflect.New(reflect.TypeOf(v).Elem()).Interface()
		d = json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		if err := d.Decode(other); err != nil {
			return err
		}
		return &missing
	}
	d = json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// MissingError names every required field a document leaves out, in the
// order of the type's fields. Decode gives it only when the document has
// no other mistake (a misspelt name, a null, a value of the wrong type):
// that is said first and alone, as a misspelling is the likely cause of a
// field left out. A field inside one that is left out is not
// named again.
//
// Its message has a line for each field, in the form of the other
// messages, for example:
//
//	no "lights"
//	kinds: no "stone"
//
// A reader adds the file's name to the first line only; Lines puts it on
// every line.
type MissingError struct {
	Fields []Missing
}

// Missing is one required field left out: the object it is missing from,
// as a path ("" for the top), and its name.
type Missing struct {
	At, Name string
}

func (e *MissingError) Error() string {
	lines := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		lines[i] = fmt.Sprintf("%sno %q", where(f.At), f.Name)
	}
	return strings.Join(lines, "\n")
}

// Lines gives an error's message a line at a time. For a MissingError
// that a reader wrapped with the file's name ("file: %w"), each line gets
// the name, so that each line says the file and the field.
func Lines(err error) []string {
	msg := err.Error()
	var m *MissingError
	if !errors.As(err, &m) || !strings.HasSuffix(msg, m.Error()) {
		return strings.Split(msg, "\n")
	}
	prefix := strings.TrimSuffix(msg, m.Error())
	lines := strings.Split(m.Error(), "\n")
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return lines
}

// check walks a document beside the type it is read into, and checks the
// names of every object that is read into a struct. It adds each required
// field left out to missing and goes on; any other mistake stops it.
func check(doc any, t reflect.Type, at string, missing *MissingError) error {
	for t.Kind() == reflect.Pointer {
		if doc == nil {
			return nil
		}
		t = t.Elem()
	}
	if doc == nil {
		switch t.Kind() {
		case reflect.Interface, reflect.Map, reflect.Slice:
			return nil
		}
		return fmt.Errorf("%snull is not a %s", where(at), t)
	}
	switch t.Kind() {
	case reflect.Struct:
		obj, ok := doc.(map[string]any)
		if !ok {
			return nil // encoding/json gives the type error
		}
		fields := map[string]reflect.StructField{}
		var order []string // the names in the order of the type's fields
		var required []string
		var collect func(t reflect.Type)
		collect = func(t reflect.Type) {
			for i := 0; i < t.NumField(); i++ {
				f := t.Field(i)
				name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
				if name == "" && f.Anonymous && f.Type.Kind() == reflect.Struct {
					// An embedded struct's fields are the outer one's, as
					// encoding/json reads them.
					collect(f.Type)
					continue
				}
				if name == "-" || !f.IsExported() {
					continue
				}
				if name == "" {
					name = f.Name
				}
				fields[name] = f
				order = append(order, name)
				if !strings.Contains(opts, "omitempty") {
					required = append(required, name)
				}
			}
		}
		collect(t)
		// A misspelling first: it is the cause of the field left out. Sort
		// the names so that two misspellings always report the same one.
		names := make([]string, 0, len(obj))
		for name := range obj {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if _, ok := fields[name]; !ok {
				return fmt.Errorf("%sunknown field %q", where(at), name)
			}
		}
		for _, name := range required {
			v, there := obj[name]
			if !there {
				missing.Fields = append(missing.Fields, Missing{At: at, Name: name})
				continue
			}
			if v == nil {
				return fmt.Errorf("%s%q is null", where(at), name)
			}
		}
		for _, name := range order {
			if v, there := obj[name]; there {
				if err := check(v, fields[name].Type, join(at, name), missing); err != nil {
					return err
				}
			}
		}
	case reflect.Slice:
		arr, ok := doc.([]any)
		if !ok {
			return nil
		}
		for i, v := range arr {
			if err := check(v, t.Elem(), fmt.Sprintf("%s[%d]", at, i+1), missing); err != nil {
				return err
			}
		}
	case reflect.Array:
		arr, ok := doc.([]any)
		if !ok {
			return nil
		}
		if len(arr) != t.Len() {
			return fmt.Errorf("%s: has %d values, want %d", at, len(arr), t.Len())
		}
		for i, v := range arr {
			if err := check(v, t.Elem(), fmt.Sprintf("%s[%d]", at, i+1), missing); err != nil {
				return err
			}
		}
	case reflect.Map:
		obj, ok := doc.(map[string]any)
		if !ok {
			return nil
		}
		names := make([]string, 0, len(obj))
		for name := range obj {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if err := check(obj[name], t.Elem(), join(at, name), missing); err != nil {
				return err
			}
		}
	}
	return nil
}

func join(at, name string) string {
	if at == "" {
		return name
	}
	return at + "." + name
}

func where(at string) string {
	if at == "" {
		return ""
	}
	return at + ": "
}

// noTwins reports an error when an object has the same name twice.
func noTwins(b []byte) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	type frame struct {
		object bool
		names  map[string]bool
		key    bool // the next token in an object is a name
	}
	var stack []*frame
	for {
		t, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if n := len(stack); n > 0 && stack[n-1].object && stack[n-1].key {
			if name, ok := t.(string); ok {
				top := stack[n-1]
				if top.names[name] {
					return fmt.Errorf("%q is written twice in one object", name)
				}
				top.names[name], top.key = true, false
				continue
			}
		}
		switch t {
		case json.Delim('{'):
			stack = append(stack, &frame{object: true, names: map[string]bool{}, key: true})
			continue
		case json.Delim('['):
			stack = append(stack, &frame{})
			continue
		case json.Delim('}'), json.Delim(']'):
			stack = stack[:len(stack)-1]
		}
		if n := len(stack); n > 0 && stack[n-1].object {
			stack[n-1].key = true // a value ended; a name comes next
		}
	}
}
