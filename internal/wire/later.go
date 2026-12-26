package wire

import (
	"encoding/binary"
	"fmt"
	"reflect"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/madelook"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The messages from protocol 29 on. Each has one function that names its
// fields in order, and both writes and reads them, so the two cannot
// differ. A new message is a new kind and a new line in later, at the end.

// The first byte of each message of protocol 29.
const (
	// Quests (#461).
	tQuestAct    = 113
	tTalkAct     = 114
	tPropAct     = 115
	tJournal     = 116
	tQuestNote   = 117
	tTalkOpened  = 118
	tQuestReward = 119
	tQuestProp   = 120
	tCastAt      = 121
	tQuestMarker = 122
	tSceneState  = 123
	// Twists, keepsakes and made looks (#466, #477, #487).
	tPickTwist = 124
	tOutfit    = 125
	tUseCharm  = 126
	tCharmUsed = 127
	tSaveLook  = 128
	tLookAct   = 129
	tMadeLook  = 130
	tLooks     = 131
	// The shared skill code (#480).
	tHold       = 132
	tHolding    = 133
	tSpotMoved  = 134
	tSpotEnded  = 135
	tShotTurned = 136
	tLobStopped = 137
	tStatus     = 138
	tShoved     = 139
	tLaid       = 140
	tLaidGone   = 141
	tTouch      = 142
	// The Codex, the mixes and the Echoes (#483, #484, #486).
	tCodexMet  = 143
	tCodex     = 144
	tFirsts    = 145
	tCodexNote = 146
	tMixed     = 147
	tEmote     = 148
	tEmoted    = 149
	// The Old Keeper (#485).
	tLantern   = 150
	tHoldKey   = 151
	tKeyHeld   = 152
	tOldKeeper = 153
	// For sounds.
	tMotion   = 154
	tMotioned = 155
	tBuilt    = 156
	// The quests of 2.4 (#470, #471).
	tTalkAnswered = 157
	tQuestTold    = 158
	// The quests of 2.5 (#472, #473).
	tUseLasting = 159
	// A piece taken off (#604).
	tTakeOff = 173
	// Loot on the ground (#604).
	tLootDropped = 170
	tTakeLoot    = 171
	tLootNote    = 172
	// The perks (#604).
	tPerkSpark = 174
	// Armour stands (#604).
	tStandAct = 180
	tStand    = 181
	// Protocol 36 (proto/feats.go).
	tBlock      = 182
	tDuelAct    = 183
	tHeroicAct  = 184
	tWarp       = 185
	tPing       = 186
	tArrivalAct = 187
	tUseFitting = 188
	tParried    = 189
	tDuel       = 190
	tDuelScores = 191
	tHeroic     = 192
	tBestTimes  = 193
	tWaystones  = 194
	tWarpNote   = 195
	tPinged     = 196
	tArrival    = 197

	// The messages of protocol 37.
	tDrink   = 198
	tPotions = 199
	tOrb     = 200
	tOrbGone = 201
	tArena   = 202
)

var later = kinds(
	kind(tQuestAct, func(c *codec, m *proto.QuestAct) { c.int(&m.Act).id(&m.Quest).int(&m.Who) }),
	kind(tTalkAct, func(c *codec, m *proto.TalkAct) { c.int(&m.Act).id(&m.Who, &m.Quest, &m.Talk, &m.Choice) }),
	kind(tPropAct, func(c *codec, m *proto.PropAct) {
		c.int(&m.Act).id(&m.Quest, &m.Prop).int(&m.Spot).place(&m.At).real(&m.Turn).flag(&m.Flip)
	}),
	kind(tJournal, func(c *codec, m *proto.Journal) { record(c, &m.Journal, quest.Journal.Append, quest.ReadJournal) }),
	kind(tQuestNote, func(c *codec, m *proto.QuestNote) {
		c.int(&m.Note).id(&m.Quest, &m.Step).int(&m.Count, &m.Of, &m.Who).real(&m.At).id(&m.Prop).int(&m.Spot)
	}),
	kind(tTalkOpened, func(c *codec, m *proto.TalkOpened) { c.id(&m.Quest, &m.Talk, &m.Who).flag(&m.Small) }),
	kind(tQuestReward, func(c *codec, m *proto.QuestReward) {
		c.id(&m.Quest).int(&m.XP, &m.Essence).piece(&m.Piece).weapon(&m.Type)
	}),
	kind(tQuestProp, func(c *codec, m *proto.QuestProp) {
		c.id(&m.Quest, &m.Prop).int(&m.Spot, &m.State).place(&m.Pos).real(&m.Yaw).int(&m.Who).flag(&m.Flip).real(&m.From, &m.Until).int(&m.Look)
	}),
	kind(tCastAt, func(c *codec, m *proto.CastAt) {
		c.id(&m.Who).flag(&m.Shown, &m.Awake).place(&m.Pos).real(&m.Yaw).id(&m.Clip).int(&m.Sees).real(&m.At, &m.Size)
	}),
	kind(tQuestMarker, func(c *codec, m *proto.QuestMarker) {
		c.id(&m.Quest, &m.Step)
		list(c, &m.Marks, proto.MaxMarkers, 24, func(p *[3]float64) { c.place(p) })
		c.real(&m.Within)
	}),
	kind(tSceneState, func(c *codec, m *proto.SceneState) {
		c.id(&m.Quest, &m.Scene).int(&m.Phase).real(&m.From, &m.Until)
	}),

	kind(tTalkAnswered, func(c *codec, m *proto.TalkAnswered) { c.int(&m.Who).id(&m.Quest, &m.Talk, &m.Choice) }),
	kind(tQuestTold, func(c *codec, m *proto.QuestTold) { c.int(&m.Who).id(&m.Quest, &m.Step).real(&m.At) }),
	kind(tUseLasting, func(c *codec, m *proto.UseLasting) { c.id(&m.ID) }),
	kind(tTakeOff, func(c *codec, m *proto.TakeOff) { c.piece(&m.Piece) }),
	kind(tStandAct, func(c *codec, m *proto.StandAct) {
		do := int(m.Do)
		c.int(&do).stand(&m.At).piece(&m.Piece)
		m.Do = proto.StandDo(do)
	}),
	kind(tStand, func(c *codec, m *proto.Stand) {
		c.int(&m.Who).stand(&m.At).shown(&m.Gear).weapon(&m.Weapon)
	}),
	kind(tPickTwist, func(c *codec, m *proto.PickTwist) { c.weapon(&m.Type).int(&m.At, &m.Choice) }),
	kind(tOutfit, func(c *codec, m *proto.Outfit) {
		c.int(&m.Who)
		for i := range m.Twists.Picks {
			c.small(&m.Twists.Picks[i])
		}
		c.small(&m.Twists.Mastery)
		list(c, &m.Keepsakes, proto.MaxKeepsakes, 1, func(s *string) { c.id(s) })
		c.piece(&m.Look)
		c.shown(&m.Gear).flag(&m.Lantern)
	}),
	kind(tPerkSpark, func(c *codec, m *proto.PerkSpark) { c.int(&m.Who, &m.From, &m.To).real(&m.At, &m.Lands) }),
	kind(tUseCharm, func(c *codec, m *proto.UseCharm) { c.id(&m.Keepsake).place(&m.At) }),
	kind(tCharmUsed, func(c *codec, m *proto.CharmUsed) {
		c.int(&m.Who).id(&m.Keepsake).place(&m.At).real(&m.From, &m.Until)
	}),
	kind(tSaveLook, func(c *codec, m *proto.SaveLook) { record(c, &m.Look, madelook.Look.Append, madelook.ReadLook) }),
	kind(tLookAct, func(c *codec, m *proto.LookAct) { c.int(&m.Act).piece(&m.ID).weapon(&m.Type).int(&m.Who).flag(&m.Off) }),
	kind(tMadeLook, func(c *codec, m *proto.MadeLook) {
		c.int(&m.Who)
		record(c, &m.Look, madelook.Look.Append, madelook.ReadLook)
	}),
	kind(tLooks, func(c *codec, m *proto.Looks) {
		c.flag(&m.Refused)
		record(c, &m.Shelf, madelook.Shelf.Append, madelook.ReadShelf)
	}),

	kind(tHold, func(c *codec, m *proto.Hold) { c.int(&m.Skill).flag(&m.On) }),
	kind(tHolding, func(c *codec, m *proto.Holding) { c.int(&m.Who, &m.Skill).flag(&m.On).real(&m.At) }),
	kind(tSpotMoved, func(c *codec, m *proto.SpotMoved) { c.int(&m.ID).place(&m.Pos).real(&m.Yaw, &m.Time) }),
	kind(tSpotEnded, func(c *codec, m *proto.SpotEnded) { c.int(&m.ID, &m.Why).real(&m.Radius, &m.At) }),
	kind(tShotTurned, func(c *codec, m *proto.ShotTurned) {
		c.int(&m.ID, &m.How, &m.Thing).place(&m.Pos).place(&m.Dir).real(&m.Speed, &m.Range, &m.At)
	}),
	kind(tLobStopped, func(c *codec, m *proto.LobStopped) {
		c.int(&m.Thing, &m.By).flag(&m.Back).place(&m.Pos).real(&m.At).place(&m.Ground)
	}),
	kind(tStatus, func(c *codec, m *proto.Status) {
		c.int(&m.Who, &m.Thing, &m.What, &m.By).real(&m.Amount, &m.Until, &m.At)
	}),
	kind(tShoved, func(c *codec, m *proto.Shoved) {
		c.int(&m.Who, &m.Thing, &m.How).place(&m.To).real(&m.Rise, &m.From, &m.Until)
	}),
	kind(tLaid, func(c *codec, m *proto.Laid) {
		c.int(&m.ID, &m.Who, &m.What).weapon(&m.Type).int(&m.Skill, &m.Twist).place(&m.Pos).real(&m.Yaw).place(&m.Size)
		c.int(&m.Count).real(&m.From, &m.Until)
	}),
	kind(tLaidGone, func(c *codec, m *proto.LaidGone) { c.int(&m.ID, &m.By).real(&m.At) }),
	kind(tTouch, func(c *codec, m *proto.Touch) { c.int(&m.ID) }),

	kind(tCodexMet, func(c *codec, m *proto.CodexMet) { c.id(&m.Entry) }),
	kind(tCodex, func(c *codec, m *proto.Codex) { record(c, &m.Known, codex.Known.Append, codex.ReadKnown) }),
	kind(tFirsts, func(c *codec, m *proto.Firsts) { record(c, &m.Firsts, codex.Firsts.Append, codex.ReadFirsts) }),
	kind(tCodexNote, func(c *codec, m *proto.CodexNote) {
		c.int(&m.What).id(&m.Entry).int(&m.Leaves).flag(&m.First).real(&m.At)
	}),
	kind(tMixed, func(c *codec, m *proto.Mixed) { c.id(&m.Mix).int(&m.Who, &m.With).place(&m.Pos).real(&m.At) }),
	kind(tEmote, func(c *codec, m *proto.Emote) { c.id(&m.Echo).int(&m.With) }),
	kind(tEmoted, func(c *codec, m *proto.Emoted) { c.int(&m.Who).id(&m.Echo).int(&m.With).real(&m.At) }),

	kind(tLantern, func(c *codec, m *proto.Lantern) { c.real(&m.Full, &m.At) }),
	kind(tHoldKey, func(c *codec, m *proto.HoldKey) { c.flag(&m.On) }),
	kind(tKeyHeld, func(c *codec, m *proto.KeyHeld) { c.int(&m.Who).flag(&m.On).real(&m.From, &m.Until, &m.At) }),
	kind(tOldKeeper, func(c *codec, m *proto.OldKeeper) {
		c.int(&m.Phase)
		for i := range m.Parts {
			c.int(&m.Parts[i])
		}
		c.flag(&m.Alone, &m.Low).place(&m.Pos).real(&m.Yaw).place(&m.Aim).real(&m.Radius, &m.From, &m.Until)
	}),

	kind(tMotion, func(c *codec, m *proto.Motion) { c.int(&m.What).real(&m.Force) }),
	kind(tMotioned, func(c *codec, m *proto.Motioned) { c.int(&m.Who, &m.What).real(&m.Force).place(&m.Pos).real(&m.At) }),
	kind(tBuilt, func(c *codec, m *proto.Built) { c.int(&m.Who, &m.What).block(&m.Block).int(&m.Count).place(&m.Pos) }),

	kind(tLootDropped, func(c *codec, m *proto.LootDropped) {
		c.place(&m.From)
		list(c, &m.Drops, proto.MaxDrops, 44, func(d *proto.LootDrop) {
			it := &d.Item
			slot, rarity, tier := int(it.Slot), int(it.Rarity), int(it.Tier)
			c.int(&d.ID, &slot, &rarity, &tier, &it.Attack, &it.Defense, &it.Health)
			it.Slot, it.Rarity, it.Tier = loot.Slot(slot), loot.Rarity(rarity), loot.Tier(tier)
			c.id(&it.Perk, &it.Unique).weapon(&it.Weapon).flag(&it.TwoHanded).place(&d.To).real(&d.At).piece(&d.Seed)
		})
	}),
	kind(tTakeLoot, func(c *codec, m *proto.TakeLoot) { c.int(&m.ID) }),
	kind(tLootNote, func(c *codec, m *proto.LootNote) { c.int(&m.Note, &m.ID) }),
	kind(tBlock, func(c *codec, m *proto.Block) { c.flag(&m.On) }),
	kind(tDuelAct, func(c *codec, m *proto.DuelAct) { c.int(&m.Act, &m.Who, &m.Size).flag(&m.EqualGear) }),
	kind(tHeroicAct, func(c *codec, m *proto.HeroicAct) { c.id(&m.Boss).flag(&m.On) }),
	kind(tWarp, func(c *codec, m *proto.Warp) { c.id(&m.Waystone).int(&m.Who) }),
	kind(tPing, func(c *codec, m *proto.Ping) { c.int(&m.What).place(&m.At) }),
	kind(tArrivalAct, func(c *codec, m *proto.ArrivalAct) { c.int(&m.Act).weapon(&m.Type) }),
	kind(tUseFitting, func(c *codec, m *proto.UseFitting) { c.fitting(&m.Cell, &m.Fitting).flag(&m.Open) }),
	kind(tParried, func(c *codec, m *proto.Parried) { c.int(&m.Who, &m.Thing).real(&m.At) }),
	kind(tDuel, func(c *codec, m *proto.Duel) {
		c.int(&m.Run, &m.Phase, &m.Teams[0][0], &m.Teams[0][1], &m.Teams[1][0], &m.Teams[1][1])
		c.flag(&m.EqualGear).int(&m.Score[0], &m.Score[1]).real(&m.From, &m.Until)
	}),
	kind(tDuelScores, func(c *codec, m *proto.DuelScores) {
		list(c, &m.Scores, proto.MaxDuelScores, 3, func(s *proto.DuelScore) { c.int(&s.Who, &s.Wins, &s.Streak) })
	}),
	kind(tHeroic, func(c *codec, m *proto.Heroic) { c.id(&m.Boss).flag(&m.On).int(&m.Who).real(&m.From) }),
	kind(tBestTimes, func(c *codec, m *proto.BestTimes) { record(c, &m.Bests, feats.Bests.Append, feats.ReadBests) }),
	kind(tWaystones, func(c *codec, m *proto.Waystones) {
		record(c, &m.Lit, feats.Waystones.Append, feats.ReadWaystones)
		c.id(&m.New).int(&m.Who)
	}),
	kind(tWarpNote, func(c *codec, m *proto.WarpNote) { c.int(&m.Note).id(&m.Waystone).int(&m.Who) }),
	kind(tPinged, func(c *codec, m *proto.Pinged) { c.int(&m.Who, &m.What).place(&m.At).real(&m.Until) }),
	kind(tArrival, func(c *codec, m *proto.Arrival) { c.small((*uint8)(&m.Phase)).flag(&m.Lit).real(&m.From, &m.Until) }),
	kind(tDrink, func(*codec, *proto.Drink) {}),
	kind(tPotions, func(c *codec, m *proto.Potions) {
		c.int(&m.Charges, &m.Most).real(&m.Next, &m.From, &m.Until).int(&m.Refused)
	}),
	kind(tOrb, func(c *codec, m *proto.Orb) {
		c.int(&m.ID, &m.Source, &m.Thing).place(&m.Pos).real(&m.From, &m.Until)
	}),
	kind(tOrbGone, func(c *codec, m *proto.OrbGone) { c.int(&m.ID, &m.Why).real(&m.At) }),
	kind(tArena, func(c *codec, m *proto.Arena) {
		c.int(&m.Boss).place(&m.At).real(&m.Radius, &m.Half[0], &m.Half[1], &m.From, &m.Until)
		list(c, &m.Inside, proto.MaxKeepers, 1, func(v *int) { c.int(v) })
	}),
)

// message is how one kind is written and read.
type message struct {
	kind  byte
	of    reflect.Type
	write func(c *codec, m any)
	read  func(c *codec) any
}

type table struct {
	byKind [256]*message
	byType map[reflect.Type]*message
}

func kinds(ms ...message) table {
	t := table{byType: map[reflect.Type]*message{}}
	for i := range ms {
		m := &ms[i]
		if t.byKind[m.kind] != nil || t.byType[m.of] != nil {
			panic(fmt.Sprintf("wire: kind %d or %v is there twice", m.kind, m.of))
		}
		t.byKind[m.kind], t.byType[m.of] = m, m
	}
	return t
}

func kind[T any](k byte, fields func(c *codec, m *T)) message {
	return message{
		kind:  k,
		of:    reflect.TypeFor[T](),
		write: func(c *codec, m any) { v := m.(T); fields(c, &v) },
		read: func(c *codec) any {
			var v T
			fields(c, &v)
			return v
		},
	}
}

// append29 adds a message of protocol 29 or later.
func append29(dst []byte, m any) ([]byte, error) {
	k := later.byType[reflect.TypeOf(m)]
	if k == nil {
		return dst, fmt.Errorf("wire: %T is not a message", m)
	}
	c := &codec{out: append(dst, k.kind)}
	k.write(c, m)
	if c.err != nil {
		return dst, fmt.Errorf("%w: a %T: %v", ErrMessage, m, c.err)
	}
	return c.out, nil
}

// codec writes fields to out, or with in reads them. What it writes is
// checked where it would not be read again.
type codec struct {
	in  *reader
	out []byte
	err error
}

func (c *codec) int(vs ...*int) *codec {
	for _, v := range vs {
		if c.in != nil {
			*v = c.in.int()
		} else {
			c.out = binary.AppendUvarint(c.out, zig(*v))
		}
	}
	return c
}

func (c *codec) real(vs ...*float64) *codec {
	for _, v := range vs {
		if c.in != nil {
			*v = c.in.real()
		} else {
			c.out = reals(c.out, *v)
		}
	}
	return c
}

func (c *codec) place(v *[3]float64) *codec { return c.real(&v[0], &v[1], &v[2]) }

func (c *codec) flag(vs ...*bool) *codec {
	for _, v := range vs {
		switch {
		case c.in != nil:
			*v = c.in.flag()
		case *v:
			c.out = append(c.out, 1)
		default:
			c.out = append(c.out, 0)
		}
	}
	return c
}

// id is "" or an id: a quest's, an entry's, one of the cast's.
func (c *codec) id(vs ...*string) *codec {
	for _, v := range vs {
		if c.in != nil {
			*v = c.in.id()
			continue
		}
		if *v != "" && !dungeon.IDOK(*v) {
			c.err = fmt.Errorf("%q is not an id", *v)
		}
		c.out = id(c.out, *v)
	}
	return c
}

func (c *codec) small(v *uint8) *codec {
	if c.in != nil {
		*v = c.in.byte()
	} else {
		c.out = append(c.out, *v)
	}
	return c
}

func (c *codec) piece(v *uint32) *codec {
	if c.in != nil {
		*v = c.in.piece()
	} else {
		c.out = binary.AppendUvarint(c.out, uint64(*v))
	}
	return c
}

func (c *codec) weapon(v *progress.Type) *codec {
	n := int(*v)
	c.int(&n)
	*v = progress.Type(n)
	return c
}

func (c *codec) block(v *world.BlockID) *codec {
	if c.in != nil {
		*v = c.in.block()
	} else {
		c.out = binary.AppendUvarint(c.out, uint64(*v))
	}
	return c
}

// stand is where an armour stand is.
func (c *codec) stand(v *gear.Place) *codec {
	id := int(v.Fitting.ID)
	c.int(&v.Home[0], &v.Home[1], &v.Home[2], &id)
	v.Fitting.ID = world.FittingID(id)
	for i := range v.Fitting.At {
		c.small(&v.Fitting.At[i])
	}
	c.small(&v.Fitting.Turn).flag(&v.Fitting.Mirror)
	return c
}

// shown is what others see of gear, by slot.
func (c *codec) shown(v *[loot.Slots]gear.Shown) *codec {
	for i := range v {
		tier := int(v[i].Tier)
		c.int(&tier).id(&v[i].Unique)
		v[i].Tier = loot.Tier(tier)
	}
	return c
}

// fitting is a fitting and the block it is in, as in PlaceFitting.
func (c *codec) fitting(cell *[3]int, f *world.Fitting) *codec {
	if c.in != nil {
		*cell, *f = c.in.cell(), c.in.fitting()
	} else {
		c.out = fitting(c.out, *cell, *f)
	}
	return c
}

// list is how many and then each, at most most, of at least least bytes.
func list[T any](c *codec, l *[]T, most, least int, one func(v *T)) {
	n := len(*l)
	if c.in != nil {
		n = c.in.count(least)
		if n > most {
			c.in.bad = true
		}
		if c.in.bad || n == 0 {
			return
		}
		*l = make([]T, n)
	} else {
		if n > most {
			c.err = fmt.Errorf("a list of %d, and the most is %d", n, most)
		}
		c.out = binary.AppendUvarint(c.out, uint64(n))
	}
	for i := range *l {
		v := (*l)[i]
		one(&v)
		(*l)[i] = v
	}
}

// record is a record of another package, with a form of its own.
func record[T any](c *codec, v *T, write func(T, []byte) []byte, read func([]byte) (T, []byte, error)) {
	if c.in == nil {
		c.out = write(*v, c.out)
		return
	}
	if c.in.bad {
		return
	}
	got, rest, err := read(c.in.b)
	if err != nil {
		c.err, c.in.bad = err, true
		return
	}
	*v, c.in.b = got, rest
}
