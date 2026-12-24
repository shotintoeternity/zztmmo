// RoomManager: one hosted world, and the players standing in it.
//
// This is the layer that turns single-player ZZT into something several people
// can occupy. The engine below knows about one player; a RoomManager keeps a
// Room per board, tracks who is on which, and advances only the boards that
// have somebody on them - an empty board is frozen, which is both faithful to
// ZZT (where only the current board ticks) and what makes a large world
// affordable to host.
//
// PlayerID exists because engine stat ids are not stable: removing a stat
// shifts the ones after it, so anything that has to remember a player across
// ticks holds a PlayerID rather than an index.
//
// This type does no locking of its own. The caller - the WorldInstance in
// websocket_server.go - holds the instance lock around every entry point here,
// which is what makes the tick a single-threaded region.

package zztgo

import (
	"log"
	"os"
	"sort"
	"strings"
)

// PlayerID is the RoomManager-level stable player identity. Engine stat ids can
// shift when stats are removed; PlayerID does not.
type PlayerID int64

type RoomManager struct {
	world        TWorld
	rooms        map[int16]*Room
	players      map[PlayerID]*roomPlayer
	nextPlayerID PlayerID
	// boardStarts is each board's designed start square, read the first time
	// the loaded world opens it (boardStart).
	boardStarts map[int16][2]int16
	// designWorld is the world as it was authored: the one this manager was
	// built with, or the last LoadWorld. A restore replaces world but not this,
	// because a save cannot say where the author put the player: every save
	// drops the player tiles (snapshotRoomBoard), as RemovePlayer does when a
	// board empties.
	designWorld TWorld
	// WorldIdentity is the server-resolved DOS stem for this instance. It is
	// deliberately separate from the world file's display name: first-party
	// policy, including friendly fire, is deployment-owned rather than authored.
	WorldIdentity string
	// TransitGates is the server-owned cross-world gate table. Empty
	// means vanilla/MMO intra-world passage behavior. Only first-party LOBBY and
	// ARENA instances populate it; authored worlds cannot opt in through ZZT data.
	TransitGates map[TransitGateKey]string
	FriendlyFire bool

	// HighScorePath, when non-empty, is the file the world's high-score list is
	// read from and written to. Empty keeps the list in memory only, which is
	// what tests want: NewRoomManager must not touch the filesystem.
	//
	// The list lives here rather than on Engine because there is one Engine per
	// BOARD and one high-score list per WORLD (Engine.HighScoresAdd documents
	// the same split from the other side).
	HighScorePath string
	highScores    THighScoreList

	// quits and pendingScores carry a confirmed quit out of StepDiffs. The
	// player is gone from their room by then, so they get no diff and the
	// server must deliver the outcome to them directly.
	quits                []QuitResult
	pendingScores        map[PlayerID]QuitResult
	pendingPlayerEvents  map[PlayerID][]Event
	pendingWorldTransits []WorldTransit

	// recorder, when non-nil, logs the external stimuli this manager applies -
	// joins, leaves, submits, and per-tick inputs - for deterministic replay.
	// Every hook is nil-guarded, so recording off changes nothing.
	// recSuppressLeave silences the leave hook during a quit,
	// whose removal is a consequence StepDiffs regenerates rather than an
	// external stimulus. Both are touched only under the same serialization that
	// guards the manager (inst.mu on the server; single goroutine in tests).
	recorder         *SessionRecorder
	recSuppressLeave bool
}

// SetRecorder attaches (or clears, with nil) a session recorder. It must be set
// before the first tick so the recording starts from a pristine world.
func (rm *RoomManager) SetRecorder(r *SessionRecorder) {
	rm.recorder = r
}

// QuitResult is one player's confirmed quit, drained by the server after a step.
type QuitResult struct {
	PlayerID PlayerID
	Score    int16
	// ListPos is the 1-based high-score position the score earned, or 0 when it
	// did not qualify (vanilla: a score of 0, or a full list of better scores).
	ListPos int16
}

type Room struct {
	BoardID int16
	Engine  *Engine
	players map[PlayerID]struct{}
	// startX/startY is the square the board was designed to start a player on
	// (RoomManager.boardStart). Every join aims here, so a second player arrives
	// at the board's start rather than beside wherever the first one has walked.
	startX, startY int16
}

type roomPlayer struct {
	id      PlayerID
	boardID int16
	statID  int16
	state   *PlayerState
	// kitPending says this player arrived on boardID since the last tick and
	// its starting kit has not been settled; kitsReceived is the boards whose
	// kit this player has had (board_kits.go). Read by key only.
	kitPending   bool
	kitsReceived map[int16]bool
	name         string
	accountID    string
	// color is the "#RRGGBB" background other browsers draw this player's ☻ on.
	// It rides the roster and nothing else: no element proc reads it,
	// no tile carries it, and SetPlayerColor deliberately records no op - see
	// there for why that is the correct asymmetry with SetPlayerName.
	color string
	// handle/hasProfile are the public profile summary. They are
	// presentation-only like color: the full profile stays in ChatDatabase and is
	// requested on demand by PlayerID, never stored in the simulation.
	handle     string
	hasProfile bool
	// scrollOpen freezes this player while they read a scroll. Vanilla's text
	// window blocks the whole game loop (TextWindowDrawOpen); here only the
	// reader stops, so the rest of the room plays on. Without it the player
	// keeps walking for the tick or two it takes their "stop" to reach us, and
	// a second scroll fires and overwrites the first before they can read it.
	// Cleared by SubmitScrollReply, which the client sends on dismiss.
	scrollOpen bool
	// openScrolls is every scroll this player has been shown and not yet
	// answered: the object that showed it and the hyperlinks it
	// offered. A scroll reply names a stat and a label, and both come from the
	// client, so without this a client could send any object to any label at any
	// time, or delete a Scroll element with a dismissal it was never owed. The
	// client queues scrolls and answers each exactly once, in order, so this is
	// a list rather than a slot; it is bounded by maxOpenScrolls in case one
	// never answers.
	openScrolls []openScroll
	// savePrompted is set when this player pressed S and was sent a savePrompt.
	// A saveFilename reply is accepted only while it is set, and
	// consumes it, so a client cannot write save after save without pressing S
	// for each. It is a flag, not a count: two presses before answering are one
	// prompt, as the client shows one entry field. A prompt the player cancels
	// (the client sends nothing) stays open until the next reply answers it.
	savePrompted bool
}

// openScroll is one scroll a player owes a reply to.
type openScroll struct {
	statID int16
	labels []string
	// freezes marks the scroll that set scrollOpen: one the player touched, or
	// a notice. A frozen player cannot touch another, so at most one is open.
	freezes bool
}

// maxOpenScrolls bounds a player's unanswered scrolls. An honest client
// answers every scroll it is shown; one that does not must not grow this
// forever. The oldest board-wide scroll is dropped first, and with it only that
// player's ability to answer it. The freezing scroll is never dropped: an
// object that talks to the board every tick would otherwise push it out, and
// its dismissal, refused, would leave the reader frozen.
const maxOpenScrolls = 16

// scrollHyperlinks is the set of labels a scroll offers: the "!label;text"
// lines, read exactly as the client's hyperlinkOf (web/src/modal.ts) and
// TextWindowSelect (TXTWIND.PAS) read them. A "!-FILE" line is a link to a help
// file the client opens itself; it is never sent back as a reply.
func scrollHyperlinks(lines []string) []string {
	var labels []string
	for _, line := range lines {
		if !strings.HasPrefix(line, "!") {
			continue
		}
		pointer := line[1:]
		if semi := strings.IndexByte(pointer, ';'); semi >= 0 {
			pointer = pointer[:semi]
		}
		if pointer == "" || strings.HasPrefix(pointer, "-") {
			continue
		}
		labels = append(labels, pointer)
	}
	return labels
}

