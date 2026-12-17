// Package boundary holds the rule of what the design tools may import
// (#221): the playground (cmd/playground) and any package under tools/
// use only shared packages and data, never the game, its network or its
// game state. Its test runs `go list -deps` on the tools and fails, with
// the import chain, when a tool reaches a denied package. See "What a
// tool may import" in docs/tooling.md.
package boundary

import (
	"sort"
	"strings"
)

// Tools are the package patterns of the design tools, from the module's
// folder. A pattern that matches nothing (no tools/ yet) is not a mistake.
var Tools = []string{"./cmd/playground/...", "./tools/..."}

// Denied are the packages a tool may not reach, by their path in the
// module, with why. Everything else in the module is shared.
//
// internal/proto and internal/wire are not denied, though they are the
// network's words: the carving rules (internal/carve) give their results
// as proto events and measure them with wire, and a creature's attacks are
// named by proto's numbers. They hold no connection and no game state.
// Taking them out of the tools' reach is a change to carve, not to the
// tools.
var Denied = map[string]string{
	"cmd/emberkeep":        "the game",
	"cmd/emberkeep-server": "the server program",
	"cmd/launcher":         "the launcher",
	"internal/server":      "the server: the world's game state",
	"internal/client":      "a game's line to a server",
	"internal/host":        "the network: connections and the saved world",
	"internal/identity":    "a player's key pair",
	"internal/worldgen":    "the land a world is made with",
	"internal/hexgrid":     "who owns which land",
	"internal/update":      "the launcher's updates",
}

// Breach is a tool that reaches a denied package, and how.
type Breach struct {
	Tool   string
	Denied string
	Why    string
	Chain  []string // from the tool to the denied package, each importing the next
}

func (b Breach) String() string {
	return b.Tool + " imports " + b.Denied + " (" + b.Why + "): " + strings.Join(b.Chain, " -> ")
}

// Check finds every tool that reaches a denied package. imports gives each
// package's imports, by its path in the module (packages outside the
// module may be left out); roots are the tools' packages. It gives the
// shortest chain to each denied package, in a stable order.
func Check(roots []string, imports map[string][]string) []Breach {
	var out []Breach
	sorted := append([]string(nil), roots...)
	sort.Strings(sorted)
	for _, root := range sorted {
		// Breadth first, so each chain is a shortest one.
		from := map[string]string{root: ""}
		queue := []string{root}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			next := append([]string(nil), imports[p]...)
			sort.Strings(next)
			for _, q := range next {
				if _, seen := from[q]; seen {
					continue
				}
				from[q] = p
				queue = append(queue, q)
			}
		}
		var hit []string
		for p := range from {
			if _, ok := Denied[p]; ok {
				hit = append(hit, p)
			}
		}
		sort.Strings(hit)
		for _, d := range hit {
			chain := []string{d}
			for p := from[d]; p != ""; p = from[p] {
				chain = append([]string{p}, chain...)
			}
			out = append(out, Breach{Tool: root, Denied: d, Why: Denied[d], Chain: chain})
		}
	}
	return out
}
