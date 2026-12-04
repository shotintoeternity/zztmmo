package zztgo

// M25.1 - in-session private messages.
//
// The transport is intentionally live-only: PlayerID names a connection in this
// process, so a PM can be delivered to somebody in the room roster without
// inventing offline identity or history. The tests assert the privacy at the
// socket boundary, where a client-side filter would be too late.

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

type privateMessagesLine struct {
	Type string
	Chat chatBlockChat
	PM   PrivateMessage
}

func privateMessagesReadChatOrPM(t *testing.T, ctx context.Context, conn *websocket.Conn) privateMessagesLine {
	t.Helper()
	for {
		var raw json.RawMessage
		if err := wsjson.Read(ctx, conn, &raw); err != nil {
			t.Fatalf("read chat/private: %v", err)
		}
		var envelope struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			continue
		}
		switch envelope.Type {
		case "chat":
			var chat chatBlockChat
			if err := json.Unmarshal(raw, &chat); err != nil {
				t.Fatalf("unmarshal chat: %v", err)
			}
			return privateMessagesLine{Type: "chat", Chat: chat}
		case MessageTypePrivateMessage:
			var pm PrivateMessage
			if err := json.Unmarshal(raw, &pm); err != nil {
				t.Fatalf("unmarshal privateMessage: %v", err)
			}
			return privateMessagesLine{Type: MessageTypePrivateMessage, PM: pm}
		}
	}
}

func privateMessagesReadPM(t *testing.T, ctx context.Context, conn *websocket.Conn) PrivateMessage {
	t.Helper()
	line := privateMessagesReadChatOrPM(t, ctx, conn)
	if line.Type != MessageTypePrivateMessage {
		t.Fatalf("got %s, want privateMessage: %+v", line.Type, line.Chat)
	}
	return line.PM
}

func privateMessagesReadPrivateResult(t *testing.T, ctx context.Context, conn *websocket.Conn) PrivateResultMessage {
	t.Helper()
	for {
		var raw json.RawMessage
		if err := wsjson.Read(ctx, conn, &raw); err != nil {
			t.Fatalf("read privateMessageResult: %v", err)
		}
		var result PrivateResultMessage
		if err := json.Unmarshal(raw, &result); err != nil {
			continue
		}
		if result.Type == MessageTypePrivateResult {
			return result
		}
	}
}

func privateMessagesPM(t *testing.T, ctx context.Context, conn *websocket.Conn, target PlayerID, text string) {
	t.Helper()
	if err := wsjson.Write(ctx, conn, PrivateMessage{Type: MessageTypePrivateMessage, PlayerID: target, Text: CP437String(text)}); err != nil {
		t.Fatalf("write privateMessage: %v", err)
	}
}

func TestPrivateMessageOnlyReachesSenderAndRecipient(t *testing.T) {
	db := NewMemChatDatabase()
	server := NewWebSocketServer(testEmptyWorld(t), 1)
	server.ChatDB = db
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(httpServer.URL, "http")

	ada, adaSnap := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Ada", Board: 1}, nil)
	defer ada.Close(websocket.StatusNormalClosure, "")
	bo, boSnap := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Bo", Board: 1}, nil)
	defer bo.Close(websocket.StatusNormalClosure, "")
	cy, _ := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Cy", Board: 1}, nil)
	defer cy.Close(websocket.StatusNormalClosure, "")

	privateMessagesPM(t, ctx, ada, boSnap.You.ID, "meet by the torch")
	incoming := privateMessagesReadPM(t, ctx, bo)
	if incoming.From != "Ada" || incoming.FromID != adaSnap.You.ID || incoming.ToID != boSnap.You.ID || incoming.Text != "meet by the torch" || incoming.Outgoing {
		t.Fatalf("incoming PM = %+v", incoming)
	}
	outgoing := privateMessagesReadPM(t, ctx, ada)
	if !outgoing.Outgoing || outgoing.To != "Bo" || outgoing.Text != incoming.Text {
		t.Fatalf("sender confirmation PM = %+v", outgoing)
	}

	chatBlockSay(t, ctx, bo, "fence")
	if got := privateMessagesReadChatOrPM(t, ctx, cy); got.Type != "chat" || got.Chat.Text != "fence" {
		t.Fatalf("PM leaked before the fence: %+v", got)
	}
	_ = chatBlockReadChat(t, ctx, ada)
	_ = chatBlockReadChat(t, ctx, bo)

	records, err := db.GetRecentMessages(10)
	if err != nil {
		t.Fatalf("read chat history: %v", err)
	}
	if len(records) != 1 || records[0].Text != "fence" {
		t.Fatalf("PM must not be persisted in global chat history, got %+v", records)
	}
}