// noteOpenScroll records that player has been shown a scroll from statID.
func (p *roomPlayer) noteOpenScroll(statID int16, labels []string, freezes bool) {
	if len(p.openScrolls) >= maxOpenScrolls {
		for i, open := range p.openScrolls {
			if !open.freezes {
				p.openScrolls = append(p.openScrolls[:i], p.openScrolls[i+1:]...)
				break
			}
		}
	}
	p.openScrolls = append(p.openScrolls, openScroll{statID: statID, labels: labels, freezes: freezes})
}

// labelsMatch compares two labels the way OopFindLabel does: byte by byte,
// with UpCase folding only ASCII letters. strings.EqualFold would read CP437
// high bytes as invalid UTF-8 and call any two of them equal.
func labelsMatch(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if UpCase(a[i]) != UpCase(b[i]) {
			return false
		}
	}
	return true
}

// takeOpenScroll consumes the open scroll a reply answers, reporting false if
// the reply answers nothing this player was shown: no open scroll from that
// stat, or a label that scroll did not offer. An empty label is a dismissal and
// answers any open scroll from the stat.
func (p *roomPlayer) takeOpenScroll(statID int16, label string) bool {
	for i, open := range p.openScrolls {
		if open.statID != statID {
			continue
		}
		if label != "" {
			offered := false
			for _, l := range open.labels {
				// OopSend matches labels case-insensitively, so a difference
				// in case reaches the same label and is not a forgery.
				if labelsMatch(l, label) {
					offered = true
					break
				}
			}
			if !offered {
				continue
			}
		}
		p.openScrolls = append(p.openScrolls[:i], p.openScrolls[i+1:]...)
		return true
	}
	return false
}

type roomTransfer struct {
	playerID PlayerID
	event    TransferEvent
}

type TransitGateKey struct {
	BoardID int16
	X       int16
	Y       int16
}

type WorldTransit struct {
	PlayerID         PlayerID
	DestinationWorld string
	SourceBoard      int16
	SourceX          int16
	SourceY          int16
}

func NewRoomManager(world TWorld) *RoomManager {
	return NewRoomManagerForWorld(world, world.Info.Name)
}

func NewRoomManagerForWorld(world TWorld, identity string) *RoomManager {
	safe, err := SanitizeSaveName(identity)
	if err != nil {
		safe = ""
	}
	rm := &RoomManager{
		world:         world,
		designWorld:   cloneWorld(world),
		rooms:         make(map[int16]*Room),
		players:       make(map[PlayerID]*roomPlayer),
		WorldIdentity: safe,
		// On by default, like NewEngine and NewWebSocketServer, so no
		// construction path starts a world in co-op by accident. Replay playback
		// and ReplaySession assign the recording header's value straight after:
		// a replay honours the policy its run was recorded under.
		FriendlyFire:        true,
		pendingScores:       make(map[PlayerID]QuitResult),
		pendingPlayerEvents: make(map[PlayerID][]Event),
	}
	// HighScoresLoad's failure path (game.go): an unset list is all -1, so any
	// positive score outranks it.
	for i := 0; i < HIGH_SCORE_COUNT; i++ {
		rm.highScores[i].Name = ""
		rm.highScores[i].Score = -1
	}
	return rm
}

// LoadHighScores reads HighScorePath, if set. A missing file leaves the empty
// list in place, exactly as Engine.HighScoresLoad does.
func (rm *RoomManager) LoadHighScores() {
	if rm.HighScorePath == "" {
		return
	}
	f, err := os.Open(rm.HighScorePath)
	if err != nil {
		return
	}
	defer f.Close()

	buf := make([]byte, SizeOfHighScoreList)
	if _, err := f.Read(buf); err != nil {
		return
	}
	LoadHighScoreList(buf, rm.highScores[:])
}

func (rm *RoomManager) saveHighScores() {
	if rm.HighScorePath == "" {
		return
	}
	buf := make([]byte, SizeOfHighScoreList)
	StoreHighScoreList(buf, rm.highScores[:])
	// Best effort: a server that cannot persist scores must still keep playing.
	// Temp + rename, so a failed write cannot truncate the existing list.
	_ = writeFileAtomic(rm.HighScorePath, buf, 0o644)
}

// HighScores returns a copy of the world's list.
func (rm *RoomManager) HighScores() THighScoreList {
	return rm.highScores
}

// HighScoreLines renders the list the way HighScoresInitTextWindow does, for a
// client text window. highlightPos, when 1-based and in range, names the entry
// the caller is about to write: the list is first shifted down from that slot
// and highlightScore written into it, then shown as vanilla's "-- You! --".
// That shift-then-write is what HighScoresAdd does before it draws (EDITOR.PAS
// HighScoresAdd, mirrored at game.go's HighScoreEntryEvent), so the marked row
// carries the score the player just earned and the rows below it are the ones
// their entry displaces - not the untouched list with one slot renamed.
// The shift is applied to a copy: the real list is written only when the name
// comes back, in RecordHighScore.
func (rm *RoomManager) HighScoreLines(highlightPos, highlightScore int16) []string {
	list := rm.highScores
	if highlightPos >= 1 && highlightPos <= HIGH_SCORE_COUNT {
		for i := int16(HIGH_SCORE_COUNT - 1); i >= highlightPos; i-- {
			list[i] = list[i-1]
		}
		list[highlightPos-1] = THighScoreEntry{Name: "-- You! --", Score: highlightScore}
	}

	lines := []string{"Score  Name", "-----  ----------------------------------"}
	for i := 0; i < HIGH_SCORE_COUNT; i++ {
		if Length(list[i].Name) == 0 {
			continue
		}
		lines = append(lines, StrWidth(list[i].Score, 5)+"  "+list[i].Name)
	}
	return lines
}

// rankScore is HighScoresAdd's search: the 1-based slot this score earns, or 0.
func (rm *RoomManager) rankScore(score int16) int16 {
	listPos := int16(1)
	for listPos <= HIGH_SCORE_COUNT && score < rm.highScores[listPos-1].Score {
		listPos++
	}
	if listPos <= HIGH_SCORE_COUNT && score > 0 {
		return listPos
	}
	return 0
}

// highScoreNameMax is PopupPromptString's field width: TextWindowWidth (50)
// minus 16 (GAME.PAS:1067), the most a player can type into the
// "Congratulations!" prompt, and POPUP_FIELD_WIDTH in the client.
const highScoreNameMax = 50 - 16

// admitHighScoreName holds every client to what the prompt itself allows:
// printable CP437 up to highScoreNameMax. A name is text a person typed, so it
// arrives as UTF-8 and is encoded the way chat is (encodeTypedCP437), never
// stored as raw UTF-8 bytes that HighScoreLines would then draw one glyph per
// byte. An accent with a CP437 form keeps it: "José" is stored as "Jos\x82",
// which is the byte vanilla's .HI file holds. It is the identity on anything
// our client can send.
func admitHighScoreName(raw string) string {
	name := encodeTypedCP437(raw)
	if len(name) > highScoreNameMax {
		name = name[:highScoreNameMax] // one byte per glyph: a byte cut is a character cut
	}
	return name
}

// RecordHighScore writes the name a quitting player typed into the slot their
// score earned, then persists the list. Returns false if that player has no
// pending entry - a client cannot claim a slot it was never offered.
func (rm *RoomManager) RecordHighScore(playerID PlayerID, name string) bool {
	return rm.recordAdmittedHighScore(playerID, admitHighScoreName(name))
}

// recordAdmittedHighScore is RecordHighScore for a name that was admitted
// already: a replay's recorded name. Admitting CP437 bytes a second
// time would read them as UTF-8, which they are not.
func (rm *RoomManager) recordAdmittedHighScore(playerID PlayerID, name string) bool {
	pending, ok := rm.pendingScores[playerID]
	if !ok || pending.ListPos < 1 || pending.ListPos > HIGH_SCORE_COUNT {
		return false
	}
	rm.recorder.record(recOp{Op: "submit", Kind: "highscore", Player: playerID, Name: CP437String(name)})
	delete(rm.pendingScores, playerID)

	// Rank again rather than trust pending.ListPos: that was the slot at quit
	// time, and another player's entry may have landed since. A score those
	// entries pushed off the list is not recorded.
	listPos := rm.rankScore(pending.Score)
	if listPos < 1 {
		return false
	}
	for i := int16(HIGH_SCORE_COUNT - 1); i >= listPos; i-- {
		rm.highScores[i] = rm.highScores[i-1]
	}
	rm.highScores[listPos-1] = THighScoreEntry{Name: name, Score: pending.Score}
	rm.saveHighScores()
	return true
}

