package server_test

import (
	"context"
	"net"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// A host that stops with a keeper in the middle of a pack saves the XP they
// have earned there, as when they leave the game themselves.
func TestAHostThatStopsPaysThePackXP(t *testing.T) {
	t.Parallel()
	s, want := server.UnpaidPackXP(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	path := filepath.Join(t.TempDir(), "world")
	if err := host.Serve(ctx, ln, s, host.Options{SavePath: path}); err != nil {
		t.Fatal(err)
	}
	back, err := server.LoadFile(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := server.KeeperXP(back); got != want {
		t.Errorf("the world was saved with %d XP, want %d", got, want)
	}
}
