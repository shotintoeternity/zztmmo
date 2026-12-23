// GAME.PAS, machine-converted by pas2go, and the largest of the converted
// files: the game loop, world load and save, board transitions, the sidebar,
// death and respawn, and the title-screen flow. Work for several players on
// one board is added around the original procedures instead of replacing them,
// so the shape of the 1991 control flow is still visible. See doc.go.

package zztgo // unit: Game

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

// interface uses: GameVars, TxtWind

const (
	PROMPT_NUMERIC  = 0
	PROMPT_ALPHANUM = 1
	PROMPT_ANY      = 2
)
const LineChars string = "\xf9\xd0Һ\xb5\xbc\xbb\xb9\xc6\xc8\xc9\xcc\xcd\xca\xcb\xce"

var (
	ProgressAnimColors  [8]byte   = [8]byte{0x14, 0x1C, 0x15, 0x1D, 0x16, 0x1E, 0x17, 0x1F}
	ProgressAnimStrings [8]string = [8]string{"....|", "...*/", "..*.-", ".*..\\", "*...|", "..../", "....-", "....\\"}
	ColorNames          [7]string = [7]string{"Blue", "Green", "Cyan", "Red", "Purple", "Yellow", "White"}
	DiagonalDeltaX      [8]int16  = [8]int16{-1, 0, 1, 1, 1, 0, -1, -1}
	DiagonalDeltaY      [8]int16  = [8]int16{1, 1, 1, 0, -1, -1, -1, 0}
	NeighborDeltaX      [4]int16  = [4]int16{0, 0, -1, 1}
	NeighborDeltaY      [4]int16  = [4]int16{-1, 1, 0, 0}
	TileBorder          TTile     = TTile{Element: E_NORMAL, Color: 0x0E}
	TileBoardEdge       TTile     = TTile{Element: E_BOARD_EDGE, Color: 0x00}
	StatTemplateDefault TStat     = TStat{X: 0, Y: 0, StepX: 0, StepY: 0, Cycle: 0, P1: 0, P2: 0, P3: 0, Follower: -1, Leader: -1}
)

// implementation uses: Dos, Crt, Video, Sounds, Input, Elements, Editor, Oop

func (e *Engine) SidebarClearLine(y int16) {
	e.VideoWriteText(60, y, 0x11, "\xb3                   ")
}

func (e *Engine) SidebarClear() {
	var i int16
	for i = 3; i <= 24; i++ {
		e.SidebarClearLine(i)
	}
}

func (e *Engine) GenerateTransitionTable() {
	var (
		ix, iy int16
		t      TCoord
	)
	e.TransitionTableSize = 0
	for iy = 1; iy <= BOARD_HEIGHT; iy++ {
		for ix = 1; ix <= BOARD_WIDTH; ix++ {
			e.TransitionTableSize++
			e.TransitionTable[e.TransitionTableSize-1].X = ix
			e.TransitionTable[e.TransitionTableSize-1].Y = iy
		}
	}
	for ix = 1; ix <= e.TransitionTableSize; ix++ {
		iy = e.Random(e.TransitionTableSize) + 1
		t = e.TransitionTable[iy-1]
		e.TransitionTable[iy-1] = e.TransitionTable[ix-1]
		e.TransitionTable[ix-1] = t
	}
}

func (e *Engine) BoardClose() {
	var (
		ix, iy int16
		ptr    []byte
		rle    TRleTile
	)
	ptr = e.IoTmpBuf[:]
	StoreString(ptr[:SizeOfBoardName], e.Board.Name)
	ptr = ptr[SizeOfBoardName:]

	ix = 1
	iy = 1
	rle.Count = 1
	rle.Tile = e.Board.Tiles[ix][iy]
	for {
		ix++
		if ix > BOARD_WIDTH {
			ix = 1
			iy++
		}
		if e.Board.Tiles[ix][iy].Color == rle.Tile.Color && e.Board.Tiles[ix][iy].Element == rle.Tile.Element && rle.Count < 255 && iy <= BOARD_HEIGHT {
			rle.Count++
		} else {
			StoreRleTile(ptr[:SizeOfRleTile], rle)
			ptr = ptr[SizeOfRleTile:]
			rle.Tile = e.Board.Tiles[ix][iy]
			rle.Count = 1
		}
		if iy > BOARD_HEIGHT {
			break
		}
	}

	StoreBoardInfo(ptr[:SizeOfBoardInfo], &e.Board.Info)
	ptr = ptr[SizeOfBoardInfo:]

	StoreInt16(ptr[:2], e.Board.StatCount)
	ptr = ptr[2:]

	for ix = 0; ix <= e.Board.StatCount; ix++ {
		stat := &e.Board.Stats[ix]
		if stat.DataLen > 0 {
			for iy = 1; iy <= ix-1; iy++ {
				if e.Board.Stats[iy].Data == stat.Data {
					stat.DataLen = -iy
				}
			}
		}
		StoreStat(ptr[:SizeOfStat], &e.Board.Stats[ix])
		ptr = ptr[SizeOfStat:]

		if stat.DataLen > 0 {
			copy(ptr[:stat.DataLen], stat.Data)
			ptr = ptr[stat.DataLen:]
		}
	}

	boardData := e.IoTmpBuf[:len(e.IoTmpBuf)-len(ptr)]
	e.World.BoardLen[e.World.Info.CurrentBoard] = int16(len(boardData))
	e.World.BoardData[e.World.Info.CurrentBoard] = make([]byte, len(boardData))
	copy(e.World.BoardData[e.World.Info.CurrentBoard], boardData)
}

// BoardOpen decodes a board of the world into e.Board.
//
// ZZT-QUIRK: vanilla (GAME.PAS BoardOpen) trusts the stored bytes and, for a
// board shorter than its own layout, decodes whatever follows the allocation
// in memory. Community worlds carry such boards, typically a stub of a few
// bytes after the last real one that nothing leads to. There is no memory to
// read here, so a board that cannot be decoded opens as the blank board
// BoardCreate makes, and the rest of the world stays playable.
func (e *Engine) BoardOpen(boardId int16) {
	defer func() {
		if recover() != nil {
			if boardId < 0 || boardId > e.World.BoardCount {
				boardId = e.World.Info.CurrentBoard
			}
			e.BoardCreate()
			e.World.Info.CurrentBoard = boardId
		}
	}()
	e.boardOpenStrict(boardId)
}

// boardOpenStrict is BoardOpen without the blank-board fallback: it panics on
// bytes that do not decode, which is how a caller that must refuse a damaged
// board (safeBoardOpen) learns of one.
func (e *Engine) boardOpenStrict(boardId int16) {
	var (
		ptr    []byte
		ix, iy int16
		rle    TRleTile
	)
	// A new stat array means the old scroll-audience indices are meaningless.
	e.ScrollAudience = [MAX_STAT + 2]int16{}
	// ZZT-QUIRK: vanilla (GAME.PAS BoardOpen) clamps only an id off the top of
	// the table; under Turbo Pascal's unchecked indexing a negative id read
	// whatever preceded BoardData. Here it is an index panic, and network input
	// can name one, so a negative id takes the same fallback.
	if boardId < 0 || boardId > e.World.BoardCount {
		boardId = e.World.Info.CurrentBoard
	}
	for ix = 0; ix <= BOARD_WIDTH+1; ix++ {
		e.Board.Tiles[ix][0] = TileBoardEdge
		e.Board.Tiles[ix][BOARD_HEIGHT+1] = TileBoardEdge
	}
	for iy = 0; iy <= BOARD_HEIGHT+1; iy++ {
		e.Board.Tiles[0][iy] = TileBoardEdge
		e.Board.Tiles[BOARD_WIDTH+1][iy] = TileBoardEdge
	}
	ptr = e.World.BoardData[boardId]
	e.Board.Name = LoadString(ptr[:SizeOfBoardName])
	ptr = ptr[SizeOfBoardName:]

	ix = 1
	iy = 1
	rle.Count = 0
	for {
		if rle.Count <= 0 {
			rle = LoadRleTile(ptr[:SizeOfRleTile])
			ptr = ptr[SizeOfRleTile:]
		}
		e.Board.Tiles[ix][iy] = rle.Tile
		ix++
		if ix > BOARD_WIDTH {
			ix = 1
			iy++
		}
		rle.Count--
		if iy > BOARD_HEIGHT {
			break
		}
	}

	LoadBoardInfo(ptr[:SizeOfBoardInfo], &e.Board.Info)
	ptr = ptr[SizeOfBoardInfo:]

	e.Board.StatCount = LoadInt16(ptr[:2])
	ptr = ptr[2:]

	for ix = 0; ix <= e.Board.StatCount; ix++ {
		stat := &e.Board.Stats[ix]
		LoadStat(ptr[:SizeOfStat], &e.Board.Stats[ix])
		ptr = ptr[SizeOfStat:]

		if stat.DataLen > 0 {
			stat.Data = string(ptr[:stat.DataLen])
			ptr = ptr[stat.DataLen:]
		} else if stat.DataLen < 0 {
			stat.Data = e.Board.Stats[-stat.DataLen].Data
			stat.DataLen = e.Board.Stats[-stat.DataLen].DataLen
		}

	}
	e.renumberStatIdentities()

	e.World.Info.CurrentBoard = boardId
}

func (e *Engine) BoardChange(boardId int16) {
	e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Element = E_PLAYER
	e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Color = ElementDefs[E_PLAYER].Color
	e.BoardClose()
	e.BoardOpen(boardId)
}

func (e *Engine) BoardCreate() {
	var ix, iy, i int16
	e.Board.Name = ""
	e.Board.Info.Message = ""
	e.Board.Info.MaxShots = 255
	e.Board.Info.IsDark = false
	e.Board.Info.ReenterWhenZapped = false
	e.Board.Info.TimeLimitSec = 0
	for i = 0; i <= 3; i++ {
		e.Board.Info.NeighborBoards[i] = 0
	}
	for ix = 0; ix <= BOARD_WIDTH+1; ix++ {
		e.Board.Tiles[ix][0] = TileBoardEdge
		e.Board.Tiles[ix][BOARD_HEIGHT+1] = TileBoardEdge
	}
	for iy = 0; iy <= BOARD_HEIGHT+1; iy++ {
		e.Board.Tiles[0][iy] = TileBoardEdge
		e.Board.Tiles[BOARD_WIDTH+1][iy] = TileBoardEdge
	}
	for ix = 1; ix <= BOARD_WIDTH; ix++ {
		for iy = 1; iy <= BOARD_HEIGHT; iy++ {
			e.Board.Tiles[ix][iy].Element = E_EMPTY
			e.Board.Tiles[ix][iy].Color = 0
		}
	}
	for ix = 1; ix <= BOARD_WIDTH; ix++ {
		e.Board.Tiles[ix][1] = TileBorder
		e.Board.Tiles[ix][BOARD_HEIGHT] = TileBorder
	}
	for iy = 1; iy <= BOARD_HEIGHT; iy++ {
		e.Board.Tiles[1][iy] = TileBorder
		e.Board.Tiles[BOARD_WIDTH][iy] = TileBorder
	}
	e.Board.Tiles[BOARD_WIDTH/2][BOARD_HEIGHT/2].Element = E_PLAYER
	e.Board.Tiles[BOARD_WIDTH/2][BOARD_HEIGHT/2].Color = ElementDefs[E_PLAYER].Color
	e.Board.StatCount = 0
	e.Board.Stats[0].X = BOARD_WIDTH / 2
	e.Board.Stats[0].Y = BOARD_HEIGHT / 2
	e.Board.Stats[0].Cycle = 1
	e.Board.Stats[0].Under.Element = E_EMPTY
	e.Board.Stats[0].Under.Color = 0
	e.Board.Stats[0].Data = ""
	e.Board.Stats[0].DataLen = 0
	e.renumberStatIdentities()
}

func (e *Engine) WorldCreate() {
	var i int16
	e.InitElementsGame()
	e.World.BoardCount = 0
	e.World.BoardLen[0] = 0
	e.InitEditorStatSettings()
	e.ResetMessageNotShownFlags()
	e.BoardCreate()
	e.World.Info.IsSave = false
	e.World.Info.CurrentBoard = 0
	e.World.Info.Ammo = 0
	e.World.Info.Gems = 0
	e.World.Info.Health = 100
	e.World.Info.EnergizerTicks = 0
	e.World.Info.Torches = 0
	e.World.Info.TorchTicks = 0
	e.World.Info.Score = 0
	e.World.Info.BoardTimeSec = 0
	e.World.Info.BoardTimeHsec = 0
	for i = 1; i <= 7; i++ {
		e.World.Info.Keys[i-1] = false
	}
	pState := e.PlayerFor(0)
	pState.Health = 100
	pState.Ammo = 0
	pState.Gems = 0
	pState.Torches = 0
	pState.TorchTicks = 0
	pState.EnergizerTicks = 0
	pState.Score = 0
	pState.BoardTimeSec = 0
	pState.BoardTimeHsec = 0
	for i = 1; i <= 7; i++ {
		pState.Keys[i-1] = false
	}
	for i = 1; i <= 10; i++ {
		e.World.Info.Flags[i-1] = ""
	}
	e.BoardChange(0)
	e.Board.Name = "Title screen"
	e.LoadedGameFileName = ""
	e.World.Info.Name = ""
}

func (e *Engine) TransitionDrawToFill(chr byte, color int16) {
	var i int16
	for i = 1; i <= e.TransitionTableSize; i++ {
		e.VideoWriteText(e.TransitionTable[i-1].X-1, e.TransitionTable[i-1].Y-1, byte(color), string([]byte{chr}))
	}
}

func (e *Engine) TileToColorAndChar(x, y int16) (color, char byte) {
	var ch byte
	tile := &e.Board.Tiles[x][y]
	pId := e.NearestPlayer(x, y)
	pStat := &e.Board.Stats[pId]
	if !e.Board.Info.IsDark || ElementDefs[e.Board.Tiles[x][y].Element].VisibleInDark || e.PlayerFor(pId).TorchTicks > 0 && Sqr(int16(pStat.X)-x)+Sqr(int16(pStat.Y)-y)*2 < TORCH_DIST_SQR || e.ForceDarknessOff {
		if tile.Element == E_EMPTY {
			return 0x0F, ' '
		} else if ElementDefs[tile.Element].HasDrawProc {
			ElementDefs[tile.Element].DrawProc(e, x, y, &ch)
			return tile.Color, ch
		} else if tile.Element == E_PLAYER {
			// The energizer-blink glyph is not in the shared ElementDefs table,
			// nor is it one byte per Engine: it belongs to the player standing
			// here, so this square shows THEIR blink phase.
			//
			// pId is that player: a square holding an E_PLAYER tile is distance
			// 0 from its own stat, so NearestPlayer above returns it. A player
			// tile with no stat on it (an authored board can carry one) has no
			// blink phase to read and draws steady.
			if int16(pStat.X) == x && int16(pStat.Y) == y {
				return tile.Color, e.PlayerGlyph(pId)
			}
			return tile.Color, '\x02'
		} else if tile.Element < E_TEXT_MIN {
			// The editor table's invisible-wall glyph is per-Engine,
			// not the shared ElementDefs, so an editor session shows 0xB0 while
			// a room ticking beside it still draws a blank.
			return tile.Color, e.ElementCharacter(tile.Element)
		} else {
			if tile.Element == E_TEXT_WHITE {
				return 0x0F, e.Board.Tiles[x][y].Color
			} else {
				return byte((int16(tile.Element-E_TEXT_MIN)+1)*16 + 0x0F), e.Board.Tiles[x][y].Color
			}
		}
	} else {
		return 0x07, '\xb0'
	}
}

