// Package journal keeps the playtest journal (#622, docs/playtest-journal.md):
// one JSON line for each thing that happened, and the marks a player made.
//
// It is written by a goroutine of its own. Whoever writes never waits for
// the disk: when the disk cannot keep up, or cannot be written at all, lines
// are left out and counted, and the game goes on.
package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// Folder is the folder of a journal, in a world's folder or in the
	// player's own Emberkeep folder.
	Folder = "playtest"
	// ServerEnv is the environment variable that has a server keep the
	// journal of its world: "1" for on. A launcher sets it, as an older
	// server does not start with a flag it does not know.
	ServerEnv = "EMBERKEEP_PLAYTEST"
	// MostBytes is how large a journal file gets. It then becomes the older
	// one, and the older one from before is gone.
	MostBytes = 8 << 20
	// MostPictures is how many pictures are kept. The oldest go first; what
	// was written with them stays.
	MostPictures = 300

	// waiting is how many lines wait for the disk, and waitingPictures how
	// many pictures: one of a large screen is 30 MB until it is written.
	waiting         = 512
	waitingPictures = 4
	pictureWide     = 1600
	pictureQuality  = 82
)

// Writer writes one journal file and the pictures beside it. A nil Writer
// takes everything and keeps nothing.
type Writer struct {
	path string
	most int64
	say  func(format string, args ...any)

	mu       sync.Mutex // guards closed, and the sends against the close
	closed   bool
	jobs     chan job
	pictures chan struct{} // a place for each picture that waits
	done     chan struct{}
	lost     atomic.Int64

	// The goroutine's own.
	file *os.File
	size int64
	told bool
}

// job is a line, or a picture with the name of its file.
type job struct {
	line    []byte
	picture image.Image
	name    string
}

// Open starts a writer of the file at path, whose folder is made when the
// first line is written. say gets one line when the disk refuses.
func Open(path string, say func(format string, args ...any)) *Writer {
	return open(path, MostBytes, say)
}

func open(path string, most int64, say func(format string, args ...any)) *Writer {
	w := &Writer{path: path, most: most, say: say, jobs: make(chan job, waiting), pictures: make(chan struct{}, waitingPictures), done: make(chan struct{})}
	go w.run()
	return w
}

// Line writes v as one line. It does not wait, and v may change afterwards.
func (w *Writer) Line(v any) {
	if w == nil {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		w.lost.Add(1)
		return
	}
	w.send(job{line: append(b, '\n')})
}

// Picture writes a picture beside the journal, as a JPEG file called name.
// It does not wait. The picture must not change afterwards.
func (w *Writer) Picture(name string, m image.Image) {
	if w == nil {
		return
	}
	select {
	case w.pictures <- struct{}{}:
	default:
		w.lost.Add(1)
		return
	}
	if !w.send(job{picture: m, name: name}) {
		<-w.pictures
	}
}

func (w *Writer) send(j job) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.closed {
		select {
		case w.jobs <- j:
			return true
		default:
		}
	}
	w.lost.Add(1)
	return false
}

// Lost gives how many lines and pictures were not kept.
func (w *Writer) Lost() int64 {
	if w == nil {
		return 0
	}
	return w.lost.Load()
}

// Close writes what waits, for at most the time given: a disk that does not
// answer does not keep a game from closing.
func (w *Writer) Close(most time.Duration) {
	if w == nil {
		return
	}
	w.mu.Lock()
	if !w.closed {
		w.closed = true
		close(w.jobs)
	}
	w.mu.Unlock()
	late := time.NewTimer(most)
	defer late.Stop()
	select {
	case <-w.done:
	case <-late.C:
	}
}

