package prefs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestTheRestOfTheFileIsLeftAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	was := `{"reduced_motion":true,"third_person":true,"detail":"low","later":{"a":[1,2]},"sound":{"off":true,"overall":30,"music":55,"new_part":7}}`
	if err := os.WriteFile(path, []byte(was), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != (Prefs{Volume: 0, Size: Auto}) {
		t.Fatalf("sound that is off: %+v", got)
	}
	if err := SetVolume(path, 65); err != nil {
		t.Fatal(err)
	}
	if err := SetSize(path, Large); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != (Prefs{Volume: 65, Size: Large}) {
		t.Fatalf("after the changes: %+v", got)
	}
	var got, want map[string]any
	b, _ := os.ReadFile(path)
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	json.Unmarshal([]byte(`{"reduced_motion":true,"third_person":true,"detail":"low","later":{"a":[1,2]},"ui_size":"large","sound":{"overall":65,"music":55,"new_part":7}}`), &want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the file is\n%v, want\n%v", got, want)
	}
	if err := SetSize(path, Auto); err != nil || Load(path).Size != Auto {
		t.Errorf("Auto was not kept: %v", err)
	}
}

func TestAFileThatIsMissingOrBroken(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new", File)
	if got := Load(path); got != (Prefs{Volume: VolumeStart, Size: Auto}) {
		t.Fatalf("no file: %+v", got)
	}
	if err := SetVolume(path, 0); err != nil || Load(path).Volume != 0 {
		t.Fatalf("the first choice was not kept: %v", err)
	}
	broken := filepath.Join(dir, File)
	os.WriteFile(broken, []byte(`{"third_person":tr`), 0o644)
	if SetVolume(broken, 10) == nil {
		t.Error("a broken file was written over")
	}
	if b, _ := os.ReadFile(broken); string(b) != `{"third_person":tr` {
		t.Errorf("the broken file is now %q", b)
	}
}
