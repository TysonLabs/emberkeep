package pose

// The Fire Staff's bodies (#478): one clip for each skill, from the
// storyboards (docs/storyboards/fire-staff.md), so each can be told from
// its black shape: push (StaffBolt), lift (StaffCast), stamp, draw, throw
// and pull. The phases and hits of the skills from #478 are those of
// the clip they shared before, so the server's timing did not change. Each hits nothing where
// the body stands: what it does is the weapon's shot, spot or circle
// (internal/combat).
var (
	// StaffRing goes up on tiptoe and stamps the staff down into a deep
	// squat, for Fire Ring.
	StaffRing = &Action{Name: "staff-ring", Steps: true}
	// StaffNova is Arcane Nova (#606): StaffRing's stamp in two thirds of the
	// time.
	StaffNova = &Action{Name: "staff-nova", Steps: true}
	// StaffLine scrapes the staff's head past the feet like a match and
	// lunges after it, for Flame Line.
	StaffLine = &Action{Name: "staff-line", Steps: true}
	// StaffFireball leans back on one leg and flings the ball off the
	// staff's end, for Fireball.
	StaffFireball = &Action{Name: "staff-fireball", Steps: true}
	// StaffMeteor hooks a star, pulls it down with the heels dug in and
	// sits down with a bump, for Meteor.
	StaffMeteor = &Action{Name: "staff-meteor", Steps: true}
)

// staffSkills puts the Fire Staff's own skill clips in Actions and
// Motions, from the staff's rest as the game plays them. It is a
// variable's value so that it runs before init reads the clip files.
var staffSkills = func() []*Action {
	StaffBolt.Steps, StaffCast.Steps = true, true
	skills := []*Action{StaffRing, StaffLine, StaffFireball, StaffMeteor, StaffNova}
	for _, a := range skills {
		Actions[a.Name] = a
		Motions[a.Name] = Motion{Lead: staffStanding, Then: staffStanding, Act: a}
	}
	return skills
}()
