package zztgo

// World events say what happened on the board this tick, so a client that
// draws the board with depth can animate a move, a push or an explosion
// instead of inferring it from cells that changed. They are presentation only:
// nothing in the simulation reads them and StateHash does not hash them. They
// are kept apart from Events, which carries the prompts, sounds and scrolls
// that game loops and clients act on.
//
// Each kind is recorded at the one place the engine performs it:
//
//	move       MoveStat              (GAME.PAS:1006)  every stat move
//	push       ElementPushablePush   (ELEMENTS.PAS:894) a pushed tile moves
//	transport  ElementTransporterMove (ELEMENTS.PAS:596) a tile goes through
//	shoot      BoardShoot            (GAME.PAS:1246)  a projectile is placed
//	destroy    BoardDamageTile       (GAME.PAS:1211)  a tile or non-player stat
//	                                                   is destroyed
//	explode    ElementBombTick       (ELEMENTS.PAS:555) a bomb goes off
//
// A push or a transport that moves a stat also records the stat's move, so a
// client sees both why and where.

const (
	WorldEventMove      = "move"
	WorldEventPush      = "push"
	WorldEventTransport = "transport"
	WorldEventShoot     = "shoot"
	WorldEventDestroy   = "destroy"
	WorldEventExplode   = "explode"
)

// WorldEvent is one thing that happened on the board. ID is the stat identity
// (stat_identity.go) of the stat involved, or 0 for a tile without one.
// Element is the element that moved, was fired, was destroyed or exploded.
// FromX/FromY is where it started and X/Y where it ended; for destroy and
// explode both name the same square. Coordinates are board coordinates.
type WorldEvent struct {
	Type    string `json:"type"`
	ID      uint32 `json:"id,omitempty"`
	Element byte   `json:"element"`
	FromX   int16  `json:"fromX"`
	FromY   int16  `json:"fromY"`
	X       int16  `json:"x"`
	Y       int16  `json:"y"`
}

func (e *Engine) recordWorldEvent(kind string, id uint32, element byte, fromX, fromY, x, y int16) {
	e.WorldEvents = append(e.WorldEvents, WorldEvent{Type: kind, ID: id, Element: element, FromX: fromX, FromY: fromY, X: x, Y: y})
}

// identityAt is the identity of the stat standing on x,y, or 0 for none.
func (e *Engine) identityAt(x, y int16) uint32 {
	statId := e.GetStatIdAt(x, y)
	if statId < 0 {
		return 0
	}
	return e.StatIdentity[statId]
}

// DrainWorldEvents returns the events recorded since the last drain that a
// client may see, and clears them. An event is kept when the square it ended
// on is disclosed by the screen as drawn now (disclosedElement), so nothing
// that happens in an unlit part of a dark room, or behind a blank, is sent.
// A destroyed tile's square shows what replaced it, which in a dark room is
// fog, so the rule is the screen's and not a list of event kinds.
func (e *Engine) DrainWorldEvents() []WorldEvent {
	events := e.WorldEvents
	e.WorldEvents = nil
	var out []WorldEvent
	for _, ev := range events {
		if e.disclosedElement(ev.X-1, ev.Y-1) == 0 {
			continue
		}
		out = append(out, ev)
	}
	return out
}
