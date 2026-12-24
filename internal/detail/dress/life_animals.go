package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/daytime"
)

// The hens and the cats are the keepers', not wildlife: they live by the
// clock. Where each one is comes from the server's time of day and
// nothing else, so all players see the same cat on the same bench, and
// nothing is sent. What they do about a keeper who is near is the
// client's, small, and goes back to the clock's place.

// LifeClock is a moment of the land's day.
type LifeClock struct {
	T   float64 // seconds since sunrise
	Day float64 // the seconds of a whole day
}

// LifeClockAt gives the moment of an hour, for a day of that many seconds.
func LifeClockAt(hour, day float64) LifeClock {
	return LifeClock{T: daytime.Built().Phase(hour) * day, Day: day}
}

func (c LifeClock) at(hour float64) float64 { return daytime.Built().Phase(hour) * c.Day }

// LifePose is what an animal is doing.
type LifePose uint8

const (
	LifeGone  LifePose = iota // indoors: not drawn
	LifeStand                 // a hen standing or pecking
	LifeWalk
	LifeLoaf // a cat curled up; a hen roosting
	LifeSit  // a cat sitting up
)

// LifeAnimal is an animal at a moment. Yaw is the way it faces: 0 south,
// and a quarter turn on is east.
type LifeAnimal struct {
	Kind string // "hen", "chick" or "cat"
	Coat string
	Pos  [3]float64 // its feet, in the world
	Yaw  float64
	Pose LifePose
	Step float64 // how far through its stride, in radians
	Peck float64 // a hen: how far down its head is, 0 to 1
	Look float64 // a hen: how far round its head is
	// Where a hen may go: the client keeps it in here when it steps away.
	Lo, Hi [2]float64
}

// lifeHen is one hen's home: the middle of the square it keeps to.
type lifeHen struct {
	coat   string
	x, z   float64
	yard   int     // which rectangle
	rx, rz float64 // where it sleeps
}

type lifePen struct{ x0, z0, x1, z1 float64 }

// The hen yard, and the road by the gate where three have got out: they
// follow the baker's crumbs.
var lifePens = [2]lifePen{{170.5, 31.6, 181.5, 36.6}, {47, 155.4, 58, 161}}

var lifeHens = []lifeHen{
	{"speckled", 173.4, 33.6, 0, 0, 0},
	{"white", 175.6, 34, 0, 0, 0},
	{"brown", 178, 34.1, 0, 0, 0},
	{"white", 179, 34, 0, 0, 0},
	{"brown", 176.8, 34, 0, 0, 0},
	{"brown", 49.5, 158, 1, 50.2, 160.2},
	{"white", 52.5, 158.5, 1, 51.1, 160.5},
	{"brown", 55.5, 158.2, 1, 50.6, 159.3},
}

const (
	lifeSlot    = 14.0 // seconds a hen keeps to one spot
	lifeHenPace = 1.1  // blocks a second
	lifeHenHome = 1.5  // the pace to the coop
	lifeHenUp   = 6.3  // the hours they are out between
	lifeHenDown = 18.2
	lifeHenHalf = 2.3 // half the square a hen keeps to
)

// spot is where hen i goes in its k-th slot of the day.
func (h *lifeHen) spot(i, k int) [2]float64 {
	p := lifePens[h.yard]
	x := h.x + (2*float64(lifeHash(i, k, 0, 51))-1)*lifeHenHalf
	z := h.z + (2*float64(lifeHash(i, k, 0, 52))-1)*lifeHenHalf
	return [2]float64{min(max(x, p.x0), p.x1), min(max(z, p.z0), p.z1)}
}

