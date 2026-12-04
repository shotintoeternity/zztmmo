package zztgo

// M36.6 - one encoding policy at the protocol boundary.
//
// cp437.go names three kinds of text, and every string a protocol message
// carries must be one of them:
//
//   - world bytes (scrolls, programs, board and world titles) are CP437 and
//     travel as CP437String / CP437Lines, widened byte for rune;
//   - text a person typed (chat, names, prompts) arrives as UTF-8 and is
//     encoded to CP437 where it is admitted (encodeTypedCP437, M37.5; the `?`
//     prompt is still folded to ASCII), so it is one glyph per byte by the time
//     anything stores it, and it is sent back as CP437String like world bytes;
//   - protocol tokens (message types, enums, ids, base64, sanitized file
//     stems, hex colours) are ASCII by construction.
//
// A plain Go string is only safe for the last two. This file makes that a
// checked rule rather than a habit: TestProtocolStringFieldsAreClassified
// fails on any string field in protocol.go that is not on the allowlist below
// with the reason it is ASCII, so the next field that carries world bytes has
// to opt into CP437String or say why it need not.
//
// It walks protocol.go's syntax (go/ast) rather than reflecting from a list of
// root types: a list is one more thing to forget to extend, while a parse sees
// a new struct the moment it is written. The cost is that a message built as an
// anonymous struct elsewhere is invisible to it, which is why the chat frames
// that used to be anonymous are now ChatMessage, here.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
	"testing"
)

// Reasons a plain string is safe. Each allowlist entry cites one.
const (
	protocolEncodingToken    = "protocol token: a MessageType*/enum value the server writes or validates"
	protocolEncodingID       = "identifier the server mints or validates (account/member/run ids, resume tokens)"
	protocolEncodingBase64   = "base64 of world or board bytes"
	protocolEncodingSaveName = "SanitizeSaveName stem or hosted instance name (1-8 of [A-Z0-9_-])"
	protocolEncodingColor    = "SanitizePlayerColor: '#' plus six hex digits, or empty"
	protocolEncodingHandle   = "NormalizeProfileHandle: [a-z0-9_] only"
	protocolEncodingLiteral  = "server-authored ASCII message, at most interpolating other fields on this list"
	protocolEncodingElement  = "ElementDefs string, ASCII (TestProtocolEncodingElementDefsAreASCII)"
	protocolEncodingTyped    = "inbound typed text, UTF-8 as the client sent it; admitted to CP437 where it arrives and never echoed as-is"
)

