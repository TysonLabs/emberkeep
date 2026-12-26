package creature

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
)

// Attack is what a creature does to players in a sparring run: the ground it
// covers, when it hits, how long it is open after, and how its middle
// travels. The server runs it and the game draws it, from these same
// numbers, which come from the creature's clip.
//
// Times are seconds from the start of the wind-up, when the ground is shown.
// The hit is at WindUp, when the ground is full (the clip's hit_ms, which
// may be a little after its windup_ms: #567); its travel may go on a
// little after it, as the Ember Lunge's skid does. Then the creature is open
// (stars) until OpenEnd, recovers until RecoverEnd, and may start its next
// wind-up Cooldown seconds after that. Lengths are in blocks.
type Attack struct {
	ID   int // its number in the protocol: proto.SeedlingHop and the others
	Name string

	Form   int     // combat.Circle, combat.Strip, combat.Sector or combat.Ring
	Radius float64 // of a circle: it is centred where the target stood when the wind-up started, or on the creature (Around); a sector's reach; a ring's outer edge
	Length float64 // of a strip, from the creature's middle towards where the target stood
	Width  float64 // of a strip, across
	Arc    float64 // of a sector, from the creature's middle towards where the target stood, in radians
	Inner  float64 // of a ring round the creature: its safe middle

	Range float64 // a creature starts a wind-up when its target is this near, between middles
	Harm  int     // the health a hit takes from a player
	// Slow is the share of their speed a player whose health the hit takes
	// keeps for SlowFor seconds (#578), or 0: it slows nobody.
	Slow, SlowFor float64

	WindUp     float64 // the hit
	Travel     float64 // when the creature's middle starts to move: inside the wind-up
	OpenEnd    float64 // the end of the open window, which starts at the hit
	RecoverEnd float64 // the end of the recovery
	Cooldown   float64 // after RecoverEnd, before the next wind-up may start
	// Of a special (Kind.Special), Cooldown is how long after RecoverEnd it
	// waits before the creature may use it again: long enough that its
	// ordinary attack comes between more than once.
	// Shell says that hits from the start of the wind-up to the hit take no
	// health: the creature is curled up.
	Shell bool
	// Parry says that a block raised just in time turns it away (#635): a
	// blow with the creature's body or with what it holds. A slam on the
	// ground, a burst round it and a shot are only blocked. The Watering Can
	// Splash and the Thorn Ring count too: they are all their bosses do.
	Parry bool

	// Path is how far the creature's middle has moved along the attack, by
	// time: straight lines between its steps, 0 before the first and the
	// last after it. The first step is at Travel, at 0 blocks.
	Path []Step
	// Leap says that the travel is not fixed: the creature lands on the
	// middle of its circle, wherever that is. Path is then drawn for a leap
	// as long as its last step, and Forward stretches it to the real one.
	Leap bool
	// Short is how near a strip's travel brings the creature's middle to
	// where its target stood, in blocks, or 0 for a travel that is fixed:
	// a long body stops with its head in front of its target and not
	// inside the player's eyes (#567). Path is then the longest travel,
	// and Forward shortens it.
	Short float64
	// Around says that a circle is centred on the creature, as a burst
	// round its body is, and not on where its target stood.
	Around bool
	// Lob is the speed of a seed the creature lobs at WindUp, in blocks a
	// second, or 0. A lobbed seed flies in an arc onto the circle, so the
	// hit is later than WindUp by its flight (Flight): enemy projectiles
	// travel 10 to 14 blocks a second (skill-shot rule 8).
	Lob float64
	// Own says the attack is not played from the creature's own clip of
	// it: the creature plays its kind's attack clip, stretched to the
	// attack's times (#325: a boss has many attacks and one body).
	Own bool
	// Hold is where in its own times the body waits with its blow raised when
	// the hit comes later than the attack's own (a combo's delayed step,
	// #635): the ground fills to the true hit. 0 slows the whole wind-up.
	Hold float64
	// ClipFrom and ClipHit are the part of the clip an Own attack plays,
	// when that is not the clip from its start to its hit: where the wind-up
	// starts, and where the blow lands.
	ClipFrom, ClipHit float64
	// Unmarked says that a game shows nothing on the ground for it: the
	// creature's wind-up, and what it throws, are all the warning. It is
	// for an ordinary attack, never for a big one.
	Unmarked bool
	// Throw and Lands are when, from the start of the wind-up, the creature
	// lets go of a bomb and when it comes down in the middle of its circle:
	// it lies there with its fuse burning until the hit, whatever the
	// distance. Both are 0 for an attack with none.
	Throw, Lands float64
	// Speed is how fast what it shoots along its strip flies, in blocks a
	// second: it reaches a player so much later than the hit, which is the
	// shot. 0 hits all along the strip at once.
	Speed float64
	// spring says this is a Spring-tier attack, whose wind-up has the
	// tier's stricter floor.
	spring bool
}

// The speeds a lobbed seed may fly at, in blocks a second (rule 8).
const (
	LobSlowest = 10.0
	LobFastest = 14.0
)

// Flight gives how long a lobbed seed takes to fly from a creature to the
// middle of its circle, toArea blocks away: 0 for an attack that does not
// lob.
func (a *Attack) Flight(toArea float64) float64 {
	if a.Lob <= 0 || !(toArea > 0) || math.IsInf(toArea, 0) {
		return 0
	}
	return toArea / a.Lob
}

