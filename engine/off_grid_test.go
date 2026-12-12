package zztgo

import "testing"

// A transporter whose step is longer than a cell indexes its animation
// string outside the eight characters. The draw answers what vanilla's
// memory holds there.
func TestATransporterWithALongStepDraws(t *testing.T) {
	for _, c := range []struct {
		chars string
		index int16
		want  byte
	}{
		{TransporterNSChars, 1, '^'},
		{TransporterNSChars, 8, '-'},
		{TransporterEWChars, 4, 0xb3},
		{TransporterNSChars, 0, 8},
		{TransporterEWChars, 0, 8},
		{TransporterNSChars, 9, 0},
		{TransporterEWChars, -1, 0},
		{TransporterNSChars, -1, 0},
	} {
		if got := transporterChar(c.chars, c.index); got != c.want {
			t.Errorf("transporterChar(%q, %d) = %d, want %d", c.chars, c.index, got, c.want)
		}
	}

	for _, step := range [][2]int16{{0, -2}, {0, 2}, {-2, 0}, {2, 0}} {
		e := playableEngine(t)
		e.AddStat(20, 10, E_TRANSPORTER, 0x0F, 2, StatTemplateDefault)
		id := e.Board.StatCount
		e.Board.Stats[id].StepX, e.Board.Stats[id].StepY = step[0], step[1]
		for i := 0; i < 12; i++ {
			e.GameStep(nil)
		}
	}
}

