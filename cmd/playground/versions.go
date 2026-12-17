package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Clip versions (#220): -clip slash=path/slash_v2.json plays a clip file
// as a version of slash, beside it, and a -data folder's
// animation/slash_v2.json (holding "action": "slash") is one too. A
// version is a movement of its own name (-motion slash_v2, -compare
// slash_v2); the game never plays one.

// listFlag is a flag that may be given again and again.
type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, " ") }
func (l *listFlag) Set(s string) error { *l = append(*l, s); return nil }

// readClipFlags reads -clip's files, each CLIP=FILE, as versions of their
// clips. A version is named after its file when the file is named as a
// version of the clip (slash_v2.json); otherwise it takes the first free
// name of CLIP_v2, CLIP_v3 and so on, past the names taken (the -data
// folder's versions). It says what each was read as.
func readClipFlags(flags []string, taken map[string]bool) (map[string]*pose.Action, []string, error) {
	out := map[string]*pose.Action{}
	var said []string
	for _, f := range flags {
		clip, file, ok := strings.Cut(f, "=")
		if !ok || clip == "" || file == "" {
			return nil, nil, fmt.Errorf("-clip %q: give CLIP=FILE, for example slash=review/slash_v2.json", f)
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return nil, nil, fmt.Errorf("-clip: %w", err)
		}
		if pose.Clips()[clip] == nil {
			return nil, nil, fmt.Errorf("-clip %s: %s is not a built-in action or stance: only those have versions", f, clip)
		}
		a, err := pose.ReadVersion(file, clip, b)
		if err != nil {
			return nil, nil, fmt.Errorf("-clip: %w", err)
		}
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		if pose.CheckVersionName(clip, name) != nil {
			name = ""
			for n := 2; name == ""; n++ {
				try := fmt.Sprintf("%s_v%d", clip, n)
				if !taken[try] && out[try] == nil && pose.CheckVersionName(clip, try) == nil {
					name = try
				}
			}
		}
		if out[name] != nil || taken[name] {
			return nil, nil, fmt.Errorf("-clip %s: a version called %s is there already", f, name)
		}
		out[name] = a
		said = append(said, fmt.Sprintf("%s plays %s as a version of %s", name, file, clip))
	}
	return out, said, nil
}

// folderVersions names the versions in a -data folder's animation folder,
// so -clip's do not take their names. A folder with a mistake names none:
// opening it says what is wrong.
func folderVersions(data string) map[string]bool {
	taken := map[string]bool{}
	if data == "" {
		return taken
	}
	vs, err := pose.LoadVersions(os.DirFS(filepath.Join(data, "animation")))
	if err != nil {
		return taken
	}
	for n := range vs {
		taken[n] = true
	}
	return taken
}

// useClipFlags reads -clip's files and puts them in use with no -data
// folder; with one, it gives them to the folder to put in use with its
// own. It says what each was read as on the terminal.
func useClipFlags(flags []string, data string) (map[string]*pose.Action, error) {
	if len(flags) == 0 {
		return nil, nil
	}
	vs, said, err := readClipFlags(flags, folderVersions(data))
	if err != nil {
		return nil, err
	}
	for _, s := range said {
		fmt.Println(s)
	}
	if data == "" {
		if err := pose.UseVersions(vs); err != nil {
			return nil, errors.New("-clip: " + err.Error())
		}
	}
	return vs, nil
}