func lifeGo(a *LifeAnimal, from, to [2]float64, gone, pace float64) (arrived bool) {
	dx, dz := to[0]-from[0], to[1]-from[1]
	long := math.Hypot(dx, dz)
	d := gone * pace
	if long > 1e-6 {
		a.Yaw = math.Atan2(dx, dz)
	}
	if d >= long {
		a.Pos[0], a.Pos[2] = to[0], to[1]
		return true
	}
	a.Pos[0], a.Pos[2] = from[0]+dx/long*d, from[1]+dz/long*d
	a.Pose, a.Step = LifeWalk, d*9
	return false
}

// day puts hen i where it is by day, s seconds after it came out.
func (h *lifeHen) day(a *LifeAnimal, i int, s float64) {
	first := h.spot(i, 0)
	bed := h.bed()
	out := math.Hypot(first[0]-bed[0], first[1]-bed[1]) / lifeHenHome
	a.Pose = LifeStand
	if s < out {
		lifeGo(a, bed, first, s, lifeHenHome)
		return
	}
	s -= out
	k := int(s / lifeSlot)
	in := s - float64(k)*lifeSlot
	if !lifeGo(a, h.spot(i, k), h.spot(i, k+1), in, lifeHenPace) {
		return
	}
	if lifeHash(i, k, 0, 53) < 0.2 {
		a.Look = 0.9 * math.Sin(in*0.8)
		return
	}
	// Bursts of three pecks, then a look.
	if b := math.Mod(in, 3.1); b < 1.5 {
		a.Peck = 0.5 - 0.5*math.Cos(b*4*math.Pi)
	}
}

func (h *lifeHen) bed() [2]float64 {
	if h.yard == 0 {
		return [2]float64{float64(lifeRamp[0]), float64(lifeRamp[1])}
	}
	return [2]float64{h.rx, h.rz}
}

func (h *lifeHen) at(i int, c LifeClock) LifeAnimal {
	p := lifePens[h.yard]
	a := LifeAnimal{Kind: "hen", Coat: h.coat, Lo: [2]float64{p.x0, p.z0}, Hi: [2]float64{p.x1, p.z1}}
	up, down := c.at(lifeHenUp)+float64(i)*0.7, c.at(lifeHenDown)+float64(i%5)*0.9
	bed := h.bed()
	switch {
	case c.T < up:
	case c.T < down:
		h.day(&a, i, c.T-up)
		return a
	default:
		h.day(&a, i, down-up)
		from := [2]float64{a.Pos[0], a.Pos[2]}
		a.Peck, a.Look = 0, 0
		if !lifeGo(&a, from, bed, c.T-down, lifeHenHome) {
			return a
		}
	}
	// Asleep: in the coop, or for the three who got out, in a row by the
	// road.
	a.Pos, a.Pose, a.Yaw = [3]float64{bed[0], 0, bed[1]}, LifeGone, math.Pi
	if h.yard != 0 {
		a.Pose = LifeLoaf
	}
	return a
}

// lifeChicks follow the speckled hen: how long after her each comes, in
// seconds, and how far to her side.
var lifeChicks = [4][3]float64{{0.8, 0.45, -0.3}, {1.2, -0.5, 0.1}, {1.6, 0.3, 0.45}, {2.0, -0.25, -0.5}}

// Hens gives the hens and chicks at a moment. None without a Keep.
func (l *Life) Hens(c LifeClock) (out []LifeAnimal) {
	if l.site == nil {
		return nil
	}
	for i := range lifeHens {
		out = append(out, lifeHens[i].at(i, c))
	}
	for _, k := range lifeChicks {
		then := c
		then.T = max(c.T-k[0], 0)
		a := lifeHens[0].at(0, then)
		a.Kind, a.Peck = "chick", a.Peck*0.6
		a.Pos[0] += k[1]
		a.Pos[2] += k[2]
		out = append(out, a)
	}
	return l.placed(out)
}

func (l *Life) placed(list []LifeAnimal) []LifeAnimal {
	x, y, z := float64(l.site.X), float64(l.site.Y), float64(l.site.Z)
	for i := range list {
		a := &list[i]
		a.Pos[0] += x
		a.Pos[1] += y
		a.Pos[2] += z
		a.Lo[0], a.Hi[0] = a.Lo[0]+x, a.Hi[0]+x
		a.Lo[1], a.Hi[1] = a.Lo[1]+z, a.Hi[1]+z
	}
	return list
}

