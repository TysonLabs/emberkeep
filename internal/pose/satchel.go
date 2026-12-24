package pose

// The Herb Satchel's clips (#468), from the storyboards
// (docs/storyboards/herb-satchel.md): the hand goes into the bag first, and
// the weed is half a beat late. Each moves the whole body and its own feet,
// and hits nothing where the body stands: what it does is the weapon's
// (internal/combat).
var (
	SatchelToss  = &Action{Name: "herb-satchel-seed-toss", Steps: true}    // seeds off the trowel
	SatchelTea   = &Action{Name: "herb-satchel-tea-time", Steps: true}     // the teapot, set down with both hands
	SatchelSip   = &Action{Name: "herb-satchel-quick-sip", Steps: true}    // a cup, and the head right back
	SatchelStink = &Action{Name: "herb-satchel-stinky-cloud", Steps: true} // the nose pinched and the jar at arm's length
	SatchelHug   = &Action{Name: "herb-satchel-vine-hug", Steps: true}     // a real bow
	SatchelBloom = &Action{Name: "herb-satchel-big-bloom", Steps: true}    // up on the toes as the stem grows
	SatchelGrand = &Action{Name: "herb-satchel-whole-garden", Steps: true} // the mastery's: a turn, and a hop for joy
)

// SatchelClips are they, the basic attack's first. It is made as Actions,
// Stances and Motions are, before init reads the clip files.
var SatchelClips = func() []*Action {
	standing := Input{Ground: true, Ready: true, Rest: RestSatchel}
	running := standing
	running.Forward = 9
	for _, part := range []string{"idle", "ready"} {
		name := string(RestSatchel) + "-" + part
		Stances[name] = &Action{Name: name, Loop: true}
		Motions[name] = Motion{Lead: standing, Then: standing, Still: 30, Stance: Stances[name]}
	}
	Motions["satchel idle"] = Motion{Lead: standing, Then: standing, Still: 30}
	Motions["satchel run"] = Motion{Lead: running, Then: running, Still: 30}
	all := []*Action{SatchelToss, SatchelTea, SatchelSip, SatchelStink, SatchelHug, SatchelBloom, SatchelGrand}
	for _, a := range all {
		Actions[a.Name] = a
		Motions[a.Name] = Motion{Lead: standing, Then: standing, Act: a}
	}
	return all
}()