// Clock gives the moment of the attack's own times, for Forward, t seconds
// after the start of a wind-up that is shift seconds longer than the attack's.
// A shorter one, of a Heroic boss (#635), is played as much faster, so the
// creature is where its hit is as it hits. A longer one moves at its own times,
// or waits at its Hold until the rest of it is due (a delayed blow).
func (a *Attack) Clock(t, shift float64) float64 {
	up := a.WindUp + shift
	switch {
	case a.holds(shift):
		return min(t, max(a.Hold, t-shift))
	case shift >= 0 || a.Lob > 0 || up <= 0:
		return t
	case t < up:
		return t * a.WindUp / up
	}
	return t - shift
}

// Step is a point of an attack's Path.
type Step struct {
	At      float64 // seconds from the start of the wind-up
	Forward float64 // blocks along the attack from where the creature stood at the start
}

// Forward gives how far the creature's middle has moved along the attack t
// seconds after the start of its wind-up, in blocks. toArea is how far the
// middle of the area was from the creature's middle when the wind-up
// started: a Leap travels exactly that far. For an attack that stops Short
// it is how far away its target stood, and the attack travels no farther
// than to Short from there; 0 is a target that is not known, and the whole
// Path. Another attack pays it no heed.
func (a *Attack) Forward(t, toArea float64) float64 {
	if len(a.Path) == 0 || !(t > a.Path[0].At) {
		return 0
	}
	f := a.Path[len(a.Path)-1].Forward
	for i := 1; i < len(a.Path); i++ {
		p, q := a.Path[i-1], a.Path[i]
		if t < q.At {
			f = p.Forward + (q.Forward-p.Forward)*(t-p.At)/(q.At-p.At)
			break
		}
	}
	if a.Leap {
		last := a.Path[len(a.Path)-1].Forward
		if !(toArea >= 0) || math.IsInf(toArea, 0) || last == 0 {
			return 0
		}
		f *= toArea / last
	}
	if a.Short > 0 && toArea > 0 {
		// Its farthest is not always its last: the scavenger and the myconid
		// spring back, and the phantom drifts (#578).
		most := 0.0
		for _, s := range a.Path {
			most = max(most, s.Forward)
		}
		if most > 0 {
			f *= min(1, max(0, toArea-a.Short)/most)
		}
	}
	return f
}

// Area gives the ground the attack covers, for a creature whose feet are
// at from and whose target stood at aim when the wind-up started. A strip
// runs from the creature towards aim. A circle is centred on aim, on the
// creature's ground, or on the creature for one Around it. A strip that
// stops Short has how far away aim is as its Radius: the strip's shape does
// not use it, and a game needs it for Forward. facing is the way from the
// creature to aim, which a game shows the creature turning to.
func (a *Attack) Area(from, aim [3]float64) (area combat.Area, facing float64) {
	facing = math.Atan2(aim[2]-from[2], aim[0]-from[0])
	area = combat.Area{Form: a.Form, Facing: facing, Radius: a.Radius, Length: a.Length, Width: a.Width, Arc: a.Arc, Inner: a.Inner}
	if a.Form == combat.Circle && !a.Around {
		area.At = [3]float64{aim[0], from[1], aim[2]}
	} else {
		area.At = from // a strip, a sector, a ring and a circle Around it start at the creature
	}
	if a.Short > 0 {
		area.Radius = math.Hypot(aim[0]-from[0], aim[2]-from[2])
	}
	return area, facing
}

// Check says what is wrong with an attack, if anything.
func (a *Attack) Check() error {
	switch {
	case a.Form == combat.Circle && !(a.Radius > 0 && a.Length == 0 && a.Width == 0 && a.Arc == 0 && a.Inner == 0):
		return fmt.Errorf("attack %q: a circle needs a radius and nothing else", a.Name)
	case a.Form == combat.Strip && !(a.Length > 0 && a.Width > 0 && a.Radius == 0 && a.Arc == 0 && a.Inner == 0):
		return fmt.Errorf("attack %q: a strip needs a length and a width and nothing else", a.Name)
	case a.Form == combat.Sector && !(a.Radius > 0 && a.Arc > 0 && a.Arc <= math.Pi && a.Length == 0 && a.Width == 0 && a.Inner == 0):
		return fmt.Errorf("attack %q: a sector needs a radius and an arc and nothing else", a.Name)
	case a.Form == combat.Ring && !(a.Inner >= 1.5 && a.Radius >= a.Inner+1 && a.Length == 0 && a.Width == 0 && a.Arc == 0):
		return fmt.Errorf("attack %q: a ring needs a radius and an inner radius and nothing else", a.Name)
	case a.Form < combat.Circle || a.Form > combat.Ring:
		return fmt.Errorf("attack %q has form %d", a.Name, a.Form)
	case a.Around && (a.Form != combat.Circle || a.Leap || a.Lob != 0):
		return fmt.Errorf("attack %q: only a circle that is not leapt or lobbed onto is around the creature", a.Name)
	case a.Short != 0 && !(a.Short > 0 && a.Form == combat.Strip && len(a.Path) > 0):
		return fmt.Errorf("attack %q: only a strip with a travel stops short of its target", a.Name)
	case a.Lob != 0 && !(a.Lob >= LobSlowest && a.Lob <= LobFastest && a.Form == combat.Circle):
		return fmt.Errorf("attack %q: a lob flies at %v to %v blocks a second onto a circle", a.Name, LobSlowest, LobFastest)
	case (a.Throw != 0 || a.Lands != 0) && !(a.Form == combat.Circle && a.Lob == 0 && 0 < a.Throw && a.Throw < a.Lands && a.Lands < a.WindUp):
		return fmt.Errorf("attack %q: a bomb is thrown onto a circle, lands, and then bursts", a.Name)
	case a.Speed != 0 && !(a.Speed > 0 && a.Form == combat.Strip):
		return fmt.Errorf("attack %q: a rocket flies along a strip", a.Name)
	case !(a.Range > 0) || a.Harm <= 0:
		return fmt.Errorf("attack %q needs a range and harm", a.Name)
	case a.spring && a.WindUp < SpringMinWindUp:
		return fmt.Errorf("attack %q: a Spring attack winds up for at least %v ms", a.Name, SpringMinWindUp*1000)
	case !(0 < a.WindUp && a.WindUp < a.OpenEnd && a.OpenEnd < a.RecoverEnd && a.Cooldown >= 0):
		return fmt.Errorf("attack %q: its times are out of order", a.Name)
	case len(a.Path) == 0 && (a.Travel != 0 || a.Leap):
		// A creature that stands where it is as it attacks has no path.
		return fmt.Errorf("attack %q: an attack with no path does not travel or leap", a.Name)
	case len(a.Path) > 0 && !(0 <= a.Travel && a.Travel < a.WindUp):
		return fmt.Errorf("attack %q: its times are out of order", a.Name)
	case len(a.Path) == 1 || len(a.Path) > 0 && (a.Path[0].At != a.Travel || a.Path[0].Forward != 0):
		return fmt.Errorf("attack %q: its path must start at its travel, at 0 blocks", a.Name)
	case a.Hold != 0 && !(0 < a.Hold && a.Hold < a.WindUp && (len(a.Path) == 0 || a.Hold <= a.Travel)):
		return fmt.Errorf("attack %q: it holds its blow raised before it travels and hits", a.Name)
	case a.ClipHit != 0 && !(a.Own && 0 <= a.ClipFrom && a.ClipFrom < a.ClipHit):
		return fmt.Errorf("attack %q: only an attack with no clip of its own plays a part of one", a.Name)
	case a.Leap && a.Form != combat.Circle:
		return fmt.Errorf("attack %q leaps, and only a circle is landed on", a.Name)
	}
	for i := 1; i < len(a.Path); i++ {
		if !(a.Path[i].At > a.Path[i-1].At) || a.Path[i].At > a.RecoverEnd {
			return fmt.Errorf("attack %q: step %d of its path is out of order", a.Name, i)
		}
	}
	return nil
}