// lifeStay is a place a cat keeps until an hour, and the lane it then
// walks to the next one.
type lifeStay struct {
	at    [3]float64 // x, y over the plan's base, z
	pose  LifePose
	yaw   float64
	until float64
	lane  [][3]float64
}

type lifeCat struct {
	coat  string
	stays []lifeStay
}

const (
	lifeCatPace = 1.6
	lifeS       = 0.0
	lifeE       = math.Pi / 2
	lifeN       = math.Pi
	lifeW       = -math.Pi / 2
)

// Three cats and their days. Biscuit is the baker's: the crates in the
// morning, a bench at noon, the Heart's hearth by night. The grey one is
// the cooper's. The moggy belongs to the lamplighter and keeps his hours.
var lifeCats = []lifeCat{
	{"biscuit", []lifeStay{
		{[3]float64{44.6, 2, 170.6}, LifeLoaf, lifeN, 12, [][3]float64{{43.7, 2.1, 170.5}, {43.4, 0, 170.5}, {42.5, 0, 170.5}, {27.5, 0, 171.5}, {27.5, 0, 157.5}, {25.5, 0, 154.5}, {24.6, 0, 154.5}, {24.3, 2.1, 154.5}}},
		{[3]float64{23.5, 2, 154.5}, LifeSit, lifeE, 17, [][3]float64{{24.3, 2.1, 154.5}, {24.6, 0, 154.5}, {25.5, 0, 154.5}, {25.5, 0, 163.5}, {12.5, 0, 170.5}}},
		{[3]float64{3.7, 0, 172.5}, LifeLoaf, lifeW, 5, [][3]float64{{12.5, 0, 172.5}, {30.5, 0, 173.5}, {42.5, 0, 170.5}, {43.4, 0, 170.5}, {43.7, 2.1, 170.5}}},
	}},
	{"grey", []lifeStay{
		{[3]float64{132.7, 0, 118.5}, LifeLoaf, lifeW, 17, [][3]float64{{131.5, 0, 118.5}, {131.5, 0, 124.5}, {121.5, 0, 125.5}}},
		{[3]float64{122.4, 0, 130.5}, LifeLoaf, lifeW, 6, [][3]float64{{121.5, 0, 125.5}, {131.5, 0, 124.5}, {131.5, 0, 106.5}}},
		{[3]float64{142.5, 0, 98.5}, LifeSit, lifeN, 13, [][3]float64{{131.5, 0, 106.5}, {131.5, 0, 118.5}}},
	}},
	{"moggy", []lifeStay{
		{[3]float64{-79.6, 0, 168.6}, LifeLoaf, lifeN, 12, [][3]float64{{-72.5, 0, 163.5}, {-60.5, 0, 163.5}, {-46.5, 0, 160.5}, {-28.5, 0, 159.5}, {-20.5, 0, 158.5}}},
		{[3]float64{-17.5, 0, 149.5}, LifeSit, lifeE, 18, [][3]float64{{-17.5, 0, 158.5}}},
		{[3]float64{-16.5, 0, 161.5}, LifeSit, lifeS, 23, [][3]float64{{-40.5, 0, 164.5}, {-62.5, 0, 164}, {-72.5, 0, 163.5}}},
	}},
}

// way gives the corners of the walk from stay i to the next.
func (k *lifeCat) way(i int) [][3]float64 {
	next := k.stays[(i+1)%len(k.stays)]
	out := append([][3]float64{k.stays[i].at}, k.stays[i].lane...)
	return append(out, next.at)
}

func lifeLong(way [][3]float64) (d float64) {
	for i := 1; i < len(way); i++ {
		d += lifeApart(way[i-1], way[i])
	}
	return d
}

