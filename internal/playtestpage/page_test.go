package playtestpage

import (
	"bytes"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/journal"
)

var evening = time.Date(2026, 12, 25, 19, 0, 0, 0, time.UTC)

const nasty = `<script>alert("x")</script>`

// sample writes the folder of a world and that of a player, whose clock is 3
// minutes ahead of the server's.
func sample(t *testing.T) (world, player string) {
	t.Helper()
	world, player = filepath.Join(t.TempDir(), "world"), filepath.Join(t.TempDir(), "Emberkeep")
	out := journal.Open(filepath.Join(world, journal.Folder, journal.WorldFile), t.Logf)
	head := func(event string, at float64) journal.Head {
		return journal.Head{Event: event, At: evening.Add(seconds(at)), T: at}
	}
	bob := journal.Who{Keeper: "Bob" + nasty, Level: 1, Weapon: "bow", WeaponLevel: 1}
	troll := []journal.Foe{{Name: "Crag Troll", Level: 5, Count: 1, Beaten: 1, Health: 900, Attacks: 14, Landed: 1}}
	fight := func(at, secs float64, end string, took int) journal.Fight {
		return journal.Fight{Head: head(journal.EventFight, at), Where: journal.Where{Place: "the Goblin Crags"}, Secs: secs, End: end, Foes: troll,
			Keepers: []journal.Fighter{{Who: bob, Gave: 900, Took: took, Lowest: 100 - took, Most: 100, Hits: 60, Dodges: 3, Away: 9.3, Above: 3.1, Skills: map[string]int{"basic_attack": 60}}}}
	}
	scene := journal.Scene{ID: "crystal_troll", Name: "The crystal troll", Level: 1, Weapon: "bow", Ask: []string{"Was it fair?"}}
	for _, v := range []any{
		journal.Session{Head: head(journal.EventStart, 0), Seed: 7, Version: "2.8.0", Capacity: 12},
		journal.Presence{Head: head(journal.EventJoin, 0), Who: bob},
		journal.Quest{Head: head(journal.EventQuest, 0), Who: bob, Quest: "grand_tour", Step: "t_order", Act: journal.QuestOn},
		journal.SceneLine{Head: head(journal.EventScene, 1), Who: bob, Scene: scene},
		journal.SceneLine{Head: head(journal.EventScene, 2), Who: bob, Scene: scene}, // nothing happened in the first: one try
		journal.Fall{Head: head(journal.EventFall, 100), Who: bob, Where: journal.Where{Place: "the Goblin Crags"}, By: "Crag Troll", ByLevel: 5, Harm: 40},
		fight(100, 20, journal.EndFell, 100),
		journal.XP{Head: head(journal.EventXP, 700), Who: bob, Place: "the Goblin Crags", XP: 600, For: "enemy"},
		fight(700, 200, journal.EndWon, 20), // it began at 500
		journal.Quest{Head: head(journal.EventQuest, 750), Who: bob, Quest: "grand_tour", Step: "t_order", Act: journal.QuestShow},
		journal.Loot{Head: head(journal.EventLoot, 760), Who: bob, Items: []string{"3 essence"}},
		journal.Quest{Head: head(journal.EventQuest, 800), Who: bob, Quest: "grand_tour", Step: "t_carry", Act: journal.QuestStep},
		journal.Fight{Head: head(journal.EventFight, 790), Where: journal.Where{Place: "the Goblin Crags"}, Secs: 25, End: journal.EndLeft,
			Keepers: []journal.Fighter{{Who: bob, Hits: 5, Most: 100, Lowest: 100}}, Foes: []journal.Foe{{Name: "Crag Troll", Level: 6, Count: 1, Health: 900, Left: 800}}},
		journal.Session{Head: head(journal.EventStop, 1200)},
	} {
		out.Line(v)
	}
	out.Close(10 * time.Second)

	mine := journal.Open(filepath.Join(player, journal.Folder, journal.MarksFile), t.Logf)
	press := evening.Add(705*time.Second + 3*time.Minute)
	id := journal.MarkID(press)
	mine.Line(journal.Mark{Event: journal.EventMark, ID: id, At: press, Seed: 7, Server: 705, Keeper: "Bob", Place: "the Goblin Crags", Level: 1, Weapon: "bow",
		Health: 80, Most: 100, Picture: journal.PictureName(id), Near: []journal.Near{{Name: "Crag Troll", Level: 5, Most: 900, Away: 9}}})
	mine.Picture(journal.PictureName(id), image.NewRGBA(image.Rect(0, 0, 16, 9)))
	mine.Line(journal.Note{Event: journal.EventNote, ID: id, At: press, Text: nasty + " how was that possible?"})
	mine.Line(journal.Mark{Event: journal.EventMark, ID: "other", At: press, Seed: 8, Keeper: "Bob", Picture: "../../secret.jpg"})
	mine.Close(10 * time.Second)
	slow := journal.Open(filepath.Join(player, journal.Folder, journal.MomentsFile), t.Logf)
	slow.Line(journal.Slow{Event: journal.EventSlow, At: press, Seed: 7, Server: 300, Keeper: "Bob", Place: "the Bubbling Bog", Secs: 5, FPS: 18, WorstMS: 240})
	slow.Close(10 * time.Second)
	return world, player
}

