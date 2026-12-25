package wire

import (
	"bytes"
	"errors"
	"io"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

func messages() []any {
	var nonce, key, exchange, proof [32]byte
	var sig [64]byte
	for i := range sig {
		sig[i] = byte(i + 1)
		nonce[i%32], key[i%32], exchange[i%32], proof[i%32] = byte(i), byte(200-i), byte(100+i), byte(3*i)
	}
	out := []any{
		proto.Break{Cell: [3]int{1, 2, 3}, Size: 2},
		proto.Break{Cell: [3]int{-1, 0, -2147483648}, Size: -5},
		proto.Place{Cell: [3]int{2239, 127, 0}, Size: 4, Block: world.Brick},
		proto.PlacePiece{Cell: [3]int{2239, 127, 0}, Sub: [3]int{0, 7, 3}, Size: 4, Block: world.Stone},
		proto.PlaceFitting{Cell: [3]int{2239, 127, 0}, Fitting: world.Fitting{ID: world.LitFitting, At: [3]uint8{15, 0, 9}, Turn: 3, Mirror: true}},
		proto.TakeFitting{Cell: [3]int{-1, 0, 4}, Fitting: world.Fitting{ID: 1}},
		proto.Paint{Cell: [3]int{2239, 127, 0}, Sub: [3]int{0, 7, 3}, Size: 64, Block: world.CustomBase + 3},
		proto.Cell{At: [3]int{7, 8, 9}, Data: new(world.World).AppendCell(nil, 7, 8, 9)},
		proto.SetBar{Seq: 1, Slots: [proto.BarSlots]proto.BarSlot{{Kind: proto.BarFitting, Index: 3001}}},
		proto.PlacePiece{Cell: [3]int{-1, 0, -2147483648}, Sub: [3]int{-9, 8, 2147483647}},
		proto.BreakPiece{Cell: [3]int{5, 6, 7}, Sub: [3]int{7, 0, 1}, Size: 2},
		proto.SaveBlueprint{Slot: 7, Name: "Tall stairs"},
		proto.SaveBlueprint{Slot: -1},
		proto.LoadBlueprint{Slot: 3},
		proto.DeleteBlueprint{Slot: 6},
		proto.EditStep{},
		proto.Undo{},
		proto.Redo{},
		proto.RenameBlueprint{Slot: 99, Name: "Big house"},
		proto.DuplicateBlueprint{Slot: 42},
		proto.ClearRoom{},
		proto.MirrorRoom{Axis: 2},
		proto.FillBox{Lo: [3]int{32, 32, 33}, Hi: [3]int{40, 41, 42}, Block: world.Brick},
		proto.ReplaceBox{Lo: [3]int{32, 32, 33}, Hi: [3]int{40, 41, 42}, From: world.Brick, To: world.Planks},
		proto.CopyBox{Lo: [3]int{-1, 32, 33}, Hi: [3]int{40, 41, 42}},
		proto.Stamp{Slot: -1, At: [3]int{1, 2, 3}, Turn: 1},
		proto.Stamp{Slot: 2, At: [3]int{1120, 40, -3}, Turn: 3, Mirror: true},
		proto.Blueprint{Slot: 1, Name: "Gate", Data: []byte{1, 0, 128, 128, 2, 0}},
		proto.Blueprint{Slot: 0, Data: []byte{}},
		proto.PaintBlock{Slot: 99, Block: myblock.Block{Name: "Lava", Size: myblock.Large, Finish: myblock.Outlined, Pixels: bytes.Repeat([]byte{myblock.Orange}, 3*32*32)}},
		proto.PaintBlock{Slot: 0, Block: myblock.Block{Size: myblock.Small, Same: true, Pixels: make([]byte, 16*16)}},
		proto.ForgetBlock{Slot: 4},
		proto.SetBar{Seq: 7, Slots: [proto.BarSlots]proto.BarSlot{{Kind: proto.BarBlock, Index: 2}, {Kind: proto.BarMyBlock, Index: 99}, {}, {Kind: proto.BarBlueprint, Index: 41}}},
		proto.Bar{Seq: 0, Slots: proto.DefaultBar()},
		proto.PickPerk{Family: progress.Bow, At: 3, Choice: 2},
		proto.PickMastery{Family: progress.EmberCenser, Choice: 1},
		proto.PickLoadout{Family: progress.Bow, Slots: [progress.BarSlots]uint8{8, 1, 0, 4}},
		proto.Progress{Character: grown(), XP: 25, Family: progress.FireStaff, For: proto.XPChest, At: [3]float64{12.5, 70, -3.25}},
		proto.Progress{Character: progress.New()},
		proto.SetWeapon{Family: progress.FireStaff},
		proto.Wielded{Who: 3, Family: progress.EmberCenser},
		proto.Strike{Skill: 1, Yaw: 0.5, Seed: 9, Point: [3]float64{10.5, 33, -4.25}},
		proto.Strike{Skill: 0, Yaw: 0.5, Seed: 11, Draw: 640},                    // the Bow's draw (#341)
		proto.Strike{Yaw: 0.5, Seed: 12, Target: [3]float64{10.5, 41.25, -4.25}}, // up at a tower (#505)
		proto.Moved{Pos: [3]float64{1, 2, 3}, Yaw: 0.5, Aim: 0.25, Rise: -0.75},
		proto.Blow{Who: 2, Skill: 1, Seed: 9, Family: progress.Bow, Point: [3]float64{1, 2, 3}},
		proto.Player{Who: 4, Name: "Dot", Pos: [3]float64{1, 2, 3}, Yaw: 1, Aim: 0.25, Weapon: progress.Bow},
		proto.Shot{ID: 41, Who: 2, Family: progress.Bow, Skill: 3, From: [3]float64{1, 40.5, 2}, Dir: [3]float64{0.6, 0, 0.8}, Speed: 30, Range: 24, At: 12.5},
		proto.ShotEnded{ID: 41, Pos: [3]float64{7, 40.5, 10}},
		proto.Spot{ID: 42, Who: 1, Family: progress.EmberCenser, Skill: 1, At: [3]float64{5, 30, 5}, Radius: 3, From: 2, Until: 7, Heal: true},
		proto.Spot{ID: 43, Who: 1, Family: progress.Bow, Skill: 1, At: [3]float64{5, 30, 5}, Radius: 2.5, From: 2, Until: 7, Patch: true},
		proto.Spot{ID: 44, Who: 1, Family: progress.FireStaff, Skill: 3, At: [3]float64{5, 30, 5}, From: 2, Until: 5, Length: 10, Width: 2, Yaw: 0.5},
		proto.Mended{Who: 2, By: 1, Heal: 4, Health: 88},
		proto.Equip{Piece: 7},
		proto.TakeOff{Piece: 7},
		proto.Craft{Slot: loot.Helm, Line: gear.Ranged},
		proto.Craft{Slot: loot.MainHand, Tier: loot.CragCrystal, Rarity: loot.Uncommon, Weapon: progress.GreatAxe},
		proto.UpgradePiece{Piece: math.MaxUint32},
		proto.Forge{Slot: loot.Amulet, Line: gear.Support},
		proto.BreakDown{Piece: 3},
		proto.Gild{Piece: 12},
		proto.Gear{Kit: geared(), Act: proto.ActGild, Piece: 10, Refused: proto.NotEnough},
		proto.Gear{Kit: gear.Start(gear.Built(), progress.Bow)},
		proto.Found{Found: gear.Found{Essence: 5, Materials: map[string]int{"root_fibre": 2}, Fragments: 1, Embers: 1,
			Pieces: []gear.Piece{{ID: 9, Slot: loot.Helm, Rarity: loot.Uncommon, Line: gear.Ranged, Numbers: loot.Numbers{Defense: 5, Health: 3}},
				{ID: 10, Slot: loot.Cape, Rarity: loot.Epic, Tier: loot.BogHide, Numbers: loot.Numbers{Defense: 9}, Perk: loot.MuckWalker}}}},
		proto.Found{Found: gear.Found{Essence: 1}},
		proto.ReplaceBox{Lo: [3]int{32, 32, 32}, Hi: [3]int{40, 40, 40}, From: world.Brick, To: world.CustomBase + 5},
		proto.MyBlock{Who: 3, Slot: 7, Block: myblock.Block{Name: "Stripes", Size: myblock.Small, Same: true, Finish: myblock.Speckled, Pixels: bytes.Repeat([]byte{myblock.Red, myblock.White}, 128)}},
		proto.MyBlock{Who: 3, Slot: 8},
		proto.Place{Cell: [3]int{1, 2, 3}, Size: 1, Block: world.CustomBase + 1799},
		proto.Chip{From: [3]float64{1.5, -2.25, 3}, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: 0.45},
		proto.Chip{From: [3]float64{math.Inf(1), 0, 0}, Reach: math.MaxFloat64},
		proto.Moved{Pos: [3]float64{1120.5, 33, 823.29}, Yaw: -3.1},
		proto.Moved{Pos: [3]float64{1, 2, 3}, Yaw: 0.5, Aim: -1.25},
		proto.Welcome{You: 1, Seed: 7, Players: 2, Zones: []zonefile.Placing{{ID: "bubbling_bog", Hexes: [][2]int{{2, 2}, {4, -1}}}, {ID: "another"}}, Layout: uint8(hexgrid.Home), KeepStage: 4, Chunks: 9},
		proto.Welcome{You: 3, Seed: math.MaxUint32, Players: 12, At: [3]float64{1, 2, 3}, Chunks: 19600},
		proto.Chunk{At: [3]int{69, 3, 0}, Data: []byte{1, 0, 128, 128, 2, 0}},
		proto.Chunk{At: [3]int{0, 0, 0}, Data: []byte{}},
		proto.Player{Who: 2, Name: "Ann the Second", Pos: [3]float64{4, 5, 6}, Yaw: 1},
		proto.Player{Who: 3, Name: "Bob", Pos: [3]float64{4, 5, 6}, Yaw: 1, Aim: 2.5},
		proto.Player{Who: 18, Name: strings.Repeat("界", proto.MaxName)},
		proto.Gone{Who: 7},
		proto.Stance{Fighting: true},
		proto.Stance{},
		proto.Travel{To: proto.Grounds},
		proto.Travel{To: -3},
		proto.Entered{World: proto.Grounds, At: [3]float64{64.5, 8, 56.5}, Yaw: 1.5, Chunks: 9},
		proto.Strike{Skill: 1, Yaw: -2.5, Seed: 4000000000},
		proto.Strike{Skill: 0, Combo: 1, Yaw: 0.75, Seed: 9},
		proto.Strike{Skill: 0, Combo: 2, At: 1003, Yaw: -1.5, Seed: 10},
		proto.Strike{Skill: -7, Yaw: math.Inf(-1)},
		proto.Stanced{Who: 3, Fighting: true},
		proto.Blow{Who: 18, Skill: 1, Seed: 77},
		proto.Blow{Who: 4, Skill: 0, Combo: 1, Seed: 78},
		proto.Blow{Who: 4, Skill: 0, Combo: 2, At: 1003, Seed: 79},
		proto.Roll{},
		proto.BlowCancelled{Who: 18, Seed: 77},
		proto.Thing{ID: 1, Kind: proto.Dummy, Pos: [3]float64{1120.5, 40, 1100.25}, Yaw: 1.5, Health: 75, Most: 100},
		proto.Thing{ID: -1, Health: -5},
		proto.Thing{ID: 4, Kind: proto.Sproutling, Pos: [3]float64{103.5, 8, 103.5}, Yaw: -2.356, Health: 20, Most: 20, Since: 12.75, Level: 9},
		proto.Hurt{ID: 1, By: 2, Harm: 25, Health: 0},
		proto.Hurt{ID: 3, By: 1, Harm: 20, Health: 80, Weak: true},
		proto.Spar{Act: proto.SparStart},
		proto.Spar{Act: proto.SparAgain},
		proto.Spar{Act: -9},
		proto.SparState{Run: 2, Phase: proto.SparBanner, Wave: 1, Waves: 3, From: 30.5, Until: 32.94},
		proto.SparState{},
		proto.ThingMoved{ID: 5, Pos: [3]float64{96.5, 8, 106.5}, Yaw: 4.71},
		proto.Vanished{ID: 5, At: 81.25, Fade: true},
		proto.Vanished{ID: 1},
		proto.WindUp{ID: 5, Attack: proto.EmberLunge, Form: proto.Strip, At: [3]float64{96.5, 8, 106.5}, Facing: -1.57,
			Length: 6, Width: 1.5, Start: 40.05, WindUp: 0.8},
		proto.WindUp{ID: 4, Attack: proto.SeedlingHop, Form: proto.Circle, At: [3]float64{99, 8, 95}, Facing: 3, Radius: 1.5, Start: 41, WindUp: 1},
		proto.Landed{ID: 5, At: 40.85},
		proto.Opened{ID: 5, At: 40.85, Until: 42.25},
		proto.Closed{ID: 5, At: 42.25},
		proto.Cancelled{ID: 4, At: 41.5},
		proto.PlayerHurt{Who: 2, By: 5, Harm: 12, Health: 88, At: 40.85},
		proto.Downed{Who: 2, At: 50, UpAt: 53},
		proto.Up{Who: 2, Pos: [3]float64{94, 8, 96.5}, Yaw: 0, Health: 50, SafeUntil: 54.5},
		proto.Vitals{Who: 3, Health: 100, Most: 100},
		proto.Clock{Phase: 0.8125, Length: 1200},
		proto.Clock{},
		proto.Dodged{Who: 3, ID: 5, Count: 7, At: 40.85},
		proto.Embers{Who: 3, Dodges: 9, Embers: 3},
		proto.Carved{World: proto.Grounds, Seed: 4000000000, Cells: []proto.CarvedCell{
			{Block: [3]int{99, 7, 96}, Top: 0x00183C3C18000000, Second: 0x0000181800000000},
			{Block: [3]int{100, 7, 96}, Top: math.MaxUint64, Second: 1},
		}},
		proto.Carved{World: proto.Grounds},
		proto.Healed{World: proto.Grounds, Blocks: [][3]int{{99, 7, 96}, {-1, 0, 2239}}},
		proto.Healed{},
		proto.DungeonAct{Act: proto.DungeonGo, ID: "root_cellar"},
		proto.DungeonAct{Act: proto.DungeonLeave},
		proto.DungeonState{Run: 3, Dungeon: "old_tree_hollow", Phase: proto.DungeonFight, Room: 2, Rooms: 5, From: 12.5},
		proto.DungeonState{},
		proto.DungeonNote{Note: proto.NoteLocked, First: true, At: 40.5},
		proto.DungeonNote{Note: proto.NoteChallenge, Challenge: "untouched_garden", At: 99},
		proto.DungeonHaul{XP: 215, Found: gear.Found{Essence: 14, Materials: map[string]int{"root_fibre": 3}}},
		proto.Deeds{Deeds: dungeon.Deeds{Cleared: []string{"glasshouse", "root_cellar"}, Done: []string{"lights_out"}, Day: 20442, Today: []string{"root_cellar"}}},
		proto.Deeds{},
		proto.KeepStage{Stage: 4},
		proto.UseSecret{ID: "root_store_lever"},
		proto.Secrets{Finds: keep.Finds{Keys: []string{"gardeners_key", "smiths_key"}, Found: []string{"herb_nook"}}},
		proto.Secrets{},
		proto.SecretNote{Note: proto.SecretFound, ID: "herb_nook", Who: 3, Name: "Mira"},
		proto.Prop{ID: 77, Kind: int(dungeon.Lantern), Pos: [3]float64{152.3, 19, 170.5}, Yaw: 3.14, State: 1},
		// #325: the new shapes, a lob, the boss and the hearth.
		proto.WindUp{ID: 9, Attack: proto.ElementalSweep, Form: proto.Sector, At: [3]float64{160.5, 16, 300}, Facing: 1.2, Radius: 10, Start: 80, WindUp: 1.4, Arc: 1.92},
		proto.WindUp{ID: 8, Attack: proto.ThornRing, Form: proto.Ring, At: [3]float64{160.5, 16, 200}, Radius: 6, Inner: 2.5, Start: 3, WindUp: 1},
		proto.WindUp{ID: 7, Attack: proto.MudLob, Form: proto.Circle, At: [3]float64{150, 16, 180}, Radius: 1.5, Start: 3, WindUp: 1.25, Lob: 12},
		proto.Boss{ID: 40, Kind: proto.NatureElemental, Phase: proto.PhaseBlossom, Health: 777, Weak: [2]float64{10, 12.2},
			Mend: [2]float64{20, 23}, MendAt: [3]float64{160.5, 16, 300}, MendRadius: 4.5},
		proto.Boss{ID: 12, Kind: proto.Bloomwarden, Phase: -1, Health: 200},
		proto.UpgradeHearth{},
		// #326: parties, revive and second winds.
		proto.PartyAct{Act: proto.PartyInvite, Who: 3},
		proto.PartyAct{Act: proto.PartyLeave},
		proto.Party{
			Members: []proto.PartyKeeper{{Who: 1, Name: "Ada", Weapon: progress.Bow}, {Who: 4, Name: "Bo Bo", Weapon: progress.EmberCenser}},
			Invites: []proto.PartyKeeper{{Who: 2, Name: "Cy", Weapon: progress.FireStaff}},
			Keepers: []proto.PartyKeeper{{Who: 2, Name: "Cy", Weapon: progress.FireStaff, Invited: true}},
		},
		proto.Party{},
		proto.Revive{Who: 2, Share: 0.25, Rate: 1.0 / 3, At: 44.5},
		proto.Guarded{Who: 3, From: 12.12, Until: 14.62},
		proto.Warded{Who: 2, By: 4, Left: 18, Until: 30.5},
		proto.Pinned{Thing: 7, Until: 41.25},
		proto.WardState{Name: "Garden Ward", Levels: [2]int{1, 3}},
		proto.WardState{Home: true},
		proto.OpenChest{ID: "garden_chest_west"},
		proto.BountyAct{Act: proto.BountyClaim, ID: "garden_sweep"},
		proto.KeepChests{Chests: []proto.ChestSpot{{ID: "garden_chest_west", Pos: [3]float64{716.5, 308, 842.5}, Level: 3}, {ID: "herb_nook", Pos: [3]float64{1, 2, 3}, Level: 2, Secret: true}}},
		proto.KeepChests{},
		proto.KeepLedger{Day: 20441, Offers: []string{"garden_sweep", "chest_hunt", "spire_reach"}, Ledger: keep.Ledger{Day: 20441,
			Bounties: []keep.Taken{{ID: "garden_sweep", Count: 8, Claimed: true}}, Chests: []keep.Opened{{ID: "garden_chest_west", Day: 20441}}}},
		proto.KeepLedger{Day: -2},
		proto.KeepNote{Note: proto.NoteDone, ID: "garden_sweep", Count: 8},
		proto.StepAside{},
		proto.DungeonState{Run: 4, Dungeon: "glasshouse", Phase: proto.DungeonFell, Room: 1, Rooms: 4, From: 9, Until: 129, Winds: 1, WindsMost: 2},
		proto.DungeonNote{Note: proto.NoteFamily, Who: [2]int{1, 4}, At: 3},
		proto.DungeonNote{Note: proto.NoteHome, Who: [2]int{2, 0}, Name: "Cy", At: 3},
		proto.Gear{Kit: gear.Kit{Materials: map[string]int{}, Embers: 1, EndBossDry: 6}, Act: proto.ActHearth, Refused: proto.NotAgain},
		proto.Deeds{Deeds: dungeon.Deeds{Hearth: 1}},
		Challenge{Version: proto.Version, Nonce: nonce, Exchange: exchange, Password: true},
		Challenge{},
		Join{Version: 2, Name: "Bob", Key: key, Sig: sig, Exchange: exchange, Proof: proof},
		Refused{Reason: Password},
	}
	return append(out, laterMessages()...)
}

func same(a, b any) bool {
	if ca, ok := a.(proto.Chunk); ok {
		cb, ok := b.(proto.Chunk)
		return ok && ca.At == cb.At && bytes.Equal(ca.Data, cb.Data)
	}
	return reflect.DeepEqual(a, b)
}

func TestEveryMessageGoesToBytesAndBack(t *testing.T) {
	var stream bytes.Buffer
	for _, m := range messages() {
		b, err := Append(nil, m)
		if err != nil {
			t.Fatalf("%#v: %v", m, err)
		}
		got, err := Parse(b)
		if err != nil || !same(got, m) {
			t.Errorf("%#v came back as %#v, %v", m, got, err)
		}
		// Cut short anywhere, or with a byte more, it is not a message.
		_, isChunk := m.(proto.Chunk)
		_, isCell := m.(proto.Cell)
		isChunk = isChunk || isCell
		bp, isBlueprint := m.(proto.Blueprint)
		for n := 0; n < len(b); n++ {
			if isChunk && n >= 4 || isBlueprint && n >= len(b)-len(bp.Data) {
				break // the rest of a chunk, a block or a blueprint is its blocks, of any length
			}
			if _, err := Parse(b[:n]); !errors.Is(err, ErrMessage) {
				t.Errorf("%T cut to %d of %d bytes was read: %v", m, n, len(b), err)
			}
		}
		if !isChunk && !isBlueprint {
			if _, err := Parse(append(b, 0)); !errors.Is(err, ErrMessage) {
				t.Errorf("%T with a byte more was read", m)
			}
		}
		if err := Write(&stream, m); err != nil {
			t.Fatal(err)
		}
	}
	// As frames, one after another on a connection.
	for _, m := range messages() {
		got, err := Read(&stream, MaxEvent)
		if err != nil || !same(got, m) {
			t.Fatalf("from the stream %#v came as %#v, %v", m, got, err)
		}
	}
	if _, err := Read(&stream, MaxEvent); err != io.EOF {
		t.Errorf("after the last frame: %v", err)
	}
}

func TestWhatIsNotAMessage(t *testing.T) {
	if _, err := Append(nil, "hello"); err == nil {
		t.Error("a string was sent as a message")
	}
	if _, err := Append(nil, nil); err == nil {
		t.Error("nothing was sent as a message")
	}
	long, _ := Append(nil, proto.Player{Who: 1, Name: strings.Repeat("界", proto.MaxName+1)})
	huge := []byte{tGone, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}
	for name, b := range map[string][]byte{
		"nothing":                   nil,
		"an unknown kind":           {99, 1, 2, 3},
		"kind zero":                 {0},
		"a name that is too long":   long,
		"a number over 32 bits":     huge,
		"a varint with no end":      {tGone, 0x80, 0x80, 0x80},
		"a flag that is not one":    {tStance, 2},
		"a stance with no flag":     {tStance},
		"a strike cut short":        {tStrike, 2, 0, 0, 0},
		"a stance with more":        {tStance, 1, 0},
		"a hurt cut short":          {tHurt, 2, 4},
		"a fade that is not one":    {tVanished, 2, 0, 0, 0, 0, 0, 0, 0, 0, 2},
		"a wind-up cut short":       {tWindUp, 2, 2, 2, 0, 0, 0, 0},
		"a kind between the tags":   {35},
		"a carve with too many":     {tCarved, 2, 0, 0x7f, 0, 0, 0},
		"a carve with a huge count": {tCarved, 2, 0, 0xff, 0xff, 0xff, 0xff, 0x0f},
		"a heal with too many":      {tHealed, 2, 3, 0, 0, 0},
		"a chest that is no id":     {tOpenChest, 3, 'A', 'b', 'c'},
		"a chest id too long":       append([]byte{tOpenChest, 33}, bytes.Repeat([]byte{'a'}, 33)...),
		"a bounty of no id":         {tBountyAct, 0, 0},
		"too many chests":           append([]byte{tKeepChests, 0x81, 0x01}, bytes.Repeat([]byte{1, 'a', 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 129)...),
		"a ledger that is not one":  {tKeepLedger, 2, 0, 2},
		"a ledger out of order":     append([]byte{tKeepLedger, 0, 0}, keep.Ledger{Chests: []keep.Opened{{ID: "b"}, {ID: "a"}}}.Append(nil)...),
	} {
		if m, err := Parse(b); !errors.Is(err, ErrMessage) {
			t.Errorf("%s was read as %#v", name, m)
		}
	}
	// Frames: the length is checked before anything is read or kept.
	for name, c := range map[string]struct {
		frame []byte
		limit int
	}{
		"a frame over the limit": {[]byte{200, 0, 0, 0, 1, 2}, MaxRequest},
		"a frame of 4 GB":        {[]byte{0xff, 0xff, 0xff, 0xff}, MaxEvent},
		"a frame of nothing":     {[]byte{0, 0, 0, 0}, MaxEvent},
		"a frame that stops":     {[]byte{9, 0, 0, 0, tGone}, MaxEvent},
		"a length that stops":    {[]byte{9, 0}, MaxEvent},
		"a frame of rubbish":     {[]byte{2, 0, 0, 0, 99, 99}, MaxEvent},
	} {
		if m, err := Read(bytes.NewReader(c.frame), c.limit); err == nil || err == io.EOF {
			t.Errorf("%s was read as %#v, %v", name, m, err)
		}
	}
	// Every request fits the limit a server reads requests with, and a
	// Join fits its own.
	for _, m := range messages() {
		b, _ := Append(nil, m)
		switch m.(type) {
		case proto.Request:
			if len(b) > MaxRequest {
				t.Errorf("%T takes %d bytes, over the limit for a request", m, len(b))
			}
		case Join:
			if len(b) > MaxJoin {
				t.Errorf("a Join takes %d bytes", len(b))
			}
		}
	}
	for r := Other; r <= Busy+1; r++ {
		if r.String() == "" {
			t.Errorf("reason %d says nothing", r)
		}
	}
}

// TestCarvingIsSmallOnTheWire checks the sizes the network budget is
// worked out from (design §3.7): about 22 bytes for each carved block of
// the training grounds and about 6 for each that grows back.
func TestCarvingIsSmallOnTheWire(t *testing.T) {
	cell := proto.CarvedCell{Block: [3]int{110, 7, 83}, Top: math.MaxUint64, Second: math.MaxUint64}
	one, _ := Append(nil, proto.Carved{World: proto.Grounds, Seed: math.MaxUint32, Cells: []proto.CarvedCell{cell}})
	ten, _ := Append(nil, proto.Carved{World: proto.Grounds, Seed: math.MaxUint32, Cells: slices.Repeat([]proto.CarvedCell{cell}, 10)})
	if per := (len(ten) - len(one)) / 9; per > 22 {
		t.Errorf("a carved block takes %d bytes, more than 22", per)
	}
	if len(ten) > 240 {
		t.Errorf("a Carved of 10 blocks takes %d bytes, more than 240", len(ten))
	}
	heal1, _ := Append(nil, proto.Healed{World: proto.Grounds, Blocks: [][3]int{{110, 7, 83}}})
	heal2, _ := Append(nil, proto.Healed{World: proto.Grounds, Blocks: [][3]int{{110, 7, 83}, {110, 7, 83}}})
	if per := len(heal2) - len(heal1); per > 6 {
		t.Errorf("a healed block takes %d bytes, more than 6", per)
	}
}

func FuzzParse(f *testing.F) {
	for _, m := range messages() {
		b, _ := Append(nil, m)
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := Parse(b)
		if err != nil {
			return
		}
		// What was read goes back to bytes, and those read as the same.
		again, err := Append(nil, m)
		if err != nil {
			t.Fatalf("%#v was read and cannot be written: %v", m, err)
		}
		m2, err := Parse(again)
		if err != nil {
			t.Fatalf("%#v written again is not a message: %v", m, err)
		}
		a1, _ := Append(nil, m2)
		if !bytes.Equal(again, a1) {
			t.Fatalf("%#v does not come back the same", m)
		}
	})
}

// geared is a keeper's kit with materials, essence, a gilded Epic piece worn
// and a piece of a tier.
func geared() gear.Kit {
	k := gear.Start(gear.Built(), progress.FireStaff)
	k.Essence, k.Fragments, k.Embers = 12, 3, 1
	k.Materials["bright_sap"], k.Materials["root_fibre"] = 2, 9
	k.Pieces = append(k.Pieces, gear.Piece{ID: k.Next, Slot: loot.Chest, Rarity: loot.Epic, Line: gear.Magic, Numbers: loot.Numbers{Defense: 16, Health: 15}, Gild: 2},
		gear.Piece{ID: k.Next + 1, Slot: loot.Ring, Rarity: loot.Rare, Tier: loot.AmberGilt, Numbers: loot.Numbers{Attack: 4}})
	k.Worn[loot.Chest] = k.Next
	k.Next += 2
	return k
}

// grown is a keeper part of the way through Season 1, with picks.
func grown() progress.Character {
	t := progress.Built()
	c := progress.New()
	c.Hand = progress.FireStaff
	c.Gain(t, 1800)
	c.SparGain(t, 20441)
	if err := c.PickPerk(t, progress.FireStaff, 1, 2); err != nil {
		panic(err)
	}
	return c
}

// The largest chunk there can be fits in one message, and a wrong fitting
// is no message.
func TestTheLargestChunkFits(t *testing.T) {
	if world.MaxChunkBytes+64 > MaxEvent {
		t.Errorf("a chunk may take %d bytes, a message %d", world.MaxChunkBytes, MaxEvent)
	}
	good, err := Append(nil, proto.PlaceFitting{Fitting: world.Fitting{ID: 7, Turn: 3}})
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []struct{ back, to int }{{2, 4}, {1, 2}, {3, 16}, {5, 16}} {
		bad := append([]byte(nil), good...)
		bad[len(bad)-change.back] = byte(change.to)
		if _, err := Parse(bad); err == nil {
			t.Errorf("a fitting with byte %d from the end %d was read", change.back, change.to)
		}
	}
}
