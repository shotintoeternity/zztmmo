package zztgo

// M42.2 (owner rule, 2026-11-26): a player always starts on the board's
// designed square unless something stands there. Then they start one square
// north, east, south or west, in that order, unless that is blocked too; then
// on a free square beside any of those, nearest first. The search never goes
// through a wall.

import (
	"testing"
)

// startSquareBoard is an open board: walls round the edge, empty inside, no stats.
func startSquareBoard(t *testing.T) *Engine {
	t.Helper()
	e := NewEngine()
	e.Headless = true
	e.WorldCreate()
	e.BoardCreate()
	for ix := int16(2); ix < BOARD_WIDTH; ix++ {
		for iy := int16(2); iy < BOARD_HEIGHT; iy++ {
			e.Board.Tiles[ix][iy] = TTile{Element: E_EMPTY}
		}
	}
	e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y] = TTile{Element: E_EMPTY}
	e.Board.StatCount = -1
	return e
}

const startSquareX, startSquareY = int16(30), int16(12)

func startSquareOccupy(e *Engine, x, y int16) {
	e.Board.Tiles[x][y] = TTile{Element: E_EMPTY}
	e.AddStat(x, y, E_OBJECT, 0x0f, 1, StatTemplateDefault)
}

func startSquareWall(e *Engine, x, y int16) {
	e.Board.Tiles[x][y] = TTile{Element: E_NORMAL, Color: 0x0e}
}

func startSquareWant(t *testing.T, e *Engine, wantX, wantY int16, why string) {
	t.Helper()
	x, y, ok := e.FindPlacement(startSquareX, startSquareY, -1)
	if !ok || x != wantX || y != wantY {
		t.Fatalf("%s: placed at %d,%d (ok=%v), want %d,%d", why, x, y, ok, wantX, wantY)
	}
}

func TestTheStartWhenItIsFree(t *testing.T) {
	startSquareWant(t, startSquareBoard(t), startSquareX, startSquareY, "a free start")
}

func TestStartSquareNorthEastSouthWestInThatOrder(t *testing.T) {
	e := startSquareBoard(t)
	startSquareOccupy(e, startSquareX, startSquareY)
	startSquareWant(t, e, startSquareX, startSquareY-1, "start taken: north")

	startSquareWall(e, startSquareX, startSquareY-1)
	startSquareWant(t, e, startSquareX+1, startSquareY, "north blocked: east")

	startSquareOccupy(e, startSquareX+1, startSquareY)
	startSquareWant(t, e, startSquareX, startSquareY+1, "north and east blocked: south")

	startSquareWall(e, startSquareX, startSquareY+1)
	startSquareWant(t, e, startSquareX-1, startSquareY, "north, east and south blocked: west")
}

// Never a diagonal while a side square is free: the ring search this replaced
// took the north-west diagonal first.
func TestStartSquareNoDiagonalBeforeASide(t *testing.T) {
	e := startSquareBoard(t)
	startSquareOccupy(e, startSquareX, startSquareY)
	x, y, _ := e.FindPlacement(startSquareX, startSquareY, -1)
	if x != startSquareX && y != startSquareY {
		t.Fatalf("placed diagonally at %d,%d", x, y)
	}
}

// All four sides taken by other players or objects: a free square beside one
// of them, starting from north's.
func TestAllFourTakenUsesASquareBesideThem(t *testing.T) {
	e := startSquareBoard(t)
	startSquareOccupy(e, startSquareX, startSquareY)
	for dir := 0; dir < 4; dir++ {
		startSquareOccupy(e, startSquareX+placementSearchDX[dir], startSquareY+placementSearchDY[dir])
	}
	startSquareWant(t, e, startSquareX, startSquareY-2, "all four taken: beyond north")

	// North's far side is a wall: north's east neighbour is next.
	startSquareWall(e, startSquareX, startSquareY-2)
	startSquareWant(t, e, startSquareX+1, startSquareY-1, "beyond north walled: north's east side")
}

// Walls on all four sides are not crossed: the arrival walks the open
// corridor instead of appearing on the far side of a wall.
func TestStartSquareTheSearchNeverGoesThroughAWall(t *testing.T) {
	e := startSquareBoard(t)
	startSquareOccupy(e, startSquareX, startSquareY)
	// Wall in N, S, W; a corridor runs east, crowded for three squares.
	startSquareWall(e, startSquareX, startSquareY-1)
	startSquareWall(e, startSquareX, startSquareY+1)
	startSquareWall(e, startSquareX-1, startSquareY)
	for i := int16(1); i <= 3; i++ {
		startSquareOccupy(e, startSquareX+i, startSquareY)
		startSquareWall(e, startSquareX+i, startSquareY-1)
		startSquareWall(e, startSquareX+i, startSquareY+1)
	}
	// The square just north of the wall north of the start is free and two
	// steps away as the crow flies; it must not be chosen.
	startSquareWant(t, e, startSquareX+4, startSquareY, "walled in: along the corridor")
}

// Through the room: joiners arrive start, north, east, south, west.
func TestJoinersFillTheStartThenItsSides(t *testing.T) {
	rm := joinStartRoomManager(t)
	room := func() *Room { return rm.rooms[joinStartBoard] }
	want := [][2]int16{{joinStartStartX, joinStartStartY}}
	first := joinStartJoin(t, rm)
	e := room().Engine
	for dir := 0; dir < 4; dir++ {
		x, y := joinStartStartX+placementSearchDX[dir], joinStartStartY+placementSearchDY[dir]
		if e.PlacementOpen(x, y, -1) && e.PlacementReachable(x, y) {
			want = append(want, [2]int16{x, y})
		}
	}
	ids := []PlayerID{first}
	for len(ids) < len(want) {
		ids = append(ids, joinStartJoin(t, rm))
	}
	for i, id := range ids {
		x, y := joinStartPos(t, rm, id)
		if x != want[i][0] || y != want[i][1] {
			t.Fatalf("joiner %d is at %d,%d, want %d,%d (start, then its free sides north, east, south, west)", i+1, x, y, want[i][0], want[i][1])
		}
	}
	if len(want) < 3 {
		t.Fatalf("CONTROL's start has only %d free sides; the test needs a busier check", len(want)-1)
	}
}
