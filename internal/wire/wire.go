// Package wire is the messages of package proto as bytes, for a network.
//
// On a connection each message is a frame: its length as four bytes, low
// byte first, then that many bytes. The first byte of a message says what
// it is. Whole numbers are varints, places are float64 bits, low byte
// first.
//
// Besides the requests and events of package proto there are three
// messages for joining. A server opens with a Challenge. The client
// answers with a Join. The server answers with a Welcome event, or with a
// Refused and then closes.
//
// Every length is checked before it is believed. Parse never panics,
// whatever the bytes.
//
// It does not use the graphics library.
package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// The most bytes a message may have, by who sends it and when.
const (
	MaxJoin    = 512      // a client's answer to the challenge
	MaxRequest = 24 << 10 // a client's request: a made look of every colour fits (#487; madelook.MaxBytes)
	MaxEvent   = 12 << 20 // anything from a server: a chunk with every block of many types fits (world.MaxChunkBytes)
)

// The first byte of each message.
const (
	tBreak           = 1
	tPlace           = 2
	tChip            = 3
	tMoved           = 4
	tStance          = 5
	tStrike          = 6
	tTravel          = 7
	tSpar            = 8
	tRoll            = 9
	tPlacePiece      = 10
	tBreakPiece      = 11
	tSaveBlueprint   = 12
	tStamp           = 13
	tLoadBlueprint   = 14
	tDeleteBlueprint = 15
	tWelcome         = 16
	tChunk           = 17
	tPlayer          = 18
	tGone            = 19
	tStanced         = 20
	tBlow            = 21
	tThing           = 22
	tHurt            = 23
	tEntered         = 24
	tSparState       = 25
	tThingMoved      = 26
	tVanished        = 27
	tWindUp          = 28
	tLanded          = 29
	tOpened          = 30
	tClosed          = 31
	tChallenge       = 32
	tJoin            = 33
	tRefused         = 34
	// Events after the messages for joining.
	tCancelled  = 40
	tPlayerHurt = 41
	tDowned     = 42
	tUp         = 43
	tVitals     = 44
	tDodged     = 45
	tEmbers     = 46
	tCarved     = 47
	tHealed     = 48
	tCancelBlow = 49
	tBlueprint  = 50
	// Requests of the workshop's undo (protocol 10).
	tEditStep           = 51
	tUndo               = 52
	tRedo               = 53
	tRenameBlueprint    = 54
	tDuplicateBlueprint = 55
	tClearRoom          = 56
	tMirrorRoom         = 57
	tFillBox            = 58
	tReplaceBox         = 59
	tCopyBox            = 60
	// My Blocks (#297).
	tPaintBlock  = 61
	tForgetBlock = 62
	tMyBlock     = 63
	// The build bar (#311).
	tSetBar = 64
	tBar    = 65
	// Season 1 progress (#322).
	tPickPerk    = 66
	tPickMastery = 67
	tProgress    = 68
	// The starter weapon families (#321).
	tSetWeapon = 69
	tWielded   = 70
	tShot      = 71
	tShotEnded = 72
	tSpot      = 73
	tMended    = 74
	// Season 1 gear (#323).
	tEquip        = 75
	tCraft        = 76
	tUpgradePiece = 77
	tForge        = 78
	tBreakDown    = 79
	tGild         = 80
	tGear         = 81
	tFound        = 82
	// Dungeon runs (#324).
	tDungeonAct   = 83
	tDungeonState = 84
	tDungeonNote  = 85
	tDungeonHaul  = 86
	tDeeds        = 87
	tProp         = 88
	// The end dungeon (#325).
	tBoss          = 89
	tUpgradeHearth = 90
	// Parties (#326).
	tPartyAct = 91
	tParty    = 92
	tRevive   = 93
	// The fighting bar's skills (#371).
	tPickLoadout = 94
	// A keeper's raised shield and ward (#371 S3).
	tGuarded = 95
	tWarded  = 96
	// Day and night (#400).
	tClock = 97
	// A Snare Arrow's hold (#371 S5).
	tPinned = 98
	// The Keep's ward a keeper stands in (#443).
	tWardState = 99
	// The Keep's secrets (#444).
	tUseSecret  = 100
	tSecrets    = 101
	tSecretNote = 102
	// The Keep's loot and bounties (#451).
	tOpenChest  = 103
	tBountyAct  = 104
	tKeepChests = 105
	tKeepLedger = 106
	tKeepNote   = 107
	// Building in fine detail (#459).
	tPlaceFitting = 108
	tTakeFitting  = 109
	tPaint        = 110
	tCell         = 111
	tStepAside    = 112
	// 113 to 159 are in later.go. The Home Keep's next stage (#549).
	tKeepStage = 160
)

// Challenge is the first message on a connection, from the server.
type Challenge struct {
	Version  int      // the server's proto.Version
	Nonce    [32]byte // a number the server has never sent before
	Exchange [32]byte // server's ephemeral password-exchange key
	Password bool     // whether the server asks for a password
}

// Join is a client's answer to a Challenge.
type Join struct {
	Version  int
	Name     string
	Key      [32]byte // the player's public key
	Sig      [64]byte // identity.Sign of the challenge's nonce
	Exchange [32]byte // client's ephemeral password-exchange key
	Proof    [32]byte // identity.Proof of the password; zeros if none is asked
}

// Refused says why a server did not let a player in. The server closes the
// connection after it.
type Refused struct {
	Reason Reason
}

// Reason is why a player was refused.
type Reason byte

const (
	Other    Reason = iota // not one of the reasons below
	Version                // the game and the server are different versions
	Name                   // the name is not a name
	Taken                  // another player has the name
	Here                   // the player is here already
	Full                   // every place is taken
	Identity               // the player did not prove who they are
	Password               // the password is wrong
	Busy                   // the server has too many connections just now
)

func (r Reason) String() string {
	switch r {
	case Version:
		return "the game and the server are different versions: update both"
	case Name:
		return "a name is 1 to 24 letters, digits, spaces, - or _"
	case Taken:
		return "another player on this server has that name"
	case Here:
		return "this player is on the server already"
	case Full:
		return "every place on this server is taken"
	case Identity:
		return "the server could not check who you are"
	case Password:
		return "the password is wrong"
	case Busy:
		return "the server is busy: try again in a moment"
	}
	return "the server refused"
}

// ErrMessage is wrapped by every error about the bytes of a message.
var ErrMessage = errors.New("wire: not a message")

func zig(v int) uint64   { return uint64((int64(v) << 1) ^ (int64(v) >> 63)) }
func unzig(u uint64) int { return int(int64(u>>1) ^ -int64(u&1)) }

func reals(dst []byte, vs ...float64) []byte {
	for _, v := range vs {
		dst = binary.LittleEndian.AppendUint64(dst, math.Float64bits(v))
	}
	return dst
}