func lifeApart(a, b [3]float64) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

func (k *lifeCat) at(c LifeClock) LifeAnimal {
	a := LifeAnimal{Kind: "cat", Coat: k.coat}
	n := len(k.stays)
	rest := func(i int) LifeAnimal {
		s := &k.stays[i]
		a.Pos, a.Pose, a.Yaw = s.at, s.pose, s.yaw
		return a
	}
	// When it sets off from each stay, and how long it walks: over two
	// days, so that a walk that runs past the next hour of a short day
	// pushes that one back, and the day still ends as it began.
	leave, walk := make([]float64, n), make([]float64, n)
	total := 0.0
	for i := range k.stays {
		walk[i] = lifeLong(k.way(i)) / lifeCatPace
		total += walk[i]
	}
	if total >= c.Day {
		return rest(0) // a day too short to go anywhere
	}
	due := c.at(k.stays[0].until)
	here := due
	for lap := range 3 {
		for i := range k.stays {
			if lap+i > 0 {
				j := (i + n - 1) % n
				due += math.Mod(c.at(k.stays[i].until)-c.at(k.stays[j].until)+c.Day, c.Day)
				here = max(due, here+walk[j])
			}
			leave[i] = here
		}
	}
	for i := range k.stays {
		since := math.Mod(c.T-leave[i]+c.Day*8, c.Day)
		if since < walk[i] {
			return k.walk(a, i, since*lifeCatPace)
		}
	}
	// At rest: at the stay it reached last.
	best, last := 0, math.Inf(1)
	for i := range k.stays {
		if s := math.Mod(c.T-leave[i]-walk[i]+c.Day*8, c.Day); s < last {
			best, last = (i+1)%n, s
		}
	}
	return rest(best)
}

func (k *lifeCat) walk(a LifeAnimal, i int, d float64) LifeAnimal {
	a.Pose, a.Step = LifeWalk, d*5
	way := k.way(i)
	for j := 1; j < len(way); j++ {
		from, to := way[j-1], way[j]
		long := lifeApart(from, to)
		if d > long && j < len(way)-1 {
			d -= long
			continue
		}
		f := min(d/max(long, 1e-9), 1)
		for ax := range a.Pos {
			a.Pos[ax] = from[ax] + (to[ax]-from[ax])*f
		}
		// A jump keeps the way it was going.
		for m := j; m > 0; m-- {
			if x, z := way[m][0]-way[m-1][0], way[m][2]-way[m-1][2]; math.Hypot(x, z) > 0.5 {
				a.Yaw = math.Atan2(x, z)
				break
			}
		}
		break
	}
	return a
}

// Cats gives the cats at a moment. None without a Keep.
func (l *Life) Cats(c LifeClock) (out []LifeAnimal) {
	if l.site == nil {
		return nil
	}
	for i := range lifeCats {
		out = append(out, lifeCats[i].at(c))
	}
	return l.placed(out)
}

// LifePart is a piece of an animal's figure: its joint, in voxels from the
// middle of the animal's feet, and how it is turned about that joint.
type LifePart struct {
	Piece    string
	At       [3]float64
	Pitch    float64 // about the east-west axis: over 0 its front goes down
	Yaw      float64
	Squash   float64 // how tall it is, 1 as made
	HeadLike bool    // turns to a keeper who is near
}