func pageOf(t *testing.T, folders ...string) string {
	t.Helper()
	to := filepath.Join(t.TempDir(), "page.html")
	var said bytes.Buffer
	if err := Run(append([]string{"-o", to}, folders...), "", evening.Add(time.Hour), strings.NewReader(""), &said); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(to)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestThePageOfAnEvening(t *testing.T) {
	world, player := sample(t)
	p := pageOf(t, world, player)
	for _, want := range []string{
		"Crag Troll, level 5 beaten in 3:20 at 8:20, the Goblin Crags.", // how a level 1 keeper beat the troll
		"dodged 3 times and blocked 0, and stood 9.3 away, 3.1 above",   //
		"It made 14 attacks, and 1 hit.",
		"<th>Attacks made</th><th>Attacks that hit</th>",
		"The creatures never attacked: Bob&lt;script&gt;",                                       //
		"<td>1</td><td>bow</td><td>Crag Troll, level 5</td><td>2</td><td>1</td>",                // both fights in one row
		"<td>1800</td><td>600",                                                                  // 600 XP in 20 minutes
		"<td>grand tour</td><td>t order</td><td>13:20</td><td>the answer</td>",                  // the step that was open for long
		"<td>the Bubbling Bog</td><td>Bob</td><td>1</td><td>18</td><td>240 ms</td>",             //
		`src="data:image/jpeg;base64,`,                                                          //
		"how was that possible?",                                                                //
		"got 600 XP for enemy",                                                                  // just before the mark
		"<td>1:40</td><td>Bob&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;</td><td>6:40</td>", // quiet from the fall to the next fight
		"<td>The crystal troll</td><td>1</td><td>bow</td><td>1</td><td>1 of 3</td><td>1</td><td>1:22</td><td><p>Was it fair?</p>",
		"Worlds whose journal is not here",
		"The picture is gone.",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the page has no %q", want)
		}
	}
	if strings.Contains(p, "<script") {
		t.Error("what a player typed is not escaped")
	}
	quiet := p[strings.Index(p, "Quiet stretches"):strings.Index(p, "Slow places")]
	if n := strings.Count(quiet, "<td>6:40</td>"); n != 2 || strings.Count(quiet, "<tr><td>") != 2 { // none in the long fight
		t.Errorf("%d quiet stretches of 6:40, want 2 and no other: %s", n, quiet)
	}
	if strings.Contains(p, "http://") || strings.Contains(p, "https://") {
		t.Error("the page asks for something from elsewhere")
	}
}

// A clock that is wrong by more is not guessed about, and nor is a world with
// another seed.
func TestAMarkIsOfTheSessionWhoseClockFits(t *testing.T) {
	first := &session{seed: 7, began: evening, events: []event{{Head: journal.Head{At: evening.Add(time.Hour)}}}}
	second := &session{seed: 7, began: evening.Add(2 * time.Hour), events: []event{{Head: journal.Head{At: evening.Add(3 * time.Hour)}}}}
	k := &kept{sessions: []*session{first, second}}
	for _, c := range []struct {
		seed   uint32
		at     time.Duration
		server float64
		want   *session
	}{
		{7, 30 * time.Minute, 1800, first},
		{7, 153 * time.Minute, 1800, second},
		{7, 153 * time.Minute, 0, second},
		{7, 90 * time.Minute, 1800, nil},
		{7, 90 * time.Minute, 0, nil},
		{8, 30 * time.Minute, 1800, nil},
	} {
		if got := k.sessionOf(c.seed, evening.Add(c.at), c.server); got != c.want {
			t.Errorf("seed %d after %s: %p, want %p", c.seed, c.at, got, c.want)
		}
	}
}

func TestLinesThatCannotBeReadAreLeftOut(t *testing.T) {
	world, _ := sample(t)
	path := filepath.Join(world, journal.Folder, journal.WorldFile)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("{\"event\":\"fight\",\"secs\":\"long\"}\n{\"event\":\"of a later version\"}\n{\"event\":\"fi")
	f.Close()
	if p := pageOf(t, world); !strings.Contains(p, "2 lines could not be read") {
		t.Error("the page does not count the two bad lines")
	}
}

func TestOnlyAMarksOwnPictureIsTaken(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil)
	os.WriteFile(filepath.Join(dir, "mark-1.jpg"), b.Bytes(), 0o600)
	os.WriteFile(filepath.Join(dir, "mark-2.jpg"), []byte("a secret"), 0o600)
	os.WriteFile(filepath.Join(dir, "other.jpg"), b.Bytes(), 0o600)
	os.Symlink(filepath.Join(dir, "other.jpg"), filepath.Join(dir, "mark-3.jpg"))
	for name, want := range map[string]bool{"mark-1.jpg": true, "mark-2.jpg": false, "mark-3.jpg": false, "mark-4.jpg": false, "other.jpg": false, "mark-/../other.jpg": false, "": false} {
		if got := picture(dir, name) != ""; got != want {
			t.Errorf("%q: %v, want %v", name, got, want)
		}
	}
}

