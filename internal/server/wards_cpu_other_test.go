//go:build !unix

package server

// processCPU is not measured where Getrusage is missing (Windows):
// TestMeasureWards then reports the tick times and bytes only.
func processCPU() (float64, bool) { return 0, false }
