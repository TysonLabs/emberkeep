package models

import "embed"

// Props holds the things of the quests that are too large or too round for a
// piece of 3 cm voxels: a .vox file for each, and props/props.json, which gives
// each one's anchor and how many of its voxels make a block. See
// docs/quests/props.md. cmd/questart draws them.
//
//go:embed props
var Props embed.FS
