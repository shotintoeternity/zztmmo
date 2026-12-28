package zztgo

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

// The stat list, stat identities and world events reach only a client whose
// join asked for them. A client that did not ask, which is every browser,
// receives frames with none of those fields, and stripping them for one
// client never changes the frame another client is sent.

// "world":[ is the event list; a snapshot's "world" (the world's name, a string) is not
// a semantic field.
var semanticFieldNames = []string{`"stats"`, `"statsGone"`, `"statsFull"`, `"world":[`, `"statIdentity"`, `"dark"`, `"protocol"`}

func semanticJoin(t *testing.T, ctx context.Context, url string, semantic bool) (*websocket.Conn, json.RawMessage) {
	t.Helper()
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	conn.SetReadLimit(ServerReadLimit)
	if err := wsjson.Write(ctx, conn, JoinMessage{Type: MessageTypeJoin, Name: "Ana", Board: 1, Semantic: semantic}); err != nil {
		t.Fatalf("join: %v", err)
	}
	for {
		var raw json.RawMessage
		if err := wsjson.Read(ctx, conn, &raw); err != nil {
			t.Fatalf("read the join snapshot: %v", err)
		}
		if strings.Contains(string(raw), `"type":"snapshot"`) {
			return conn, raw
		}
	}
}

func readDiff(t *testing.T, ctx context.Context, conn *websocket.Conn) json.RawMessage {
	t.Helper()
	for {
		var raw json.RawMessage
		if err := wsjson.Read(ctx, conn, &raw); err != nil {
			t.Fatalf("read a diff: %v", err)
		}
		if strings.Contains(string(raw), `"type":"diff"`) {
			return raw
		}
	}
}

func TestSemanticFieldsGoOnlyToAClientThatAsks(t *testing.T) {
	server := NewWebSocketServer(testSoakWorld(t), 1)
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(httpServer.URL, "http")

	plain, plainSnap := semanticJoin(t, ctx, url, false)
	defer plain.Close(websocket.StatusNormalClosure, "")
	asking, askingSnap := semanticJoin(t, ctx, url, true)
	defer asking.Close(websocket.StatusNormalClosure, "")

	for _, name := range semanticFieldNames {
		if strings.Contains(string(plainSnap), name) {
			t.Errorf("the snapshot of a client that did not ask carries %s", name)
		}
	}
	for _, name := range []string{`"stats"`, `"statIdentity"`, `"protocol"`} {
		if !strings.Contains(string(askingSnap), name) {
			t.Errorf("the snapshot of a client that asked has no %s", name)
		}
	}

	server.Tick(ctx)
	plainDiff := readDiff(t, ctx, plain)
	askingDiff := readDiff(t, ctx, asking)
	for _, name := range semanticFieldNames {
		if strings.Contains(string(plainDiff), name) {
			t.Errorf("the diff of a client that did not ask carries %s: %s", name, plainDiff)
		}
	}
	// The asking client joined second, after the first client's snapshot, so
	// its first diff resends the whole stat list.
	if !strings.Contains(string(askingDiff), `"statsFull":true`) {
		t.Errorf("the first diff of a client that asked does not carry the full stat list: %s", askingDiff)
	}
}

// Stripping copies: the frame handed to one client keeps its fields when the
// same frame is stripped for another.
func TestStrippingSemanticFieldsLeavesTheSharedFrameAlone(t *testing.T) {
	players := []PlayerSnapshot{{ID: 1, StatID: 0, StatIdentity: 7}, {ID: 2, StatID: 3, StatIdentity: 9}}
	diff := DiffMessage{
		Type:      MessageTypeDiff,
		Players:   players,
		Stats:     []StatView{{ID: 7, Element: E_PLAYER, X: 2, Y: 2}},
		StatsGone: []uint32{4},
		StatsFull: true,
		World:     []WorldEvent{{Type: WorldEventMove, ID: 7, Element: E_PLAYER, FromX: 1, FromY: 2, X: 2, Y: 2}},
	}
	before := diff
	beforePlayers := append([]PlayerSnapshot(nil), players...)

	stripped := withoutSemanticFields(diff).(DiffMessage)
	if stripped.Stats != nil || stripped.StatsGone != nil || stripped.StatsFull || stripped.World != nil {
		t.Fatalf("stripped diff still carries semantic fields: %+v", stripped)
	}
	for _, p := range stripped.Players {
		if p.StatIdentity != 0 {
			t.Fatalf("stripped diff still carries a stat identity: %+v", p)
		}
	}
	if !reflect.DeepEqual(diff, before) || !reflect.DeepEqual(players, beforePlayers) {
		t.Fatal("stripping changed the frame it was given")
	}

	change := BoardChangeMessage{Type: MessageTypeBoardChange, Snapshot: SnapshotMessage{
		Type: MessageTypeSnapshot, You: PlayerSnapshot{StatIdentity: 7}, Players: players,
		Stats: []StatView{{ID: 7}}, Dark: true,
	}}
	strippedChange := withoutSemanticFields(&change).(*BoardChangeMessage)
	if strippedChange.Snapshot.Stats != nil || strippedChange.Snapshot.Dark || strippedChange.Snapshot.You.StatIdentity != 0 || strippedChange.Snapshot.Players[0].StatIdentity != 0 {
		t.Fatalf("stripped board change still carries semantic fields: %+v", strippedChange.Snapshot)
	}
	if change.Snapshot.Stats == nil || !change.Snapshot.Dark || change.Snapshot.You.StatIdentity != 7 || players[0].StatIdentity != 7 {
		t.Fatal("stripping a board change changed the message it was given")
	}
}

// A client that asked is told the board is dark on a dark board and not told
// on a lit one; a client that did not ask is never told.
func TestSemanticSnapshotSaysWhetherTheBoardIsDark(t *testing.T) {
	for _, dark := range []bool{false, true} {
		world := testSoakWorld(t)
		setup := NewEngine()
		setup.Headless = true
		setup.World = cloneWorld(world)
		setup.BoardOpen(1)
		setup.Board.Info.IsDark = dark
		setup.BoardClose()

		server := NewWebSocketServer(setup.World, 1)
		httpServer := httptest.NewServer(server)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		url := "ws" + strings.TrimPrefix(httpServer.URL, "http")

		plain, plainSnap := semanticJoin(t, ctx, url, false)
		asking, askingSnap := semanticJoin(t, ctx, url, true)
		if strings.Contains(string(plainSnap), `"dark"`) {
			t.Errorf("dark=%v: the snapshot of a client that did not ask carries the board's darkness", dark)
		}
		if got := strings.Contains(string(askingSnap), `"dark":true`); got != dark {
			t.Errorf("dark=%v: the snapshot of a client that asked says dark=%v", dark, got)
		}
		plain.Close(websocket.StatusNormalClosure, "")
		asking.Close(websocket.StatusNormalClosure, "")
		cancel()
		httpServer.Close()
	}
}