// Append adds a message to dst as bytes. m is a proto.Request, a
// proto.Event, a Challenge, a Join or a Refused.
func Append(dst []byte, m any) ([]byte, error) {
	u := binary.AppendUvarint
	flag := func(b bool) byte {
		if b {
			return 1
		}
		return 0
	}
	switch m := m.(type) {
	case proto.Break:
		dst = append(dst, tBreak)
		dst = u(u(u(dst, zig(m.Cell[0])), zig(m.Cell[1])), zig(m.Cell[2]))
		return u(dst, zig(m.Size)), nil
	case proto.Place:
		dst = append(dst, tPlace)
		dst = u(u(u(dst, zig(m.Cell[0])), zig(m.Cell[1])), zig(m.Cell[2]))
		return u(u(dst, zig(m.Size)), uint64(m.Block)), nil
	case proto.PlacePiece:
		dst = u(u(u(append(dst, tPlacePiece), zig(m.Cell[0])), zig(m.Cell[1])), zig(m.Cell[2]))
		dst = u(u(u(u(dst, zig(m.Sub[0])), zig(m.Sub[1])), zig(m.Sub[2])), zig(m.Size))
		return u(dst, uint64(m.Block)), nil
	case proto.BreakPiece:
		dst = u(u(u(append(dst, tBreakPiece), zig(m.Cell[0])), zig(m.Cell[1])), zig(m.Cell[2]))
		return u(u(u(u(dst, zig(m.Sub[0])), zig(m.Sub[1])), zig(m.Sub[2])), zig(m.Size)), nil
	case proto.PlaceFitting:
		return fitting(append(dst, tPlaceFitting), m.Cell, m.Fitting), nil
	case proto.TakeFitting:
		return fitting(append(dst, tTakeFitting), m.Cell, m.Fitting), nil
	case proto.Paint:
		dst = u(u(u(append(dst, tPaint), zig(m.Cell[0])), zig(m.Cell[1])), zig(m.Cell[2]))
		dst = u(u(u(u(dst, zig(m.Sub[0])), zig(m.Sub[1])), zig(m.Sub[2])), zig(m.Size))
		return u(dst, uint64(m.Block)), nil
	case proto.Cell:
		dst = u(u(u(append(dst, tCell), zig(m.At[0])), zig(m.At[1])), zig(m.At[2]))
		return append(dst, m.Data...), nil
	case proto.SaveBlueprint:
		dst = u(u(append(dst, tSaveBlueprint), zig(m.Slot)), uint64(len(m.Name)))
		return append(dst, m.Name...), nil
	case proto.LoadBlueprint:
		return u(append(dst, tLoadBlueprint), zig(m.Slot)), nil
	case proto.DeleteBlueprint:
		return u(append(dst, tDeleteBlueprint), zig(m.Slot)), nil
	case proto.Stamp:
		dst = u(append(dst, tStamp), zig(m.Slot))
		dst = u(u(u(dst, zig(m.At[0])), zig(m.At[1])), zig(m.At[2]))
		return append(u(dst, zig(m.Turn)), flag(m.Mirror)), nil
	case proto.StepAside:
		return append(dst, tStepAside), nil
	case proto.Blueprint:
		dst = u(u(append(dst, tBlueprint), zig(m.Slot)), uint64(len(m.Name)))
		return append(append(dst, m.Name...), m.Data...), nil
	case proto.PaintBlock:
		return myBlock(u(append(dst, tPaintBlock), zig(m.Slot)), &m.Block), nil
	case proto.ForgetBlock:
		return u(append(dst, tForgetBlock), zig(m.Slot)), nil
	case proto.MyBlock:
		return myBlock(u(u(append(dst, tMyBlock), zig(m.Who)), zig(m.Slot)), &m.Block), nil
	case proto.SetBar:
		return barSlots(u(append(dst, tSetBar), zig(m.Seq)), &m.Slots), nil
	case proto.Bar:
		return barSlots(u(append(dst, tBar), zig(m.Seq)), &m.Slots), nil
	case proto.PickPerk:
		return u(u(u(append(dst, tPickPerk), zig(int(m.Family))), zig(m.At)), zig(m.Choice)), nil
	case proto.PickMastery:
		return u(u(append(dst, tPickMastery), zig(int(m.Family))), zig(m.Choice)), nil
	case proto.PickLoadout:
		return append(u(append(dst, tPickLoadout), zig(int(m.Family))), m.Slots[:]...), nil
	case proto.Progress:
		dst = u(u(u(append(dst, tProgress), zig(m.XP)), zig(int(m.Family))), zig(int(m.For)))
		return m.Character.Append(reals(dst, m.At[0], m.At[1], m.At[2])), nil
	case proto.Chip:
		return reals(append(dst, tChip), m.From[0], m.From[1], m.From[2], m.Dir[0], m.Dir[1], m.Dir[2], m.Reach, m.Radius), nil
	case proto.Moved:
		return reals(append(dst, tMoved), m.Pos[0], m.Pos[1], m.Pos[2], m.Yaw, m.Aim, m.Rise), nil
	case proto.Welcome:
		dst = u(u(u(append(dst, tWelcome), zig(m.You)), uint64(m.Seed)), zig(m.Players))
		dst = append(zonefile.AppendPlacings(dst, m.Zones), m.Layout, m.KeepStage)
		return u(reals(dst, m.At[0], m.At[1], m.At[2]), zig(m.Chunks)), nil
	case proto.Chunk:
		dst = u(u(u(append(dst, tChunk), zig(m.At[0])), zig(m.At[1])), zig(m.At[2]))
		return append(dst, m.Data...), nil
	case proto.Player:
		dst = u(u(append(dst, tPlayer), zig(m.Who)), uint64(len(m.Name)))
		return u(reals(append(dst, m.Name...), m.Pos[0], m.Pos[1], m.Pos[2], m.Yaw, m.Aim), zig(int(m.Weapon))), nil
	case proto.Gone:
		return u(append(dst, tGone), zig(m.Who)), nil
	case proto.Stance:
		return append(append(dst, tStance), flag(m.Fighting)), nil
	case proto.Travel:
		return u(append(dst, tTravel), zig(m.To)), nil
	case proto.Entered:
		dst = reals(u(append(dst, tEntered), zig(m.World)), m.At[0], m.At[1], m.At[2], m.Yaw)
		return u(dst, zig(m.Chunks)), nil
	case proto.Strike:
		dst = u(reals(u(u(u(append(dst, tStrike), zig(m.Skill)), zig(m.Combo)), zig(m.At)), m.Yaw), uint64(m.Seed))
		dst = u(reals(dst, m.Point[0], m.Point[1], m.Point[2]), zig(m.Draw))
		return reals(again(dst, m.Press, m.Held, &m.Points), m.Target[:]...), nil
	case proto.Stanced:
		return append(u(append(dst, tStanced), zig(m.Who)), flag(m.Fighting)), nil
	case proto.Blow:
		dst = u(u(u(u(u(append(dst, tBlow), zig(m.Who)), zig(m.Skill)), zig(m.Combo)), zig(m.At)), uint64(m.Seed))
		dst = reals(u(dst, zig(int(m.Family))), m.Point[0], m.Point[1], m.Point[2])
		return again(dst, m.Press, m.Held, &m.Points), nil
	case proto.SetWeapon:
		return u(append(dst, tSetWeapon), zig(int(m.Family))), nil
	case proto.Wielded:
		return u(u(append(dst, tWielded), zig(m.Who)), zig(int(m.Family))), nil
	case proto.Shot:
		dst = u(u(u(u(append(dst, tShot), zig(m.ID)), zig(m.Who)), zig(int(m.Family))), zig(m.Skill))
		dst = reals(dst, m.From[0], m.From[1], m.From[2], m.Dir[0], m.Dir[1], m.Dir[2], m.Speed, m.Range, m.At)
		return reals(append(id(u(dst, zig(m.Twist)), m.Mix), flag(m.Mends)), m.Width), nil
	case proto.ShotEnded:
		dst = reals(u(append(dst, tShotEnded), zig(m.ID)), m.Pos[0], m.Pos[1], m.Pos[2])
		return u(u(u(dst, zig(m.Hit)), zig(m.Thing)), uint64(m.Block)), nil
	case proto.Spot:
		dst = u(u(u(u(append(dst, tSpot), zig(m.ID)), zig(m.Who)), zig(int(m.Family))), zig(m.Skill))
		dst = reals(append(reals(dst, m.At[0], m.At[1], m.At[2], m.Radius, m.From, m.Until), flag(m.Heal), flag(m.Patch)), m.Length, m.Width, m.Yaw)
		dst = reals(reals(reals(u(dst, zig(m.Form)), m.Inner, m.Arc), m.Points[0][:]...), m.Points[1][:]...)
		return reals(id(u(reals(u(u(dst, zig(m.Follow)), zig(m.Chase)), m.Vel[:]...), zig(m.Twist)), m.Mix), m.Thick), nil
	case proto.Mended:
		return u(u(u(u(append(dst, tMended), zig(m.Who)), zig(m.By)), zig(m.Heal)), zig(m.Health)), nil
	case proto.Equip:
		return u(append(dst, tEquip), uint64(m.Piece)), nil
	case proto.Craft:
		dst = u(u(u(append(dst, tCraft), zig(int(m.Slot))), zig(int(m.Tier))), zig(int(m.Rarity)))
		return u(u(dst, zig(int(m.Weapon))), zig(int(m.Line))), nil
	case proto.UpgradePiece:
		return u(append(dst, tUpgradePiece), uint64(m.Piece)), nil
	case proto.Forge:
		return u(u(u(append(dst, tForge), zig(int(m.Slot))), zig(int(m.Line))), zig(int(m.Weapon))), nil
	case proto.BreakDown:
		return u(append(dst, tBreakDown), uint64(m.Piece)), nil
	case proto.Gild:
		return u(append(dst, tGild), uint64(m.Piece)), nil
	case proto.Gear:
		dst = u(u(u(append(dst, tGear), zig(int(m.Act))), uint64(m.Piece)), zig(int(m.Refused)))
		return m.Kit.Append(dst), nil
	case proto.Found:
		return m.Found.Append(append(dst, tFound)), nil
	case proto.DungeonAct:
		return id(u(append(dst, tDungeonAct), zig(m.Act)), m.ID), nil
	case proto.DungeonState:
		dst = id(u(append(dst, tDungeonState), zig(m.Run)), m.Dungeon)
		dst = reals(u(u(u(dst, zig(m.Phase)), zig(m.Room)), zig(m.Rooms)), m.From, m.Until)
		return u(u(dst, zig(m.Winds)), zig(m.WindsMost)), nil
	case proto.WardState:
		dst = u(u(name(append(dst, tWardState), m.Name), zig(m.Levels[0])), zig(m.Levels[1]))
		return append(dst, flag(m.Home)), nil
	case proto.OpenChest:
		return id(append(dst, tOpenChest), m.ID), nil
	case proto.BountyAct:
		return id(u(append(dst, tBountyAct), zig(m.Act)), m.ID), nil
	case proto.KeepChests:
		if len(m.Chests) > keep.MaxChests {
			return nil, fmt.Errorf("%w: KeepChests of more than %d chests", ErrMessage, keep.MaxChests)
		}
		dst = u(append(dst, tKeepChests), uint64(len(m.Chests)))
		for _, c := range m.Chests {
			dst = append(u(reals(id(dst, c.ID), c.Pos[0], c.Pos[1], c.Pos[2]), zig(c.Level)), flag(c.Secret))
		}
		return dst, nil
	case proto.KeepLedger:
		if len(m.Offers) > keep.MaxBounties {
			return nil, fmt.Errorf("%w: KeepLedger of more than %d offers", ErrMessage, keep.MaxBounties)
		}
		dst = u(u(append(dst, tKeepLedger), zig(int(m.Day))), uint64(len(m.Offers)))
		for _, o := range m.Offers {
			dst = id(dst, o)
		}
		return m.Ledger.Append(dst), nil
	case proto.KeepNote:
		return u(id(u(append(dst, tKeepNote), zig(m.Note)), m.ID), zig(m.Count)), nil
	case proto.DungeonNote:
		dst = append(u(append(dst, tDungeonNote), zig(m.Note)), flag(m.First))
		dst = u(u(reals(id(dst, m.Challenge), m.At), zig(m.Who[0])), zig(m.Who[1]))
		return reals(name(dst, m.Name), m.Place[0], m.Place[1], m.Place[2]), nil
	case proto.PartyAct:
		return u(u(append(dst, tPartyAct), zig(m.Act)), zig(m.Who)), nil
	case proto.Party:
		if len(m.Members) > proto.MaxKeepers || len(m.Invites) > proto.MaxKeepers || len(m.Keepers) > proto.MaxKeepers {
			return nil, fmt.Errorf("%w: a Party of more than %d keepers", ErrMessage, proto.MaxKeepers)
		}
		dst = append(dst, tParty)
		for _, list := range [][]proto.PartyKeeper{m.Members, m.Invites, m.Keepers} {
			dst = u(dst, uint64(len(list)))
			for _, k := range list {
				dst = append(u(name(u(dst, zig(k.Who)), k.Name), zig(int(k.Weapon))), flag(k.Invited))
			}
		}
		return dst, nil
	case proto.Revive:
		return reals(u(append(dst, tRevive), zig(m.Who)), m.Share, m.Rate, m.At), nil
	case proto.Guarded:
		return reals(u(append(dst, tGuarded), zig(m.Who)), m.From, m.Until), nil
	case proto.Warded:
		return reals(u(u(u(append(dst, tWarded), zig(m.Who)), zig(m.By)), zig(m.Left)), m.Until), nil
	case proto.Pinned:
		return reals(u(append(dst, tPinned), zig(m.Thing)), m.Until), nil
	case proto.DungeonHaul:
		return m.Found.Append(u(append(dst, tDungeonHaul), zig(m.XP))), nil
	case proto.Deeds:
		return m.Deeds.Append(append(dst, tDeeds)), nil
	case proto.Prop:
		dst = u(u(append(dst, tProp), zig(m.ID)), zig(m.Kind))
		return u(reals(dst, m.Pos[0], m.Pos[1], m.Pos[2], m.Yaw), zig(m.State)), nil
	case proto.Boss:
		dst = u(u(u(u(append(dst, tBoss), zig(m.ID)), zig(m.Kind)), zig(m.Phase)), zig(m.Health))
		return reals(dst, m.Weak[0], m.Weak[1], m.Mend[0], m.Mend[1], m.MendAt[0], m.MendAt[1], m.MendAt[2], m.MendRadius), nil
	case proto.UpgradeHearth:
		return append(dst, tUpgradeHearth), nil
	case proto.UseSecret:
		return id(append(dst, tUseSecret), m.ID), nil
	case proto.Secrets:
		return m.Finds.Append(append(dst, tSecrets)), nil
	case proto.SecretNote:
		return name(u(id(u(append(dst, tSecretNote), zig(m.Note)), m.ID), zig(m.Who)), m.Name), nil
	case proto.Roll:
		return append(dst, tRoll), nil
	case proto.EditStep:
		return append(dst, tEditStep), nil
	case proto.Undo:
		return append(dst, tUndo), nil
	case proto.Redo:
		return append(dst, tRedo), nil
	case proto.RenameBlueprint:
		dst = u(u(append(dst, tRenameBlueprint), zig(m.Slot)), uint64(len(m.Name)))
		return append(dst, m.Name...), nil
	case proto.DuplicateBlueprint:
		return u(append(dst, tDuplicateBlueprint), zig(m.Slot)), nil
	case proto.ClearRoom:
		return append(dst, tClearRoom), nil
	case proto.MirrorRoom:
		return u(append(dst, tMirrorRoom), zig(m.Axis)), nil
	case proto.FillBox:
		return binary.AppendUvarint(box(append(dst, tFillBox), m.Lo, m.Hi), uint64(m.Block)), nil
	case proto.ReplaceBox:
		return binary.AppendUvarint(binary.AppendUvarint(box(append(dst, tReplaceBox), m.Lo, m.Hi), uint64(m.From)), uint64(m.To)), nil
	case proto.CopyBox:
		return box(append(dst, tCopyBox), m.Lo, m.Hi), nil
	case proto.BlowCancelled:
		return u(u(append(dst, tCancelBlow), zig(m.Who)), uint64(m.Seed)), nil
	case proto.Thing:
		dst = reals(u(u(append(dst, tThing), zig(m.ID)), zig(m.Kind)), m.Pos[0], m.Pos[1], m.Pos[2], m.Yaw)
		return u(reals(u(u(dst, zig(m.Health)), zig(m.Most)), m.Since), zig(m.Level)), nil
	case proto.Hurt:
		return u(u(append(u(u(u(u(append(dst, tHurt), zig(m.ID)), zig(m.By)), zig(m.Harm)), zig(m.Health)), flag(m.Weak)), zig(m.Cause)), zig(m.Crit)), nil
	case proto.Spar:
		return u(append(dst, tSpar), zig(m.Act)), nil
	case proto.SparState:
		dst = u(u(u(u(append(dst, tSparState), zig(m.Run)), zig(m.Phase)), zig(m.Wave)), zig(m.Waves))
		return reals(dst, m.From, m.Until), nil
	case proto.ThingMoved:
		return reals(u(append(dst, tThingMoved), zig(m.ID)), m.Pos[0], m.Pos[1], m.Pos[2], m.Yaw), nil
	case proto.Vanished:
		return append(reals(u(append(dst, tVanished), zig(m.ID)), m.At), flag(m.Fade)), nil
	case proto.WindUp:
		dst = u(u(u(append(dst, tWindUp), zig(m.ID)), zig(m.Attack)), zig(m.Form))
		return reals(dst, m.At[0], m.At[1], m.At[2], m.Facing, m.Radius, m.Length, m.Width, m.Start, m.WindUp, m.Arc, m.Inner, m.Lob), nil
	case proto.Landed:
		return reals(u(append(dst, tLanded), zig(m.ID)), m.At), nil
	case proto.Opened:
		return reals(u(append(dst, tOpened), zig(m.ID)), m.At, m.Until), nil
	case proto.Closed:
		return reals(u(append(dst, tClosed), zig(m.ID)), m.At), nil
	case proto.Cancelled:
		return reals(u(append(dst, tCancelled), zig(m.ID)), m.At), nil
	case proto.PlayerHurt:
		dst = u(u(u(u(append(dst, tPlayerHurt), zig(m.Who)), zig(m.By)), zig(m.Harm)), zig(m.Health))
		return u(reals(dst, m.At), zig(m.Keeper)), nil
	case proto.Downed:
		return reals(u(append(dst, tDowned), zig(m.Who)), m.At, m.UpAt), nil
	case proto.Up:
		dst = reals(u(append(dst, tUp), zig(m.Who)), m.Pos[0], m.Pos[1], m.Pos[2], m.Yaw)
		return reals(u(dst, zig(m.Health)), m.SafeUntil), nil
	case proto.Vitals:
		return u(u(u(append(dst, tVitals), zig(m.Who)), zig(m.Health)), zig(m.Most)), nil
	case proto.Clock:
		return reals(append(dst, tClock), m.Phase, m.Length), nil
	case proto.KeepStage:
		return append(append(dst, tKeepStage), m.Stage), nil
	case proto.Dodged:
		return reals(u(u(u(append(dst, tDodged), zig(m.Who)), zig(m.ID)), zig(m.Count)), m.At), nil
	case proto.Embers:
		return u(u(u(append(dst, tEmbers), zig(m.Who)), zig(m.Dodges)), zig(m.Embers)), nil
	case proto.Carved:
		dst = u(u(u(append(dst, tCarved), zig(m.World)), uint64(m.Seed)), uint64(len(m.Cells)))
		for _, c := range m.Cells {
			dst = u(u(u(dst, zig(c.Block[0])), zig(c.Block[1])), zig(c.Block[2]))
			dst = binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(dst, c.Top), c.Second)
		}
		return dst, nil
	case proto.Healed:
		dst = u(u(append(dst, tHealed), zig(m.World)), uint64(len(m.Blocks)))
		for _, b := range m.Blocks {
			dst = u(u(u(dst, zig(b[0])), zig(b[1])), zig(b[2]))
		}
		return dst, nil
	case Challenge:
		dst = append(u(append(dst, tChallenge), zig(m.Version)), m.Nonce[:]...)
		dst = append(dst, m.Exchange[:]...)
		return append(dst, flag(m.Password)), nil
	case Join:
		dst = u(u(append(dst, tJoin), zig(m.Version)), uint64(len(m.Name)))
		dst = append(append(dst, m.Name...), m.Key[:]...)
		dst = append(dst, m.Sig[:]...)
		return append(append(dst, m.Exchange[:]...), m.Proof[:]...), nil
	case Refused:
		return append(dst, tRefused, byte(m.Reason)), nil
	}
	return append29(dst, m)
}

