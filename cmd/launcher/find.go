package main

import (
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/lan"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// Finding games on the home network (issue #540, internal/lan). While this
// launcher hosts it answers who asks, and while Friends is open it asks.

// homeNet is the launcher's part on the home network.
type homeNet struct {
	answerOn string                  // where questions are answered
	everyone func() []netip.AddrPort // where a question is sent
	held     func() bool             // the player is pressing something now; nil for never
	wasHeld  bool

	host   *lan.Host // answers, while a game is hosted
	told   lan.Game  // what it answers
	deaf   bool      // it could not answer for this hosting
	seek   *lan.Seeker
	noSeek bool // looking could not begin, since Friends was opened
}

func newHomeNet() *homeNet {
	return &homeNet{answerOn: fmt.Sprintf(":%d", lan.Port), everyone: lan.Everyone, held: pressing}
}

// pressing says whether the mouse or Enter is being used in this frame.
func pressing() bool {
	return rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonReleased(rl.MouseButtonLeft) ||
		rl.IsKeyDown(rl.KeyEnter) || rl.IsKeyDown(rl.KeyKpEnter)
}

// cardsRest is how long the cards take no press after they have moved: one
// that was meant for the card that was there must not join another game.
const cardsRest = 700 * time.Millisecond

// cardsStill says whether the cards have been where they are long enough. A
// press that began before that does not count when it ends either.
func (u *ui) cardsStill(now time.Time) bool {
	return !u.earlyPress && now.Sub(u.cardsAt) >= cardsRest
}

// close ends all the launcher does on the home network.
func (n *homeNet) close() {
	if n == nil {
		return
	}
	n.closeHost()
	n.closeSeek()
}

func (n *homeNet) closeHost() {
	if n.host != nil {
		n.host.Close()
		llog.Printf("the game is not told on the home network any more")
	}
	n.host, n.deaf = nil, false
}

func (n *homeNet) closeSeek() {
	if n.seek != nil {
		n.seek.Close()
	}
	n.seek, n.noSeek = nil, false
}

// meet keeps the launcher's part on the home network as it should be now.
// It is called once a frame. With no home network, as for a picture or in
// a test, it does nothing.
func (u *ui) meet() {
	n := u.net
	if n == nil {
		return
	}
	open := false
	if u.hosting() && u.info != nil {
		open, _ = u.info.state()
	}
	if name, ok := u.player(); open && ok {
		g := lan.Game{ID: n.told.ID, Host: name, World: u.named(u.world), Version: u.srv.version, Port: host.DefaultPort, Password: u.hostPass.text != ""}
		switch {
		case n.host == nil && !n.deaf:
			g.ID = lan.NewID()
			var err error
			if n.host, err = lan.Answer(n.answerOn, g); err != nil {
				n.host, n.deaf = nil, true
				llog.Printf("the game cannot be found on the home network, only joined by its address: %v", err)
			} else {
				llog.Printf("the game can be found on the home network")
			}
			n.told = g
		case n.host != nil && g != n.told:
			n.host.Set(g)
			n.told = g
		}
	} else if !open {
		n.closeHost()
	}

	if (u.at != atJoin && u.at != atHost) || u.game != nil || u.srv != nil {
		n.closeSeek()
		u.found = nil
		return
	}
	if n.seek == nil && !n.noSeek {
		var err error
		if n.seek, err = lan.Seek(n.everyone); err != nil {
			n.seek, n.noSeek = nil, true
			llog.Printf("games on the home network cannot be looked for: %v", err)
		}
	}
	if n.seek == nil {
		return
	}
	now := time.Now()
	if n.held != nil && n.held() {
		if !n.wasHeld {
			n.wasHeld, u.earlyPress = true, !u.cardsStill(now)
		}
		return // the cards stay where they are under a press
	}
	n.wasHeld, u.earlyPress = false, false
	before := u.familyGames(now)
	u.found = n.seek.Games()
	if !slices.EqualFunc(before, u.familyGames(now), func(a, b familyGame) bool { return a.addr == b.addr && a.name == b.name }) {
		u.cardsAt = now
		if !u.ff.grown {
			u.leaveCard() // Enter must not join another game than the one it was on
		}
	}
}

// leaveCard takes the keyboard off the part of Friends it is on, as the parts
// change places. The next Enter was meant for that part: it must not join the
// first game either, until the player presses Tab or comes back to Friends.
func (u *ui) leaveCard() {
	if u.kit != nil && u.kit.Keys() {
		u.noEnter = true
	}
	u.dropFocus()
}

// looking says whether games on the home network are being looked for. A
// launcher with no home network, as for a picture, shows it as one does.
func (u *ui) looking() bool { return u.net == nil || !u.net.noSeek }

// findable says whether others see the hosted game under Friends.
func (u *ui) findable() bool { return u.net == nil || !u.net.deaf }

// gameOf gives what the game of a player is called.
func gameOf(player string) string { return player + "'s game" }

// foundGames gives the cards of the games found on the home network. What
// they say comes from another computer: names are held to what a name can
// be, and one that is none is left out.
func (u *ui) foundGames() []familyGame {
	var out []familyGame
	for _, f := range u.found {
		player, ok := server.CleanName(f.Host)
		if !ok {
			continue
		}
		line := "Open now"
		if f.Password {
			line += " · Has a password"
		}
		if world, ok := worldName(f.World); ok && !anAddress.MatchString(world) {
			line += " · " + world
		}
		if v := clip(f.Version, 16); v != u.f.status().version && !anAddress.MatchString(v) {
			line += " · Version " + v
		}
		out = append(out, familyGame{name: gameOf(player), line: line, addr: f.Addr, found: true, password: f.Password})
	}
	return out
}

// sameGame says whether two addresses join the same server.
func sameGame(a, b string) bool {
	x, err1 := client.Address(strings.TrimSpace(a))
	y, err2 := client.Address(strings.TrimSpace(b))
	return err1 == nil && err2 == nil && strings.EqualFold(x, y)
}

// joinCard joins the game of a card. One with a password opens the part
// where it is typed.
func (u *ui) joinCard(g familyGame) {
	if !g.found {
		u.joinRecent(g.addr)
		return
	}
	addr := shortAddress(g.addr)
	for _, r := range u.recent {
		if sameGame(r.Addr, g.addr) {
			addr = r.Addr // the game keeps its place in the list, and its name
		}
	}
	u.selectRecent(addr)
	// Another game can be at this address now: a password is typed again.
	u.joinPass.text, u.ff.joinPass.Text = "", ""
	name := u.nameOf(addr)
	if name == "" || givenName.MatchString(name) {
		name = clip(g.name, nameMax)
		if !strings.HasPrefix(g.name, name) {
			name = "" // it has letters the list cannot keep: nameGames gives one
		}
	}
	if g.password {
		u.openGrown()
		u.ff.name.Text = name
		u.ff.addr.Stop()
		u.ff.joinPass.Focus()
		u.say("This game has a password. Type it, then press JOIN.", false)
		return
	}
	u.join()
	if u.joining != "" {
		u.calling = name
	}
}

// givenName is the form of the names nameGames gives.
var givenName = regexp.MustCompile(`^Friend's game \d+$`)