func (e *Engine) BoardDrawTile(x, y int16) {
	color, char := e.TileToColorAndChar(x, y)
	e.VideoWriteText(x-1, y-1, color, string([]byte{char}))
}

func (e *Engine) BoardDrawBorder() {
	var ix, iy int16
	for ix = 1; ix <= BOARD_WIDTH; ix++ {
		e.BoardDrawTile(ix, 1)
		e.BoardDrawTile(ix, BOARD_HEIGHT)
	}
	for iy = 1; iy <= BOARD_HEIGHT; iy++ {
		e.BoardDrawTile(1, iy)
		e.BoardDrawTile(BOARD_WIDTH, iy)
	}
}

func (e *Engine) TransitionDrawToBoard() {
	var i int16
	e.BoardDrawBorder()
	for i = 1; i <= e.TransitionTableSize; i++ {
		table := &e.TransitionTable[i-1]
		e.BoardDrawTile(table.X, table.Y)
	}
}

func (e *Engine) SidebarPromptCharacter(editable bool, x, y int16, prompt string, value *byte) {
	var i, newValue int16
	e.SidebarClearLine(y)
	e.VideoWriteText(x, y, byte(BoolToInt(editable)+0x1E), prompt)
	e.SidebarClearLine(y + 1)
	e.VideoWriteText(x+5, y+1, 0x9F, "\x1f")
	e.SidebarClearLine(y + 2)
	for {
		for i = int16(*value) - 4; i <= int16(*value)+4; i++ {
			e.VideoWriteText(x+i-int16(*value)+5, y+2, 0x1E, Chr(byte((i+0x100)%0x100)))
		}
		if editable {
			InputReadWaitKey()
			if e.InputKeyPressed == KEY_TAB {
				e.InputDeltaX = 9
			}
			newValue = int16(*value) + e.InputDeltaX
			if int16(*value) != newValue {
				*value = byte((newValue + 0x100) % 0x100)
				e.SidebarClearLine(y + 2)
			}
		}
		if e.InputKeyPressed == KEY_ENTER || e.InputKeyPressed == KEY_ESCAPE || !editable || e.InputShiftPressed {
			break
		}
	}
	e.VideoWriteText(x+5, y+1, 0x1F, "\x1f")
}

func (e *Engine) SidebarPromptSlider(editable bool, x, y int16, prompt string, value *byte) {
	var (
		newValue           int16
		startChar, endChar byte
	)
	if prompt[Length(prompt)-3] == ';' {
		startChar = prompt[Length(prompt)-2]
		endChar = prompt[Length(prompt)-1]
		prompt = Copy(prompt, 1, Length(prompt)-3)
	} else {
		startChar = '1'
		endChar = '9'
	}
	e.SidebarClearLine(y)
	e.VideoWriteText(x, y, byte(BoolToInt(editable)+0x1E), prompt)
	e.SidebarClearLine(y + 1)
	e.SidebarClearLine(y + 2)
	e.VideoWriteText(x, y+2, 0x1E, string([]byte{startChar})+"....:...."+string([]byte{endChar}))
	for {
		if editable {
			e.VideoWriteText(x+int16(*value)+1, y+1, 0x9F, "\x1f")
			InputReadWaitKey()
			if e.InputKeyPressed >= '1' && e.InputKeyPressed <= '9' {
				*value = Ord(e.InputKeyPressed) - 49
				e.SidebarClearLine(y + 1)
			} else {
				newValue = int16(*value) + e.InputDeltaX
				if int16(*value) != newValue && newValue >= 0 && newValue <= 8 {
					*value = byte(newValue)
					e.SidebarClearLine(y + 1)
				}
			}
		}
		if e.InputKeyPressed == KEY_ENTER || e.InputKeyPressed == KEY_ESCAPE || !editable || e.InputShiftPressed {
			break
		}
	}
	e.VideoWriteText(x+int16(*value)+1, y+1, 0x1F, "\x1f")
}

func (e *Engine) SidebarPromptChoice(editable bool, y int16, prompt, choiceStr string, result *byte) {
	var (
		i, j, choiceCount int16
		newResult         int16
	)
	e.SidebarClearLine(y)
	e.SidebarClearLine(y + 1)
	e.SidebarClearLine(y + 2)
	e.VideoWriteText(63, y, byte(BoolToInt(editable)+0x1E), prompt)
	e.VideoWriteText(63, y+2, 0x1E, choiceStr)
	choiceCount = 1
	for i = 1; i <= Length(choiceStr); i++ {
		if choiceStr[i-1] == ' ' {
			choiceCount++
		}
	}
	for {
		j = 0
		i = 1
		for j < int16(*result) && i < Length(choiceStr) {
			if choiceStr[i-1] == ' ' {
				j++
			}
			i++
		}
		if editable {
			e.VideoWriteText(62+i, y+1, 0x9F, "\x1f")
			InputReadWaitKey()
			newResult = int16(*result) + e.InputDeltaX
			if int16(*result) != newResult && newResult >= 0 && newResult <= choiceCount-1 {
				*result = byte(newResult)
				e.SidebarClearLine(y + 1)
			}
		}
		if e.InputKeyPressed == KEY_ENTER || e.InputKeyPressed == KEY_ESCAPE || !editable || e.InputShiftPressed {
			break
		}
	}
	e.VideoWriteText(62+i, y+1, 0x1F, "\x1f")
}

func (e *Engine) SidebarPromptDirection(editable bool, y int16, prompt string, deltaX, deltaY *int16) {
	var choice byte
	if *deltaY == -1 {
		choice = 0
	} else if *deltaY == 1 {
		choice = 1
	} else if *deltaX == -1 {
		choice = 2
	} else {
		choice = 3
	}

	e.SidebarPromptChoice(editable, y, prompt, "\x18 \x19 \x1b \x1a", &choice)
	*deltaX = NeighborDeltaX[choice]
	*deltaY = NeighborDeltaY[choice]
}

func (e *Engine) PromptString(x, y, arrowColor, color, width int16, mode byte, buffer *string) {
	var (
		i             int16
		oldBuffer     string
		firstKeyPress bool
	)
	oldBuffer = *buffer
	firstKeyPress = true
	for {
		for i = 0; i <= width-1; i++ {
			e.VideoWriteText(x+i, y, byte(color), " ")
			e.VideoWriteText(x+i, y-1, byte(arrowColor), " ")
		}
		e.VideoWriteText(x+width, y-1, byte(arrowColor), " ")
		e.VideoWriteText(x+Length(*buffer), y-1, byte(arrowColor/0x10*16+0x0F), "\x1f")
		e.VideoWriteText(x, y, byte(color), *buffer)
		InputReadWaitKey()
		if Length(*buffer) < width && e.InputKeyPressed >= ' ' && e.InputKeyPressed < '\x80' {
			if firstKeyPress {
				*buffer = ""
			}
			switch mode {
			case PROMPT_NUMERIC:
				if e.InputKeyPressed >= '0' && e.InputKeyPressed <= '9' {
					*buffer += string([]byte{e.InputKeyPressed})
				}
			case PROMPT_ANY:
				*buffer += string([]byte{e.InputKeyPressed})
			case PROMPT_ALPHANUM:
				if UpCase(e.InputKeyPressed) >= 'A' && UpCase(e.InputKeyPressed) <= 'Z' || e.InputKeyPressed >= '0' && e.InputKeyPressed <= '9' || e.InputKeyPressed == '-' {
					*buffer += string([]byte{UpCase(e.InputKeyPressed)})
				}
			}
		} else if e.InputKeyPressed == KEY_LEFT || e.InputKeyPressed == KEY_BACKSPACE {
			*buffer = Copy(*buffer, 1, Length(*buffer)-1)
		}

		firstKeyPress = false
		if e.InputKeyPressed == KEY_ENTER || e.InputKeyPressed == KEY_ESCAPE {
			break
		}
	}
	if e.InputKeyPressed == KEY_ESCAPE {
		*buffer = oldBuffer
	}
}

func (e *Engine) SidebarPromptYesNo(message string, defaultReturn bool) (SidebarPromptYesNo bool) {
	e.SidebarClearLine(3)
	e.SidebarClearLine(4)
	e.SidebarClearLine(5)
	e.VideoWriteText(63, 5, 0x1F, message)
	e.VideoWriteText(63+Length(message), 5, 0x9E, "_")
	for {
		InputReadWaitKey()
		if UpCase(e.InputKeyPressed) == KEY_ESCAPE || UpCase(e.InputKeyPressed) == 'N' || UpCase(e.InputKeyPressed) == 'Y' {
			break
		}
	}
	if UpCase(e.InputKeyPressed) == 'Y' {
		defaultReturn = true
	} else {
		defaultReturn = false
	}
	e.SidebarClearLine(5)
	SidebarPromptYesNo = defaultReturn
	return
}

func (e *Engine) SidebarPromptString(prompt string, extension string, filename *string, promptMode byte) {
	e.SidebarClearLine(3)
	e.SidebarClearLine(4)
	e.SidebarClearLine(5)
	e.VideoWriteText(75-Length(prompt), 3, 0x1F, prompt)
	e.VideoWriteText(63, 5, 0x0F, "        "+extension)
	e.PromptString(63, 5, 0x1E, 0x0F, 8, promptMode, filename)
	e.SidebarClearLine(3)
	e.SidebarClearLine(4)
	e.SidebarClearLine(5)
}

func (e *Engine) PauseOnError() {
	e.SoundQueue(1, SoundParse("s004x114x9"))
	e.Delay(2000)
}

// DisplayIOError shows GAME.PAS's OS-error window and reports whether there
// was an error at all. Headless there is nothing to show it on and - worse -
// nothing to close it: the window ends in TextWindowSelect, which waits on
// InputReadWaitKey, and a headless process has no key poller feeding that
// channel, so the Go runtime aborts with "all goroutines are asleep".
// Headless it therefore records the error and returns without drawing. The
// bool is unchanged in both paths - true means "there was an error", which is
// what WorldLoad and the rest read it for, so a headless caller still fails
// where an interactive one does. The interactive path below is untouched.
// displayIOErrorTitle is the window's title line. The 40-byte truncation is the
// machine conversion's own invention, not ZZT's: GAME.PAS:664 builds the title
// with Str(IOResult, ...) from an error *number* and truncates no message at
// all. An unclamped Go slice here would panic on every message shorter than
// 40 bytes instead of opening the window, including
// "write TOWN.ZZT: no space left on device" (38), the disk-full case this
// window's own text is about. Long messages are cut at 40; there is no
// vanilla behavior here to be faithful to either way.
func displayIOErrorTitle(err error) string {
	msg := err.Error()
	if len(msg) > 40 {
		msg = msg[:40]
	}
	return "Error: " + msg
}

func (e *Engine) DisplayIOError(err error) (DisplayIOError bool) {
	var (
		textWindow TTextWindowState
	)
	if err == nil {
		DisplayIOError = false
		return
	}
	DisplayIOError = true
	if e.Headless {
		// The one place a swallowed error would otherwise stop: a headless
		// save or load that fails has no window and no player to read it, so
		// it goes to the log and stays on the engine for a caller to inspect.
		e.LastIOError = err
		log.Printf("zzt: I/O error with no window to show it in: %v", err)
		return
	}
	textWindow.Title = displayIOErrorTitle(err)
	TextWindowInitState(&textWindow)
	TextWindowAppend(&textWindow, "OS Error:")
	TextWindowAppend(&textWindow, "")
	TextWindowAppend(&textWindow, "This may be caused by missing")
	TextWindowAppend(&textWindow, "ZZT files or a bad disk.  If")
	TextWindowAppend(&textWindow, "you are trying to save a game,")
	TextWindowAppend(&textWindow, "your disk may be full -- try")
	TextWindowAppend(&textWindow, "using a blank, formatted disk")
	TextWindowAppend(&textWindow, "for saving the game!")
	TextWindowDrawOpen(&textWindow)
	TextWindowSelect(&textWindow, false, false)
	TextWindowDrawClose(&textWindow)
	TextWindowFree(&textWindow)
	return
}

func (e *Engine) WorldUnload() {
	e.BoardClose()
}

// ErrWorldVersion is a world file this build is too old to read: its version
// word is neither -1 nor a board count (GAME.PAS:722).
var ErrWorldVersion = errors.New("you need a newer version of ZZT")

// ErrWorldCorrupt is a world file whose header lies about its own shape (a
// board count outside 0..MAX_BOARD, or a board whose bytes fail to decode -
// see validateWorldBoards). Vanilla has no such guard (GAME.PAS trusts the
// header unconditionally, since a bad file just crashes that one DOS
// session); this fork refuses instead, because the same file can otherwise
// panic a live multiplayer server goroutine outside any recover and take
// every room down with it, not just the one player who loaded it.
var ErrWorldCorrupt = errors.New("corrupt or truncated world file")