func TestDeleteAsksAndTakesOnlyItsOwnFiles(t *testing.T) {
	_, player := sample(t)
	dir := filepath.Join(player, journal.Folder)
	mine := filepath.Join(dir, "letter.txt")
	os.WriteFile(mine, nil, 0o600)
	var said bytes.Buffer
	if err := Run([]string{"-delete", player}, "", evening, strings.NewReader("no\n"), &said); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, journal.MarksFile)); err != nil {
		t.Fatal("deleted without a yes")
	}
	if err := Run([]string{"-delete", player}, "", evening, strings.NewReader("yes\n"), &said); err != nil {
		t.Fatal(err)
	}
	left, _ := os.ReadDir(dir)
	if len(left) != 1 || left[0].Name() != "letter.txt" {
		t.Errorf("left are %v", left)
	}
}

func TestThisComputersFolders(t *testing.T) {
	home := t.TempDir()
	if err := Run(nil, home, evening, nil, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "Playtest marks") {
		t.Errorf("with nothing kept: %v", err)
	}
	want := []string{home, filepath.Join(home, "world"), filepath.Join(home, "worlds", "w2", "world")}
	os.MkdirAll(want[2], 0o755)
	got := ownFolders(home)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("the folders are %v", got)
	}
}

func TestDeletePreservesForeignPicturesAndDirectories(t *testing.T) {
	_, player := sample(t)
	dir := filepath.Join(player, journal.Folder)
	foreign := filepath.Join(dir, "mark-family.jpg")
	if err := os.WriteFile(foreign, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, journal.WorldFile), 0700); err != nil {
		t.Fatal(err)
	}
	if err := deleteAll([]string{dir}, strings.NewReader("yes\n"), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 2 {
		t.Fatal(left)
	}
}

type replaceOnYes struct{ path string }

func (r replaceOnYes) Read(b []byte) (int, error) {
	if err := os.Rename(r.path, r.path+".previous"); err != nil {
		return 0, err
	}
	if err := os.WriteFile(r.path, []byte("new session"), 0600); err != nil {
		return 0, err
	}
	return copy(b, "yes\n"), nil
}

func TestDeleteChecksAfterConfirmation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, journal.WorldFile)
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := deleteAll([]string{dir}, replaceOnYes{path}, &bytes.Buffer{}); err == nil {
		t.Fatal("deleted the replacement")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestPageSkipsOversizedLinesAndRepeatedPictures(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, journal.MarksFile)
	line := "{\"event\":\"mark\",\"id\":\"one\",\"picture\":\"mark-one.jpg\"}\n"
	if err := os.WriteFile(path, []byte("{\"event\":\"mark\",\"id\":\""+strings.Repeat("x", mostLine)+"\"}\n"+line+line), 0600); err != nil {
		t.Fatal(err)
	}
	k, err := readFolders([]string{dir})
	if err != nil || k.bad != 2 || len(k.marks) != 1 {
		t.Fatalf("read %+v, %v", k, err)
	}
	k.pictureBytes = mostImages
	if err := os.WriteFile(filepath.Join(dir, "mark-one.jpg"), []byte{255, 216, 255}, 0600); err != nil {
		t.Fatal(err)
	}
	if err := k.lines(path, func(event string, line []byte) error { return k.player(dir, map[string]*mark{}, event, line) }); err == nil {
		t.Fatal("no total picture limit")
	}
}

func TestPageDoesNotFollowLinkedJournals(t *testing.T) {
	world, player := sample(t)
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(world, journal.Folder), filepath.Join(dir, journal.Folder)); err != nil {
		t.Skip(err)
	}
	if _, ok := playtestFolder(dir); ok {
		t.Fatal("followed linked folder")
	}
	if err := os.Symlink(filepath.Join(world, journal.Folder, journal.WorldFile), filepath.Join(player, journal.Folder, journal.WorldFile)); err != nil {
		t.Fatal(err)
	}
	if p := pageOf(t, player); strings.Contains(p, "got 600 XP") {
		t.Fatal("included another world's journal")
	}
}

func TestPageKeepsOnlySixPriorJournalLines(t *testing.T) {
	s := &session{marks: []*mark{{Mark: journal.Mark{Server: 10}}}}
	for i := range 8 {
		s.events = append(s.events, event{Head: journal.Head{T: float64(i)}, line: journal.XP{XP: i}})
	}
	before := s.part().Marks[0].Before
	if len(before) != 6 || before[0].t != 2 || before[5].t != 7 {
		t.Fatal(before)
	}
}

func TestPageRecognizesZeroSeedStart(t *testing.T) {
	k := new(kept)
	var s *session
	if err := k.world(&s, journal.EventStart, []byte(`{"event":"start"}`)); err != nil {
		t.Fatal(err)
	}
	if s.part().Lost {
		t.Fatal("seed 0 reported as a missing start")
	}
}
