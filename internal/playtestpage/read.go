package playtestpage

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/journal"
)

// kept is everything the folders keep.
type kept struct {
	folders                          []string
	sessions                         []*session
	marks                            []*mark
	slow                             []journal.Slow
	records, bytesRead, pictureBytes int
	bad                              int // lines that could not be read
}

// session is one time a server ran: from its start to its stop.
type session struct {
	seed         uint32
	missingStart bool
	version      string
	began        time.Time // when its clock was 0, by its computer's clock
	events       []event
	marks        []*mark
	slow         []journal.Slow
}

// event is a line of a world's journal: Head, and one of the others.
type event struct {
	journal.Head
	line any
}

// from gives when it began: a fight's line is written at its end.
func (e event) from() float64 {
	if f, ok := e.line.(journal.Fight); ok {
		return e.T - f.Secs
	}
	return e.T
}

type mark struct {
	journal.Mark
	note    string
	picture template.URL
}

const (
	// mostFile is the largest file read: a journal's own limit and more.
	mostFile    = 4 * journal.MostBytes
	mostLine    = 64 << 10
	mostRecords = 250000
	mostInput   = 128 << 20
	mostImages  = 192 << 20
	// clocksDiffer is how far apart the clocks of two computers may be for a
	// mark to be of a session.
	clocksDiffer = 10 * time.Minute
)

func readFolders(folders []string) (*kept, error) {
	k := &kept{folders: folders}
	for _, dir := range folders {
		var s *session
		for _, name := range []string{journal.Older(journal.WorldFile), journal.WorldFile} {
			err := k.lines(filepath.Join(dir, name), func(event string, line []byte) error { return k.world(&s, event, line) })
			if err != nil {
				return nil, err
			}
		}
		own := map[string]*mark{}
		for _, name := range []string{journal.Older(journal.MarksFile), journal.MarksFile, journal.Older(journal.MomentsFile), journal.MomentsFile} {
			err := k.lines(filepath.Join(dir, name), func(event string, line []byte) error { return k.player(dir, own, event, line) })
			if err != nil {
				return nil, err
			}
		}
	}
	k.join()
	return k, nil
}

// lines gives each line of a file to take. A line that is no JSON, or that
// take refuses, is counted: a crash may have cut one short. No file is no
// error.
func (k *kept) lines(path string, take func(event string, line []byte) error) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		k.bad++
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReaderSize(io.LimitReader(f, mostFile), mostLine)
	for {
		line, err := r.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			k.bad++
			for err == bufio.ErrBufferFull {
				_, err = r.ReadSlice('\n')
			}
			if err == nil {
				continue
			}
			line = nil
		}
		if err != nil && err != io.EOF {
			return err
		}
		if err == io.EOF && len(line) == 0 {
			break
		}
		if line = bytes.TrimSpace(line); len(line) == 0 {
			continue
		}
		k.records++
		k.bytesRead += len(line)
		if k.records > mostRecords || k.bytesRead > mostInput {
			return errors.New("too much journal data for one page")
		}
		var h struct {
			Event string `json:"event"`
		}
		if json.Unmarshal(line, &h) != nil || take(h.Event, line) != nil {
			k.bad++
		}
		if k.pictureBytes > mostImages {
			return errors.New("too many pictures for one page")
		}
	}
	return nil
}

func read[T any](line []byte) (T, error) {
	var v T
	err := json.Unmarshal(line, &v)
	return v, err
}

// world takes a line of a world's journal. now is the session it is of.
func (k *kept) world(now **session, name string, line []byte) error {
	e := event{}
	var err error
	switch name {
	case journal.EventStart, journal.EventStop:
		e.line, err = read[journal.Session](line)
	case journal.EventJoin, journal.EventLeave:
		e.line, err = read[journal.Presence](line)
	case journal.EventFight:
		var fight journal.Fight
		fight, err = read[journal.Fight](line)
		if len(fight.Keepers) > 64 || len(fight.Foes) > 256 {
			return errors.New("oversized fight")
		}
		e.line = fight
	case journal.EventFall:
		e.line, err = read[journal.Fall](line)
	case journal.EventScene:
		e.line, err = read[journal.SceneLine](line)
	case journal.EventXP:
		e.line, err = read[journal.XP](line)
	case journal.EventLoot:
		e.line, err = read[journal.Loot](line)
	case journal.EventQuest:
		e.line, err = read[journal.Quest](line)
	default:
		return nil // of a later version
	}
	if err != nil {
		return err
	}
	if e.Head, err = read[journal.Head](line); err != nil {
		return err
	}
	if *now == nil || name == journal.EventStart {
		*now = &session{missingStart: name != journal.EventStart, began: e.At.Add(-seconds(e.T))}
		if s, ok := e.line.(journal.Session); ok {
			(*now).seed, (*now).version = s.Seed, s.Version
		}
		k.sessions = append(k.sessions, *now)
	}
	(*now).events = append((*now).events, e)
	return nil
}