// worldReadFrom parses a world file into e.World. It is WorldLoad's byte
// reader, split out so that a caller which cannot show DisplayIOError's modal
// window gets an error back instead: the window ends in TextWindowSelect, which
// waits for a keypress, and a server goroutine holding a lock never gets one.
// progress, when non-nil, runs once per board.
func (e *Engine) worldReadFrom(f io.Reader, titleOnly bool, progress func()) error {
	if _, err := io.ReadFull(f, e.IoTmpBuf[:512]); err != nil {
		return err
	}

	ptr := e.IoTmpBuf[:]
	e.World.BoardCount = LoadInt16(ptr[:2])
	ptr = ptr[2:]

	if e.World.BoardCount < 0 {
		if e.World.BoardCount != -1 {
			return ErrWorldVersion
		} else {
			e.World.BoardCount = LoadInt16(ptr[:2])
			ptr = ptr[2:]
		}
	}

	if e.World.BoardCount < 0 || e.World.BoardCount > MAX_BOARD {
		return ErrWorldCorrupt
	}

	LoadWorldInfo(ptr[:SizeOfWorldInfo], &e.World.Info)

	pState := e.PlayerFor(0)
	pState.Health = e.World.Info.Health
	pState.Ammo = e.World.Info.Ammo
	pState.Gems = e.World.Info.Gems
	pState.Torches = e.World.Info.Torches
	pState.TorchTicks = e.World.Info.TorchTicks
	pState.EnergizerTicks = e.World.Info.EnergizerTicks
	pState.Score = e.World.Info.Score
	pState.Keys = e.World.Info.Keys
	pState.BoardTimeSec = e.World.Info.BoardTimeSec
	pState.BoardTimeHsec = e.World.Info.BoardTimeHsec

	if titleOnly {
		e.World.BoardCount = 0
		e.World.Info.CurrentBoard = 0
		e.World.Info.IsSave = true
	}

	for boardId := int16(0); boardId <= e.World.BoardCount; boardId++ {
		if progress != nil {
			progress()
		}

		lenBuf := make([]byte, 2)
		if _, err := io.ReadFull(f, lenBuf); err != nil {
			return err
		}
		e.World.BoardLen[boardId] = LoadInt16(lenBuf)
		// A length with the top bit set is a board of 32768 bytes or more.
		// GAME.PAS WorldLoad hands it to GetMem as an unsigned size, but no
		// board that large fits the 20000 bytes of IoTmpBuf BoardClose writes
		// through, so the file is refused as damaged.
		if e.World.BoardLen[boardId] < 0 {
			return ErrWorldCorrupt
		}

		e.World.BoardData[boardId] = make([]byte, e.World.BoardLen[boardId])
		if _, err := io.ReadFull(f, e.World.BoardData[boardId]); err != nil {
			return err
		}
	}
	return nil
}

// validateWorldBoards decodes every board in world once, under recover, and
// refuses the world when a board that play can reach is truncated or
// internally inconsistent (a lying RLE run count, or a StatCount past
// MAX_STAT). Room creation and board transfers on the multiplayer path open
// boards outside any per-tick recover, and a damaged board a player can walk
// into is better refused at load than served as a blank room.
//
// A damaged board that nothing leads to is tolerated: community worlds carry
// a stub of a few bytes after their last real board, and refusing the whole
// world over a board nobody can enter is the wrong trade. Reachable means the
// title board, the world's current board, or the target of a passage or an
// edge link on a board that does decode. BoardOpen gives a damaged board the
// blank fallback if something opens it all the same.
//
// It runs against a disposable scratch engine (newSnapshotEngine,
// snapshot.go), never the caller's live board, and reuses safeBoardOpen
// (editor_session.go), the same recover idiom the .BRD import path relies on.
func validateWorldBoards(world TWorld) error {
	scratch := newSnapshotEngine()
	scratch.World = world
	var damaged, reachable [MAX_BOARD + 1]bool
	reach := func(boardID int16) {
		if boardID >= 0 && boardID <= world.BoardCount {
			reachable[boardID] = true
		}
	}
	reach(0)
	reach(world.Info.CurrentBoard)
	anyDamaged := false
	for boardID := int16(0); boardID <= world.BoardCount; boardID++ {
		if !safeBoardOpen(scratch, boardID) {
			damaged[boardID] = true
			anyDamaged = true
			continue
		}
		for _, neighbor := range scratch.Board.Info.NeighborBoards {
			reach(int16(neighbor))
		}
		for i := int16(0); i <= scratch.Board.StatCount; i++ {
			stat := &scratch.Board.Stats[i]
			if int16(stat.X) > BOARD_WIDTH+1 || int16(stat.Y) > BOARD_HEIGHT+1 {
				continue
			}
			if scratch.Board.Tiles[stat.X][stat.Y].Element == E_PASSAGE {
				reach(int16(stat.P3))
			}
		}
	}
	if !anyDamaged {
		return nil
	}
	for boardID := int16(0); boardID <= world.BoardCount; boardID++ {
		if damaged[boardID] && reachable[boardID] {
			return fmt.Errorf("%w: board %d", ErrWorldCorrupt, boardID)
		}
	}
	return nil
}

// boardStructuralError reports what BoardOpen decodes without complaint but
// panics later. The editor applies it to boards a client hands in
// (ImportBoard, UploadWorld); world loads do not, because seven community
// worlds carry one such tile, and refusing the whole world over it is the
// wrong trade. What it catches: an element byte above MAX_ELEMENT on a tile,
// which
// panics the first draw (TileToColorAndChar indexes ElementDefs), or under a
// stat, which panics when that stat moves off it; and a stat whose X/Y lies
// outside the tile array, which panics the first time anything reads its
// square. Vanilla read ElementDefs and the tile array unchecked and drew
// garbage or crashed. Only the playfield is checked: BoardOpen rewrites the
// edges itself.
func boardStructuralError(e *Engine) error {
	for x := int16(1); x <= BOARD_WIDTH; x++ {
		for y := int16(1); y <= BOARD_HEIGHT; y++ {
			if int16(e.Board.Tiles[x][y].Element) > MAX_ELEMENT {
				return fmt.Errorf("tile (%d,%d) has element %d", x, y, e.Board.Tiles[x][y].Element)
			}
		}
	}
	for i := int16(0); i <= e.Board.StatCount; i++ {
		stat := &e.Board.Stats[i]
		if int16(stat.X) > BOARD_WIDTH+1 || int16(stat.Y) > BOARD_HEIGHT+1 {
			return fmt.Errorf("stat %d is at (%d,%d), off the board", i, stat.X, stat.Y)
		}
		if int16(stat.Under.Element) > MAX_ELEMENT {
			return fmt.Errorf("stat %d stands on element %d", i, stat.Under.Element)
		}
	}
	return nil
}

// boardSerializedSize is the exact length BoardClose writes for the open
// board. It is the ZWD compiler's estimate less the one thing that
// estimate does not model: BoardClose stores a program once and writes every
// later stat whose Data is identical (an earlier stat from index 1 up) as a
// reference to it, so twenty objects sharing a program cost it once.
func boardSerializedSize(e *Engine) int {
	size := estimateZWDSerializedBoardSize(e)
	for ix := int16(0); ix <= e.Board.StatCount; ix++ {
		stat := &e.Board.Stats[ix]
		if stat.DataLen <= 0 {
			continue
		}
		for iy := int16(1); iy <= ix-1; iy++ {
			if e.Board.Stats[iy].Data == stat.Data {
				size -= int(stat.DataLen)
				break
			}
		}
	}
	return size
}

func (e *Engine) WorldLoad(filename, extension string, titleOnly bool) (WorldLoad bool) {
	var loadProgress int16
	SidebarAnimateLoading := func() {
		e.VideoWriteText(69, 5, ProgressAnimColors[loadProgress], ProgressAnimStrings[loadProgress])
		loadProgress = (loadProgress + 1) % 8
	}

	WorldLoad = false
	loadProgress = 0
	e.SidebarClearLine(4)
	e.SidebarClearLine(5)
	e.SidebarClearLine(5)
	e.VideoWriteText(62, 5, 0x1F, "Loading.....")

	f, err := os.Open(filename + extension)
	if e.DisplayIOError(err) {
		return
	}
	defer f.Close()

	e.WorldUnload()
	if err := e.worldReadFrom(f, titleOnly, SidebarAnimateLoading); err != nil {
		if errors.Is(err, ErrWorldVersion) {
			e.VideoWriteText(63, 5, 0x1E, "You need a newer")
			e.VideoWriteText(63, 6, 0x1E, " version of ZZT!")
			return
		}
		if errors.Is(err, ErrWorldCorrupt) {
			e.VideoWriteText(63, 5, 0x1E, "This world is damaged")
			e.VideoWriteText(63, 6, 0x1E, "  and cannot be read.")
			return
		}
		e.DisplayIOError(err)
		return
	}
	if err := validateWorldBoards(e.World); err != nil {
		e.VideoWriteText(63, 5, 0x1E, "This world is damaged")
		e.VideoWriteText(63, 6, 0x1E, "  and cannot be read.")
		return
	}

	e.BoardOpen(e.World.Info.CurrentBoard)
	e.LoadedGameFileName = filename
	WorldLoad = true
	e.HighScoresLoad()
	e.SidebarClearLine(5)

	return
}