// protocolEncodingStringFields is every plain string / []string field in protocol.go and
// why it may stay one. Key: "Struct.Field".
var protocolEncodingStringFields = map[string]string{
	"ChallengeResultMessage.ChallengeID": protocolEncodingID,
	"ChallengeResultMessage.RecordingID": protocolEncodingID,
	"ChallengeResultMessage.Reason":      protocolEncodingLiteral,
	"ChallengeErrorMessage.ChallengeID":  protocolEncodingID,
	"ChallengeErrorMessage.Reason":       protocolEncodingLiteral,

	"ModerateMessage.Action":                protocolEncodingToken,
	"ModerateResultMessage.Action":          protocolEncodingToken,
	"ModerationNoticeMessage.Action":        protocolEncodingToken,
	"ModerationNoticeMessage.Text":          protocolEncodingLiteral,
	"ReplayControlMessage.Op":               protocolEncodingToken,
	"ReplayErrorMessage.Text":               protocolEncodingLiteral,
	"WorkbenchOpMessage.Op":                 protocolEncodingToken,
	"WorkbenchOpMessage.Recording":          protocolEncodingID,
	"WorkbenchStatusMessage.Challenge":      protocolEncodingID,
	"WorkbenchStatusMessage.Goal":           protocolEncodingLiteral + " (ChallengeGoalLine)",
	"WorkbenchErrorMessage.Op":              protocolEncodingToken,
	"WorkbenchErrorMessage.Refusal":         protocolEncodingToken,
	"WorkbenchErrorMessage.Reason":          protocolEncodingLiteral,
	"ProfileResultMessage.Handle":           protocolEncodingHandle,
	"PrivateResultMessage.Text":             protocolEncodingLiteral,
	"AnnounceMessage.Text":                  protocolEncodingLiteral,
	"JoinMessage.Name":                      protocolEncodingTyped + " (admitPlayerName)",
	"JoinMessage.World":                     protocolEncodingSaveName,
	"JoinMessage.Color":                     protocolEncodingColor,
	"JoinMessage.ResumeToken":               protocolEncodingID,
	"EditorEnterMessage.World":              protocolEncodingSaveName,
	"EditorEnterMessage.ResumeToken":        protocolEncodingID,
	"EditorPresence.ID":                     protocolEncodingID,
	"EditorLeaseMessage.Op":                 protocolEncodingToken,
	"EditorLeaseMessage.Kind":               protocolEncodingToken,
	"EditorLeaseMessage.HolderID":           protocolEncodingID,
	"EditorLeaseMessage.Error":              protocolEncodingLiteral,
	"EditorTileInspect.Element":             protocolEncodingElement,
	"EditorTileInspect.Param1Name":          protocolEncodingElement,
	"EditorTileInspect.Param2Name":          protocolEncodingElement,
	"EditorTileInspect.ParamBulletTypeName": protocolEncodingElement,
	"EditorTileInspect.ParamDirName":        protocolEncodingElement,
	"EditorElementItem.Name":                protocolEncodingElement,
	"EditorElementItem.Shortcut":            protocolEncodingElement,
	"EditorElementItem.CategoryName":        protocolEncodingElement,
	"EditorElementMenu.Key":                 protocolEncodingToken,
	"EditorElementMenu.Title":               protocolEncodingLiteral + " (\"Item\", \"Creature\", \"Terrain\")",
	"EditorSnapshotMessage.MemberID":        protocolEncodingID,
	"EditorSnapshotMessage.ResumeToken":     protocolEncodingID,
	"EditorEditMessage.Op":                  protocolEncodingToken,
	"EditorDiffMessage.MemberID":            protocolEncodingID,
	"EditorPropertyMessage.Field":           protocolEncodingToken,
	"EditorStatMessage.Field":               protocolEncodingToken,
	"EditorProgramMessage.Prompt":           protocolEncodingElement,
	"EditorBoardMessage.Op":                 protocolEncodingToken,
	"EditorBoardMessage.Data":               protocolEncodingBase64,
	"EditorBoardDataMessage.Name":           protocolEncodingSaveName,
	"EditorBoardDataMessage.Data":           protocolEncodingBase64,
	"EditorWorldMessage.Op":                 protocolEncodingToken,
	"EditorWorldMessage.Name":               protocolEncodingSaveName,
	"EditorWorldMessage.Data":               protocolEncodingBase64,
	"EditorWorldMessage.AccountID":          protocolEncodingID,
	"EditorWorldDataMessage.Name":           protocolEncodingSaveName,
	"EditorWorldDataMessage.Data":           protocolEncodingBase64,
	"EditorSaveResultMessage.World":         protocolEncodingSaveName,
	"EditorSaveResultMessage.Error":         protocolEncodingLiteral,
	"EditorTestPlayMessage.World":           protocolEncodingSaveName,
	"EditorTestPlayMessage.Error":           protocolEncodingLiteral,
	"DebugCommandMessage.Text":              protocolEncodingTyped + " (admitDebugCommandText)",
	"HighScoreNameMessage.Name":             protocolEncodingTyped + " (admitHighScoreName)",
	"ChatSubmitMessage.Text":                protocolEncodingTyped + " (admitChatText)",
	"PrivateSubmitMessage.Text":             protocolEncodingTyped + " (admitChatText)",
	"SaveFilenameMessage.Name":              protocolEncodingSaveName,
	"SnapshotMessage.World":                 protocolEncodingSaveName,
	"SnapshotMessage.ResumeToken":           protocolEncodingID,
	"SnapshotMessage.Challenge":             protocolEncodingID,
	"SnapshotMessage.ChallengeRun":          protocolEncodingID,
	"SnapshotMessage.ReplayDivision":        protocolEncodingToken,
	"PlayerSnapshot.Color":                  protocolEncodingColor,
	"PlayerSnapshot.Handle":                 protocolEncodingHandle,
	"ProtocolEvent.Filename":                protocolEncodingLiteral + " (only ever \"GAME.HLP\")",
	"ProtocolEvent.Error":                   protocolEncodingLiteral,
}

// protocolEncodingProtocolStringFields parses protocol.go and returns every plain string
// field ("Struct.Field"), skipping each struct's Type, which
// TestProtocolEncodingMessageTypesAreASCII covers as one rule.
func protocolEncodingProtocolStringFields(t *testing.T) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "protocol.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		st, ok := spec.Type.(*ast.StructType)
		if !ok {
			return true
		}
		for _, field := range st.Fields.List {
			if !protocolEncodingIsPlainString(field.Type) {
				continue
			}
			for _, name := range field.Names {
				if name.Name == "Type" {
					continue
				}
				out = append(out, spec.Name.Name+"."+name.Name)
			}
			if len(field.Names) == 0 {
				t.Errorf("%s embeds a plain string; name the field so it can be classified", spec.Name.Name)
			}
		}
		return true
	})
	sort.Strings(out)
	return out
}

// protocolEncodingIsPlainString reports whether a field's type puts a Go string on the
// wire with no codec: string, or any slice, array, map or pointer of one.
func protocolEncodingIsPlainString(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name == "string"
	case *ast.ArrayType:
		return protocolEncodingIsPlainString(t.Elt)
	case *ast.StarExpr:
		return protocolEncodingIsPlainString(t.X)
	case *ast.MapType:
		return protocolEncodingIsPlainString(t.Key) || protocolEncodingIsPlainString(t.Value)
	case *ast.StructType:
		for _, f := range t.Fields.List {
			if protocolEncodingIsPlainString(f.Type) {
				return true
			}
		}
	}
	return false
}

