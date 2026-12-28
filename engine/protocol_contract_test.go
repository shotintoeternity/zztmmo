package zztgo

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The files under fixtures/protocol are the protocol as a client in another
// repository sees it: contract.json lists every message, event, field, route
// and constant, and the rest are sample frames the engine produced. Such a
// client keeps a copy and tests its parser against it.
//
// A change to the protocol fails TestProtocolContract until the files are
// written again:
//
//	ZZT_PROTOCOL_REGEN=1 go test -count=1 -run TestProtocolContract .
//
// Writing them again refuses to drop anything the committed contract lists
// unless ProtocolVersion has gone up, because a client may depend on it.

const protocolContractDir = "../fixtures/protocol"

type protocolContract struct {
	ProtocolVersion int                 `json:"protocolVersion"`
	TickMs          int64               `json:"tickMs"`
	BoardWidth      int                 `json:"boardWidth"`
	BoardHeight     int                 `json:"boardHeight"`
	Keymask         map[string]int      `json:"keymask"`
	Elements        map[string]int      `json:"elements"`
	Messages        []string            `json:"messages"`
	Events          []string            `json:"events"`
	WorldEvents     []string            `json:"worldEvents"`
	Routes          []string            `json:"routes"`
	Fields          map[string][]string `json:"fields"`
}

