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
//     left out is not read as 0);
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
	if err := check(doc, reflect.TypeOf(v).Elem(), ""); err != nil {
		return err
	}
	d = json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// check walks a document beside the type it is read into, and checks the
// names of every object that is read into a struct.
func check(doc any, t reflect.Type, at string) error {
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
		var required []string
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "-" || !f.IsExported() {
				continue
			}
			if name == "" {
				name = f.Name
			}
			fields[name] = f
			if !strings.Contains(opts, "omitempty") {
				required = append(required, name)
			}
		}
		// A misspelling first: it is the cause of the field left out.
		for name := range obj {
			if _, ok := fields[name]; !ok {
				return fmt.Errorf("%sunknown field %q", where(at), name)
			}
		}
		for _, name := range required {
			v, there := obj[name]
			if !there {
				return fmt.Errorf("%sno %q", where(at), name)
			}
			if v == nil {
				return fmt.Errorf("%s%q is null", where(at), name)
			}
		}
		for name, v := range obj {
			if err := check(v, fields[name].Type, join(at, name)); err != nil {
				return err
			}
		}
	case reflect.Slice:
		arr, ok := doc.([]any)
		if !ok {
			return nil
		}
		for i, v := range arr {
			if err := check(v, t.Elem(), fmt.Sprintf("%s[%d]", at, i+1)); err != nil {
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
			if err := check(v, t.Elem(), fmt.Sprintf("%s[%d]", at, i+1)); err != nil {
				return err
			}
		}
	case reflect.Map:
		obj, ok := doc.(map[string]any)
		if !ok {
			return nil
		}
		for name, v := range obj {
			if err := check(v, t.Elem(), join(at, name)); err != nil {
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