// DiscardPendingScore forgets a high-score slot offered to a player who left
// before naming it. Without this a client that quits and closes its socket
// leaves an entry behind for the life of the process.
func (rm *RoomManager) DiscardPendingScore(playerID PlayerID) {
	delete(rm.pendingScores, playerID)
}

// SubmitQuitReply routes a quit-prompt answer to the engine that owns the
// player. The engine turns a confirmed quit into a QuitEvent on the next step.
func (rm *RoomManager) SubmitQuitReply(playerID PlayerID, quit bool) bool {
	player := rm.players[playerID]
	if player == nil {
		return false
	}
	rm.recorder.record(recOp{Op: "submit", Kind: "quit", Player: playerID, Quit: quit})
	room := rm.rooms[player.boardID]
	if room == nil {
		return false
	}
	room.Engine.SubmitQuitReply(player.statID, quit)
	return true
}

// DrainQuits returns the players who quit during the last step and clears the
// list. They have already left their rooms.
func (rm *RoomManager) DrainQuits() []QuitResult {
	quits := rm.quits
	rm.quits = nil
	return quits
}

// DrainPlayerEvents returns presentation events that must be delivered directly
// to one player rather than through their room diff.
func (rm *RoomManager) DrainPlayerEvents(playerID PlayerID) []Event {
	events := rm.pendingPlayerEvents[playerID]
	delete(rm.pendingPlayerEvents, playerID)
	return events
}

// quitPlayer ranks a departing player's score and removes them from their room.
func (rm *RoomManager) quitPlayer(playerID PlayerID) {
	state, ok := rm.PlayerState(playerID)
	if !ok {
		return
	}
	result := QuitResult{PlayerID: playerID, Score: state.Score}
	result.ListPos = rm.rankScore(state.Score)
	if result.ListPos > 0 {
		rm.pendingScores[playerID] = result
	}
	rm.quits = append(rm.quits, result)
	// A quit's removal is a consequence of the recorded SubmitQuitReply, not a
	// fresh external stimulus: playback's StepDiffs produces the same QuitEvent
	// and removes the player itself. Suppress the leave hook so it is not logged
	// (and double-applied on replay).
	rm.recSuppressLeave = true
	rm.LeavePlayer(playerID)
	rm.recSuppressLeave = false
}

// JoinPlayer mints a RoomManager-scoped PlayerID and joins it. Direct callers
// (mostly tests) get sequential ids from this manager's own counter. The server
// mints process-unique ids and joins through JoinPlayerWithID instead, so ids do
// not collide across instances.
func (rm *RoomManager) JoinPlayer(boardID, spawnX, spawnY int16) PlayerID {
	rm.nextPlayerID++
	return rm.JoinPlayerWithID(rm.nextPlayerID, boardID, spawnX, spawnY)
}

// JoinRefusal says why a join placed nobody.
type JoinRefusal int

const (
	JoinAdmitted JoinRefusal = iota
	// JoinBoardFull: the board has no free stat slot for another player.
	JoinBoardFull
	// JoinStartCrowded: the board's start and the four squares beside it are
	// all taken.
	JoinStartCrowded
)

// JoinPlayerWithID joins a player under a caller-supplied PlayerID. The server
// uses it to assign server-scoped ids. It advances the manager's own counter
// past the supplied id so a later plain JoinPlayer on the same manager cannot
// reissue it.
//
// It returns 0, and joins nobody, when the board refuses them
// (JoinPlayerChecked says why). PlayerIDs start at 1, so 0 is never a real
// player.
func (rm *RoomManager) JoinPlayerWithID(playerID PlayerID, boardID, spawnX, spawnY int16) PlayerID {
	id, _ := rm.JoinPlayerChecked(playerID, boardID, spawnX, spawnY)
	return id
}

// JoinPlayerChecked is JoinPlayerWithID that also says why a refused join was
// refused, so the server can tell the player. The refused join is still
// recorded: it thawed the board, and playback must thaw and refuse it the
// same way.
func (rm *RoomManager) JoinPlayerChecked(playerID PlayerID, boardID, spawnX, spawnY int16) (PlayerID, JoinRefusal) {
	if playerID > rm.nextPlayerID {
		rm.nextPlayerID = playerID
	}
	room := rm.ensureRoom(boardID)
	statID, refusal := rm.spawnPlayerInRoom(room, spawnX, spawnY)
	if refusal != JoinAdmitted {
		rm.recorder.record(recOp{Op: "join", Player: playerID, Board: boardID, X: spawnX, Y: spawnY})
		rm.freezeRoomIfEmpty(room.BoardID)
		return 0, refusal
	}
	room.Engine.ResetPlayerState(statID)
	drawPlayerArrivalSurroundings(room.Engine, statID)
	player := &roomPlayer{
		id:         playerID,
		boardID:    room.BoardID,
		statID:     statID,
		state:      room.Engine.PlayerFor(statID),
		kitPending: true,
	}
	rm.players[playerID] = player
	room.players[playerID] = struct{}{}
	rm.recorder.record(recOp{Op: "join", Player: playerID, Board: boardID, X: spawnX, Y: spawnY})
	return playerID, JoinAdmitted
}

func (rm *RoomManager) SetPlayerName(playerID PlayerID, name string) {
	rm.setAdmittedPlayerName(playerID, admitPlayerName(name))
}

// setAdmittedPlayerName is SetPlayerName for a name that is CP437 already:
// one read off another world's player (a transit) or out of a recording.
// Admission is not repeated on CP437 bytes, which are not UTF-8.
func (rm *RoomManager) setAdmittedPlayerName(playerID PlayerID, name string) {
	player := rm.players[playerID]
	if player != nil {
		player.name = name
	}
	rm.recorder.record(recOp{Op: "name", Player: playerID, Name: CP437String(name)})
}

// SetPlayerColor stores the presentation color a player joined with. The
// caller must have validated it (SanitizePlayerColor); an empty string is a
// legitimate value meaning "vanilla white-on-blue".
//
// Nothing is recorded here, deliberately. A name IS recorded (SetPlayerName)
// because it reaches the simulation as the high-score entry's name. A color
// reaches only the browsers' canvases, so recording it would make two
// sessions the simulation cannot tell apart produce different recordings.
// player_color_test.go proves a session with colors set replays byte-identically
// to one without.
func (rm *RoomManager) SetPlayerColor(playerID PlayerID, color string) {
	player := rm.players[playerID]
	if player != nil {
		player.color = color
	}
}

func (rm *RoomManager) SetPlayerProfileSummary(playerID PlayerID, handle string, hasProfile bool) {
	player := rm.players[playerID]
	if player != nil {
		player.handle = handle
		player.hasProfile = hasProfile
	}
}

func (rm *RoomManager) SetPlayerIdentity(playerID PlayerID, accountID, name string) {
	rm.setAdmittedPlayerIdentity(playerID, accountID, admitPlayerName(name))
}

// setAdmittedPlayerIdentity is SetPlayerIdentity for a name that is CP437
// already (see setAdmittedPlayerName).
func (rm *RoomManager) setAdmittedPlayerIdentity(playerID PlayerID, accountID, name string) {
	player := rm.players[playerID]
	if player != nil {
		player.accountID = accountID
		player.name = name
	}
	rm.recorder.record(recOp{Op: "name", Player: playerID, Name: CP437String(name)})
}

