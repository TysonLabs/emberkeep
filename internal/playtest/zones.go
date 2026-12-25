package playtest

import (
	"io/fs"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// builtZones gives the zones of the game's own file. A tool reads scenes too
// and may not import the land's hexagons (internal/boundary), so this reads
// the file and not package zones.
var builtZones = sync.OnceValue(func() []zonefile.Zone {
	b, err := fs.ReadFile(data.World, zonefile.Name)
	if err != nil {
		panic(err) // not reached: the file is built in
	}
	f, errs := zonefile.Read(zonefile.Name, b)
	if len(errs) > 0 {
		panic(errs[0]) // not reached: package zones tests the file
	}
	return f.Zones
})