// seconds is a time in a journal's seconds, which are never more than a year.
func seconds(v float64) time.Duration {
	return time.Duration(math.Max(-3e7, math.Min(v, 3e7)) * float64(time.Second))
}

// player takes a line of a player's own files in dir.
func (k *kept) player(dir string, own map[string]*mark, name string, line []byte) error {
	switch name {
	case journal.EventMark:
		m, err := read[journal.Mark](line)
		if err != nil {
			return err
		}
		if len(m.Near) > 12 || own[m.ID] != nil {
			return errors.New("invalid or duplicate mark")
		}
		item := &mark{Mark: m}
		if m.Picture == journal.PictureName(m.ID) {
			item.picture = picture(dir, m.Picture)
			k.pictureBytes += len(item.picture)
		}
		own[m.ID] = item
		k.marks = append(k.marks, own[m.ID])
	case journal.EventNote:
		n, err := read[journal.Note](line)
		if err != nil {
			return err
		}
		if m := own[n.ID]; m != nil {
			m.note = n.Text
		}
	case journal.EventSlow:
		s, err := read[journal.Slow](line)
		if err != nil {
			return err
		}
		k.slow = append(k.slow, s)
	}
	return nil
}

// picture gives a mark's picture as it goes into the page, or "" if it is
// gone. The name comes from a file somebody may have sent: only a mark's
// picture in the same folder is taken, and only if it is a JPEG.
func picture(dir, name string) template.URL {
	if ok, _ := filepath.Match("mark-*.jpg", name); !ok || strings.ContainsAny(name, `/\`) {
		return ""
	}
	path := filepath.Join(dir, name)
	if at, err := os.Lstat(path); err != nil || !at.Mode().IsRegular() || at.Size() > mostFile {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, mostFile))
	if err != nil || !bytes.HasPrefix(b, []byte{0xff, 0xd8, 0xff}) {
		return ""
	}
	return template.URL("data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b))
}

// join gives each mark and slow moment to the session of the same world whose
// clock fits best. Those of a world whose journal is not here stay behind.
func (k *kept) join() {
	k.marks = slices.DeleteFunc(k.marks, func(m *mark) bool {
		s := k.sessionOf(m.Seed, m.At, m.Server)
		if s != nil {
			s.marks = append(s.marks, m)
		}
		return s != nil
	})
	k.slow = slices.DeleteFunc(k.slow, func(m journal.Slow) bool {
		s := k.sessionOf(m.Seed, m.At, m.Server)
		if s != nil {
			s.slow = append(s.slow, m)
		}
		return s != nil
	})
	slices.SortStableFunc(k.sessions, func(a, b *session) int { return b.began.Compare(a.began) })
}

// sessionOf finds a session of a world. server is its clock at the moment, 0
// if the game did not know it.
func (k *kept) sessionOf(seed uint32, at time.Time, server float64) *session {
	var best *session
	least := clocksDiffer
	for _, s := range k.sessions {
		if s.missingStart || s.seed != seed {
			continue
		}
		off := at.Add(-seconds(server)).Sub(s.began).Abs()
		if server == 0 {
			off = max(0, s.began.Sub(at), at.Sub(s.ended()))
		}
		if off < least {
			best, least = s, off
		}
	}
	return best
}

func (s *session) ended() time.Time { return s.events[len(s.events)-1].At }

// length is how long the server's clock ran.
func (s *session) length() float64 {
	most := 0.0
	for _, e := range s.events {
		most = max(most, e.T)
	}
	return most
}

// clock gives when a moment of a player was, by the server's clock.
func (s *session) clock(at time.Time, server float64) float64 {
	if server != 0 {
		return server
	}
	return at.Sub(s.began).Seconds()
}
