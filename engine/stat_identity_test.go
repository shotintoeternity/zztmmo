package zztgo

import (
	"reflect"
	"testing"
)

// A stat keeps its identity when RemoveStat renumbers the stats above it, a
// hidden stat is never sent, the identity never reaches StateHash, and a client
// that applies a room's snapshot and diffs always holds the room's visible stat
// list.

func newStatIdentityEngine(t *testing.T) *Engine {
	t.Helper()
	e := NewEngine()
	e.Headless = true
	e.VideoInstall()
	e.WorldCreate()
	e.BoardCreate()
	e.Board.Stats[0].X = 15
	e.Board.Stats[0].Y = 15
	e.Board.Tiles[15][15] = TTile{Element: E_PLAYER, Color: 0x1F}
	return e
}

// addLion puts a lion at x,y whose P1 (intelligence) is tag, so the test can
// find the same lion again after renumbering without relying on where it
// wandered.
func addLion(e *Engine, x, y int16, tag byte) {
	template := StatTemplateDefault
	template.P1 = tag
	e.AddStat(x, y, E_LION, int16(ElementDefs[E_LION].Color), ElementDefs[E_LION].Cycle, template)
}

func lionIdentitiesByTag(e *Engine) map[byte]uint32 {
	out := map[byte]uint32{}
	for i := int16(1); i <= e.Board.StatCount; i++ {
		stat := e.Board.Stats[i]
		if e.Board.Tiles[stat.X][stat.Y].Element == E_LION {
			out[stat.P1] = e.StatIdentity[i]
		}
	}
	return out
}

func drawWholeBoard(e *Engine) {
	for x := int16(1); x <= BOARD_WIDTH; x++ {
		for y := int16(1); y <= BOARD_HEIGHT; y++ {
			e.BoardDrawTile(x, y)
		}
	}
}

// The player walks into the lowest-numbered lion and kills it. Every lion above
// it moves down a slot, and each keeps the identity it had.
func TestStatIdentitySurvivesRenumberingWhenACreatureDies(t *testing.T) {
	e := newStatIdentityEngine(t)
	addLion(e, 16, 15, 1) // stat 1, the one the player walks into
	addLion(e, 30, 5, 2)
	addLion(e, 40, 10, 3)
	addLion(e, 50, 20, 4)

	before := lionIdentitiesByTag(e)
	if len(before) != 4 {
		t.Fatalf("set up %d lions, want 4", len(before))
	}
	seen := map[uint32]bool{e.StatIdentity[0]: true}
	for _, id := range before {
		if id == 0 || seen[id] {
			t.Fatalf("identities are not distinct and non-zero: player %d, lions %v", e.StatIdentity[0], before)
		}
		seen[id] = true
	}
	playerIdentity := e.StatIdentity[0]

	e.SetInputSource(&ScriptedInput{Ticks: []ScriptedTick{{DeltaX: 1, DeltaY: 0}}})
	e.InputUpdate()
	e.GameStep(nil)

	// The lion's stat is removed; the damage message adds a message timer
	// stat at 0,0 (DisplayMessage), so StatCount alone does not show the kill.
	after := lionIdentitiesByTag(e)
	if len(after) != 3 {
		t.Fatalf("%d lions after the player walked into one, want 3", len(after))
	}
	if _, ok := after[1]; ok {
		t.Fatal("the lion the player walked into is still on the board")
	}
	for tag := byte(2); tag <= 4; tag++ {
		if after[tag] != before[tag] {
			t.Errorf("lion %d has identity %d after renumbering, want %d", tag, after[tag], before[tag])
		}
	}
	if e.StatIdentity[0] != playerIdentity {
		t.Errorf("player identity = %d, want %d", e.StatIdentity[0], playerIdentity)
	}
	if e.StatIdentity[e.Board.StatCount+1] != 0 {
		t.Errorf("the slot freed above the last stat still holds identity %d", e.StatIdentity[e.Board.StatCount+1])
	}

	addLion(e, 20, 20, 5)
	fresh := e.StatIdentity[e.Board.StatCount]
	if seen[fresh] || fresh == 0 {
		t.Errorf("a stat added after the kill got identity %d, which is zero or was already used", fresh)
	}
}