func (rm *RoomManager) PlayerIdentity(playerID PlayerID) (accountID, name string, ok bool) {
	player := rm.players[playerID]
	if player == nil {
		return "", "", false
	}
	return player.accountID, player.name, true
}

// roomHasPlayerCapacity reports whether spawnPlayerInRoom can place one more
// player: the first arrival in an empty room claims the board's own player stat
// and adds nothing, and anyone else needs a free stat slot.
func roomHasPlayerCapacity(room *Room) bool {
	if len(room.players) == 0 {
		if _, ok := claimablePlayerStat(room); ok {
			return true
		}
	}
	return room.Engine.Board.StatCount < MAX_STAT
}

// startCrowdedScroll is what a joiner is shown when the board's start and the
// four squares beside it are all taken. It answers to no object.
func startCrowdedScroll() ScrollEvent {
	return ScrollEvent{
		Title:        "Start crowded",
		Lines:        []string{"", "  Players are standing on and", "  around this board's start.", "  Try again in a moment."},
		StatId:       -1,
		PlayerStatId: -1,
	}
}

// boardFullScroll is what a player is shown when a board refuses them. It
// answers to no object, so the client's dismissal of it reaches nothing.
func boardFullScroll() ScrollEvent {
	return ScrollEvent{
		Title:        "Board full",
		Lines:        []string{"", "  That board is full.", "  Try again when someone leaves."},
		StatId:       -1,
		PlayerStatId: -1,
	}
}

// spawnPlayerInRoom places a player on room's board and returns their stat,
// or a refusal, touching nothing, when the board has no room for them.
func (rm *RoomManager) spawnPlayerInRoom(room *Room, spawnX, spawnY int16) (int16, JoinRefusal) {
	if !roomHasPlayerCapacity(room) {
		return -1, JoinBoardFull
	}
	spawnX, spawnY, ok := roomSpawn(room, spawnX, spawnY)
	if !ok {
		return -1, JoinStartCrowded
	}
	if len(room.players) == 0 {
		if statID, ok := claimablePlayerStat(room); ok {
			movePlayerStat(room.Engine, statID, spawnX, spawnY)
			drawPlayerArrivalSurroundings(room.Engine, statID)
			return statID, JoinAdmitted
		}
	}

	originalSpawnX := room.Engine.Board.Info.StartPlayerX
	originalSpawnY := room.Engine.Board.Info.StartPlayerY
	room.Engine.Board.Info.StartPlayerX = byte(spawnX)
	room.Engine.Board.Info.StartPlayerY = byte(spawnY)
	statID := room.Engine.SpawnPlayer()
	room.Engine.Board.Info.StartPlayerX = originalSpawnX
	room.Engine.Board.Info.StartPlayerY = originalSpawnY
	if statID < 0 {
		return -1, JoinBoardFull
	}
	drawPlayerArrivalSurroundings(room.Engine, statID)
	return statID, JoinAdmitted
}

func drawPlayerArrivalSurroundings(engine *Engine, statID int16) {
	if !engine.Board.Info.IsDark || statID < 0 || statID > engine.Board.StatCount || engine.PlayerFor(statID).TorchTicks <= 0 {
		return
	}
	stat := engine.Board.Stats[statID]
	if engine.Board.Tiles[stat.X][stat.Y].Element == E_PLAYER {
		engine.DrawPlayerSurroundings(int16(stat.X), int16(stat.Y), 0)
	}
}

func claimablePlayerStat(room *Room) (int16, bool) {
	if room.Engine.Board.StatCount < 0 {
		return 0, false
	}
	stat := room.Engine.Board.Stats[0]
	if room.Engine.Board.Tiles[stat.X][stat.Y].Element == E_PLAYER {
		return 0, true
	}
	for statID := int16(1); statID <= room.Engine.Board.StatCount; statID++ {
		stat = room.Engine.Board.Stats[statID]
		if room.Engine.Board.Tiles[stat.X][stat.Y].Element == E_PLAYER {
			return statID, true
		}
	}
	return 0, false
}

func movePlayerStat(engine *Engine, statID, x, y int16) {
	stat := &engine.Board.Stats[statID]
	if int16(stat.X) != x || int16(stat.Y) != y {
		engine.MoveStat(statID, x, y)
	}
	engine.Board.Tiles[x][y].Element = E_PLAYER
	engine.Board.Tiles[x][y].Color = ElementDefs[E_PLAYER].Color
	engine.BoardDrawTile(x, y)
	// This is the server's BoardEnter: the square a player arrives on is where
	// they re-enter after a ReenterWhenZapped hit or a death respawn.
	engine.SetReenterPoint(statID, x, y)
}

// roomSpawn picks the square a player arrives on. A transfer names one (the
// passage's far end, the mirrored edge square) and gets it if a player can stand
// there, else the nearest free square they can walk off (FindPlacement). A join
// names none and aims at the board's designed start (Room.startX/Y): the first
// arrival in an empty room takes the board's own player tile; anyone after that
// gets the start if nobody and nothing stands on it, else the first free square
// one step north, east, south or west of it. With all five taken the join is
// refused (ok false) rather than placed further out.
// The search starts from the designed start, never from another player, so
// where the room's players have wandered does not decide where the next one
// appears.
func roomSpawn(room *Room, spawnX, spawnY int16) (int16, int16, bool) {
	requested := spawnX != 0 && spawnY != 0
	if !requested {
		if len(room.players) == 0 {
			if statID, ok := claimablePlayerStat(room); ok {
				stat := room.Engine.Board.Stats[statID]
				return int16(stat.X), int16(stat.Y), true
			}
		}
		x, y := room.startX, room.startY
		if isSpawnUnoccupied(room, x, y) {
			return x, y, true
		}
		if startHeld(room, x, y) {
			for dir := 0; dir < 4; dir++ {
				nx, ny := x+placementSearchDX[dir], y+placementSearchDY[dir]
				if isSpawnUnoccupied(room, nx, ny) {
					return nx, ny, true
				}
			}
			return x, y, false
		}
		// The start is terrain nobody stands on: a broken start (a stored start
		// square pointing into a wall, on a board with no player tile), not a
		// crowded one. Refusing would lock the board for good, so the search
		// goes on outward instead.
		spawnX, spawnY = x, y
	} else if isSpawnOpen(room, spawnX, spawnY) || isRequestedSpawnUnoccupied(room, spawnX, spawnY) {
		return spawnX, spawnY, true
	}
	if x, y, ok := room.Engine.FindPlacement(spawnX, spawnY, -1); ok {
		return x, y, true
	}
	return spawnX, spawnY, true
}

func absInt16(v int16) int16 {
	if v < 0 {
		return -v
	}
	return v
}

// isSpawnOpen and isSpawnUnoccupied are the room-scoped spelling of the shared
// placement policy in placement.go, which re-enter and respawn use too.
func isSpawnOpen(room *Room, x, y int16) bool {
	return room.Engine.PlacementOpen(x, y, -1)
}

func isSpawnUnoccupied(room *Room, x, y int16) bool {
	return room.Engine.PlacementUnoccupied(x, y, -1)
}

// startHeld reports whether a join's start square, which a player cannot be
// placed on, is taken by somebody or something (a stat: a player, an object)
// rather than being terrain.
func startHeld(room *Room, x, y int16) bool {
	if x < 1 || x > BOARD_WIDTH || y < 1 || y > BOARD_HEIGHT {
		return false
	}
	_, held := room.Engine.StatAt(x, y, -1)
	return held
}

// isRequestedSpawnUnoccupied is the looser test a *named* arrival square gets:
// a passage's far end holds E_PASSAGE, not E_EMPTY, so a transfer that insisted
// on an empty square could never land on the passage it was aimed at.
//
// Loose is not the same as no test: a board edge whose mirrored square is
// wall must not write E_PLAYER into that wall and box the player in.
// PlayerCanStandOn is the line: walkable, or the passage. Anything else
// falls through to FindPlacement, which puts the arrival on the nearest
// square they can actually walk off.
func isRequestedSpawnUnoccupied(room *Room, x, y int16) bool {
	if x < 1 || x > BOARD_WIDTH || y < 1 || y > BOARD_HEIGHT {
		return false
	}
	if !PlayerCanStandOn(room.Engine.Board.Tiles[x][y].Element) {
		return false
	}
	return room.Engine.Board.Tiles[x][y].Element != E_PLAYER
}