// worldWriteTo writes e.World in ZZT's on-disk format (GAME.PAS:771-801). Like
// worldReadFrom it exists so a non-interactive caller gets an error rather than
// DisplayIOError's blocking window. It expects World.Info to already carry the
// player stats the file should record; WorldSave copies them in below.
func (e *Engine) worldWriteTo(f io.Writer) error {
	ptr := e.IoTmpBuf[:]
	// GAME.PAS:780 is FillChar(IoTmpBuf^, WORLD_FILE_HEADER_SIZE, 0). The
	// machine conversion wrote `ptr[0] = 0` 512 times, which left the tail of
	// BoardClose's scratch buffer in the header padding of every saved file.
	for i := 0; i < 512; i++ {
		ptr[i] = 0
	}
	StoreInt16(ptr[:2], -1)
	ptr = ptr[2:]
	StoreInt16(ptr[:2], e.World.BoardCount)
	ptr = ptr[2:]
	StoreWorldInfo(ptr[:SizeOfWorldInfo], &e.World.Info)

	if _, err := f.Write(e.IoTmpBuf[:512]); err != nil {
		return err
	}

	for i := int16(0); i <= e.World.BoardCount; i++ {
		lenBuf := make([]byte, 2)
		StoreInt16(lenBuf, e.World.BoardLen[i])
		if _, err := f.Write(lenBuf); err != nil {
			return err
		}

		if _, err := f.Write(e.World.BoardData[i]); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) WorldSave(filename, extension string) {
	e.BoardClose()
	defer func() {
		e.BoardOpen(e.World.Info.CurrentBoard)
		e.SidebarClearLine(5)
	}()

	e.VideoWriteText(63, 5, 0x1F, "Saving...")

	f, err := os.Create(filename + extension)
	if e.DisplayIOError(err) {
		return
	}
	defer f.Close()

	pState := e.PlayerFor(0)
	e.World.Info.Health = pState.Health
	e.World.Info.Ammo = pState.Ammo
	e.World.Info.Gems = pState.Gems
	e.World.Info.Torches = pState.Torches
	e.World.Info.TorchTicks = pState.TorchTicks
	e.World.Info.EnergizerTicks = pState.EnergizerTicks
	e.World.Info.Score = pState.Score
	e.World.Info.Keys = pState.Keys
	e.World.Info.BoardTimeSec = pState.BoardTimeSec
	e.World.Info.BoardTimeHsec = pState.BoardTimeHsec

	e.DisplayIOError(e.worldWriteTo(f))
}

func (e *Engine) GameWorldSave(prompt string, filename *string, extension string) {
	var newFilename string
	newFilename = *filename
	e.SidebarPromptString(prompt, extension, &newFilename, PROMPT_ALPHANUM)
	if e.InputKeyPressed != KEY_ESCAPE && Length(newFilename) != 0 {
		*filename = newFilename
		if extension == ".ZZT" {
			e.World.Info.Name = *filename
		}
		e.WorldSave(*filename, extension)
	}
}

func (e *Engine) GameWorldLoad(extension string) (GameWorldLoad bool) {
	var (
		textWindow TTextWindowState
		entryName  string
		i          int16
	)

	TextWindowInitState(&textWindow)
	if extension == ".ZZT" {
		textWindow.Title = "ZZT Worlds"
	} else {
		textWindow.Title = "Saved Games"
	}
	GameWorldLoad = false
	textWindow.Selectable = true

	matches, err := filepath.Glob("*" + extension)
	if err == nil {
		for _, match := range matches {
			entryName = match[:len(match)-4]
			for i = 1; i <= e.WorldFileDescCount; i++ {
				if entryName == e.WorldFileDescKeys[i-1] {
					entryName = e.WorldFileDescValues[i-1]
				}
			}
			TextWindowAppend(&textWindow, entryName)
		}
	}

	TextWindowAppend(&textWindow, "Exit")
	TextWindowDrawOpen(&textWindow)
	TextWindowSelect(&textWindow, false, false)
	TextWindowDrawClose(&textWindow)

	if textWindow.LinePos < textWindow.LineCount && !TextWindowRejected {
		entryName = textWindow.Lines[textWindow.LinePos-1]
		if Pos(' ', entryName) != 0 {
			entryName = Copy(entryName, 1, Pos(' ', entryName)-1)
		}
		GameWorldLoad = e.WorldLoad(entryName, extension, false)
		e.TransitionDrawToFill('\xdb', 0x44)
	}

	return
}

// HighScoresAdd offers statId's score to this engine's list. GAME.PAS:1598
// passes World.Info.Score, the single player's; the score now belongs to a
// player, so the caller names one.
//
// Note the list itself is per-Engine, and RoomManager runs one Engine per
// board. A room engine's list is therefore empty, and this would rank every
// score first. The server keeps the real, world-wide list on the RoomManager
// and never calls this; it is the terminal's path.
func (e *Engine) HighScoresAdd(statId int16) {
	score := e.PlayerFor(statId).Score
	var listPos int16
	listPos = 1
	for listPos <= 30 && score < e.HighScoreList[listPos-1].Score {
		listPos++
	}
	if listPos <= 30 && score > 0 {
		e.Events = append(e.Events, HighScoreEntryEvent{
			StatId:  statId,
			Score:   score,
			ListPos: listPos,
		})
	}
}

func (e *Engine) HighScoresLoad() {
	f, err := os.Open(e.World.Info.Name + ".HI")
	if err == nil {
		buf := make([]byte, SizeOfHighScoreList)
		_, err = f.Read(buf)
		if err == nil {
			LoadHighScoreList(buf, e.HighScoreList[:])
		}
		f.Close()
	}
	if err != nil {
		for i := 0; i < HIGH_SCORE_COUNT; i++ {
			e.HighScoreList[i].Name = ""
			e.HighScoreList[i].Score = -1
		}
	}
}

func (e *Engine) HighScoresSave() {
	f, err := os.Create(e.World.Info.Name + ".HI")
	if err != nil {
		e.DisplayIOError(err)
		return
	}
	buf := make([]byte, SizeOfHighScoreList)
	StoreHighScoreList(buf, e.HighScoreList[:])
	_, err = f.Write(buf)
	if err != nil {
		e.DisplayIOError(err)
		return
	}
	f.Close()
}

func (e *Engine) HighScoresInitTextWindow(state *TTextWindowState) {
	TextWindowInitState(state)
	TextWindowAppend(state, "Score  Name")
	TextWindowAppend(state, "-----  ----------------------------------")
	for i := 0; i < HIGH_SCORE_COUNT; i++ {
		if Length(e.HighScoreList[i].Name) != 0 {
			scoreStr := StrWidth(e.HighScoreList[i].Score, 5)
			TextWindowAppend(state, scoreStr+"  "+e.HighScoreList[i].Name)
		}
	}
}

func (e *Engine) HighScoresDisplay(linePos int16) {
	var state TTextWindowState
	state.LinePos = linePos
	e.HighScoresInitTextWindow(&state)
	if state.LineCount > 2 {
		state.Title = "High scores for " + e.World.Info.Name
		TextWindowDrawOpen(&state)
		TextWindowSelect(&state, false, true)
		TextWindowDrawClose(&state)
	}
	TextWindowFree(&state)
}

func (e *Engine) CopyStatDataToTextWindow(statId int16, state *TTextWindowState) {
	stat := &e.Board.Stats[statId]
	TextWindowInitState(state)

	var dataBuf []byte
	for i := 0; i < int(stat.DataLen); i++ {
		dataChr := stat.Data[i]
		if dataChr == KEY_ENTER {
			TextWindowAppend(state, string(dataBuf))
			dataBuf = dataBuf[:0]
		} else {
			dataBuf = append(dataBuf, dataChr)
		}
	}
}

func (e *Engine) AddStat(tx, ty int16, element byte, color, tcycle int16, template TStat) {
	if e.Board.StatCount < MAX_STAT {
		e.Board.StatCount++
		e.Board.Stats[e.Board.StatCount] = template
		e.StatIdentity[e.Board.StatCount] = e.newStatIdentity()
		stat := &e.Board.Stats[e.Board.StatCount]
		stat.X = byte(tx)
		stat.Y = byte(ty)
		stat.Cycle = tcycle
		stat.Under = e.Board.Tiles[tx][ty]
		stat.DataPos = 0
		if template.Data != "" {
			e.Board.Stats[e.Board.StatCount].Data = template.Data
		}
		if ElementDefs[e.Board.Tiles[tx][ty].Element].PlaceableOnTop {
			e.Board.Tiles[tx][ty].Color = byte(color&0x0F + int16(e.Board.Tiles[tx][ty].Color)&0x70)
		} else {
			e.Board.Tiles[tx][ty].Color = byte(color)
		}
		e.Board.Tiles[tx][ty].Element = element
		if ty > 0 {
			e.BoardDrawTile(tx, ty)
		}
	}
}

func (e *Engine) RemoveStat(statId int16) {
	var i int16
	stat := &e.Board.Stats[statId]
	if stat.DataLen != 0 {
		for i = 1; i <= e.Board.StatCount; i++ {
			if e.Board.Stats[i].Data == stat.Data && i != statId {
				goto StatDataInUse
			}
		}
		// ZZT-QUIRK: GAME.PAS:938 frees the program and leaves the pointer
		// and DataLen in the slot. A stat removed by its own program is
		// still executing it, and vanilla goes on reading the freed text for
		// the rest of the tick; the text stays readable here for the same
		// reason. When the removed stat is not the last, the slot is
		// overwritten by the stat above it, as in vanilla.
	}
StatDataInUse:
	if statId < e.CurrentStatTicked {
		e.CurrentStatTicked--
	}

	e.Board.Tiles[stat.X][stat.Y] = stat.Under
	if stat.Y > 0 {
		e.BoardDrawTile(int16(stat.X), int16(stat.Y))
	}
	for i = 1; i <= e.Board.StatCount; i++ {
		if e.Board.Stats[i].Follower >= statId {
			if e.Board.Stats[i].Follower == statId {
				e.Board.Stats[i].Follower = -1
			} else {
				e.Board.Stats[i].Follower--
			}
		}
		if e.Board.Stats[i].Leader >= statId {
			if e.Board.Stats[i].Leader == statId {
				e.Board.Stats[i].Leader = -1
			} else {
				e.Board.Stats[i].Leader--
			}
		}
	}
	e.reindexScrollAudienceAfterStatRemoval(statId)
	e.reindexShotOwnersAfterStatRemoval(statId)
	e.reindexStatIdentityAfterStatRemoval(statId)
	for i = statId + 1; i <= e.Board.StatCount; i++ {
		e.Board.Stats[i-1] = e.Board.Stats[i]
	}
	e.Board.StatCount--
	e.reindexPlayersAfterStatRemoval(statId)
}

// SetScrollAudience records the player whose touch will cause objectStatId to
// show a scroll. Stored as statId+1 so the zero value means "nobody".
func (e *Engine) SetScrollAudience(objectStatId, playerStatId int16) {
	if objectStatId < 0 || int(objectStatId) >= len(e.ScrollAudience) {
		return
	}
	if playerStatId < 0 || e.Board.Tiles[e.Board.Stats[playerStatId].X][e.Board.Stats[playerStatId].Y].Element != E_PLAYER {
		e.ScrollAudience[objectStatId] = 0
		return
	}
	e.ScrollAudience[objectStatId] = playerStatId + 1
}

// TakeScrollAudience consumes the recorded audience, returning -1 if unknown
// (an object that opens a scroll from its own code rather than a touch).
func (e *Engine) TakeScrollAudience(objectStatId int16) int16 {
	if objectStatId < 0 || int(objectStatId) >= len(e.ScrollAudience) {
		return -1
	}
	audience := e.ScrollAudience[objectStatId]
	e.ScrollAudience[objectStatId] = 0
	if audience == 0 {
		return -1
	}
	return audience - 1
}

// reindexScrollAudienceAfterStatRemoval keeps ScrollAudience aligned with the
// stat array: its keys shift down like Stats, and its values are player stat
// ids that shift the same way (mirrors the Follower/Leader fixup above). Must
// run before the Stats shift, while StatCount still holds the old value.
func (e *Engine) reindexScrollAudienceAfterStatRemoval(statId int16) {
	for i := int16(0); i <= e.Board.StatCount; i++ {
		if e.ScrollAudience[i] == 0 {
			continue
		}
		audience := e.ScrollAudience[i] - 1
		if audience == statId {
			e.ScrollAudience[i] = 0
		} else if audience > statId {
			e.ScrollAudience[i] = audience // (audience-1)+1
		}
	}
	for i := statId + 1; i <= e.Board.StatCount; i++ {
		e.ScrollAudience[i-1] = e.ScrollAudience[i]
	}
	e.ScrollAudience[e.Board.StatCount] = 0
}

// reindexShotOwnersAfterStatRemoval keeps each player bullet's owner (P1 =
// owner statId + SHOT_SOURCE_PLAYER_BASE, set by ElementPlayerTick) pointing
// at the same player when RemoveStat shifts ids, the way Follower/Leader are
// fixed up above. A bullet whose owner is the stat being removed (a player
// leaving the board) becomes SHOT_SOURCE_PLAYER_ORPHAN. Gated on the E_BULLET
// tile because P1 means something else on every other element; stars are only
// ever fired by enemies. Vanilla stored SHOT_SOURCE_PLAYER (0) for its one
// player and had nothing to reindex; for owner stat 0, which nothing below
// can shift, this never changes a value. Must run before the Stats
// shift, while StatCount still holds the old value.
func (e *Engine) reindexShotOwnersAfterStatRemoval(statId int16) {
	for i := int16(0); i <= e.Board.StatCount; i++ {
		if i == statId {
			continue
		}
		st := &e.Board.Stats[i]
		if e.Board.Tiles[st.X][st.Y].Element != E_BULLET ||
			int16(st.P1) < SHOT_SOURCE_PLAYER_BASE || st.P1 == SHOT_SOURCE_PLAYER_ORPHAN {
			continue
		}
		owner := int16(st.P1) - SHOT_SOURCE_PLAYER_BASE
		if owner == statId {
			st.P1 = SHOT_SOURCE_PLAYER_ORPHAN
		} else if owner > statId {
			st.P1--
		}
	}
}

func (e *Engine) reindexPlayersAfterStatRemoval(statId int16) {
	if len(e.Players) == 0 {
		return
	}
	players := make(map[int16]*PlayerState, len(e.Players))
	for playerStatId, pState := range e.Players {
		if playerStatId < statId {
			players[playerStatId] = pState
		} else if playerStatId > statId {
			players[playerStatId-1] = pState
		}
	}
	e.Players = players
}

// statIdOfPlayer returns the stat index pState currently occupies, or -1.
// RemoveStat shifts every higher stat down one index and
// reindexPlayersAfterStatRemoval moves the same *PlayerState with it, so the
// pointer is the player's identity across a removal while its index is
// not. Matches by pointer, never key presence: BoardAttack's PlayerFor
// can leave entries for non-player attackers. Scans in index order, not map
// order, so the result cannot depend on iteration.
func (e *Engine) statIdOfPlayer(pState *PlayerState) int16 {
	for i := int16(0); i <= e.Board.StatCount; i++ {
		if e.Players[i] == pState {
			return i
		}
	}
	return -1
}

func (e *Engine) GetStatIdAt(x, y int16) (GetStatIdAt int16) {
	var i int16
	i = -1
	for {
		i++
		if int16(e.Board.Stats[i].X) == x && int16(e.Board.Stats[i].Y) == y || i > e.Board.StatCount {
			break
		}
	}
	if i > e.Board.StatCount {
		GetStatIdAt = -1
	} else {
		GetStatIdAt = i
	}
	return
}

func (e *Engine) BoardPrepareTileForPlacement(x, y int16) (BoardPrepareTileForPlacement bool) {
	var (
		statId int16
		result bool
	)
	statId = e.GetStatIdAt(x, y)
	if statId > 0 {
		e.RemoveStat(statId)
		result = true
	} else if statId < 0 {
		if !ElementDefs[e.Board.Tiles[x][y].Element].PlaceableOnTop {
			e.Board.Tiles[x][y].Element = E_EMPTY
		}
		result = true
	} else {
		result = false
	}

	e.BoardDrawTile(x, y)
	BoardPrepareTileForPlacement = result
	return
}

func (e *Engine) MoveStat(statId int16, newX, newY int16) {
	var (
		iUnder     TTile
		ix, iy     int16
		oldX, oldY int16
	)
	stat := &e.Board.Stats[statId]
	iUnder = e.Board.Stats[statId].Under
	e.Board.Stats[statId].Under = e.Board.Tiles[newX][newY]
	if e.Board.Tiles[stat.X][stat.Y].Element == E_PLAYER {
		e.Board.Tiles[newX][newY].Color = e.Board.Tiles[stat.X][stat.Y].Color
	} else if e.Board.Tiles[newX][newY].Element == E_EMPTY {
		e.Board.Tiles[newX][newY].Color = byte(int16(e.Board.Tiles[stat.X][stat.Y].Color) & 0x0F)
	} else {
		e.Board.Tiles[newX][newY].Color = byte(int16(e.Board.Tiles[stat.X][stat.Y].Color)&0x0F + int16(e.Board.Tiles[newX][newY].Color)&0x70)
	}

	e.Board.Tiles[newX][newY].Element = e.Board.Tiles[stat.X][stat.Y].Element
	e.Board.Tiles[stat.X][stat.Y] = iUnder
	oldX = int16(stat.X)
	oldY = int16(stat.Y)
	stat.X = byte(newX)
	stat.Y = byte(newY)
	e.recordWorldEvent(WorldEventMove, e.StatIdentity[statId], e.Board.Tiles[newX][newY].Element, oldX, oldY, newX, newY)
	e.BoardDrawTile(int16(stat.X), int16(stat.Y))
	e.BoardDrawTile(oldX, oldY)
	if e.Board.Info.IsDark && e.Board.Tiles[stat.X][stat.Y].Element == E_PLAYER && e.PlayerFor(statId).TorchTicks > 0 {
		if Sqr(oldX-int16(stat.X))+Sqr(oldY-int16(stat.Y)) == 1 {
			for ix = int16(stat.X) - TORCH_DX - 3; ix <= int16(stat.X)+TORCH_DX+3; ix++ {
				if ix >= 1 && ix <= BOARD_WIDTH {
					for iy = int16(stat.Y) - TORCH_DY - 3; iy <= int16(stat.Y)+TORCH_DY+3; iy++ {
						if iy >= 1 && iy <= BOARD_HEIGHT {
							if Sqr(ix-oldX)+Sqr(iy-oldY)*2 < TORCH_DIST_SQR != (Sqr(ix-newX)+Sqr(iy-newY)*2 < TORCH_DIST_SQR) {
								e.BoardDrawTile(ix, iy)
							}
						}
					}
				}
			}
		} else {
			e.DrawPlayerSurroundings(oldX, oldY, 0)
			e.DrawPlayerSurroundings(int16(stat.X), int16(stat.Y), 0)
		}
	}
}

func (e *Engine) PopupPromptString(question string, buffer *string) {
	var x, y int16
	e.VideoWriteText(3, 18, 0x4F, TextWindowStrTop)
	e.VideoWriteText(3, 19, 0x4F, TextWindowStrText)
	e.VideoWriteText(3, 20, 0x4F, TextWindowStrSep)
	e.VideoWriteText(3, 21, 0x4F, TextWindowStrText)
	e.VideoWriteText(3, 22, 0x4F, TextWindowStrText)
	e.VideoWriteText(3, 23, 0x4F, TextWindowStrBottom)
	e.VideoWriteText(4+(TextWindowWidth-Length(question))/2, 19, 0x4F, question)
	*buffer = ""
	e.PromptString(10, 22, 0x4F, 0x4E, TextWindowWidth-16, PROMPT_ANY, buffer)
	for y = 18; y <= 23; y++ {
		for x = 3; x <= TextWindowWidth+3; x++ {
			e.BoardDrawTile(x+1, y+1)
		}
	}
}

func Signum(val int16) (Signum int16) {
	if val > 0 {
		Signum = 1
	} else if val < 0 {
		Signum = -1
	} else {
		Signum = 0
	}
	return
}

func Difference(a, b int16) (Difference int16) {
	if a-b >= 0 {
		Difference = a - b
	} else {
		Difference = b - a
	}
	return
}

func (e *Engine) GameUpdateSidebar() {
	var (
		numStr string
		i      int16
	)
	if e.GameStateElement == E_PLAYER {
		pState := e.PlayerFor(0)
		if e.Board.Info.TimeLimitSec > 0 {
			e.VideoWriteText(64, 6, 0x1E, "   Time:")
			numStr = Str(e.Board.Info.TimeLimitSec - pState.BoardTimeSec)
			e.VideoWriteText(72, 6, 0x1E, numStr+" ")
		} else {
			e.SidebarClearLine(6)
		}
		if pState.Health < 0 {
			pState.Health = 0
		}
		numStr = Str(pState.Health)
		e.VideoWriteText(72, 7, 0x1E, numStr+" ")
		numStr = Str(pState.Ammo)
		e.VideoWriteText(72, 8, 0x1E, numStr+"  ")
		numStr = Str(pState.Torches)
		e.VideoWriteText(72, 9, 0x1E, numStr+" ")
		numStr = Str(pState.Gems)
		e.VideoWriteText(72, 10, 0x1E, numStr+" ")
		numStr = Str(pState.Score)
		e.VideoWriteText(72, 11, 0x1E, numStr+" ")
		if pState.TorchTicks == 0 {
			e.VideoWriteText(75, 9, 0x16, "    ")
		} else {
			for i = 2; i <= 5; i++ {
				if i <= pState.TorchTicks*5/TORCH_DURATION {
					e.VideoWriteText(73+i, 9, 0x16, "\xb1")
				} else {
					e.VideoWriteText(73+i, 9, 0x16, "\xb0")
				}
			}
		}
		for i = 1; i <= 7; i++ {
			if pState.Keys[i-1] {
				e.VideoWriteText(71+i, 12, byte(0x18+i), string([]byte{ElementDefs[E_KEY].Character}))
			} else {
				e.VideoWriteText(71+i, 12, 0x1F, " ")
			}
		}
		if e.PlayerFor(0).SoundEnabled {
			e.VideoWriteText(65, 15, 0x1F, " Be quiet")
		} else {
			e.VideoWriteText(65, 15, 0x1F, " Be noisy")
		}
	}
}

// SubmitDebugCommand queues a reply to a DebugPromptEvent. It is applied at the
// top of the next GameStepWithInputs, never mid-tick.
func (e *Engine) SubmitDebugCommand(statId int16, text string) {
	e.pendingInputMu.Lock()
	defer e.pendingInputMu.Unlock()
	e.PendingDebugCommands = append(e.PendingDebugCommands, PendingDebugCommand{StatId: statId, Text: text})
}

// SubmitSaveFilename answers a SavePromptEvent. An empty name cancels or
// refuses the save. Applied at the top of the next GameStepWithInputs.
//
// This is the TERMINAL's save path: it writes name+".SAV" straight to the
// process working directory, and it writes this engine's world - on a server
// that is one room's board with every other room stale. The server never calls
// it. Browser saves go through RoomManager.SaveSnapshot, which snapshots every
// room and sanitizes the client's filename.
func (e *Engine) SubmitSaveFilename(statId int16, name string) {
	e.pendingInputMu.Lock()
	defer e.pendingInputMu.Unlock()
	e.PendingSaveFilenames = append(e.PendingSaveFilenames, PendingSaveFilename{StatId: statId, Name: name})
}

// SubmitQuitReply answers a QuitPromptEvent for one player. Applied at the top
// of the next GameStepWithInputs. A false reply is a no-op, as declining the
// prompt is in vanilla.
func (e *Engine) SubmitQuitReply(statId int16, quit bool) {
	e.pendingInputMu.Lock()
	defer e.pendingInputMu.Unlock()
	e.PendingQuitReplies = append(e.PendingQuitReplies, PendingQuitReply{StatId: statId, Quit: quit})
}

func (e *Engine) DisplayMessage(time int16, message string) {
	if e.GetStatIdAt(0, 0) != -1 {
		e.RemoveStat(e.GetStatIdAt(0, 0))
		e.BoardDrawBorder()
	}
	if Length(message) != 0 {
		e.AddStat(0, 0, E_MESSAGE_TIMER, 0, 1, StatTemplateDefault)
		e.Board.Stats[e.Board.StatCount].P2 = byte(time / (e.TickTimeDuration + 1))
		e.Board.Info.Message = message
	}
}

// killPlayer starts statId's death: score penalty (floored at 0), a
// DeathEvent, and the respawn countdown that places them back at their entry
// point after RESPAWN_TICKS (ElementPlayerTick). Callers are responsible for
// zeroing Health and calling GameUpdateSidebar first, and for guarding on
// Health > 0 so a player already dying is not killed twice.
//
// Shared by DamageStat's health-reaches-zero branch and #endgame (oop.go
// ENDGAME), which forces death directly rather than through health
// subtraction. Both routes go through mp-respawn (PARITY.md §4) - this fork's
// replacement for vanilla's single-player game-over - rather than each
// inventing its own ending.
func (e *Engine) killPlayer(statId int16) {
	pState := e.PlayerFor(statId)
	e.SoundQueue(5, " \x03#\x03'\x030\x03'\x03*\x032\x037\x035\x038\x03@\x03E\x03\x10\n")
	if pState.Score >= RESPAWN_SCORE_PENALTY {
		pState.Score -= RESPAWN_SCORE_PENALTY
	} else {
		pState.Score = 0
	}
	pState.RespawnTicks = RESPAWN_TICKS
	e.Events = append(e.Events, DeathEvent{StatId: statId})
}

func (e *Engine) DamageStat(attackerStatId int16) {
	var oldX, oldY int16
	stat := &e.Board.Stats[attackerStatId]
	if e.Board.Tiles[stat.X][stat.Y].Element == E_PLAYER {
		prevActingPlayerStatId := e.ActingPlayerStatId
		e.ActingPlayerStatId = attackerStatId
		defer func() { e.ActingPlayerStatId = prevActingPlayerStatId }()

		pState := e.PlayerFor(attackerStatId)
		if pState.Health > 0 {
			pState.Health -= 10
			e.GameUpdateSidebar()
			e.DisplayMessage(100, "Ouch!")
			e.Board.Tiles[stat.X][stat.Y].Color = byte(0x70 + int16(ElementDefs[E_PLAYER].Color)%0x10)
			if pState.Health > 0 {
				pState.BoardTimeSec = 0
				if e.Board.Info.ReenterWhenZapped {
					e.SoundQueue(4, " \x01#\x01'\x010\x01\x10\x01")
					oldX = int16(stat.X)
					oldY = int16(stat.Y)
					e.Board.Tiles[oldX][oldY].Element = E_EMPTY
					e.BoardDrawTile(oldX, oldY)
					// Per-player entry square, not Board.Info.StartPlayerX/Y. On
					// the server that board-global pair is the world file's stale
					// value, because RoomManager never calls BoardEnter - and on
					// TOWN board 19 ("The Mixer") it is (30,25), an E_NORMAL wall.
					reX, reY := e.ReenterPoint(attackerStatId)
					// Another stat may be standing on that entry square - a second
					// player who entered there, or a monster that wandered onto it.
					// Stamping E_PLAYER over it orphans that stat: GameStepWithInputs
					// dispatches tick procs by tile element, so the loser of the square
					// starts ticking as a player. Push the arriving player to open ground
					// instead; the incumbent never moves. Terrain (forest, a wall) holds
					// no stat and is still landed on and saved into Under.
					//
					// The old tile was cleared above, so it is itself an open square: a
					// player with nowhere else to go re-enters in place, never overlapping.
					if _, held := e.StatAt(reX, reY, attackerStatId); held {
						if x, y, ok := e.FindPlacement(reX, reY, attackerStatId); ok {
							reX, reY = x, y
						} else {
							reX, reY = oldX, oldY
						}
					}
					moved := reX != oldX || reY != oldY
					stat.X = byte(reX)
					stat.Y = byte(reY)
					// DEVIATION: vanilla (GAME.PAS:1163) leaves the destination
					// tile as-is here and lets GamePlayLoop's pause branch redraw
					// the player, restoring E_PLAYER only on unpause. That branch
					// is terminal-only, so headless the player's tile stayed
					// E_EMPTY forever - and because GameStepWithInputs dispatches
					// tick procs by tile element, the player stopped ticking:
					// invisible and uncontrollable. Restore the tile immediately.
					// The room keeps running for other players, so a re-entering
					// player must be solid again at once, not on unpause.
					//
					// Save what was at the start square into Under, the way
					// MoveStat does, so re-entering cannot permanently destroy it.
					// MoveStat itself is wrong here: it would copy the 0x70 damage
					// flash colour set above onto the destination tile.
					//
					// Only when the player actually moved: a player who re-entered in
					// place is still standing on whatever Under already held, and the
					// tile below them now reads E_EMPTY only because we cleared it.
					if moved {
						stat.Under = e.Board.Tiles[reX][reY]
					}
					e.Board.Tiles[stat.X][stat.Y].Element = E_PLAYER
					e.Board.Tiles[stat.X][stat.Y].Color = ElementDefs[E_PLAYER].Color
					e.BoardDrawTile(int16(stat.X), int16(stat.Y))
					e.DrawPlayerSurroundings(oldX, oldY, 0)
					e.DrawPlayerSurroundings(int16(stat.X), int16(stat.Y), 0)
					pState.Paused = true
					e.Events = append(e.Events, PauseEvent{StatId: attackerStatId, Paused: true})
				}
				e.SoundQueue(4, "\x10\x01 \x01\x13\x01#\x01")
			} else {
				// Health reached 0: start respawn countdown instead of game-over.
				e.killPlayer(attackerStatId)
			}
		}
	} else {
		switch e.Board.Tiles[stat.X][stat.Y].Element {
		case E_BULLET:
			e.SoundQueue(3, " \x01")
		case E_OBJECT:
		default:
			e.SoundQueue(3, "@\x01\x10\x01P\x010\x01")
		}
		e.RemoveStat(attackerStatId)
	}
}

func (e *Engine) BoardDamageTile(x, y int16) {
	var statId int16
	// A player is hurt here, not destroyed: DamageStat never removes one.
	if element := e.Board.Tiles[x][y].Element; element != E_PLAYER {
		e.recordWorldEvent(WorldEventDestroy, e.identityAt(x, y), element, x, y, x, y)
	}
	statId = e.GetStatIdAt(x, y)
	if statId != -1 {
		e.DamageStat(statId)
	} else {
		e.Board.Tiles[x][y].Element = E_EMPTY
		e.BoardDrawTile(x, y)
	}
}

func (e *Engine) BoardAttack(attackerStatId int16, x, y int16) {
	attackerStat := &e.Board.Stats[attackerStatId]
	isPlayerAttacker := e.Board.Tiles[attackerStat.X][attackerStat.Y].Element == E_PLAYER
	pState := e.PlayerFor(attackerStatId)
	if isPlayerAttacker && pState.EnergizerTicks > 0 {
		pState.Score = ElementDefs[e.Board.Tiles[x][y].Element].ScoreValue + pState.Score
		e.GameUpdateSidebar()
	} else {
		e.DamageStat(attackerStatId)
	}
	// GAME.PAS:1233 tests `attackerStatId > 0`, which in vanilla means "not
	// the player": stat 0 was always the player, and every other attacker was
	// just removed by DamageStat, so the cycle index steps back over it. Here
	// other players sit above 0 and DamageStat never removes a player, so the
	// vanilla test would make a player at index > 0 tick twice in one cycle.
	// Gate on the player tile instead; for stat 0 this is identical.
	if attackerStatId > 0 && !isPlayerAttacker && attackerStatId <= e.CurrentStatTicked {
		e.CurrentStatTicked--
	}
	defenderStatId := e.GetStatIdAt(x, y)
	if e.Board.Tiles[x][y].Element == E_PLAYER && defenderStatId != -1 && e.PlayerFor(defenderStatId).EnergizerTicks > 0 {
		e.PlayerFor(defenderStatId).Score = ElementDefs[e.Board.Tiles[e.Board.Stats[attackerStatId].X][e.Board.Stats[attackerStatId].Y].Element].ScoreValue + e.PlayerFor(defenderStatId).Score
		e.GameUpdateSidebar()
	} else {
		e.BoardDamageTile(x, y)
		e.SoundQueue(2, "\x10\x01")
	}
}

func (e *Engine) BoardShoot(element byte, tx, ty, deltaX, deltaY int16, source int16) (BoardShoot bool) {
	if ElementDefs[e.Board.Tiles[tx+deltaX][ty+deltaY].Element].Walkable || e.Board.Tiles[tx+deltaX][ty+deltaY].Element == E_WATER {
		e.AddStat(tx+deltaX, ty+deltaY, element, int16(ElementDefs[element].Color), 1, StatTemplateDefault)
		stat := &e.Board.Stats[e.Board.StatCount]
		stat.P1 = byte(source)
		stat.StepX = deltaX
		stat.StepY = deltaY
		stat.P2 = 100
		e.recordWorldEvent(WorldEventShoot, e.StatIdentity[e.Board.StatCount], element, tx, ty, tx+deltaX, ty+deltaY)
		BoardShoot = true
	} else if e.Board.Tiles[tx+deltaX][ty+deltaY].Element == E_BREAKABLE || ElementDefs[e.Board.Tiles[tx+deltaX][ty+deltaY].Element].Destructible && (e.Board.Tiles[tx+deltaX][ty+deltaY].Element == E_PLAYER || source >= SHOT_SOURCE_PLAYER_BASE) && e.pointBlankEnergizerTicks(tx+deltaX, ty+deltaY) <= 0 {
		// The ownership term is GAME.PAS:1246's
		// `((Element = E_PLAYER) = Boolean(source))`. `source` is 0 for a player
		// shot and 1 for an enemy one, so `Boolean(source)` reads "the shooter is
		// an enemy": an enemy shot damages the player, a player shot damages
		// anything BUT a player. Translating it as
		// `== (source >= SHOT_SOURCE_PLAYER_BASE)`, "the shooter is a player",
		// is its negation and inverts every point-blank outcome (a player cannot
		// shoot an adjacent monster, a monster cannot shoot the player, and an
		// enemy shot damages whatever creature it lands on, which makes a tiger
		// in the player's own row destroy itself with its own Signum(0) vertical
		// shot).
		//
		// The form here is BulletTick's (elements.go, ELEMENTS.PAS
		// ElementBulletTick: `(Element = E_PLAYER) or (P1 = 0)`), which is
		// vanilla's rule PLUS the one case vanilla's exclusive test rejects:
		// a player-owned shot at a player. That case cannot arise in single
		// player - the fork's own player is never on the square it shoots into -
		// so single-player parity is exact; in multiplayer it is deviation
		// `friendly-fire-policy`, gated immediately below exactly as a bullet in
		// flight is.
		//
		// A player point-blanking a player follows the same no-PvP ownership
		// rule as BulletTick: no damage without FriendlyFire, and a player
		// never point-blanks themselves.
		if e.Board.Tiles[tx+deltaX][ty+deltaY].Element == E_PLAYER && source >= SHOT_SOURCE_PLAYER_BASE {
			targetStatId, _ := e.StatAt(tx+deltaX, ty+deltaY, -1)
			ownerStatId := source - SHOT_SOURCE_PLAYER_BASE
			if !e.FriendlyFire || targetStatId == ownerStatId {
				return false
			}
		}
		e.BoardDamageTile(tx+deltaX, ty+deltaY)
		e.SoundQueue(2, "\x10\x01")
		BoardShoot = true
	} else {
		BoardShoot = false
	}

	return
}

// pointBlankEnergizerTicks returns the EnergizerTicks that gate a point-blank
// shot's damage in BoardShoot. Vanilla read the one player's
// World.Info.EnergizerTicks (GAME.PAS BoardShoot); the multiplayer
// generalization uses the energizer of the player standing on the target
// square, so an energized defender is protected regardless of shooter. Falls
// back to player 0 for non-player targets (single player: player 0 IS the
// target, so replay is unchanged).
func (e *Engine) pointBlankEnergizerTicks(x, y int16) int16 {
	if e.Board.Tiles[x][y].Element == E_PLAYER {
		if statId, ok := e.StatAt(x, y, -1); ok {
			return e.PlayerFor(statId).EnergizerTicks
		}
	}
	return e.PlayerFor(0).EnergizerTicks
}

func (e *Engine) CalcDirectionRnd(deltaX, deltaY *int16) {
	*deltaX = e.Random(3) - 1
	if *deltaX == 0 {
		*deltaY = e.Random(2)*2 - 1
	} else {
		*deltaY = 0
	}
}

func (e *Engine) CalcDirectionSeek(x, y int16, deltaX, deltaY *int16) {
	*deltaX = 0
	*deltaY = 0
	pId := e.NearestPlayer(x, y)
	target := &e.Board.Stats[pId]
	if e.Random(2) < 1 || int16(target.Y) == y {
		*deltaX = Signum(int16(target.X) - x)
	}
	if *deltaX == 0 {
		*deltaY = Signum(int16(target.Y) - y)
	}
	if e.PlayerFor(pId).EnergizerTicks > 0 {
		*deltaX = -*deltaX
		*deltaY = -*deltaY
	}
}

func (e *Engine) TransitionDrawBoardChange() {
	e.TransitionDrawToFill('\xdb', 0x05)
	e.TransitionDrawToBoard()
}

func (e *Engine) BoardEnter(statId int16) {
	stat := &e.Board.Stats[statId]
	e.Board.Info.StartPlayerX = stat.X
	e.Board.Info.StartPlayerY = stat.Y
	// Vanilla only has the board-global pair above. Record it per-player too, so
	// re-entering works on the server, where RoomManager never calls BoardEnter.
	e.SetReenterPoint(statId, int16(stat.X), int16(stat.Y))
	pState := e.PlayerFor(statId)
	if e.Board.Info.IsDark && pState.MessageHintTorchNotShown {
		e.DisplayMessage(200, "Room is dark - you need to light a torch!")
		pState.MessageHintTorchNotShown = false
	}
	pState.BoardTimeSec = 0
	e.GameUpdateSidebar()
}

const (
	passageSoundPriority int16 = 4
	passageSoundPattern        = "0\x014\x017\x011\x015\x018\x012\x016\x019\x013\x017\x01:\x014\x018\x01@\x01"
)

func (e *Engine) BoardPassageTeleport(x, y int16, sourceStatId int16) {
	var (
		col        byte
		ix, iy     int16
		newX, newY int16
	)
	col = e.Board.Tiles[x][y].Color
	passageStatId := e.GetStatIdAt(x, y)
	if passageStatId < 0 {
		return
	}
	e.BoardChange(int16(e.Board.Stats[passageStatId].P3))
	newX = 0
	for ix = 1; ix <= BOARD_WIDTH; ix++ {
		for iy = 1; iy <= BOARD_HEIGHT; iy++ {
			if e.Board.Tiles[ix][iy].Element == E_PASSAGE && e.Board.Tiles[ix][iy].Color == col {
				newX = ix
				newY = iy
			}
		}
	}
	e.Board.Tiles[e.Board.Stats[sourceStatId].X][e.Board.Stats[sourceStatId].Y].Element = E_EMPTY
	e.Board.Tiles[e.Board.Stats[sourceStatId].X][e.Board.Stats[sourceStatId].Y].Color = 0
	if newX != 0 {
		e.Board.Stats[sourceStatId].X = byte(newX)
		e.Board.Stats[sourceStatId].Y = byte(newY)
	}
	e.PlayerFor(sourceStatId).Paused = true
	e.Events = append(e.Events, PauseEvent{StatId: sourceStatId, Paused: true})
	e.SoundQueue(passageSoundPriority, passageSoundPattern)
	e.TransitionDrawBoardChange()
	e.BoardEnter(sourceStatId)
}

// GameDebugPrompt is the interactive '?' flow: it blocks on PromptString for
// the typed command, then applies it. Terminal and editor callers only - the
// simulation emits DebugPromptEvent instead (PromptString waits on a key
// channel that nothing feeds when headless, which would hang the server tick).
func (e *Engine) GameDebugPrompt() {
	var input string
	e.SidebarClearLine(4)
	e.SidebarClearLine(5)
	e.PromptString(63, 5, 0x1E, 0x0F, 11, PROMPT_ANY, &input)
	e.GameApplyDebugCommand(0, input)
}

// GameApplyDebugCommand is everything GameDebugPrompt does once it has the
// text. Split out so a networked client can supply the text without the modal
// wait. statId identifies the player who typed it - vanilla ZZT always meant
// stat 0, but a debug cheat must credit the player who asked for it.
func (e *Engine) GameApplyDebugCommand(statId int16, input string) {
	var (
		i      int16
		toggle bool
	)
	input = UpCaseString(input)
	toggle = true
	if len(input) > 0 && (input[0] == '+' || input[0] == '-') {
		if input[0] == '-' {
			toggle = false
		}
		input = Copy(input, 2, Length(input)-1)
		if toggle == true {
			e.WorldSetFlag(input)
		} else {
			e.WorldClearFlag(input)
		}
	}
	e.DebugEnabled = e.WorldGetFlagPosition("DEBUG") >= 0
	pState := e.PlayerFor(statId)
	if input == "HEALTH" {
		pState.Health += 50
	} else if input == "AMMO" {
		pState.Ammo += 5
	} else if input == "KEYS" {
		for i = 1; i <= 7; i++ {
			pState.Keys[i-1] = true
		}
	} else if input == "TORCHES" {
		pState.Torches += 3
	} else if input == "TIME" {
		pState.BoardTimeSec -= 30
	} else if input == "GEMS" {
		pState.Gems += 5
	} else if input == "DARK" {
		e.Board.Info.IsDark = toggle
		e.TransitionDrawToBoard()
	} else if input == "ZAP" {
		stat := &e.Board.Stats[statId]
		for i = 0; i <= 3; i++ {
			e.BoardDamageTile(int16(stat.X)+NeighborDeltaX[i], int16(stat.Y)+NeighborDeltaY[i])
			e.Board.Tiles[int16(stat.X)+NeighborDeltaX[i]][int16(stat.Y)+NeighborDeltaY[i]].Element = E_EMPTY
			e.BoardDrawTile(int16(stat.X)+NeighborDeltaX[i], int16(stat.Y)+NeighborDeltaY[i])
		}
	}

	e.SoundQueue(10, "'\x04")
	e.SidebarClearLine(4)
	e.SidebarClearLine(5)
	e.GameUpdateSidebar()
}

func GameAboutScreen() {
	TextWindowDisplayFile("ABOUT.HLP", "About ZZT...")
}

// BoardTimeElapsed is vanilla's SoundHasTimeElapsed (SOUNDS.PAS:156-181) over
// the engine's virtual PIT clock, on the system-time branch vanilla takes on
// any machine with a working BIOS clock (UseSystemTimeForElapsed flips true
// during boot - SOUNDS.PAS:144-154 - and stays true under the pinned Zeta
// oracle): GetTime's sec*100+hSec is the day clock in hundredths modulo one
// minute, i.e. (ms/10) mod 6000, with the word-wrap difference arithmetic
// ported exactly. Milliseconds derive from PIT ticks at the 8253's rate
// (65536000/1193181.66 ms per tick - the same constant the pinned Zeta uses),
// so one board second elapses every 19 ticks (~9.5 cycles at speed 4), never
// the fallback path's 17. The package-level SoundHasTimeElapsed stays the
// always-true stub the interactive loop's pacing relies on; only the
// per-board time limit consumes this port.
// ZZT-QUIRK: BoardEnter resets BoardTimeSec but not the hundredths counter,
// so the first board-second elapses on the first player tick whenever the
// clock has advanced ≥100 hundredths since the counter last rebased -
// exactly as a freshly-entered timed board behaves in vanilla after boot.
func (e *Engine) BoardTimeElapsed(counter *int16, duration int16) bool {
	ms := int64(float64(e.TimerTicks) * (65536000.0 / 1193181.66))
	hSecsTotal := int16((ms / 10) % 6000)
	hSecsDiff := uint16(hSecsTotal-*counter+6000) % 6000
	if hSecsDiff >= uint16(duration) {
		*counter = hSecsTotal
		return true
	}
	return false
}

// GameStepWithInputs runs one game cycle with per-player input injection.
// Before ticking each E_PLAYER stat, the matching PlayerInput from inputs is
// loaded into the engine's input fields (e.InputDeltaX etc.); for non-player
// stats those fields are zeroed so no player's movement leaks into another element's tick
// (the scratch-var trap: InputDeltaX/Y are also used as
// dummy pointer params in TouchProc calls, so we must only zero them between
// player ticks, never mid-tick).
//
// Faithfulness notes (this must not change behavior):
//   - It iterates the GLOBAL e.CurrentStatTicked, not a fresh loop variable,
//     because RemoveStat/DamageStat decrement e.CurrentStatTicked when they
//     remove a stat mid-tick (GAME.PAS 942-943, 1233-1234); a local index
//     would desync the stat iteration order.
//   - e.Board.StatCount is re-read each iteration so stats added/removed during
//     the cycle are handled exactly as the original per-iteration loop did.
//   - With the caller's setup leaving e.CurrentStatTicked = StatCount+1, the
//     first GameStep ticks nothing and only advances (matching the original's
//     first loop iteration); every later call ticks a full cycle then advances.
//   - e.GamePlayExitRequested stops ticking mid-cycle and suppresses the advance,
//     mirroring the original loop's exit checks.
func (e *Engine) GameStepWithInputs(inputs map[int16]PlayerInput) {
	e.WorldEvents = nil
	e.pendingInputMu.Lock()
	scrollReplies := e.PendingScrollReplies
	debugCommands := e.PendingDebugCommands
	saveFilenames := e.PendingSaveFilenames
	quitReplies := e.PendingQuitReplies
	e.PendingScrollReplies = nil
	e.PendingDebugCommands = nil
	e.PendingSaveFilenames = nil
	e.PendingQuitReplies = nil
	e.pendingInputMu.Unlock()

	for _, reply := range scrollReplies {
		if reply.StatId < 0 || reply.StatId > e.Board.StatCount {
			continue
		}
		// Is this reply from a Scroll element (vs a persistent object)? Remember
		// where it sits: ElementScrollTouch defers the scroll's removal
		// to here so the reply has a stat to reach. Track by position, not
		// id, so an intervening stat removal (which renumbers ids) cannot misfire
		// the label send or the removal.
		var scrollX, scrollY int16 = -1, -1
		if reply.StatId >= 1 {
			st := e.Board.Stats[reply.StatId]
			if e.Board.Tiles[st.X][st.Y].Element == E_SCROLL {
				scrollX, scrollY = int16(st.X), int16(st.Y)
			}
		}
		if reply.Label != "" && e.OopSend(reply.StatId, reply.Label, false) {
			// The label runs NOW, before this step's tick loop, for a scroll and
			// an object alike. Vanilla reaches the same place by being modal:
			// the window is opened from inside the sender's own OopExecute, and
			// OOP.PAS:847-849 answers a hyperlink with `OopSend(statId, ...)`
			// followed by `goto StartParsing` - the label is executed in that
			// same call, with no tick, and therefore no player movement, in
			// between.
			//
			// A Scroll has to be run here, because ElementScrollTick only
			// shimmers and would never execute the label at all. An OBJECT left
			// to run it on its own next tick opens a gap a player finds by
			// walking: they are still holding the arrow that touched the vendor,
			// the reply lands, and the tick loop moves them into the object
			// before it has run - the touch sends TOUCH, DataPos is rewound to
			// `:touch`, the scroll reopens and `:ba` never runs. What the player
			// sees is a hyperlink that does nothing, in any world with a vendor,
			// in either view.
			//
			// An object's cycle makes the window wider than one step: TOWN's
			// vendor answers every third tick, so there are three chances to
			// walk back into it before the answer arrives.
			if scrollX >= 0 {
				// Track the scroll by position, not id: a stat removed in
				// between renumbers ids.
				if sid := e.GetStatIdAt(scrollX, scrollY); sid >= 1 {
					st := &e.Board.Stats[sid]
					e.OopExecute(sid, &st.DataPos, "Scroll")
				}
			} else if reply.StatId >= 1 {
				st := &e.Board.Stats[reply.StatId]
				if st.DataPos >= 0 {
					// "Interaction" is the name ElementObjectTick executes under.
					e.OopExecute(reply.StatId, &st.DataPos, "Interaction")
				}
			}
		}
		// Consume the scroll now that its reply (label or dismiss) has run - the
		// RemoveStat ElementScrollTouch deferred. Its own label code may have
		// already removed or transformed it, so re-check the tile.
		if scrollX >= 0 && e.Board.Tiles[scrollX][scrollY].Element == E_SCROLL {
			if sid := e.GetStatIdAt(scrollX, scrollY); sid >= 1 {
				e.RemoveStat(sid)
			}
		}
	}

	for _, cmd := range debugCommands {
		if cmd.StatId >= 0 && cmd.StatId <= e.Board.StatCount {
			e.GameApplyDebugCommand(cmd.StatId, cmd.Text)
		}
	}

	for _, save := range saveFilenames {
		// An empty Name means cancelled or refused (the server refuses all
		// saves). WorldSave is a plain file write with no prompt, so it cannot
		// block the sim.
		if save.Name != "" && save.StatId >= 0 && save.StatId <= e.Board.StatCount {
			e.SavedGameFileName = save.Name
			e.WorldSave(save.Name, ".SAV")
		}
	}

	for _, reply := range quitReplies {
		if !reply.Quit || reply.StatId < 0 || reply.StatId > e.Board.StatCount {
			continue
		}
		if e.MultiRoom {
			// The room's owner removes the player; see RoomManager.StepDiffs.
			e.Events = append(e.Events, QuitEvent{StatId: reply.StatId})
		} else {
			e.GamePlayExitRequested = true
		}
	}

	// The tick loop reads and writes e.Input* directly; copying them through
	// package globals would race between two engines stepping on different
	// goroutines. Individual player inputs from the inputs map override them
	// for E_PLAYER stats mid-loop.

	// Advance the virtual PIT clock by the ticks one cycle consumes at the
	// current speed: vanilla's cycle gate rebases its counter each cycle, so
	// the per-cycle tick count is the constant ceil(TickTimeDuration/6) - 2
	// at the pinned speed 4, matching the real ZZT.EXE cadence measured
	// under the oracle. Only the per-board time limit reads this clock.
	e.TimerTicks += uint32((e.TickTimeDuration + 5) / 6)

	// The caller keys inputs by the stat ids it saw before this step, but a
	// stat removed below a player mid-cycle shifts that player down one id,
	// and the old id then belongs to the next player up: reading inputs with
	// the live CurrentStatTicked would hand every later player its
	// predecessor's input, Key and Shift included. Re-key by *PlayerState, which
	// RemoveStat's reindexPlayersAfterStatRemoval carries with the player.
	// Built by iterating inputs, so map order cannot leak into the result;
	// PlayerFor (not a bare lookup) so an input for a player whose state does
	// not exist yet still lands, as ElementPlayerTick would create it anyway.
	// Vanilla's player was stat 0, which nothing below can shift.
	playerInputs := make(map[*PlayerState]PlayerInput, len(inputs))
	for statId, inp := range inputs {
		if statId < 0 || statId > e.Board.StatCount {
			continue
		}
		playerInputs[e.PlayerFor(statId)] = inp
	}
	inputFor := func(statId int16) (PlayerInput, bool) {
		pState := e.Players[statId]
		if pState == nil {
			return PlayerInput{}, false
		}
		inp, ok := playerInputs[pState]
		return inp, ok
	}

	for e.CurrentStatTicked <= e.Board.StatCount && !e.GamePlayExitRequested {
		stat := &e.Board.Stats[e.CurrentStatTicked]
		unpausedThisStep := false
		if stat.Cycle != 0 && e.CurrentTick%stat.Cycle == e.CurrentStatTicked%stat.Cycle {
			// Per-player pause: a paused player's stat turn is vanilla's
			// pause branch (GAME.PAS:1519-1567, mirrored from the interactive
			// port above): the touched element acts even while paused, and the
			// player unpauses only when the move actually succeeds - never via
			// PlayerTick, so torch/energizer/time counters do not tick on the
			// unpausing cycle. When the stat stands on a non-player tile (after
			// a passage teleport erased it, GAME.PAS:1346) the move stamps a
			// fresh player tile instead of MoveStat - without this else-branch a
			// headless single-engine player could never unpause after a passage.
			// Unlike vanilla's global
			// unpause, the room keeps running for everyone else and CurrentTick
			// is deliberately NOT re-randomized: that would perturb every other
			// player's stat scheduling.
			if pState := e.Players[e.CurrentStatTicked]; pState != nil && pState.Paused {
				if inp, ok := inputFor(e.CurrentStatTicked); ok && (inp.DeltaX != 0 || inp.DeltaY != 0) {
					deltaX, deltaY := inp.DeltaX, inp.DeltaY
					targetX := int16(stat.X) + deltaX
					targetY := int16(stat.Y) + deltaY
					ElementDefs[e.Board.Tiles[targetX][targetY].Element].TouchProc(e, targetX, targetY, e.CurrentStatTicked, &deltaX, &deltaY)
					// Touch procs may mutate the deltas and the board (even the
					// current board id, via a paused passage touch); re-read
					// everything, as vanilla does. That includes the stat
					// itself: vanilla's `with Board.Stats[0]` could not shift,
					// but a touch that removes a lower stat shifts this player
					// down one index, and the stale pointer then reads
					// the vacated square and skips the fall-through tick below.
					if id := e.statIdOfPlayer(pState); id >= 0 {
						stat = &e.Board.Stats[id]
					}
					targetX = int16(stat.X) + deltaX
					targetY = int16(stat.Y) + deltaY
					if (deltaX != 0 || deltaY != 0) && ElementDefs[e.Board.Tiles[targetX][targetY].Element].Walkable {
						if e.Board.Tiles[stat.X][stat.Y].Element == E_PLAYER {
							e.MoveStat(e.CurrentStatTicked, targetX, targetY)
						} else {
							e.BoardDrawTile(int16(stat.X), int16(stat.Y))
							stat.X = byte(targetX)
							stat.Y = byte(targetY)
							e.Board.Tiles[stat.X][stat.Y].Element = E_PLAYER
							e.Board.Tiles[stat.X][stat.Y].Color = ElementDefs[E_PLAYER].Color
							e.BoardDrawTile(int16(stat.X), int16(stat.Y))
							e.DrawPlayerSurroundings(int16(stat.X), int16(stat.Y), 0)
							e.DrawPlayerSurroundings(int16(stat.X)-deltaX, int16(stat.Y)-deltaY, 0)
						}
						pState.Paused = false
						e.Events = append(e.Events, PauseEvent{StatId: e.CurrentStatTicked, Paused: false})
						e.SidebarClearLine(5)
						e.World.Info.IsSave = true
						unpausedThisStep = true
					}
				}
				if !unpausedThisStep {
					e.CurrentStatTicked++
					continue
				}
				// A successful unpause falls through to a no-input player tick:
				// vanilla's cycle gate is stale after any pause, so the same
				// timer window that carries the unpausing move also runs a full
				// stat cycle - the pause loop's InputUpdate has already consumed
				// the keypress, so that cycle's PlayerTick sees no input but
				// does advance torch/energizer/board-time counters (pinned by
				// the ORCLTIME oracle captures' message flash phase).
			}
			// Per-player input injection: load this player's input before tick,
			// zero movement input for non-player stats.
			//
			// A stat a board file places outside the tile array is ticked as
			// whatever tileUnchecked reads under it, which has no tick of its
			// own, so it stays where the file put it and does nothing.
			if e.tileUnchecked(int16(stat.X), int16(stat.Y)).Element == E_PLAYER {
				if inp, ok := inputFor(e.CurrentStatTicked); ok && !unpausedThisStep {
					e.InputDeltaX = inp.DeltaX
					e.InputDeltaY = inp.DeltaY
					e.InputShiftPressed = inp.Shift
					e.InputKeyPressed = inp.Key
				} else {
					e.InputDeltaX = 0
					e.InputDeltaY = 0
					e.InputShiftPressed = false
					e.InputKeyPressed = 0
				}
				if e.InputDeltaX != 0 || e.InputDeltaY != 0 {
					e.InputLastDeltaX = e.InputDeltaX
					e.InputLastDeltaY = e.InputDeltaY
				}
			} else {
				e.InputDeltaX = 0
				e.InputDeltaY = 0
				e.InputShiftPressed = false
				// InputKeyPressed is intentionally NOT zeroed here: non-player
				// elements like E_MONITOR read it in their own tick procs.
			}
			if e.tileUnchecked(int16(stat.X), int16(stat.Y)).Element == E_PLAYER {
				prevActingPlayerStatId := e.ActingPlayerStatId
				e.ActingPlayerStatId = e.CurrentStatTicked
				ElementDefs[e.Board.Tiles[stat.X][stat.Y].Element].TickProc(e, e.CurrentStatTicked)
				e.ActingPlayerStatId = prevActingPlayerStatId
			} else {
				ElementDefs[e.tileUnchecked(int16(stat.X), int16(stat.Y)).Element].TickProc(e, e.CurrentStatTicked)
			}
		}
		e.CurrentStatTicked++
	}

	if e.CurrentStatTicked > e.Board.StatCount && !e.GamePlayExitRequested {
		// next cycle
		e.CurrentTick++
		if e.CurrentTick > 420 {
			e.CurrentTick = 1
		}
		e.CurrentStatTicked = 0
		e.InputUpdate()
	}
}

// GameStep runs one game cycle with per-player input.
//
// inputs maps statId → PlayerInput for each player stat that should receive
// input this tick. Pass nil to fall back to the engine's single active
// InputSource (backward-compatible single-player path: reads e.InputDeltaX/Y
// etc., which InputUpdate populated from ActiveInput at the end of the
// previous step). Multiplayer callers should construct the map explicitly so
// each player's input is independent.
func (e *Engine) GameStep(inputs map[int16]PlayerInput) {
	if inputs == nil {
		inputs = map[int16]PlayerInput{
			0: {
				DeltaX: e.InputDeltaX,
				DeltaY: e.InputDeltaY,
				Shift:  e.InputShiftPressed,
				Key:    e.InputKeyPressed,
			},
		}
	}
	e.GameStepWithInputs(inputs)
}

func (e *Engine) GamePlayLoop(boardChanged bool) {
	var pauseBlink bool

	GameDrawSidebar := func() {
		e.SidebarClear()
		e.SidebarClearLine(0)
		e.SidebarClearLine(1)
		e.SidebarClearLine(2)
		e.VideoWriteText(61, 0, 0x1F, "    - - - - -      ")
		e.VideoWriteText(62, 1, 0x70, "    ZZTMMO     ")
		e.VideoWriteText(61, 2, 0x1F, "    - - - - -      ")
		if e.GameStateElement == E_PLAYER {
			e.VideoWriteText(64, 7, 0x1E, " Health:")
			e.VideoWriteText(64, 8, 0x1E, "   Ammo:")
			e.VideoWriteText(64, 9, 0x1E, "Torches:")
			e.VideoWriteText(64, 10, 0x1E, "   Gems:")
			e.VideoWriteText(64, 11, 0x1E, "  Score:")
			e.VideoWriteText(64, 12, 0x1E, "   Keys:")
			e.VideoWriteText(62, 7, 0x1F, string([]byte{e.PlayerGlyph(0)}))
			e.VideoWriteText(62, 8, 0x1B, string([]byte{ElementDefs[E_AMMO].Character}))
			e.VideoWriteText(62, 9, 0x16, string([]byte{ElementDefs[E_TORCH].Character}))
			e.VideoWriteText(62, 10, 0x1B, string([]byte{ElementDefs[E_GEM].Character}))
			e.VideoWriteText(62, 12, 0x1F, string([]byte{ElementDefs[E_KEY].Character}))
			e.VideoWriteText(62, 14, 0x70, " T ")
			e.VideoWriteText(65, 14, 0x1F, " Torch")
			e.VideoWriteText(62, 15, 0x30, " B ")
			e.VideoWriteText(62, 16, 0x70, " H ")
			e.VideoWriteText(65, 16, 0x1F, " Help")
			e.VideoWriteText(62, 17, 0x70, " C ")
			e.VideoWriteText(65, 17, 0x1F, " Chat")
			e.VideoWriteText(67, 18, 0x30, " \x18\x19\x1a\x1b ")
			e.VideoWriteText(72, 18, 0x1F, " Move")
			e.VideoWriteText(61, 19, 0x70, " Shift \x18\x19\x1a\x1b ")
			e.VideoWriteText(72, 19, 0x1F, " Shoot")
			e.VideoWriteText(62, 21, 0x70, " S ")
			e.VideoWriteText(65, 21, 0x1F, " Save game")
			e.VideoWriteText(62, 22, 0x30, " P ")
			e.VideoWriteText(65, 22, 0x1F, " Pause")
			e.VideoWriteText(62, 23, 0x70, " Q ")
			e.VideoWriteText(65, 23, 0x1F, " Quit")
		} else if e.GameStateElement == E_MONITOR {
			e.SidebarPromptSlider(false, 66, 21, "Game speed:;FS", &e.TickSpeed)
			e.VideoWriteText(62, 21, 0x70, " S ")
			e.VideoWriteText(62, 7, 0x30, " W ")
			e.VideoWriteText(65, 7, 0x1E, " World:")
			if Length(e.World.Info.Name) != 0 {
				e.VideoWriteText(69, 8, 0x1F, e.World.Info.Name)
			} else {
				e.VideoWriteText(69, 8, 0x1F, "Untitled")
			}
			e.VideoWriteText(62, 11, 0x70, " P ")
			e.VideoWriteText(65, 11, 0x1F, " Play")
			e.VideoWriteText(62, 12, 0x30, " R ")
			e.VideoWriteText(65, 12, 0x1E, " Restore game")
			e.VideoWriteText(62, 13, 0x70, " Q ")
			e.VideoWriteText(65, 13, 0x1E, " Quit")
			e.VideoWriteText(62, 16, 0x30, " A ")
			e.VideoWriteText(65, 16, 0x1F, " About ZZT!")
			e.VideoWriteText(62, 17, 0x70, " H ")
			e.VideoWriteText(65, 17, 0x1E, " High Scores")
			if e.EditorEnabled {
				e.VideoWriteText(62, 18, 0x30, " E ")
				e.VideoWriteText(65, 18, 0x1E, " Board Editor")
			}
		}
	}

	GameDrawSidebar()
	e.GameUpdateSidebar()

	if e.JustStarted {
		// TODO: GameAboutScreen()
		if Length(e.StartupWorldFileName) != 0 {
			e.SidebarClearLine(8)
			e.VideoWriteText(69, 8, 0x1F, e.StartupWorldFileName)
			if !e.WorldLoad(e.StartupWorldFileName, ".ZZT", true) {
				e.WorldCreate()
			}
		}
		e.ReturnBoardId = e.World.Info.CurrentBoard
		e.BoardChange(0)
		e.JustStarted = false
	}

	e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Element = byte(e.GameStateElement)
	e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Color = ElementDefs[e.GameStateElement].Color
	if e.GameStateElement == E_MONITOR {
		e.DisplayMessage(0, "")
		e.VideoWriteText(62, 5, 0x1B, "Pick a command:")
	}
	if boardChanged {
		e.TransitionDrawBoardChange()
	}
	e.TickTimeDuration = int16(e.TickSpeed) * 2
	e.GamePlayExitRequested = false
	e.CurrentTick = e.Random(100)
	e.CurrentStatTicked = e.Board.StatCount + 1

	for !e.GamePlayExitRequested {
		if e.PlayerFor(0).Paused {
			if SoundHasTimeElapsed(&e.TickTimeCounter, 25) {
				pauseBlink = !pauseBlink
			}
			if pauseBlink {
				e.VideoWriteText(int16(e.Board.Stats[0].X)-1, int16(e.Board.Stats[0].Y)-1, ElementDefs[E_PLAYER].Color, string([]byte{e.PlayerGlyph(0)}))
			} else {
				if e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Element == E_PLAYER {
					e.VideoWriteText(int16(e.Board.Stats[0].X)-1, int16(e.Board.Stats[0].Y)-1, 0x0F, " ")
				} else {
					e.BoardDrawTile(int16(e.Board.Stats[0].X), int16(e.Board.Stats[0].Y))
				}
			}
			e.VideoWriteText(64, 5, 0x1F, "Pausing...")

			e.InputUpdate()
			if e.InputKeyPressed == KEY_ESCAPE {
				e.GamePromptEndPlay(0)
			}
			if e.InputDeltaX != 0 || e.InputDeltaY != 0 {
				ElementDefs[e.Board.Tiles[int16(e.Board.Stats[0].X)+e.InputDeltaX][int16(e.Board.Stats[0].Y)+e.InputDeltaY].Element].TouchProc(e, int16(e.Board.Stats[0].X)+e.InputDeltaX, int16(e.Board.Stats[0].Y)+e.InputDeltaY, 0, &e.InputDeltaX, &e.InputDeltaY)
			}
			if (e.InputDeltaX != 0 || e.InputDeltaY != 0) && ElementDefs[e.Board.Tiles[int16(e.Board.Stats[0].X)+e.InputDeltaX][int16(e.Board.Stats[0].Y)+e.InputDeltaY].Element].Walkable {
				// Move player
				if e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Element == E_PLAYER {
					e.MoveStat(0, int16(e.Board.Stats[0].X)+e.InputDeltaX, int16(e.Board.Stats[0].Y)+e.InputDeltaY)
				} else {
					e.BoardDrawTile(int16(e.Board.Stats[0].X), int16(e.Board.Stats[0].Y))
					e.Board.Stats[0].X += byte(e.InputDeltaX)
					e.Board.Stats[0].Y += byte(e.InputDeltaY)
					e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Element = E_PLAYER
					e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Color = ElementDefs[E_PLAYER].Color
					e.BoardDrawTile(int16(e.Board.Stats[0].X), int16(e.Board.Stats[0].Y))
					e.DrawPlayerSurroundings(int16(e.Board.Stats[0].X), int16(e.Board.Stats[0].Y), 0)
					e.DrawPlayerSurroundings(int16(e.Board.Stats[0].X)-e.InputDeltaX, int16(e.Board.Stats[0].Y)-e.InputDeltaY, 0)
				}

				// Unpause
				e.PlayerFor(0).Paused = false
				e.Events = append(e.Events, PauseEvent{StatId: 0, Paused: false})
				e.SidebarClearLine(5)
				e.CurrentTick = e.Random(100)
				e.CurrentStatTicked = e.Board.StatCount + 1
				e.World.Info.IsSave = true
			}
		} else { // not paused
			// Pace, then run one full game step. Delay is a no-op when e.Headless;
			// SoundHasTimeElapsed still gates the step so it keeps pacing
			// interactive play (currently stubbed to true). The per-cycle advance
			// and input read live in GameStep, as does the "all stats ticked" block
			// shared by both branches. The pause branch keeps its own input handling
			// and sets e.CurrentTick on unpause, which the next GameStep's advance
			// picks up.
			e.Delay(e.TickTimeDuration * 10)
			if SoundHasTimeElapsed(&e.TickTimeCounter, e.TickTimeDuration) {
				// Construct the single-player input map for the interactive loop.
				// The engine's cached InputDeltaX/Y etc. were filled by InputUpdate
				// at the end of the previous GameStep cycle.
				e.GameStep(map[int16]PlayerInput{
					0: {
						DeltaX: e.InputDeltaX,
						DeltaY: e.InputDeltaY,
						Shift:  e.InputShiftPressed,
						Key:    e.InputKeyPressed,
					},
				})
			}
		}

		// Drain and process events for interactive single-player mode
		for len(e.Events) > 0 {
			event := e.Events[0]
			e.Events = e.Events[1:]

			switch ev := event.(type) {
			case ScrollEvent:
				var textWindow TTextWindowState
				textWindow.Title = ev.Title
				textWindow.Selectable = true
				textWindow.LinePos = 1
				textWindow.LineCount = int16(len(ev.Lines))
				for idx, line := range ev.Lines {
					textWindow.Lines[idx] = line
				}

				TextWindowDrawOpen(&textWindow)
				TextWindowSelect(&textWindow, true, false)
				TextWindowDrawClose(&textWindow)
				TextWindowFree(&textWindow)

				if Length(textWindow.Hyperlink) != 0 {
					e.SubmitScrollReply(ev.StatId, textWindow.Hyperlink)
				}
			case QuitPromptEvent:
				e.GamePlayExitRequested = e.SidebarPromptYesNo("End this game? ", true)
				if e.InputKeyPressed == '\x1b' {
					e.GamePlayExitRequested = false
				}
			case HelpEvent:
				TextWindowDisplayFile(ev.Filename, ev.Title)
			case DebugPromptEvent:
				// The terminal client can still block on the real prompt.
				var input string
				e.SidebarClearLine(4)
				e.SidebarClearLine(5)
				e.PromptString(63, 5, 0x1E, 0x0F, 11, PROMPT_ANY, &input)
				e.GameApplyDebugCommand(ev.StatId, input)
				e.InputKeyPressed = '\x00'
			case SavePromptEvent:
				// The terminal keeps vanilla's modal save prompt: it is the one
				// caller allowed to block, because it owns the keyboard.
				newFilename := e.SavedGameFileName
				e.SidebarPromptString("Save game:", ".SAV", &newFilename, PROMPT_ALPHANUM)
				if e.InputKeyPressed != KEY_ESCAPE && Length(newFilename) != 0 {
					e.SubmitSaveFilename(ev.StatId, newFilename)
				}
				e.InputKeyPressed = '\x00'
			}
		}
	}

	SoundClearQueue()
	if e.GameStateElement == E_PLAYER {
		if e.PlayerFor(0).Health <= 0 {
			e.HighScoresAdd(0)
		}
	} else if e.GameStateElement == E_MONITOR {
		e.SidebarClearLine(5)
	}

	// Drain final events (such as HighScoreEntryEvent)
	for len(e.Events) > 0 {
		event := e.Events[0]
		e.Events = e.Events[1:]

		switch ev := event.(type) {
		case HighScoreEntryEvent:
			var textWindow TTextWindowState
			for i := int16(29); i >= ev.ListPos; i-- {
				e.HighScoreList[i+1-1] = e.HighScoreList[i-1]
			}
			e.HighScoreList[ev.ListPos-1].Score = ev.Score
			e.HighScoreList[ev.ListPos-1].Name = "-- You! --"

			e.HighScoresInitTextWindow(&textWindow)
			textWindow.LinePos = ev.ListPos
			textWindow.Title = "New high score for " + e.World.Info.Name

			TextWindowDrawOpen(&textWindow)
			TextWindowDraw(&textWindow, false, false)
			name := ""
			e.PopupPromptString("Congratulations!  Enter your name:", &name)
			e.HighScoreList[ev.ListPos-1].Name = name
			e.HighScoresSave()
			TextWindowDrawClose(&textWindow)
			e.TransitionDrawToBoard()
			TextWindowFree(&textWindow)
		}
	}

	e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Element = E_PLAYER
	e.Board.Tiles[e.Board.Stats[0].X][e.Board.Stats[0].Y].Color = ElementDefs[E_PLAYER].Color
	e.SoundBlockQueueing = false
}

func (e *Engine) GameTitleLoop() {
	var (
		boardChanged bool
		startPlay    bool
	)
	e.GameTitleExitRequested = false
	e.JustStarted = true
	e.ReturnBoardId = 0
	boardChanged = true
	for {
		e.BoardChange(0)
		for {
			e.GameStateElement = E_MONITOR
			startPlay = false
			e.PlayerFor(0).Paused = false
			e.GamePlayLoop(boardChanged)
			boardChanged = false
			switch UpCase(e.InputKeyPressed) {
			case 'W':
				if e.GameWorldLoad(".ZZT") {
					e.ReturnBoardId = e.World.Info.CurrentBoard
					boardChanged = true
				}
			case 'P':
				if e.World.Info.IsSave && !e.DebugEnabled {
					startPlay = e.WorldLoad(e.World.Info.Name, ".ZZT", false)
					e.ReturnBoardId = e.World.Info.CurrentBoard
				} else {
					startPlay = true
				}
				if startPlay {
					e.BoardChange(e.ReturnBoardId)
					e.BoardEnter(0)
				}
			case 'A':
				GameAboutScreen()
			case 'E':
				if e.EditorEnabled {
					EditorLoop()
					e.ReturnBoardId = e.World.Info.CurrentBoard
					boardChanged = true
				}
			case 'S':
				e.SidebarPromptSlider(true, 66, 21, "Game speed:;FS", &e.TickSpeed)
				e.InputKeyPressed = '\x00'
			case 'R':
				if e.GameWorldLoad(".SAV") {
					e.ReturnBoardId = e.World.Info.CurrentBoard
					e.BoardChange(e.ReturnBoardId)
					startPlay = true
				}
			case 'H':
				e.HighScoresLoad()
				e.HighScoresDisplay(1)
			case '|':
				e.GameDebugPrompt()
			case KEY_ESCAPE, 'Q':
				e.GameTitleExitRequested = e.SidebarPromptYesNo("Quit ZZT? ", true)
			}
			if startPlay {
				e.GameStateElement = E_PLAYER
				e.PlayerFor(0).Paused = true
				e.GamePlayLoop(true)
				boardChanged = true
			}
			if boardChanged || e.GameTitleExitRequested {
				break
			}
		}
		if e.GameTitleExitRequested {
			break
		}
	}
}

// --- Global Wrappers ---

func AddStat(tx, ty int16, element byte, color, tcycle int16, template TStat) {
	E.AddStat(tx, ty, element, color, tcycle, template)
}

func BoardAttack(attackerStatId int16, x, y int16) {
	E.BoardAttack(attackerStatId, x, y)
}

func BoardChange(boardId int16) {
	E.BoardChange(boardId)
}

func BoardClose() {
	E.BoardClose()
}

func BoardCreate() {
	E.BoardCreate()
}

func BoardDamageTile(x, y int16) {
	E.BoardDamageTile(x, y)
}

func BoardDrawBorder() {
	E.BoardDrawBorder()
}

func BoardDrawTile(x, y int16) {
	E.BoardDrawTile(x, y)
}

func BoardEnter(statId int16) {
	E.BoardEnter(statId)
}

func BoardOpen(boardId int16) {
	E.BoardOpen(boardId)
}

func BoardPassageTeleport(x, y int16, sourceStatId int16) {
	E.BoardPassageTeleport(x, y, sourceStatId)
}

func BoardPrepareTileForPlacement(x, y int16) (BoardPrepareTileForPlacement bool) {
	return E.BoardPrepareTileForPlacement(x, y)
}

func BoardShoot(element byte, tx, ty, deltaX, deltaY int16, source int16) (BoardShoot bool) {
	return E.BoardShoot(element, tx, ty, deltaX, deltaY, source)
}

func CalcDirectionRnd(deltaX, deltaY *int16) {
	E.CalcDirectionRnd(deltaX, deltaY)
}

func CalcDirectionSeek(x, y int16, deltaX, deltaY *int16) {
	E.CalcDirectionSeek(x, y, deltaX, deltaY)
}

func CopyStatDataToTextWindow(statId int16, state *TTextWindowState) {
	E.CopyStatDataToTextWindow(statId, state)
}

func DamageStat(attackerStatId int16) {
	E.DamageStat(attackerStatId)
}

func DisplayMessage(time int16, message string) {
	E.DisplayMessage(time, message)
}

// DisplayIOError keeps its converted call shape (EDITOR.PAS still calls it that
// way in the commented-out load/save block); the implementation is a method so
// it can see the Headless flag, which lives on the Engine.
func DisplayIOError(err error) bool {
	return E.DisplayIOError(err)
}

func GameDebugPrompt() {
	E.GameDebugPrompt()
}

func GamePlayLoop(boardChanged bool) {
	E.GamePlayLoop(boardChanged)
}

func GameStep(inputs map[int16]PlayerInput) {
	E.GameStep(inputs)
}

func GameTitleLoop() {
	E.GameTitleLoop()
}

func GameUpdateSidebar() {
	E.GameUpdateSidebar()
}

func GameWorldLoad(extension string) (GameWorldLoad bool) {
	return E.GameWorldLoad(extension)
}

func GameWorldSave(prompt string, filename *string, extension string) {
	E.GameWorldSave(prompt, filename, extension)
}

func GenerateTransitionTable() {
	E.GenerateTransitionTable()
}

func GetStatIdAt(x, y int16) (GetStatIdAt int16) {
	return E.GetStatIdAt(x, y)
}

func HighScoresAdd(statId int16) {
	E.HighScoresAdd(statId)
}

func HighScoresDisplay(linePos int16) {
	E.HighScoresDisplay(linePos)
}

func HighScoresInitTextWindow(state *TTextWindowState) {
	E.HighScoresInitTextWindow(state)
}

func HighScoresLoad() {
	E.HighScoresLoad()
}

func HighScoresSave() {
	E.HighScoresSave()
}

func MoveStat(statId int16, newX, newY int16) {
	E.MoveStat(statId, newX, newY)
}

func PauseOnError() {
	E.PauseOnError()
}

func PopupPromptString(question string, buffer *string) {
	E.PopupPromptString(question, buffer)
}

func PromptString(x, y, arrowColor, color, width int16, mode byte, buffer *string) {
	E.PromptString(x, y, arrowColor, color, width, mode, buffer)
}

func RemoveStat(statId int16) {
	E.RemoveStat(statId)
}

func SidebarClear() {
	E.SidebarClear()
}

func SidebarClearLine(y int16) {
	E.SidebarClearLine(y)
}

func SidebarPromptCharacter(editable bool, x, y int16, prompt string, value *byte) {
	E.SidebarPromptCharacter(editable, x, y, prompt, value)
}

func SidebarPromptChoice(editable bool, y int16, prompt, choiceStr string, result *byte) {
	E.SidebarPromptChoice(editable, y, prompt, choiceStr, result)
}

func SidebarPromptDirection(editable bool, y int16, prompt string, deltaX, deltaY *int16) {
	E.SidebarPromptDirection(editable, y, prompt, deltaX, deltaY)
}

func SidebarPromptSlider(editable bool, x, y int16, prompt string, value *byte) {
	E.SidebarPromptSlider(editable, x, y, prompt, value)
}

func SidebarPromptString(prompt string, extension string, filename *string, promptMode byte) {
	E.SidebarPromptString(prompt, extension, filename, promptMode)
}

func SidebarPromptYesNo(message string, defaultReturn bool) (SidebarPromptYesNo bool) {
	return E.SidebarPromptYesNo(message, defaultReturn)
}

func TileToColorAndChar(x, y int16) (color, char byte) {
	return E.TileToColorAndChar(x, y)
}

func TransitionDrawBoardChange() {
	E.TransitionDrawBoardChange()
}

func TransitionDrawToBoard() {
	E.TransitionDrawToBoard()
}

func TransitionDrawToFill(chr byte, color int16) {
	E.TransitionDrawToFill(chr, color)
}

func WorldCreate() {
	E.WorldCreate()
}

func WorldLoad(filename, extension string, titleOnly bool) (WorldLoad bool) {
	return E.WorldLoad(filename, extension, titleOnly)
}

func WorldSave(filename, extension string) {
	E.WorldSave(filename, extension)
}

func WorldUnload() {
	E.WorldUnload()
}

// SubmitScrollReply queues a hyperlink selection from a scroll window. It is
// delivered as an OopSend at the top of the next GameStepWithInputs, never
// mid-tick.
func (e *Engine) SubmitScrollReply(objectStatId int16, label string) {
	e.pendingInputMu.Lock()
	defer e.pendingInputMu.Unlock()
	e.PendingScrollReplies = append(e.PendingScrollReplies, PendingScrollReply{StatId: objectStatId, Label: label})
}
