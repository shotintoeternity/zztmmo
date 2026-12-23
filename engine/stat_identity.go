package zztgo

// A stat's index is not who it is. RemoveStat closes the gap it leaves by
// moving every later stat down one slot (GAME.PAS:938, game.go RemoveStat), so
// when a low-numbered creature dies, every creature above it is renumbered in
// the same tick. A renderer that keyed a creature by its stat index would see
// a lion vanish from one square and a different lion appear on the next.
//
// StatIdentity gives every stat a number that survives that renumbering. It is
// presentation only: no tick, touch or OOP code reads it, StateHash does not
// hash it, and it is kept in step with the stat array the same way
// ScrollAudience is. An identity is assigned when a stat is added (AddStat) and
// when a board is opened or created (every stat on it gets a fresh one), from
// a counter that belongs to the engine and only ever counts up. Each room has
// its own engine, so an identity is unique within a room, not across rooms,
// and a board that is reopened hands out new identities; a client receives a
// full snapshot whenever either happens.

// StatView is one stat a client may see: its identity, the element on its
// square, and where it stands in board coordinates (1-based, as stats store
// them).
type StatView struct {
	ID      uint32 `json:"id"`
	Element byte   `json:"element"`
	X       int16  `json:"x"`
	Y       int16  `json:"y"`
}

func (e *Engine) newStatIdentity() uint32 {
	e.nextStatIdentity++
	return e.nextStatIdentity
}

// renumberStatIdentities gives every stat on the board a fresh identity. Called
// whenever the stat array is replaced wholesale: a board opened or created.
func (e *Engine) renumberStatIdentities() {
	e.StatIdentity = [MAX_STAT + 2]uint32{}
	for i := int16(0); i <= e.Board.StatCount; i++ {
		e.StatIdentity[i] = e.newStatIdentity()
	}
}

// reindexStatIdentityAfterStatRemoval moves the identities down with the stats
// RemoveStat moves, so each identity stays with its stat. Called before the
// stat array shifts and before StatCount drops.
func (e *Engine) reindexStatIdentityAfterStatRemoval(statId int16) {
	for i := statId + 1; i <= e.Board.StatCount; i++ {
		e.StatIdentity[i-1] = e.StatIdentity[i]
	}
	e.StatIdentity[e.Board.StatCount] = 0
}

// visibleStatViews lists, in stat order, every stat whose square the screen
// discloses. It uses disclosedElement, the rule the screen cells already
// follow, so a stat in an unlit part of a dark room, or one hidden behind a
// blank like the invisible wall, is not sent. A stat off the visible board (the
// message timer at 0,0) is never sent.
func (e *Engine) visibleStatViews() []StatView {
	views := make([]StatView, 0, e.Board.StatCount+1)
	for i := int16(0); i <= e.Board.StatCount; i++ {
		stat := &e.Board.Stats[i]
		element := e.disclosedElement(int16(stat.X)-1, int16(stat.Y)-1)
		if element == 0 || e.StatIdentity[i] == 0 {
			continue
		}
		views = append(views, StatView{ID: e.StatIdentity[i], Element: element, X: int16(stat.X), Y: int16(stat.Y)})
	}
	return views
}

// snapshotStatViews is the full list for a snapshot. Whoever receives this
// snapshot has seen a state the room's last diff did not describe, so the next
// diff resends the whole list rather than a change against the last one.
func (e *Engine) snapshotStatViews() []StatView {
	e.statViewsResync = true
	return e.visibleStatViews()
}

// statViewDelta is what the room's next diff carries. Normally it is the
// views that are new or changed since the last diff, plus the identities that
// are no longer visible. After a snapshot it is the full list, with full set,
// and a client replaces its list instead of merging. A client merges a delta by
// identity: an entry in changed replaces the one with its id, and an id in gone
// is dropped.
func (e *Engine) statViewDelta() (changed []StatView, gone []uint32, full bool) {
	current := e.visibleStatViews()
	if e.statViewsResync {
		e.statViewsResync = false
		e.statViewsSent = current
		return current, nil, true
	}
	previous := make(map[uint32]StatView, len(e.statViewsSent))
	for _, view := range e.statViewsSent {
		previous[view.ID] = view
	}
	present := make(map[uint32]bool, len(current))
	for _, view := range current {
		present[view.ID] = true
		if last, ok := previous[view.ID]; !ok || last != view {
			changed = append(changed, view)
		}
	}
	for _, view := range e.statViewsSent {
		if !present[view.ID] {
			gone = append(gone, view.ID)
		}
	}
	e.statViewsSent = current
	return changed, gone, false
}

// statIdentityOf is the identity of a stat index, or 0 for one off the array.
func (e *Engine) statIdentityOf(statId int16) uint32 {
	if statId < 0 || statId > e.Board.StatCount {
		return 0
	}
	return e.StatIdentity[statId]
}