func (rm *RoomManager) LeavePlayer(playerID PlayerID) bool {
	player := rm.players[playerID]
	if player == nil {
		return false
	}
	if !rm.recSuppressLeave {
		rm.recorder.record(recOp{Op: "leave", Player: playerID})
	}
	room := rm.rooms[player.boardID]
	if room == nil {
		delete(rm.players, playerID)
		return true
	}

	removedStatID := player.statID
	room.Engine.RemovePlayer(removedStatID)
	delete(room.players, playerID)
	delete(rm.players, playerID)
	delete(rm.pendingPlayerEvents, playerID)
	rm.reindexRoomPlayers(room.BoardID, removedStatID)
	rm.freezeRoomIfEmpty(room.BoardID)
	return true
}

func (rm *RoomManager) Step(inputs map[PlayerID]PlayerInput) {
	rm.StepDiffs(inputs)
}

func (rm *RoomManager) StepDiffs(inputs map[PlayerID]PlayerInput) map[PlayerID]DiffMessage {
	diffs, _ := rm.StepDiffsWithBoards(inputs)
	return diffs
}

// StepDiffsWithBoards is StepDiffs plus the same tick's frame addressed to a
// BOARD rather than to a player - what a read-only watcher of that room
// is sent.
//
// The two share one step and one dirty-cell drain, deliberately: a watcher that
// re-rendered the room from a second pass could disagree with the players in it,
// and a watcher that drained its own cells would take them from the players. So
// the board frame is the player frame minus the two things only a participant
// has - the HUD, which is one player's inventory, and the events, which are
// addressed to somebody who can answer them.
func (rm *RoomManager) StepDiffsWithBoards(inputs map[PlayerID]PlayerInput) (map[PlayerID]DiffMessage, map[int16]DiffMessage) {
	// Record this tick before stepping: the buffered ops are exactly the
	// external stimuli that arrived since the last step, and inputs is what the
	// step consumes. Quit/transfer removals happen below and are deliberately
	// not recorded - playback regenerates them.
	rm.recorder.flush(inputs)
	rm.settleArrivalKits()

	engineInputs := make(map[int16]map[int16]PlayerInput)
	for playerID, input := range inputs {
		player := rm.players[playerID]
		if player == nil {
			continue
		}
		// A player reading a scroll is frozen. Omitting the entry is how that is
		// said to the engine: GameStepWithInputs zeroes the movement input for
		// any player stat it finds no input for.
		if player.scrollOpen {
			continue
		}
		if _, ok := engineInputs[player.boardID]; !ok {
			engineInputs[player.boardID] = make(map[int16]PlayerInput)
		}
		engineInputs[player.boardID][player.statID] = input
	}

	transfers := make([]roomTransfer, 0)
	quitters := make([]PlayerID, 0)
	roomEvents := make(map[int16][]Event)
	for _, boardID := range rm.roomIDs() {
		room := rm.rooms[boardID]
		if room == nil || len(room.players) == 0 {
			continue
		}
		// Each room has an isolated engine and therefore a copied TWorld.
		// World-scope state (flags) is not board state: refresh before this room
		// runs so a #set in an earlier room is visible to every later player this
		// tick. Adding another world-scope field is one line in copyWorldScope.
		rm.refreshRoomWorldScope(room)
		inputsForRoom := engineInputs[boardID]
		if inputsForRoom == nil {
			inputsForRoom = map[int16]PlayerInput{}
		}
		if !rm.stepRoom(room, inputsForRoom) {
			continue
		}

		// Transfers and quits both name a stat id, and both reindex stat ids
		// when they are applied. Resolve them to stable PlayerIDs here, while
		// the ids still mean what the engine meant by them, and act below.
		for _, event := range room.Engine.DrainEvents() {
			switch ev := event.(type) {
			case TransferEvent:
				if playerID, found := rm.playerIDForStat(boardID, ev.StatId); found {
					if destination, ok := rm.worldTransitDestination(boardID, ev); ok {
						rm.pendingWorldTransits = append(rm.pendingWorldTransits, WorldTransit{
							PlayerID:         playerID,
							DestinationWorld: destination,
							SourceBoard:      boardID,
							SourceX:          ev.SourceX,
							SourceY:          ev.SourceY,
						})
						continue
					}
					if ev.SoundNotes != "" {
						sound := SoundEvent{Notes: ev.SoundNotes, Priority: ev.SoundPriority, StatId: ev.StatId}
						rm.pendingPlayerEvents[playerID] = append(rm.pendingPlayerEvents[playerID], sound)
					}
					// The traveler's own TransferEvent, traveler-only like the sound
					// above. It rides in the BoardChangeMessage.Events the arriving
					// snapshot carries (DrainPlayerEvents is read into that message).
					rm.pendingPlayerEvents[playerID] = append(rm.pendingPlayerEvents[playerID], ev)
					transfers = append(transfers, roomTransfer{playerID: playerID, event: ev})
				}
			case SoundEvent:
				if ev.StatId >= 0 {
					if playerID, found := rm.playerIDForStat(boardID, ev.StatId); found {
						rm.pendingPlayerEvents[playerID] = append(rm.pendingPlayerEvents[playerID], ev)
					}
				} else {
					roomEvents[boardID] = append(roomEvents[boardID], event)
				}
			case WalkClickEvent:
				// Always attributed to the mover, same as a player's own pickup/shot
				// sound (deviation per-player-sound) - never room-wide.
				if playerID, found := rm.playerIDForStat(boardID, ev.StatId); found {
					rm.pendingPlayerEvents[playerID] = append(rm.pendingPlayerEvents[playerID], ev)
				}
			case QuitEvent:
				if playerID, found := rm.playerIDForStat(boardID, ev.StatId); found {
					quitters = append(quitters, playerID)
				}
			case SavePromptEvent:
				// Records the prompt AND forwards the event: the wire savePrompt
				// is what opens the client's entry field (see DeathEvent above).
				if playerID, found := rm.playerIDForStat(boardID, ev.StatId); found {
					rm.players[playerID].savePrompted = true
				}
				roomEvents[boardID] = append(roomEvents[boardID], event)
			case ScrollEvent:
				// PlayerStatId < 0 is an object talking to the whole board, not a
				// touch: nobody is reading it, so nobody freezes.
				if ev.PlayerStatId >= 0 {
					if playerID, found := rm.playerIDForStat(boardID, ev.PlayerStatId); found {
						rm.players[playerID].scrollOpen = true
						rm.players[playerID].noteOpenScroll(ev.StatId, scrollHyperlinks(ev.Lines), true)
					}
				}
				roomEvents[boardID] = append(roomEvents[boardID], event)
			default:
				roomEvents[boardID] = append(roomEvents[boardID], event)
			}
		}
		rm.publishRoomWorldScope(room)
	}

	for _, transfer := range transfers {
		rm.transferPlayer(transfer.playerID, transfer.event)
	}

	// Quitters leave before the diffs are built, so they receive none and the
	// remaining players' stat ids are already reindexed.
	for _, playerID := range quitters {
		rm.quitPlayer(playerID)
	}

	rm.syncPlayerStatIDs()

	diffs := make(map[PlayerID]DiffMessage)
	boardDiffs := make(map[int16]DiffMessage)
	for _, boardID := range rm.roomIDs() {
		room := rm.rooms[boardID]
		if room == nil || len(room.players) == 0 {
			continue
		}
		cells := room.Engine.DrainScreenDirty()
		events := ProtocolEvents(roomEvents[boardID])
		players := rm.playerSnapshotsForRoom(room)
		stats, statsGone, statsFull := room.Engine.statViewDelta()
		world := room.Engine.DrainWorldEvents()
		// One hash for the room, not one per recipient. Every frame built below
		// carries the same value - it is the room's state, and the room stepped
		// once - and the watcher's frame added here is the third audience for it.
		hash := StateHash(room.Engine)
		boardDiffs[room.BoardID] = DiffMessage{
			Type:      MessageTypeDiff,
			BoardID:   room.BoardID,
			Tick:      room.Engine.CurrentTick,
			Hash:      hash,
			Cells:     cells,
			Players:   players,
			Stats:     stats,
			StatsGone: statsGone,
			StatsFull: statsFull,
			World:     world,
		}
		for _, playerID := range rm.playerIDs() {
			player := rm.players[playerID]
			if player.boardID != room.BoardID {
				continue
			}
			// A scroll with no reader is an object talking to the whole board:
			// every client on it shows the window and answers it (isMyScroll),
			// so every player who receives it is owed a reply.
			// Recorded here, at delivery, so a player who arrived this step and
			// sees it can answer it too.
			for _, event := range roomEvents[boardID] {
				if ev, ok := event.(ScrollEvent); ok && ev.PlayerStatId < 0 {
					player.noteOpenScroll(ev.StatId, scrollHyperlinks(ev.Lines), false)
				}
			}
			hud := hudSnapshot(room.Engine, player.statID)
			diffs[playerID] = DiffMessage{
				Type:      MessageTypeDiff,
				BoardID:   room.BoardID,
				Tick:      room.Engine.CurrentTick,
				Hash:      hash,
				Cells:     cells,
				Players:   players,
				HUD:       &hud,
				Events:    events,
				Stats:     stats,
				StatsGone: statsGone,
				StatsFull: statsFull,
				World:     world,
			}
		}
	}
	return diffs, boardDiffs
}

