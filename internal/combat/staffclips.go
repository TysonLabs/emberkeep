package combat

import "github.com/TysonLabs/emberkeep/internal/pose"

// The Fire Staff's own skill clips (#478), which weapons.json may name. It
// is a variable's value so that it runs before init reads the file.
var _ = func() bool {
	for _, a := range []*pose.Action{pose.StaffRing, pose.StaffLine, pose.StaffFireball, pose.StaffMeteor, pose.StaffNova} {
		clips[a.Name] = a
	}
	return true
}()
