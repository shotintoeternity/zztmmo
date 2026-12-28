package zztgo

import (
	"reflect"
	"testing"
)

// Each kind of world event is recorded where the engine performs the action,
// with the stat identity of what was involved; nothing that happens on a
// square the screen hides is sent; the events never reach StateHash; and a
// room's diff carries each tick's events once.

// stepWorld runs one tick with the given input and returns every world event
// recorded during it, before any disclosure filter.
func stepWorld(e *Engine, tick ScriptedTick) []WorldEvent {
	e.SetInputSource(&ScriptedInput{Ticks: []ScriptedTick{tick}})
	e.InputUpdate()
	e.GameStep(nil)
	return append([]WorldEvent(nil), e.WorldEvents...)
}

func findWorldEvent(events []WorldEvent, kind string) (WorldEvent, bool) {
	for _, ev := range events {
		if ev.Type == kind {
			return ev, true
		}
	}
	return WorldEvent{}, false
}

func wantWorldEvent(t *testing.T, events []WorldEvent, want WorldEvent) {
	t.Helper()
	got, ok := findWorldEvent(events, want.Type)
	if !ok {
		t.Fatalf("no %q event in %+v", want.Type, events)
	}
	if got != want {
		t.Fatalf("%s event = %+v, want %+v", want.Type, got, want)
	}
}

func TestWorldEventMoveWhenAStatSteps(t *testing.T) {
	e := newStatIdentityEngine(t)
	player := e.StatIdentity[0]
	events := stepWorld(e, ScriptedTick{DeltaX: 1})
	wantWorldEvent(t, events, WorldEvent{Type: WorldEventMove, ID: player, Element: E_PLAYER, FromX: 15, FromY: 15, X: 16, Y: 15})
}

func TestWorldEventPushWhenAPlayerPushesABoulder(t *testing.T) {
	e := newStatIdentityEngine(t)
	e.Board.Tiles[16][15] = TTile{Element: E_BOULDER, Color: 0x0E}
	events := stepWorld(e, ScriptedTick{DeltaX: 1})
	wantWorldEvent(t, events, WorldEvent{Type: WorldEventPush, Element: E_BOULDER, FromX: 16, FromY: 15, X: 17, Y: 15})
	if e.Board.Tiles[17][15].Element != E_BOULDER {
		t.Fatal("the boulder did not move")
	}
}

func TestWorldEventTransportWhenAPlayerEntersATransporter(t *testing.T) {
	e := newStatIdentityEngine(t)
	template := StatTemplateDefault
	template.StepX = 1
	e.AddStat(16, 15, E_TRANSPORTER, int16(ElementDefs[E_TRANSPORTER].Color), ElementDefs[E_TRANSPORTER].Cycle, template)
	player := e.StatIdentity[0]
	events := stepWorld(e, ScriptedTick{DeltaX: 1})
	wantWorldEvent(t, events, WorldEvent{Type: WorldEventTransport, ID: player, Element: E_PLAYER, FromX: 15, FromY: 15, X: 17, Y: 15})
	if e.Board.Stats[0].X != 17 {
		t.Fatalf("the player is at %d,%d, want 17,15", e.Board.Stats[0].X, e.Board.Stats[0].Y)
	}
}

func TestWorldEventShootWhenAPlayerFires(t *testing.T) {
	e := newStatIdentityEngine(t)
	e.PlayerFor(0).Ammo = 5
	events := stepWorld(e, ScriptedTick{DeltaX: 1, Shift: true})
	ev, ok := findWorldEvent(events, WorldEventShoot)
	if !ok {
		t.Fatalf("no shoot event in %+v", events)
	}
	if ev.ID == 0 || ev.Element != E_BULLET || ev.FromX != 15 || ev.FromY != 15 || ev.X != 16 || ev.Y != 15 {
		t.Fatalf("shoot event = %+v, want a bullet with an identity from 15,15 to 16,15", ev)
	}
	if got := e.identityAt(ev.X, ev.Y); got != ev.ID && e.Board.Tiles[ev.X][ev.Y].Element == E_BULLET {
		t.Fatalf("the bullet on 16,15 has identity %d, the event names %d", got, ev.ID)
	}
}

func TestWorldEventDestroyWhenAShotBreaksAWall(t *testing.T) {
	e := newStatIdentityEngine(t)
	e.PlayerFor(0).Ammo = 5
	e.Board.Tiles[16][15] = TTile{Element: E_BREAKABLE, Color: 0x0A}
	events := stepWorld(e, ScriptedTick{DeltaX: 1, Shift: true})
	wantWorldEvent(t, events, WorldEvent{Type: WorldEventDestroy, Element: E_BREAKABLE, FromX: 16, FromY: 15, X: 16, Y: 15})
}

func TestWorldEventDestroyNamesTheCreatureKilled(t *testing.T) {
	e := newStatIdentityEngine(t)
	addLion(e, 16, 15, 1)
	lion := e.StatIdentity[1]
	events := stepWorld(e, ScriptedTick{DeltaX: 1})
	wantWorldEvent(t, events, WorldEvent{Type: WorldEventDestroy, ID: lion, Element: E_LION, FromX: 16, FromY: 15, X: 16, Y: 15})
	for _, ev := range events {
		if ev.Type == WorldEventDestroy && ev.Element == E_PLAYER {
			t.Fatalf("the hurt player was reported destroyed: %+v", ev)
		}
	}
}

// addBomb places a lit bomb whose fuse reaches 1 on its next tick.
func addBomb(e *Engine, x, y int16) uint32 {
	template := StatTemplateDefault
	template.P1 = 2
	e.AddStat(x, y, E_BOMB, int16(ElementDefs[E_BOMB].Color), 1, template)
	return e.StatIdentity[e.Board.StatCount]
}