func (rm *RoomManager) worldTransitDestination(boardID int16, transfer TransferEvent) (string, bool) {
	if len(rm.TransitGates) == 0 {
		return "", false
	}
	destination := rm.TransitGates[TransitGateKey{BoardID: boardID, X: transfer.SourceX, Y: transfer.SourceY}]
	if destination == "" {
		return "", false
	}
	return destination, true
}

func (rm *RoomManager) DrainWorldTransits() []WorldTransit {
	transits := rm.pendingWorldTransits
	rm.pendingWorldTransits = nil
	return transits
}

// stepRoom contains a simulation panic to the room that caused it.  Engines
// are deliberately isolated per board, so retaining a partially-mutated one
// after a panic is unsafe; drop it and its players instead of allowing a bad
// uploaded/generated world to stop unrelated rooms or the server process.
func (rm *RoomManager) stepRoom(room *Room, inputs map[int16]PlayerInput) (ok bool) {
	ok = true
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("zztgo: isolating board %d after simulation panic: %v", room.BoardID, recovered)
			rm.dropPanickedRoom(room)
			ok = false
		}
	}()
	room.Engine.GameStepWithInputs(inputs)
	return ok
}

func (rm *RoomManager) dropPanickedRoom(room *Room) {
	for playerID := range room.players {
		delete(rm.players, playerID)
		delete(rm.pendingPlayerEvents, playerID)
		delete(rm.pendingScores, playerID)
	}
	delete(rm.rooms, room.BoardID)
}

func (rm *RoomManager) PlayerState(playerID PlayerID) (*PlayerState, bool) {
	player := rm.players[playerID]
	if player == nil {
		return nil, false
	}
	return player.state, true
}

// ApplyPlayerState overwrites a player's state wholesale. The server calls it on
// the authenticated fresh-join path to hand a returning account the inventory
// from its sidecar - a stimulus the room cannot derive, so it is recorded like a
// join. Only a state that was actually applied is logged: a refused
// call changes nothing here, and replaying it would change nothing there.
func (rm *RoomManager) ApplyPlayerState(playerID PlayerID, state PlayerState) bool {
	player := rm.players[playerID]
	if player == nil || player.state == nil {
		return false
	}
	*player.state = state
	applied := state
	rm.recorder.record(recOp{Op: "state", Player: playerID, State: &applied})
	return true
}

func (rm *RoomManager) PlayerLocation(playerID PlayerID) (boardID, statID int16, ok bool) {
	player := rm.players[playerID]
	if player == nil {
		return 0, 0, false
	}
	return player.boardID, player.statID, true
}

func (rm *RoomManager) Room(boardID int16) (*Room, bool) {
	room := rm.rooms[boardID]
	return room, room != nil
}

func (rm *RoomManager) ActiveRoomCount() int {
	return len(rm.rooms)
}

// RoomStateHashes returns the per-room StateHash keyed by board id, in a stable
// order. It is the determinism checkpoint used to prove a replay reproduces a
// recorded session tick-for-tick.
func (rm *RoomManager) RoomStateHashes() map[int16]uint64 {
	hashes := make(map[int16]uint64, len(rm.rooms))
	for _, boardID := range rm.roomIDs() {
		room := rm.rooms[boardID]
		if room == nil {
			continue
		}
		hashes[boardID] = StateHash(room.Engine)
	}
	return hashes
}

func (rm *RoomManager) FrozenWorld() TWorld {
	return rm.world
}

// WorldName is the title the sidebar and high-score windows show. Vanilla falls
// back to "Untitled" (GAME.PAS:1462-1465).
func (rm *RoomManager) WorldName() string {
	if Length(rm.world.Info.Name) == 0 {
		return "Untitled"
	}
	return rm.world.Info.Name
}

func (rm *RoomManager) Snapshot(playerID PlayerID) (SnapshotMessage, bool) {
	player := rm.players[playerID]
	if player == nil {
		return SnapshotMessage{}, false
	}
	room := rm.rooms[player.boardID]
	if room == nil {
		return SnapshotMessage{}, false
	}

	players := make([]PlayerSnapshot, 0, len(room.players))
	players = append(players, rm.playerSnapshotsForRoom(room)...)
	snapshot := NewSnapshotMessage(room.Engine, room.BoardID, playerID, player.statID, players)
	// `you` is built from the engine, which has no idea who this player is, so
	// the presentation fields are attached here, as the roster's are, and the
	// two never disagree.
	snapshot.You.Name = CP437String(player.name)
	snapshot.You.Color = player.color
	// The dirty-cell list belongs to the ROOM, so it may only be drained when
	// nobody else could be owed it: the cells drawn between ticks (a
	// newcomer's square, an arriving traveler's) are the only notice the
	// players already here get that someone appeared.
	if len(room.players) == 1 {
		if _, alone := room.players[playerID]; alone {
			room.Engine.DrainScreenDirty()
		}
	}
	room.Engine.DrainEvents()
	return snapshot, true
}