// The attacks of the creatures in a sparring run. The ground, the times
// and the travel of an attack that a creature has are read from its clip
// (see attackClips), so the server and the game play the clip they draw.
// Range, harm and cooldown are estimates to tune in the playtest.
var (
	// SeedlingHop is the Sproutling's: it squashes, then leaps onto a
	// circle under where its target stood. Its clip is sproutling/hop.json.
	SeedlingHop = &Attack{ID: 1, Name: "Seedling Hop", Range: 5, Harm: 8, Cooldown: 2.0, Parry: true}
	// EmberLunge is the Cinderhound's: it crouches, then lunges down a
	// strip, and skids on a little after the hit. Its clip is
	// cinderhound/lunge.json. Its jaws are about 1.9 blocks ahead of its
	// middle, so at the hit they reach the far end of the strip.
	EmberLunge = &Attack{ID: 2, Name: "Ember Lunge", Range: 6, Harm: 12, Cooldown: 2.5, Parry: true}
	// BrambleRoll is the Brambleback's: it tucks into its shell, rolls to
	// the far end of a strip, and lands belly up. Its clip is
	// brambleback/roll.json (#325, the poses approved on #170).
	BrambleRoll = &Attack{ID: 3, Name: "Bramble Roll", Range: 8, Harm: 12, Cooldown: 3.0, Shell: true, spring: true, Parry: true}

	// The Spring dungeons' enemies (#325). Each attack's ground and times
	// are its clip's; the dungeon file (data/dungeons/spring.json) gives
	// a dungeon enemy's harm, range and wait.

	// MudLob is the Mire Newt's: it rears up and lobs a mud seed in an arc
	// onto a circle where its target stood (mire_newt/lob.json).
	MudLob = &Attack{ID: 4, Name: "Mud Lob", Range: 9, Harm: 8, Cooldown: 2.5, Lob: 12, spring: true}
	// ThornLob is the Bloom Spitter's: it draws back and spits a thorny
	// seed onto a circle where its target stood (bloom_spitter/spit.json).
	ThornLob = &Attack{ID: 5, Name: "Thorn Lob", Range: 10, Harm: 10, Cooldown: 2.2, Lob: 12, spring: true}
	// Splash is the Drowned Gardener's: it lifts its watering can and
	// tips three splashes in a row across where its target stood, with
	// room between them (drowned_gardener/splash.json; the server lays
	// the other two).
	Splash = &Attack{ID: 6, Name: "Watering Can Splash", Range: 10, Harm: 12, Cooldown: 2.5, Lob: 11, spring: true, Parry: true}
	// ThornRing is the Bloomwarden's: it crouches and bursts open, thorns
	// all round it with a safe middle (bloomwarden/bloom.json).
	ThornRing = &Attack{ID: 7, Name: "Thorn Ring", Range: 5.5, Harm: 14, Cooldown: 2.0, spring: true, Parry: true}
	// RootSweep is the Old Rootmother's: it raises its root arms and
	// sweeps a wide fan in front of it (old_rootmother/sweep.json).
	RootSweep = &Attack{ID: 8, Name: "Root Sweep", Range: 6.5, Harm: 14, Cooldown: 2.0, spring: true, Parry: true}
	// RootSlam is the Old Rootmother's other attack: a root bursts up in
	// a circle under where its target stood, the same body as its sweep.
	RootSlam = &Attack{
		Hold: 0.8,
		ID:   9, Name: "Root Slam", Form: combat.Circle, Radius: 2,
		Range: 10, Harm: 14, Cooldown: 2.0, Own: true, spring: true,
		WindUp: 1.2, OpenEnd: 1.9, RecoverEnd: 2.4,
	}

	// The Nature Elemental's (#325). It is rooted: it never travels. Its
	// clip is nature_elemental/slam.json; its other attacks play it too.
	// The boss's numbers (sizes, wind-ups, harm) are in the dungeon file;
	// these are its shapes as the game checks them.

	// ElementalSlam is Root Slam: a circle under every keeper.
	ElementalSlam = &Attack{ID: 10, Name: "Root Slam", Range: 40, Harm: 14, spring: true}
	// ElementalSweep is Root Sweep: a wide fan towards a keeper.
	ElementalSweep = &Attack{
		ID: 11, Name: "Root Sweep", Parry: true, Form: combat.Sector, Radius: 10, Arc: 110 * math.Pi / 180,
		Range: 40, Harm: 16, Own: true, spring: true,
		WindUp: 1.4, OpenEnd: 2.2, RecoverEnd: 2.8,
	}
	// ThornWalls are walls of thorns across the arena, with gaps.
	ThornWalls = &Attack{
		ID: 12, Name: "Thorn Walls", Form: combat.Strip, Length: 24, Width: 2,
		Range: 40, Harm: 16, Own: true, spring: true,
		WindUp: 1.6, OpenEnd: 2.4, RecoverEnd: 3.0,
	}
	// BloomBlast is a great circle round the boss: it charges, and its
	// glowing gold weak spot shows while it does.
	BloomBlast = &Attack{
		ID: 13, Name: "Bloom Blast", Form: combat.Circle, Radius: 7,
		Range: 40, Harm: 20, Own: true, spring: true,
		WindUp: 2.2, OpenEnd: 3.4, RecoverEnd: 4.0,
	}
	// FallingPetals are circles of petals falling round the keepers.
	FallingPetals = &Attack{
		ID: 14, Name: "Falling Petals", Form: combat.Circle, Radius: 1.8,
		Range: 40, Harm: 12, Own: true, spring: true,
		WindUp: 1.4, OpenEnd: 2.0, RecoverEnd: 2.4,
	}

	// The Bubbling Bog's (#567), for levels 5 to 7. Harm is the harm at
	// the creature's own level: no level band is to be put on it.

	// BounceSplat is the Barf Blob's: it leaps onto the middle of its
	// circle and splats (barf_blob/attack.json). Range is its longest leap:
	// the circle is where its target stood, never farther than that.
	BounceSplat = &Attack{ID: 15, Name: "Bounce-Splat", Range: 3, Harm: 8, Cooldown: 2.0}
	// StaffBolt is the Bog Goblin Mage's: the bolt leaves the staff 110 ms
	// after the wind-up's pose ends (bog_goblin_mage/attack.json).
	StaffBolt = &Attack{ID: 16, Name: "Staff Bolt", Range: 6, Harm: 14, Cooldown: 2.5}
	// ClawSwipe is the Swamp Bear's (swamp_bear/attack.json): as long as its
	// claws reach at the hit. A target who stands still in Range is hit: the
	// strip and half a keeper's width is 3 blocks.
	ClawSwipe = &Attack{ID: 17, Name: "Heavy Claw Swipe", Range: 2.95, Harm: 20, Cooldown: 2.5, Parry: true}
	// TripleBite is the Barf Hound's (barf_hound/attack.json). Its snout is
	// up to 3.16 blocks ahead of its middle in the skid, so Short leaves 0.9
	// between the snout and where its target stood.
	TripleBite = &Attack{ID: 18, Name: "Triple-Bite", Range: 5, Harm: 22, Cooldown: 2.5, Short: 4.05, Parry: true}

	// Their specials. Each has a clip of its own, special.json, which
	// attackClips does not name: a kind has one attack clip. Their ground
	// and times are written here, and
	// TestTheBogSpecialsAreTheirClips holds them to the clips.

	// BlobSpit is the Barf Blob's Burp-Spit.
	BlobSpit = &Attack{
		ID: 19, Name: "Burp-Spit", Form: combat.Strip, Length: 5, Width: 1.5,
		Range: 5, Harm: 10, Cooldown: 6,
		WindUp: 1, Travel: 0.92, OpenEnd: 1.65, RecoverEnd: 2.35,
		Path: []Step{{0.92, 0}, {1, 0.2}},
	}
	// BogHex is the Bog Goblin Mage's Bubbling Hex. Its burst is at the
	// middle of its circle, so it reaches as far as the Staff Bolt.
	BogHex = &Attack{
		ID: 20, Name: "Bubbling Hex", Form: combat.Circle, Radius: 3,
		Range: 6, Harm: 16, Cooldown: 8,
		WindUp: 1.25, Travel: 1.1, OpenEnd: 1.75, RecoverEnd: 2.3,
		Path: []Step{{1.1, 0}, {1.25, 0.15}},
	}
	// BogSlam is the Swamp Bear's: a circle round the bear, which reaches
	// a keeper whose middle is 3.5 away.
	BogSlam = &Attack{
		Hold: 1.05,
		ID:   21, Name: "Bog Slam", Form: combat.Circle, Radius: 3, Around: true,
		Range: 3.5, Harm: 24, Cooldown: 8,
		WindUp: 1.15, OpenEnd: 1.8, RecoverEnd: 2.55,
	}
	// SlimeLob is the Barf Hound's: the slime leaves its jaws at 950 ms,
	// and the hit is as it lands.
	SlimeLob = &Attack{
		Hold: 0.95,
		ID:   22, Name: "Slime-Lob", Form: combat.Circle, Radius: 2,
		Range: 6, Harm: 20, Cooldown: 7,
		WindUp: 1.5, Travel: 0.95, OpenEnd: 1.7, RecoverEnd: 2.3,
		Path: []Step{{0.95, 0}, {1.05, 0.3}},
	}

	// The Goblin Crags' (#575), for levels 4 to 6: each creature's attack,
	// attack.json, and its special, special.json. Their ground, times and
	// travel are their clips'. Harm is the harm at the creature's own
	// level, as the bog's is. Short leaves 0.9 blocks between the foremost
	// part of the body or the weapon and where the target stood.

	// ScrapSlash is the Goblin Scavenger's: it runs in, slashes twice and
	// springs back to where it stood. Its cleaver is at most 0.66 blocks
	// ahead of its middle, so it starts from near.
	ScrapSlash = &Attack{ID: 36, Name: "Scrap Slash", Range: 2.6, Harm: 10, Cooldown: 2.0, Short: 1.55, Parry: true}
	// SpinLeap is its special: a leap onto the middle of its circle, where
	// its target stood. The hit is as it comes down, before it lands.
	SpinLeap = &Attack{ID: 37, Name: "Spin Leap", Range: 4, Harm: 14, Cooldown: 7}
	// BombLob is the Goblin Sapper's: the bomb leaves its hand just before the hit.
	BombLob = &Attack{ID: 38, Name: "Bomb Lob", Range: 6, Harm: 12, Cooldown: 2.5}
	// BigBomb is its special: the burst is where its target stood.
	BigBomb = &Attack{ID: 39, Name: "Big Bomb", Range: 6, Harm: 16, Cooldown: 8}
	// CrystalBolt is the Goblin Shaman's: it leaves the staff just before the hit.
	CrystalBolt = &Attack{ID: 40, Name: "Crystal Bolt", Range: 6, Harm: 13, Cooldown: 2.5}
	// CrystalHex is its special: the burst is where its target stood.
	CrystalHex = &Attack{ID: 41, Name: "Crystal Hex", Range: 6, Harm: 16, Cooldown: 8}
	// ClubChop is the Crag Troll's: its club is at most 2.13 blocks ahead of
	// its middle. Range is where its whole travel still ends Short, and not
	// the end of its strip, which is longer than the club reaches.
	ClubChop = &Attack{ID: 42, Name: "Club Chop", Range: 3.5, Harm: 18, Cooldown: 2.5, Short: 3.05, Parry: true}
	// CragSlam is its special: a circle round it.
	CragSlam = &Attack{ID: 43, Name: "Crag Slam", Hold: 1.24, Range: 3.7, Harm: 22, Cooldown: 8, Around: true}
	// MaulChop is the Crystal Troll Boss's, as ClubChop is the Crag Troll's:
	// the head of its mace lands 3.4 to 5.3 blocks ahead of where it stood,
	// and its strip reaches as far.
	MaulChop = &Attack{ID: 44, Name: "Maul Chop", Range: 4.15, Harm: 22, Cooldown: 2.5, Short: 3.7, Parry: true}
	// CrystalSlam is its special: a circle round it.
	CrystalSlam = &Attack{ID: 45, Name: "Crystal Slam", Hold: 1.38, Range: 4.2, Harm: 25, Cooldown: 8, Around: true}

	// The Whispering Amberwood's (#576), for levels 7 to 9: each creature's
	// attack, attack.json, and its special, special.json. Their ground,
	// times and travel are their clips'. Harm is the harm at the creature's
	// own level, as the bog's is. Short leaves about 0.9 blocks between the
	// foremost part of the body or the weapon and where the target stood.
	// The Range of one with a Short is where its whole travel still ends
	// Short. A strip ends about half a block past what is seen to reach at
	// the hit, and so just hits a keeper at that Range who stands still
	// (Design, #576): change a Range, a Short and a strip together.

	// CapBash is the Lantern Myconid's: its cap is at most 0.7 blocks ahead
	// of its middle.
	CapBash = &Attack{ID: 46, Name: "Cap Bash", Range: 2.05, Harm: 12, Cooldown: 2, Short: 1.6, Parry: true}
	// SporeFlash is its special: a circle round it.
	SporeFlash = &Attack{ID: 47, Name: "Spore Flash", Range: 2.7, Harm: 16, Cooldown: 8, Around: true}
	// ScytheSweep is the Hollow Scarecrow's: its scythe is at most 0.97
	// blocks ahead of its middle.
	ScytheSweep = &Attack{ID: 48, Name: "Scythe Sweep", Range: 2.2, Harm: 16, Cooldown: 2, Short: 1.85, Parry: true}
	// HarvestWhirl is its special: a circle round it.
	HarvestWhirl = &Attack{ID: 49, Name: "Harvest Whirl", Range: 2.7, Harm: 20, Cooldown: 7, Around: true}
	// EmberSpark is the Shrine Wisp's: it draws back and flicks a spark from
	// where it floats.
	EmberSpark = &Attack{ID: 50, Name: "Ember Spark", Range: 6, Harm: 15, Cooldown: 2.5}
	// LureFlash is its special: a circle round it.
	LureFlash = &Attack{ID: 51, Name: "Lure Flash", Range: 3.2, Harm: 18, Cooldown: 8, Around: true}
	// BranchHaymaker is the Amber Treant's: its fist is at most 1.52 blocks
	// ahead of its middle.
	BranchHaymaker = &Attack{ID: 52, Name: "Branch Haymaker", Range: 2.75, Harm: 24, Cooldown: 2.5, Short: 2.4, Parry: true}
	// RootQuake is its special, the Root Slam: a circle round it. RootSlam
	// is the Old Rootmother's.
	RootQuake = &Attack{ID: 53, Name: "Root Slam", Hold: 1.45, Range: 4.2, Harm: 29, Cooldown: 8, Around: true}
	// ClawCombo is the Elder Owlbear's: its claws are at most 1.4 blocks
	// ahead of its middle as they swipe. It shows two swipes and hits once.
	ClawCombo = &Attack{ID: 54, Name: "Claw Combo", Range: 2.7, Harm: 26, Cooldown: 2.5, Short: 2.3, Parry: true}
	// WingGust is its special: a leap onto the middle of its circle, where
	// its target stood.
	WingGust = &Attack{ID: 55, Name: "Wing Gust", Hold: 1.05, Range: 3.5, Harm: 31, Cooldown: 8}

	// The mountain's (#578), for levels 9 and 10: each creature's attack,
	// attack.json, and its special, special.json. Their ground, times and
	// travel are their clips'. Harm is the harm at the creature's own
	// level, as the bog's is. Range is just over where the creature stands
	// to fight, and less than its strip and half a keeper's width, so a
	// keeper who stands still is hit. Short leaves 0.8 to 1.0 blocks between
	// the foremost part of the body or the weapon and where the target stood.

	// SwordChop is the Skeleton Warrior's: its sword is at most 0.75 blocks
	// ahead of its middle, so it steps in.
	SwordChop = &Attack{ID: 56, Name: "Sword Chop", Range: 2.55, Harm: 16, Cooldown: 2.3, Short: 1.6, Parry: true}
	// ShieldBash is its special: the shield goes ahead of it.
	ShieldBash = &Attack{ID: 57, Name: "Shield Bash", Range: 2.55, Harm: 19, Cooldown: 7, Short: 1.7, Parry: true}
	// EmberBolt is the Skeleton Mage's: it leaves the staff just before the hit.
	EmberBolt = &Attack{ID: 58, Name: "Ember Bolt", Range: 6, Harm: 18, Cooldown: 2.5}
	// LavaRing is its special: the ring is where its target stood.
	LavaRing = &Attack{ID: 59, Name: "Lava Ring", Range: 6, Harm: 21, Cooldown: 8}
	// PhantomReach is the Keep Phantom's: it drifts back a little after.
	PhantomReach = &Attack{ID: 60, Name: "Phantom Reach", Range: 2.55, Harm: 16, Cooldown: 2.5, Short: 1.36, Parry: true}
	// ChillPulse is its special: a circle round it, whose chill slows whom
	// it hurts, gently and for a moment (#578).
	ChillPulse = &Attack{ID: 61, Name: "Chill Pulse", Range: 3.3, Harm: 19, Cooldown: 8, Around: true, Slow: 0.75, SlowFor: 1.5}
	// DreadCleave is the Ashen Dread-Knight's: its greatsword is at most
	// 1.27 blocks ahead of its middle at the height of a keeper.
	DreadCleave = &Attack{ID: 62, Name: "Dread Cleave", Range: 2.95, Harm: 27, Cooldown: 2.8, Short: 1.85, Parry: true}
	// DreadSlam is its special: a circle round it.
	DreadSlam = &Attack{ID: 63, Name: "Dread Slam", Hold: 1.24, Range: 3.7, Harm: 32, Cooldown: 8, Around: true}
	// CinderBite is the Cinder Hatchling's: its snout is 1.23 blocks ahead
	// of its middle.
	CinderBite = &Attack{ID: 64, Name: "Cinder Bite", Range: 2.9, Harm: 11, Cooldown: 2.0, Short: 2.15, Parry: true}
	// SparkBreath is its special: the breath leaves its jaw just before the hit.
	SparkBreath = &Attack{ID: 65, Name: "Spark Breath", Range: 4, Harm: 14, Cooldown: 6}
	// ObsidianRake is the Obsidian Gargoyle's: its claws are at most 1.23
	// blocks ahead of its middle.
	ObsidianRake = &Attack{ID: 66, Name: "Obsidian Rake", Range: 2.95, Harm: 25, Cooldown: 2.6, Short: 1.78, Parry: true}
	// StoneSlam is its special: a leap onto the middle of its circle, where
	// its target stood. Its range is its longest leap.
	StoneSlam = &Attack{ID: 67, Name: "Stone Slam", Hold: 1.12, Range: 5, Harm: 30, Cooldown: 8}
)

