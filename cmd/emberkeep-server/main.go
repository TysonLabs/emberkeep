// emberkeep-server hosts a world for a family or a group of friends. It
// has no window: it runs on any computer, and the players' games connect
// to it.
//
//	emberkeep-server                       # a world in this folder, 12 places, port 27400
//	emberkeep-server -dir ~/emberkeep -capacity 6 -password hearth
//
// Stop it with Ctrl-C. It saves the world before it ends.
package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/logfile"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/version"
)

// worldFile is the name of the saved world in the server's folder.
const worldFile = "world.emberkeep"

// PasswordEnv is the environment variable a password may be given in, so
// that it is not in the command line for other users of the computer to
// see.
const PasswordEnv = host.PasswordEnv

// open loads the world in a folder, or makes a new one there.
func open(dir string, seed uint, capacity int, logf func(string, ...any)) (*server.Server, string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, "", err
	}
	path := filepath.Join(dir, worldFile)
	began := time.Now()
	s, err := server.LoadFile(path, capacity)
	switch {
	case err == nil:
		logf("loaded the world in %s: %d places (%v)", path, s.Capacity(), time.Since(began).Round(time.Millisecond))
		if form := s.UpgradedFrom(); form != 0 {
			logf("the world was saved in form %d and is upgraded to form %d; the file as it was is kept as %s", form, server.SaveForm, server.OldFormBackup(path, form))
		}
		return s, path, nil
	case errors.Is(err, server.ErrNewWorld):
		// Never write over a world a newer Emberkeep saved: it would lose
		// what that version keeps.
		return nil, "", fmt.Errorf("%s was saved by a newer Emberkeep, and this one cannot open it: %w.\nUpdate Emberkeep (the launcher gets the newest), then start the server again. The world is left as it is", path, err)
	case errors.Is(err, server.ErrOldWorld):
		// Never make a new world over an old one: the host moves it away.
		// The launcher shows the last line, and at most 200 letters of it.
		return nil, "", fmt.Errorf("%s was made by an older Emberkeep, before the world was built in fine detail, and this one cannot open it.\nWith no launcher: move %s and %s.bak out of %s and start the server again.\nThis world is from an older Emberkeep and does not open in this one. It is safe, just as you left it. To play, open Worlds and make a New world", path, worldFile, worldFile, dir)
	case !errors.Is(err, fs.ErrNotExist):
		// Never make a new world over one that cannot be read.
		return nil, "", fmt.Errorf("%s cannot be loaded: %w\nThe file from the save before is %s.bak", path, err, path)
	}
	// A save that stopped between its two steps leaves the world only as
	// the file from before. A new world must not be made over that.
	if _, err := os.Stat(path + ".bak"); err == nil {
		return nil, "", fmt.Errorf("%s is not there, but %s.bak is: a save was stopped half way.\nRename the .bak file to %s and start again", path, path, worldFile)
	}
	if seed == 0 {
		var b [4]byte
		if _, err := rand.Read(b[:]); err != nil {
			return nil, "", err
		}
		seed = uint(binary.LittleEndian.Uint32(b[:]) | 1)
	}
	if seed > 1<<32-1 {
		return nil, "", errors.New("-seed must fit in 32 bits")
	}
	s, err = server.New(server.Config{Seed: uint32(seed), Capacity: capacity})
	if err != nil {
		return nil, "", err
	}
	logf("made a new world with seed %d: %d places (%v)", seed, s.Capacity(), time.Since(began).Round(time.Millisecond))
	return s, path, nil
}

// addresses lists the addresses of this computer that players on the same
// network can connect to.
func addresses(port int) []string {
	var out []string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
			out = append(out, net.JoinHostPort(n.IP.String(), fmt.Sprint(port)))
		}
	}
	return out
}

// journalTime is how long a server that stops waits for the last lines of
// its playtest journal.
const journalTime = 3 * time.Second

