package server

import "github.com/TysonLabs/emberkeep/internal/proto"

// openLandKinds are the creatures that are of another kind on the open land
// than in a fight elsewhere (#570). The Sproutling and the Brambleback have
// new attacks and numbers for the Mossy Meadowlands' levels 1 to 3; in
// sparring, dungeons, the Keep's wards and quests they fight as they always
// have.
var openLandKinds = map[string]int{
	"sproutling":  proto.MeadowSproutling,
	"brambleback": proto.MeadowBrambleback,
}

// openLandKind gives the protocol's number of a creature by its folder's
// name, for a pack on the open land.
func openLandKind(id string) (int, bool) {
	if kind, ok := openLandKinds[id]; ok {
		return kind, true
	}
	kind, ok := kindNumbers[id]
	return kind, ok
}