func TestWorldEventExplodeWhenABombGoesOff(t *testing.T) {
	e := newStatIdentityEngine(t)
	bomb := addBomb(e, 30, 10)
	events := stepWorld(e, ScriptedTick{})
	wantWorldEvent(t, events, WorldEvent{Type: WorldEventExplode, ID: bomb, Element: E_BOMB, FromX: 30, FromY: 10, X: 30, Y: 10})
}

// A bomb going off in an unlit corner of a dark room is recorded, but the
// screen draws its square as fog, so it is not sent.
func TestWorldEventsInTheDarkAreNotSent(t *testing.T) {
	e := newStatIdentityEngine(t)
	e.Board.Info.IsDark = true
	addBomb(e, 50, 20)
	events := stepWorld(e, ScriptedTick{})
	if _, ok := findWorldEvent(events, WorldEventExplode); !ok {
		t.Fatalf("the bomb did not go off: %+v", events)
	}
	drawWholeBoard(e)
	for _, ev := range e.DrainWorldEvents() {
		if ev.X == 50 && ev.Y == 20 {
			t.Fatalf("an event on an unlit square was sent: %+v", ev)
		}
	}

	lit := newStatIdentityEngine(t)
	addBomb(lit, 50, 20)
	stepWorld(lit, ScriptedTick{})
	drawWholeBoard(lit)
	if _, ok := findWorldEvent(lit.DrainWorldEvents(), WorldEventExplode); !ok {
		t.Fatal("the same explosion in a lit room was not sent")
	}
}

// A broken wall leaves an empty square, and a shot may have left its first
// square by the end of the tick. An empty square in plain sight hides nothing,
// so both events are sent; the same wall broken in the dark is not.
func TestWorldEventsEndingOnAnEmptySquareAreSent(t *testing.T) {
	shoot := func(setUp func(*Engine)) *Engine {
		e := newStatIdentityEngine(t)
		e.PlayerFor(0).Ammo = 5
		setUp(e)
		stepWorld(e, ScriptedTick{DeltaX: 1, Shift: true})
		drawWholeBoard(e)
		return e
	}
	wall := func(e *Engine) { e.Board.Tiles[16][15] = TTile{Element: E_BREAKABLE, Color: 0x0A} }

	if _, ok := findWorldEvent(shoot(wall).DrainWorldEvents(), WorldEventDestroy); !ok {
		t.Error("a wall broken in plain sight was not sent")
	}
	if _, ok := findWorldEvent(shoot(func(*Engine) {}).DrainWorldEvents(), WorldEventShoot); !ok {
		t.Error("a shot fired in plain sight was not sent")
	}
	dark := shoot(func(e *Engine) {
		wall(e)
		e.Board.Info.IsDark = true
	})
	if ev, ok := findWorldEvent(dark.DrainWorldEvents(), WorldEventDestroy); ok {
		t.Errorf("a wall broken in the dark was sent: %+v", ev)
	}
}

func TestWorldEventsAreNotPartOfTheStateHash(t *testing.T) {
	e := newStatIdentityEngine(t)
	h := StateHash(e)
	e.WorldEvents = []WorldEvent{{Type: WorldEventExplode, Element: E_BOMB, X: 3, Y: 3}}
	if StateHash(e) != h {
		t.Fatal("StateHash changed when only world events changed")
	}

	run := func(drain bool) []uint64 {
		e := newStatIdentityEngine(t)
		e.RandSeed = 11
		e.PlayerFor(0).Ammo = 20
		addLion(e, 30, 5, 1)
		addBomb(e, 40, 12)
		e.Board.Tiles[16][16] = TTile{Element: E_BOULDER, Color: 0x0E}
		var hashes []uint64
		for i := 0; i < 50; i++ {
			stepWorld(e, ScriptedTick{DeltaX: int16(i%3 - 1), Shift: i%4 == 0})
			if drain {
				drawWholeBoard(e)
				e.DrainWorldEvents()
			}
			hashes = append(hashes, StateHash(e))
		}
		return hashes
	}
	if !reflect.DeepEqual(run(false), run(true)) {
		t.Fatal("draining world events changed the state hashes of the same run")
	}
}

// A room's diff carries the tick's events, and the next diff does not repeat
// them.
func TestRoomDiffCarriesEachTicksWorldEventsOnce(t *testing.T) {
	rm := joinStartRoomManager(t)
	a := joinStartJoin(t, rm)
	e := rm.rooms[joinStartBoard].Engine
	statID := rm.players[a].statID
	identity := e.StatIdentity[statID]
	x, y := int16(e.Board.Stats[statID].X), int16(e.Board.Stats[statID].Y)

	var dx, dy int16
	for _, d := range [][2]int16{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if e.Board.Tiles[x+d[0]][y+d[1]].Element == E_EMPTY {
			dx, dy = d[0], d[1]
			break
		}
	}
	if dx == 0 && dy == 0 {
		t.Fatal("no empty square beside the joined player")
	}

	d := rm.StepDiffs(map[PlayerID]PlayerInput{a: {DeltaX: dx, DeltaY: dy}})[a]
	found := false
	for _, ev := range d.World {
		if ev.Type == WorldEventMove && ev.ID == identity && ev.FromX == x && ev.FromY == y && ev.X == x+dx && ev.Y == y+dy {
			found = true
		}
	}
	if !found {
		t.Fatalf("the diff does not carry the player's move from %d,%d: %+v", x, y, d.World)
	}

	d = rm.StepDiffs(nil)[a]
	for _, ev := range d.World {
		if ev.Type == WorldEventMove && ev.ID == identity {
			t.Fatalf("the next diff repeats the player's move: %+v", ev)
		}
	}
}