// The Mossy Meadowlands' (#570), for levels 1 to 3. Harm is the harm at the
// creature's own level: no level band is to be put on it. Ground, times and
// travel are the clips'. Range, harm and cooldown are first values for Design
// and the playtest. A burst starts with its target hardly out of its circle,
// for a creature's burst is where the creature is.
var (
	// HopLunge is the meadow Sproutling's: SeedlingHop's body, a quicker
	// leap (sproutling/attack.json).
	HopLunge = &Attack{ID: 23, Name: "Headbutt Hop-Lunge", Range: 4, Harm: 5, Cooldown: 2.5, Parry: true}
	// PollenPop is its special: a burst round it.
	PollenPop = &Attack{ID: 24, Name: "Pollen Pop", Range: 2.2, Harm: 6, Cooldown: 8, Around: true}
	// AcornLob is the Acorn Slinger's.
	AcornLob = &Attack{ID: 25, Name: "Acorn Lob", Range: 14, Harm: 6, Cooldown: 2.8, Lob: 14, Unmarked: true}
	// AcornScatter is its special: three acorns fly out round it.
	AcornScatter = &Attack{ID: 26, Name: "Triple-Acorn Scatter", Range: 2.7, Harm: 8, Cooldown: 8, Around: true}
	// AcornBomb is one of its tricks: an acorn as big as itself, with a
	// fuse. A keeper can run from it, or send it back.
	AcornBomb = &Attack{ID: 68, Name: "Giant Acorn", Range: 12, Harm: 14, Cooldown: 10, Throw: 1.65, Lands: 2.55}
	// AcornBazooka is the other: an acorn out of a hollow log, far and fast.
	AcornBazooka = &Attack{ID: 69, Name: "Acorn Bazooka", Range: 22, Harm: 12, Cooldown: 12, Speed: 30}

	// The steps of the bosses' combos that are no attack by themselves
	// (#635, internal/combos).

	// SecondSwipe is the left claw's backhand that the clip of the Elder
	// Owlbear's Claw Combo shows after the first.
	SecondSwipe = &Attack{
		ID: 70, Name: "Second Swipe", Form: combat.Strip, Length: 2.3, Width: 3,
		Range: 2.7, Harm: 26, Cooldown: 2.5, Own: true, Parry: true,
		ClipFrom: 0.95, ClipHit: 1.25, WindUp: 0.7, OpenEnd: 1.2, RecoverEnd: 1.5,
	}
	// BloomBurst is the Bloomwarden's second shape: the middle that its
	// Thorn Ring leaves safe.
	BloomBurst = &Attack{
		ID: 71, Name: "Bloom Burst", Form: combat.Circle, Radius: 2.5, Around: true, Hold: 0.7,
		Range: 5.5, Harm: 14, Cooldown: 2.0, Own: true, spring: true,
		WindUp: 1, OpenEnd: 1.8, RecoverEnd: 2.3,
	}
	// HornCharge is the meadow Brambleback's. It has no shell up: it can be
	// hit all the way.
	HornCharge = &Attack{ID: 27, Name: "Horn Charge", Range: 6.5, Harm: 12, Cooldown: 3, Parry: true}
	// ThornShake is its special: a burst round it.
	ThornShake = &Attack{ID: 28, Name: "Thorn-Shake", Range: 2.7, Harm: 14, Cooldown: 8, Around: true}
	// StoneSweep is the Mossy Ruin Golem's.
	StoneSweep = &Attack{ID: 29, Name: "Heavy Stone-Fist Sweep", Range: 3.5, Harm: 16, Cooldown: 2.8, Parry: true}
	// RuinStomp is its special: a burst round it.
	RuinStomp = &Attack{ID: 30, Name: "Ruin Ground-Stomp", Hold: 1.18, Range: 3.7, Harm: 18, Cooldown: 9, Around: true}
	// CoilStrike is the Meadow Snake's, and all it has. In its Cooldown the
	// snake slithers away (the server's manner.flee).
	CoilStrike = &Attack{ID: 31, Name: "Coil Strike", Range: 2.8, Harm: 5, Cooldown: 3, Parry: true}
	// PrismSwoop is the Glasswing Moth's.
	PrismSwoop = &Attack{ID: 32, Name: "Prism Swoop", Range: 4.5, Harm: 6, Cooldown: 2.8, Parry: true}
	// DazzlingDust is its special: a burst round it.
	DazzlingDust = &Attack{ID: 33, Name: "Dazzling Dust", Range: 2.7, Harm: 8, Cooldown: 8, Around: true}
	// VineWhip is the Vine Lash's. It is rooted, so its reach is its strip's.
	VineWhip = &Attack{ID: 34, Name: "Vine Whip", Range: 4.5, Harm: 8, Cooldown: 2.5, Parry: true}
	// SpinLash is its special: a burst round it.
	SpinLash = &Attack{ID: 35, Name: "Blossom Spin-Lash", Range: 2.7, Harm: 10, Cooldown: 8, Around: true}
)