// reader takes values off the front of a message. After a value that is
// not there, every later value is zero and bad is set.
type reader struct {
	b   []byte
	bad bool
}

func (r *reader) take(n int) []byte {
	if r.bad || n < 0 || n > len(r.b) {
		r.bad = true
		return make([]byte, max(min(n, 64), 1))
	}
	out := r.b[:n]
	r.b = r.b[n:]
	return out
}

func (r *reader) uint() uint64 {
	v, n := binary.Uvarint(r.b)
	if r.bad || n <= 0 {
		r.bad = true
		return 0
	}
	r.b = r.b[n:]
	return v
}

// piece reads a piece's ID: a number that does not fit in 32 bits is none.
func (r *reader) piece() uint32 {
	v := r.uint()
	if v > math.MaxUint32 {
		r.bad = true
		return 0
	}
	return uint32(v)
}

func (r *reader) int() int {
	v := unzig(r.uint())
	// A number that does not fit in 32 bits is no place, size or player.
	if v > math.MaxInt32 || v < math.MinInt32 {
		r.bad = true
		return 0
	}
	return v
}

func (r *reader) real() float64 {
	var b [8]byte
	copy(b[:], r.take(8)) // a copy: what is taken is part of the message
	return math.Float64frombits(binary.LittleEndian.Uint64(b[:]))
}

