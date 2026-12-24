package server

// LevelWeapons gives a keeper every weapon at a level, for a test outside
// the package. No game may be playing on the server yet.
func (s *Server) LevelWeapons(who, level int) {
	w := &s.players[who-1].char.Weapons
	for f := range w {
		w[f].Level = level
	}
}
