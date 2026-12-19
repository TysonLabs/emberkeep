package main

import (
	"math"
	"testing"
)

func TestTheThumbnailCameraSeesTheWholeBuild(t *testing.T) {
	for _, box := range [][2][3]int{
		{{0, 0, 0}, {1, 1, 1}},
		{{3, 0, 5}, {5, 12, 6}},   // a tall post
		{{0, 0, 0}, {32, 32, 32}}, // the whole room
		{{0, 0, 0}, {32, 1, 2}},   // a long low wall
	} {
		lo, hi := box[0], box[1]
		eye, at := thumbView(lo, hi)
		ahead := [3]float64{}
		for a := range ahead {
			ahead[a] = float64(at[a] - eye[a])
		}
		for c := 0; c < 8; c++ {
			corner := [3]float64{float64(lo[0]), float64(lo[1]), float64(lo[2])}
			for a := 0; a < 3; a++ {
				if c&(1<<a) != 0 {
					corner[a] = float64(hi[a])
				}
			}
			to := [3]float64{corner[0] - float64(eye[0]), corner[1] - float64(eye[1]), corner[2] - float64(eye[2])}
			cos := (to[0]*ahead[0] + to[1]*ahead[1] + to[2]*ahead[2]) / (length(to) * length(ahead))
			if angle := math.Acos(math.Min(1, cos)) * 180 / math.Pi; angle > thumbFov/2 {
				t.Errorf("box %v: corner %v is %.1f° off the middle, past %v°", box, corner, angle, thumbFov/2)
			}
		}
	}
}

func length(v [3]float64) float64 { return math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2]) }
