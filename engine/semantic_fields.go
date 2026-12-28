package zztgo

// The stat list, its deltas, stat identities, world events (stat_identity.go,
// world_events.go), the board's darkness and the protocol version are for a
// client that draws the board as objects rather than as text. The browser
// client draws text and never reads them, so they are sent only to a client
// whose join asked for them (JoinMessage.Semantic).
// Everyone else's frames are exactly what they would be without these fields.
//
// The rooms always compute them, so that a client asking for them mid-session
// gets a consistent stream; the cost of computing is small next to the cost of
// sending, which is what this saves.

// withoutSemanticFields returns message with the semantic fields cleared. It
// never modifies what message points to or shares: frames are built once and
// handed to every client in a room, so a slice is copied before it is changed.
func withoutSemanticFields(message interface{}) interface{} {
	switch m := message.(type) {
	case DiffMessage:
		return diffWithoutSemanticFields(m)
	case *DiffMessage:
		stripped := diffWithoutSemanticFields(*m)
		return &stripped
	case SnapshotMessage:
		return snapshotWithoutSemanticFields(m)
	case *SnapshotMessage:
		stripped := snapshotWithoutSemanticFields(*m)
		return &stripped
	case BoardChangeMessage:
		m.Snapshot = snapshotWithoutSemanticFields(m.Snapshot)
		return m
	case *BoardChangeMessage:
		stripped := *m
		stripped.Snapshot = snapshotWithoutSemanticFields(m.Snapshot)
		return &stripped
	}
	return message
}

func diffWithoutSemanticFields(d DiffMessage) DiffMessage {
	d.Stats = nil
	d.StatsGone = nil
	d.StatsFull = false
	d.World = nil
	d.Players = playersWithoutStatIdentity(d.Players)
	return d
}

func snapshotWithoutSemanticFields(s SnapshotMessage) SnapshotMessage {
	s.Stats = nil
	s.Dark = false
	s.Protocol = 0
	s.You.StatIdentity = 0
	s.Players = playersWithoutStatIdentity(s.Players)
	return s
}

func playersWithoutStatIdentity(players []PlayerSnapshot) []PlayerSnapshot {
	needed := false
	for _, p := range players {
		if p.StatIdentity != 0 {
			needed = true
			break
		}
	}
	if !needed {
		return players
	}
	out := make([]PlayerSnapshot, len(players))
	copy(out, players)
	for i := range out {
		out[i].StatIdentity = 0
	}
	return out
}
