package main

import "math"

// props are all of them, by quest and then in the order they were added.
var props []prop

// prefix is on every prop's name: its file and its id in a quest.
const prefix = "quest_"

func add(p prop) {
	p.name = prefix + p.name
	props = append(props, p)
}

func abs(v int) int { return max(v, -v) }

func sq(v float64) float64 { return v * v }

func sqrt(v float64) float64 { return math.Sqrt(math.Max(0, v)) }