// attackClip is one attack and the clip it is played from.
type attackClip struct {
	attack       *Attack
	folder, clip string
}

// attackClips names the clip each attack is played from: the creature's
// folder and the clip's name.
var attackClips = []attackClip{
	{SeedlingHop, "sproutling", "hop"},
	{EmberLunge, "cinderhound", "lunge"},
	{BrambleRoll, "brambleback", "roll"},
	{AcornLob, "acorn_slinger", "attack"},
	{StoneSweep, "mossy_ruin_golem", "attack"},
	{CoilStrike, "meadow_snake", "attack"},
	{PrismSwoop, "glasswing_moth", "attack"},
	{VineWhip, "vine_lash", "attack"},
	{MudLob, "mire_newt", "lob"},
	{ThornLob, "bloom_spitter", "spit"},
	{Splash, "drowned_gardener", "splash"},
	{ThornRing, "bloomwarden", "bloom"},
	{RootSweep, "old_rootmother", "sweep"},
	{ElementalSlam, "nature_elemental", "slam"},
	{BounceSplat, "barf_blob", "attack"},
	{StaffBolt, "bog_goblin_mage", "attack"},
	{ClawSwipe, "swamp_bear", "attack"},
	{TripleBite, "barf_hound", "attack"},
	{ScrapSlash, "goblin_scavenger", "attack"},
	{BombLob, "goblin_sapper", "attack"},
	{CrystalBolt, "goblin_shaman", "attack"},
	{ClubChop, "crag_troll", "attack"},
	{MaulChop, "crystal_troll_boss", "attack"},
	{CapBash, "lantern_myconid", "attack"},
	{ScytheSweep, "hollow_scarecrow", "attack"},
	{EmberSpark, "shrine_wisp", "attack"},
	{BranchHaymaker, "amber_treant", "attack"},
	{ClawCombo, "elder_owlbear", "attack"},
	{SwordChop, "skeleton_warrior", "attack"},
	{EmberBolt, "skeleton_mage", "attack"},
	{PhantomReach, "keep_phantom", "attack"},
	{DreadCleave, "ashen_dread_knight", "attack"},
	{CinderBite, "cinder_hatchling", "attack"},
	{ObsidianRake, "obsidian_gargoyle", "attack"},
}