func jsonFieldNames(v interface{}) []string {
	var out []string
	typ := reflect.TypeOf(v)
	for i := 0; i < typ.NumField(); i++ {
		name := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

func currentProtocolContract(t *testing.T) protocolContract {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var source strings.Builder
	for _, name := range files {
		if !strings.HasSuffix(name, "_test.go") {
			source.WriteString(mustRead(t, name))
		}
	}
	elements := map[string]int{}
	for _, m := range regexp.MustCompile(`(?m)^\s+(E_[A-Z_]+)\s+= (\d+)`).FindAllStringSubmatch(mustRead(t, "gamevars.go"), -1) {
		var n int
		if err := json.Unmarshal([]byte(m[2]), &n); err != nil {
			t.Fatal(err)
		}
		elements[m[1]] = n
	}
	routes := distinctMatches(regexp.MustCompile(`mux\.HandleFunc\("(/[a-zA-Z0-9/_-]+)"`), mustRead(t, "web_api.go"))
	routes = append(routes, "/ws")
	sort.Strings(routes)

	c := protocolContract{
		ProtocolVersion: ProtocolVersion,
		TickMs:          ServerTickDuration.Milliseconds(),
		BoardWidth:      BOARD_WIDTH,
		BoardHeight:     BOARD_HEIGHT,
		Keymask: map[string]int{
			"up": int(InputMaskUp), "down": int(InputMaskDown), "left": int(InputMaskLeft),
			"right": int(InputMaskRight), "shift": int(InputMaskShift), "shoot": int(InputMaskShoot),
		},
		Elements:    elements,
		Messages:    distinctMatches(regexp.MustCompile(`MessageType\w+\s*=\s*"([a-zA-Z]+)"`), mustRead(t, "protocol.go")),
		Events:      distinctMatches(regexp.MustCompile(`ProtocolEvent\{\s*Type:\s*"([a-zA-Z]+)"`), source.String()),
		WorldEvents: distinctMatches(regexp.MustCompile(`WorldEvent\w+\s*=\s*"([a-zA-Z]+)"`), mustRead(t, "world_events.go")),
		Routes:      routes,
		Fields: map[string][]string{
			"join":        jsonFieldNames(JoinMessage{}),
			"input":       jsonFieldNames(InputMessage{}),
			"snapshot":    jsonFieldNames(SnapshotMessage{}),
			"diff":        jsonFieldNames(DiffMessage{}),
			"boardChange": jsonFieldNames(BoardChangeMessage{}),
			"event":       jsonFieldNames(EventMessage{}),
			"cell":        jsonFieldNames(ScreenCell{}),
			"player":      jsonFieldNames(PlayerSnapshot{}),
			"hud":         jsonFieldNames(HUDSnapshot{}),
			"stat":        jsonFieldNames(StatView{}),
			"worldEvent":  jsonFieldNames(WorldEvent{}),
			"uiEvent":     jsonFieldNames(ProtocolEvent{}),
		},
	}
	for name, n := range map[string]int{"elements": len(c.Elements), "messages": len(c.Messages), "events": len(c.Events), "world events": len(c.WorldEvents)} {
		if n == 0 {
			t.Fatalf("found no %s in the source", name)
		}
	}
	return c
}

// contractLosses is what old promises and now does not provide.
func contractLosses(old, now protocolContract) []string {
	var lost []string
	missing := func(kind string, before, after []string) {
		have := map[string]bool{}
		for _, name := range after {
			have[name] = true
		}
		for _, name := range before {
			if !have[name] {
				lost = append(lost, kind+" "+name)
			}
		}
	}
	values := func(kind string, before, after map[string]int) {
		for name, value := range before {
			if got, ok := after[name]; !ok || got != value {
				lost = append(lost, kind+" "+name)
			}
		}
	}
	missing("message", old.Messages, now.Messages)
	missing("event", old.Events, now.Events)
	missing("world event", old.WorldEvents, now.WorldEvents)
	missing("route", old.Routes, now.Routes)
	for name, fields := range old.Fields {
		missing(name+" field", fields, now.Fields[name])
	}
	values("element", old.Elements, now.Elements)
	values("keymask", old.Keymask, now.Keymask)
	if old.TickMs != now.TickMs || old.BoardWidth != now.BoardWidth || old.BoardHeight != now.BoardHeight {
		lost = append(lost, "the tick or board size")
	}
	sort.Strings(lost)
	return lost
}

// contractSnapshot is e's snapshot without what says nothing to a parser: the
// state hash, and the cells of a plain empty square.
func contractSnapshot(e *Engine) SnapshotMessage {
	drawWholeBoard(e)
	you := playerSnapshot(e, 1, 0)
	you.Name = "Ana"
	you.Color = "#2040c0"
	s := NewSnapshotMessage(e, 1, 1, 0, []PlayerSnapshot{you})
	s.You = you
	s.World = "TOWN"
	s.Hash = 0
	s.ResumeToken = "recorded-token"
	s.Watchers = 1
	var cells []ScreenCell
	for _, cell := range s.Screen {
		if cell.Element != 0 || (cell.Ch != ' ' && cell.Ch != 0 && cell.Ch != 0xB0) {
			cells = append(cells, cell)
		}
	}
	s.Screen = cells
	return s
}

func contractDiff(t *testing.T, kind string, setUp func(*Engine), tick ScriptedTick) DiffMessage {
	t.Helper()
	e := newStatIdentityEngine(t)
	e.RandSeed = 1
	e.PlayerFor(0).Ammo = 5
	setUp(e)
	drawWholeBoard(e)
	e.snapshotStatViews()
	stepWorld(e, tick)
	drawWholeBoard(e)
	world := e.DrainWorldEvents()
	if _, ok := findWorldEvent(world, kind); !ok {
		t.Fatalf("the %s sample has no %s event: %+v", kind, kind, world)
	}
	hud := hudSnapshot(e, 0)
	return DiffMessage{
		Type: MessageTypeDiff, BoardID: 1, Tick: e.CurrentTick,
		Players: []PlayerSnapshot{playerSnapshot(e, 1, 0)},
		HUD:     &hud,
		Stats:   e.snapshotStatViews(), StatsFull: true,
		World: world,
	}
}

func protocolContractFiles(t *testing.T) map[string]interface{} {
	t.Helper()
	lit := newStatIdentityEngine(t)
	lit.RandSeed = 1
	addLion(lit, 30, 5, 1)
	lit.Board.Tiles[20][10] = TTile{Element: E_BOULDER, Color: 0x0E}
	lit.Board.Tiles[21][10] = TTile{Element: E_FAKE, Color: 0x0A}

	dark := newStatIdentityEngine(t)
	dark.RandSeed = 1
	dark.Board.Info.IsDark = true
	addLion(dark, 30, 5, 1)
	dark.Board.Tiles[17][15] = TTile{Element: E_TORCH, Color: 0x06}
	darkSnapshot := contractSnapshot(dark)

	files := map[string]interface{}{
		"contract.json":      currentProtocolContract(t),
		"snapshot.json":      contractSnapshot(lit),
		"snapshot_dark.json": darkSnapshot,
		"board_change.json":  BoardChangeMessage{Type: MessageTypeBoardChange, Snapshot: darkSnapshot},
		"diff_stats_gone.json": DiffMessage{
			Type: MessageTypeDiff, BoardID: 1, Tick: 2,
			Cells: []ScreenCell{{X: 29, Y: 4, Ch: ' ', Color: 0x0F}},
			Stats: []StatView{{ID: 1, Element: E_PLAYER, X: 16, Y: 15}}, StatsGone: []uint32{2},
		},
	}
	files["diff_move.json"] = contractDiff(t, WorldEventMove, func(*Engine) {}, ScriptedTick{DeltaX: 1})
	files["diff_push.json"] = contractDiff(t, WorldEventPush, func(e *Engine) {
		e.Board.Tiles[16][15] = TTile{Element: E_BOULDER, Color: 0x0E}
	}, ScriptedTick{DeltaX: 1})
	files["diff_transport.json"] = contractDiff(t, WorldEventTransport, func(e *Engine) {
		template := StatTemplateDefault
		template.StepX = 1
		e.AddStat(16, 15, E_TRANSPORTER, int16(ElementDefs[E_TRANSPORTER].Color), ElementDefs[E_TRANSPORTER].Cycle, template)
	}, ScriptedTick{DeltaX: 1})
	files["diff_shoot.json"] = contractDiff(t, WorldEventShoot, func(*Engine) {}, ScriptedTick{DeltaX: 1, Shift: true})
	files["diff_destroy.json"] = contractDiff(t, WorldEventDestroy, func(e *Engine) {
		e.Board.Tiles[16][15] = TTile{Element: E_BREAKABLE, Color: 0x0A}
	}, ScriptedTick{DeltaX: 1, Shift: true})
	files["diff_explode.json"] = contractDiff(t, WorldEventExplode, func(e *Engine) { addBomb(e, 30, 10) }, ScriptedTick{})

	scroll := ProtocolEvents([]Event{ScrollEvent{StatId: 3, PlayerStatId: 0, Title: "Sign", Lines: []string{"Hello.", "!yes;Say yes"}}})
	files["event_scroll.json"] = EventMessage{Type: MessageTypeEvent, Event: scroll[0], BoardID: 1, Tick: 2}
	sound := ProtocolEvents([]Event{SoundEvent{StatId: -1, Notes: "\x20\x01", Priority: 2}})
	files["event_sound.json"] = EventMessage{Type: MessageTypeEvent, Event: sound[0], BoardID: 1, Tick: 2}
	return files
}

func TestProtocolContract(t *testing.T) {
	regen := os.Getenv("ZZT_PROTOCOL_REGEN") == "1"
	files := protocolContractFiles(t)

	raw, err := os.ReadFile(filepath.Join(protocolContractDir, "contract.json"))
	if err == nil {
		var committed protocolContract
		if err := json.Unmarshal(raw, &committed); err != nil {
			t.Fatalf("contract.json: %v", err)
		}
		lost := contractLosses(committed, files["contract.json"].(protocolContract))
		if len(lost) > 0 && ProtocolVersion <= committed.ProtocolVersion {
			t.Fatalf("the protocol no longer provides %s; that breaks a client that reads it, so raise ProtocolVersion", strings.Join(lost, ", "))
		}
	} else if !regen {
		t.Fatal(err)
	}

	if regen {
		if err := os.MkdirAll(protocolContractDir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, value := range files {
		want, err := json.MarshalIndent(value, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, '\n')
		path := filepath.Join(protocolContractDir, name)
		if regen {
			if err := os.WriteFile(path, want, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Error(err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date: the protocol changed. Write it again with ZZT_PROTOCOL_REGEN=1 and tell the clients kept in other repositories", path)
		}
	}
}

func TestProtocolContractNoticesWhatAClientWouldLose(t *testing.T) {
	now := currentProtocolContract(t)
	old := currentProtocolContract(t)
	if lost := contractLosses(old, now); len(lost) != 0 {
		t.Fatalf("an unchanged contract lost %v", lost)
	}
	now.Fields["diff"] = now.Fields["diff"][1:]
	now.Elements["E_LION"]++
	now.Messages = append(now.Messages, "somethingNew")
	want := []string{"diff field " + old.Fields["diff"][0], "element E_LION"}
	if lost := contractLosses(old, now); !reflect.DeepEqual(lost, want) {
		t.Fatalf("lost %v, want %v", lost, want)
	}
}
