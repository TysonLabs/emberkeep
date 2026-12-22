package keep

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

// Finds is what of the Keep's secrets is a keeper's own (part K8): the
// keys they carry and the hidden rooms they have found, each list of ids
// in order, each id once. The server keeps it in their saved character.
type Finds struct {
	Keys  []string
	Found []string
}

// add gives the list with id in its place, and whether it is new.
func add(l []string, id string) ([]string, bool) {
	i, ok := slices.BinarySearch(l, id)
	if ok {
		return l, false
	}
	return slices.Insert(slices.Clone(l), i, id), true
}

// Has says whether the keeper carries the key.
func (f Finds) Has(key string) bool {
	_, ok := slices.BinarySearch(f.Keys, key)
	return ok
}

// HasFound says whether the keeper has found the room.
func (f Finds) HasFound(room string) bool {
	_, ok := slices.BinarySearch(f.Found, room)
	return ok
}

// Take gives the finds with the key carried, and whether it is new.
func (f Finds) Take(key string) (Finds, bool) {
	l, ok := add(f.Keys, key)
	f.Keys = l
	return f, ok
}

// Find gives the finds with the room found, and whether it is new.
func (f Finds) Find(room string) (Finds, bool) {
	l, ok := add(f.Found, room)
	f.Found = l
	return f, ok
}

// Keep gives the finds with only the ids that are still the plan's: a key
// or a room the plan no longer has is forgotten.
func (f Finds) Keep(key, room func(id string) bool) Finds {
	return Finds{Keys: kept(f.Keys, key), Found: kept(f.Found, room)}
}

func kept(l []string, ok func(string) bool) []string {
	var out []string
	for _, id := range l {
		if ok(id) {
			out = append(out, id)
		}
	}
	return out
}

// findsForm is the form of a record Append writes.
const findsForm = 1

// Append adds the finds as a record, for the saved world and the wire:
//
//	the form, then the keys and then the rooms found, each list as how
//	many, then each id as its length and its bytes
//
// Numbers are unsigned varints.
func (f Finds) Append(dst []byte) []byte {
	dst = binary.AppendUvarint(dst, findsForm)
	return AppendIDs(AppendIDs(dst, f.Keys), f.Found)
}

// AppendIDs adds a list of secrets' ids: how many, then each as its length
// and its bytes.
func AppendIDs(dst []byte, l []string) []byte {
	dst = binary.AppendUvarint(dst, uint64(len(l)))
	for _, id := range l {
		dst = append(binary.AppendUvarint(dst, uint64(len(id))), id...)
	}
	return dst
}

// ErrRecord is wrapped by every error about a record's bytes.
var ErrRecord = errors.New("keep: not a record of finds")

// ReadIDs reads a list AppendIDs wrote, and gives what is after it. It
// trusts nothing: a list over MaxSecrets, an id that is not one, ids out
// of order or twice, and a short list are refused.
func ReadIDs(b []byte) ([]string, []byte, error) {
	n, k := binary.Uvarint(b)
	if k <= 0 || n > MaxSecrets {
		return nil, b, fmt.Errorf("%w: a list is missing or longer than %d", ErrRecord, MaxSecrets)
	}
	b = b[k:]
	var l []string
	for range n {
		size, k := binary.Uvarint(b)
		if k <= 0 || size > MaxSecretID || uint64(len(b)-k) < size {
			return nil, b, fmt.Errorf("%w: an id is missing or too long", ErrRecord)
		}
		id := string(b[k : k+int(size)])
		b = b[k+int(size):]
		if !SecretIDOK(id) || len(l) > 0 && l[len(l)-1] >= id {
			return nil, b, fmt.Errorf("%w: %q is not an id, or is out of order", ErrRecord, id)
		}
		l = append(l, id)
	}
	return l, b, nil
}

// ReadFinds reads a record Append wrote, and gives what is after it.
func ReadFinds(b []byte) (Finds, []byte, error) {
	form, k := binary.Uvarint(b)
	if k <= 0 || form != findsForm {
		return Finds{}, b, fmt.Errorf("%w: the form is missing or not %d", ErrRecord, findsForm)
	}
	var f Finds
	var err error
	if f.Keys, b, err = ReadIDs(b[k:]); err != nil {
		return Finds{}, b, err
	}
	if f.Found, b, err = ReadIDs(b); err != nil {
		return Finds{}, b, err
	}
	return f, b, nil
}
