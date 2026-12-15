package client

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wire"
)

func TestTheLineThatSaysAGameIsIn(t *testing.T) {
	line := JoinedLine("192.168.1.20:27400")
	if line != "emberkeep: joined 192.168.1.20:27400; the world is coming" {
		t.Errorf("the line is %q", line) // the game of version 0.1.0 prints this, and a launcher reads it
	}
	if !SaysJoined(line) {
		t.Error("the line is not read as joined")
	}
	for _, other := range []string{"", "emberkeep: the server said: the password is wrong", "joined", "emberkeep: could not reach the server at joined"} {
		if SaysJoined(other) {
			t.Errorf("%q is read as joined", other)
		}
	}
}

func TestWhatARefusalForTheVersionSays(t *testing.T) {
	older := Refused{Reason: wire.Version, Server: proto.Version + 1}.Error()
	newer := Refused{Reason: wire.Version, Server: proto.Version - 1}.Error()
	plain := Refused{Reason: wire.Version}.Error()
	if !SaysOlderGame("emberkeep: "+older) || !strings.Contains(older, "launcher") {
		t.Errorf("a game older than its server says %q", older)
	}
	if SaysOlderGame(newer) || !strings.Contains(newer, "the server is older") || !strings.Contains(newer, "hosts") {
		t.Errorf("a game newer than its server says %q", newer)
	}
	if SaysOlderGame(plain) || plain != "the server said: "+wire.Version.String() {
		t.Errorf("with the server's number not known: %q", plain)
	}
	if got := (Refused{Reason: wire.Password, Server: 99}).Error(); got != "the server said: "+wire.Password.String() {
		t.Errorf("another reason: %q", got)
	}
}
