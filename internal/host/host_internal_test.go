package host

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/server"
)

func testServer(t *testing.T) *server.Server {
	t.Helper()
	s, err := server.New(server.Config{Seed: 7, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

type testAddr string

func (a testAddr) Network() string { return "test" }
func (a testAddr) String() string  { return string(a) }

// idleListener has no connections and wakes Accept when it is closed.
type idleListener struct {
	closed chan struct{}
	once   sync.Once
}

func newIdleListener() *idleListener { return &idleListener{closed: make(chan struct{})} }
func (l *idleListener) Accept() (net.Conn, error) {
	<-l.closed
	return nil, net.ErrClosed
}
func (l *idleListener) Close() error   { l.once.Do(func() { close(l.closed) }); return nil }
func (l *idleListener) Addr() net.Addr { return testAddr("idle") }

func TestFailedPeriodicSaveIsRetriedAtShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	failed := make(chan struct{})
	var once sync.Once
	path := filepath.Join(t.TempDir(), "missing", "world.emberkeep")
	s := testServer(t)
	ln := newIdleListener()
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, ln, s, Options{
			SavePath:  path,
			SaveEvery: time.Millisecond,
			Log: func(format string, _ ...any) {
				if strings.Contains(format, "could not be saved") {
					once.Do(func() { close(failed) })
				}
			},
		})
	}()
	select {
	case <-failed:
	case <-time.After(stopWait):
		t.Fatal("the periodic save was not attempted")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Serve hid the failed final save")
		}
	case <-time.After(stopWait):
		t.Fatal("Serve did not stop")
	}
}

// stopWait is how long a test waits for a save that takes the whole world
// (a periodic save's snapshot, the final save at shutdown): a check that it
// happens at all, not how fast. The Keep's caverns (K7) made the world
// bigger, and a busy CI runner took over 1 s for the final save.
const stopWait = 10 * time.Second

// Time passing does not make a world dirty (#400), so it does not cause
// periodic saves. Stopping still saves the current phase rather than leaving
// the world at the phase of the last unrelated save.
func TestShutdownSavesTheTimeOfDayWhenTheWorldIsClean(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	s := testServer(t)
	before := s.Phase()
	if err := s.Snapshot().SaveFile(path); err != nil {
		t.Fatal(err)
	}
	s.Tick(0.5)
	if s.Phase() == before || s.Changed() {
		t.Fatalf("after time passed: phase %g from %g, changed %v", s.Phase(), before, s.Changed())
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Serve(ctx, newIdleListener(), s, Options{SavePath: path}); err != nil {
		t.Fatal(err)
	}
	loaded, err := server.LoadFile(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Phase() != s.Phase() {
		t.Fatalf("stopped at phase %g, saved phase %g", s.Phase(), loaded.Phase())
	}
}

// saveWait is how long the test waits for each save: a deadline, not a
// pause. A save writes the whole world, which takes seconds on a slow
// Windows runner (#293).
const saveWait = 20 * time.Second

func TestFailedPeriodicSaveIsRetriedOnNextTick(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	failed, saved := make(chan struct{}), make(chan struct{})
	var failedOnce, savedOnce sync.Once
	path := filepath.Join(t.TempDir(), "missing", "world.emberkeep")
	s := testServer(t)
	ln := newIdleListener()
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, ln, s, Options{
			SavePath:  path,
			SaveEvery: 10 * time.Millisecond,
			Log: func(format string, _ ...any) {
				switch {
				case strings.Contains(format, "could not be saved"):
					failedOnce.Do(func() { close(failed) })
				case strings.Contains(format, "saved the world"):
					savedOnce.Do(func() { close(saved) })
				}
			},
		})
	}()
	select {
	case <-failed:
	case <-time.After(saveWait):
		t.Fatal("the periodic save was not attempted")
	}
	if err := os.Mkdir(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	select {
	case <-saved:
	case <-time.After(saveWait):
		cancel()
		<-done
		t.Fatal("the failed periodic save was not retried")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(saveWait):
		t.Fatal("Serve did not stop")
	}
}

// closeAcceptListener models Accept having completed at the same instant as
// Close: its first Accept returns a connection after Close, then it reports
// the listener closed.
type closeAcceptListener struct {
	conn       net.Conn
	closed     chan struct{}
	entered    chan struct{}
	acceptDone chan struct{}
	once       sync.Once
	calls      atomic.Int32
}

func (l *closeAcceptListener) Accept() (net.Conn, error) {
	if l.calls.Add(1) == 1 {
		close(l.entered)
		<-l.closed
		return l.conn, nil
	}
	close(l.acceptDone)
	return nil, net.ErrClosed
}
func (l *closeAcceptListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}
func (l *closeAcceptListener) Addr() net.Addr { return testAddr("close-accept") }

func TestAConnectionTakenAsTheServerStops(t *testing.T) {
	t.Run("is waited for", func(t *testing.T) {
		old := runtime.GOMAXPROCS(1)
		defer runtime.GOMAXPROCS(old)
		serverConn, clientConn := net.Pipe()
		defer clientConn.Close()
		ln := &closeAcceptListener{
			conn: serverConn, closed: make(chan struct{}),
			entered: make(chan struct{}), acceptDone: make(chan struct{}),
		}
		ctx, cancel := context.WithCancel(context.Background())
		s := testServer(t)
		done := make(chan error, 1)
		go func() { done <- Serve(ctx, ln, s, Options{}) }()
		<-ln.entered
		cancel()
		returnedEarly := false
		select {
		case <-done:
			returnedEarly = true
			t.Error("Serve returned before a concurrently accepted connection ended")
		case <-time.After(50 * time.Millisecond):
		}
		clientConn.Close()
		if !returnedEarly {
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("Serve did not return after the connection ended")
			}
		}
		<-ln.acceptDone
	})

}
