package zztgo

import (
	"bytes"
	"errors"
	"testing"
)

// playableEngine is a headless engine on a fresh one-board world, ready to
// step with nobody at the controls.
func playableEngine(t *testing.T) *Engine {
	t.Helper()
	e := NewEngine()
	e.Headless = true
	e.VideoInstall()
	e.WorldCreate()
	e.GameStateElement = E_PLAYER
	e.PlayerFor(0).Paused = false
	e.SetInputSource(&ScriptedInput{})
	return e
}

func addObjectWithProgram(e *Engine, x, y int16, program string) int16 {
	e.AddStat(x, y, E_OBJECT, 0x0F, 1, StatTemplateDefault)
	id := e.Board.StatCount
	e.Board.Stats[id].Data = program
	e.Board.Stats[id].DataLen = int16(len(program))
	return id
}

// An object that walks until it hits something and then removes itself is
// sent THUD once more by the tick that removed it, with its program already
// freed. The search for the label finds nothing and the board plays on.
func TestAnObjectThatDiesAgainstAWallDoesNotStopTheBoard(t *testing.T) {
	e := playableEngine(t)
	addObjectWithProgram(e, 4, 10, "#walk w\r#end\r:thud\r#die\r")
	before := e.Board.StatCount
	for i := 0; i < 40; i++ {
		e.GameStep(nil)
	}
	if e.Board.StatCount != before-1 {
		t.Fatalf("StatCount = %d, want %d: the object should have removed itself", e.Board.StatCount, before-1)
	}
	if e.Board.Tiles[2][10].Element == E_OBJECT || e.Board.Tiles[4][10].Element == E_OBJECT {
		t.Fatal("the object is still on the board")
	}
}

// A stat can carry a step longer than one cell, and from the top row that
// step points above the tile array. The square counts as a board edge: the
// object stays where it is and is sent THUD.
func TestAnObjectSteppingPastTheTopEdgeIsBlocked(t *testing.T) {
	e := playableEngine(t)
	id := addObjectWithProgram(e, 9, 2, "#end\r:thud\r#char 33\r")
	e.Board.Stats[id].StepY = -2
	for i := 0; i < 6; i++ {
		e.GameStep(nil)
	}
	stat := e.Board.Stats[id]
	if stat.X != 9 || stat.Y != 2 {
		t.Fatalf("object at (%d,%d), want it left at (9,2)", stat.X, stat.Y)
	}
	if stat.P1 != 33 {
		t.Fatalf("object char = %d, want 33: THUD should have run", stat.P1)
	}
}

func TestTileOrBoardEdgeOutsideTheArrayIsABoardEdge(t *testing.T) {
	e := playableEngine(t)
	for _, at := range [][2]int16{{9, -1}, {9, BOARD_HEIGHT + 2}, {-1, 5}, {BOARD_WIDTH + 2, 5}} {
		if got := e.tileOrBoardEdge(at[0], at[1]); got != TileBoardEdge {
			t.Errorf("tileOrBoardEdge(%d,%d) = %+v, want a board edge", at[0], at[1], got)
		}
	}
	if got := e.tileOrBoardEdge(5, 5); got != e.Board.Tiles[5][5] {
		t.Errorf("tileOrBoardEdge(5,5) = %+v, want the tile there", got)
	}
}

// worldWithStubLastBoard is a two-board world whose second board is four
// bytes long, too short for a board name. linked says whether board 0 has an
// edge link to it.
func worldWithStubLastBoard(t *testing.T, linked bool) []byte {
	t.Helper()
	e := NewEngine()
	e.Headless = true
	e.WorldCreate()
	if linked {
		e.Board.Info.NeighborBoards[0] = 1
	}
	e.BoardClose()
	e.World.BoardCount = 1
	e.World.BoardData[1] = []byte{0x02, 0x3a, 0x63, 0x3b}
	e.World.BoardLen[1] = 4
	var buf bytes.Buffer
	if err := e.worldWriteTo(&buf); err != nil {
		t.Fatalf("worldWriteTo: %v", err)
	}
	return buf.Bytes()
}

func TestAWorldWithAnUnreachableStubBoardLoads(t *testing.T) {
	world, err := LoadWorldBytes(worldWithStubLastBoard(t, false))
	if err != nil {
		t.Fatalf("LoadWorldBytes: %v", err)
	}
	if err := validateGeneratedZWD(worldWithStubLastBoard(t, false)); err != nil {
		t.Fatalf("the world fails the play check: %v", err)
	}

	e := newSnapshotEngine()
	e.World = world
	e.BoardOpen(1)
	if e.World.Info.CurrentBoard != 1 {
		t.Fatalf("CurrentBoard = %d, want 1", e.World.Info.CurrentBoard)
	}
	if e.Board.StatCount != 0 || e.Board.Tiles[1][1] != TileBorder {
		t.Fatalf("the stub board did not open as a blank board: StatCount %d, corner %+v", e.Board.StatCount, e.Board.Tiles[1][1])
	}
	if e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Element != E_PLAYER {
		t.Fatal("the blank board has no player square")
	}
}

func TestAWorldWhoseStubBoardCanBeWalkedIntoIsRefused(t *testing.T) {
	if _, err := LoadWorldBytes(worldWithStubLastBoard(t, true)); !errors.Is(err, ErrWorldCorrupt) {
		t.Fatalf("LoadWorldBytes error = %v, want ErrWorldCorrupt", err)
	}
}

// A board length with the top bit set is refused as a damaged file before
// anything is allocated for it.
func TestAWorldWithANegativeBoardLengthIsRefused(t *testing.T) {
	data := worldBytesFromFreshWorld(t)
	const headerSize = 512
	bad := append([]byte(nil), data...)
	StoreInt16(bad[headerSize:headerSize+2], -2)

	if _, err := LoadWorldBytes(bad); !errors.Is(err, ErrWorldCorrupt) {
		t.Fatalf("LoadWorldBytes error = %v, want ErrWorldCorrupt", err)
	}
	if err := validateGeneratedZWD(bad); !errors.Is(err, ErrWorldCorrupt) {
		t.Fatalf("play check error = %v, want ErrWorldCorrupt", err)
	}
}