// again appends what protocol 29 added to Strike and to Blow.
func again(dst []byte, press, held int, points *[2][3]float64) []byte {
	dst = binary.AppendUvarint(binary.AppendUvarint(dst, zig(press)), zig(held))
	return reals(reals(dst, points[0][:]...), points[1][:]...)
}

// box appends a box's two corners, as cells are written.
func box(dst []byte, lo, hi [3]int) []byte {
	for _, c := range [2][3]int{lo, hi} {
		for _, v := range c {
			dst = binary.AppendUvarint(dst, zig(v))
		}
	}
	return dst
}

func (r *reader) cell() [3]int      { return [3]int{r.int(), r.int(), r.int()} }
func (r *reader) place() [3]float64 { return [3]float64{r.real(), r.real(), r.real()} }
func (r *reader) points() [2][3]float64 {
	return [2][3]float64{r.place(), r.place()}
}
func (r *reader) fill(dst []byte) { copy(dst, r.take(len(dst))) }
func (r *reader) byte() byte      { return r.take(1)[0] }
func (r *reader) rest() []byte    { return r.take(len(r.b)) }
func (r *reader) done() bool      { return !r.bad && len(r.b) == 0 }

// block reads a block as a uvarint (#297: custom blocks' IDs pass 255).
func (r *reader) block() world.BlockID {
	v := r.uint()
	if v > uint64(^world.BlockID(0)) {
		r.bad = true
		return world.Air
	}
	return world.BlockID(v)
}