// LifeFigure gives the parts of an animal as it stands now. t is the
// time in seconds, for its breath and its tail; shut closes a cat's eyes.
func LifeFigure(a *LifeAnimal, t float64, shut bool) []LifePart {
	swing := math.Sin(a.Step)
	switch a.Kind {
	case "chick":
		if a.Pose == LifeGone {
			return nil
		}
		return []LifePart{{Piece: "life_chick", At: [3]float64{0, math.Abs(swing) * 0.6 * lifeIf(a.Pose == LifeWalk), 0}, Pitch: 0.9 * a.Peck, Squash: 1}}
	case "hen":
		body, head := "life_hen_body_"+a.Coat, "life_hen_head_"+a.Coat
		switch a.Pose {
		case LifeGone:
			return nil
		case LifeLoaf: // roosting, its head drawn in
			return []LifePart{
				{Piece: body, At: [3]float64{0, 2, 0}, Squash: 1 + 0.02*math.Sin(t*1.6+a.Pos[0])},
				{Piece: head, At: [3]float64{0, 5, 3}, Squash: 1},
			}
		}
		nod := 0.0
		if a.Pose == LifeWalk {
			nod = 0.8 * math.Sin(a.Step*2)
		} else {
			swing = 0
		}
		return []LifePart{
			{Piece: "life_hen_leg", At: [3]float64{-2, 3, 0}, Pitch: 0.6 * swing, Squash: 1},
			{Piece: "life_hen_leg", At: [3]float64{2, 3, 0}, Pitch: -0.6 * swing, Squash: 1},
			{Piece: body, At: [3]float64{0, 5.5, 0}, Pitch: 0.35 * a.Peck, Squash: 1},
			{Piece: head, At: [3]float64{0, 9 - 2.6*a.Peck, 4 + nod + 1.5*a.Peck}, Pitch: 1.7 * a.Peck, Yaw: a.Look, Squash: 1},
		}
	}
	cat := "life_cat_" + a.Coat
	head := cat + "_head"
	if shut {
		head += "_shut"
	}
	breath := 1 + 0.03*math.Sin(t*2*math.Pi/2.6+a.Pos[0])
	switch a.Pose {
	case LifeLoaf:
		return []LifePart{
			{Piece: cat + "_loaf", Squash: breath},
			{Piece: cat + "_head_shut", At: [3]float64{0, 3, 6}, Pitch: 0.12, Squash: 1},
		}
	case LifeSit:
		return []LifePart{
			{Piece: cat + "_sit", Squash: 1 + 0.4*(breath-1)},
			{Piece: head, At: [3]float64{0, 8.6, 2}, Squash: 1, HeadLike: true},
			{Piece: cat + "_tail", At: [3]float64{0, 1, -4}, Pitch: -math.Pi/2 + 0.12, Yaw: 0.5 + 0.35*math.Sin(t*0.9), Squash: 1},
		}
	}
	return []LifePart{
		{Piece: cat + "_leg", At: [3]float64{-2.5, 5, 6}, Pitch: 0.55 * swing, Squash: 1},
		{Piece: cat + "_leg", At: [3]float64{1.5, 5, 6}, Pitch: -0.55 * swing, Squash: 1},
		{Piece: cat + "_leg", At: [3]float64{-2.5, 5, -6}, Pitch: -0.55 * swing, Squash: 1},
		{Piece: cat + "_leg", At: [3]float64{1.5, 5, -6}, Pitch: 0.55 * swing, Squash: 1},
		{Piece: cat + "_body", At: [3]float64{0, 5, 0}, Squash: 1},
		{Piece: head, At: [3]float64{0, 9 + 0.4*math.Abs(swing), 8}, Squash: 1, HeadLike: true},
		{Piece: cat + "_tail", At: [3]float64{0, 9, -7}, Pitch: -0.5, Yaw: 0.25 * math.Sin(t*2), Squash: 1},
	}
}

func lifeIf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// LifePieces lists every piece the figures are made of.
func LifePieces() (out []string) {
	for _, c := range []string{"white", "brown", "speckled"} {
		out = append(out, "life_hen_body_"+c, "life_hen_head_"+c)
	}
	out = append(out, "life_hen_leg", "life_chick")
	for _, k := range lifeCats {
		for _, p := range []string{"loaf", "sit", "head", "head_shut", "body", "leg", "tail"} {
			out = append(out, "life_cat_"+k.coat+"_"+p)
		}
	}
	return out
}