func (w *Writer) run() {
	defer close(w.done)
	for j := range w.jobs {
		var err error
		if j.picture != nil {
			err = w.keep(j.name, j.picture)
			<-w.pictures
		} else {
			err = w.write(j.line)
		}
		if err != nil {
			w.lost.Add(1)
			if !w.told && w.say != nil {
				w.told = true
				w.say("the playtest journal cannot be written: %v", err)
			}
		}
	}
	if w.file != nil {
		w.file.Close()
	}
}

// Older gives the file a full journal becomes.
func Older(path string) string {
	return strings.TrimSuffix(path, ".jsonl") + ".older.jsonl"
}

func (w *Writer) write(line []byte) error {
	if w.file != nil && w.size+int64(len(line)) > w.most {
		w.file.Close()
		w.file = nil
		if err := os.Rename(w.path, Older(w.path)); err != nil {
			return err // and it is tried again with the next line
		}
	}
	if w.file == nil {
		if err := w.openFile(); err != nil {
			return err
		}
		if w.size+int64(len(line)) > w.most && w.size > 0 {
			return w.write(line) // it was full from the last time
		}
	}
	n, err := w.file.Write(line)
	w.size += int64(n)
	if err != nil {
		w.file.Close() // the next line starts afresh, after what is there
		w.file = nil
	}
	return err
}

// openFile opens the file to go on at its end. A line cut short by a crash
// or a full disk is ended first, so that the next one is whole.
func (w *Writer) openFile() error {
	if err := os.MkdirAll(filepath.Dir(w.path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(w.path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err == nil && size > 0 {
		last := make([]byte, 1)
		if _, err = f.ReadAt(last, size-1); err == nil && last[0] != '\n' {
			_, err = f.Write([]byte{'\n'})
			size++
		}
	}
	if err != nil {
		f.Close()
		return err
	}
	w.file, w.size = f, size
	return nil
}

// keep writes a picture, and takes away the oldest over the most there may be.
func (w *Writer) keep(name string, m image.Image) error {
	if name == "" || name != filepath.Base(name) {
		return errors.New("a picture's name is a plain file name")
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, Smaller(m, pictureWide), &jpeg.Options{Quality: pictureQuality}); err != nil {
		return err
	}
	dir := filepath.Dir(w.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path+".new", b.Bytes(), 0o600); err != nil {
		os.Remove(path + ".new")
		return err
	}
	if err := os.Rename(path+".new", path); err != nil {
		os.Remove(path + ".new")
		return err
	}
	return prune(dir, MostPictures)
}

// Pictures lists only regular screenshots with the timestamp format of MarkID.
func Pictures(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		name := entry.Name()
		at, err := time.Parse("mark-20060102-150405.000.jpg", name)
		if err == nil && name == PictureName(MarkID(at)) && entry.Type().IsRegular() {
			paths = append(paths, filepath.Join(dir, name))
		}
	}
	return paths, nil
}

// prune takes away the oldest pictures of dir over most. Their names start
// with when they were made.
func prune(dir string, most int) error {
	files, err := Pictures(dir)
	if err != nil {
		return err
	}
	return prunePictures(files, most, os.Remove)
}

func prunePictures(files []string, most int, remove func(string) error) error {
	var firstErr error
	excess := len(files) - most
	for _, path := range files { // ReadDir gave the oldest first
		if excess <= 0 {
			break
		}
		if err := remove(path); err != nil && !os.IsNotExist(err) {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		excess--
	}
	return firstErr
}

// Smaller gives m at most wide pixels wide, with the nearest pixel's colour.
func Smaller(m image.Image, wide int) image.Image {
	b := m.Bounds()
	if b.Dx() <= wide || b.Dy() == 0 {
		return m
	}
	tall := max(1, b.Dy()*wide/b.Dx())
	out := image.NewRGBA(image.Rect(0, 0, wide, tall))
	for y := range tall {
		for x := range wide {
			out.Set(x, y, m.At(b.Min.X+(2*x+1)*b.Dx()/(2*wide), b.Min.Y+(2*y+1)*b.Dy()/(2*tall)))
		}
	}
	return out
}