// SpectatorSnapshot is the whole-screen frame a read-only watcher of boardID
// gets, plus the room engine it was rendered from - nil when that board
// has nobody in it. The server compares that engine against the one it rendered
// last, which is how a watcher is re-sent a full frame when a board it is
// watching comes back to life under a new engine.
//
// It is deliberately NOT Snapshot with the player parts blanked. Snapshot does
// two things a watcher must not do: it drains the room's dirty cells (they are
// the only notice the players already in the room get that someone appeared -
// see there), and it drains the engine's events. A watcher takes nothing from
// the room; it reads the screen the room has already drawn.
//
// The event channel stays shut for the same reason the HUD does. Every event is
// addressed to somebody who can answer it - a scroll wants a reply, a save
// prompt wants a filename, a high score wants a name - and a watcher can answer
// none of them; a room-wide #play would be the one safe member of the set, and
// half-opening the channel for it is how the other half gets let through later.
//
// An idle board is rendered from the frozen world on a throwaway engine, which
// is what "the board sitting still" is: BoardOpen paints the stored bytes, and
// nothing ticks it. The copy is cloneWorld's, exactly as TitleSim's is, so a
// read-only render can never write through to the boards the rooms are playing.
func (rm *RoomManager) SpectatorSnapshot(boardID int16) (SnapshotMessage, *Engine) {
	room := rm.rooms[boardID]
	if room == nil {
		engine := newSpectatorEngine(rm.world, boardID)
		return SnapshotMessage{
			Type:      MessageTypeSnapshot,
			BoardID:   boardID,
			Spectator: true,
			// A watcher has no stat, and stat 0 is a real one: -1 is the same
			// "nobody" ProtocolEvent.PlayerStatID already uses.
			You:    PlayerSnapshot{StatID: -1},
			Screen: screenCells(engine),
			Stats:  engine.snapshotStatViews(),
			Dark:   engine.Board.Info.IsDark,
		}, nil
	}
	return SnapshotMessage{
		Type:      MessageTypeSnapshot,
		BoardID:   room.BoardID,
		Tick:      room.Engine.CurrentTick,
		Seed:      room.Engine.RandSeed,
		Hash:      StateHash(room.Engine),
		Spectator: true,
		You:       PlayerSnapshot{StatID: -1},
		Players:   rm.playerSnapshotsForRoom(room),
		Screen:    screenCells(room.Engine),
		Stats:     room.Engine.snapshotStatViews(),
		Dark:      room.Engine.Board.Info.IsDark,
	}, room.Engine
}

// newSpectatorEngine renders one board of a world and is never ticked. It is
// ensureRoom's opening without the room: same headless multi-room engine, same
// BoardOpen/TransitionDrawToBoard paint, on a deep copy so nothing it touches is
// shared with a live room.
func newSpectatorEngine(world TWorld, boardID int16) *Engine {
	engine := NewEngine()
	engine.Headless = true
	engine.MultiRoom = true
	engine.GameStateElement = E_PLAYER
	engine.SetInputSource(&ScriptedInput{})
	engine.World = cloneWorld(world)
	engine.BoardOpen(boardID)
	engine.GenerateTransitionTable()
	engine.TransitionDrawToBoard()
	return engine
}

func (rm *RoomManager) ensureRoom(boardID int16) *Room {
	if room := rm.rooms[boardID]; room != nil {
		return room
	}

	engine := NewEngine()
	engine.Headless = true
	engine.MultiRoom = true
	engine.FriendlyFire = rm.FriendlyFire
	engine.TickSpeed = 4
	engine.TickTimeDuration = int16(engine.TickSpeed) * 2
	engine.GameStateElement = E_PLAYER
	engine.SetInputSource(&ScriptedInput{})
	engine.World = rm.world
	engine.BoardOpen(boardID)
	engine.GenerateTransitionTable()
	engine.TransitionDrawToBoard()

	room := &Room{
		BoardID: boardID,
		Engine:  engine,
		players: make(map[PlayerID]struct{}),
	}
	room.startX, room.startY = rm.boardStart(room)
	rm.rooms[boardID] = room
	return room
}

// boardStart is where a board starts a player who joins it, read the first
// time this world opens the board and kept for as long as the world is loaded.
// It has to outlive the room: the player tile is the designed start, but it
// belongs to the first arrival from then on and moves with them, and once the
// last player leaves (RemovePlayer) the frozen board has no player tile at all.
// The fallback, Board.Info.StartPlayerX/Y, is not the same square in general:
// vanilla writes it only in BoardEnter (GAME.PAS:1309), so a .ZZT carries
// wherever its author's player last entered the board. Read by key only, so
// the map's order never reaches game state.
func (rm *RoomManager) boardStart(room *Room) (int16, int16) {
	if start, ok := rm.boardStarts[room.BoardID]; ok {
		return start[0], start[1]
	}
	if rm.boardStarts == nil {
		rm.boardStarts = make(map[int16][2]int16)
	}
	x, y := rm.designedStart(room)
	rm.boardStarts[room.BoardID] = [2]int16{x, y}
	return x, y
}

// designedStart is a board's start: the player tile the authored world gives
// it (designWorld, which is what the editor shows), else the player tile the
// room opened with, else its stored start square, else its centre.
//
// The authored world comes first because the loaded one may be a save. An
// autosave written after the last player left a board has no player tile on
// it, and the stored start square a .ZZT carries is wherever its author's
// player last entered the board: on COTS24HR's "START: Menu" that is 1,25, the
// bottom-left corner, while the player tile is at 30,14.
func (rm *RoomManager) designedStart(room *Room) (int16, int16) {
	if x, y, ok := authoredPlayerTile(rm.designWorld, room.BoardID); ok {
		return x, y
	}
	if statID, ok := claimablePlayerStat(room); ok {
		stat := room.Engine.Board.Stats[statID]
		return int16(stat.X), int16(stat.Y)
	}
	x := int16(room.Engine.Board.Info.StartPlayerX)
	y := int16(room.Engine.Board.Info.StartPlayerY)
	if x < 1 || x > BOARD_WIDTH || y < 1 || y > BOARD_HEIGHT {
		return BOARD_WIDTH / 2, BOARD_HEIGHT / 2
	}
	return x, y
}

// authoredPlayerTile is the player tile on boardID of world, read from a
// scratch engine so nothing live is opened or closed. ok is false when the
// world has no such board or the board has no player tile.
func authoredPlayerTile(world TWorld, boardID int16) (int16, int16, bool) {
	if boardID < 0 || boardID > world.BoardCount || world.BoardData[boardID] == nil {
		return 0, 0, false
	}
	scratch := newSnapshotEngine()
	scratch.World = world
	scratch.BoardOpen(boardID)
	statID, ok := claimablePlayerStat(&Room{Engine: scratch})
	if !ok {
		return 0, 0, false
	}
	stat := scratch.Board.Stats[statID]
	return int16(stat.X), int16(stat.Y), true
}

// SetFriendlyFire sets the world's projectile policy and pushes it into every
// room this manager has already made. Assigning the field alone only reaches
// rooms created afterwards (ensureRoom copies it onto each new Engine), which is
// fine at boot but silently partial once anybody is playing.
//
// The walk runs in sorted board order (roomIDs), so it touches no map in an
// order that could affect game state.
func (rm *RoomManager) SetFriendlyFire(on bool) {
	rm.FriendlyFire = on
	for _, boardID := range rm.roomIDs() {
		if room := rm.rooms[boardID]; room != nil && room.Engine != nil {
			room.Engine.FriendlyFire = on
		}
	}
}