// Opening a board gives every stat on it an identity.
func TestStatIdentityAssignedWhenABoardOpens(t *testing.T) {
	e := newStatIdentityEngine(t)
	addLion(e, 30, 5, 1)
	addLion(e, 40, 10, 2)
	e.BoardClose()
	e.StatIdentity = [MAX_STAT + 2]uint32{}
	e.BoardOpen(e.World.Info.CurrentBoard)

	seen := map[uint32]bool{}
	for i := int16(0); i <= e.Board.StatCount; i++ {
		id := e.StatIdentity[i]
		if id == 0 || seen[id] {
			t.Fatalf("stat %d has identity %d after BoardOpen; want distinct and non-zero", i, id)
		}
		seen[id] = true
	}
}

// A lion in an unlit part of a dark room is drawn as fog, and is not sent.
func TestStatViewsDoNotRevealAStatInTheDark(t *testing.T) {
	e := newStatIdentityEngine(t)
	addLion(e, 40, 10, 1)
	lionIdentity := e.StatIdentity[1]

	e.Board.Info.IsDark = true
	drawWholeBoard(e)
	for _, view := range e.visibleStatViews() {
		if view.ID == lionIdentity {
			t.Fatalf("a lion in an unlit square was sent: %+v", view)
		}
	}

	e.Board.Info.IsDark = false
	drawWholeBoard(e)
	found := false
	for _, view := range e.visibleStatViews() {
		if view.ID == lionIdentity {
			found = view.Element == E_LION && view.X == 40 && view.Y == 10
		}
	}
	if !found {
		t.Fatalf("the lion is not sent, or sent wrong, once the room is lit: %+v", e.visibleStatViews())
	}
}

// StateHash does not read identities: scrambling them changes no hash, and a
// run that builds a stat delta every tick hashes the same as one that does not.
func TestStatIdentityIsNotPartOfTheStateHash(t *testing.T) {
	e := newStatIdentityEngine(t)
	addLion(e, 30, 5, 1)
	addLion(e, 40, 10, 2)
	h := StateHash(e)
	for i := range e.StatIdentity {
		e.StatIdentity[i] = uint32(9000 + i)
	}
	e.nextStatIdentity = 123456
	e.statViewsSent = []StatView{{ID: 1, Element: E_LION, X: 2, Y: 2}}
	e.statViewsResync = true
	if got := StateHash(e); got != h {
		t.Fatalf("StateHash changed when only identities changed: %x, want %x", got, h)
	}

	run := func(buildDeltas bool) []uint64 {
		e := newStatIdentityEngine(t)
		e.RandSeed = 7
		addLion(e, 30, 5, 1)
		addLion(e, 40, 10, 2)
		addLion(e, 20, 8, 3)
		ticks := make([]ScriptedTick, 60)
		for i := range ticks {
			ticks[i] = ScriptedTick{DeltaX: int16(i%3 - 1)}
		}
		e.SetInputSource(&ScriptedInput{Ticks: ticks})
		hashes := make([]uint64, 0, len(ticks))
		for range ticks {
			e.InputUpdate()
			e.GameStep(nil)
			if buildDeltas {
				drawWholeBoard(e)
				e.statViewDelta()
			}
			hashes = append(hashes, StateHash(e))
		}
		return hashes
	}
	without, with := run(false), run(true)
	if !reflect.DeepEqual(without, with) {
		t.Fatal("building stat deltas changed the state hashes of the same run")
	}
}

// clientStats is what a client holds: the room's stat list, by identity.
type clientStats map[uint32]StatView

func (c clientStats) applySnapshot(views []StatView) {
	for id := range c {
		delete(c, id)
	}
	for _, view := range views {
		c[view.ID] = view
	}
}

func (c clientStats) applyDiff(d DiffMessage) {
	if d.StatsFull {
		c.applySnapshot(d.Stats)
		return
	}
	for _, view := range d.Stats {
		c[view.ID] = view
	}
	for _, id := range d.StatsGone {
		delete(c, id)
	}
}