// specialClips names the clip each special is played from, as attackClips
// does for each attack: the second attack of a creature that has a
// special.json (#567).
var specialClips = []attackClip{
	{PollenPop, "sproutling", "special"},
	{AcornScatter, "acorn_slinger", "special"},
	{ThornShake, "brambleback", "special"},
	{RuinStomp, "mossy_ruin_golem", "special"},
	{DazzlingDust, "glasswing_moth", "special"},
	{SpinLash, "vine_lash", "special"},
	{BlobSpit, "barf_blob", "special"},
	{BogHex, "bog_goblin_mage", "special"},
	{BogSlam, "swamp_bear", "special"},
	{SlimeLob, "barf_hound", "special"},
	{SpinLeap, "goblin_scavenger", "special"},
	{BigBomb, "goblin_sapper", "special"},
	{CrystalHex, "goblin_shaman", "special"},
	{CragSlam, "crag_troll", "special"},
	{CrystalSlam, "crystal_troll_boss", "special"},
	{SporeFlash, "lantern_myconid", "special"},
	{HarvestWhirl, "hollow_scarecrow", "special"},
	{LureFlash, "shrine_wisp", "special"},
	{RootQuake, "amber_treant", "special"},
	{WingGust, "elder_owlbear", "special"},
	{ShieldBash, "skeleton_warrior", "special"},
	{LavaRing, "skeleton_mage", "special"},
	{ChillPulse, "keep_phantom", "special"},
	{DreadSlam, "ashen_dread_knight", "special"},
	{SparkBreath, "cinder_hatchling", "special"},
	{StoneSlam, "obsidian_gargoyle", "special"},
}