func TestProtocolStringFieldsAreClassified(t *testing.T) {
	found := protocolEncodingProtocolStringFields(t)
	seen := make(map[string]bool, len(found))
	for _, key := range found {
		seen[key] = true
		if _, ok := protocolEncodingStringFields[key]; !ok {
			t.Errorf("%s is a plain string on the wire with no stated reason it is ASCII. "+
				"If it can carry world bytes make it CP437String/CP437Lines; if it is typed text, fold it where "+
				"it is admitted; otherwise add it to protocolEncodingStringFields with the reason (M36.6).", key)
		}
	}
	var stale []string
	for key := range protocolEncodingStringFields {
		if !seen[key] {
			stale = append(stale, key)
		}
	}
	sort.Strings(stale)
	for _, key := range stale {
		t.Errorf("protocolEncodingStringFields lists %s, which protocol.go no longer has as a plain string; remove it", key)
	}
}

// Every struct's Type field carries one of the MessageType* constants or a
// ProtocolEvent type literal; both are ASCII, which this checks once.
func TestProtocolEncodingMessageTypesAreASCII(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "protocol.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		checked++
		for i := 0; i < len(lit.Value); i++ {
			if lit.Value[i] >= 0x80 {
				t.Errorf("protocol.go string literal %s holds a non-ASCII byte", lit.Value)
				break
			}
		}
		return true
	})
	if checked == 0 {
		t.Fatal("no string literals found in protocol.go; the check is watching nothing")
	}
}

// The editor menus and inspector send ElementDefs' names as plain strings, so
// they must stay ASCII. Vanilla's are; this keeps them so.
func TestProtocolEncodingElementDefsAreASCII(t *testing.T) {
	ascii := func(s string) bool {
		for i := 0; i < len(s); i++ {
			if s[i] < 0x20 || s[i] >= 0x7F {
				return false
			}
		}
		return true
	}
	for el, def := range ElementDefs {
		for field, s := range map[string]string{
			"Name": def.Name, "CategoryName": def.CategoryName,
			"Param1Name": def.Param1Name, "Param2Name": def.Param2Name,
			"ParamBulletTypeName": def.ParamBulletTypeName, "ParamDirName": def.ParamDirName,
			"ParamTextName": def.ParamTextName, "ParamBoardName": def.ParamBoardName,
		} {
			if !ascii(s) {
				t.Errorf("ElementDefs[%d].%s = %q is not printable ASCII, but goes on the wire as a plain string", el, field, s)
			}
		}
		if c := def.EditorShortcut; c != 0 && (c < 0x20 || c >= 0x7F) {
			t.Errorf("ElementDefs[%d].EditorShortcut = %#x is not printable ASCII", el, c)
		}
	}
}

func TestProtocolEncodingPlayerNamesAreFoldedAtJoin(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"José", "Jos\x82"}, // M37.5: the CP437 é
		{"Ada", "Ada"},
		{"  Bo  ", "Bo"},
		{"Zoë “Z” Smith", "Zo\x89 \"Z\" Smith"},
		{"李明", protocolEncodingNameFallback},
		{"", ""},
		{"line\nbreak\x00", "linebreak"},
		{strings.Repeat("x", 100), strings.Repeat("x", playerNameMax)},
	}
	for _, c := range cases {
		if got := admitPlayerName(c.raw); got != c.want {
			t.Errorf("admitPlayerName(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
}

// protocolEncodingNameFallback is what a name with nothing printable becomes.
const protocolEncodingNameFallback = "Player"

func TestProtocolEncodingDebugCommandTextIsFolded(t *testing.T) {
	for raw, want := range map[string]string{
		"+café":    "+caf",
		"zap":      "zap",
		"gems\x01": "gems",
	} {
		if got := admitDebugCommandText(raw); got != want {
			t.Errorf("admitDebugCommandText(%q) = %q, want %q", raw, got, want)
		}
	}
}

// The seam itself: whichever way a player is named - a guest's join name or an
// account's display name - the roster every client is sent carries the folded
// form, so a high byte cannot reach the CP437 canvas through a name.
func TestProtocolEncodingRosterCarriesFoldedNames(t *testing.T) {
	rm := NewRoomManager(townWorld(t))
	guest := rm.JoinPlayer(1, 0, 0)
	member := rm.JoinPlayer(1, 0, 0)
	rm.SetPlayerName(guest, "José")
	rm.SetPlayerIdentity(member, "google:zoe", "Zoë")
	snap, ok := rm.Snapshot(guest)
	if !ok {
		t.Fatal("no snapshot")
	}
	names := map[PlayerID]string{}
	for _, p := range snap.Players {
		names[p.ID] = string(p.Name)
	}
	// M37.5: the accents are kept as their CP437 bytes (é 0x82, ë 0x89).
	if names[guest] != "Jos\x82" || names[member] != "Zo\x89" {
		t.Fatalf("roster names = %q, want guest %q and member %q", names, "Jos\x82", "Zo\x89")
	}
	if _, name, _ := rm.PlayerIdentity(member); name != "Zo\x89" {
		t.Fatalf("stored identity name = %q, want the admitted %q", name, "Zo\x89")
	}
}
