// Package models holds the game's built-in models made in a voxel editor,
// built into the program.
package models

import "embed"

// Creatures holds the built-in creatures, one folder each in creatures/:
// its creature.json and a .vox file for each part. See "Creatures" in
// docs/models.md.
//
//go:embed creatures
var Creatures embed.FS
