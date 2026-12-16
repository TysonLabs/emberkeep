package main

import (
	"testing"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

func TestTheKitFieldsKeepWhatIsTypedWhereItWasKept(t *testing.T) {
	u := readyUI(t, false)
	u.addr.text, u.joinPass.text, u.hostPass.text = "192.168.1.20", "pw", "hp"
	u.syncIn()
	if u.ff.addr.Text != "192.168.1.20" || u.ff.joinPass.Text != "pw" || u.ff.hostPass.Text != "hp" || !u.ff.joinPass.Secret || !u.ff.hostPass.Secret {
		t.Fatalf("in: %+v", u.ff)
	}
	if u.ff.addr.Max != addrMax || u.ff.joinPass.Max != passMax {
		t.Error("the kit fields hold more than the fields of before")
	}
	u.ff.addr.Text, u.ff.joinPass.Text, u.ff.hostPass.Text = "10.0.0.12", "", "new"
	u.syncOut()
	if u.addr.text != "10.0.0.12" || u.joinPass.text != "" || u.hostPass.text != "new" {
		t.Errorf("out: %q %q %q", u.addr.text, u.joinPass.text, u.hostPass.text)
	}
}

func TestJoinIsOnlyForAnAddressThatCanBeJoined(t *testing.T) {
	u := readyUI(t, false)
	s := u.f.status()
	for addr, want := range map[string]bool{"": false, "192.168.1.20": true, "192.168.1.20:27400": true} {
		u.addr.text = addr
		if got := u.canJoin(s); got != want {
			t.Errorf("%q: can join %v", addr, got)
		}
	}
	u.addr.text = "192.168.1.20"
	u.game = &proc{}
	if u.canJoin(s) {
		t.Error("a second game could be started")
	}
	u.game, u.name.text = nil, ""
	if u.canJoin(s) {
		t.Error("joined with no allowed name")
	}
}

func TestHostPasswordFieldDoesNotOverlapHostButton(t *testing.T) {
	field, button := hostControls(kit.Rect{X: 100, Y: friendsTop, W: 380, H: friendsCardH})
	if field.Y+field.H > button.Y {
		t.Fatalf("password field ends at %v, over the button starting at %v", field.Y+field.H, button.Y)
	}
}

func TestTheStopQuestionIsPutAway(t *testing.T) {
	u := readyUI(t, false)
	u.srv = &proc{}
	u.show(atHosting)
	u.ff.stopAsk = true
	u.escape()
	if u.ff.stopAsk || u.at != atHosting || u.srv == nil {
		t.Fatalf("Esc on the question: asked %v, screen %d", u.ff.stopAsk, u.at)
	}
	u.ff.stopAsk = true
	u.goTo(spotWorlds)
	if u.ff.stopAsk || u.srv == nil {
		t.Error("going to another place left the question, or stopped the server")
	}
	u.srv = nil
}

func TestFriendsAndHostingAreWhereFriendsAre(t *testing.T) {
	for _, at := range []screen{atJoin, atHost, atHosting} {
		if spotOf(at) != spotFriends {
			t.Errorf("screen %d is not under Friends", at)
		}
	}
	u := readyUI(t, false)
	for _, at := range []screen{atJoin, atHost} {
		u.show(at)
		if len(u.fields()) != 0 {
			t.Errorf("screen %d has fields of before: the old typing would take the keys", at)
		}
	}
}