func (rm *RoomManager) roomIDs() []int16 {
	ids := make([]int16, 0, len(rm.rooms))
	for boardID := range rm.rooms {
		ids = append(ids, boardID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (rm *RoomManager) playerIDs() []PlayerID {
	ids := make([]PlayerID, 0, len(rm.players))
	for playerID := range rm.players {
		ids = append(ids, playerID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (rm *RoomManager) playerIDForStat(boardID, statID int16) (PlayerID, bool) {
	for _, playerID := range rm.playerIDs() {
		player := rm.players[playerID]
		if player.boardID == boardID && player.statID == statID {
			return playerID, true
		}
	}
	return 0, false
}

func (rm *RoomManager) playerSnapshotsForRoom(room *Room) []PlayerSnapshot {
	players := make([]PlayerSnapshot, 0, len(room.players))
	for _, id := range rm.playerIDs() {
		p := rm.players[id]
		if p.boardID == room.BoardID {
			snap := playerSnapshot(room.Engine, id, p.statID)
			// Presentation only, and deliberately attached HERE rather than
			// inside playerSnapshot: the engine knows where a player is, the
			// room manager knows who they are.
			snap.Name = CP437String(p.name)
			snap.Color = p.color
			snap.Handle = p.handle
			snap.HasProfile = p.hasProfile
			players = append(players, snap)
		}
	}
	return players
}

func (rm *RoomManager) transferPlayer(playerID PlayerID, transfer TransferEvent) {
	player := rm.players[playerID]
	if player == nil {
		return
	}
	srcRoom := rm.rooms[player.boardID]
	if srcRoom == nil {
		return
	}
	dstRoom := rm.ensureRoom(transfer.ToBoard)
	// A full board refuses the traveller before they leave this one, so
	// they stay where they stood, scrolls and all. A transfer within one board
	// frees the slot it fills, so only a different board can be full.
	if dstRoom != srcRoom && !roomHasPlayerCapacity(dstRoom) {
		rm.dropPendingTransfer(playerID, transfer)
		rm.pendingPlayerEvents[playerID] = append(rm.pendingPlayerEvents[playerID], boardFullScroll())
		rm.freezeRoomIfEmpty(dstRoom.BoardID)
		return
	}
	// A scroll cannot survive the board it was read on, and a gate that did
	// would freeze the player on the far side forever. Nor can it be answered
	// there: a stat id names an object on the board it was read on.
	player.scrollOpen = false
	player.openScrolls = nil

	stateCopy := *srcRoom.Engine.PlayerFor(player.statID)
	removedStatID := player.statID
	srcRoom.Engine.RemovePlayer(removedStatID)
	delete(srcRoom.players, playerID)
	rm.reindexRoomPlayers(srcRoom.BoardID, removedStatID)

	newStatID, _ := rm.spawnPlayerInRoom(dstRoom, transfer.EntryX, transfer.EntryY)
	*dstRoom.Engine.PlayerFor(newStatID) = stateCopy
	drawPlayerArrivalSurroundings(dstRoom.Engine, newStatID)
	dstRoom.players[playerID] = struct{}{}

	player.boardID = dstRoom.BoardID
	player.statID = newStatID
	player.state = dstRoom.Engine.PlayerFor(newStatID)
	player.kitPending = true

	rm.freezeRoomIfEmpty(srcRoom.BoardID)
}

// dropPendingTransfer takes back the transfer event queued for a traveller
// whose transfer was refused, so their client is not told they moved.
func (rm *RoomManager) dropPendingTransfer(playerID PlayerID, transfer TransferEvent) {
	events := rm.pendingPlayerEvents[playerID]
	kept := events[:0]
	for _, event := range events {
		if ev, ok := event.(TransferEvent); ok && ev == transfer {
			continue
		}
		kept = append(kept, event)
	}
	rm.pendingPlayerEvents[playerID] = kept
}

func (rm *RoomManager) reindexRoomPlayers(boardID, removedStatID int16) {
	for _, playerID := range rm.playerIDs() {
		player := rm.players[playerID]
		if player.boardID == boardID && player.statID > removedStatID {
			player.statID--
			room := rm.rooms[boardID]
			if room != nil {
				player.state = room.Engine.PlayerFor(player.statID)
			}
		}
	}
}

func (rm *RoomManager) syncPlayerStatIDs() {
	for _, playerID := range rm.playerIDs() {
		player := rm.players[playerID]
		room := rm.rooms[player.boardID]
		if room == nil {
			continue
		}
		for statID, state := range room.Engine.Players {
			if state == player.state {
				if player.statID != statID {
					player.statID = statID
				}
				break
			}
		}
	}
}

func (rm *RoomManager) freezeRoomIfEmpty(boardID int16) {
	room := rm.rooms[boardID]
	if room == nil || len(room.players) != 0 {
		return
	}

	room.Engine.BoardClose()
	rm.world.BoardData[boardID] = append([]byte(nil), room.Engine.World.BoardData[boardID]...)
	rm.world.BoardLen[boardID] = room.Engine.World.BoardLen[boardID]
	rm.publishRoomWorldScope(room)
	delete(rm.rooms, boardID)
	rm.syncFrozenBoardToLiveRooms(boardID)
}

// copyWorldScope copies the world-scope subset of TWorldInfo - state shared by
// every room of a world rather than per-player or per-engine - from src to dst.
// It is the single list the two seams (refresh/publish) iterate: adding the next
// world-scope field is one line here. Flags is the only world-scope field
// play mutates; Name is world-scope but immutable during play and read
// straight off rm.world, so it is deliberately out of this seam.
func copyWorldScope(dst, src *TWorldInfo) {
	dst.Flags = src.Flags
}

// worldScopeEqual reports whether two infos already agree on every world-scope
// field, so publishRoomWorldScope can skip the O(rooms) fan-out when nothing a
// room did this tick changed shared state.
func worldScopeEqual(a, b *TWorldInfo) bool {
	return a.Flags == b.Flags
}

// refreshRoomWorldScope pulls the shared world-scope state into a room's engine
// before it steps, so a #set/#clear made by an earlier-ticking room this tick is
// visible to this one. Value copy: rooms step sequentially on one goroutine, so
// no shared pointer and no race.
func (rm *RoomManager) refreshRoomWorldScope(room *Room) {
	if room == nil {
		return
	}
	copyWorldScope(&room.Engine.World.Info, &rm.world.Info)
}

// publishRoomWorldScope copies a just-stepped room's world-scope state back to
// the shared world and fans it to every live room, so #set/#clear is not
// stranded on the board that executed it.
func (rm *RoomManager) publishRoomWorldScope(source *Room) {
	if source == nil || worldScopeEqual(&source.Engine.World.Info, &rm.world.Info) {
		return
	}
	copyWorldScope(&rm.world.Info, &source.Engine.World.Info)
	for _, room := range rm.rooms {
		copyWorldScope(&room.Engine.World.Info, &rm.world.Info)
	}
}

func (rm *RoomManager) syncFrozenBoardToLiveRooms(boardID int16) {
	for _, roomID := range rm.roomIDs() {
		room := rm.rooms[roomID]
		room.Engine.World.BoardData[boardID] = append([]byte(nil), rm.world.BoardData[boardID]...)
		room.Engine.World.BoardLen[boardID] = rm.world.BoardLen[boardID]
		rm.refreshRoomWorldScope(room)
	}
}

// SubmitDebugCommand forwards a player's debug-prompt text to the engine that
// currently owns them, tagged with their stat id so the cheat credits the
// player who typed it rather than stat 0.
func (rm *RoomManager) SubmitDebugCommand(playerID PlayerID, text string) bool {
	player := rm.players[playerID]
	if player == nil {
		return false
	}
	rm.recorder.record(recOp{Op: "submit", Kind: "debug", Player: playerID, Text: text})
	room := rm.rooms[player.boardID]
	if room == nil {
		return false
	}
	room.Engine.SubmitDebugCommand(player.statID, text)
	return true
}

// TakeSavePrompt consumes playerID's open save prompt, reporting false if they
// have none: a saveFilename reply that answers no savePrompt is
// refused, as a scroll reply that answers no scroll is.
func (rm *RoomManager) TakeSavePrompt(playerID PlayerID) bool {
	player := rm.players[playerID]
	if player == nil || !player.savePrompted {
		return false
	}
	player.savePrompted = false
	return true
}

// SubmitScrollReply forwards a scroll hyperlink selection to the engine that
// owns the player. objectStatID is the object that showed the scroll.
//
// It is also how the client says "I have closed the scroll": an empty label is
// no hyperlink (the engine ignores it) but still unfreezes the reader. Every
// scroll the client opens is answered exactly once, on dismiss.
func (rm *RoomManager) SubmitScrollReply(playerID PlayerID, objectStatID int16, label string) bool {
	player := rm.players[playerID]
	if player == nil {
		return false
	}
	// A reply must answer a scroll this player was shown, with a label
	// that scroll offered. Anything else is dropped whole - not even treated as
	// a dismissal, because a dismissal of a Scroll element removes it from the
	// board (GameStepWithInputs' deferred RemoveStat).
	if !player.takeOpenScroll(objectStatID, label) {
		return false
	}
	rm.recorder.record(recOp{Op: "submit", Kind: "scroll", Player: playerID, StatID: objectStatID, Label: label})
	player.scrollOpen = false
	room := rm.rooms[player.boardID]
	if room == nil {
		return false
	}
	room.Engine.SubmitScrollReply(objectStatID, label)
	return true
}