func (c clientStats) equal(views []StatView) bool {
	if len(c) != len(views) {
		return false
	}
	for _, view := range views {
		if c[view.ID] != view {
			return false
		}
	}
	return true
}

// A client that applies its snapshot and then every diff holds exactly the
// room's visible stats after every tick: through creatures moving, a creature
// removed, and a second player joining mid-run (whose snapshot forces the next
// diff to resend the whole list).
func TestRoomStatListStaysInStepWithTheClient(t *testing.T) {
	rm := joinStartRoomManager(t)
	a := joinStartJoin(t, rm)
	room := rm.rooms[joinStartBoard]
	e := room.Engine

	// Three lions on empty squares, so the board has creatures that move.
	added := 0
	for y := int16(2); y < BOARD_HEIGHT && added < 3; y++ {
		for x := int16(2); x < BOARD_WIDTH && added < 3; x++ {
			if e.Board.Tiles[x][y].Element == E_EMPTY && x > 30 {
				addLion(e, x, y, byte(10+added))
				added++
				y += 3
			}
		}
	}

	snap, ok := rm.Snapshot(a)
	if !ok {
		t.Fatal("no snapshot for the joined player")
	}
	if snap.You.StatIdentity == 0 {
		t.Fatal("the snapshot's player has no stat identity")
	}
	foundSelf := false
	for _, view := range snap.Stats {
		if view.ID == snap.You.StatIdentity && view.Element == E_PLAYER {
			foundSelf = true
		}
	}
	if !foundSelf {
		t.Fatalf("the snapshot's stat list does not hold the player's own stat %d: %+v", snap.You.StatIdentity, snap.Stats)
	}

	client := clientStats{}
	client.applySnapshot(snap.Stats)

	var removed uint32
	var b PlayerID
	var bClient clientStats
	sawFull, sawPartial := false, false
	for tick := 0; tick < 40; tick++ {
		switch tick {
		case 10:
			for i := int16(1); i <= e.Board.StatCount; i++ {
				stat := e.Board.Stats[i]
				if e.Board.Tiles[stat.X][stat.Y].Element == E_LION {
					removed = e.StatIdentity[i]
					e.RemoveStat(i)
					break
				}
			}
			if removed == 0 {
				t.Fatal("no lion to remove")
			}
		case 20:
			b = joinStartJoin(t, rm)
			bSnap, ok := rm.Snapshot(b)
			if !ok {
				t.Fatal("no snapshot for the second player")
			}
			bClient = clientStats{}
			bClient.applySnapshot(bSnap.Stats)
		}

		diffs := rm.StepDiffs(nil)
		d := diffs[a]
		if d.StatsFull {
			sawFull = true
		} else if len(d.Stats) > 0 || len(d.StatsGone) > 0 {
			sawPartial = true
		}
		client.applyDiff(d)
		if !client.equal(e.visibleStatViews()) {
			t.Fatalf("tick %d: the client's stats %v differ from the room's %v", tick, client, e.visibleStatViews())
		}
		if tick == 10 {
			if d.StatsFull {
				t.Fatal("the diff after a removal resent the whole list instead of naming what went")
			}
			gone := false
			for _, id := range d.StatsGone {
				if id == removed {
					gone = true
				}
			}
			if !gone {
				t.Fatalf("the diff after removing lion %d does not name it gone: %+v", removed, d.StatsGone)
			}
		}
		if tick == 20 && !d.StatsFull {
			t.Fatal("the diff after a join's snapshot did not resend the whole list")
		}
		if bClient != nil {
			bClient.applyDiff(diffs[b])
			if !bClient.equal(e.visibleStatViews()) {
				t.Fatalf("tick %d: the second player's stats differ from the room's", tick)
			}
		}
	}
	if !sawFull || !sawPartial {
		t.Fatalf("expected both full and partial diffs over the run (full %v, partial %v)", sawFull, sawPartial)
	}
}
