package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dragon"
)

// The face looks along the heading, and nothing is turned inside out.
func TestTheDragonLooksAlongItsYaw(t *testing.T) {
	for _, yaw := range []float64{0, 0.7, math.Pi / 2, -2} {
		v := dragonView{At: [3]float64{10, 20, 30}, Yaw: yaw}
		m := v.matrix(dragon.Placed{Turn: [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, At: [3]float64{0, 1, 5}}, [3]float64{0, 1, 0})
		s, c := math.Sincos(yaw)
		for i, d := range [3]float64{float64(m.M12) - (10 + 5*c), float64(m.M13) - 22, float64(m.M14) - (30 + 5*s)} {
			if math.Abs(d) > 1e-4 {
				t.Errorf("yaw %g: axis %d is %g off", yaw, i, d)
			}
		}
		det := m.M0*(m.M5*m.M10-m.M6*m.M9) - m.M4*(m.M1*m.M10-m.M2*m.M9) + m.M8*(m.M1*m.M6-m.M2*m.M5)
		if math.Abs(float64(det)-1) > 1e-4 {
			t.Errorf("yaw %g: the turn's measure is %g, want 1", yaw, det)
		}
	}
}