// wildClips names the clip of an attack that a creature makes on the open
// land in place of its Attack (#570): Kind.Wild.
var wildClips = []attackClip{
	{HopLunge, "sproutling", "attack"},
	{HornCharge, "brambleback", "attack"},
}

// trickClips names the clips of the attacks a creature has beside those:
// Kind.Tricks.
var trickClips = []attackClip{
	{AcornBomb, "acorn_slinger", "bomb"},
	{AcornBazooka, "acorn_slinger", "bazooka"},
}

// fromClip gives an attack its ground, its times and its travel from a
// clip: the hit is the clip's hit_ms, the creature is open from it to the
// end of the strike, and its root.forward keys are its Path. Its WindUp is
// the hit, not windup_ms, so that the server's hit, the ground filling up
// and the clip agree when the hit comes after the wind-up's pose (#567).
func (a *Attack) fromClip(k *Kind, c *Clip) error {
	switch {
	case c.Loop || c.Area == nil:
		return fmt.Errorf("%s is the clip of the attack %q, and it has no hit", c.Name, a.Name)
	}
	next := *a // a clip that is refused leaves the attack as it was
	next.Form, next.Radius, next.Length, next.Width = c.Area.Form, c.Area.Radius, c.Area.Length, c.Area.Width
	next.Arc, next.Inner = c.Area.Arc, c.Area.Inner
	next.WindUp, next.OpenEnd, next.RecoverEnd = c.Hit, c.OpenEnd(), c.Length()
	next.Path, next.Leap = c.travel(k), c.Leap
	next.Travel = 0
	if len(next.Path) > 0 {
		next.Travel = next.Path[0].At
	}
	if err := next.Check(); err != nil {
		return fmt.Errorf("%s: %w (its travel is its root.forward keys: at 0, then moving before the hit)", c.Name, err)
	}
	*a = next
	return nil
}