// An object whose step carries it past the top of the board by several rows
// is blocked there and sent THUD.
func TestAnObjectSteppingFarPastTheTopEdgeIsBlocked(t *testing.T) {
	e := playableEngine(t)
	id := addObjectWithProgram(e, 9, 2, "#end\r:thud\r#char 33\r")
	e.Board.Stats[id].StepY = -10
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

// An object's program asks for the nearest player, which looks at the tile
// under every stat. A stat off the grid is not a player.
func TestAnObjectRunsBesideAStatPlacedOffTheGrid(t *testing.T) {
	e := playableEngine(t)
	e.Board.StatCount++
	off := e.Board.StatCount
	e.Board.Stats[off] = StatTemplateDefault
	e.Board.Stats[off].X = 100
	e.Board.Stats[off].Y = 5
	e.Board.Stats[off].Cycle = 1
	id := addObjectWithProgram(e, 9, 5, "#char 33\r#end\r")
	for i := 0; i < 4; i++ {
		e.GameStep(nil)
	}
	if e.Board.Stats[id].P1 != 33 {
		t.Fatalf("object char = %d, want 33: its program should have run", e.Board.Stats[id].P1)
	}
	if got := e.PlayerCount(); got != 1 {
		t.Fatalf("PlayerCount = %d, want 1", got)
	}
}

// A centipede head with a long step looks past the board for its next
// square, and a segment can carry a follower that is no stat at all.
func TestACentipedeWithALongStepOrABadFollowerTicks(t *testing.T) {
	e := playableEngine(t)
	e.AddStat(2, 2, E_CENTIPEDE_HEAD, 0x0F, 1, StatTemplateDefault)
	head := e.Board.StatCount
	e.Board.Stats[head].StepY = -3
	for i := 0; i < 10; i++ {
		e.GameStep(nil)
	}

	e = playableEngine(t)
	e.AddStat(10, 10, E_CENTIPEDE_HEAD, 0x0F, 1, StatTemplateDefault)
	head = e.Board.StatCount
	e.AddStat(11, 10, E_CENTIPEDE_SEGMENT, 0x0F, 1, StatTemplateDefault)
	segment := e.Board.StatCount
	e.Board.Stats[head].StepX = -1
	e.Board.Stats[head].Follower = segment
	e.Board.Stats[segment].Leader = head
	e.Board.Stats[segment].Follower = -29
	for i := 0; i < 10; i++ {
		e.GameStep(nil)
	}
}

// A head whose follower link is a negative number other than -1 reaches the
// player: it attacks and promotes nothing.
func TestACentipedeHeadWithABadFollowerAttacksThePlayer(t *testing.T) {
	e := playableEngine(t)
	player := e.Board.Stats[0]
	e.AddStat(int16(player.X)+1, int16(player.Y), E_CENTIPEDE_HEAD, 0x0F, 1, StatTemplateDefault)
	head := e.Board.StatCount
	e.Board.Stats[head].StepX = -1
	e.Board.Stats[head].P1 = 0
	e.Board.Stats[head].Follower = -29
	for i := 0; i < 10; i++ {
		e.GameStep(nil)
	}
}

// A title board whose player stat sits one column past the tile array still
// gives a title screen and a title simulation.
func TestATitleBoardWithItsPlayerOffTheGridStillShows(t *testing.T) {
	e := playableEngine(t)
	e.Board.Stats[0].X = BOARD_WIDTH + 2
	e.BoardClose()
	world := e.World

	if cells := TitleScreenCells(cloneWorld(world)); len(cells) == 0 {
		t.Fatal("no title screen cells")
	}
	sim := NewTitleSim(world)
	if len(sim.Screen()) == 0 {
		t.Fatal("no title simulation screen")
	}
	for i := 0; i < 10; i++ {
		sim.Tick()
	}
}

// offGridStepper is a stat of the given element next to the top edge whose
// step reaches several rows past it.
func offGridStepper(e *Engine, element byte, x, y, stepX, stepY int16) int16 {
	e.AddStat(x, y, element, 0x0F, 1, StatTemplateDefault)
	id := e.Board.StatCount
	e.Board.Stats[id].StepX = stepX
	e.Board.Stats[id].StepY = stepY
	return id
}

func TestARuffianSteppingOffTheBoardIsBlocked(t *testing.T) {
	for _, step := range [][2]int16{{0, -5}, {-40, 0}, {0, 40}, {70, 0}} {
		e := playableEngine(t)
		id := offGridStepper(e, E_RUFFIAN, 20, 3, step[0], step[1])
		e.Board.Stats[id].P1 = 0
		e.GameStep(nil)
		stat := e.Board.Stats[id]
		if stat.X != 20 || stat.Y != 3 || stat.StepX != 0 || stat.StepY != 0 {
			t.Fatalf("step %v: ruffian at (%d,%d) step (%d,%d), want it stopped at (20,3)", step, stat.X, stat.Y, stat.StepX, stat.StepY)
		}
	}
}

func TestABulletFlyingOffTheBoardIsRemoved(t *testing.T) {
	for _, step := range [][2]int16{{0, -5}, {-40, 0}, {0, 40}, {70, 0}} {
		e := playableEngine(t)
		offGridStepper(e, E_BULLET, 20, 3, step[0], step[1])
		before := e.Board.StatCount
		e.GameStep(nil)
		if e.Board.StatCount != before-1 || e.Board.Tiles[20][3].Element == E_BULLET {
			t.Fatalf("step %v: stat count %d (was %d), tile %d; want the bullet gone", step, e.Board.StatCount, before, e.Board.Tiles[20][3].Element)
		}
	}
}

func TestABlinkWallWhoseRayLeavesTheBoardTicks(t *testing.T) {
	for _, step := range [][2]int16{{0, -5}, {-40, 0}, {0, 40}, {70, 0}, {0, -2}, {2, 0}} {
		e := playableEngine(t)
		id := offGridStepper(e, E_BLINK_WALL, 20, 3, step[0], step[1])
		e.Board.Stats[id].P1 = 0
		e.Board.Stats[id].P2 = 1
		for i := 0; i < 12; i++ {
			e.GameStep(nil)
		}
	}
}

func TestADuplicatorReachingOffTheBoardCopiesNothing(t *testing.T) {
	for _, step := range [][2]int16{{0, -5}, {0, 5}, {-40, 0}, {40, 0}} {
		e := playableEngine(t)
		id := offGridStepper(e, E_DUPLICATOR, 20, 3, step[0], step[1])
		e.Board.Stats[id].P1 = 5
		before := e.Board.StatCount
		e.GameStep(nil)
		if e.Board.StatCount != before {
			t.Fatalf("step %v: stat count %d, was %d", step, e.Board.StatCount, before)
		}
	}
}

func TestAPusherSteppingOffTheBoardStaysPut(t *testing.T) {
	for _, step := range [][2]int16{{0, -5}, {-40, 0}, {0, 40}, {70, 0}} {
		e := playableEngine(t)
		id := offGridStepper(e, E_PUSHER, 20, 3, step[0], step[1])
		e.GameStep(nil)
		if stat := e.Board.Stats[id]; stat.X != 20 || stat.Y != 3 {
			t.Fatalf("step %v: pusher at (%d,%d), want (20,3)", step, stat.X, stat.Y)
		}
	}
}

// A boulder pushed toward a square off the board does not move.
func TestAPushThatWouldLeaveTheBoardMovesNothing(t *testing.T) {
	e := playableEngine(t)
	e.Board.Tiles[20][3].Element = E_BOULDER
	e.ElementPushablePush(20, 3, 0, -5)
	e.ElementPushablePush(20, -4, 0, -1)
	if e.Board.Tiles[20][3].Element != E_BOULDER {
		t.Fatalf("the boulder left (20,3): tile is %d", e.Board.Tiles[20][3].Element)
	}
}