// mask reads 8 bytes, low byte first.
func (r *reader) mask() uint64 { return binary.LittleEndian.Uint64(r.take(8)) }

// count reads how many of something follow, each at least least bytes. A
// count that cannot fit in what is left is not a message.
func (r *reader) count(least int) int {
	n := r.uint()
	if r.bad || n > uint64(len(r.b)/least) {
		r.bad = true
		return 0
	}
	return int(n)
}

// fitting appends a fitting in the block cell. Reading one checks its form
// (world.Fitting.OK); package build says which may be placed. Whether a door
// is open is not in it: the server alone says so, in a Cell or a Chunk.
func fitting(dst []byte, cell [3]int, f world.Fitting) []byte {
	for _, v := range cell {
		dst = binary.AppendUvarint(dst, zig(v))
	}
	mirror := byte(0)
	if f.Mirror {
		mirror = 1
	}
	return append(binary.AppendUvarint(dst, uint64(f.ID)), f.At[0], f.At[1], f.At[2], f.Turn, mirror)
}

func (r *reader) fitting() world.Fitting {
	id := r.uint()
	f := world.Fitting{At: [3]uint8{r.byte(), r.byte(), r.byte()}, Turn: r.byte(), Mirror: r.flag()}
	if id >= uint64(world.FittingEnd) {
		r.bad = true
		return world.Fitting{}
	}
	f.ID = world.FittingID(id)
	r.bad = r.bad || !f.OK()
	return f
}

// flag reads a yes or a no. Any byte but 0 and 1 is not a message.
// barSlots appends a build bar: each slot's kind and index. Package
// proto, not this one, says which are allowed.
func barSlots(dst []byte, bar *[proto.BarSlots]proto.BarSlot) []byte {
	for _, s := range bar {
		dst = binary.AppendUvarint(binary.AppendUvarint(dst, zig(int(s.Kind))), zig(s.Index))
	}
	return dst
}

func (r *reader) barSlots() (bar [proto.BarSlots]proto.BarSlot) {
	for i := range bar {
		bar[i] = proto.BarSlot{Kind: proto.BarKind(r.int()), Index: r.int()}
	}
	return bar
}

func (r *reader) flag() bool {
	b := r.byte()
	r.bad = r.bad || b > 1
	return b == 1
}

// zones reads the zones a world has.
func (r *reader) zones() []zonefile.Placing {
	all, rest, err := zonefile.ReadPlacings(r.b)
	r.b, r.bad = rest, r.bad || err != nil
	return all
}

func (r *reader) name() string {
	n := r.uint()
	if n > proto.MaxNameBytes {
		r.bad = true
		return ""
	}
	b := r.take(int(n))
	if !utf8.Valid(b) || utf8.RuneCount(b) > proto.MaxName {
		r.bad = true
		return ""
	}
	return string(b)
}

// name adds a player's name: its length, then its bytes. The reader
// checks it.
func name(dst []byte, s string) []byte {
	return append(binary.AppendUvarint(dst, uint64(len(s))), s...)
}

// id adds a dungeon's or a challenge's ID: its length, then its bytes.
func id(dst []byte, s string) []byte {
	return append(binary.AppendUvarint(dst, uint64(len(s))), s...)
}

// secret reads a secret's id that id wrote: one keep.SecretIDOK takes.
func (r *reader) secret() string {
	n := r.uint()
	if n > keep.MaxSecretID {
		r.bad = true
		return ""
	}
	s := string(r.take(int(n)))
	if !keep.SecretIDOK(s) {
		r.bad = true
		return ""
	}
	return s
}

