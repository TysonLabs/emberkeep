package server

// leverPull is the last time a lever opened its door, and who pulled it.
type leverPull struct {
	room string
	who  int
	at   float64
}

// pullTogether is how long after a lever opened its door a friend's pull of
// it does not close the door again, in seconds: friends who come to a lever
// together both press the key, and both want the door open.
const pullTogether = 2.0

func (s *Server) pulledTogether(p *player, room string) bool {
	return s.pulled.room == room && s.pulled.who != p.number && s.now-s.pulled.at < pullTogether
}
