package zztgo

// M42.6: a board's starting kit reaches every player once, not only the first
// to arrive. Owner-reported: on COTS24HR's "Apartment" an object opens with
// `#give gems 20` / `#give torches 120` and another runs #endgame when a
// `#take torches 1` fails, so a player arriving after somebody else had already
// been given the torches died on arrival.

import (
	"testing"
)

const boardKitKit = "@kit\r#give gems 20\r#give torches 120\r"

// boardKitWorld is CONTROL with a kit object on board 1, away from the start.
func boardKitWorld(t *testing.T, program string) TWorld {
	t.Helper()
	world := joinStartRoomManager(t).world
	e := newSnapshotEngine()
	e.World = cloneWorld(world)
	e.BoardOpen(joinStartBoard)
	e.Board.Tiles[40][5] = TTile{Element: E_EMPTY}
	e.AddStat(40, 5, E_OBJECT, 0x0F, 3, StatTemplateDefault)
	stat := &e.Board.Stats[e.Board.StatCount]
	stat.Data = program
	stat.DataLen = int16(len(program))
	stat.DataPos = 0
	e.BoardClose()
	return e.World
}

func boardKitSteps(rm *RoomManager, n int) {
	for i := 0; i < n; i++ {
		rm.Step(map[PlayerID]PlayerInput{})
	}
}

func boardKitTorches(rm *RoomManager, id PlayerID) int16 {
	return rm.players[id].state.Torches
}

func TestBoardKitObjectKitReadsTheOpeningGives(t *testing.T) {
	gives, end := objectKit(boardKitKit)
	if len(gives) != 2 || gives[1].counter != "TORCHES" || gives[1].amount != 120 {
		t.Fatalf("kit = %+v", gives)
	}
	if int(end) != len(boardKitKit) {
		t.Fatalf("kit ends at %d, want %d", end, len(boardKitKit))
	}
	for _, notKit := range []string{
		"@vendor\r#end\r:touch\r#give ammo 5\r",
		"@x\r#if blue #give torches 5\r",
		"@x\r:start\r#give torches 5\r",
		"@x\r#take torches 1 out\r#give torches 5\r",
	} {
		if gives, _ := objectKit(notKit); len(gives) != 0 {
			t.Fatalf("%q read as a kit: %+v", notKit, gives)
		}
	}
}

// The reported bug: the first player gets the kit from the object itself; a
// second player who arrives after it has run gets it too.
func TestBoardKitAPlayerArrivingAfterTheKitRanStillGetsIt(t *testing.T) {
	rm := NewRoomManager(boardKitWorld(t, boardKitKit))
	a := joinStartJoin(t, rm)
	boardKitSteps(rm, 10)
	if got := boardKitTorches(rm, a); got != 120 {
		t.Fatalf("the first player has %d torches, want 120 from the object", got)
	}
	b := joinStartJoin(t, rm)
	boardKitSteps(rm, 2)
	if got := boardKitTorches(rm, b); got != 120 {
		t.Fatalf("the second player has %d torches, want the board's kit (120)", got)
	}
	if got := boardKitTorches(rm, a); got != 120 {
		t.Fatalf("the first player now has %d torches; the kit was given twice", got)
	}
}

// The production case: the world comes back from an autosave written after the
// kit had run, so nobody on the restored board can be given it by the object.
func TestBoardKitKitReachesAPlayerAfterAnAutosaveRestore(t *testing.T) {
	world := boardKitWorld(t, boardKitKit)
	rm := autosaveJoinRestored(t, world, func(rm *RoomManager) {
		a := joinStartJoin(t, rm)
		boardKitSteps(rm, 10)
		rm.LeavePlayer(a)
	})
	b := joinStartJoin(t, rm)
	boardKitSteps(rm, 2)
	if got := boardKitTorches(rm, b); got != 120 {
		t.Fatalf("the player on the restored board has %d torches, want 120", got)
	}
}

// Once per player per board: arriving again does not hand it out again.
func TestTheKitIsOncePerPlayerPerBoard(t *testing.T) {
	rm := NewRoomManager(boardKitWorld(t, boardKitKit))
	a := joinStartJoin(t, rm)
	boardKitSteps(rm, 10)
	b := joinStartJoin(t, rm)
	boardKitSteps(rm, 2)
	rm.players[b].kitPending = true // as a passage back onto the board would
	boardKitSteps(rm, 2)
	if got := boardKitTorches(rm, b); got != 120 {
		t.Fatalf("a second arrival gave the kit again: %d torches", got)
	}
	_ = a
}

// A gift that needs a touch is not a kit; it still goes to whoever touches.
func TestBoardKitATouchGiftIsNotAKit(t *testing.T) {
	rm := NewRoomManager(boardKitWorld(t, "@chest\r#end\r:touch\r#give torches 5\r"))
	joinStartJoin(t, rm)
	boardKitSteps(rm, 10)
	b := joinStartJoin(t, rm)
	boardKitSteps(rm, 2)
	if got := boardKitTorches(rm, b); got != 0 {
		t.Fatalf("a touch gift was handed out on arrival: %d torches", got)
	}
}