// id reads an ID that id wrote: "" or one dungeon.IDOK takes.
func (r *reader) id() string {
	n := r.uint()
	if n > dungeon.MaxID {
		r.bad = true
		return ""
	}
	s := string(r.take(int(n)))
	if s != "" && !dungeon.IDOK(s) {
		r.bad = true
		return ""
	}
	return s
}

// Parse reads one message from its bytes. The whole of b must be the
// message. What it returns is a proto.Request, a proto.Event, a Challenge,
// a Join or a Refused. A Chunk's and a Blueprint's Data are a part of b,
// not a copy.
func Parse(b []byte) (any, error) {
	if len(b) == 0 {
		return nil, fmt.Errorf("%w: it is empty", ErrMessage)
	}
	r := &reader{b: b[1:]}
	var m any
	switch b[0] {
	case tBreak:
		m = proto.Break{Cell: r.cell(), Size: r.int()}
	case tPlace:
		m = proto.Place{Cell: r.cell(), Size: r.int(), Block: r.block()}
	case tPlacePiece:
		m = proto.PlacePiece{Cell: r.cell(), Sub: r.cell(), Size: r.int(), Block: r.block()}
	case tBreakPiece:
		m = proto.BreakPiece{Cell: r.cell(), Sub: r.cell(), Size: r.int()}
	case tPlaceFitting:
		m = proto.PlaceFitting{Cell: r.cell(), Fitting: r.fitting()}
	case tTakeFitting:
		m = proto.TakeFitting{Cell: r.cell(), Fitting: r.fitting()}
	case tPaint:
		m = proto.Paint{Cell: r.cell(), Sub: r.cell(), Size: r.int(), Block: r.block()}
	case tCell:
		m = proto.Cell{At: r.cell(), Data: r.rest()}
	case tSaveBlueprint:
		m = proto.SaveBlueprint{Slot: r.int(), Name: r.name()}
	case tLoadBlueprint:
		m = proto.LoadBlueprint{Slot: r.int()}
	case tDeleteBlueprint:
		m = proto.DeleteBlueprint{Slot: r.int()}
	case tStamp:
		m = proto.Stamp{Slot: r.int(), At: r.cell(), Turn: r.int(), Mirror: r.flag()}
	case tStepAside:
		m = proto.StepAside{}
	case tBlueprint:
		m = proto.Blueprint{Slot: r.int(), Name: r.name(), Data: r.rest()}
	case tPaintBlock:
		m = proto.PaintBlock{Slot: r.int(), Block: r.myBlock()}
	case tForgetBlock:
		m = proto.ForgetBlock{Slot: r.int()}
	case tMyBlock:
		m = proto.MyBlock{Who: r.int(), Slot: r.int(), Block: r.myBlock()}
	case tSetBar:
		m = proto.SetBar{Seq: r.int(), Slots: r.barSlots()}
	case tBar:
		m = proto.Bar{Seq: r.int(), Slots: r.barSlots()}
	case tPickPerk:
		m = proto.PickPerk{Family: progress.Type(r.int()), At: r.int(), Choice: r.int()}
	case tPickMastery:
		m = proto.PickMastery{Family: progress.Type(r.int()), Choice: r.int()}
	case tPickLoadout:
		pl := proto.PickLoadout{Family: progress.Type(r.int())}
		copy(pl.Slots[:], r.take(len(pl.Slots)))
		m = pl
	case tProgress:
		e := proto.Progress{XP: r.int(), Family: progress.Type(r.int()), For: proto.XPFor(r.int())}
		e.At = [3]float64{r.real(), r.real(), r.real()}
		c, err := progress.ReadRecord(r.rest())
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrMessage, err)
		}
		e.Character = c
		m = e
	case tChip:
		m = proto.Chip{From: r.place(), Dir: r.place(), Reach: r.real(), Radius: r.real()}
	case tMoved:
		m = proto.Moved{Pos: r.place(), Yaw: r.real(), Aim: r.real(), Rise: r.real()}
	case tWelcome:
		m = proto.Welcome{You: r.int(), Seed: uint32(min(r.uint(), math.MaxUint32)), Players: r.int(), Zones: r.zones(), Layout: r.byte(), KeepStage: r.byte(), At: r.place(), Chunks: r.int()}
	case tChunk:
		m = proto.Chunk{At: r.cell(), Data: r.rest()}
	case tPlayer:
		m = proto.Player{Who: r.int(), Name: r.name(), Pos: r.place(), Yaw: r.real(), Aim: r.real(), Weapon: progress.Type(r.int())}
	case tGone:
		m = proto.Gone{Who: r.int()}
	case tStance:
		m = proto.Stance{Fighting: r.flag()}
	case tTravel:
		m = proto.Travel{To: r.int()}
	case tEntered:
		m = proto.Entered{World: r.int(), At: r.place(), Yaw: r.real(), Chunks: r.int()}
	case tStrike:
		m = proto.Strike{Skill: r.int(), Combo: r.int(), At: r.int(), Yaw: r.real(), Seed: uint32(min(r.uint(), math.MaxUint32)), Point: r.place(), Draw: r.int(),
			Press: r.int(), Held: r.int(), Points: r.points(), Target: r.place()}
	case tStanced:
		m = proto.Stanced{Who: r.int(), Fighting: r.flag()}
	case tBlow:
		m = proto.Blow{Who: r.int(), Skill: r.int(), Combo: r.int(), At: r.int(), Seed: uint32(min(r.uint(), math.MaxUint32)), Family: progress.Type(r.int()), Point: r.place(),
			Press: r.int(), Held: r.int(), Points: r.points()}
	case tSetWeapon:
		m = proto.SetWeapon{Family: progress.Type(r.int())}
	case tWielded:
		m = proto.Wielded{Who: r.int(), Family: progress.Type(r.int())}
	case tShot:
		m = proto.Shot{ID: r.int(), Who: r.int(), Family: progress.Type(r.int()), Skill: r.int(), From: r.place(), Dir: r.place(), Speed: r.real(), Range: r.real(), At: r.real(),
			Twist: r.int(), Mix: r.id(), Mends: r.flag(), Width: r.real()}
	case tShotEnded:
		m = proto.ShotEnded{ID: r.int(), Pos: r.place(), Hit: r.int(), Thing: r.int(), Block: r.block()}
	case tSpot:
		m = proto.Spot{ID: r.int(), Who: r.int(), Family: progress.Type(r.int()), Skill: r.int(), At: r.place(), Radius: r.real(), From: r.real(), Until: r.real(), Heal: r.flag(), Patch: r.flag(), Length: r.real(), Width: r.real(), Yaw: r.real(),
			Form: r.int(), Inner: r.real(), Arc: r.real(), Points: r.points(), Follow: r.int(), Chase: r.int(), Vel: r.place(), Twist: r.int(), Mix: r.id(), Thick: r.real()}
	case tMended:
		m = proto.Mended{Who: r.int(), By: r.int(), Heal: r.int(), Health: r.int()}
	case tEquip:
		m = proto.Equip{Piece: r.piece()}
	case tCraft:
		m = proto.Craft{Slot: loot.Slot(r.int()), Tier: loot.Tier(r.int()), Rarity: loot.Rarity(r.int()), Weapon: progress.Type(r.int()), Line: gear.Line(r.int())}
	case tUpgradePiece:
		m = proto.UpgradePiece{Piece: r.piece()}
	case tForge:
		m = proto.Forge{Slot: loot.Slot(r.int()), Line: gear.Line(r.int()), Weapon: progress.Type(r.int())}
	case tBreakDown:
		m = proto.BreakDown{Piece: r.piece()}
	case tGild:
		m = proto.Gild{Piece: r.piece()}
	case tGear:
		e := proto.Gear{Act: proto.GearAct(r.int()), Piece: r.piece(), Refused: proto.Refusal(r.int())}
		k, err := gear.ReadRecord(r.rest(), gear.Built())
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrMessage, err)
		}
		e.Kit = k
		m = e
	case tFound:
		f, rest, err := gear.ReadFound(r.rest(), gear.Built())
		if err != nil || len(rest) != 0 {
			return nil, fmt.Errorf("%w: a Found that does not read", ErrMessage)
		}
		m = proto.Found{Found: f}
	case tDungeonAct:
		m = proto.DungeonAct{Act: r.int(), ID: r.id()}
	case tDungeonState:
		m = proto.DungeonState{Run: r.int(), Dungeon: r.id(), Phase: r.int(), Room: r.int(), Rooms: r.int(), From: r.real(), Until: r.real(),
			Winds: r.int(), WindsMost: r.int()}
	case tDungeonNote:
		m = proto.DungeonNote{Note: r.int(), First: r.flag(), Challenge: r.id(), At: r.real(), Who: [2]int{r.int(), r.int()}, Name: r.name(), Place: r.place()}
	case tPartyAct:
		m = proto.PartyAct{Act: r.int(), Who: r.int()}
	case tParty:
		var lists [3][]proto.PartyKeeper
		for i := range lists {
			n := r.count(4)
			if n > proto.MaxKeepers {
				r.bad = true
			}
			if r.bad {
				break
			}
			for range n {
				lists[i] = append(lists[i], proto.PartyKeeper{Who: r.int(), Name: r.name(), Weapon: progress.Type(r.int()), Invited: r.flag()})
			}
		}
		m = proto.Party{Members: lists[0], Invites: lists[1], Keepers: lists[2]}
	case tRevive:
		m = proto.Revive{Who: r.int(), Share: r.real(), Rate: r.real(), At: r.real()}
	case tGuarded:
		m = proto.Guarded{Who: r.int(), From: r.real(), Until: r.real()}
	case tWarded:
		m = proto.Warded{Who: r.int(), By: r.int(), Left: r.int(), Until: r.real()}
	case tPinned:
		m = proto.Pinned{Thing: r.int(), Until: r.real()}
	case tWardState:
		m = proto.WardState{Name: r.name(), Levels: [2]int{r.int(), r.int()}, Home: r.flag()}
	case tOpenChest:
		m = proto.OpenChest{ID: r.secret()}
	case tBountyAct:
		m = proto.BountyAct{Act: r.int(), ID: r.secret()}
	case tKeepChests:
		n := r.count(4)
		if n > keep.MaxChests {
			r.bad = true
		}
		var e proto.KeepChests
		for i := 0; i < n && !r.bad; i++ {
			e.Chests = append(e.Chests, proto.ChestSpot{ID: r.secret(), Pos: r.place(), Level: r.int(), Secret: r.flag()})
		}
		m = e
	case tKeepLedger:
		e := proto.KeepLedger{Day: int64(r.int())}
		n := r.count(2)
		if n > keep.MaxBounties {
			r.bad = true
		}
		for i := 0; i < n && !r.bad; i++ {
			e.Offers = append(e.Offers, r.secret())
		}
		if r.bad {
			break
		}
		l, rest, err := keep.ReadLedger(r.rest())
		if err != nil || len(rest) != 0 {
			return nil, fmt.Errorf("%w: KeepLedger that does not read", ErrMessage)
		}
		e.Ledger = l
		m = e
	case tKeepNote:
		m = proto.KeepNote{Note: r.int(), ID: r.secret(), Count: r.int()}
	case tDungeonHaul:
		e := proto.DungeonHaul{XP: r.int()}
		f, rest, err := gear.ReadFound(r.rest(), gear.Built())
		if err != nil || len(rest) != 0 {
			return nil, fmt.Errorf("%w: a DungeonHaul that does not read", ErrMessage)
		}
		e.Found = f
		m = e
	case tDeeds:
		d, rest, err := dungeon.ReadDeeds(r.rest())
		if err != nil || len(rest) != 0 {
			return nil, fmt.Errorf("%w: Deeds that do not read", ErrMessage)
		}
		m = proto.Deeds{Deeds: d}
	case tProp:
		m = proto.Prop{ID: r.int(), Kind: r.int(), Pos: r.place(), Yaw: r.real(), State: r.int()}
	case tBoss:
		m = proto.Boss{ID: r.int(), Kind: r.int(), Phase: r.int(), Health: r.int(),
			Weak: [2]float64{r.real(), r.real()}, Mend: [2]float64{r.real(), r.real()}, MendAt: r.place(), MendRadius: r.real()}
	case tUpgradeHearth:
		m = proto.UpgradeHearth{}
	case tUseSecret:
		m = proto.UseSecret{ID: r.secret()}
	case tSecrets:
		f, rest, err := keep.ReadFinds(r.rest())
		if err != nil || len(rest) != 0 {
			return nil, fmt.Errorf("%w: Secrets that do not read", ErrMessage)
		}
		m = proto.Secrets{Finds: f}
	case tSecretNote:
		m = proto.SecretNote{Note: r.int(), ID: r.secret(), Who: r.int(), Name: r.name()}
	case tRoll:
		m = proto.Roll{}
	case tEditStep:
		m = proto.EditStep{}
	case tUndo:
		m = proto.Undo{}
	case tRedo:
		m = proto.Redo{}
	case tRenameBlueprint:
		m = proto.RenameBlueprint{Slot: r.int(), Name: r.name()}
	case tDuplicateBlueprint:
		m = proto.DuplicateBlueprint{Slot: r.int()}
	case tClearRoom:
		m = proto.ClearRoom{}
	case tMirrorRoom:
		m = proto.MirrorRoom{Axis: r.int()}
	case tFillBox:
		m = proto.FillBox{Lo: r.cell(), Hi: r.cell(), Block: r.block()}
	case tReplaceBox:
		m = proto.ReplaceBox{Lo: r.cell(), Hi: r.cell(), From: r.block(), To: r.block()}
	case tCopyBox:
		m = proto.CopyBox{Lo: r.cell(), Hi: r.cell()}
	case tCancelBlow:
		m = proto.BlowCancelled{Who: r.int(), Seed: uint32(min(r.uint(), math.MaxUint32))}
	case tThing:
		m = proto.Thing{ID: r.int(), Kind: r.int(), Pos: r.place(), Yaw: r.real(), Health: r.int(), Most: r.int(), Since: r.real(), Level: r.int()}
	case tHurt:
		m = proto.Hurt{ID: r.int(), By: r.int(), Harm: r.int(), Health: r.int(), Weak: r.flag(), Cause: r.int(), Crit: r.int()}
	case tSpar:
		m = proto.Spar{Act: r.int()}
	case tSparState:
		m = proto.SparState{Run: r.int(), Phase: r.int(), Wave: r.int(), Waves: r.int(), From: r.real(), Until: r.real()}
	case tThingMoved:
		m = proto.ThingMoved{ID: r.int(), Pos: r.place(), Yaw: r.real()}
	case tVanished:
		m = proto.Vanished{ID: r.int(), At: r.real(), Fade: r.flag()}
	case tWindUp:
		m = proto.WindUp{ID: r.int(), Attack: r.int(), Form: r.int(), At: r.place(), Facing: r.real(),
			Radius: r.real(), Length: r.real(), Width: r.real(), Start: r.real(), WindUp: r.real(),
			Arc: r.real(), Inner: r.real(), Lob: r.real()}
	case tLanded:
		m = proto.Landed{ID: r.int(), At: r.real()}
	case tOpened:
		m = proto.Opened{ID: r.int(), At: r.real(), Until: r.real()}
	case tClosed:
		m = proto.Closed{ID: r.int(), At: r.real()}
	case tCancelled:
		m = proto.Cancelled{ID: r.int(), At: r.real()}
	case tPlayerHurt:
		m = proto.PlayerHurt{Who: r.int(), By: r.int(), Harm: r.int(), Health: r.int(), At: r.real(), Keeper: r.int()}
	case tDowned:
		m = proto.Downed{Who: r.int(), At: r.real(), UpAt: r.real()}
	case tUp:
		m = proto.Up{Who: r.int(), Pos: r.place(), Yaw: r.real(), Health: r.int(), SafeUntil: r.real()}
	case tVitals:
		m = proto.Vitals{Who: r.int(), Health: r.int(), Most: r.int()}
	case tClock:
		m = proto.Clock{Phase: r.real(), Length: r.real()}
	case tKeepStage:
		m = proto.KeepStage{Stage: r.byte()}
	case tDodged:
		m = proto.Dodged{Who: r.int(), ID: r.int(), Count: r.int(), At: r.real()}
	case tEmbers:
		m = proto.Embers{Who: r.int(), Dodges: r.int(), Embers: r.int()}
	case tCarved:
		c := proto.Carved{World: r.int(), Seed: uint32(min(r.uint(), math.MaxUint32))}
		// A cell takes at least 3 + 16 bytes: a count past what is left is
		// refused before anything is made for it.
		if n := r.count(19); n > 0 {
			c.Cells = make([]proto.CarvedCell, n)
			for i := range c.Cells {
				c.Cells[i] = proto.CarvedCell{Block: r.cell(), Top: r.mask(), Second: r.mask()}
			}
		}
		m = c
	case tHealed:
		h := proto.Healed{World: r.int()}
		if n := r.count(3); n > 0 {
			h.Blocks = make([][3]int, n)
			for i := range h.Blocks {
				h.Blocks[i] = r.cell()
			}
		}
		m = h
	case tChallenge:
		c := Challenge{Version: r.int()}
		r.fill(c.Nonce[:])
		r.fill(c.Exchange[:])
		c.Password = r.byte() == 1
		m = c
	case tJoin:
		j := Join{Version: r.int(), Name: r.name()}
		r.fill(j.Key[:])
		r.fill(j.Sig[:])
		r.fill(j.Exchange[:])
		r.fill(j.Proof[:])
		m = j
	case tRefused:
		m = Refused{Reason: Reason(r.byte())}
	default:
		k := later.byKind[b[0]]
		if k == nil {
			return nil, fmt.Errorf("%w: its kind is %d", ErrMessage, b[0])
		}
		c := &codec{in: r}
		if m = k.read(c); c.err != nil {
			return nil, fmt.Errorf("%w: a message of kind %d: %v", ErrMessage, b[0], c.err)
		}
	}
	if !r.done() {
		return nil, fmt.Errorf("%w: a message of kind %d is too short or too long", ErrMessage, b[0])
	}
	return m, nil
}

