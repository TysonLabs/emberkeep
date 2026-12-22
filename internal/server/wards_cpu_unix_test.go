//go:build unix

package server

import "syscall"

// processCPU gives the seconds of CPU this process has used, user and
// system, for TestMeasureWards (#443). Getrusage is Unix only.
func processCPU() (float64, bool) {
	var r syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &r) != nil {
		return 0, false
	}
	return float64(r.Utime.Sec+r.Stime.Sec) + float64(r.Utime.Usec+r.Stime.Usec)/1e6, true
}