func TestPrivateMessageHonorsRecipientBlock(t *testing.T) {
	server := NewWebSocketServer(testEmptyWorld(t), 1)
	server.ChatDB = NewMemChatDatabase()
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(httpServer.URL, "http")

	ada, adaSnap := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Ada", Board: 1}, nil)
	defer ada.Close(websocket.StatusNormalClosure, "")
	bo, boSnap := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Bo", Board: 1}, nil)
	defer bo.Close(websocket.StatusNormalClosure, "")
	cy, _ := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Cy", Board: 1}, nil)
	defer cy.Close(websocket.StatusNormalClosure, "")

	chatBlockBlock(t, ctx, bo, adaSnap.You.ID, true)
	_ = chatBlockReadBlockResult(t, ctx, bo)

	privateMessagesPM(t, ctx, ada, boSnap.You.ID, "you should not see this")
	result := privateMessagesReadPrivateResult(t, ctx, ada)
	if result.Delivered || result.PlayerID != boSnap.You.ID || !strings.Contains(result.Text, "not available") {
		t.Fatalf("blocked PM result = %+v", result)
	}

	chatBlockSay(t, ctx, cy, "fence")
	if got := privateMessagesReadChatOrPM(t, ctx, bo); got.Type != "chat" || got.Chat.Text != "fence" {
		t.Fatalf("blocked PM reached the recipient before the fence: %+v", got)
	}
	_ = chatBlockReadChat(t, ctx, ada)
	_ = chatBlockReadChat(t, ctx, cy)
}

func TestPrivateMessageSharesChatRateLimit(t *testing.T) {
	server := NewWebSocketServer(testEmptyWorld(t), 1)
	server.ChatDB = NewMemChatDatabase()
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(httpServer.URL, "http")

	ada, _ := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Ada", Board: 1}, nil)
	defer ada.Close(websocket.StatusNormalClosure, "")
	bo, boSnap := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Bo", Board: 1}, nil)
	defer bo.Close(websocket.StatusNormalClosure, "")
	cy, _ := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Cy", Board: 1}, nil)
	defer cy.Close(websocket.StatusNormalClosure, "")

	for i := 0; i < chatRateLimitMax; i++ {
		privateMessagesPM(t, ctx, ada, boSnap.You.ID, "ping")
		_ = privateMessagesReadPM(t, ctx, bo)
		_ = privateMessagesReadPM(t, ctx, ada)
	}
	privateMessagesPM(t, ctx, ada, boSnap.You.ID, "too much")
	result := privateMessagesReadPrivateResult(t, ctx, ada)
	if result.Delivered || !strings.Contains(result.Text, "quickly") {
		t.Fatalf("rate-limited PM result = %+v", result)
	}

	chatBlockSay(t, ctx, cy, "fence")
	if got := privateMessagesReadChatOrPM(t, ctx, bo); got.Type != "chat" || got.Chat.Text != "fence" {
		t.Fatalf("rate-limited PM reached the recipient before the fence: %+v", got)
	}
	_ = chatBlockReadChat(t, ctx, ada)
	_ = chatBlockReadChat(t, ctx, cy)
}

func TestMutedPlayerCannotSendPrivateMessages(t *testing.T) {
	_, wsURL, auth := operatorActionsServer(t, "", "")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	adaCookie := signedAuthCookie(t, auth, AuthenticatedAccount{ID: operatorActionsOperatorAccount, Email: "ada@example.test", Name: "Ada"})

	ada, _ := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Board: 1}, adaCookie)
	defer ada.Close(websocket.StatusNormalClosure, "")
	bo, boSnap := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Bo", Board: 1}, nil)
	defer bo.Close(websocket.StatusNormalClosure, "")
	cy, cySnap := dialJoinWithCookie(t, ctx, wsURL, JoinMessage{Type: MessageTypeJoin, Name: "Cy", Board: 1}, nil)
	defer cy.Close(websocket.StatusNormalClosure, "")

	operatorActionsModerate(t, ctx, ada, boSnap.You.ID, ModerationActionMute)
	_ = operatorActionsReadResult(t, ctx, ada)
	_ = operatorActionsReadNotice(t, ctx, bo)

	privateMessagesPM(t, ctx, bo, cySnap.You.ID, "muted whisper")
	notice := operatorActionsReadNotice(t, ctx, bo)
	if notice.Action != ModerationActionMute || !strings.Contains(strings.ToLower(notice.Text), "muted") {
		t.Fatalf("muted PM notice = %+v", notice)
	}

	chatBlockSay(t, ctx, ada, "fence")
	if got := privateMessagesReadChatOrPM(t, ctx, cy); got.Type != "chat" || got.Chat.Text != "fence" {
		t.Fatalf("muted PM reached the target before the fence: %+v", got)
	}
	_ = chatBlockReadChat(t, ctx, ada)
	_ = chatBlockReadChat(t, ctx, bo)
}