func run() error {
	dir := flag.String("dir", ".", "the folder the world is saved in")
	addr := flag.String("addr", fmt.Sprintf(":%d", host.DefaultPort), "the address to listen on")
	capacity := flag.Int("capacity", 0, "how many players may have land, from 1 to 18 (default: as the saved world has, or 12 for a new one)")
	seed := flag.Uint("seed", 0, "the seed of a new world (default: one picked at random)")
	password := flag.String("password", "", "a password every player must give (or set "+PasswordEnv+")")
	every := flag.Duration("save-every", time.Minute, "how often the world is saved if it has changed")
	logTo := flag.String("log", "", "the file to keep the log in as well as printing it, or none (default: "+logfile.ServerEnv+", then logs/server.log in the world's folder)")
	dayMinutes := flag.Float64("day-minutes", 0, fmt.Sprintf("how long a whole day and night takes on the land, in real minutes, from %d to %d (default %g; the night is about a quarter of it)", daytime.MinDayMinutes, daytime.MaxDayMinutes, daytime.Built().DayMinutes))
	leash := flag.Bool("stop-with-stdin", false, "save and stop when standard input ends: for a program that starts the server and must be able to stop it on any system")
	playtest := flag.Bool("playtest", os.Getenv(journal.ServerEnv) == "1", "keep a playtest journal of fights, falls, XP, loot and quests in the folder playtest of the world's folder: see docs/playtest-journal.md (or set "+journal.ServerEnv+"=1)")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flag.Arg(0))
	}
	if *password == "" {
		*password = os.Getenv(PasswordEnv)
	}
	if *every < time.Second {
		return errors.New("-save-every must be a second or more")
	}
	// The log is printed, and kept in a file too: what a server said
	// before it stopped can then be read afterwards.
	var out io.Writer = os.Stdout
	if path := logfile.Path(*logTo, logfile.ServerEnv, filepath.Join(logfile.Dir(*dir), "server.log")); path != "" {
		kept, err := logfile.Open(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "emberkeep-server: no log file is kept:", err)
		} else {
			defer kept.Close()
			kept.Crashes()
			out = io.MultiWriter(os.Stdout, kept)
		}
	}
	logger := log.New(out, "", log.LstdFlags)
	logger.Printf("emberkeep-server %s, protocol %d, on %s %s with %d cores, process %d", version.Version, proto.Version, runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), os.Getpid())

	s, path, err := open(*dir, *seed, *capacity, logger.Printf)
	if err != nil {
		return err
	}
	if err := s.SetDayMinutes(*dayMinutes); err != nil {
		return err
	}
	logger.Printf("a day takes %g minutes; it is %02d:00 on the land", math.Round(s.DayMinutes()*10)/10, int(daytime.Built().Hour(s.Phase())))
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	at := ln.Addr().(*net.TCPAddr)
	logger.Printf(host.SaysListening+"%s", at)
	if at.IP.IsUnspecified() { // every address of this computer
		for _, a := range addresses(at.Port) {
			logger.Printf(host.SaysJoinAt+"%s", a)
		}
	}
	if *password == "" {
		logger.Printf("no password is set: anyone who can reach this address can join")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *leash {
		// The program that started the server holds the other end of
		// standard input. When it closes it, or dies, the server stops.
		go func() {
			io.Copy(io.Discard, os.Stdin)
			logger.Printf("standard input ended: stopping")
			stop()
		}()
	}
	if *playtest {
		path := filepath.Join(*dir, journal.Folder, journal.WorldFile)
		out := journal.Open(path, logger.Printf)
		defer func() {
			// Here nothing else uses the server any more.
			s.EndJournal()
			out.Close(journalTime)
			if n := out.Lost(); n > 0 {
				logger.Printf("%d lines of the playtest journal could not be kept", n)
			}
		}()
		s.KeepJournal(out)
		logger.Printf("a playtest journal is kept in %s", path)
	}
	err = host.Serve(ctx, ln, s, host.Options{Password: *password, SavePath: path, SaveEvery: *every, Log: logger.Printf})
	if err != nil {
		logger.Printf("stopped with an error: %v", err)
		return err
	}
	logger.Printf("stopped")
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep-server:", err)
		os.Exit(1)
	}
}