// Write sends one message as a frame.
func Write(w io.Writer, m any) error {
	frame, err := Append(make([]byte, 4, 64), m)
	if err != nil {
		return err
	}
	if len(frame)-4 > MaxEvent {
		return fmt.Errorf("wire: a message of %d bytes is too long to send", len(frame)-4)
	}
	binary.LittleEndian.PutUint32(frame, uint32(len(frame)-4))
	_, err = w.Write(frame)
	return err
}

// Read takes one frame and parses it. A frame of more than limit bytes is
// refused before any of it is read.
func Read(r io.Reader, limit int) (any, error) {
	var head [4]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(head[:])
	if n == 0 || int64(n) > int64(limit) {
		return nil, fmt.Errorf("%w: a frame of %d bytes, where at most %d are allowed", ErrMessage, n, limit)
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return Parse(body)
}

// myBlock writes a player's own block (#297): its name, its size (0 for
// none), whether one face is used on all sides, its finish, then its
// pixels, which are size*size for each face.
func myBlock(dst []byte, b *myblock.Block) []byte {
	dst = append(binary.AppendUvarint(dst, uint64(len(b.Name))), b.Name...)
	same := byte(0)
	if b.Same {
		same = 1
	}
	dst = append(binary.AppendUvarint(dst, uint64(b.Size)), same, byte(b.Finish))
	return append(dst, b.Pixels...)
}

// myBlock reads what myBlock writes. The size must be 0 or a canvas size,
// so the pixels' length is known; whether the picture is one a player may
// have is myblock.Block.Check's to say.
func (r *reader) myBlock() myblock.Block {
	b := myblock.Block{Name: r.name()}
	b.Size = int(r.uint())
	b.Same, b.Finish = r.byte() == 1, myblock.Finish(r.byte())
	if b.Size != 0 && b.Size != myblock.Small && b.Size != myblock.Large {
		r.bad = true
		return myblock.Block{}
	}
	if b.Size > 0 {
		b.Pixels = append([]byte(nil), r.take(b.Size*b.Size*b.Faces())...)
	}
	return b
}