// BatSpeed is how fast an acorn that a keeper batted flies back, in blocks a
// second.
const BatSpeed = 18.0

// BombHome gives how long a giant acorn that a keeper sent back takes to
// come down on who threw it, so many blocks away, in seconds.
func BombHome(far float64) float64 { return math.Max(0.4, far/14) }

// BombBlast is how far from him it hurts the others of his pack.
const BombBlast = 2.4

// Attacks are the attacks built in, in the order of their numbers.
var Attacks = []*Attack{
	SeedlingHop, EmberLunge, BrambleRoll,
	MudLob, ThornLob, Splash, ThornRing, RootSweep, RootSlam,
	ElementalSlam, ElementalSweep, ThornWalls, BloomBlast, FallingPetals,
	BounceSplat, StaffBolt, ClawSwipe, TripleBite,
	BlobSpit, BogHex, BogSlam, SlimeLob,
	HopLunge, PollenPop, AcornLob, AcornScatter, HornCharge, ThornShake, StoneSweep, RuinStomp,
	CoilStrike, PrismSwoop, DazzlingDust, VineWhip, SpinLash,
	ScrapSlash, SpinLeap, BombLob, BigBomb, CrystalBolt, CrystalHex,
	ClubChop, CragSlam, MaulChop, CrystalSlam,
	CapBash, SporeFlash, ScytheSweep, HarvestWhirl, EmberSpark, LureFlash,
	BranchHaymaker, RootQuake, ClawCombo, WingGust,
	SwordChop, ShieldBash, EmberBolt, LavaRing, PhantomReach, ChillPulse,
	DreadCleave, DreadSlam, CinderBite, SparkBreath, ObsidianRake, StoneSlam,
	AcornBomb, AcornBazooka,
	SecondSwipe, BloomBurst,
}

// holds says whether a hit so much later is waited for with the blow raised.
func (a *Attack) holds(shift float64) bool { return a.Hold > 0 && shift > 0 && a.Lob == 0 }

// AttackNumbered gives the attack with a protocol number, or nil.
func AttackNumbered(id int) *Attack {
	for _, a := range Attacks {
		if a.ID == id {
			return a
		}
	}
	return nil
}
