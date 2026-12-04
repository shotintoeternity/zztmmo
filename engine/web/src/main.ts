// main.ts - the browser client's shell: the canvas, the socket, and the state
// machine that moves between title, play, watch, replay and editor.
//
// The client is a dumb terminal by design. It owns no game state and simulates
// nothing: it sends what the player did (a keymask, a command byte, a menu
// choice) and draws what the server says is there. Every rule about what
// happens next lives in the Go engine. When something looks wrong on screen the
// question is almost always what the server sent, not what this file decided.
//
// It is the largest file in the client, and the reason is the seam it sits on:
// this is where the DOM, the WebSocket and the render loop meet, and all three
// are awkward to test. So the parts that CAN be tested live in the
// modules imported below - modal.ts, sidebar.ts, keys.ts, title.ts, sound.ts,
// museum.ts, resume.ts and the rest - each of which is pure enough to exercise
// under node, and each of which has a matching suite in ../test. What is left
// here is the impure remainder plus the wiring between them. That split is why
// the module list is long, and it is the direction to keep pushing: a new
// behavior belongs in a module with a test, not in another function here.
//
// Layout constants at the top are ZZT's, not choices: an 80x25 text screen, a
// 60-column board with a 20-column sidebar, drawn with an 8x14 CP437 font.

import { safeStorage } from "./safe_storage";
import "./style.css";
import { drawSidebar as paintSidebar, drawWatchSidebar as paintWatchSidebar, updateSidebar as paintSidebarHud,
  sidebarClearLine,
} from "./sidebar";
import {
  applyWorldOccupancy,
  renderModal,
  handleModalKey,
  handleModalTextInput,
  worldOccupancyTotal,
  POPUP_Y_CENTERED,
  type Modal,
  type ModalTextInput,
  type WorldSearchEntry,
  type WorldShelf,
} from "./modal";
import { MobileTextInputBridge } from "./mobile_text_input";
import { createTouchControls, type TouchControls } from "./touch_controls";
import { helpFileFor, openHelp } from "./help";
import {
  commandByteFor,
  commandKey,
  InputMaskDown,
  InputMaskLeft,
  InputMaskRight,
  InputMaskShift,
  InputMaskUp,
  isHandledKey,
  isMovementKey,
  movementMask,
  rawKey,
} from "./keys";
import { drawTitleSidebar, titleCommand, NO_OCCUPANCY, TITLE_COLOR_SWATCH, type ServerOccupancy } from "./title";
import { colorPickerPreview, newColorPickerModal } from "./color_picker";
import { soundNotesFromProtocol, ZztSound } from "./sound";
import {
  DreamFailure,
  generationLines,
  retryDreamBoard,
  runDreamGeneration,
  salvagedBoards,
  type DreamResult,
  type GenerationProgress,
} from "./dream";
import { drawEditorSidebar, editorMessageIsForBoard, type EditorInspect, type SidebarActionMenu, type SidebarPresenceList, type SidebarStatPrompt } from "./editor";
import {
  editor,
  editorBool,
  editorBoardEntries,
  editorBoardName,
  editorKeyMutates,
  editorLeaseMatches,
  editorStatCategoryName,
  type EditorElementMenu,
  type EditorElementItem,
  type EditorLeaseMessage,
  type EditorPresence,
  type EditorProperties,
  type EditorSidebarMenu,
  type EditorSidebarMenuItem,
  type EditorStatPrompt,
  type EditorStatPromptItem,
} from "./editor_controller";
import { fetchWorldList } from "./world_list";
import { editorReplyMatchesCursor, editorCursorOverlay, editorPresenceLegend, EDITOR_BLINK_PHASES } from "./editor_cursor";
import { optimisticEditorEraseCell, optimisticEditorTextCell } from "./editor_input";
import {
  mergeWorldEntries,
  museumNetworkFailureLines,
  museumPlayFailureLines,
  museumResultsToEntries,
  type MuseumPlayResponse,
  type MuseumSearchResult,
} from "./museum";
import {
  buildEditorEnterMessage,
  buildJoinMessage,
  buildWatchMessage,
  clearEditorToken,
  clearPlayerColor,
  clearResumeToken,
  loadEditorToken,
  loadPlayerColor,
  loadResumeToken,
  reconnectDelay,
  saveEditorToken,
  savePlayerColor,
  saveResumeToken,
} from "./resume";
import { playerTintCells, playerTintForeground } from "./player_tint";
import {
  effectivePlayerColor,
  fetchAccountPreferences,
  saveAccountHint,
  saveAccountColor,
  saveFavoriteWorld,
  saveAccountProfile,
  claimUsername,
  usernameClaimProblem,
  saveAccountComfort,
  saveShareLocationWithFollowers,
  type AccountHintKey,
  type AccountProfilePreferences,
  type AccountPreferences,
  effectiveComfort,
  EMPTY_ACCOUNT_PROFILE,
} from "./preferences";
import {
  DEFAULT_COMFORT,
  effectiveKeyBindings,
  loadGuestComfort,
  normalizeComfortPreferences,
  paletteColor,
  reducedBlinkOn,
  saveGuestComfort,
  validateComfortPreferences,
  type ComfortPreferences,
  type KeyAction,
} from "./comfort";
import { FIRST_TIME_HINTS, hintAlreadySeen, loadGuestHints, saveGuestHint } from "./first_time_hints";
import {
  boardCellIndices,
  cellSource,
  createTransition,
  shuffle,
  transitionSteps,
  TRANSITION_FILL_CH,
  TRANSITION_FILL_COLOR,
  type TransitionState,
} from "./transition";
import { blockCandidates, blockRowLabel, blockWindowHeader, mergeServerBlocks } from "./blocks";
import { moderationChoices, moderationHeader } from "./moderation";
import {
  challengeLinkID,
  challengePath,
  deepLinkPath,
  deepLinkRefusalLines,
  deepLinkWorldName,
  isChallengePath,
  replayLinkID,
  replayLinkPath,
  resolveDeepLinkWorld,
  isWatchLivePath,
  watchLinkPath,
  watchLinkWorldName,
} from "./deep_link";
import {
  challengeLandingLines,
  challengeLeaderboardLines,
  challengeResultLines,
  challengeRowActionLines,
  ghostOverlayCell,
  ghostStatusLine,
  ghostTrackMatches,
  postcardURLForRun,
  ASSISTED_DIVISION,
  type ChallengeErrorMessage,
  type ChallengeGhostTrack,
  type ChallengeLeaderboardRow,
  type ChallengeResponse,
  type ChallengeResultMessage,
} from "./challenge";
import {
  MessageTypeWorkbenchError,
  MessageTypeWorkbenchScript,
  MessageTypeWorkbenchStatus,
  MessageTypeWorkbenchSubmit,
  paintWorkbenchSidebar,
  workbenchExportFileName,
  workbenchInputOps,
  workbenchKeyFor,
  workbenchKeyOps,
  workbenchMenuLines,
  workbenchMenuOps,
  workbenchSubmitLines,
  type WorkbenchErrorMessage,
  type WorkbenchOp,
  type WorkbenchScriptMessage,
  type WorkbenchStatusMessage,
  type WorkbenchSubmitMessage,
} from "./workbench";
import { WATCH_LIVE_CYCLE_MS, nextWatchLiveIndex, watchLiveEmbedMode, watchLiveEntryLabel, watchLiveEntryTarget, type WatchLiveLineupEntry } from "./watch_live";

const COLS = 80;
// The server streams board columns 0..59 only. Columns 60..79 are the sidebar,
// which this client draws itself from HUD data - see drawSidebar/updateSidebar,
// transcribed from the engine's GameDrawSidebar/GameUpdateSidebar.
const BOARD_COLS = 60;
const SIDEBAR_COLS = COLS - BOARD_COLS;
const ROWS = 25;
// One cell is one glyph of the 8x14 EGA font, blitted 1:1. The backing store is
// therefore the EGA text-mode framebuffer exactly: 640x350, square pixels, as
// Zeta renders it. Any other CELL_W/CELL_H resamples the glyph and the atlas
// bleeds neighbouring characters into the cell; CSS does the upscale instead.
const CELL_W = 8;
const CELL_H = 14;
const WIDTH = COLS * CELL_W;
const HEIGHT = ROWS * CELL_H;

const MessageTypeJoin = "join";
const MessageTypeInput = "input";
const MessageTypeSnapshot = "snapshot";
const MessageTypeDiff = "diff";
const MessageTypeEvent = "event";
const MessageTypeBoardChange = "boardChange";
const MessageTypeDebugCommand = "debugCommand";
const MessageTypeScrollReply = "scrollReply";
const MessageTypeQuitReply = "quitReply";
const MessageTypeHighScoreName = "highScoreName";
const MessageTypeSaveFilename = "saveFilename";
const MessageTypeEditorEnter = "editorEnter";
const MessageTypeEditorExit = "editorExit";
const MessageTypeEditorInspect = "editorInspect";
const MessageTypeEditorPresence = "editorPresence";
const MessageTypeEditorLease = "editorLease";
const MessageTypeEditorSnapshot = "editorSnapshot";
const MessageTypeEditorEdit = "editorEdit";
const MessageTypeEditorDiff = "editorDiff";
const MessageTypeEditorProperty = "editorProperty";
const MessageTypeEditorProperties = "editorProperties";
const MessageTypeEditorStat = "editorStat";
const MessageTypeEditorStatSettings = "editorStatSettings";
const MessageTypeEditorProgram = "editorProgram";
const MessageTypeEditorProgramText = "editorProgramText";
const MessageTypeEditorProgramSave = "editorProgramSave";
const MessageTypeEditorBoard = "editorBoard";
const MessageTypeEditorBoardData = "editorBoardData";
const MessageTypeEditorWorld = "editorWorld";
const MessageTypeEditorWorldData = "editorWorldData";
const MessageTypeEditorSaveResult = "editorSaveResult";
const MessageTypeEditorTestPlay = "editorTestPlay";
const MessageTypeChat = "chat";
const MessageTypeAnnounce = "announce";
// "Stop showing me this player": sent by the roster window, answered
// only to the sender. The suppression itself happens on the server, at the chat
// fan-out; nothing here filters a line, because a client-side filter is
// bypassable and would still deliver the text to this machine.
const MessageTypeBlock = "block";
const MessageTypeBlockResult = "blockResult";
// An operator acting on a person for everybody - mute, kick, refuse.
// Where a block is answered only to the sender and never mentioned to its
// target, a sanction is announced to the person it lands on: that is what
// moderationNotice carries, and a notice that ends the session is what stops the
// reconnect backoff from quietly undoing a kick half a second later.
const MessageTypeModerate = "moderate";
const MessageTypeModerateResult = "moderateResult";
const MessageTypeModerationNotice = "moderationNotice";
const MessageTypeProfileRequest = "profileRequest";
const MessageTypeProfileResult = "profileResult";
const MessageTypePrivateMessage = "privateMessage";
const MessageTypePrivateResult = "privateMessageResult";
const MessageTypeFollow = "follow";
const MessageTypeFollowResult = "followResult";
const MessageTypeReplayControl = "replayControl";
const MessageTypeReplayError = "replayError";
const MessageTypeChallengeResult = "challengeResult";
const MessageTypeChallengeError = "challengeError";

// GameDebugPrompt's PromptString(63, 5, 0x1E, 0x0F, 11, PROMPT_ANY, ...).
// The rest of that geometry lives in modal.ts, which owns every prompt's layout.
const DEBUG_PROMPT_WIDTH = 11;

// ElementDefs[E_PLAYER].Character / .Color (elements.go:1268-1269), used by the
// pause blink.
const CHAR_PLAYER = 0x02;
const COLOR_PLAYER = 0x1f;
// SoundHasTimeElapsed(TickTimeCounter, 25) in GAME.PAS:1520. A TimerTick is 6
// hundredths of a second (SOUNDS.PAS:172), so the blink toggles every 250ms.
const PAUSE_BLINK_MS = 250;
// SoundHasTimeElapsed(TickTimeCounter, 15) in EDITOR.PAS's cursor blink: 15
// hundredths of a second per cursorBlinker phase.
const EDITOR_BLINK_MS = 150;
const COMMAND_SOUND = "B".charCodeAt(0);

type ScreenCell = {
  x: number;
  y: number;
  ch: number;
  color: number;
  /**
   * The element the server says is SHOWING here (gamevars.go's E_* numbers), or
   * 0 when the board is holding it back. The text screen never needs it -- a
   * glyph is a glyph -- but the 3D view cannot tell a fake wall from a wall
   * without it, because ElementDefs draws the fake with the normal wall's own
   * character, and cannot tell water from a shaded wall either.
   *
   * The wire tag is `element,omitempty`, so a square going from fake back to
   * empty arrives with no field at all. Every write below therefore defaults it
   * to 0 rather than leaving whatever was there: an absent field means zero,
   * never "unchanged".
   */
  element?: number;
};

type PlayerSnapshot = {
  id: number;
  statId: number;
  x: number;
  y: number;
  health: number;
  /** Both `omitempty` on the wire: absent means the vanilla player. */
  name?: string;
  color?: string;
  handle?: string;
  hasProfile?: boolean;
};

type HudSnapshot = {
  health: number;
  ammo: number;
  gems: number;
  torches: number;
  torchTicks: number;
  energizerTicks: number;
  score: number;
  keys: boolean[];
  boardTimeSec: number;
  boardTimeHsec: number;
  timeLimitSec: number;
  soundEnabled: boolean;
};

type ProtocolEvent = {
  type: string;
  statId?: number;
  playerStatId?: number;
  title?: string;
  lines?: string[];
  filename?: string;
  /** Set on "saveResult" when the save was refused; absent means it worked. */
  error?: string;
  score?: number;
  listPos?: number;
  notes?: number[];
  priority?: number;
  x?: number;
  y?: number;
  toBoard?: number;
  entryX?: number;
  entryY?: number;
  paused?: boolean;
  /** Raw tone frequency on a "walkClick" event - bypasses SoundQueue entirely. */
  freqHz?: number;
};

type SnapshotMessage = {
  type: typeof MessageTypeSnapshot;
  world?: string;
  boardId: number;
  tick: number;
  seed: number;
  hash: number;
  you: PlayerSnapshot;
  players: PlayerSnapshot[];
  hud: HudSnapshot;
  screen: ScreenCell[];
  events?: ProtocolEvent[];
  resumeToken?: string;
  /**
   * Which of `players` this client has already blocked, set on the arrival
   * snapshots (join, resume, world transit) only. Absent from a board-change
   * snapshot, which is why it is merged rather than assigned.
   */
  blockedPlayers?: number[];
  followedPlayers?: number[];
  /**
   * Whether this connection's account is on the server's moderator allowlist.
   * It only decides what the Players window OFFERS: the server checks
   * the allowlist again on every action, so setting it here buys nothing.
   */
  operator?: boolean;
  /**
   * The challenge this frame belongs to and the run's server-minted key.
   * The key is not a world name and cannot be derived by the client,
   * so it is stored and presented on a reconnect to reclaim THIS attempt.
   */
  challenge?: string;
  challengeRun?: string;
  /** M38.7: on a replay's arrival snapshots, "assisted" for a judged TAS run. */
  replayDivision?: string;
  /**
   * This frame is addressed to a WATCHER, not a player. It carries no
   * `you`, no HUD and no events; it is what puts this client into read-only
   * mode. Said by the server rather than inferred here, because the one time a
   * guess would be wrong is a malformed frame - and the wrong guess is a
   * browser sampling input into a room it is not in.
   */
  spectator?: boolean;
  /** How many people are watching this board, counting us. Absent means zero. */
  watchers?: number;
};

type DiffMessage = {
  type: typeof MessageTypeDiff;
  boardId: number;
  tick: number;
  hash: number;
  cells?: ScreenCell[];
  players?: PlayerSnapshot[];
  hud?: HudSnapshot;
  events?: ProtocolEvent[];
  /**
   * How many people are watching this board. It rides every frame, so
   * an absent value means nobody rather than "unchanged".
   */
  watchers?: number;
};

type EventMessage = {
  type: typeof MessageTypeEvent;
  boardId?: number;
  tick?: number;
  event: ProtocolEvent;
};

type BoardChangeMessage = {
  type: typeof MessageTypeBoardChange;
  snapshot: SnapshotMessage;
};

type ChatMessage = {
  type: typeof MessageTypeChat;
  from: string;
  /**
   * The sender's PlayerID, absent from anything the server says on its own
   * behalf. It is what makes a chat line
   * addressable - `from` is a display name, and display names are neither unique
   * nor claimed.
   */
  playerId?: number;
  text: string;
};

type PrivateMessage = {
  type: typeof MessageTypePrivateMessage;
  from?: string;
  fromId?: number;
  to?: string;
  toId?: number;
  playerId?: number;
  text: string;
  outgoing?: boolean;
};

type PrivateResultMessage = {
  type: typeof MessageTypePrivateResult;
  playerId?: number;
  delivered: boolean;
  text: string;
};

type BlockResultMessage = {
  type: typeof MessageTypeBlockResult;
  playerId: number;
  name?: string;
  blocked: boolean;
  durable: boolean;
  text: string;
};

type FollowResultMessage = {
  type: typeof MessageTypeFollowResult;
  playerId?: number;
  name?: string;
  followed: boolean;
  text: string;
};

type AnnounceMessage = {
  type: typeof MessageTypeAnnounce;
  text: string;
  seconds?: number;
};

type ModerateResultMessage = {
  type: typeof MessageTypeModerateResult;
  action: string;
  playerId: number;
  name?: string;
  applied: boolean;
  durable: boolean;
  text: string;
};

// What a moderated PLAYER is told. `ended` marks the sanctions that finish this
// session - a kick, a refusal, and a refused account's rejected reconnect - and
// the client has to honour it, or the reconnect backoff walks the player it just
// removed straight back into the room.
type ModerationNoticeMessage = {
  type: typeof MessageTypeModerationNotice;
  action: string;
  text: string;
  ended?: boolean;
};

type ProfileResultMessage = {
  type: typeof MessageTypeProfileResult;
  playerId: number;
  name?: string;
  handle?: string;
  lines: string[];
};

type ReplayErrorMessage = {
  type: typeof MessageTypeReplayError;
  text: string;
};

type AuthStatus = {
  enabled: boolean;
  authenticated: boolean;
  id?: string;
  name?: string;
  email?: string;
  // M37.10: the claimed username, and whether this server requires one.
  username?: string;
  requireUsername?: boolean;
};

type EditorSnapshotMessage = {
	type: typeof MessageTypeEditorSnapshot;
	memberId?: string;
	readOnly?: boolean;
	boardId: number;
	screen: ScreenCell[];
	inspect: EditorInspect;
	properties: EditorProperties;
	menus?: EditorElementMenu[];
	presence?: EditorPresence[];
	// The membership token, on the entry snapshot only.
	resumeToken?: string;
};

type EditorInspectMessage = {
  type: typeof MessageTypeEditorInspect;
  inspect: EditorInspect;
};

type EditorPresenceMessage = {
  type: typeof MessageTypeEditorPresence;
  members: EditorPresence[];
};

type EditorDiffMessage = {
  type: typeof MessageTypeEditorDiff;
  memberId?: string;
  // The board these cells belong to. Members edit different boards of
  // one world, so a diff for another board must not paint over ours.
  boardId?: number;
  cells: ScreenCell[];
  inspect: EditorInspect;
};

// screen is absent for the members of the session looking at another board:
// the properties still reach them for their board list and the world
// name, but the frame belongs to the board the change was made on.
type EditorPropertiesMessage = {
  type: typeof MessageTypeEditorProperties;
  properties: EditorProperties;
  screen?: ScreenCell[];
};

type EditorStatSettingsMessage = {
  type: typeof MessageTypeEditorStatSettings;
  inspect: EditorInspect;
  cells: ScreenCell[];
};

// OopLabel / OopWarning are the authoring aids the server computes with the
// real ZZT-OOP tokenizer: the object's :labels and advisory diagnostics.
type OopLabel = { name: string; line: number };
type OopWarning = { line: number; message: string };

type EditorProgramTextMessage = {
  type: typeof MessageTypeEditorProgramText;
  statId: number;
  prompt: string;
  lines: string[];
  labels?: OopLabel[];
  warnings?: OopWarning[];
};

// EditorBoardDataMessage carries an exported board as base64 .BRD bytes; the
// client turns it into a browser download (EditorTransferBoard's export half).
type EditorBoardDataMessage = {
  type: typeof MessageTypeEditorBoardData;
  name: string;
  data: string;
};

// EditorWorldDataMessage carries a downloaded world as base64 .ZZT bytes; the
// client turns it into a browser download the creator owns as a portable file.
type EditorWorldDataMessage = {
  type: typeof MessageTypeEditorWorldData;
  name: string;
  data: string;
};

// EditorSaveResultMessage reports the outcome of publishing or a refused upload.
type EditorSaveResultMessage = {
  type: typeof MessageTypeEditorSaveResult;
  world?: string;
  error?: string;
};

type EditorTestPlayMessage = {
  type: typeof MessageTypeEditorTestPlay;
  world?: string;
  error?: string;
};

type ServerMessage = SnapshotMessage | DiffMessage | EventMessage | BoardChangeMessage | ChatMessage | PrivateMessage | PrivateResultMessage | AnnounceMessage | BlockResultMessage | FollowResultMessage | ModerateResultMessage | ModerationNoticeMessage | ProfileResultMessage | ReplayErrorMessage | EditorSnapshotMessage | EditorInspectMessage | EditorPresenceMessage | EditorLeaseMessage | EditorDiffMessage | EditorPropertiesMessage | EditorStatSettingsMessage | EditorProgramTextMessage | EditorBoardDataMessage | EditorWorldDataMessage | EditorSaveResultMessage | EditorTestPlayMessage | ChallengeResultMessage | ChallengeErrorMessage | WorkbenchStatusMessage | WorkbenchScriptMessage | WorkbenchSubmitMessage | WorkbenchErrorMessage;

type InputMessage = {
  type: typeof MessageTypeInput;
  playerId: number;
  seq: number;
  keymask?: number;
  key?: number;
};

// Zeta's 8x14 EGA font (fonts/pc_ega.png upstream): 256 glyphs as 32 columns by
// 8 rows, CP437 order, so glyph N sits at (N%32, N/32). Character codes go to
// the sheet directly - there is no Unicode round trip.
import pcEgaUrl from "./pc_ega.png";
import { ScrollQueue, type PendingScroll } from "./scroll_queue";
import { joinRefusalFrom, type JoinRefusal } from "./join_refusal";
import { eyeLevelWalkMask, facingMask, isCameraKey, lookStepFor } from "./view3d/input3d";

const GLYPH_COLS = 32;

const fontImg = new Image();
fontImg.src = pcEgaUrl;
let fontCanvases: HTMLCanvasElement[] = [];
let fontSourceCanvas: HTMLCanvasElement | null = null;
const fontCanvasCache = new Map<string, HTMLCanvasElement[]>();

function buildFontCanvases(palette: string): HTMLCanvasElement[] {
  if (!fontSourceCanvas) {
    return [];
  }
  const cached = fontCanvasCache.get(palette);
  if (cached) {
    return cached;
  }
  const canvases: HTMLCanvasElement[] = [];
  for (let i = 0; i < 16; i++) {
    const canvas = document.createElement("canvas");
    canvas.width = fontSourceCanvas.width;
    canvas.height = fontSourceCanvas.height;
    const ctx = canvas.getContext("2d");
    if (ctx) {
      ctx.imageSmoothingEnabled = false;
      ctx.drawImage(fontSourceCanvas, 0, 0);
      ctx.globalCompositeOperation = "source-in";
      ctx.fillStyle = paletteColor(palette as ComfortPreferences["palette"], i);
      ctx.fillRect(0, 0, canvas.width, canvas.height);
    }
    canvases.push(canvas);
  }
  fontCanvasCache.set(palette, canvases);
  return canvases;
}

function refreshFontPalette() {
  const comfort = readEffectiveComfort();
  fontCanvases = buildFontCanvases(comfort.palette);
}

fontImg.onload = () => {
  const tempCanvas = document.createElement("canvas");
  tempCanvas.width = fontImg.width;
  tempCanvas.height = fontImg.height;
  const tempCtx = tempCanvas.getContext("2d");
  if (!tempCtx) return;

  tempCtx.drawImage(fontImg, 0, 0);
  const imgData = tempCtx.getImageData(0, 0, tempCanvas.width, tempCanvas.height);
  const data = imgData.data;

  // The sheet is black-on-white 1-bit. Punch the background out so the tint
  // below only lands on the glyph, and force the ink to pure white so
  // "source-in" yields the palette colour undarkened.
  for (let i = 0; i < data.length; i += 4) {
    if (data[i] + data[i + 1] + data[i + 2] < 50) {
      data[i + 3] = 0;
    } else {
      data[i] = 255;
      data[i + 1] = 255;
      data[i + 2] = 255;
      data[i + 3] = 255;
    }
  }
  tempCtx.putImageData(imgData, 0, 0);

  // One pre-tinted sheet per EGA foreground colour, so drawing a cell is a
  // single blit with no per-frame compositing.
  fontSourceCanvas = tempCanvas;
  fontCanvasCache.set("vanilla", buildFontCanvases("vanilla"));
  refreshFontPalette();
  drawScreen();
};

const app = document.querySelector<HTMLDivElement>("#app");
if (!app) {
  throw new Error("missing app root");
}

app.innerHTML = `
  <div class="canvas-wrap">
    <canvas data-view3d hidden></canvas>
    <canvas data-screen width="${WIDTH}" height="${HEIGHT}" tabindex="0"></canvas>
  </div>
`;

const canvas = query<HTMLCanvasElement>("[data-screen]");
const ctx = canvas.getContext("2d");
if (!ctx) {
  throw new Error("canvas context unavailable");
}
const screenCtx = ctx;
// Glyphs blit 1:1, so this has no effect at CELL_W x CELL_H; it keeps any other
// scale from bleeding neighbouring glyphs of the atlas into a cell.
screenCtx.imageSmoothingEnabled = false;

let ws: WebSocket | null = null;
let playerId = 0;
let myStatId = -1;
let seq = 0;
let lastMask = 0;
let inputTimer = 0;
let retryTimer = 0;
// reconnectAttempt drives the capped backoff. It resets to zero the
// moment a connection is established, so a brief blip retries fast and only a
// prolonged outage backs off.
let reconnectAttempt = 0;
let connected = false;
const pressed = new Set<string>();
const zztSound = new ZztSound();
// The synth, exposed for live diagnosis: `zztSound.diagnostics()` in DevTools
// says whether the AudioContext is running.
(window as unknown as { zztSound: ZztSound }).zztSound = zztSound;

// The client's modes. "title" is GameTitleLoop - no socket, no player, the
// monitor sidebar over a static board 0. "playing" is GamePlayLoop: joined to a
// room, streaming diffs; 'P' enters, quitting leaves. "editor" is an
// EditorSession, and "watching" is a room this browser renders and does not play.
type Mode = "title" | "playing" | "editor" | "watching";
let mode: Mode = "title";

// `watching` is the INTENT and `mode` is the screen. They come apart on a
// reconnect: a dropped socket puts the screen on a notice, and the intent is
// what makes the retry send another spectate join instead of quietly walking
// into the room as a player.
let watching = false;
let replaying = false;
// `workbench` is the TAS workbench intent (M38.6): a watcher's screen over a
// session the server simulates, steered by ops rather than by input. Reset
// wherever `replaying` is, so the next socket never opens as ?workbench=.
let workbench = false;
let workbenchStatus: WorkbenchStatusMessage | null = null;
let workbenchNotice = "";
let watcherCount = 0;
let replayID = "";
let replayTick = 0;
let replayStartTick = 0;
// The division the replay's run was measured for, from its arrival snapshot:
// "assisted" for a judged TAS script, which the sidebar then says (M38.7).
let replayDivision = "";
let watchLive = false;
let watchLiveEntries: WatchLiveLineupEntry[] = [];
let watchLiveIndex = -1;
let watchLiveTimer = 0;
let watchLiveSwitching = false;
let watchLiveLabel = "";
let watchLiveEmbed = false;
// Challenge state. `challengeID` is the catalogue id this browser is
// playing or looking at, and `challengeRun` is the server-minted run key a
// reconnect presents - the key is not a world name, so it cannot be derived and
// must be remembered. `challengeGhost` is a LOCAL overlay track and
// `challengeElapsed` is how many ticks this attempt has drawn, which is what the
// ghost is indexed by.
let challengeMode = false;
let challengeID = "";
let challengeRun = "";
let challengeLanding: ChallengeResponse | null = null;
let challengeGhost: ChallengeGhostTrack | null = null;
let challengeElapsed = 0;
let challengeFinished = false;
// The board this browser is standing on, from the last frame. Only the ghost
// reads it: a track carries board ids, and a ghost from another board must not
// be drawn onto this one.
let playBoardId = 0;

/**
 * Track the board this browser is standing on, and bring a ghost home when it
 * changes.
 *
 * A ghost is a place on THIS board. Walking your body through a passage takes
 * it somewhere else, and a camera left hovering over a board nobody is on is
 * not a view of anything -- so a board change ends the ghost, exactly as V
 * does (view3d/index.ts: "a board change and V both do it").
 */
function setPlayBoardId(next: number) {
  if (next !== playBoardId && view3d !== null) {
    // A new board, not a walk: snap() rather than the rig's smoothing toward
    // your body (1 - exp(-dt*10)), which after a passage would fly the camera
    // across the board and through every wall between the two squares.
    view3d.snap();
    // A ghost is a place on THIS board, so a board change ends it, exactly as V
    // does.
    if (view3d.ghost) {
      view3d.leaveGhost();
      drawView3DRows();
    }
  }
  playBoardId = next;
}
// The on-screen control bar, or null on anything without touch
// points. Declared here rather than at its construction site because
// syncTouchControls() below is reached from drawScreen(), which runs before that
// site - a `const` there would be in its temporal dead zone for the first frame.
let touchControls: TouchControls | null = null;
let worldName = "Untitled";
let titleFriendlyName = "Untitled";
let nickname = "browser";
// The live roster, from the join snapshot and every diff. It is what
// playerTintCells paints from, and it is per-board: the server only ever sends
// the players on the board this client is looking at.
let roster: PlayerSnapshot[] = [];

const EMPTY_CELL_SET: ReadonlySet<number> = new Set();

// A sign taller than this is a wall of text; the first lines are the ones that
// name the place. White on blue, ZZT's own colour for a thing being told to you.
const SIGN_READOUT_LINES = 3;
const SIGN_READOUT_FG = 0x0f;
const SIGN_READOUT_BG = 0x01;

// --- the 3D view ------------------------------------------------------------
//
// A second painter for the board half of `cells`. It is loaded on demand: three
// .js is most of half a megabyte and most players never ask for it, so the
// module is behind an `await import()` and the everyday bundle does not carry
// it. Until somebody presses V there is no scene, no rig and no frame loop.
let view3d: import("./view3d").View3D | null = null;
let view3dLoading = false;

/**
 * setMode is the one way the client changes what it is showing. Leaving play
 * stops the 3D view's animation loop, so its GL canvas is never left over the
 * next screen; returning to play restarts it if the player was in 3D. The rig
 * keeps its mode, so the choice of view survives the trip.
 */
function setMode(next: Mode) {
  if (view3d && view3d.rig.mode === "world") {
    if (next !== "playing") {
      view3d.stop();
    } else if (mode !== "playing") {
      view3d.start();
    }
  }
  mode = next;
}

/** True when the world is what the board columns are showing. */
function view3dOn(): boolean {
  return view3d !== null && view3d.rig.mode === "world" && mode === "playing";
}



const view3dCanvas = query<HTMLCanvasElement>("[data-view3d]");

/**
 * syncView3DCanvas puts the GL canvas exactly over the board columns of the
 * text screen. The screen canvas is letterboxed inside the wrap, so its client
 * rect -- not the wrap's -- is what the board is measured from, and the board
 * is the first BOARD_COLS of COLS.
 */
function syncView3DCanvas() {
  if (!view3d) {
    return;
  }
  const screenRect = canvas.getBoundingClientRect();
  const wrapRect = canvas.parentElement?.getBoundingClientRect();
  if (!wrapRect || screenRect.width === 0) {
    return;
  }
  const width = screenRect.width * (BOARD_COLS / COLS);
  view3dCanvas.style.left = `${screenRect.left - wrapRect.left}px`;
  view3dCanvas.style.top = `${screenRect.top - wrapRect.top}px`;
  view3dCanvas.style.width = `${width}px`;
  view3dCanvas.style.height = `${screenRect.height}px`;
  view3d.resize(width, screenRect.height);
}

/**
 * toggleView3D is V (and 3): the text screen, or the board with depth.
 *
 * The first press pays for the module and the font texture, so it is async and
 * the view arrives a frame or two later; every press after that is immediate.
 * Held keys are dropped on the way through, because a mask assembled under one
 * view's rules must not be delivered under the other's.
 */
async function toggleView3D() {
  if (mode !== "playing" || view3dLoading) {
    return;
  }
  stopHeldInput();
  if (!view3d) {
    view3dLoading = true;
    try {
      const module = await import("./view3d");
      view3d = await module.createView3D(view3dCanvas);
      view3d.onTextChanged = () => drawScreen();
      // The text screen is sized entirely by CSS (aspect-ratio: 640/350) and
      // needs no resize handler. A GL drawing buffer does, so the view brings its
      // own observer, watching the canvas it must stay glued to.
      new ResizeObserver(() => syncView3DCanvas()).observe(canvas);
    } finally {
      view3dLoading = false;
    }
  }
  const next = view3d.rig.mode === "world" ? "classic" : "world";
  if (next === "world") {
    // Choosing 3D is choosing to stand in the board rather than look down at
    // it, so V arrives at eye level rather than at an orbit camera.
    view3d.rig.cycle();
    view3d.snap();
    feedView3D();
    view3d.start();
    syncView3DCanvas();
  } else {
    view3d.rig.setMode("classic");
    view3d.stop();
  }
  // The rows say where 3 goes next, so they change when it is pressed. Written
  // here rather than from drawScreen: they go through writeText into `cells`,
  // and a write on every repaint would tell feedView3D the board had changed
  // and rebuild the scene's geometry every frame.
  drawView3DRows();
  drawScreen();
}

/**
 * feedView3D hands the view the model it draws, and only when that model has
 * actually moved.
 *
 * The guard is not an optimisation. The view calls back into drawScreen when it
 * has lifted new words out of the board, and drawScreen feeds the view; feeding
 * unconditionally would mark the scene dirty on every callback and rebuild the
 * whole board's geometry every frame, forever. cellsRevision is what makes the
 * pair terminate: it moves when a cell is written, and a repaint writes none.
 */
let cellsRevision = 0;
let view3dFedRevision = -1;
let view3dFedPos = "";

function feedView3D() {
  if (!view3d) {
    return;
  }
  const pos = `${myX},${myY},${roster.length}`;
  if (cellsRevision === view3dFedRevision && pos === view3dFedPos) {
    return;
  }
  view3dFedRevision = cellsRevision;
  view3dFedPos = pos;
  view3d.update({
    cells,
    roster,
    me: myX > 0 ? { x: myX, y: myY } : null,
  });
}
// Screen-cell index -> the RGB behind a player's smiley there. Rebuilt whenever
// the roster or the screen changes; consulted by drawScreen after the overlay.
const playerTints = new Map<number, string>();
let authStatus: AuthStatus = { enabled: false, authenticated: false };
// M37.8: the latest /api/auth/me read, so the launch prompt can wait for it
// without starting a second one.
let authStatusReady: Promise<void> = Promise.resolve();
// The signed-in player's account-wide preferences, or null for a guest,
// a signed-in player who has never chosen anything, and a read that failed.
// null is what sends readStoredPlayerColor back to localStorage.
let accountPrefs: AccountPreferences | null = null;
let accountPrefsLoaded = false;
// leavingToTitle suppresses the reconnect that a dropped socket normally
// triggers: a socket we closed on purpose must not come back.
let leavingToTitle = false;
// Occupancy: how many people are playing or editing, server-wide for the
// title screen and per-world for the picker. Server-observed presentation state -
// it never enters the simulation. See refreshOccupancy.
let serverOccupancy: ServerOccupancy = NO_OCCUPANCY;
let worldPickerEntries: WorldSearchEntry[] = [];
let worldPickerShelves: WorldShelf[] = [];
let occupancyTimer = 0;

// While a modal is up, gameplay keys are swallowed (handleModalKey is the only
// consumer). The simulation does NOT pause behind it (M1.3 deviation), so
// the board keeps updating underneath and the modal is painted as an overlay
// rather than by saving/restoring cells.
let modal: Modal | null = null;
let bindingCaptureAction: KeyAction | "" = "";
const mobileTextInput = new MobileTextInputBridge(document);
// Per-player pause: the server tells us via PauseEvent whether OUR stat
// is paused. The room keeps running for everyone else, so this is presentation
// only - we draw what vanilla's GamePlayLoop pause branch drew.
let paused = false;
let pauseBlink = false;
let pauseTimer = 0;
// The high-score chain is three modals deep: the list with "-- You! --", the
// name popup, then the finished list. Each opens as the previous one closes.
let pendingHighScore = false;
let returnToTitleOnClose = false;
// Set while the "Deep link" refusal window is up, so closing it drops the
// visitor into the world picker instead of leaving them at a title screen they
// did not ask for. Same shape as returnToTitleOnClose above.
let showWorldsOnClose = false;
let highScoreTimer = 0;
let myX = 0;
let myY = 0;
const overlay = new Map<number, { ch: number; color: number }>();
const cells: ScreenCell[] = Array.from({ length: COLS * ROWS }, (_, i) => ({
  x: i % COLS,
  y: Math.floor(i / COLS),
  ch: 32,
  color: 0x1f,
  element: 0,
}));

// The board-change fade. While `boardTransition` is set, drawScreen renders the
// viewport through it: the outgoing board (`transitionOld`) dissolves into purple
// blocks, then the incoming board (the live `cells`) is revealed in the same
// order. The incoming board is applied to `cells` up front, so diffs arriving
// mid-fade land normally and the final frame is always the true board.
let boardTransition: TransitionState | null = null;
let transitionOld = new Map<number, { ch: number; color: number }>();
let transitionRaf = 0;
// Fill + reveal together, ~vanilla's brief dissolve.
const TRANSITION_DURATION_MS = 420;

let hasPromptedNameOnLaunch = false;
const LAUNCH_NAME_PROMPT = "Welcome to ZZTMMO! Type your name and press Enter.";
const WORLD_SEARCH_TITLE = "Choose a World";

// The launch sequence: name, then world, then play. Nothing joins a room until
// a world is chosen, so the animated title board keeps running underneath.
//
// The name prompt still comes first on a deep link. /play/<world> changes
// which world the visitor lands on, not who the server thinks they are, and the
// OAuth return round-trips this same path - so a visitor who signs in from a
// deep-linked title screen comes back through here and lands there again.
function promptNicknameOnLaunch() {
  if (hasPromptedNameOnLaunch) {
    return;
  }
  if (isWatchLivePath(window.location.pathname)) {
    hasPromptedNameOnLaunch = true;
    void openLaunchDestination();
    return;
  }
  hasPromptedNameOnLaunch = true;
  // M37.10: a signed-in player who already has a username is never shown the
  // box, not even for a frame. /api/auth/me is a local read, so it is waited
  // for, but only briefly: a slow answer still gets the box at once.
  void Promise.race([authStatusReady, new Promise((resolve) => window.setTimeout(resolve, 1500))]).then(() => openLaunchBox());
}

// problem is the line a second try shows: M37.11's "that name is taken".
function openLaunchBox(buffer = "", problem = "") {
  if (authStatus.authenticated && authStatus.requireUsername && authStatus.username) {
    nickname = authStatus.username;
    void openLaunchDestination();
    return;
  }
  const prompt: Modal = {
    kind: "popupEntry",
    question: LAUNCH_NAME_PROMPT,
    buffer,
    hint: problem || undefined,
    onSubmit: (name) => {
      const typed = name ? name.trim() : "";
      if (!typed) {
        nickname = "player" + Math.floor(Math.random() * 1000);
        void openLaunchDestination();
        return;
      }
      void guestNameReserved(typed).then((reserved) => {
        if (reserved) {
          openLaunchBox(typed, RESERVED_NAME_TEXT);
          return;
        }
        nickname = typed;
        void openLaunchDestination();
      });
    },
    y: POPUP_Y_CENTERED,
  };
  openModal(prompt);
  // M37.8: sign-in is offered in the same box, never in front of it. Typing a
  // name and pressing Enter is the whole path for a guest; a server with sign-in
  // adds one quiet line under the field, and Tab (or the phone bar's Google
  // button) takes it. If /api/auth/me was slow the box opened without it, and
  // learns about sign-in when the answer comes.
  void authStatusReady.then(() => offerLaunchSignIn(prompt));
}

// M37.11: a guest may not take a signed-in player's username. The server
// refuses such a join anyway; asking first lets the box say so and stay open.
const RESERVED_NAME_TEXT = "That name belongs to a signed-in player. Try another.";

async function guestNameReserved(name: string): Promise<boolean> {
  if (!authStatus.requireUsername || authStatus.authenticated) {
    return false;
  }
  try {
    const response = await fetch("/api/names/reserved?name=" + encodeURIComponent(name));
    if (!response.ok) {
      return false;
    }
    const body = (await response.json()) as { reserved?: boolean };
    return body.reserved === true;
  } catch {
    return false;
  }
}

function offerLaunchSignIn(prompt: Modal) {
  if (modal !== prompt || prompt.kind !== "popupEntry") {
    return;
  }
  if (authStatus.authenticated && authStatus.requireUsername) {
    // M37.10: a signed-in player is known by their username. With one, the
    // box has nothing to ask; without one, it asks for one.
    if (authStatus.username) {
      closeModal();
      nickname = authStatus.username;
      void openLaunchDestination();
      return;
    }
    askForUsername(prompt, USERNAME_RULE);
    return;
  }
  // A signed-in visitor on a server that does not require a username, and a
  // server without sign-in, both get today's box unchanged.
  if (authStatus.authenticated || !authStatus.enabled) {
    return;
  }
  // A second try's problem line keeps the row; Tab still signs in.
  prompt.hint = prompt.hint || (touchControls ? "Optional: tap Google below to sign in." : "Optional: press Tab to sign in with Google.");
  prompt.onSignIn = startGoogleSignIn;
  refreshOpenModal();
}

const USERNAME_PROMPT = "Choose a username and press Enter.";
const USERNAME_RULE = "3 to 16 letters, digits or _. Everyone sees it.";

// askForUsername turns the launch box into the username box (M37.10). Enter
// claims the name; the server says whether it is free. Escape signs out and
// puts the guest box back, so nobody is stuck here.
function askForUsername(prompt: Modal, hint: string) {
  if (prompt.kind !== "popupEntry") {
    return;
  }
  prompt.question = USERNAME_PROMPT;
  prompt.hint = hint;
  prompt.onSignIn = undefined;
  prompt.onSubmit = (text) => {
    if (text === null) {
      void fetch("/api/auth/logout", { method: "POST" }).then(async () => {
        await refreshAuthStatus();
        hasPromptedNameOnLaunch = false;
        promptNicknameOnLaunch();
      });
      return;
    }
    void submitUsername(text.trim());
  };
  if (modal !== prompt) {
    openModal(prompt);
  } else {
    refreshOpenModal();
  }
}

async function submitUsername(username: string) {
  const current = accountPrefs?.profile ?? EMPTY_ACCOUNT_PROFILE;
  const claim = await claimUsername(fetch, { ...current, handle: username });
  if (!claim.prefs) {
    askForUsername(launchBox(username), usernameClaimProblem(claim.status));
    return;
  }
  accountPrefs = claim.prefs;
  await refreshAuthStatus();
  nickname = authStatus.username || claim.prefs.profile.handle;
  void openLaunchDestination();
}

// launchBox is a fresh launch box holding what was typed, for a second try.
function launchBox(buffer: string): Modal {
  return { kind: "popupEntry", question: USERNAME_PROMPT, buffer, onSubmit: () => {}, y: POPUP_Y_CENTERED };
}

function refreshOpenModal() {
  mobileTextInput.sync(modal, routeMobileModalInput);
  paintOverlay();
  drawScreen();
}

// startGoogleSignIn leaves for Google and comes back to this same address, so a
// deep link or a challenge survives the round trip.
function startGoogleSignIn() {
  window.location.href = "/api/auth/google/start?return=" + encodeURIComponent(window.location.pathname + window.location.search);
}

// openLaunchDestination is where a page load lands once the visitor has a name:
// the world their URL names, the first-visit welcome world, or the picker.
//
// It resolves the name through /api/worlds rather than trusting the URL, so the
// deep link opens the same world the join path would, and a name that is not
// joinable is refused here, before any socket exists.
type LaunchDestination = "play" | "watch";

async function openLaunchDestination() {
  if (isWatchLivePath(window.location.pathname)) {
    await startWatchLive();
    return;
  }

  const replayRequested = replayLinkID(window.location.pathname);
  if (replayRequested) {
    startReplay(replayRequested);
    return;
  }

  // /challenge is today's and /challenge/<id> is a named one. The route
  // is checked BEFORE the world deep links, so a challenge id can never be read
  // as a world name - and an empty id is a real answer here (the server picks
  // today's from its own clock), so it is not treated as a dead link.
  if (isChallengePath(window.location.pathname)) {
    await openChallengeLanding(challengeLinkID(window.location.pathname), { rememberPath: false });
    return;
  }

  let destination: LaunchDestination = "play";
  let requested = deepLinkWorldName(window.location.pathname);
  const watchRequested = watchLinkWorldName(window.location.pathname);
  if (watchRequested) {
    destination = "watch";
    requested = watchRequested;
  } else if (requested && watchRequestedByQuery()) {
    destination = "watch";
  }
  if (!requested) {
    await openDefaultLaunchDestination();
    return;
  }
  let entries: WorldSearchEntry[];
  try {
    entries = await fetchWorldEntries();
  } catch {
    refuseDeepLink(requested, "the server did not answer");
    return;
  }
  const world = resolveDeepLinkWorld(requested, entries);
  if (!world) {
    refuseDeepLink(requested);
    return;
  }
  // enterWorld and nothing else: a deep link must take the same seam the picker
  // takes, which is what stops it becoming the one path that skips the title
  // screen and joins straight into a room.
  await enterWorld(world, destination);
}

async function openDefaultLaunchDestination() {
  const entries = await loadWorldEntriesOrExplain();
  if (!entries) {
    return;
  }
  if (!accountPrefsLoaded) {
    await refreshAuthStatus();
  }
  showWorldEntries(entries);
}

// watchRequestedByQuery honours ?spectate=1 links; the canonical address is
// /watch/<world>.
function watchRequestedByQuery(): boolean {
  return new URLSearchParams(window.location.search).get("spectate") === "1";
}

// A dead link leaves the visitor in a working client: the window says which name
// failed, and closing it opens the picker (showWorldsOnClose, read by closeModal).
function refuseDeepLink(requested: string, reason = "") {
  showWorldsOnClose = true;
  openWindow("Deep link", deepLinkRefusalLines(requested, reason), true);
}

// rememberWorldInPath keeps the address bar shareable: whatever title screen is
// on show, the URL is the link that reaches it. replaceState, not pushState -
// Back should leave the app, not walk a history of title screens.
function rememberWorldInPath(destination: LaunchDestination = "play") {
  if (worldName === "" || worldName === "Untitled") {
    return;
  }
  const path = destination === "watch" ? watchLinkPath(worldName) : deepLinkPath(worldName);
  if (window.location.pathname !== path) {
    const search = destination === "watch" ? "" : window.location.search;
    window.history.replaceState(null, "", path + search);
  }
}

function rememberReplayInPath(id: string) {
  const path = replayLinkPath(id);
  if (window.location.pathname !== path) {
    window.history.replaceState(null, "", path);
  }
}

// Leaving the world puts the path back to the app root, so a reload after
// quitting starts where a first-time visitor starts rather than re-entering the
// world the player just left.
function forgetWorldInPath() {
  if (window.location.pathname !== "/") {
    window.history.replaceState(null, "", "/" + window.location.search);
  }
}

drawScreen();
if ("fonts" in document) {
  document.fonts.ready.then(async () => {
    await showTitle();
    promptNicknameOnLaunch();
  });
} else {
  showTitle().then(() => {
    promptNicknameOnLaunch();
  });
}
canvas.addEventListener("mousedown", handlePointerDown);
canvas.addEventListener("mousemove", handlePointerMove);
canvas.addEventListener(
  "touchstart",
  (event) => {
    // While an editable modal is open on a touch device, keep the soft keyboard
    // up: swallow the tap's default so the focusable (tabindex=0) canvas cannot
    // steal focus and dismiss the keyboard, then (re)focus the hidden input inside
    // this gesture - the one moment iOS will actually raise it. Outside a text
    // modal the tap is left alone.
    if (mobileTextInput.isActive()) {
      event.preventDefault();
    }
    mobileTextInput.noteTouchStart();
  },
  { passive: false },
);
// On-screen controls for phones: ZZT is a keyboard game and a phone has none, so
// the bar's buttons drive the same key handlers a physical key would. No-op on
// desktop (createTouchControls returns null when there is no touch).
touchControls = createTouchControls(document, {
  key(down, code, key) {
    const event = new KeyboardEvent(down ? "keydown" : "keyup", { code, key, bubbles: true, cancelable: true });
    if (down) {
      handleKeyDown(event);
    } else {
      handleKeyUp(event);
    }
  },
  toggleKeyboard() {
    mobileTextInput.toggleKeyboard();
  },
  // The ☰ menu's Save, Help and Quit. Sent as the command byte, exactly
  // what handleKeyDown's commandKey branch sends for the letter on the text
  // screen, so the 3D view's S-is-movement rule cannot turn Save into a step.
  command(action) {
    if (modal || mode !== "playing") {
      return;
    }
    stopHeldInput();
    sendKey(commandByteFor(action));
  },
});
syncTouchControls();
window.addEventListener("mouseup", () => { editor.pointerDrawing = false; });
canvas.addEventListener("keydown", handleKeyDown);
canvas.addEventListener("keyup", handleKeyUp);
// Web Audio starts suspended until a user gesture resumes it. handleKeyDown /
// handlePointerDown resume it only for gestures on the canvas, and the launch
// name popup puts every early touch gesture on the hidden mobile-input overlay
// instead. So audio unlocks from a document-level, capture-phase listener that
// fires no matter what has focus and regardless of the enabled gate.
for (const type of ["pointerdown", "keydown", "touchstart"] as const) {
  document.addEventListener(type, () => zztSound.unlock(), { capture: true, passive: true });
}
window.addEventListener("blur", () => {
  pressed.clear();
  sendInput(0);
});

function query<T extends Element>(selector: string): T {
  const element = document.querySelector<T>(selector);
  if (!element) {
    throw new Error(`missing ${selector}`);
  }
  return element;
}

// titleStream carries the animated title board (engine/title_sim.go). It is an
// EventSource, not a WebSocket: the title screen has no socket by design, and
// the traffic is one-way. Only board columns 0..59 arrive, so it can never
// tread on the sidebar this client draws itself.
let titleStream: EventSource | null = null;

function closeTitleStream() {
  if (titleStream) {
    titleStream.close();
    titleStream = null;
  }
}

function openTitleStream(filename: string) {
  closeTitleStream();
  const source = new EventSource("/api/title/stream?world=" + encodeURIComponent(filename));
  titleStream = source;
  source.onmessage = (event) => {
    // A stream we have replaced, or one that outlived the title screen, must
    // not paint over a live board.
    if (titleStream !== source || mode !== "title") {
      return;
    }
    for (const cell of JSON.parse(event.data) as ScreenCell[]) {
      setCell(cell);
    }
    drawScreen();
  };
  // Without the stream the board simply stays static, and EventSource retries
  // on its own. Nothing to do.
  source.onerror = () => {};
}

// showTitle paints GameTitleLoop's screen: board 0 behind the monitor sidebar.
// The board comes from /api/title rather than the snapshot stream because we
// have no socket yet; the stream then animates it, as vanilla's does.
// titleEpoch numbers showTitle calls, so one that resumes after a newer one
// started knows it is stale.
let titleEpoch = 0;

// leftTitleDuring is showTitle's check after its await. A P pressed
// while /api/title was in flight has already started play, and painting the
// title over it - or opening the title stream and the occupancy poll behind it -
// would leave title residue on the board. startPlay does not change mode (the
// first snapshot does), so the socket it opened is the tell; every other way
// off the title screen changes mode at once.
function leftTitleDuring(epoch: number): boolean {
  return epoch !== titleEpoch || mode !== "title" || ws !== null;
}

async function showTitle() {
  setMode("title");
  modal = null;
  mobileTextInput.close();
  playerId = 0;
  myStatId = -1;
  // The room's roster does not survive leaving it - a stale one would
  // tint squares of a board nobody in it is standing on.
  roster = [];
  // Nor does the block mirror. The server is the authority and this is only
  // ever a mirror of it, so leaving the title screen claims no knowledge rather
  // than a stale one; the next join's snapshot re-states which of the people in
  // the room are blocked, which is what stops "no knowledge" from reading on
  // screen as "nobody is blocked".
  blockedPlayerIds = new Set<number>();
  followedPlayerIds = new Set<number>();
  // Nor does operator status. It comes back on the next join's snapshot,
  // from the allowlist, which is the only thing that decides it.
  isOperator = false;
  // Nor does watching: the title screen is not a room, and leaving one
  // must not leave the reconnect holding an intent to re-enter it.
  watching = false;
  replaying = false;
  workbench = false;
  replayID = "";
  replayTick = 0;
  replayStartTick = 0;
  stopWatchLive();
  watcherCount = 0;
  editor.cursor = { x: 30, y: 12 };
  editor.sidebarMenu = null;
  editor.statPrompt = null;
  zztSound.setEnabled(false);
  setPaused(false);
  setEditorBlinking(false);
  pressed.clear();
  lastMask = 0;
  clearScrolls();
  closeTitleStream();
  const epoch = ++titleEpoch;

  let friendlyName = worldName;
  let streaming = false;
  try {
    const url = worldName === "Untitled" ? "/api/title" : "/api/title?world=" + encodeURIComponent(worldName);
    const response = await fetch(url);
    const title = (await response.json()) as { world: string; filename?: string; screen: ScreenCell[] };
    if (leftTitleDuring(epoch)) {
      return;
    }
    worldName = title.filename || title.world;
    friendlyName = title.world;
    titleFriendlyName = friendlyName;
    replaceCells(title.screen);
    streaming = true;
  } catch {
    // Offline: keep whatever board is on screen and still draw the menu, so
    // the player can retry with 'P'.
  }
  if (leftTitleDuring(epoch)) {
    return;
  }
  drawTitleSidebar(
    writeText,
    friendlyName,
    authDisplayName(),
    authStatus.enabled,
    serverOccupancy,
    readStoredPlayerColor(),
  );
  paintOverlay();
  drawScreen();
  canvas.focus();
  if (streaming) {
    openTitleStream(worldName);
    // Only for a world the server just named: "Untitled" is the placeholder
    // before one is chosen, and a socket for it is refused with a 500.
    if (worldName !== "Untitled") {
      prewarmPlaySocket();
    }
  }
  void refreshAuthStatus();
  // How busy the server is, refreshed for as long as we sit here.
  void refreshOccupancy();
  startOccupancyPolling();
}

async function refreshAuthStatus() {
  const done = refreshAuthStatusNow();
  authStatusReady = done;
  return done;
}

async function refreshAuthStatusNow() {
  accountPrefsLoaded = false;
  try {
    const response = await fetch("/api/auth/me");
    authStatus = (await response.json()) as AuthStatus;
  } catch {
    authStatus = { enabled: false, authenticated: false };
  }
  // Sign-in state and preferences are read together because the second only
  // means anything given the first: signing out must put this browser back on
  // its own localStorage pick in the same breath.
  accountPrefs = authStatus.authenticated ? await fetchAccountPreferences(fetch) : null;
  accountPrefsLoaded = true;
  refreshFontPalette();
  if (mode === "title") {
    drawTitleSidebar(
      writeText,
      titleFriendlyName,
      authDisplayName(),
      authStatus.enabled,
      serverOccupancy,
      readStoredPlayerColor(),
    );
    paintOverlay();
    drawScreen();
  }
  if (mode === "playing") {
    tryShowFirstTimeHint("players");
  }
}

function authDisplayName(): string {
  if (!authStatus.authenticated) {
    return "";
  }
  // M37.10: the username first, as everyone else sees this player.
  return authStatus.username || authStatus.name || authStatus.email || "";
}

function redrawTitleSidebar() {
  drawTitleSidebar(
    writeText,
    titleFriendlyName,
    authDisplayName(),
    authStatus.enabled,
    serverOccupancy,
    readStoredPlayerColor(),
  );
}

// leaveToTitle ends this player's game: the room already dropped them, so all
// that remains is to close the socket without tripping the reconnect.
function leaveToTitle() {
  leavingToTitle = true;
  stopWatchLive();
  window.clearInterval(inputTimer);
  window.clearTimeout(retryTimer);
  connected = false;
  reconnectAttempt = 0;
  // An intentional exit ends the run: forget its resume token so pressing Play
  // again starts a fresh player rather than reclaiming a room we chose to leave.
  clearResumeToken(safeStorage("sessionStorage"), worldName);
  chatMessages = [];
  currentHintMessage = "";
  if (ws) {
    ws.close();
    ws = null;
  }
  void showTitle();
}

// startPlay's `challenge` option is the one caller that keeps the challenge
// state: startChallengeRun. Every other route into play LEAVES a challenge, or
// the socket for the next world would carry the finished run's key instead of
// `world=`.
function startPlay(options: { challenge?: boolean } = {}) {
  if (!options.challenge) {
    leaveChallenge();
  }
  closeTitleStream();
  stopOccupancyPolling();
  clearScrolls();
  zztSound.setEnabled(true);
  zztSound.resume();
  leavingToTitle = false;
  watching = false;
  replaying = false;
  workbench = false;
  replayID = "";
  replayTick = 0;
  replayStartTick = 0;
  stopWatchLive();
  reconnectAttempt = 0;
  drawSidebar();
  drawScreen();
  connect();
}

// startWatch is startPlay's read-only twin: the same socket to the same
// world, joined as a spectator.
//
// Sound stays off. A watcher receives no events at all - the server shuts that
// channel rather than half-opening it for the one safe member (a room-wide
// #play) - so a watcher with sound enabled would be a client waiting for notes
// that are never sent.
function startWatch(options: { channel?: boolean } = {}) {
  leaveChallenge();
  closeTitleStream();
  stopOccupancyPolling();
  clearScrolls();
  zztSound.setEnabled(false);
  leavingToTitle = false;
  if (!options.channel) {
    stopWatchLive();
  }
  watching = true;
  replaying = false;
  workbench = false;
  replayTick = 0;
  replayStartTick = 0;
  watcherCount = 0;
  reconnectAttempt = 0;
  setMode("watching");
  drawWatchSidebar();
  drawScreen();
  connect();
}

function startReplay(id: string, options: { rememberPath?: boolean; startTick?: number; channel?: boolean } = {}) {
  leaveChallenge();
  closeTitleStream();
  stopOccupancyPolling();
  clearScrolls();
  zztSound.setEnabled(false);
  leavingToTitle = false;
  if (!options.channel) {
    stopWatchLive();
  }
  watching = true;
  replaying = true;
  workbench = false;
  watcherCount = 0;
  replayID = id;
  replayTick = 0;
  replayStartTick = options.startTick ?? 0;
  replayDivision = "";
  reconnectAttempt = 0;
  setMode("watching");
  if (options.rememberPath !== false) {
    rememberReplayInPath(id);
  }
  drawWatchSidebar();
  drawScreen();
  connect();
}

async function startWatchLive() {
  closeTitleStream();
  stopOccupancyPolling();
  clearScrolls();
  zztSound.setEnabled(false);
  leavingToTitle = false;
  watchLive = true;
  watchLiveEmbed = watchLiveEmbedMode(window.location.search);
  if (watchLiveEmbed) {
    document.body.dataset.zztEmbed = "watch-live";
  } else {
    delete document.body.dataset.zztEmbed;
  }
  watching = true;
  replaying = false;
  workbench = false;
  replayID = "";
  replayTick = 0;
  replayStartTick = 0;
  watcherCount = 0;
  reconnectAttempt = 0;
  setMode("watching");
  watchLiveLabel = "TV tuning";
  drawWatchSidebar();
  drawScreen();
  try {
    const response = await fetch("/api/watch/live");
    const data = (await response.json()) as { entries?: WatchLiveLineupEntry[] };
    watchLiveEntries = (data.entries ?? []).filter((entry) => entry.kind === "live" || entry.kind === "replay");
  } catch {
    watchLiveEntries = [];
  }
  if (!watchLive) {
    return;
  }
  if (watchLiveEntries.length === 0) {
    watchLiveLabel = "TV no signal";
    drawWatchSidebar();
    drawScreen();
    return;
  }
  tuneWatchLive(0);
}

function stopWatchLive() {
  window.clearTimeout(watchLiveTimer);
  watchLiveTimer = 0;
  watchLive = false;
  watchLiveEntries = [];
  watchLiveIndex = -1;
  watchLiveSwitching = false;
  watchLiveLabel = "";
  watchLiveEmbed = false;
  delete document.body.dataset.zztEmbed;
}

function tuneWatchLive(index: number) {
  if (!watchLive || watchLiveEntries.length === 0) {
    return;
  }
  const next = ((index % watchLiveEntries.length) + watchLiveEntries.length) % watchLiveEntries.length;
  const entry = watchLiveEntries[next];
  const target = watchLiveEntryTarget(entry);
  if (!target) {
    return;
  }
  watchLiveIndex = next;
  watchLiveLabel = watchLiveEntryLabel(entry, next, watchLiveEntries.length);
  window.clearTimeout(watchLiveTimer);
  watchLiveSwitching = true;
  if (ws) {
    const old = ws;
    ws = null;
    old.close();
  }
  watchLiveSwitching = false;
  if (target.kind === "replay") {
    startReplay(target.replayId, { rememberPath: false, startTick: target.startTick, channel: true });
  } else {
    worldName = target.world;
    startWatch({ channel: true });
  }
  if (watchLiveEntries.length > 1) {
    watchLiveTimer = window.setTimeout(nextWatchLive, WATCH_LIVE_CYCLE_MS);
  }
}

function nextWatchLive() {
  if (!watchLive || watchLiveEntries.length === 0) {
    return;
  }
  tuneWatchLive(nextWatchLiveIndex(watchLiveIndex, watchLiveEntries.length));
}

// startEditor deliberately opens a different kind of WebSocket. The server
// receives editorEnter instead of join, creates an isolated EditorSession, and
// never registers this browser with a RoomManager.
function startEditor() {
  closeTitleStream();
  stopOccupancyPolling();
  clearScrolls();
  zztSound.setEnabled(false);
  leavingToTitle = false;
  setMode("editor");
  editor.cursor = { x: 30, y: 12 };
  editor.inspect = { x: 30, y: 12, elementId: 0, element: "", character: 32, color: 0x0f, hasStat: false };
  editor.brush = { element: 21, character: 0xdb, color: 0x0e, copied: false };
  editor.drawing = false;
  editor.textMode = false;
  editor.modified = false;
  editor.exitAfterSave = false;
  editor.memberId = "";
  editor.presence = [];
  editor.readOnly = false;
  editor.pendingLease = null;
  editor.activeLease = null;
  editor.retainLeaseOnClose = false;
  editor.restore = null;
  reconnectAttempt = 0;
  editor.categoryMenu = null;
  editor.presencePanel = false;
  editor.sidebarMenu = null;
  editor.statPrompt = null;
  renderEditorSidebar();
  setEditorBlinking(true);
  paintOverlay();
  drawScreen();
  connectEditor();
}

// leaveEditor is EditorAskSaveChanged on the way out (EDITOR.PAS:801-810): an
// edited world offers "Save first?" before exiting. Answering yes runs the world
// save flow and defers the exit until the save succeeds; no exits immediately.
function leaveEditor() {
  if (editor.modified) {
    openYesNo("Save first? ", (yes) => {
      if (!yes) {
        closeEditor();
        return;
      }
      openEntry("Save world as:", "", 8, "any", (name) => {
        // An escaped/blank name cancels the exit, keeping the editor open, as
        // vanilla does when the save prompt is escaped.
        if (name) {
          editor.exitAfterSave = true;
          sendEditorWorld({ op: "save", name });
        }
      }, editor.properties.worldName);
    });
    return;
  }
  closeEditor();
}

function closeEditor() {
  leavingToTitle = true;
  connected = false;
  setEditorBlinking(false);
  editor.exitAfterSave = false;
  editor.restore = null;
  window.clearTimeout(retryTimer);
  // Leaving on purpose ends the membership, so its token must not be presented
  // by the next entry: that would be a browser asking to resume something it
  // chose to leave (as leaveToTitle's clearResumeToken).
  clearEditorToken(safeStorage("sessionStorage"), worldName);
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({ type: MessageTypeEditorExit }));
    ws.close();
  }
  ws = null;
  void showTitle();
}

// fetchLines backs the title screen's plain read-only windows (High Scores and
// the world/restore lists). A failure shows the reason rather than nothing at
// all. Help files (About, editor H) go through showHelp instead, which resolves
// their cross-file "!-FILE" links.
async function fetchLines(url: string, fallbackTitle: string) {
  try {
    const response = await fetch(url);
    if (!response.ok) {
      throw new Error(String(response.status));
    }
    const data = (await response.json()) as { title?: string; lines?: string[] };
    openWindow(data.title || fallbackTitle, data.lines ?? [], true);
  } catch {
    openUnavailable(fallbackTitle);
  }
}

// showHelp opens a .HLP file as a navigable help window: "!-FILE" links
// (e.g. EDITOR.HLP's Creatures/Terrains/ZZT-OOP) load that file with a back path,
// and bare "!label" links jump within the file. fetchHelpLines throws on a 404 so
// the help module can show a "not available" window instead of a dead link.
async function fetchHelpLines(file: string): Promise<string[]> {
  const response = await fetch("/api/help?file=" + encodeURIComponent(file) + "&title=" + encodeURIComponent(file));
  if (!response.ok) {
    throw new Error(String(response.status));
  }
  const data = (await response.json()) as { lines?: string[] };
  return data.lines ?? [];
}

function showHelp(file: string, title: string) {
  openHelp(file, title, { fetchLines: fetchHelpLines, openModal });
}

// openUnavailable is the window for a request the server did not answer.
function openUnavailable(title: string, verb = "available") {
  openWindow(title, ["", `  Not ${verb}: the server did not answer.`, ""], true);
}

async function fetchWorldEntries(): Promise<WorldSearchEntry[]> {
  const { entries, shelves } = await fetchWorldList(fetch);
  worldPickerShelves = shelves;
  return entries;
}

async function showWorlds() {
  const worlds = await loadWorldEntriesOrExplain();
  if (worlds) {
    showWorldEntries(worlds);
  }
}

// loadWorldEntriesOrExplain fetches the world list, or says in a window why
// there is none to show and returns null.
async function loadWorldEntriesOrExplain(): Promise<WorldSearchEntry[] | null> {
  let worlds: WorldSearchEntry[];
  try {
    worlds = await fetchWorldEntries();
  } catch {
    openUnavailable("ZZT Worlds");
    return null;
  }
  if (worlds.length === 0) {
    openWindow("ZZT Worlds", ["", "  There are no ZZT worlds.", ""], true);
    return null;
  }
  return worlds;
}

function showWorldEntries(worlds: WorldSearchEntry[]) {
  serverOccupancy = worldOccupancyTotal(worlds);
  // The picker's own local entries, kept so a later refresh can update the
  // counts the museum-search closure will fall back to.
  worldPickerEntries = worlds;

  openModal({
    kind: "worldSearch",
    title: WORLD_SEARCH_TITLE,
    query: "",
    selected: 0,
    entries: worlds,
    shelves: worldPickerShelves,
    onSelect: (entry) => void selectWorldEntry(entry),
    onQuery: (query) => scheduleMuseumSearch(query, worlds),
    // M37.7: favorites live on an account, so a server without sign-in does not
    // offer the key at all (Tab is then ignored, as on an empty list).
    onFavorite: authStatus.enabled || authStatus.authenticated ? (entry, favorite) => toggleWorldFavorite(entry, favorite) : undefined,
  });
}

// Occupancy is live, not a join-time snapshot. /api/worlds is the path
// the picker already reads, so one poll feeds both the picker's per-world
// playing/editing split and the title screen's server-wide total. It runs only
// on the title screen - in play or the editor the sidebar belongs to the game.
const OCCUPANCY_POLL_MS = 5000;

function startOccupancyPolling() {
  if (occupancyTimer !== 0) {
    return;
  }
  occupancyTimer = window.setInterval(() => void refreshOccupancy(), OCCUPANCY_POLL_MS);
}

function stopOccupancyPolling() {
  window.clearInterval(occupancyTimer);
  occupancyTimer = 0;
}

async function refreshOccupancy() {
  if (mode !== "title") {
    stopOccupancyPolling();
    return;
  }
  let worlds: WorldSearchEntry[];
  try {
    worlds = await fetchWorldEntries();
  } catch {
    // A missed poll is not an error: the previous counts stand until the next.
    return;
  }
  // The player may have left the title screen while the fetch was in flight.
  if (mode !== "title") {
    return;
  }
  serverOccupancy = worldOccupancyTotal(worlds);
  applyWorldOccupancy(worldPickerEntries, worlds);
  if (modal && modal.kind === "worldSearch") {
    // Museum results are merged into a fresh array, so the entries on screen are
    // not always the ones the picker was opened with; update both.
    applyWorldOccupancy(modal.entries, worlds);
    modal.shelves = worldPickerShelves;
  }
  drawTitleSidebar(
    writeText,
    titleFriendlyName,
    authDisplayName(),
    authStatus.enabled,
    serverOccupancy,
    readStoredPlayerColor(),
  );
  paintOverlay();
  drawScreen();
}

let museumSearchTimer = 0;
let museumSearchSeq = 0;

function scheduleMuseumSearch(query: string, localEntries: WorldSearchEntry[]) {
  window.clearTimeout(museumSearchTimer);
  const trimmed = query.trim();
  if (trimmed.length < 2) {
    if (modal && modal.kind === "worldSearch") {
      modal.entries = localEntries;
      modal.shelves = worldPickerShelves;
    }
    return;
  }
  const seq = ++museumSearchSeq;
  museumSearchTimer = window.setTimeout(() => {
    void updateMuseumSearch(trimmed, localEntries, seq);
  }, 350);
}

async function updateMuseumSearch(query: string, localEntries: WorldSearchEntry[], seq: number) {
  try {
    const response = await fetch("/api/museum/search?q=" + encodeURIComponent(query));
    if (!response.ok) {
      return;
    }
    const data = (await response.json()) as { results?: MuseumSearchResult[] };
    if (seq !== museumSearchSeq || !modal || modal.kind !== "worldSearch") {
      return;
    }
    modal.entries = mergeWorldEntries(localEntries, museumResultsToEntries(data.results ?? []));
    modal.shelves = [];
    modal.selected = 0;
    paintOverlay();
    drawScreen();
  } catch {
    // Local filtering still works; Museum search is opportunistic.
  }
}

function selectWorldEntry(entry: WorldSearchEntry) {
  if (entry.source === "museum") {
    void playMuseumWorld(entry);
    return;
  }
  void enterWorld(entry.world);
}

async function playMuseumWorld(entry: WorldSearchEntry, zztFile = "") {
  if (!entry.letter || !entry.filename) {
    openWindow("Museum of ZZT", ["", "  Missing Museum download information.", ""], true);
    return;
  }
  try {
    const response = await fetch("/api/museum/play", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ letter: entry.letter, filename: entry.filename, zztFile }),
    });
    if (!response.ok) {
      const reason = (await response.text()).trim() || `error ${response.status}`;
      openWindow("Museum of ZZT", museumPlayFailureLines(reason), true);
      return;
    }
    const result = (await response.json()) as MuseumPlayResponse;
    if (result.choices && result.choices.length > 0) {
      openSelectList("Choose World", result.choices.map((choice) => choice.name), (choice) => {
        void playMuseumWorld(entry, choice);
      });
      return;
    }
    if (result.world) {
      await enterWorld(result.world);
    }
  } catch {
    openWindow("Museum of ZZT", museumNetworkFailureLines(), true);
  }
}

function toggleWorldFavorite(entry: WorldSearchEntry, favorite: boolean): boolean {
  if (!authStatus.authenticated) {
    openWindow("Favorites", ["", "  Sign in to keep favorite worlds.", ""], true);
    return false;
  }
  void saveFavoriteWorld(fetch, entry.world, favorite).then((stored) => {
    if (!stored) {
      entry.favorite = !favorite;
      openWindow("Favorites", ["", "  Favorite was not saved.", ""], true);
      return;
    }
    accountPrefs = stored;
    for (const world of worldPickerEntries) {
      world.favorite = stored.favoriteWorlds.includes(world.world);
    }
    if (modal && modal.kind === "worldSearch") {
      for (const world of modal.entries) {
        world.favorite = stored.favoriteWorlds.includes(world.world);
      }
      paintOverlay();
      drawScreen();
    }
  });
  return true;
}

function openDreamPrompt() {
  openModal({
    kind: "multilineEntry",
    title: "Dream a world",
    buffer: "",
    onSubmit: (premise) => {
      if (premise) {
        // Enter is the whole submission gesture: start the world immediately.
        // Grounded generation remains an explicit API capability, but never
        // inserts an extra confirmation step between this prompt and the job.
        void startDreamGeneration(premise);
      }
    },
  });
}

function showGenerationProgress(progress: GenerationProgress[]) {
  const lines = generationLines(progress);
  // Poll updates arrive every 500ms. If the progress window is already open,
  // update its lines in place and auto-follow the newest line: re-opening it
  // would reset linePos to 1 and snap the scroll back to the top.
  if (modal && modal.kind === "text" && modal.baseTitle === "Dreaming a world" && lines.length > 0) {
    modal.state.lines = lines;
    modal.state.linePos = lines.length;
    paintOverlay();
    drawScreen();
    return;
  }
  openWindow("Dreaming a world", lines, true);
}

async function startDreamGeneration(prompt: string, ground = false) {
  showGenerationProgress([]);
  try {
    const dream = await runDreamGeneration(
      prompt,
      fetch,
      () => new Promise((resolve) => window.setTimeout(resolve, 500)),
      showGenerationProgress,
      ground,
    );
    await enterWorld(dream.world);
    offerDreamRepaint(dream);
  } catch (error) {
    handleDreamFailure(error);
  }
}

// The salvaged dream's repaint offer.
//
// A dream that lost a room is complete AND retryable: the world is
// hosted and playable, the lost rooms are stub boards, and the server is still
// holding the resume state that repaints them. The world comes first - the
// offer arrives with it, not instead of it, which is what separates this from
// handleDreamFailure below.
//
// It is offered at the world's title screen rather than from inside the world,
// and that ordering is load-bearing: a repaint rewrites the world's file, and
// the server refuses to overwrite a world anybody is playing (refuseIfOccupied,
// which RetryBoard re-enters). A player who took the offer
// while standing in the stub room would be the one occupant blocking it.
const REPAINT_CHOICE = "Repaint the lost rooms now";
const KEEP_CHOICE = "Play the world as it is";
// The text window's inner span, matching dream.ts's own progress-line clamp:
// a longer line bleeds past the border into the sidebar.
const DREAM_OFFER_WIDTH = 42;

function offerDreamRepaint(dream: DreamResult) {
  const lost = salvagedBoards(dream);
  if (!lost) {
    return;
  }
  openSelectList(
    "Some rooms would not form",
    [REPAINT_CHOICE, KEEP_CHOICE],
    (choice) => {
      if (choice === REPAINT_CHOICE) {
        void resumeDreamGeneration(dream.jobId);
      }
    },
    [
      "",
      `The dream lost: ${lost}`.slice(0, DREAM_OFFER_WIDTH),
      "",
      "The world is yours to play now. Its lost",
      "rooms are stubs until they are repainted.",
      "",
    ],
  );
}

// When the server kept resumable state (a board exhausted its attempts but
// the plan and earlier boards survive), offer to re-request just the
// failed board before giving up on the whole world.
function handleDreamFailure(error: unknown) {
  if (error instanceof DreamFailure && error.retryable) {
    const board = error.failedBoard || "the failed board";
    openYesNo(`Dream failed. Repaint "${board}"? `, (yes) => {
      if (yes) {
        void resumeDreamGeneration(error.jobId);
      } else {
        openWindow("Dream failed", ["", error.message, "", "Try a shorter premise later."], true);
      }
    });
    return;
  }
  openWindow("Dream failed", ["", String(error), "", "Try a shorter premise later."], true);
}

async function resumeDreamGeneration(jobId: string) {
  showGenerationProgress([]);
  try {
    const dream = await retryDreamBoard(
      jobId,
      fetch,
      () => new Promise((resolve) => window.setTimeout(resolve, 500)),
      showGenerationProgress,
    );
    await enterWorld(dream.world);
    // A repaint can lose a room of its own: the retry answers with the same
    // complete-and-retryable shape, so it is offered again rather than left
    // for the player to discover by walking into it.
    offerDreamRepaint(dream);
  } catch (error) {
    handleDreamFailure(error);
  }
}

// enterWorld selects a world's title board and stops there. Pressing P is the
// only thing that joins the chosen world's own instance. It does NOT call
// /api/loadworld: that swaps the server's single default world for everybody
// and is refused while anyone is playing. Each world already has its own
// RoomManager server-side (WebSocketServer.GetOrCreateInstance), reached by the
// ?world= parameter wsURL sends - which is what makes worlds independent.
async function enterWorld(name: string, destination: LaunchDestination = "play") {
  leaveChallenge();
  worldName = name;
  await showTitle();
  // Every route into a world funnels through here - picker, Museum row,
  // dream, restore - so this one line is what makes the address bar the link
  // that works. It runs AFTER showTitle because showTitle adopts the filename
  // /api/title answers with, and the path must name what we actually landed on.
  rememberWorldInPath(destination);
  if (destination === "watch") {
    startWatch();
  }
}

// showSavedGames is GameWorldLoad(".SAV"): the selectable "Saved Games" window.
// Picking one restores it server-side, which is refused while anybody is still
// in a room - a restore rewrites every board.
async function showSavedGames() {
  let saves: string[] = [];
  try {
    const response = await fetch("/api/saves?world=" + encodeURIComponent(worldName));
    const data = (await response.json()) as { saves?: string[] };
    saves = data.saves ?? [];
  } catch {
    openUnavailable("Saved Games");
    return;
  }

  if (saves.length === 0) {
    openWindow("Saved Games", ["", "  There are no saved games.", ""], true);
    return;
  }

  // "!NAME;NAME" is the text window's hyperlink form, so Enter yields the name.
  openSelectList("Saved Games", saves, (name) => void restoreSavedGame(name));
}

async function restoreSavedGame(name: string) {
  try {
    const response = await fetch("/api/restore", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ world: worldName, name }),
    });
    if (!response.ok) {
      const reason = (await response.text()).trim() || `error ${response.status}`;
      openWindow("Restore game", ["", `  Not restored: ${reason}`, ""], true);
      return;
    }
  } catch {
    openUnavailable("Restore game", "restored");
    return;
  }

  // The world changed under the title screen: repaint board 0 and the name.
  await showTitle();
  openWindow("Restore game", ["", `  Restored ${name}.SAV. Press P to play.`, ""], true);
}

function connect() {
  // A socket still CONNECTING is as live as an OPEN one, so a held P
  // (autorepeat) or a double-tap opens one socket, not one player per press.
  // Every path that means to replace the socket nulls ws first.
  if (ws && (ws.readyState === WebSocket.CONNECTING || ws.readyState === WebSocket.OPEN)) {
    return;
  }

  window.clearTimeout(retryTimer);
  const url = wsURL();
  const socket = takePrewarmedSocket(url) ?? new WebSocket(url);
  ws = socket;
  // Whether this socket has had its first snapshot, and the refusal it was
  // answered with instead (joinRefusalFrom).
  let joined = false;
  let refusal: JoinRefusal | null = null;

  const onOpen = () => {
    // A socket superseded while it was connecting must not join: it would be a
    // second player in the room that nothing ever closes.
    if (ws !== socket) {
      socket.close();
      return;
    }
    connected = true;
    reconnectAttempt = 0;
    // A watcher's join is the same message marked as a spectate, and the
    // input sampler below is never started for one. Two gates rather than one,
    // deliberately: the server drops what a watcher sends, so a sampler left
    // running would be invisible here and cost a message every 55ms forever.
    if (watching) {
      socket.send(JSON.stringify(buildWatchMessage(MessageTypeJoin)));
      canvas.focus();
      return;
    }
    // No board: the server picks its configured default (zzt-server -board). A
    // stored resume token reclaims a dropped run instead of spawning a new
    // player; an unknown/expired token is treated as a fresh join.
    const token = loadResumeToken(safeStorage("sessionStorage"), challengeMode && challengeRun ? challengeRun : worldName);
    // The "#RRGGBB" background this browser's ☻ is drawn on in everyone else's
    // client, re-read at every join including a reconnect: it is the
    // browser's current pick, not a property of the run being reclaimed. A
    // player who has never picked one joins as the vanilla white-on-blue smiley.
    const color = readStoredPlayerColor();
    socket.send(JSON.stringify(buildJoinMessage(MessageTypeJoin, nickname, token, color)));
    canvas.focus();
    // One sampler, ever: a timer left over from a socket that was replaced
    // without passing through disconnect() would otherwise send every held
    // frame twice.
    stopInputSampler();
    inputTimer = window.setInterval(() => sendInput(currentMask()), 55);
  };
  // A prewarmed socket may already be open, and then its open event fired
  // before anyone here was listening for it.
  if (socket.readyState === WebSocket.OPEN) {
    onOpen();
  } else {
    socket.addEventListener("open", onOpen);
  }

  socket.addEventListener("message", (event) => {
    if (ws !== socket) {
      return;
    }
    const message = JSON.parse(String(event.data)) as ServerMessage;
    const refused = joinRefusalFrom(message, joined);
    if (refused) {
      refusal = refused;
      return;
    }
    if (message.type === MessageTypeSnapshot) {
      joined = true;
    }
    applyMessage(message);
  });

  socket.addEventListener("close", () => {
    if (ws !== socket || watchLiveSwitching) {
      return;
    }
    if (refusal) {
      refuseJoin(refusal);
      return;
    }
    disconnect("Disconnected");
  });
  socket.addEventListener("error", () => {
    if (ws !== socket || watchLiveSwitching) {
      return;
    }
    if (refusal) {
      refuseJoin(refusal);
      return;
    }
    disconnect("Connection error");
  });
}

// refuseJoin ends a join the server refused: back to the world's title screen,
// where P asks again, with the server's reason on top of it. Not a reconnect:
// nothing was dropped, and asking again at once would only be refused again.
function refuseJoin(refused: JoinRefusal) {
  leaveToTitle();
  openWindow(refused.title, refused.lines, false);
}

// The play socket is opened while the title screen shows (M42.8), so pressing
// P costs one network round trip, the join, rather than four: TCP, TLS and the
// upgrade took about 0.8 s for a player far from the server. The server waits
// for a socket's first message without a deadline, and a socket that has sent
// nothing is nobody: no player, no stat, nothing in a room's count. connect()
// adopts it only if it is for the address connect() would open itself and is
// still connecting or open; otherwise it is closed and a fresh one opened, as
// before.
let prewarmedSocket: WebSocket | null = null;
let prewarmedURL = "";

function prewarmPlaySocket() {
  if (mode !== "title" || watching || replaying || workbench || challengeMode) {
    return;
  }
  const url = wsURL();
  if (prewarmedSocket && prewarmedURL === url && prewarmedSocket.readyState <= WebSocket.OPEN) {
    return;
  }
  dropPrewarmedSocket();
  try {
    prewarmedSocket = new WebSocket(url);
    prewarmedURL = url;
  } catch {
    prewarmedSocket = null;
    prewarmedURL = "";
  }
}

function dropPrewarmedSocket() {
  if (prewarmedSocket) {
    prewarmedSocket.close();
    prewarmedSocket = null;
    prewarmedURL = "";
  }
}

function takePrewarmedSocket(url: string): WebSocket | null {
  const socket = prewarmedSocket;
  if (socket && prewarmedURL === url && socket.readyState <= WebSocket.OPEN) {
    prewarmedSocket = null;
    prewarmedURL = "";
    return socket;
  }
  dropPrewarmedSocket();
  return null;
}

function connectEditor() {
  dropPrewarmedSocket();
  // The same guards as connect(): a CONNECTING socket is live,
  // and a superseded one must neither enter the session nor apply messages.
  if (ws && (ws.readyState === WebSocket.CONNECTING || ws.readyState === WebSocket.OPEN)) {
    return;
  }
  window.clearTimeout(retryTimer);
  const socket = new WebSocket(wsURL());
  ws = socket;
  socket.addEventListener("open", () => {
    if (ws !== socket) {
      socket.close();
      return;
    }
    connected = true;
    reconnectAttempt = 0;
    // A stored membership token re-enters the session this browser was already
    // in rather than joining it a second time; an unknown or already
    // ended one is treated as a first entry.
    const token = loadEditorToken(safeStorage("sessionStorage"), worldName);
    socket.send(JSON.stringify(buildEditorEnterMessage(MessageTypeEditorEnter, worldName, token)));
    canvas.focus();
  });
  socket.addEventListener("message", (event) => {
    if (ws !== socket) {
      return;
    }
    applyMessage(JSON.parse(String(event.data)) as ServerMessage);
  });
  socket.addEventListener("close", () => {
    // A socket that has already been superseded has nothing to recover: test
    // play and leaving the editor both put their own connection (or none) in
    // ws before this event lands.
    if (ws !== socket) {
      return;
    }
    reconnectEditor();
  });
  socket.addEventListener("error", () => {
    // close owns the recovery so an error cannot race it into a game reconnect.
  });
}

// reconnectEditor is the editor's half of the game socket's reconnect. A close
// of any kind - a blip, a server restart, a lid - leaves the session on the
// server, so the recovery is a re-enter with the same capped backoff, and the
// author keeps everything they had not saved.
//
// It restores only what the browser owns. The world, the board contents and the
// membership come back in the entry snapshot, and anything the SERVER owns is
// let go here: the leases went with the old connection (the session releases
// them the moment it notices the drop), so a dialog holding one is closed
// rather than left looking like it can still save.
function reconnectEditor() {
  if (leavingToTitle || mode !== "editor") {
    return;
  }
  connected = false;
  ws = null;
  editor.pendingLease = null;
  editor.activeLease = null;
  editor.retainLeaseOnClose = false;
  if (modal) {
    closeModal();
  }
  editor.categoryMenu = null;
  editor.sidebarMenu = null;
  editor.statPrompt = null;
  editor.drawing = false;
  // The reconnect may be handed a different membership (a fresh entry when the
  // server noticed the drop first), so the identity is dropped and re-claimed
  // from the entry snapshot - applyEditorSnapshot only adopts one it is not
  // already holding.
  editor.memberId = "";
  editor.restore = { boardId: editor.properties.boardId, x: editor.cursor.x, y: editor.cursor.y };
  // Nothing may repaint over the notice while we are away, and the editor's
  // idle cursor blink is the one thing that would.
  setEditorBlinking(false);
  drawConnectionNotice("Reconnecting...");
  const delay = reconnectDelay(reconnectAttempt);
  reconnectAttempt += 1;
  retryTimer = window.setTimeout(connectEditor, delay);
}

function disconnect(reason: string) {
  // A socket we closed ourselves (quit) is not a lost connection: showTitle has
  // already taken the screen, and reconnecting would silently rejoin the room.
  if (leavingToTitle) {
    return;
  }
  // A workbench's script lives only in its session, and the session ends with
  // the socket (an idle one is closed by the server). Reconnecting would open
  // a blank workbench and look like the script survived, so the close is
  // final: say so, and leave the way back to the player.
  if (workbench) {
    endWorkbench("The workbench closed. Export a script to keep it.");
    return;
  }
  connected = false;
  window.clearInterval(inputTimer);
  // Otherwise the blink timer keeps repainting the board over the notice below.
  setPaused(false);
  ws = null;
  drawConnectionNotice(reason);
  // Capped backoff: a Wi-Fi blip reconnects quickly and presents the
  // stored resume token; a prolonged outage backs off toward the cap.
  const delay = reconnectDelay(reconnectAttempt);
  reconnectAttempt += 1;
  retryTimer = window.setTimeout(connect, delay);
}

// drawConnectionNotice writes the only non-vanilla text this client shows, and
// it writes it as CP437 cells on the sidebar's bottom row rather than as an
// HTML panel. Nothing repaints while we are disconnected, so it persists.
function drawConnectionNotice(reason: string) {
  const text = ` ${reason}`.slice(0, SIDEBAR_COLS).padEnd(SIDEBAR_COLS, " ");
  writeText(BOARD_COLS, ROWS - 1, 0x1e, text);
  drawScreen();
}

function wsURL(): string {
  const url = new URL("/ws", window.location.href);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  if (workbench) {
    url.searchParams.set("workbench", challengeID);
  } else if (replaying) {
    url.searchParams.set("replay", replayID);
    if (replayStartTick > 0) {
      url.searchParams.set("start", String(replayStartTick));
    }
  } else if (challengeMode) {
    // A run key reclaims the attempt this browser is already in; a bare id
    // starts a new one. Both go to the same socket the picker uses - a
    // challenge is play, not a second protocol.
    if (challengeRun) {
      url.searchParams.set("run", challengeRun);
    } else {
      url.searchParams.set("challenge", challengeID);
    }
  } else {
    url.searchParams.set("world", worldName);
  }
  return url.toString();
}

function applyMessage(message: ServerMessage) {
  // A snapshot is what takes us out of title mode; anything else arriving while
  // we are on (or on our way to) the title screen is in flight from a room we
  // have already left, and must not repaint over the menu.
  if (message.type !== MessageTypeSnapshot && message.type !== MessageTypeEditorSnapshot && (leavingToTitle || mode === "title")) {
    return;
  }

  switch (message.type) {
    case MessageTypeSnapshot:
      applySnapshot(message);
      break;
    case MessageTypeDiff:
      applyDiff(message);
      break;
    case MessageTypeEvent:
      handleProtocolEvent(message.event);
      break;
    case MessageTypeBoardChange:
      stopHeldInput();
      // Forget the previous board's scrolls BEFORE closing the modal:
      // otherwise the close answers the open one and shows the next queued one
      // on the new board, where its reply would reach whatever object has
      // that stat id there.
      clearScrolls();
      closeModal();
      startBoardTransition(message.snapshot);
      break;
    case MessageTypeChat:
      handleChatMessage(message);
      break;
    case MessageTypePrivateMessage:
      handlePrivateMessage(message);
      break;
    case MessageTypePrivateResult:
      handlePrivateResultMessage(message);
      break;
    case MessageTypeAnnounce:
      handleAnnounceMessage(message);
      break;
    case MessageTypeBlockResult:
      handleBlockResultMessage(message);
      break;
    case MessageTypeFollowResult:
      handleFollowResultMessage(message);
      break;
    case MessageTypeModerateResult:
      handleModerateResultMessage(message);
      break;
    case MessageTypeModerationNotice:
      handleModerationNoticeMessage(message);
      break;
    case MessageTypeProfileResult:
      handleProfileResultMessage(message);
      break;
    case MessageTypeReplayError:
      handleReplayErrorMessage(message);
      break;
    case MessageTypeChallengeResult:
      handleChallengeResult(message);
      break;
    case MessageTypeChallengeError:
      handleChallengeError(message);
      break;
    case MessageTypeWorkbenchStatus:
      handleWorkbenchStatus(message);
      break;
    case MessageTypeWorkbenchScript:
      downloadWorkbenchScript(message);
      break;
    case MessageTypeWorkbenchSubmit:
      handleWorkbenchSubmit(message);
      break;
    case MessageTypeWorkbenchError:
      handleWorkbenchError(message);
      break;
    case MessageTypeEditorSnapshot:
      applyEditorSnapshot(message);
      break;
    case MessageTypeEditorInspect:
      applyEditorInspect(message);
      break;
    case MessageTypeEditorPresence:
      applyEditorPresence(message);
      break;
    case MessageTypeEditorLease:
      applyEditorLease(message);
      break;
	case MessageTypeEditorDiff:
	  applyEditorDiff(message);
	  break;
	case MessageTypeEditorProperties:
	  applyEditorProperties(message);
	  break;
	case MessageTypeEditorStatSettings:
	  applyEditorStatSettings(message);
	  break;
	case MessageTypeEditorProgramText:
	  applyEditorProgramText(message);
	  break;
	case MessageTypeEditorBoardData:
	  applyEditorBoardData(message);
	  break;
	case MessageTypeEditorWorldData:
	  applyEditorWorldData(message);
	  break;
	case MessageTypeEditorSaveResult:
	  applyEditorSaveResult(message);
	  break;
	case MessageTypeEditorTestPlay:
	  applyEditorTestPlay(message);
	  break;
  }
}

function applyEditorSnapshot(message: EditorSnapshotMessage) {
  setMode("editor");
  // The entry snapshot carries the token this browser comes back with if its
  // socket closes. Only the entry snapshot has one, so a later
  // broadcast frame cannot overwrite it.
  if (message.resumeToken) {
    saveEditorToken(safeStorage("sessionStorage"), worldName, message.resumeToken);
  }
  // EditorSnapshot is broadcast to every session member carrying the *acting*
  // member's id, cursor and inspect. Only the board/screen half of it is shared
  // state: claim an id only when we do not already have one (the entry
  // snapshot), and take cursor-shaped state only from snapshots that are ours,
  // or another member's edit would take over our identity and cursor.
  const forMe = !editor.memberId || !message.memberId || message.memberId === editor.memberId;
  if (message.memberId && !editor.memberId) editor.memberId = message.memberId;
  // Read-only is per member, and a snapshot is broadcast to everyone
  // watching the board a change was made on: only one addressed to us
  // may say what we are allowed to do. An invite arrives as exactly that, which
  // is how a new collaborator's browser stops refusing their own edits.
  if (forMe) {
    editor.readOnly = !!message.readOnly;
    editor.inspect = message.inspect;
    editor.cursor = { x: message.inspect.x, y: message.inspect.y };
  }
  if (message.presence) editor.presence = message.presence;
  adoptEditorProperties(message.properties, forMe);
  // Menus arrive only on the entry snapshot; board add/switch reuse this
  // message without them, so keep the tables already held.
  if (message.menus) editor.menus = message.menus;
  // A broadcast frame belongs to one board, exactly like a diff: the
  // server addresses it to the members viewing that board, and this is the
  // client re-checking, so a snapshot in flight across a board switch cannot
  // land late on the wrong board.
  if (forMe || editorMessageIsForBoard(message.properties.boardId, editor.properties.boardId)) {
    replaceCells(message.screen);
  }
  if (forMe) {
    restoreEditorAfterReconnect(message);
  }
  renderEditorSidebar();
  setEditorBlinking(true);
  paintOverlay();
  drawScreen();
}

// restoreEditorAfterReconnect puts the browser's own state back around a
// reconnect's snapshot. A resumed membership is already on the right
// board and inspecting the right cell, and this changes nothing; a fresh entry
// opens on the SESSION's current board - whichever board somebody acted on last -
// with its cursor in the middle, so both are asked for again.
function restoreEditorAfterReconnect(message: EditorSnapshotMessage) {
  const restore = editor.restore;
  if (!restore) {
    return;
  }
  if (message.properties.boardId !== restore.boardId) {
    // Ask once: the switch answers with a snapshot of its own, and this runs
    // again for it with the board half already recorded as done. A switch the
    // session refuses (the board was deleted while we were away) therefore
    // leaves the browser on the board it was given rather than asking forever.
    editor.restore = { ...restore, boardId: message.properties.boardId };
    sendEditorBoard({ op: "switch", boardId: restore.boardId });
    return;
  }
  editor.restore = null;
  editor.cursor = { x: restore.x, y: restore.y };
  // The session's presence - the cursor other collaborators see - is moved by
  // an inspect, and its reply refreshes the sidebar readout for this cell.
  sendEditorInspect();
}

function applyEditorInspect(message: EditorInspectMessage) {
  if (!editorReplyMatchesCursor(editor.cursor, message.inspect)) {
    return;
  }
  editor.inspect = message.inspect;
  renderEditorSidebar();
  paintOverlay();
  drawScreen();
}

function applyEditorPresence(message: EditorPresenceMessage) {
  editor.presence = message.members;
  // Only when the legend is up: presence arrives on every collaborator
  // keystroke, and the rest of the sidebar has nothing to learn from it.
  if (editor.presencePanel) renderEditorSidebar();
  paintOverlay();
  drawScreen();
}

function requestEditorLease(lease: Omit<EditorLeaseMessage, "type" | "op">, onGranted: () => void) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN) return;
  if (editor.readOnly) {
    showEditorReadOnly();
    return;
  }
  const request: EditorLeaseMessage = { type: MessageTypeEditorLease, op: "request", ...lease };
  if (editorLeaseMatches(editor.activeLease, request)) {
    onGranted();
    return;
  }
  releaseActiveEditorLease();
  editor.pendingLease = { lease: request, onGranted };
  ws.send(JSON.stringify(request));
}

function releaseActiveEditorLease() {
  const lease = editor.activeLease;
  editor.activeLease = null;
  editor.retainLeaseOnClose = false;
  if (!lease || !connected || !ws || ws.readyState !== WebSocket.OPEN) return;
  ws.send(JSON.stringify({ ...lease, type: MessageTypeEditorLease, op: "release" }));
}

function applyEditorLease(message: EditorLeaseMessage) {
  if (message.op === "refused") {
    editor.pendingLease = null;
    if (message.error === "read-only") {
      showEditorReadOnly();
      return;
    }
    const name = message.holderName || "Another editor";
    openSelectList("Already editing", ["Ok"], () => {}, [`${name} is editing this ${message.kind}.`]);
    return;
  }
  if (message.op !== "granted" || !editor.pendingLease || !editorLeaseMatches(message, editor.pendingLease.lease)) {
    return;
  }
  const onGranted = editor.pendingLease.onGranted;
  editor.pendingLease = null;
  editor.activeLease = message;
  onGranted();
}

function showEditorReadOnly() {
  openSelectList("Read-only", ["Ok"], () => {}, ["You can look around, but this world is read-only for this account."]);
}

function applyEditorDiff(message: EditorDiffMessage) {
  // A diff belongs to one board. The server sends it only to members
  // viewing that board, but a diff can still be in flight while we switch, and
  // its cells would then paint the previous board's tiles onto this one.
  if (!editorMessageIsForBoard(message.boardId, editor.properties.boardId)) return;
  // EditorPrepareModifyTile's `wasModified := true` (editor.go:169), set on
  // the reply. A refused edit - a read-only member, an unheld lease, a
  // placement the session declined - sends no diff or an empty one, and so
  // cannot dirty a world it never changed. A collaborator's edit counts too: the
  // world this browser would save has changed either way.
  if (message.cells.length > 0) editor.modified = true;
  for (const cell of message.cells) setBoardCell(cell);
  if (!message.memberId || message.memberId === editor.memberId) {
    const inspectIsCurrent = editorReplyMatchesCursor(editor.cursor, message.inspect);
    if (inspectIsCurrent) {
      editor.inspect = message.inspect;
      renderEditorSidebar();
    }
    // A category-menu placement of a stat-backed element opens its editor now
    // that the diff carries the new stat, mirroring EditorEditStat after AddStat.
    if (editor.statEditAfterPlace) {
      editor.statEditAfterPlace = false;
      if (message.inspect.hasStat && message.inspect.statId !== undefined) {
        const inspect = message.inspect;
        requestEditorLease({ kind: "stat", boardId: editor.properties.boardId, statId: inspect.statId }, () => openEditorStatSettings(inspect));
      }
    }
  }
  paintOverlay();
  drawScreen();
}

function applyEditorProperties(message: EditorPropertiesMessage) {
  // The board-info half of vanilla's flag (editor.go:242): this message is only
  // ever sent for an ACCEPTED Board Information / world-name change - a refused
  // field returns before the reply is built (editor_session.go SetProperty).
  // A collaborator's accepted change counts too: the world this browser would
  // save has changed either way.
  editor.modified = true;
  adoptEditorProperties(message.properties, false);
  // The frame rides only the copy sent to the members viewing that board.
  if (message.screen && message.screen.length > 0) replaceCells(message.screen);
  renderEditorSidebar();
  paintOverlay();
  drawScreen();
}

// adoptEditorProperties takes only what a properties payload is entitled to
// change. The board half - its name, darkness, exits, and the open
// board's id - is ours to take when the payload is about the board we are
// looking at, or when it is a snapshot addressed to us, which is what a board
// switch is. From a collaborator editing another board it is not: it would
// retitle our board, and it would move editor.properties.boardId, which is this
// client's own record of where it is.
//
// The world half is shared by everyone regardless of where they are standing:
// the switcher's board list, which grows when anybody adds a board and is
// renamed when anybody retitles one, and the world name.
function adoptEditorProperties(properties: EditorProperties, forMe: boolean) {
  if (forMe || properties.boardId === editor.properties.boardId) {
    editor.properties = properties;
    return;
  }
  editor.properties = { ...editor.properties, boards: properties.boards, worldName: properties.worldName };
}

function applyEditorStatSettings(message: EditorStatSettingsMessage) {
  // The stat half of vanilla's flag (editor.go:401), covering both an edited
  // parameter and a saved ZZT-OOP program. As with a diff, a change always
  // redraws the stat's tile, so cells are the proof one landed: a refused stat
  // edit never reaches a reply, and a program the session declined to store
  // redraws nothing.
  if (message.cells.length > 0) editor.modified = true;
  for (const cell of message.cells) setBoardCell(cell);
  editor.inspect = message.inspect;
  editor.cursor = { x: message.inspect.x, y: message.inspect.y };
  renderEditorSidebar();
  paintOverlay();
  drawScreen();
}

// applyEditorProgramText opens the code editor once the server returns the
// requested object/scroll program. Saving is Escape (EditorEditStatText has no
// cancel), which sends the edited lines back as editorProgramSave.
function applyEditorProgramText(message: EditorProgramTextMessage) {
  const statId = message.statId;
  editor.retainLeaseOnClose = false;
  openModal({
    kind: "programEditor",
    title: message.prompt || "Edit Program",
    lines: message.lines.length > 0 ? [...message.lines] : [""],
    linePos: 1,
    charPos: 1,
    insertMode: true,
    labels: message.labels ?? [],
    warnings: message.warnings ?? [],
    onSubmit: (lines) => sendEditorProgramSave(statId, lines),
  });
}

function applySnapshot(message: SnapshotMessage) {
  // A frame the server marked as a watcher's is a different screen, not
  // a player's screen with the parts we happen to have missing.
  if (message.spectator) {
    applyWatchSnapshot(message);
    return;
  }
  setMode("playing");
  setEditorBlinking(false);
  if (message.world && message.world !== worldName) {
    worldName = message.world;
    rememberWorldInPath("play");
  }
  // An arrival snapshot carries our resume token; keep it so a later drop
  // can reclaim this run.
  if (message.resumeToken) {
    saveResumeToken(safeStorage("sessionStorage"), challengeMode && challengeRun ? challengeRun : worldName, message.resumeToken);
  }
  // A challenge frame names its run. The elapsed counter restarts here
  // and nowhere else - it is what the ghost is indexed by, so it must count the
  // ticks of THIS attempt, and a reconnect inside the grace resumes the count
  // rather than restarting the race.
  setPlayBoardId(message.boardId);
  if (message.challenge) {
    challengeMode = true;
    challengeID = message.challenge;
    if (message.challengeRun !== challengeRun) {
      challengeRun = message.challengeRun ?? "";
      challengeElapsed = 0;
      challengeFinished = false;
    }
  }
  playerId = message.you.id;
  myStatId = message.you.statId;
  myX = message.you.x;
  myY = message.you.y;
  // The roster arrives with the snapshot too, and it is the only one a client
  // gets before the first diff - without this a newcomer sees the room in
  // vanilla blue for a tick.
  trackMyStatId(message.players);
  // And with it, which of that roster this player had already blocked.
  // Merged, never assigned: the server's list only covers the players in this
  // snapshot, so it can add knowledge and must not be able to withdraw any.
  blockedPlayerIds = mergeServerBlocks(blockedPlayerIds, message.blockedPlayers);
  followedPlayerIds = mergeServerBlocks(followedPlayerIds, message.followedPlayers);
  // Whether this account may moderate. The server sets it on the arrival
  // snapshots only, like the resume token, so a frame that omits the field
  // leaves the answer standing rather than revoking it - a board change must
  // not quietly take an operator's actions away.
  if (message.operator !== undefined) {
    isOperator = message.operator;
  }
  replaceCells(message.screen);
  drawSidebar();
  updateSidebar(message.hud);
  renderEvents(message.events);
  paintOverlay();
  drawScreen();
}

// applyWatchSnapshot renders a whole board this browser is not in.
//
// The server sends one of these at the join and again whenever the room is
// created or replaced under us - the first player arriving on a board builds it
// and the last one leaving freezes it away - because an incremental diff stream
// has no past to build on across that boundary.
//
// Everything a player's snapshot claims is deliberately dropped: no resume token
// (a watcher has no run to reclaim), no playerId or statId (no stat), no HUD (no
// inventory), no events (nothing a watcher could answer). The roster IS kept:
// it is what the player tints are painted from, and a watcher sees the room's
// people exactly as the people in it do.
function applyWatchSnapshot(message: SnapshotMessage) {
  setMode("watching");
  watching = true;
  if (replaying) {
    replayTick = message.tick ?? replayTick;
    // Only the arrival snapshots say it, so a later one is no withdrawal.
    if (message.replayDivision !== undefined) {
      replayDivision = message.replayDivision;
    }
  }
  setEditorBlinking(false);
  playerId = 0;
  myStatId = -1;
  roster = message.players ?? [];
  watcherCount = message.watchers ?? 0;
  replaceCells(message.screen);
  drawWatchSidebar();
  paintOverlay();
  drawScreen();
}

function applyWatchDiff(message: DiffMessage) {
  if (replaying) {
    replayTick = message.tick ?? replayTick;
  }
  // trackMyStatId keeps the roster the tints are drawn from; it looks for a
  // player id we do not have and simply finds none, which is what a watcher is.
  trackMyStatId(message.players);
  if (message.cells) {
    for (const cell of message.cells) {
      setBoardCell(cell);
    }
  }
  // An absent count means nobody, not "unchanged": this field rides every
  // frame, and the one message that carries nothing else is the one that
  // exists to say the count moved on a board where nothing is running.
  watcherCount = message.watchers ?? 0;
  drawWatchSidebar();
  paintOverlay();
  drawScreen();
}

// startBoardTransition plays the fill-then-reveal fade over a board change.
// The outgoing board is captured first; the incoming snapshot is then applied
// authoritatively (so mid-fade diffs land on `cells` and are never lost), and
// the animation only changes what drawScreen paints, never the model.
function startBoardTransition(snapshot: SnapshotMessage) {
  const old = new Map<number, { ch: number; color: number }>();
  for (let i = 0; i < cells.length; i += 1) {
    if (cells[i].x < BOARD_COLS) {
      old.set(i, { ch: cells[i].ch, color: cells[i].color });
    }
  }
  // Local shuffle - presentation only, so Math.random is fine (the determinism
  // rule governs the simulation, not the client).
  const order = shuffle(boardCellIndices(COLS, BOARD_COLS, ROWS), Math.random);
  boardTransition = createTransition(order);
  transitionOld = old;
  // Apply the new board before the timer starts. applySnapshot's own drawScreen
  // renders through boardTransition at step 0 (all "old"), so the incoming
  // board never flashes before the fade begins.
  applySnapshot(snapshot);
  startTransitionTimer();
}

function endBoardTransition() {
  if (transitionRaf) {
    window.cancelAnimationFrame(transitionRaf);
    transitionRaf = 0;
  }
  boardTransition = null;
  transitionOld = new Map();
}

function startTransitionTimer() {
  if (transitionRaf) {
    window.cancelAnimationFrame(transitionRaf);
    transitionRaf = 0;
  }
  const state = boardTransition;
  if (!state) {
    return;
  }
  const total2 = transitionSteps(state.total);
  const start = performance.now();
  const tick = (now: number) => {
    transitionRaf = 0;
    if (boardTransition !== state) {
      return; // a newer transition superseded this one
    }
    if (mode !== "playing") {
      endBoardTransition(); // left the room mid-fade (quit / editor)
      return;
    }
    const elapsed = now - start;
    state.step = Math.min(total2, Math.floor((elapsed / TRANSITION_DURATION_MS) * total2));
    if (state.step >= total2) {
      endBoardTransition();
      drawScreen();
      return;
    }
    drawScreen();
    transitionRaf = window.requestAnimationFrame(tick);
  };
  transitionRaf = window.requestAnimationFrame(tick);
}

// Stat ids shift when other players leave the board, so track ours - and our
// position, which the pause blink draws over - from every message that carries
// the roster.
function trackMyStatId(players: PlayerSnapshot[] | undefined) {
  if (!players) {
    return;
  }
  // The same pass keeps the whole roster, not just our own row - every
  // other player's square is what the color tint is painted on.
  roster = players;
  if (mode === "playing") {
    tryShowFirstTimeHint("players");
  }
  for (const player of players) {
    if (player.id === playerId) {
      myStatId = player.statId;
      myX = player.x;
      myY = player.y;
      return;
    }
  }
}

function applyDiff(message: DiffMessage) {
  if (mode === "watching") {
    applyWatchDiff(message);
    return;
  }
  setPlayBoardId(message.boardId);
  if (challengeMode && !challengeFinished) {
    challengeElapsed += 1;
  }
  trackMyStatId(message.players);
  if (message.cells) {
    for (const cell of message.cells) {
      setBoardCell(cell);
    }
  }
  if (message.hud) {
    updateSidebar(message.hud);
  }
  renderEvents(message.events);
  paintOverlay();
  drawScreen();
}

function replaceCells(nextCells: ScreenCell[]) {
  cellsRevision += 1;
  for (const cell of cells) {
    cell.ch = 32;
    cell.color = 0x1f;
    cell.element = 0;
  }
  for (const cell of nextCells) {
    setBoardCell(cell);
  }
}

// setBoardCell accepts cells from the server. The sidebar columns are drawn
// locally from HUD data, so a stray legacy sidebar write can never land there.
function setBoardCell(cell: ScreenCell) {
  if (cell.x >= BOARD_COLS) {
    return;
  }
  setCell(cell);
}

function setCell(cell: ScreenCell) {
  if (cell.x < 0 || cell.x >= COLS || cell.y < 0 || cell.y >= ROWS) {
    return;
  }
  // Normalised here rather than at every reader: `element,omitempty` means an
  // absent field is zero, and a cell object that carries `undefined` instead
  // would make every reader repeat the `?? 0`.
  cell.element = cell.element ?? 0;
  cells[cell.y * COLS + cell.x] = cell;
  // ONLY THE BOARD INVALIDATES THE BOARD. cellsRevision tells the 3D view to
  // rebuild its geometry (see feedView3D), and BoardScene.build reads only
  // x < BOARD_COLS, so a sidebar write -- every HUD repaint, and every turn in
  // 3D -- must not bump it, or each one costs a full scene rebuild.
  if (cell.x < BOARD_COLS) {
    cellsRevision += 1;
  }
}

// The on-screen control bar mirrors the screen behind it: gameplay controls
// (Fire/Torch/Pause) only while a room is being played, the title menu's World /
// Play only on the title, and neither behind an open window - a Fire tap is a
// space, and behind a text surface a space belongs in the buffer rather than in
// the game. drawScreen is the one place every mode and modal change already
// passes through, so hanging the sync here is what keeps the bar from falling
// out of step with a screen it does not own. A no-op when there is no bar.
//
// A yes/no prompt is its own mode: it is the one window that answers to
// neither Enter nor the pad, so it is where the bar offers Yes and No instead.
function syncTouchControls() {
  // The 3D state rides along so the ☰ menu offers the 3D rows only
  // while the 3D view is on, labelled for what a tap does now.
  const board3d = view3dOn() && view3d !== null;
  // M39.2: the editor's state rides along too. Its sidebar pickers are not
  // windows, so the menu needs to know when one is reading keys of its own.
  touchControls?.setMode(modal ? (modal.kind === "yesno" ? "prompt" : "modal") : mode, {
    view3d: board3d,
    firstPerson: board3d && view3d!.firstPerson,
    editor: {
      drawing: editor.drawing,
      picker: editor.categoryMenu ? editor.categoryMenu.items : null,
      busy: editor.textMode || editor.sidebarMenu !== null || editor.statPrompt !== null,
    },
    signIn: modal?.kind === "popupEntry" && modal.onSignIn !== undefined,
  });
}

function drawScreen() {
  syncTouchControls();
  if (fontCanvases.length < 16) {
    return;
  }
  const comfort = readEffectiveComfort();
  // In 3D the board columns are a window: cleared to transparent so the scene
  // behind this canvas shows through. Everything drawn OVER the board is still
  // painted here, on top of the world -- a text window, a notice, and the board
  // message the view deliberately lifted out of the scene so it can be read as
  // text rather than stood up as a row of letter-cards.
  const board3d = view3dOn();
  const lifted = board3d && view3d ? view3d.liftedCells() : EMPTY_CELL_SET;
  feedView3D();
  for (let i = 0; i < cells.length; i += 1) {
    const base = cells[i];
    const over = overlay.get(i);
    let ch: number;
    let color: number;
    if (over) {
      ch = over.ch;
      color = over.color;
    } else if (boardTransition && mode === "playing" && base.x < BOARD_COLS) {
      const src = cellSource(boardTransition.orderPos.get(i), boardTransition.step, boardTransition.total);
      if (src === "purple") {
        ch = TRANSITION_FILL_CH;
        color = TRANSITION_FILL_COLOR;
      } else if (src === "old") {
        const o = transitionOld.get(i);
        ch = o ? o.ch : base.ch;
        color = o ? o.color : base.color;
      } else {
        ch = base.ch;
        color = base.color;
      }
    } else {
      ch = base.ch;
      color = base.color;
    }
    if (comfort.reduceFlashing && (ch === 0x01 || ch === CHAR_PLAYER)) {
      ch = CHAR_PLAYER;
      color = COLOR_PLAYER;
    }
    let fg = color & 0x0f;
    const bg = (color >> 4) & 0x0f;
    const x = base.x * CELL_W;
    const y = base.y * CELL_H;
    if (board3d && base.x < BOARD_COLS && !over && !lifted.has(i)) {
      screenCtx.clearRect(x, y, CELL_W, CELL_H);
      continue;
    }

    // A player's 24-bit background cannot be expressed as a bg nibble,
    // so it is consulted here, after the overlay has had its say, and only
    // where the cell being painted is STILL the vanilla player - so a modal, a
    // scroll or a fade drawn over that square suppresses the tint for free.
    // The glyph stays on the existing path: always the white font canvas, which
    // already exists (playerTintForeground - a white ☻ is the player and only
    // the player, whatever it is standing on).
    const tint = playerTints.get(i);
    if (tint !== undefined && ch === CHAR_PLAYER && color === COLOR_PLAYER) {
      screenCtx.fillStyle = tint;
      fg = playerTintForeground(tint);
    } else {
      screenCtx.fillStyle = paletteColor(comfort.palette, bg);
    }
    screenCtx.fillRect(x, y, CELL_W, CELL_H);

    const col = ch % GLYPH_COLS;
    const row = Math.floor(ch / GLYPH_COLS);
    screenCtx.drawImage(
      fontCanvases[fg],
      col * CELL_W,
      row * CELL_H,
      CELL_W,
      CELL_H,
      x,
      y,
      CELL_W,
      CELL_H
    );
  }

  drawSignReadout(board3d);
}

/**
 * A sign is a wall you can read, and it stays in the world: taking the signs
 * out of a board leaves a board that is not the board. But a sign is a row of
 * letters lying on the floor, and from eye height a row of letters is edge-on
 * and unreadable, so the one you are standing at reads itself out along the
 * bottom of the board -- and only that one, because a list of every sign in
 * sight is a menu rather than a place.
 *
 * Drawn after the cell loop, straight onto the canvas: it belongs to no square,
 * so it is not in `cells`, and it must not be in `overlay` either -- that map is
 * the client's window layer, rebuilt by paintOverlay, and a sign written there
 * would be a text window's business.
 */
function drawSignReadout(board3d: boolean) {
  if (!board3d || view3d === null || !view3d.firstPerson) {
    return;
  }
  const sign = view3d.signAtEye();
  if (!sign) {
    return;
  }
  const lines = sign.lines.slice(0, SIGN_READOUT_LINES);
  const top = ROWS - lines.length;
  for (let i = 0; i < lines.length; i += 1) {
    const text = lines[i].slice(0, BOARD_COLS - 2);
    const x0 = Math.max(0, Math.floor((BOARD_COLS - text.length) / 2));
    for (let j = 0; j < text.length; j += 1) {
      const ch = text.charCodeAt(j) & 0xff;
      const px = (x0 + j) * CELL_W;
      const py = (top + i) * CELL_H;
      screenCtx.fillStyle = paletteColor(readEffectiveComfort().palette, SIGN_READOUT_BG);
      screenCtx.fillRect(px, py, CELL_W, CELL_H);
      screenCtx.drawImage(
        fontCanvases[SIGN_READOUT_FG],
        (ch % GLYPH_COLS) * CELL_W,
        Math.floor(ch / GLYPH_COLS) * CELL_H,
        CELL_W,
        CELL_H,
        px,
        py,
        CELL_W,
        CELL_H
      );
    }
  }
}

function writeOverlay(x: number, y: number, color: number, text: string) {
  for (let i = 0; i < text.length; i += 1) {
    const cx = x + i;
    if (cx < 0 || cx >= COLS || y < 0 || y >= ROWS) {
      continue;
    }
    overlay.set(y * COLS + cx, { ch: text.charCodeAt(i) & 0xff, color });
  }
}

let chatMessages: { from: string; playerId?: number; text: string; private?: boolean; outgoing?: boolean; to?: string }[] = [];
// The ids this player has asked not to hear, as the server has confirmed
// them. It is a mirror of the server's own set, never the authority: the roster
// window reads it to decide whether a row offers "block" or "unblock".
let blockedPlayerIds = new Set<number>();
let followedPlayerIds = new Set<number>();
// Whether the server told this connection it may moderate. It decides
// only what the Players window offers; the allowlist behind it is checked again
// on the server for every action, so this is a display flag and nothing more.
let isOperator = false;
let currentChatMessage = "";
let currentChatTimer = 0;
let currentHintMessage = "";
let currentHintTimer = 0;

// A server announcement (currently the shutdown/save warning). Unlike chat it is
// a persistent banner across every mode - the player must not miss it - that
// clears itself a few seconds after the countdown it carries would elapse.
let serverAnnounce = "";
let serverAnnounceTimer = 0;

function handleAnnounceMessage(message: { text: string; seconds?: number }) {
  serverAnnounce = message.text;
  window.clearTimeout(serverAnnounceTimer);
  // Hold the banner past the announced deadline; a fresh announce (the 15s
  // countdown re-broadcast) resets it, and if the server dies mid-countdown the
  // banner still fades instead of sticking forever.
  const holdMs = ((message.seconds ?? 60) + 8) * 1000;
  serverAnnounceTimer = window.setTimeout(() => {
    serverAnnounce = "";
    paintOverlay();
    drawScreen();
  }, holdMs);
  paintOverlay();
  drawScreen();
}

function chatLineText(message: { from: string; text: string; private?: boolean; outgoing?: boolean; to?: string }): string {
  if (message.private) {
    return message.outgoing ? `[PM to ${message.to || "player"}] ${message.text}` : `[PM from ${message.from}] ${message.text}`;
  }
  return `<${message.from}> ${message.text}`;
}

function refreshOpenChatWindow() {
  if (modal && modal.kind === "chat") {
    modal.messages = chatMessages.map(chatLineText);
    paintOverlay();
    drawScreen();
  }
}

function handleChatMessage(message: { from: string; playerId?: number; text: string }) {
  chatMessages.push({ from: message.from, playerId: message.playerId, text: message.text });
  if (chatMessages.length > 50) {
    chatMessages.shift();
  }

  currentChatMessage = chatLineText(message);
  window.clearTimeout(currentChatTimer);
  currentChatTimer = window.setTimeout(() => {
    currentChatMessage = "";
    paintOverlay();
    drawScreen();
  }, 5000);

  if (modal && modal.kind === "chat") {
    refreshOpenChatWindow();
  } else {
    if (message.playerId !== undefined && message.playerId !== playerId) {
      tryShowFirstTimeHint("chat");
    }
    paintOverlay();
    drawScreen();
  }
}

function handlePrivateMessage(message: PrivateMessage) {
  const line = {
    from: message.from || "player",
    playerId: message.fromId,
    text: message.text,
    private: true,
    outgoing: message.outgoing === true,
    to: message.to,
  };
  chatMessages.push(line);
  if (chatMessages.length > 50) {
    chatMessages.shift();
  }
  currentChatMessage = chatLineText(line);
  window.clearTimeout(currentChatTimer);
  currentChatTimer = window.setTimeout(() => {
    currentChatMessage = "";
    paintOverlay();
    drawScreen();
  }, 5000);
  if (modal && modal.kind === "chat") {
    refreshOpenChatWindow();
  } else {
    paintOverlay();
    drawScreen();
  }
}

function seenHintsForThisBrowser() {
  if (authStatus.authenticated) {
    return accountPrefs?.hints ?? null;
  }
  return loadGuestHints(safeStorage("sessionStorage"));
}

function tryShowFirstTimeHint(hint: AccountHintKey) {
  if (!accountPrefsLoaded) {
    return;
  }
  if (hint === "players" && !roster.some((player) => player.id !== playerId)) {
    return;
  }
  if (hintAlreadySeen(seenHintsForThisBrowser(), hint)) {
    return;
  }
  if (authStatus.authenticated) {
    const nextHints = { ...(accountPrefs?.hints ?? {}), [hint]: true };
    accountPrefs = {
      authenticated: true,
      stored: true,
      color: accountPrefs?.color ?? "",
      profile: accountPrefs?.profile ?? EMPTY_ACCOUNT_PROFILE,
      shareLocationWithFollowers: accountPrefs?.shareLocationWithFollowers === true,
      favoriteWorlds: accountPrefs?.favoriteWorlds ?? [],
      comfort: accountPrefs?.comfort ?? DEFAULT_COMFORT,
      hints: {
        players: nextHints.players === true,
        death: nextHints.death === true,
        chat: nextHints.chat === true,
      },
    };
    void saveAccountHint(fetch, hint).then((stored) => {
      if (stored) accountPrefs = stored;
    });
  } else {
    saveGuestHint(safeStorage("sessionStorage"), hint);
  }
  currentHintMessage = FIRST_TIME_HINTS[hint];
  window.clearTimeout(currentHintTimer);
  currentHintTimer = window.setTimeout(() => {
    currentHintMessage = "";
    paintOverlay();
    drawScreen();
  }, 6000);
  paintOverlay();
  drawScreen();
}

function openChatWindow() {
  openModal({
    kind: "chat",
    title: "Global Chat",
    messages: chatMessages.map(chatLineText),
    buffer: "",
    onSubmit: (text) => {
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: "chat", text }));
      }
    },
  });
}

// openBlockWindow is 'L' in play mode: who is here, who has spoken, and
// which of them this player has stopped hearing.
//
// The candidates are the union of the board roster and the recent chat senders,
// because global chat crosses boards and worlds while the roster does not - the
// server only sends the players on the board this client is looking at, so the
// roster alone cannot offer the person who just said something from elsewhere
// (blocks.ts).
function openBlockWindow() {
  const candidates = blockCandidates({
    roster,
    chat: chatMessages,
    blocked: blockedPlayerIds,
    followed: followedPlayerIds,
    self: playerId,
  });
  const byLabel = new Map(candidates.map((candidate) => [blockRowLabel(candidate), candidate]));
  const header = blockWindowHeader(candidates);
  if (candidates.length === 0) {
    openWindow("Players", header, true);
    return;
  }
  openSelectList(
    "Players",
    [...byLabel.keys()],
    (label) => {
      const candidate = byLabel.get(label);
      if (!candidate) {
        return;
      }
      const blockVerb = candidate.blocked ? "Unblock" : "Block";
      const followVerb = candidate.followed ? "Unfollow" : "Follow";
      const choices = [
        { label: "View profile", action: "profile", confirm: "" },
        { label: "Private message", action: "pm", confirm: "" },
        // M37.7: following lives on an account, so it is not offered on a
        // server without sign-in.
        ...(candidate.here && (authStatus.enabled || authStatus.authenticated) ? [{ label: followVerb, action: candidate.followed ? "unfollow" : "follow", confirm: `${followVerb} ${candidate.name}? ` }] : []),
        ...(isOperator ? [] : [{ label: blockVerb, action: candidate.blocked ? "unblock" : "block", confirm: `${blockVerb} ${candidate.name}? ` }]),
        ...moderationChoices(candidate, isOperator),
      ];
      const byAction = new Map(choices.map((choice) => [choice.label, choice]));
      openSelectList(
        "Players",
        [...byAction.keys()],
        (picked) => {
          const choice = byAction.get(picked);
          if (!choice) {
            return;
          }
          if (choice.action === "profile") {
            sendProfileRequest(candidate.id);
            return;
          }
          if (choice.action === "pm") {
            openPrivateMessagePrompt(candidate.id, candidate.handle ? `@${candidate.handle}` : candidate.name);
            return;
          }
          openYesNo(choice.confirm, (yes) => {
            if (!yes) {
              return;
            }
            if (choice.action === "block" || choice.action === "unblock") {
              sendBlock(candidate.id, choice.action === "block");
              return;
            }
            if (choice.action === "follow" || choice.action === "unfollow") {
              sendFollow(candidate.id, choice.action === "follow");
              return;
            }
            sendModerate(candidate.id, choice.action);
          });
        },
        moderationHeader(candidate),
      );
    },
    header,
  );
}

function sendBlock(targetId: number, blocked: boolean) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({ type: MessageTypeBlock, playerId: targetId, blocked }));
  }
}

function sendFollow(targetId: number, follow: boolean) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({ type: MessageTypeFollow, playerId: targetId, follow }));
  }
}

function sendProfileRequest(targetId: number) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({ type: MessageTypeProfileRequest, playerId: targetId }));
  }
}

function openPrivateMessagePrompt(targetId: number, label: string) {
  openPopupEntry(`PM ${label}:`, (text) => {
    if (text === null) return;
    sendPrivateMessage(targetId, text);
  });
}

function sendPrivateMessage(targetId: number, text: string) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({ type: MessageTypePrivateMessage, playerId: targetId, text }));
  }
}

function handlePrivateResultMessage(message: PrivateResultMessage) {
  if (message.delivered) {
    return;
  }
  openWindow("Private Message", ["", `  ${message.text}`, ""], true);
}

// The block's confirmation, and the only message either party gets: the blocked
// player is told nothing at all. The server writes the line because the server is
// what knows which outcome happened - in particular whether the block is durable,
// which it is not when the target is a guest, and which the player must be told
// rather than left to discover tomorrow.
function handleBlockResultMessage(message: BlockResultMessage) {
  if (message.blocked) {
    blockedPlayerIds.add(message.playerId);
  } else {
    blockedPlayerIds.delete(message.playerId);
  }
  openWindow("Players", ["", `  ${message.text}`, ""], true);
}

function handleFollowResultMessage(message: FollowResultMessage) {
  if (message.playerId) {
    if (message.followed) {
      followedPlayerIds.add(message.playerId);
    } else {
      followedPlayerIds.delete(message.playerId);
    }
  }
  openWindow("Players", ["", `  ${message.text}`, ""], true);
}

function sendModerate(targetId: number, action: string) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({ type: MessageTypeModerate, playerId: targetId, action }));
  }
}

// An operator's confirmation, and only the operator's: the server writes the
// line because the server is what knows which outcome happened - in particular
// whether a refusal actually bound to anything, which it does not for a guest.
function handleModerateResultMessage(message: ModerateResultMessage) {
  openWindow("Players", ["", `  ${message.text}`, ""], true);
}

// The other side of the same action, on the screen of the person it landed on. A
// sanction announces itself - that is what separates a mute from a block - and a
// notice that ended the session ends it here too, rather than letting the
// reconnect backoff walk a kicked player straight back in.
function handleModerationNoticeMessage(message: ModerationNoticeMessage) {
  // The announce banner: white-on-red at the top of every mode, so it survives
  // the trip back to the title screen below and is still there to be read.
  handleAnnounceMessage({ text: message.text, seconds: 20 });
  if (message.ended) {
    leaveToTitle();
    return;
  }
  paintOverlay();
  drawScreen();
}

function handleProfileResultMessage(message: ProfileResultMessage) {
  openWindow("Profile", message.lines.length > 0 ? message.lines : ["", "  No profile.", ""], true);
}

function handleReplayErrorMessage(message: ReplayErrorMessage) {
  handleAnnounceMessage({ text: message.text, seconds: 20 });
  leavingToTitle = true;
  window.clearTimeout(retryTimer);
  if (ws) {
    ws.close();
    ws = null;
  }
}

// ---------------------------------------------------------------------------
// The daily challenge
// ---------------------------------------------------------------------------

// openChallengeLanding is /challenge and /challenge/<id>: the landing, inside
// the playable client. It is a CP437 window over the title screen rather than a
// page of its own, because starting a run should feel like pressing P.
async function openChallengeLanding(id: string, options: { rememberPath?: boolean } = {}) {
  let resp: ChallengeResponse;
  try {
    const response = await fetch(id ? "/api/challenge/" + encodeURIComponent(id) : "/api/challenge");
    if (!response.ok) {
      showWorldsOnClose = true;
      // A bare /challenge with nothing scheduled is not a typo, and telling
      // somebody there is no challenge named "" reads like a broken link
      // rather than an empty calendar.
      const missing = id
        ? `  No challenge named "${id.slice(0, 20)}".`
        : "  There is no challenge running.";
      openWindow("Daily Challenge", ["", missing, "", "  Choose a world instead.", ""], true);
      return;
    }
    resp = (await response.json()) as ChallengeResponse;
  } catch {
    showWorldsOnClose = true;
    openUnavailable("Daily Challenge");
    return;
  }
  challengeLanding = resp;
  challengeID = resp.challenge.id;
  if (options.rememberPath !== false) {
    rememberChallengeInPath(resp.challenge.id);
  }
  if (!accountPrefsLoaded) {
    await refreshAuthStatus();
  }
  showChallengeLanding();
}

function showChallengeLanding() {
  const resp = challengeLanding;
  if (!resp) {
    return;
  }
  const lines = challengeLandingLines(resp, {
    signedIn: authStatus.authenticated,
    hasGhost: ghostTrackMatches(challengeGhost, resp.challenge),
    signInAvailable: authStatus.enabled,
  });
  openSelectListIfActions("Daily Challenge", lines, (choice) => {
    if (choice === "start") {
      startChallengeRun();
    } else if (choice === "board") {
      showChallengeLeaderboard();
    } else if (choice === "ghost") {
      startChallengeRun();
    } else if (choice === "bench") {
      void openWorkbench();
    }
  });
}

// openSelectListIfActions shows a window whose selectable rows are the "!key;"
// lines the challenge helpers build. A landing with no actions (an unavailable
// challenge) is a plain window, so Enter closes it instead of waiting for a
// selection that cannot be made.
function openSelectListIfActions(title: string, lines: string[], onPick: (choice: string) => void) {
  const firstAction = lines.findIndex((line) => line.startsWith("!"));
  if (firstAction < 0) {
    openWindow(title, lines, true);
    return;
  }
  openModal({
    kind: "text",
    // The cursor opens ON the first action, not on the prose above it: the text
    // window draws a viewport around linePos, so a cursor left at the top would
    // scroll the actions off the bottom of the frame.
    state: { title, lines, linePos: firstAction + 1, viewingFile: false },
    baseTitle: title,
    moved: false,
    selectable: true,
    requireSelection: true,
    onSelect: onPick,
  });
}

function showChallengeLeaderboard() {
  const rows = challengeLanding?.leaderboard ?? [];
  const assisted = challengeLanding?.assisted ?? [];
  const lines = challengeLeaderboardLines(rows, assisted);
  openSelectListIfActions("Challenge Times", lines, (recordingId) => {
    // Recording ids are server-minted and unique, so a pick is found on
    // exactly one of the two boards.
    const row = rows.find((entry) => entry.recordingId === recordingId);
    if (row) {
      showChallengeRow(row);
      return;
    }
    const assistedRow = assisted.find((entry) => entry.recordingId === recordingId);
    if (assistedRow) {
      showChallengeRow(assistedRow, ASSISTED_DIVISION);
    }
  });
}

function showChallengeRow(row: ChallengeLeaderboardRow, division = "") {
  const assisted = division === ASSISTED_DIVISION;
  openSelectListIfActions(assisted ? "Assisted Run" : "Run", challengeRowActionLines(row, assisted), (choice) => {
    if (!row.recordingId) {
      return;
    }
    if (choice === "watch") {
      // Leave the room first. connect() will not replace a socket that is still
      // open, so watching a replay from inside a run would show the replay
      // shell with no replay in it - and would leave the player standing in
      // their own attempt while they watched somebody else's.
      closeModal();
      disconnectSocket();
      startReplay(row.recordingId);
    } else if (choice === "postcard") {
      window.open(postcardURLForRun(row.recordingId), "_blank", "noopener");
    } else if (choice === "ghost") {
      void loadChallengeGhost(row.recordingId, division);
    }
  });
}

// loadChallengeGhost fetches a track and keeps it LOCAL. Nothing about it is
// told to the server, and a track the server refuses (a run from an older
// definition, or one no row cites) leaves the browser with no ghost rather than
// with a stale one.
async function loadChallengeGhost(recordingId: string, division = "") {
  try {
    const response = await fetch(
      "/api/challenge/ghost?challenge=" + encodeURIComponent(challengeID) + "&recording=" + encodeURIComponent(recordingId)
        + (division ? "&division=" + encodeURIComponent(division) : ""),
    );
    if (!response.ok) {
      challengeGhost = null;
      openWindow("Ghost", ["", "  " + ((await response.text()).trim() || "Ghost unavailable.").slice(0, 42), ""], true);
      return;
    }
    const track = (await response.json()) as ChallengeGhostTrack;
    track.division = division;
    challengeGhost = ghostTrackMatches(track, challengeLanding?.challenge ?? null) ? track : null;
  } catch {
    challengeGhost = null;
  }
  if (!challengeGhost) {
    openWindow("Ghost", ["", "  Ghost unavailable.", ""], true);
    return;
  }
  openSelectListIfActions(
    "Ghost",
    [
      "",
      "  " + ghostStatusLine(challengeGhost),
      ...(challengeGhost.division === ASSISTED_DIVISION ? ["  An assisted run: built tick by tick."] : []),
      "",
      "!start;Race it now",
      "!board;Back to the times",
      "",
    ],
    (choice) => {
      if (choice === "start") {
        startChallengeRun();
      } else if (choice === "board") {
        showChallengeLeaderboard();
      }
    },
  );
}

// startChallengeRun joins a fresh attempt. It is deliberately the same connect()
// every other kind of play uses: the challenge is a query on the socket, not a
// second client.
function startChallengeRun() {
  if (!challengeLanding || !challengeLanding.challenge.available) {
    return;
  }
  closeModal();
  challengeMode = true;
  challengeRun = "";
  challengeElapsed = 0;
  challengeFinished = false;
  challengeID = challengeLanding.challenge.id;
  worldName = challengeLanding.challenge.world;
  disconnectSocket();
  startPlay({ challenge: true });
}

// ---------------------------------------------------------------------------
// The TAS workbench (M38.6)
//
// A watcher's screen over a session the server simulates. The landing is
// fetched again on the way in, because "Import my run" offers the signed-in
// player's own row, and that row may be newer than the landing this browser
// first opened.
async function openWorkbench() {
  const id = challengeLanding?.challenge.id || challengeID;
  if (!id) {
    return;
  }
  try {
    const response = await fetch("/api/challenge/" + encodeURIComponent(id));
    if (response.ok) {
      challengeLanding = (await response.json()) as ChallengeResponse;
    }
  } catch {
    // The workbench still opens; it just cannot offer an import.
  }
  startWorkbench(id);
}

function startWorkbench(id: string) {
  closeModal();
  disconnectSocket();
  closeTitleStream();
  stopOccupancyPolling();
  clearScrolls();
  zztSound.setEnabled(false);
  leavingToTitle = false;
  stopWatchLive();
  // The challenge is kept, not left: its id is the socket's, and its landing
  // is where the import's recording comes from.
  challengeMode = false;
  challengeRun = "";
  challengeID = id;
  watching = true;
  replaying = false;
  workbench = true;
  workbenchStatus = null;
  workbenchNotice = "";
  watcherCount = 0;
  reconnectAttempt = 0;
  // The mode is set before the socket opens: applyMessage drops anything but a
  // snapshot on the title screen, and a refusal can arrive before any frame.
  setMode("watching");
  drawWatchSidebar();
  drawScreen();
  connect();
}

/** workbenchImportRecording is the player's own live run, if the landing has one. */
function workbenchImportRecording(): string {
  if (!authStatus.authenticated) {
    return "";
  }
  return (challengeLanding?.leaderboard ?? []).find((row) => row.you && row.recordingId)?.recordingId ?? "";
}

function sendWorkbenchOps(ops: WorkbenchOp[]) {
  if (!ws || ws.readyState !== WebSocket.OPEN) {
    return;
  }
  for (const op of ops) {
    ws.send(JSON.stringify(op));
  }
}

function handleWorkbenchKey(event: KeyboardEvent) {
  // A closed workbench has nothing to steer: Escape and Q are the way out.
  if (!ws) {
    if (event.code === "Escape" || event.code === "KeyQ") {
      event.preventDefault();
      leaveToTitle();
    }
    return;
  }
  if (event.ctrlKey || event.metaKey || event.altKey) {
    return;
  }
  const own = workbenchKeyFor(event.code);
  if (own === "menu") {
    event.preventDefault();
    openWorkbenchMenu();
    return;
  }
  // One op per press: a held key does not autorepeat ticks into the script.
  if (event.repeat) {
    event.preventDefault();
    return;
  }
  if (own) {
    event.preventDefault();
    workbenchNotice = "";
    sendWorkbenchOps(workbenchKeyOps(workbenchStatus, own));
    return;
  }
  // The play keys, as live play sends them: a keymask for movement and
  // shooting, a command byte for the rest. The server decodes both exactly as
  // it would a live tick, and refuses a key a measured run may not use.
  // Shift on its own is not a tick: it is held with an arrow to shoot.
  if (event.code.startsWith("Shift")) {
    return;
  }
  const bindings = effectiveKeyBindings(readEffectiveComfort());
  let keymask = movementMask(new Set([event.code]), bindings);
  if (keymask !== 0 && event.shiftKey) {
    keymask |= InputMaskShift;
  }
  const key = keymask === 0 ? commandKey(event, bindings) : 0;
  if (keymask === 0 && key === 0) {
    return;
  }
  event.preventDefault();
  workbenchNotice = "";
  sendWorkbenchOps(workbenchInputOps(workbenchStatus, { keymask, key }));
}

function openWorkbenchMenu() {
  const importRecording = workbenchImportRecording();
  const lines = workbenchMenuLines(workbenchStatus, { canImport: importRecording !== "" });
  openSelectListIfActions("TAS Workbench", lines, (choice) => {
    closeModal();
    if (choice === "leave") {
      leaveToTitle();
      return;
    }
    sendWorkbenchOps(workbenchMenuOps(workbenchStatus, choice, importRecording));
  });
}

function handleWorkbenchStatus(message: WorkbenchStatusMessage) {
  if (!workbench) {
    return;
  }
  workbenchStatus = message;
  drawWatchSidebar();
  drawScreen();
}

function handleWorkbenchError(message: WorkbenchErrorMessage) {
  if (!workbench) {
    return;
  }
  // An op's refusal leaves the session as it was; it is said on the sidebar.
  // One with no op ended the session (idle, busy, unavailable).
  if (message.op) {
    workbenchNotice = message.reason;
    drawWatchSidebar();
    drawScreen();
    return;
  }
  endWorkbench(message.reason);
}

// endWorkbench is the one way a workbench ends that the player did not choose:
// the notice stays on screen, nothing reconnects, and Escape or Q leaves.
function endWorkbench(reason: string) {
  connected = false;
  stopInputSampler();
  window.clearTimeout(retryTimer);
  workbenchNotice = reason;
  if (ws) {
    const socket = ws;
    ws = null;
    socket.close();
  }
  drawWatchSidebar();
  drawConnectionNotice("Esc to leave");
}

function downloadWorkbenchScript(message: WorkbenchScriptMessage) {
  if (!workbench) {
    return;
  }
  const blob = new Blob([JSON.stringify(message.script)], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = workbenchExportFileName(message.script);
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 0);
}

function handleWorkbenchSubmit(message: WorkbenchSubmitMessage) {
  if (!workbench) {
    return;
  }
  const recordingId = message.result.recordingId ?? "";
  openSelectListIfActions("Assisted Run", workbenchSubmitLines(message), (choice) => {
    closeModal();
    if (choice === "replay" && recordingId) {
      startReplay(recordingId);
    }
  });
}

function handleChallengeResult(message: ChallengeResultMessage) {
  challengeFinished = true;
  // Refresh the landing so the leaderboard behind the result is the one this
  // run just changed, rather than the copy fetched before it started.
  void refreshChallengeLanding();
  openSelectListIfActions("Challenge Result", challengeResultLines(message), (choice) => {
    if (choice === "again") {
      startChallengeRun();
    } else if (choice === "board") {
      showChallengeLeaderboard();
    }
  });
}

async function refreshChallengeLanding() {
  if (!challengeID) {
    return;
  }
  try {
    const response = await fetch("/api/challenge/" + encodeURIComponent(challengeID));
    if (response.ok) {
      challengeLanding = (await response.json()) as ChallengeResponse;
    }
  } catch {
    // A landing we could not refresh is stale, not wrong: the result window
    // above is the server's own word on this run either way.
  }
}

function handleChallengeError(message: ChallengeErrorMessage) {
  challengeMode = false;
  challengeRun = "";
  leavingToTitle = true;
  window.clearTimeout(retryTimer);
  disconnectSocket();
  showWorldsOnClose = true;
  openWindow("Daily Challenge", ["", "  " + message.reason.slice(0, 42), ""], true);
}

// leaveChallenge forgets the run this browser was in. The ghost goes with it:
// a track is loaded for a challenge, and carrying one into ordinary play would
// draw a stranger's path over a world it was never recorded in.
//
// A full page reload orphans a run for the same reason - the run key lives only
// here - and that is the intended rule: the run idles out and is evicted, and
// nothing was scored, exactly as an abandon.
function leaveChallenge() {
  challengeMode = false;
  challengeRun = "";
  challengeGhost = null;
  challengeElapsed = 0;
  challengeFinished = false;
}

function stopInputSampler() {
  window.clearInterval(inputTimer);
  inputTimer = 0;
}

function disconnectSocket() {
  // The sampler belongs to the socket: a challenge "again" or "watch" that left
  // it running would stack another 55ms timer per retry.
  stopInputSampler();
  if (ws) {
    const socket = ws;
    ws = null;
    socket.close();
  }
}

function rememberChallengeInPath(id: string) {
  const path = challengePath(id);
  if (window.location.pathname !== path) {
    window.history.replaceState(null, "", path);
  }
}

function openReplayPostcard() {
  if (!replaying || !replayID) {
    return;
  }
  const ticks = 30;
  const start = Math.max(0, replayTick - Math.floor(ticks / 2));
  const url = new URL("/api/replay/postcard.gif", window.location.href);
  url.searchParams.set("id", replayID);
  url.searchParams.set("start", String(start));
  url.searchParams.set("ticks", String(ticks));
  url.searchParams.set("board", "1");
  url.searchParams.set("replay", replayLinkPath(replayID));
  window.open(url.toString(), "_blank", "noopener");
}

function openAccountMenu() {
  if (!authStatus.authenticated) {
    openSelectList("Account", ["Comfort settings", "Sign in"], (entry) => {
      if (entry === "Comfort settings") {
        openComfortMenu();
      } else if (authStatus.enabled) {
        startGoogleSignIn();
      }
    }, ["  Guest settings stay in this browser."]);
    return;
  }
  const sharing = accountPrefs?.shareLocationWithFollowers === true;
  const favorite = accountPrefs?.favoriteWorlds.includes(worldName) === true;
  const entries = [favorite ? "Unfavorite this world" : "Favorite this world", "Edit profile", "Comfort settings", sharing ? "Hide my location" : "Share my location", "Export my data", "Delete my account", "Sign out"];
  openSelectList("Account", entries, (entry) => {
    // M37.3: the server answers with an attachment, so the browser saves the
    // file and this page stays where it is.
    if (entry === "Export my data") {
      window.location.href = "/api/account/export";
      return;
    }
    if (entry === "Delete my account") {
      openDeleteAccount();
      return;
    }
    if (entry === "Sign out") {
      void fetch("/api/auth/logout", { method: "POST" }).then(() => refreshAuthStatus());
      return;
    }
    if (entry === "Favorite this world" || entry === "Unfavorite this world") {
      const next = entry === "Favorite this world";
      void saveFavoriteWorld(fetch, worldName, next).then((stored) => {
        if (!stored) {
          openWindow("Account", ["", "  Favorite was not saved.", ""], true);
          return;
        }
        accountPrefs = stored;
        openWindow("Account", ["", `  ${next ? "Favorited" : "Unfavorited"} ${worldName}.`, ""], true);
      });
      return;
    }
    if (entry === "Edit profile") {
      openProfileEditor();
      return;
    }
    if (entry === "Comfort settings") {
      openComfortMenu();
      return;
    }
    if (entry === "Share my location" || entry === "Hide my location") {
      const next = entry === "Share my location";
      void saveShareLocationWithFollowers(fetch, next).then((stored) => {
        if (!stored) {
          openWindow("Account", ["", "  Location setting was not saved.", ""], true);
          return;
        }
        accountPrefs = stored;
        openWindow("Account", ["", `  Friend location ${next ? "shared" : "hidden"}.`, ""], true);
      });
    }
  });
}

function comfortLines(comfort: ComfortPreferences): string[] {
  return [
    `Key preset: ${comfort.keyPreset}`,
    "Bind Up key",
    "Bind Torch key",
    "Reset bindings",
    `Reduce flashing: ${comfort.reduceFlashing ? "on" : "off"}`,
    `Palette: ${comfort.palette}`,
  ];
}

function openComfortMenu() {
  const comfort = readEffectiveComfort();
  openSelectList("Comfort", comfortLines(comfort), (entry) => {
    const next = normalizeComfortPreferences(comfort);
    if (entry.startsWith("Key preset:")) {
      next.keyPreset = next.keyPreset === "vanilla" ? "one-handed" : next.keyPreset === "one-handed" ? "custom" : "vanilla";
      if (next.keyPreset !== "custom") {
        next.keyBindings = {};
      }
      writeEffectiveComfort(next);
      openComfortMenu();
      return;
    }
    if (entry === "Bind Up key") {
      openBindingPrompt("up");
      return;
    }
    if (entry === "Bind Torch key") {
      openBindingPrompt("torch");
      return;
    }
    if (entry === "Reset bindings") {
      next.keyPreset = "vanilla";
      next.keyBindings = {};
      writeEffectiveComfort(next);
      openComfortMenu();
      return;
    }
    if (entry.startsWith("Reduce flashing:")) {
      next.reduceFlashing = !next.reduceFlashing;
      writeEffectiveComfort(next);
      openComfortMenu();
      return;
    }
    if (entry.startsWith("Palette:")) {
      next.palette = next.palette === "vanilla" ? "high-contrast" : next.palette === "high-contrast" ? "colorblind-assist" : "vanilla";
      writeEffectiveComfort(next);
      openComfortMenu();
    }
  }, authStatus.authenticated ? [] : ["  Guest settings stay in this browser."]);
}

// M37.3a: deleting the account, confirmed by typing its username, which the
// server checks. Done, the page starts again as a guest's first screen.
function openDeleteAccount() {
  openPopupEntry("Type your username to delete your account:", (typed) => {
    if (typed === null) return;
    void fetch("/api/account/delete", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ confirm: typed.trim() }),
    })
      .then((response) => {
        if (response.ok) {
          window.location.href = "/";
          return;
        }
        openWindow("Account", ["", response.status === 400 ? "  That is not your username." : "  The account could not be deleted.", "  Nothing was deleted.", ""], true);
      })
      .catch(() => {
        openWindow("Account", ["", "  The account could not be deleted.", "  Nothing was deleted.", ""], true);
      });
  }, POPUP_Y_CENTERED);
}

function openProfileEditor() {
  if (!authStatus.authenticated) {
    openWindow("Profile", ["", "  Sign in to keep a profile.", ""], true);
    return;
  }
  const current = accountPrefs?.profile ?? EMPTY_ACCOUNT_PROFILE;
  openPopupEntry(`Handle @${current.handle || ""}:`, (handle) => {
    if (handle === null) return;
    openPopupEntry(`Name ${current.displayName || authDisplayName()}:`, (displayName) => {
      if (displayName === null) return;
      openPopupEntry(`About ${current.about[0] || ""}:`, (about) => {
        if (about === null) return;
        const profile: AccountProfilePreferences = {
          handle: handle.trim(),
          displayName: displayName.trim(),
          about: about.trim() ? [about.trim()] : [],
        };
        void saveAccountProfile(fetch, profile).then((stored) => {
          if (!stored) {
            openWindow("Profile", ["", "  Profile was not saved.", "  That handle may be taken.", ""], true);
            return;
          }
          accountPrefs = stored;
          if (mode === "title") {
            redrawTitleSidebar();
            paintOverlay();
            drawScreen();
          }
          openWindow("Profile", ["", "  Profile saved.", ""], true);
        });
      });
    });
  });
}

// readStoredPlayerColor is this browser's answer to "what color is my ☻": the
// account's, for a signed-in player who has chosen one, and this browser's own
// localStorage pick otherwise. Everything that needs the
// color reads it through here - the join, the title swatch, and the picker's
// starting row - so the three cannot drift apart. A stored value that is not a
// "#RRGGBB" triple, from either source, is read as no pick at all rather than
// sent on to other people's canvases.
function readStoredPlayerColor(): string {
  return effectivePlayerColor({ account: accountPrefs, local: loadPlayerColor(safeStorage("localStorage")) });
}

function readEffectiveComfort(): ComfortPreferences {
  return effectiveComfort({ account: accountPrefs, local: loadGuestComfort(safeStorage("localStorage")) });
}

function writeEffectiveComfort(next: ComfortPreferences) {
  const comfort = normalizeComfortPreferences(next);
  const invalid = validateComfortPreferences(comfort);
  if (invalid) {
    openWindow("Comfort", ["", "  Key binding conflict.", ""], true);
    return;
  }
  if (authStatus.authenticated) {
    accountPrefs = {
      authenticated: true,
      stored: true,
      color: accountPrefs?.color ?? "",
      hints: accountPrefs?.hints ?? { players: false, death: false, chat: false },
      profile: accountPrefs?.profile ?? EMPTY_ACCOUNT_PROFILE,
      shareLocationWithFollowers: accountPrefs?.shareLocationWithFollowers === true,
      favoriteWorlds: accountPrefs?.favoriteWorlds ?? [],
      comfort,
    };
    void saveAccountComfort(fetch, comfort).then((stored) => {
      if (stored) {
        accountPrefs = stored;
        refreshFontPalette();
        paintOverlay();
        drawScreen();
      }
    });
  } else {
    saveGuestComfort(safeStorage("localStorage"), comfort);
  }
  refreshFontPalette();
  setPaused(paused);
  setEditorBlinking(mode === "editor");
  paintOverlay();
  drawScreen();
}

// openColorPicker is the title menu's ' C '. The pick is stored and
// nothing else happens: the color is read again at every join (see connect()),
// so it reaches the room the next time P is pressed, and a pick made after a
// drop reaches the reconnect - without a rejoin being anyone's problem.
//
// Where it is stored: a signed-in player's pick goes to their
// account, so it is waiting for them in the next world and the next browser; a
// guest keeps localStorage, having no durable identity to key on. The two are
// deliberately not written together: a signed-in player who signs out falls
// back to whatever this browser picked as a guest, rather than to a copy of an
// account preference they may no longer want.
function openColorPicker() {
  openModal(
    newColorPickerModal(readStoredPlayerColor(), (color) => {
      if (color === null) {
        return; // Escape: the window closes and nothing has changed.
      }
      if (authStatus.authenticated) {
        // Held optimistically so the swatch and the next join reflect the pick
        // immediately; the server's answer replaces it when it lands, and a
        // failed write leaves the optimistic value rather than silently
        // reverting under the player.
        accountPrefs = {
          authenticated: true,
          stored: true,
          color,
          hints: accountPrefs?.hints ?? { players: false, death: false, chat: false },
          profile: accountPrefs?.profile ?? EMPTY_ACCOUNT_PROFILE,
          shareLocationWithFollowers: accountPrefs?.shareLocationWithFollowers === true,
          favoriteWorlds: accountPrefs?.favoriteWorlds ?? [],
          comfort: accountPrefs?.comfort ?? DEFAULT_COMFORT,
        };
        void saveAccountColor(fetch, color).then((stored) => {
          if (stored) {
            accountPrefs = stored;
          }
        });
      } else if (color) {
        savePlayerColor(safeStorage("localStorage"), color);
      } else {
        clearPlayerColor(safeStorage("localStorage"));
      }
      // The menu row's swatch is drawn from the stored value, so redraw it.
      if (mode === "title") {
        drawTitleSidebar(
          writeText,
          titleFriendlyName,
          authDisplayName(),
          authStatus.enabled,
          serverOccupancy,
          readStoredPlayerColor(),
        );
      }
    }),
  );
}

// repaintPlayerTints rebuilds the player color layer from the live roster and
// the cells the server drew. It is rebuilt with the overlay because the two
// have the same lifetime - one message changes both - and it is empty outside a
// room, where there is no roster and the board is a title screen.
function repaintPlayerTints() {
  playerTints.clear();
  // The title menu's ' C ' row and the picker's preview are the same
  // paint as the board - a ☻ the server would have drawn (char 2 in 0x1F) with
  // a 24-bit background over it. Going through the one override rather than a
  // second drawing path is what stops a preview from promising a color the
  // game would not actually give you.
  if (mode === "title") {
    const stored = readStoredPlayerColor();
    if (stored) {
      playerTints.set(TITLE_COLOR_SWATCH.y * COLS + TITLE_COLOR_SWATCH.x, stored);
    }
  }
  if (modal && modal.kind === "colorPicker") {
    const preview = colorPickerPreview(modal);
    if (preview) {
      playerTints.set(preview.y * COLS + preview.x, preview.rgb);
    }
  }
  if (mode !== "playing") {
    return;
  }
  for (const tint of playerTintCells({ roster, cells, boardCols: BOARD_COLS })) {
    playerTints.set(tint.y * COLS + tint.x, tint.rgb);
  }
}

// paintOverlay rebuilds the modal layer from scratch each frame, so a modal
// never has to restore what was underneath it. The pause layer goes underneath
// the modal: a paused player can still have a scroll open over the board.
function paintOverlay() {
  overlay.clear();
  repaintPlayerTints();
  // Server announcements (the shutdown/save warning) sit at the very top in
  // white-on-red across every mode - losing this one is losing your game.
  if (serverAnnounce) {
    writeOverlay(0, 0, 0x4f, serverAnnounce.slice(0, 60).padEnd(60, " "));
  }
  if (mode === "playing") {
    if (currentHintMessage) {
      writeOverlay(0, 24, 0x1e, currentHintMessage.slice(0, 60).padEnd(60, " "));
    } else if (currentChatMessage) {
      writeOverlay(0, 24, 0x1e, currentChatMessage.slice(0, 60).padEnd(60, " "));
    }
    // The challenge ghost. It is one overlay cell drawn over this browser's canvas
    // at the position the recorded run held after the same number of ticks -
    // local, read-only, and invisible to everyone else in the room, because it
    // is painted here rather than sent anywhere.
    if (challengeMode && challengeGhost) {
      const ghost = ghostOverlayCell(challengeGhost, challengeElapsed, playBoardId);
      // Never over this browser's own ☻: a ghost standing where you are (the
      // shared spawn tile, every run) would hide you rather than race you.
      const onMe = ghost !== null && ghost.x + 1 === myX && ghost.y + 1 === myY;
      if (ghost && !onMe && ghost.x >= 0 && ghost.x < BOARD_COLS) {
        overlay.set(ghost.y * COLS + ghost.x, { ch: ghost.ch, color: ghost.color });
      }
    }
  }
  if (mode === "editor") {
    // The cross cursor and collaborator markers blink off on phase 0 so the
    // board tile (and any object beneath) shows through - see editor_cursor.ts.
    const cells = editorCursorOverlay({
      blink: editor.blink,
      cursor: editor.cursor,
      presence: editor.presence,
      selfId: editor.memberId,
      boardCols: BOARD_COLS,
      rows: ROWS,
      // Our own board: editor.properties only tracks snapshots that are ours,
      // so this is the board we are actually viewing.
      boardId: editor.properties.boardId,
    });
    for (const cell of cells) {
      writeOverlay(cell.x, cell.y, cell.color, cell.text);
    }
  }
  if (paused) {
    paintPause();
  }
  if (modal) {
    renderModal(writeOverlay, modal);
  }
}

// paintPause is GAME.PAS:1518-1533. Note what actually blinks: the "Pausing..."
// label is written unconditionally every frame, and it is the PLAYER GLYPH that
// alternates with a blank. Board column x maps to screen column x-1.
function paintPause() {
  writeOverlay(64, 5, 0x1f, "Pausing...");
  if (myX <= 0 || myY <= 0) {
    return;
  }
  if (pauseBlink) {
    writeOverlay(myX - 1, myY - 1, COLOR_PLAYER, String.fromCharCode(CHAR_PLAYER));
  } else {
    writeOverlay(myX - 1, myY - 1, 0x0f, " ");
  }
}

function setPaused(next: boolean) {
  if (paused === next) {
    return;
  }
  paused = next;
  window.clearInterval(pauseTimer);
  pauseTimer = 0;
  if (paused) {
    pauseBlink = true;
    if (!reducedBlinkOn(readEffectiveComfort())) {
      pauseTimer = window.setInterval(() => {
        pauseBlink = !pauseBlink;
        paintOverlay();
        drawScreen();
      }, PAUSE_BLINK_MS);
    }
  }
  paintOverlay();
  drawScreen();
}

// setEditorBlinking mirrors setPaused: an interval drives the editor cursor's
// 3-phase blink while in editor mode and is torn down on the way out. Idempotent
// so the several editor-entry paths (startEditor, editor snapshots) can all call
// it without stacking timers.
function setEditorBlinking(on: boolean) {
  if (on) {
    if (editor.blinkTimer) return;
    editor.blink = EDITOR_BLINK_PHASES - 1; // start on a cursor-shown phase
    if (reducedBlinkOn(readEffectiveComfort())) return;
    editor.blinkTimer = window.setInterval(() => {
      editor.blink = (editor.blink + 1) % EDITOR_BLINK_PHASES;
      paintOverlay();
      drawScreen();
    }, EDITOR_BLINK_MS);
    return;
  }
  window.clearInterval(editor.blinkTimer);
  editor.blinkTimer = 0;
  editor.blink = EDITOR_BLINK_PHASES - 1;
}

function openModal(next: Modal) {
  stopHeldInput();
  modal = next;
  mobileTextInput.sync(modal, routeMobileModalInput);
  paintOverlay();
  drawScreen();
}

function openBindingPrompt(action: KeyAction) {
  bindingCaptureAction = action;
  openWindow("Comfort", ["", `  Press a key for ${action}.`, "", "  Esc cancels.", ""], true);
}

function routeBindingCapture(event: KeyboardEvent): boolean {
  if (!bindingCaptureAction) {
    return false;
  }
  event.preventDefault();
  if (event.code === "Escape") {
    bindingCaptureAction = "";
    closeModal();
    openComfortMenu();
    return true;
  }
  if (!event.code || event.ctrlKey || event.metaKey || event.altKey) {
    return true;
  }
  const comfort = normalizeComfortPreferences(readEffectiveComfort());
  comfort.keyPreset = "custom";
  comfort.keyBindings = { ...comfort.keyBindings, [bindingCaptureAction]: [event.code] };
  const invalid = validateComfortPreferences(comfort);
  const action = bindingCaptureAction;
  bindingCaptureAction = "";
  closeModal();
  if (invalid) {
    openWindow("Comfort", ["", `  ${event.code} conflicts.`, ""], true);
    return true;
  }
  writeEffectiveComfort(comfort);
  openWindow("Comfort", ["", `  ${action} bound to ${event.code}.`, ""], true);
  return true;
}

function openWindow(title: string, lines: string[], viewingFile: boolean, replyStatId = -1) {
  if (lines.length === 0) {
    return;
  }
  openModal({
    kind: "text",
    state: { title, lines, linePos: 1, viewingFile },
    baseTitle: title,
    moved: false,
    selectable: replyStatId >= 0,
    onSelect: (label) => selectScrollReply(replyStatId, label),
    // Vanilla opens a "!-FILE" link from any text window, a scroll's included
    // (TXTWIND.PAS resolves the `-` branch above its hyperlinkAsSelect test).
    // The help window REPLACES this one rather than closing it, which is what
    // vanilla does and also what keeps the promise this window may have made:
    // a scroll owes its object a reply, and openModal leaves the open scroll
    // (scrolls.openStatId) alone, so the dismissal is still sent when the reader finally closes
    // whatever the link led to.
    //
    // The title rides along unchanged because TextWindowOpenFile never sets
    // one - the window a link opens is still the window you opened.
    onOpenFile: (pointer) => openHelp(helpFileFor(pointer), title, { fetchLines: fetchHelpLines, openModal }),
  });
}

// openSelectList is vanilla's selectable file window (GameWorldLoad's "Saved
// Games"). The lines are rendered as text-window hyperlinks so that Enter yields
// the entry itself; openWindow's own selectable path is bound to scroll replies.
function openSelectList(
  title: string,
  entries: string[],
  onPick: (entry: string) => void,
  header: string[] = [],
) {
  if (entries.length === 0) {
    return;
  }
  const lines = [...header, ...entries.map((entry) => `!${entry};${entry}`)];
  openModal({
    kind: "text",
    // The cursor starts on the first entry, not on the prose above it.
    state: { title, lines, linePos: header.length + 1, viewingFile: false },
    baseTitle: title,
    moved: false,
    selectable: true,
    // Enter on a blurb line must not dismiss a picker the player has to answer.
    requireSelection: header.length > 0,
    onSelect: onPick,
  });
}

function openEntry(
  label: string,
  suffix: string,
  width: number,
  charset: "any" | "alphanum",
  onSubmit: (text: string | null) => void,
  buffer = "",
) {
  openModal({ kind: "entry", label, suffix, width, buffer, charset, onSubmit });
}

function openPopupEntry(
  question: string,
  onSubmit: (text: string | null) => void,
  y?: number,
) {
  openModal({ kind: "popupEntry", question, buffer: "", onSubmit, y });
}

// openYesNo is SidebarPromptYesNo.
function openYesNo(message: string, onAnswer: (yes: boolean) => void) {
  openModal({ kind: "yesno", message, onAnswer });
}

// Scrolls arrive as events and must never overwrite one another, nor anything
// else on screen: scroll_queue.ts decides whether one opens, waits, or is
// dropped. The scroll on screen is scrolls.openStatId; its reply, sent
// on dismiss, is what unfreezes this player server-side.
const scrolls = new ScrollQueue();
// A selected hyperlink already sent its label. closeModal still owns queue
// advancement, but must not follow a real choice with an empty dismiss reply.
let scrollReplySent = false;

function enqueueScroll(scroll: PendingScroll) {
  // A modal that is not a scroll (chat and its draft, a prompt) is never
  // replaced by one: the scroll waits until it closes.
  if (scrolls.offer(scroll, modal !== null && scrolls.openStatId < 0) === "show") {
    showScroll(scroll);
  }
}

// showQueuedScrollSoon opens the next waiting scroll once nothing else is on
// screen. It is deferred because callers close one modal and open another in
// the same breath; a scroll popped between the two would be covered by the
// second, still owed a reply that the wrong close would then send.
function showQueuedScrollSoon() {
  if (scrolls.length === 0) {
    return;
  }
  queueMicrotask(() => {
    if (modal !== null || scrolls.openStatId >= 0 || mode !== "playing") {
      return;
    }
    const next = scrolls.next();
    if (next) {
      showScroll(next);
    }
  });
}

function showScroll(scroll: PendingScroll) {
  scrolls.opened(scroll);
  scrollReplySent = false;
  openWindow(scroll.title, scroll.lines, false, scroll.statId);
}

function clearScrolls() {
  scrolls.clear();
  scrollReplySent = false;
}

function closeModal() {
  bindingCaptureAction = "";
  const scrollStatId = scrolls.closed()?.statId ?? -1;
  const replySent = scrollReplySent;
  scrollReplySent = false;
  modal = null;
  if (mobileTextInput.close()) {
    canvas.focus();
  }
  if (editor.activeLease) {
    if (editor.retainLeaseOnClose) {
      editor.retainLeaseOnClose = false;
    } else {
      releaseActiveEditorLease();
    }
  }

  if (scrollStatId >= 0) {
    // An empty label is "dismissed, no hyperlink". The engine ignores it; the
    // RoomManager reads it as this player having finished reading, and lets
    // them move again. A hyperlink pick already sent its own reply.
    if (!replySent) {
      sendScrollReply(scrollStatId, "");
    }
    const next = scrolls.next();
    if (next) {
      showScroll(next);
      return;
    }
  }

  if (pendingHighScore) {
    pendingHighScore = false;
    openHighScoreName();
    return;
  }
  if (returnToTitleOnClose) {
    returnToTitleOnClose = false;
    leaveToTitle();
    return;
  }
  if (showWorldsOnClose) {
    showWorldsOnClose = false;
    void showWorlds();
    return;
  }
  // Repaint rather than clear: the pause layer may still be underneath.
  paintOverlay();
  drawScreen();
  // A scroll that arrived while chat or a prompt was open has waited for it.
  showQueuedScrollSoon();
}

// openHighScoreName is PopupPromptString("Congratulations!  Enter your name:").
function openHighScoreName() {
  openModal({
    kind: "popupEntry",
    question: "Congratulations!  Enter your name:",
    buffer: "",
    // ZZT-QUIRK: Escape leaves the name empty and the entry is still recorded,
    // occupying a slot that HighScoresInitTextWindow then skips because its
    // name is blank (GAME.PAS PopupPromptString clears the buffer up front).
    onSubmit: (name) => sendHighScoreName(name ?? ""),
  });
}

function sendScrollReply(statId: number, label: string) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || playerId === 0) {
    return;
  }
  ws.send(JSON.stringify({ type: MessageTypeScrollReply, playerId, statId, label }));
}

function selectScrollReply(statId: number, label: string) {
  // The immediate close after Enter is still responsible for opening the next
  // queued scroll. Mark this reply so that closeModal does not send a second,
  // empty reply to the same object.
  scrollReplySent = true;
  sendScrollReply(statId, label);
}

// writeText mirrors the engine's VideoWriteText: each code unit of `text` is a
// CP437 byte, written left to right with a single DOS attribute byte.
function writeText(x: number, y: number, color: number, text: string) {
  for (let i = 0; i < text.length; i += 1) {
    setCell({ x: x + i, y, ch: text.charCodeAt(i) & 0xff, color });
  }
}

function drawSidebar() {
  paintSidebar(writeText);
  drawView3DRows();
}

// WHERE NORTH IS, from where you are standing -- a needle, not a heading.
//
// The arrow points at north rather than naming the way you face, because that
// is the question a player in a board actually has. ZZT worlds are written in
// compass directions: a scroll says the vault is north of here, the board above
// is north, and every door a world author placed was placed in those terms. Told
// only that you face east, you still have to work out which way north is; told
// where north is, you already know which way you face.
//
// Indexed by facing, so north is ahead when you face north, to your left when
// you face east, behind you facing south, to your right facing west. CP437
// 0x18..0x1B are the four arrows in the font the board is already drawn with.
//
// Four entries and no rose, because the eye-level camera is COMPASS LOCKED:
// `facing` is a discrete 0..3 and A and D quarter-turn it. A rose would be a
// dozen cells spent rendering one of four facts.
const NORTH_NEEDLE = ["\u0018N", "\u001bN", "\u0019N", "\u001aN"];

/**
 * The 3D view's own sidebar rows.
 *
 * Rows 13 and 24 are the two vanilla leaves blank (GAME.PAS:1441-1455 writes
 * 14-19 and 21-23), and row 20 is already spent on Players. Row 13 carries the
 * toggle, always, because a feature nobody can see does not exist. Row 24
 * carries the camera keys, and only while you are in the world, where they
 * mean something.
 *
 * The label names where 3 GOES, not where you are: the row reads as an
 * instruction, like every other row in this sidebar.
 */
function drawView3DRows() {
  if (mode !== "playing") {
    return;
  }
  const inWorld = view3dOn();
  sidebarClearLine(writeText, 13);
  writeText(62, 13, 0x30, " 3 ");
  // "Standard view", not "classic" or "text": the name a player should see for
  // the view they already know. The mode is called `classic` in the code and in
  // the ?view= parameter, where it names a camera rather than a product.
  writeText(65, 13, 0x1f, (inWorld ? " Standard view" : " 3D view").padEnd(14, " "));
  sidebarClearLine(writeText, 24);
  if (inWorld) {
    // At eye level A and D turn you and the arrows are read in the frame that
    // turning moves, so the row has to say which way that is -- an arrow that
    // walks you somewhere you are not looking is only confusing while nothing
    // on screen says where you are looking. Pulled back there is no heading to
    // report: the orbit swings freely and the arrows are board directions.
    const eyeLevel = view3d !== null && view3d.firstPerson;
    // At eye level W and S walk like the arrows, so only A and D are camera
    // keys and the row names just those two.
    writeText(61, 24, 0x30, eyeLevel ? "  AD  " : " WASD ");
    writeText(67, 24, 0x1f, eyeLevel ? " Turn" : " Look");
    if (eyeLevel && view3d !== null) {
      writeText(73, 24, 0x1e, NORTH_NEEDLE[view3d.facing]);
    }
  }
  // Row 21 is vanilla's " S  Save game", and in the world S looks down instead,
  // so the row must not promise a save the key does not make. It is
  // the one binding the 3D view takes away, and the sidebar is where a player
  // finds out -- not by pressing S and watching the ceiling move.
  writeText(62, 21, 0x70, " S ");
  writeText(65, 21, 0x1f, (inWorld ? " Save: press 3" : " Save game").padEnd(14, " "));
}

function updateSidebar(hud: HudSnapshot) {
  zztSound.setEnabled(hud.soundEnabled);
  paintSidebarHud(writeText, hud);
}

function drawWatchSidebar() {
  if (workbench) {
    paintWorkbenchSidebar(writeText, workbenchStatus, workbenchNotice);
    return;
  }
  paintWatchSidebar(writeText, watcherCount, replaying, watchLiveLabel, replayDivision === ASSISTED_DIVISION ? "Assisted run" : "");
}

// The first time an in-game sound arrives that the browser cannot voice,
// say why in the console instead of failing silently. "not running" means the
// AudioContext never unlocked (autoplay policy / no gesture reached unlock);
// "disabled" means hud.soundEnabled muted the synth (the 'B' toggle).
let soundUnplayableWarned = false;
function warnIfSoundUnplayable() {
  if (soundUnplayableWarned) {
    return;
  }
  const d = zztSound.diagnostics();
  if (d.contextState !== "running" || !d.enabled) {
    soundUnplayableWarned = true;
    console.warn("ZZTMMO: a sound event arrived but audio is not playable:", d);
  }
}

function renderEvents(events: ProtocolEvent[] | undefined) {
  if (!events) {
    return;
  }
  for (const event of events) {
    handleProtocolEvent(event);
  }
}

// isMine filters room-wide event broadcasts down to this player's own modals.
function isMine(event: ProtocolEvent): boolean {
  return myStatId < 0 || (event.statId ?? 0) === myStatId;
}

// A scroll's statId is the OBJECT; playerStatId is who touched it. -1 means the
// scroll has no owner and everyone sees it.
function isMyScroll(event: ProtocolEvent): boolean {
  const owner = event.playerStatId ?? -1;
  return owner < 0 || myStatId < 0 || owner === myStatId;
}

function handleProtocolEvent(event: ProtocolEvent) {
  switch (event.type) {
    case "help":
      if (isMine(event)) {
        openWindow(event.title ?? event.filename ?? "Help", event.lines ?? [], true);
      }
      break;
    case "debugPrompt":
      if (isMine(event)) {
        // GameDebugPrompt: bare 11-wide field, any characters. Escape submits
        // the empty command, because vanilla still runs the tail of the routine.
        openEntry("", "", DEBUG_PROMPT_WIDTH, "any", (text) => sendDebugCommand(text ?? ""));
      }
      break;
    case "savePrompt":
      if (isMine(event)) {
        // SidebarPromptString("Save game:", ".SAV", ..., PROMPT_ALPHANUM).
        // Escape or an empty name cancels, exactly as vanilla's prompt does.
        openEntry("Save game:", ".SAV", 8, "alphanum", (name) => {
          if (name) {
            sendSaveFilename(name);
          }
        });
      }
      break;
    case "saveResult":
      // Addressed to one client rather than one stat, so it is not isMine-gated:
      // the server only sends it to the player who asked to save.
      if (event.error) {
        openWindow("Saving", ["", `  Not saved: ${event.error}`, ""], true);
      } else {
        openWindow("Saving", ["", `  Saved as ${event.filename ?? ""}.SAV`, ""], true);
      }
      break;
    case "scroll":
      // A scroll with no owner (an object opening one from its own code rather
      // than a touch) is shown to everybody on the board, as in vanilla.
      if (isMyScroll(event)) {
        enqueueScroll({
          title: event.title ?? "Interaction",
          lines: event.lines ?? [],
          statId: event.statId ?? -1,
          owned: (event.playerStatId ?? -1) >= 0,
        });
      }
      break;
    case "pause":
      // Pause is per-player: a PauseEvent for somebody else's stat must not
      // draw "Pausing..." on our screen.
      if (isMine(event)) {
        setPaused(event.paused ?? false);
      }
      break;
    case "sound":
      warnIfSoundUnplayable();
      zztSound.queue(event.priority ?? 0, soundNotesFromProtocol(event.notes));
      break;
    case "walkClick":
      // Bypasses queue() entirely: a currently-playing melody preempts it, the
      // way vanilla's SoundIsPlaying gated the original direct Sound(110) poke.
      warnIfSoundUnplayable();
      zztSound.click(event.freqHz ?? 0);
      break;
    case "transfer":
      appendLog(`transfer to board ${event.toBoard ?? "?"}`);
      break;
    case "death":
      if (isMine(event)) {
        tryShowFirstTimeHint("death");
      }
      appendLog("death");
      break;
    case "respawn":
      appendLog(`respawn at ${event.x ?? "?"},${event.y ?? "?"}`);
      break;
    case "quitPrompt":
      // GamePromptEndPlay's SidebarPromptYesNo("End this game? ")
      // (ELEMENTS.PAS:1308) - not the title screen's "Quit ZZT? ". The event
      // names the player who asked, so it opens on their screen only.
      if (isMine(event)) {
        openYesNo("End this game? ", (yes) => sendQuitReply(yes));
      }
      break;
    case "quit":
      // The room has already dropped us. Score did not place: straight back to
      // the title screen, as GameTitleLoop does when GamePlayLoop returns.
      leaveToTitle();
      break;
    case "highScoreEntry":
      // The score placed. Vanilla shows the list with "-- You! --" in the new
      // slot, then PopupPromptString asks for a name (game.go:1892-1908).
      // openWindow no-ops on an empty list, so ask for the name directly rather
      // than leaving the player on a board they have already left.
      openWindow(event.title ?? "New high score", event.lines ?? [], true);
      if (modal) {
        pendingHighScore = true;
      } else {
        openHighScoreName();
      }
      break;
    case "highScores":
      // The finished list, after the name was recorded. Closing it ends the game.
      window.clearTimeout(highScoreTimer);
      pendingHighScore = false;
      openWindow(event.title ?? "High scores", event.lines ?? [], true);
      if (modal) {
        returnToTitleOnClose = true;
      } else {
        leaveToTitle();
      }
      break;
    default:
      appendLog(event.type);
      break;
  }
}

/**
 * True while the camera has left the body and the board is still ticking.
 *
 * This is the predicate the whole honesty of ghosting rests on: a ghost is a
 * way of looking and never a way of reaching, which is why any player may turn
 * it on. Nothing is sent while it holds, so you cannot open a door, take a gem
 * or step past a locked one -- none of you is there to do it.
 */
function ghosting(): boolean {
  return view3d !== null && view3d.ghost && view3dOn();
}

/**
 * Hand the held direction to the ghost instead of to the server.
 *
 * The keys keep the meaning the view already gave them: at eye level up is
 * forward and left and right fly you sideways, exactly as they walk you when
 * you are in your body, so ghosting changes where you are and not what the
 * controls mean.
 */
function syncGhostDrift() {
  if (!view3d) {
    return;
  }
  const mask = heldMask();
  const dz = (mask & InputMaskUp ? 1 : 0) - (mask & InputMaskDown ? 1 : 0);
  const dx = (mask & InputMaskRight ? 1 : 0) - (mask & InputMaskLeft ? 1 : 0);
  view3d.setDrift(dx, dz);
}

function stopHeldInput() {
  if (pressed.size === 0) {
    return;
  }
  pressed.clear();
  sendInput(0);
}

// The page is the ZZT screen only - there is no on-page event log. Events with
// no vanilla presentation (transfer, death, respawn) go to the devtools console
// instead.
function appendLog(text: string) {
  console.debug("[zzt]", text);
}

// routeModalKey consumes a key on behalf of the open modal. A modal swallows
// EVERY key: even one it ignores must not reach gameplay or the title menu.
function routeModalKey(event: KeyboardEvent) {
  event.preventDefault();
  const previous = modal;
  const result = handleModalKey(previous!, event);
  finishModalInput(previous, result);
}

// routeMobileModalInput receives committed `input`/composition text from the
// hidden native control. It deliberately bypasses keydown - Android reports
// keyCode 229 while composing - then returns through the exact same close and
// redraw path as desktop keyboard input.
function routeMobileModalInput(input: ModalTextInput) {
  if (!modal) {
    return;
  }
  const previous = modal;
  const result = handleModalTextInput(previous, input);
  finishModalInput(previous, result);
}

function finishModalInput(previous: Modal | null, result: "close" | "redraw" | "ignore") {
  if (result === "close") {
    // A callback may have chained straight into another modal (e.g. the score
    // list opening the name popup). Only tear down if it did not.
    if (modal === previous) {
      closeModal();
    } else {
      paintOverlay();
      drawScreen();
    }
  } else if (result === "redraw") {
    paintOverlay();
    drawScreen();
  }
}

// handleTitleKey is GameTitleLoop's `case UpCase(InputKeyPressed)` menu.
function handleTitleKey(event: KeyboardEvent) {
  const action = titleCommand(event);
  if (action === "none") {
    return;
  }
  event.preventDefault();

  switch (action) {
    case "play":
      startPlay();
      break;
    case "login":
      if (authStatus.authenticated || authStatus.enabled) {
        openAccountMenu();
      }
      break;
    case "world":
      void showWorlds();
      break;
    case "color":
      openColorPicker();
      break;
    case "about":
      showHelp("ABOUT.HLP", "About ZZT...");
      break;
    case "highScores":
      void fetchLines("/api/highscores?world=" + encodeURIComponent(worldName), `High scores for ${worldName}`);
      break;
    case "dream":
      openDreamPrompt();
      break;
    case "editor":
      startEditor();
      break;
    case "feedback":
      showHelp("BETA.HLP", "ZZTMMO Beta");
      break;
    case "restore":
      void showSavedGames();
      break;
    case "quit":
      openYesNo("Quit ZZT? ", (yes) => {
        if (yes) {
          forgetWorldInPath();
          drawConnectionNotice("Thanks for playing ZZT!");
        }
      });
      break;
  }
}

function handleKeyDown(event: KeyboardEvent) {
  zztSound.resume();

  if (routeBindingCapture(event)) {
    return;
  }

  if (modal) {
    routeModalKey(event);
    return;
  }

  if (mode === "title") {
    handleTitleKey(event);
    return;
  }

  if (mode === "editor") {
    handleEditorKey(event);
    return;
  }

  // The workbench answers to its own keys and the play keys, which it turns
  // into ops; nothing it does is input to a room.
  if (mode === "watching" && workbench) {
    handleWorkbenchKey(event);
    return;
  }

  // A watcher answers to one key. Everything else returns here rather
  // than falling through, so no command byte, no movement mask and no letter
  // window can be reached from a screen whose whole claim is that it changes
  // nothing - the server would drop them, and a control that is silently
  // ignored is how a watcher learns the client is broken.
  if (mode === "watching") {
    if (event.code === "Escape" || event.code === "KeyQ") {
      event.preventDefault();
      leaveToTitle();
    } else if (watchLive && event.code === "KeyN") {
      event.preventDefault();
      nextWatchLive();
    } else if (replaying && event.code === "KeyP") {
      event.preventDefault();
      ws?.send(JSON.stringify({ type: MessageTypeReplayControl, op: "pause" }));
    } else if (replaying && event.code === "KeyR") {
      event.preventDefault();
      ws?.send(JSON.stringify({ type: MessageTypeReplayControl, op: "restart" }));
    } else if (replaying && event.code === "KeyS") {
      event.preventDefault();
      openReplayPostcard();
    }
    return;
  }

  // The board with depth, or the text screen. 3 is the shortcut and the
  // one the sidebar advertises; V still works for the hands that learned it
  // first. Both are free here, where C is chat and L is the players list, and
  // neither reaches the engine's key switch.
  if (event.code === "Digit3" || event.code === "Numpad3" || event.code === "KeyV") {
    event.preventDefault();
    view3d?.leaveGhost();
    void toggleView3D();
    return;
  }
  if (view3dOn() && (event.code === "KeyF" || event.code === "KeyG")) {
    event.preventDefault();
    stopHeldInput();
    if (event.code === "KeyF") {
      view3d?.standUp();
    } else {
      view3d?.toggleGhost();
    }
    // F crosses the eye-level boundary, which is what decides whether there is
    // a heading to report at all.
    drawView3DRows();
    drawScreen();
    return;
  }

  if (event.code === "KeyC") {
    event.preventDefault();
    stopHeldInput();
    openChatWindow();
    return;
  }

  // 'L' lists the people you could stop hearing. Handled here, like 'C',
  // so it never reaches the engine's key switch - and 'L' specifically because
  // it is the one letter this decision could take: W/A/D are inert by an
  // explicit decision the M16.10 vocabulary asserts (input.play-wasd-removed),
  // and every other letter on the sidebar is vanilla's.
  if (event.code === "KeyL") {
    event.preventDefault();
    stopHeldInput();
    openBlockWindow();
    return;
  }

  // At eye level W and S are the up and down arrows: held in `pressed` like an
  // arrow, folded into the mask by heldMask, and read in the body frame by
  // currentMask, so W walks the way you face and S walks backwards. Taken
  // before the command lookup so S never reaches the engine as the save key.
  if (view3dOn() && view3d !== null && view3d.firstPerson && eyeLevelWalkMask(event.code) !== 0
    && !event.ctrlKey && !event.metaKey && !event.altKey) {
    event.preventDefault();
    pressed.add(event.code);
    if (ghosting()) {
      syncGhostDrift();
      return;
    }
    sendInput(currentMask());
    return;
  }

  // WASD swings and tilts the camera in the 3D view, and does nothing at all
  // outside it. Taken before the command lookup, because S is ZZT's save key
  // and in the world it has to look down instead; on the text screen this
  // branch never runs and S saves exactly as it always has.
  if (view3dOn() && view3d !== null && isCameraKey(event.code) && !event.ctrlKey && !event.metaKey && !event.altKey) {
    const step = lookStepFor(event.code);
    if (step) {
      event.preventDefault();
      view3d.look(step.dyaw, step.dpitch);
      if (step.dyaw !== 0) {
        // A turn moves the heading the row reports. Written on the key edge and
        // not per frame: these go through writeText into `cells`, and a write on
        // every repaint would tell feedView3D the board had changed and rebuild
        // the scene's geometry forever.
        drawView3DRows();
        drawScreen();
      }
      return;
    }
  }

  const bindings = effectiveKeyBindings(readEffectiveComfort());
  if (event.repeat && !isMovementKey(event.code, bindings)) {
    return;
  }

  // Command keys travel as a raw key byte, not a movement mask.
  const command = commandKey(event, bindings);
  if (command !== 0) {
    event.preventDefault();
    stopHeldInput();
    sendKey(command);
    return;
  }

  const handled = updatePressed(event, true);
  if (handled) {
    event.preventDefault();
    if (ghosting()) {
      syncGhostDrift();
      return;
    }
    sendInput(currentMask(), rawKey(event.code, bindings));
  }
}

function handleKeyUp(event: KeyboardEvent) {
  if (modal || mode === "title" || mode === "editor" || mode === "watching") {
    return;
  }
  // An eye-level W or S is released here whatever the view is now: zooming out
  // while holding one must not leave it stuck in `pressed`, walking you again
  // the next time you come back to eye level.
  const handled = eyeLevelWalkMask(event.code) !== 0 ? pressed.delete(event.code) : updatePressed(event, false);
  if (handled) {
    event.preventDefault();
    if (ghosting()) {
      syncGhostDrift();
      return;
    }
    sendInput(currentMask());
  }
}

function handlePointerDown(event: MouseEvent) {
  canvas.focus();
  zztSound.resume();

  if (mode === "editor" && !modal) {
    const cell = eventCell(event);
    if (!cell || cell.x >= BOARD_COLS) return;
    event.preventDefault();
    if (editor.readOnly) {
      showEditorReadOnly();
      return;
    }
    editor.cursor = { x: cell.x + 1, y: cell.y + 1 };
    editor.pointerDrawing = true;
    sendEditorEdit("place");
    return;
  }
  if (mode !== "playing" || modal) {
    return;
  }
  const cell = eventCell(event);
  if (!cell) {
    return;
  }
  if (cell.y === 15 && cell.x >= 62 && cell.x <= 73) {
    event.preventDefault();
    stopHeldInput();
    sendKey(COMMAND_SOUND);
  }
}

function handlePointerMove(event: MouseEvent) {
  if (!editor.pointerDrawing || mode !== "editor" || modal || editor.readOnly || event.buttons === 0) {
    editor.pointerDrawing = false;
    return;
  }
  const cell = eventCell(event);
  if (!cell || cell.x >= BOARD_COLS) return;
  const next = { x: cell.x + 1, y: cell.y + 1 };
  if (next.x === editor.cursor.x && next.y === editor.cursor.y) return;
  editor.cursor = next;
  sendEditorEdit("place");
}

// renderEditorSidebar is the single sidebar-draw seam: every editor redraw path
// runs through it so an open F1/F2/F3 category picker survives async collaborator
// diffs/inspects that would otherwise repaint the plain command block over it.
function renderEditorSidebar() {
  const actionMenu: SidebarActionMenu | null = editor.sidebarMenu ? {
    title: editor.sidebarMenu.title,
    items: editor.sidebarMenu.items.map((item) => ({
      label: item.label,
      value: item.value,
      shortcut: item.shortcut,
    })),
    selected: editor.sidebarMenu.selected,
    hint: editor.sidebarMenu.hint,
  } : null;
  const statPrompt: SidebarStatPrompt | null = editor.statPrompt ? {
    categoryName: editor.statPrompt.categoryName,
    elementName: editor.statPrompt.elementName,
    items: editor.statPrompt.items
      .filter((item) => item.kind !== "program")
      .map((item, visibleIndex) => {
        const promptIndex = visiblePromptIndex(editor.statPrompt!, visibleIndex);
        const active = promptIndex === editor.statPrompt!.active;
        switch (item.kind) {
          case "slider":
            return { kind: "slider", label: item.label, value: item.value, active, startChar: item.startChar, endChar: item.endChar };
          case "character":
            return { kind: "character", label: item.label, value: item.value, active };
          case "choice":
            return { kind: "choice", label: item.label, choices: item.choices, selected: item.selected, active };
          case "board":
            return { kind: "board", label: "Room", value: editorBoardName(item.value), active };
        }
      }),
  } : null;
  // The legend is rebuilt on every sidebar draw so it tracks members joining,
  // leaving, and switching boards while it is open.
  const presenceList: SidebarPresenceList | null = editor.presencePanel
    ? editorPresenceLegend({
        presence: editor.presence,
        selfId: editor.memberId,
        boardId: editor.properties.boardId,
      })
    : null;
  drawEditorSidebar(writeText, editor.inspect, editor.brush, editor.drawing, editor.textMode, editor.categoryMenu, actionMenu, statPrompt, presenceList);
}

// redrawEditor repaints the editor sidebar and board from local state, the
// common tail of every editor key that changes brush/mode/cursor.
function redrawEditor() {
  renderEditorSidebar();
  paintOverlay();
  drawScreen();
}

// handleEditorTextKey is F4 text-entry mode (EDITOR.PAS:459-475): a printable
// key paints a text tile at the cursor and advances right; Backspace erases the
// tile to the left and moves onto it; Enter or Escape leaves the mode. Returns
// true when it consumed the key. Anything else (arrows, F-keys) returns false so
// the normal handler still runs while text entry stays on.
function handleEditorTextKey(event: KeyboardEvent): boolean {
  if (editor.readOnly) {
    if (event.code === "Enter" || event.code === "Escape") {
      event.preventDefault();
      editor.textMode = false;
      redrawEditor();
      return true;
    }
    if (event.code === "Backspace" || event.code === "Delete" || event.key.length === 1) {
      event.preventDefault();
      showEditorReadOnly();
      return true;
    }
  }
  if (event.code === "Enter" || event.code === "Escape") {
    event.preventDefault();
    editor.textMode = false;
    redrawEditor();
    return true;
  }
  if (event.code === "Backspace" || event.code === "Delete") {
    event.preventDefault();
    if (editor.cursor.x > 1) {
      const erased = optimisticEditorEraseCell(editor.cursor);
      editor.cursor = { x: editor.cursor.x - 1, y: editor.cursor.y };
      editor.inspect = { ...editor.inspect, x: editor.cursor.x, y: editor.cursor.y };
      sendEditorEdit("erase");
      if (erased) setBoardCell(erased);
      redrawEditor();
    }
    return true;
  }
  if (event.key.length === 1) {
    const code = event.key.charCodeAt(0);
    if (code >= 0x20 && code < 0x80) {
      event.preventDefault();
      const typed = optimisticEditorTextCell(editor.cursor, code, editor.brush.color);
      sendEditorEdit("text", code);
      if (typed) setBoardCell(typed);
      if (editor.cursor.x < BOARD_COLS) {
        editor.cursor = { x: editor.cursor.x + 1, y: editor.cursor.y };
        editor.inspect = { ...editor.inspect, x: editor.cursor.x, y: editor.cursor.y };
      }
      redrawEditor();
      return true;
    }
  }
  return false;
}

function handleEditorKey(event: KeyboardEvent) {
  if (editor.statPrompt) {
    handleEditorStatPromptKey(event);
    return;
  }
  if (editor.sidebarMenu) {
    handleEditorSidebarMenuKey(event);
    return;
  }
  if (editor.categoryMenu) {
    handleEditorCategoryKey(event);
    return;
  }
  if (editor.textMode && handleEditorTextKey(event)) return;
  // Escape closes the collaborator legend before it means "leave the editor" -
  // the panel covers the command block, so dismissing it is what Escape reads as
  // while it is up.
  if (editor.presencePanel && event.code === "Escape") {
    event.preventDefault();
    editor.presencePanel = false;
    redrawEditor();
    return;
  }
  if (editor.readOnly && editorKeyMutates(event.code)) {
    event.preventDefault();
    showEditorReadOnly();
    return;
  }
  let nextX = editor.cursor.x;
  let nextY = editor.cursor.y;
  switch (event.code) {
    case "Escape":
    case "KeyQ":
      event.preventDefault();
      leaveEditor();
      return;
    case "F4":
      event.preventDefault();
      editor.textMode = !editor.textMode;
      redrawEditor();
      return;
    case "KeyZ":
      event.preventDefault();
      requestEditorLease({ kind: "board", boardId: editor.properties.boardId }, () => {
        openYesNo("Clear board? ", (yes) => {
          if (yes) sendEditorBoard({ op: "clear" });
        });
      });
      return;
    case "KeyN":
      event.preventDefault();
      requestEditorLease({ kind: "board", boardId: editor.properties.boardId }, () => {
        openYesNo("Make new world? ", (yes) => {
          if (yes) sendEditorBoard({ op: "new" });
        });
      });
      return;
    case "KeyH":
      event.preventDefault();
      showHelp("EDITOR.HLP", "World editor help");
      return;
    case "KeyW":
      event.preventDefault();
      editor.presencePanel = !editor.presencePanel;
      redrawEditor();
      return;
    case "ArrowUp":
    case "Numpad8":
      nextY -= 1;
      break;
    case "ArrowDown":
    case "Numpad2":
      nextY += 1;
      break;
    case "ArrowLeft":
    case "Numpad4":
      nextX -= 1;
      break;
    case "ArrowRight":
    case "Numpad6":
      nextX += 1;
      break;
    case "Space":
      event.preventDefault();
      sendEditorEdit("place");
      return;
    case "Delete":
    case "Backspace":
      event.preventDefault();
      sendEditorEdit("erase");
      return;
    case "KeyX":
      event.preventDefault();
      sendEditorEdit("fill");
      return;
    case "F1":
      event.preventDefault();
      openEditorCategoryMenu("f1");
      return;
    case "F2":
      event.preventDefault();
      openEditorCategoryMenu("f2");
      return;
    case "F3":
      event.preventDefault();
      openEditorCategoryMenu("f3");
      return;
    case "KeyI":
      event.preventDefault();
      requestEditorLease({ kind: "board", boardId: editor.properties.boardId }, openEditorBoardInfo);
      return;
    case "KeyB":
      event.preventDefault();
      openEditorBoardList();
      return;
    case "KeyT":
      event.preventDefault();
      openEditorTransfer();
      return;
    case "KeyS":
      event.preventDefault();
      openEditorWorldMenu();
      return;
    case "Enter":
      event.preventDefault();
      if (editor.inspect.hasStat) {
        requestEditorLease({ kind: "stat", boardId: editor.properties.boardId, statId: editor.inspect.statId }, () => openEditorStatSettings(editor.inspect));
        return;
      }
      editor.brush = {
        element: editor.inspect.elementId,
        character: editor.inspect.character,
        color: editor.inspect.color,
        copied: true,
      };
      renderEditorSidebar();
      paintOverlay();
      drawScreen();
      return;
    case "KeyP": {
      event.preventDefault();
      const patterns = [21, 22, 23, 0, 31];
      const index = editor.brush.copied ? patterns.length - 1 : patterns.indexOf(editor.brush.element);
      const next = patterns[(index + 1) % patterns.length];
      const chars = [0xdb, 0xb2, 0xb1, 0x20, 0xce];
      editor.brush = { element: next, character: chars[patterns.indexOf(next)], color: editor.brush.color, copied: false };
      renderEditorSidebar();
      paintOverlay();
      drawScreen();
      return;
    }
    case "KeyC":
      event.preventDefault();
      editor.brush = {
        ...editor.brush,
        color: (editor.brush.color & 0x0f) === 15 ? 9 : (editor.brush.color & 0x0f) + 1,
      };
      renderEditorSidebar();
      paintOverlay();
      drawScreen();
      return;
    case "Tab":
      event.preventDefault();
      editor.drawing = !editor.drawing;
      renderEditorSidebar();
      paintOverlay();
      drawScreen();
      return;
    default:
      return;
  }
  event.preventDefault();
  // Shift+arrow paints the pattern along the path: EditorLoop places at the
  // current cursor before moving (EDITOR.PAS:397-411), so a Shift-drag lays a
  // line of the selected pattern. Placing happens at the old cursor position.
  if (event.shiftKey) {
    if (editor.readOnly) {
      showEditorReadOnly();
      return;
    }
    sendEditorEdit("place");
  }
  editor.cursor = {
    x: Math.max(1, Math.min(BOARD_COLS, nextX)),
    y: Math.max(1, Math.min(ROWS, nextY)),
  };
  // Keep the local cursor responsive; the authoritative tile readout follows
  // in the editor.inspect reply.
  editor.inspect = { ...editor.inspect, x: editor.cursor.x, y: editor.cursor.y };
  renderEditorSidebar();
  paintOverlay();
  drawScreen();
  sendEditorInspect();
  if (editor.drawing) {
    if (editor.readOnly) {
      showEditorReadOnly();
      return;
    }
    sendEditorEdit("place");
  }
}

function openEditorSidebarMenu(menu: Omit<EditorSidebarMenu, "selected"> & { selected?: number }) {
  editor.categoryMenu = null;
  editor.presencePanel = false;
  editor.sidebarMenu = { ...menu, selected: menu.selected ?? 0 };
  redrawEditor();
}

function closeEditorSidebarMenu(releaseLease = true) {
  const releaseLeaseOnClose = releaseLease && !!editor.sidebarMenu?.releaseLeaseOnClose;
  editor.sidebarMenu = null;
  redrawEditor();
  if (releaseLeaseOnClose) {
    releaseActiveEditorLease();
  }
}

function pickEditorSidebarItem(menu: EditorSidebarMenu, item: EditorSidebarMenuItem) {
  item.onPick();
  if (editor.sidebarMenu === menu) {
    closeEditorSidebarMenu();
  }
}

function handleEditorSidebarMenuKey(event: KeyboardEvent) {
  event.preventDefault();
  const menu = editor.sidebarMenu;
  if (!menu) return;
  switch (event.code) {
    case "Escape":
      closeEditorSidebarMenu();
      return;
    case "ArrowUp":
    case "Numpad8":
      menu.selected = Math.max(0, menu.selected - 1);
      redrawEditor();
      return;
    case "ArrowDown":
    case "Numpad2":
      menu.selected = Math.min(menu.items.length - 1, menu.selected + 1);
      redrawEditor();
      return;
    case "Home":
      menu.selected = 0;
      redrawEditor();
      return;
    case "End":
      menu.selected = menu.items.length - 1;
      redrawEditor();
      return;
    case "Enter":
    case "Space":
      pickEditorSidebarItem(menu, menu.items[menu.selected]);
      return;
  }
  const pressed = event.key.length === 1 ? event.key.toUpperCase() : "";
  if (!pressed) return;
  const shortcutIndex = menu.items.findIndex((item) => (item.shortcut ?? item.label.slice(0, 1)).toUpperCase() === pressed);
  if (shortcutIndex >= 0) {
    menu.selected = shortcutIndex;
    pickEditorSidebarItem(menu, menu.items[shortcutIndex]);
  }
}

// openEditorCategoryMenu opens the F1/F2/F3 element picker on the sidebar
// (EDITOR.PAS:808-816). Unlike a modal, it leaves the board visible and arms
// handleEditorCategoryKey to read the next keystroke as an element shortcut.
function openEditorCategoryMenu(key: string) {
  const menu = editor.menus.find((candidate) => candidate.key.toLowerCase() === key.toLowerCase());
  if (!menu || menu.items.length === 0) return;
  editor.categoryMenu = menu;
  // Both overlay sidebar rows 3-20; the picker is the one waiting on a key.
  editor.presencePanel = false;
  redrawEditor();
}

// handleEditorCategoryKey is the single-key wait after F1/F2/F3
// (EDITOR.PAS:843-887): a matching element shortcut places that element; Escape
// or any non-matching key just closes the picker (vanilla reads one key and the
// no-match loop simply falls through to EditorDrawSidebar).
function handleEditorCategoryKey(event: KeyboardEvent) {
  event.preventDefault();
  const menu = editor.categoryMenu;
  editor.categoryMenu = null;
  if (!menu || event.code === "Escape") {
    redrawEditor();
    return;
  }
  const pressed = event.key.length === 1 ? event.key.toUpperCase() : "";
  const item = pressed ? menu.items.find((candidate) => candidate.shortcut.toUpperCase() === pressed) : undefined;
  if (!item) {
    redrawEditor();
    return;
  }
  selectEditorMenuItem(item);
}

// selectEditorMenuItem places the chosen category element at the cursor. The
// server op "element" ports EditorLoop's AddStat/seed path (editorPlaceElement);
// for a stat-backed element the diff reply then triggers its stat editor, so the
// coordinate and stat parameters are authored the way vanilla's EditorEditStat
// does after AddStat.
function selectEditorMenuItem(item: EditorElementItem) {
  editor.brush = {
    element: item.elementId,
    character: item.character,
    color: item.color,
    copied: false,
  };
  redrawEditor();
  if (editor.readOnly) {
    showEditorReadOnly();
    return;
  }
  editor.statEditAfterPlace = true;
  sendEditorEdit("element");
}

// Board Information is EditorEditBoardInfo on top of the text-window
// layer. Every selection turns into one authoritative editorProperty operation;
// the session, not this browser, validates ranges and persists BoardClose.
function openEditorBoardInfo() {
  const p = editor.properties;
  const choices = [
    { action: "boardTitle", label: `Title: ${p.boardName || "Untitled"}` },
    { action: "maxShots", label: `Can fire: ${p.maxShots} shots.` },
    { action: "dark", label: `Board is dark: ${editorBool(p.isDark)}` },
    { action: "exit0", label: `Board \u0018: ${editorBoardName(p.neighborBoards[0] ?? 0)}` },
    { action: "exit1", label: `Board \u0019: ${editorBoardName(p.neighborBoards[1] ?? 0)}` },
    { action: "exit2", label: `Board \u001b: ${editorBoardName(p.neighborBoards[2] ?? 0)}` },
    { action: "exit3", label: `Board \u001a: ${editorBoardName(p.neighborBoards[3] ?? 0)}` },
    { action: "reenter", label: `Re-enter when zapped: ${editorBool(p.reenterWhenZapped)}` },
    { action: "timeLimit", label: `Time limit, 0=None: ${p.timeLimitSec} sec.` },
    { action: "worldName", label: `World name: ${p.worldName || "Untitled"}` },
  ];
  const actions = new Map(choices.map((choice) => [choice.label, choice.action]));
  openSelectList("Board Information", [...choices.map((choice) => choice.label), "Quit!"], (choice) => {
    const action = actions.get(choice);
    switch (action) {
      case "boardTitle":
        openEntry("New title for board:", "", 20, "any", (text) => {
          if (text !== null) sendEditorProperty("boardTitle", { text });
        }, p.boardName);
        break;
      case "worldName":
        openEntry("World name:", "", 20, "any", (text) => {
          if (text !== null) sendEditorProperty("worldName", { text });
        }, p.worldName);
        break;
      case "maxShots":
        openEditorNumber("Maximum shots?", p.maxShots, 255, "maxShots");
        break;
      case "dark":
        sendEditorProperty("dark", { bool: !p.isDark });
        break;
      case "reenter":
        sendEditorProperty("reenter", { bool: !p.reenterWhenZapped });
        break;
      case "timeLimit":
        openEditorNumber("Time limit?", p.timeLimitSec, 32767, "timeLimit");
        break;
      case "exit0":
      case "exit1":
      case "exit2":
      case "exit3":
        openEditorExitPicker(Number(action.slice(-1)));
        break;
    }
  });
}

function openEditorNumber(label: string, current: number, maximum: number, field: "maxShots" | "timeLimit") {
  openEntry(label, field === "timeLimit" ? " Sec" : "", String(maximum).length, "any", (text) => {
    if (text === null || !/^\d+$/.test(text)) return;
    const value = Number(text);
    if (value <= maximum) sendEditorProperty(field, { value });
  }, String(current));
}

function openEditorExitPicker(exit: number) {
  const entries = editorBoardEntries(true);
  openSelectList(`Select Board ${"\u0018\u0019\u001b\u001a"[exit] ?? ""}`, entries, (entry) => {
    const target = Number(entry.slice(0, entry.indexOf(":")));
    if (Number.isInteger(target)) sendEditorProperty("exit", { exit, value: target });
  });
}

function statDirection(stepX: number, stepY: number): number {
  if (stepY === -1) return 0;
  if (stepY === 1) return 1;
  if (stepX === -1) return 2;
  return 3;
}

function splitSliderPrompt(prompt: string): { label: string; startChar?: string; endChar?: string } {
  if (prompt.length >= 3 && prompt[prompt.length - 3] === ";") {
    return {
      label: prompt.slice(0, -3),
      startChar: prompt[prompt.length - 2],
      endChar: prompt[prompt.length - 1],
    };
  }
  return { label: prompt };
}

function visiblePromptIndex(prompt: EditorStatPrompt, visibleIndex: number): number {
  let seen = -1;
  for (let i = 0; i < prompt.items.length; i += 1) {
    if (prompt.items[i].kind === "program") continue;
    seen += 1;
    if (seen === visibleIndex) return i;
  }
  return -1;
}

function closeEditorStatPrompt(releaseLease = true) {
  editor.statPrompt = null;
  redrawEditor();
  if (releaseLease) releaseActiveEditorLease();
}

function sendEditorStatPromptValue(item: EditorStatPromptItem) {
  switch (item.kind) {
    case "slider":
    case "character":
      sendEditorStat(item.field, item.value);
      return;
    case "choice":
      sendEditorStat(item.field, item.values[item.selected] ?? 0);
      return;
  }
}

function startActiveEditorStatPrompt() {
  const prompt = editor.statPrompt;
  if (!prompt) return;
  while (prompt.active < prompt.items.length) {
    const item = prompt.items[prompt.active];
    if (item.kind === "program") {
      closeEditorStatPrompt(false);
      sendEditorProgram(item.statId);
      return;
    }
    if (item.kind === "board") {
      closeEditorStatPrompt(false);
      openEditorStatBoardPicker(item.label);
      return;
    }
    redrawEditor();
    return;
  }
  closeEditorStatPrompt();
}

function advanceEditorStatPrompt() {
  const prompt = editor.statPrompt;
  if (!prompt) return;
  const item = prompt.items[prompt.active];
  if (item) sendEditorStatPromptValue(item);
  prompt.active += 1;
  startActiveEditorStatPrompt();
}

function updateEditorStatPromptValue(item: EditorStatPromptItem, next: number) {
  switch (item.kind) {
    case "slider": {
      const value = Math.max(0, Math.min(8, next));
      if (value !== item.value) {
        item.value = value;
        sendEditorStat(item.field, value);
        redrawEditor();
      }
      return;
    }
    case "character": {
      const value = (next + 0x100) % 0x100;
      if (value !== item.value) {
        item.value = value;
        sendEditorStat("p1", value);
        redrawEditor();
      }
      return;
    }
    case "choice": {
      const selected = Math.max(0, Math.min(item.choices.length - 1, next));
      if (selected !== item.selected) {
        item.selected = selected;
        sendEditorStat(item.field, item.values[selected] ?? 0);
        redrawEditor();
      }
      return;
    }
  }
}

function handleEditorStatPromptKey(event: KeyboardEvent) {
  event.preventDefault();
  const prompt = editor.statPrompt;
  if (!prompt) return;
  const item = prompt.items[prompt.active];
  if (!item) {
    closeEditorStatPrompt();
    return;
  }
  switch (event.code) {
    case "Escape":
      closeEditorStatPrompt();
      return;
    case "Enter":
      advanceEditorStatPrompt();
      return;
    case "Tab":
      if (item.kind === "character") updateEditorStatPromptValue(item, item.value + 9);
      return;
    case "ArrowLeft":
    case "Numpad4":
      if (item.kind === "slider") updateEditorStatPromptValue(item, item.value - 1);
      if (item.kind === "character") updateEditorStatPromptValue(item, item.value - 1);
      if (item.kind === "choice") updateEditorStatPromptValue(item, item.selected - 1);
      return;
    case "ArrowRight":
    case "Numpad6":
      if (item.kind === "slider") updateEditorStatPromptValue(item, item.value + 1);
      if (item.kind === "character") updateEditorStatPromptValue(item, item.value + 1);
      if (item.kind === "choice") updateEditorStatPromptValue(item, item.selected + 1);
      return;
  }
  if (item.kind === "slider" && event.key >= "1" && event.key <= "9") {
    updateEditorStatPromptValue(item, event.key.charCodeAt(0) - "1".charCodeAt(0));
  }
}

// EditorEditStatSettings is not a selectable "settings" menu. Vanilla clears
// the sidebar, writes the element category/name, draws every parameter prompt,
// then edits them sequentially in place.
function openEditorStatSettings(inspect: EditorInspect) {
  if (!inspect.hasStat || inspect.statId === undefined) return;
  const items: EditorStatPromptItem[] = [];
  const p1 = inspect.p1 ?? 0;
  const p2 = inspect.p2 ?? 0;
  if (inspect.param1Name) {
    const slider = splitSliderPrompt(inspect.param1Name);
    if (inspect.paramTextName) {
      items.push({ kind: "character", field: "p1", label: slider.label, value: p1 });
    } else {
      items.push({ kind: "slider", field: "p1", label: slider.label, value: p1, startChar: slider.startChar, endChar: slider.endChar });
    }
  }
  if (inspect.paramTextName) {
    items.push({ kind: "program", statId: inspect.statId });
  }
  if (inspect.param2Name) {
    const slider = splitSliderPrompt(inspect.param2Name);
    items.push({ kind: "slider", field: "p2", label: slider.label, value: p2 & 0x7f, startChar: slider.startChar, endChar: slider.endChar });
  }
  if (inspect.paramBulletTypeName) {
    items.push({
      kind: "choice",
      field: "bulletType",
      label: inspect.paramBulletTypeName,
      choices: ["Bullets", "Stars"],
      selected: (p2 & 0x80) === 0 ? 0 : 1,
      values: [0, 1],
    });
  }
  if (inspect.paramDirName) {
    items.push({
      kind: "choice",
      field: "direction",
      label: inspect.paramDirName,
      choices: ["\x18", "\x19", "\x1b", "\x1a"],
      selected: statDirection(inspect.stepX ?? 0, inspect.stepY ?? 0),
      values: [0, 1, 2, 3],
    });
  }
  if (inspect.paramBoardName) {
    items.push({ kind: "board", label: inspect.paramBoardName, value: inspect.p3 ?? 0 });
  }
  editor.categoryMenu = null;
  editor.sidebarMenu = null;
  editor.statPrompt = {
    categoryName: editorStatCategoryName(inspect),
    elementName: inspect.element,
    items,
    active: 0,
  };
  startActiveEditorStatPrompt();
}

function openEditorStatBoardPicker(title: string) {
  const entries = editorBoardEntries(true);
  openSelectList(title, entries, (entry) => {
    const value = Number(entry.slice(0, entry.indexOf(":")));
    if (Number.isInteger(value)) sendEditorStat("p3", value);
  });
}

function sendEditorStat(field: string, value: number) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || !editor.inspect.hasStat || editor.inspect.statId === undefined) return;
  ws.send(JSON.stringify({ type: MessageTypeEditorStat, statId: editor.inspect.statId, field, value }));
}

// sendEditorProgram asks the server for a stat's program; the reply opens the
// editor. Save travels back through sendEditorProgramSave.
function sendEditorProgram(statId: number) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN) return;
  requestEditorLease({ kind: "stat", boardId: editor.properties.boardId, statId }, () => {
    editor.retainLeaseOnClose = true;
    ws?.send(JSON.stringify({ type: MessageTypeEditorProgram, statId }));
  });
}

function sendEditorProgramSave(statId: number, lines: string[]) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN) return;
  ws.send(JSON.stringify({ type: MessageTypeEditorProgramSave, statId, lines }));
}

function sendEditorProperty(field: string, values: { text?: string; value?: number; bool?: boolean; exit?: number }) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN) return;
  ws.send(JSON.stringify({ type: MessageTypeEditorProperty, field, ...values }));
}

function sendEditorBoard(values: { op: string; name?: string; boardId?: number; data?: string }) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN) return;
  if (editor.readOnly && ["add", "import", "clear", "new"].includes(values.op)) {
    showEditorReadOnly();
    return;
  }
  ws.send(JSON.stringify({ type: MessageTypeEditorBoard, ...values }));
}

// openEditorBoardList is EditorSelectBoard on the 'B' key: switch among the
// world's boards or append a new one. The reply to either is a full editor
// snapshot, so applyEditorSnapshot repaints the new board.
function openEditorBoardList() {
  // titleScreenIsNone is FALSE here (editor.go:668-669), so board 0 is listed
  // under its own name and switches like any other: it is an author's way back
  // to a world's first board.
  const entries = editorBoardEntries(false);
  entries.push("Add new board");
  openSelectList("Switch boards", entries, (entry) => {
    if (entry === "Add new board") {
      openPopupEntry("Room's Title:", (text) => {
        if (text) sendEditorBoard({ op: "add", name: text });
      });
      return;
    }
    const boardId = Number.parseInt(entry, 10);
    if (Number.isInteger(boardId)) sendEditorBoard({ op: "switch", boardId });
  });
}

// openEditorTransfer is EditorTransferBoard: import a .BRD file into the current
// board, or export the current board as a .BRD download.
function openEditorTransfer() {
  openEditorSidebarMenu({
    title: "Transfer board:",
    items: [
      {
        label: "Import board",
        shortcut: "I",
        onPick: () => {
          closeEditorSidebarMenu(false);
          requestEditorLease({ kind: "board", boardId: editor.properties.boardId }, () => {
            editor.retainLeaseOnClose = true;
            importEditorBoardFile();
          });
        },
      },
      {
        label: "Export board",
        shortcut: "E",
        onPick: () => sendEditorBoard({ op: "export" }),
      },
    ],
    hint: "Enter/Esc",
  });
}

// importEditorBoardFile reads a local .BRD file and hands its bytes to the
// server as base64. The server validates and rejects a malformed board.
function importEditorBoardFile() {
  const input = document.createElement("input");
  input.type = "file";
  input.accept = ".brd,.BRD";
  let handled = false;
  input.addEventListener("change", () => {
    handled = true;
    const file = input.files?.[0];
    if (!file) {
      releaseActiveEditorLease();
      return;
    }
    file.arrayBuffer().then((buffer) => {
      const bytes = new Uint8Array(buffer);
      let binary = "";
      for (let i = 0; i < bytes.length; i += 1) binary += String.fromCharCode(bytes[i]);
      sendEditorBoard({ op: "import", data: btoa(binary) });
      releaseActiveEditorLease();
    });
  });
  window.addEventListener("focus", () => {
    window.setTimeout(() => {
      if (!handled) releaseActiveEditorLease();
    }, 1000);
  }, { once: true });
  input.click();
}

function sendEditorWorld(values: { op: string; name?: string; data?: string; accountId?: string }) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN) return;
  if (editor.readOnly && values.op !== "download") {
    showEditorReadOnly();
    return;
  }
  ws.send(JSON.stringify({ type: MessageTypeEditorWorld, ...values }));
}

function sendEditorTestPlay() {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN) return;
  ws.send(JSON.stringify({ type: MessageTypeEditorTestPlay }));
}

// openEditorWorldMenu is the 'S' key: save/publish the world so others can play
// it, download it as a portable .ZZT, or upload a .ZZT to edit.
function openEditorWorldMenu() {
  const entries = ["Test play together", "Save and publish", "Download .ZZT", "Upload .ZZT"];
  if (!editor.readOnly) entries.push("Invite collaborator");
  openSelectList("World:", entries, (entry) => {
    if (entry === "Test play together") {
      sendEditorTestPlay();
    } else if (entry === "Save and publish") {
      openEntry("Save world as:", "", 8, "any", (text) => {
        if (text) sendEditorWorld({ op: "save", name: text });
      }, editor.properties.worldName);
    } else if (entry === "Download .ZZT") {
      sendEditorWorld({ op: "download" });
    } else if (entry === "Upload .ZZT") {
      uploadEditorWorldFile();
    } else if (entry === "Invite collaborator") {
      openEntry("Account id:", "", 30, "any", (text) => {
        if (text) sendEditorWorld({ op: "invite", accountId: text });
      });
    }
  });
}

// uploadEditorWorldFile reads a local .ZZT file and hands its bytes to the server
// as base64. The server validates it (headless load + 200 steps) and rejects a
// world that fails, leaving the session untouched.
function uploadEditorWorldFile() {
  const input = document.createElement("input");
  input.type = "file";
  input.accept = ".zzt,.ZZT";
  input.addEventListener("change", () => {
    const file = input.files?.[0];
    if (!file) return;
    file.arrayBuffer().then((buffer) => {
      const bytes = new Uint8Array(buffer);
      let binary = "";
      for (let i = 0; i < bytes.length; i += 1) binary += String.fromCharCode(bytes[i]);
      sendEditorWorld({ op: "upload", data: btoa(binary) });
    });
  });
  input.click();
}

// applyEditorWorldData turns a download reply into a browser download of vanilla
// .ZZT bytes, which reload in DOS ZZT/zeta and through this engine alike.
function applyEditorWorldData(message: EditorWorldDataMessage) {
  const binary = atob(message.data);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i += 1) bytes[i] = binary.charCodeAt(i);
  const blob = new Blob([bytes], { type: "application/octet-stream" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `${message.name}.ZZT`;
  link.click();
  URL.revokeObjectURL(url);
}

// applyEditorSaveResult reports whether a publish (or upload) succeeded. A refused
// upload arrives here too, carrying the validation gate's message.
function applyEditorSaveResult(message: EditorSaveResultMessage) {
  if (message.error) {
    // A failed save-on-exit keeps the editor open so the work is not lost.
    editor.exitAfterSave = false;
    openSelectList("Cannot save", ["Ok"], () => {}, [message.error]);
    return;
  }
  editor.modified = false;
  if (editor.exitAfterSave) {
    editor.exitAfterSave = false;
    closeEditor();
    return;
  }
  openSelectList("Saved", ["Ok"], () => {}, [
    `World published as ${message.world}.`,
    "It now appears in the world picker.",
  ]);
}

function applyEditorTestPlay(message: EditorTestPlayMessage) {
  if (message.error || !message.world) {
    openSelectList("Cannot test", ["Ok"], () => {}, [message.error || "Could not start test play."]);
    return;
  }
  connected = false;
  leavingToTitle = true;
  editor.restore = null;
  window.clearTimeout(retryTimer);
  // Test play exits the session on purpose; its membership token goes with it,
  // so returning to the editor afterwards enters fresh.
  clearEditorToken(safeStorage("sessionStorage"), worldName);
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({ type: MessageTypeEditorExit }));
    ws.close();
  }
  ws = null;
  worldName = message.world;
  startPlay();
}

// applyEditorBoardData turns an export reply into a browser download of vanilla
// .BRD bytes, which reload in DOS ZZT/zeta and re-import here alike.
function applyEditorBoardData(message: EditorBoardDataMessage) {
  const binary = atob(message.data);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i += 1) bytes[i] = binary.charCodeAt(i);
  const blob = new Blob([bytes], { type: "application/octet-stream" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `${message.name}.BRD`;
  link.click();
  URL.revokeObjectURL(url);
}

function eventCell(event: MouseEvent): { x: number; y: number } | null {
  const rect = canvas.getBoundingClientRect();
  if (rect.width <= 0 || rect.height <= 0) {
    return null;
  }
  const x = Math.floor(((event.clientX - rect.left) / rect.width) * COLS);
  const y = Math.floor(((event.clientY - rect.top) / rect.height) * ROWS);
  if (x < 0 || x >= COLS || y < 0 || y >= ROWS) {
    return null;
  }
  return { x, y };
}

function sendKey(key: number) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || playerId === 0) {
    return;
  }
  const input: InputMessage = {
    type: MessageTypeInput,
    playerId,
    seq: ++seq,
    key,
  };
  ws.send(JSON.stringify(input));
}

function sendDebugCommand(text: string) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || playerId === 0) {
    return;
  }
  ws.send(JSON.stringify({ type: MessageTypeDebugCommand, playerId, text }));
}

function sendQuitReply(quit: boolean) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || playerId === 0) {
    return;
  }
  ws.send(JSON.stringify({ type: MessageTypeQuitReply, playerId, quit }));
}

// sendSaveFilename answers a savePrompt. The server sanitizes the name before it
// reaches a path, and answers with a saveResult event either way.
function sendSaveFilename(name: string) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || playerId === 0) {
    return;
  }
  ws.send(JSON.stringify({ type: MessageTypeSaveFilename, playerId, name }));
}

function sendHighScoreName(name: string) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || playerId === 0) {
    leaveToTitle();
    return;
  }
  ws.send(JSON.stringify({ type: MessageTypeHighScoreName, playerId, name }));
  // We have already left the room, so no diff will ever repaint this screen.
  // If the server does not send the finished list, do not strand the player on
  // a frozen board with no way out.
  window.clearTimeout(highScoreTimer);
  highScoreTimer = window.setTimeout(leaveToTitle, 3000);
}

function updatePressed(event: KeyboardEvent, down: boolean): boolean {
  if (!isHandledKey(event.code, effectiveKeyBindings(readEffectiveComfort()))) {
    return false;
  }
  if (down) {
    pressed.add(event.code);
  } else {
    pressed.delete(event.code);
  }
  return true;
}

// heldMask is the arrows held, plus W and S standing in for up and down while
// the camera is at eye level. Not rotated: currentMask does that for the wire,
// and a ghost drifts in its own frame.
function heldMask(): number {
  let mask = movementMask(pressed, effectiveKeyBindings(readEffectiveComfort()));
  if (view3dOn() && view3d !== null && view3d.firstPerson) {
    for (const code of pressed) {
      mask |= eyeLevelWalkMask(code);
    }
  }
  return mask;
}

function currentMask(): number {
  const mask = heldMask();
  // The frame the arrows are read in follows the camera, because the camera is
  // what the player is reasoning with.
  //
  // Pulled back you are reading a map: north is north whichever way the orbit
  // happens to be pointing, and this is the text screen's own vocabulary.
  //
  // At eye level you are a body standing in the board, and an arrow that walked
  // you sideways across your own field of view is the one thing a first-person
  // camera cannot promise. So up walks the way you face, down walks backwards,
  // and left and right step sideways -- resolved against your facing HERE, into
  // an ordinary board direction, because six bits is all the wire has. W and S
  // arrive here as up and down (heldMask); A and D never do -- turning is
  // looking, and it lives with the camera.
  //
  // Re-read on every sampler tick rather than latched on the key edge: turning
  // while you hold a direction should change where you are walking, which is
  // what a body does.
  if (view3dOn() && view3d !== null && view3d.firstPerson) {
    return facingMask(mask, view3d.facing);
  }
  return mask;
}

function sendInput(mask: number, key = 0) {
  // A ghost sends NOTHING. Said here as well as at the two key handlers because
  // this is also where the 55ms sampler re-sends a held mask, and a ghost that
  // was silent on the key edge but chatty on the sampler would be no ghost at
  // all. G calls stopHeldInput on the way out, so the zero frame that releases
  // whatever was held is sent BEFORE this starts refusing -- otherwise the last
  // non-zero frame would sit in the server's one-entry input slot and be
  // re-consumed on every tick, walking the body you just left.
  if (ghosting()) {
    return;
  }
  // Said out loud rather than left to `playerId === 0` below, which is
  // true of a watcher only by accident. A watcher's input is dropped by the
  // server; this is the client agreeing not to send it in the first place.
  if (watching) {
    return;
  }
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || playerId === 0) {
    return;
  }
  // A modal is open: never let held movement keys through.
  if (modal && mask !== 0) {
    return;
  }
  if (mask === 0 && lastMask === 0 && key === 0) {
    return;
  }
  lastMask = mask;
  const input: InputMessage = {
    type: MessageTypeInput,
    playerId,
    seq: ++seq,
  };
  if (mask !== 0) {
    input.keymask = mask;
  } else if (key !== 0) {
    input.key = key;
  } else {
    input.keymask = 0;
  }
  ws.send(JSON.stringify(input));
}

// editor.inspect is a read request, not an input or a persisted cursor. The
// browser owns editor.cursor; the session only returns the tile's current data.
function sendEditorInspect() {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || mode !== "editor") {
    return;
  }
  ws.send(JSON.stringify({
    type: MessageTypeEditorInspect,
    x: editor.cursor.x,
    y: editor.cursor.y,
  }));
}

function sendEditorEdit(op: "place" | "erase" | "fill" | "element" | "text", char = 0) {
  if (!connected || !ws || ws.readyState !== WebSocket.OPEN || mode !== "editor") {
    return;
  }
  ws.send(JSON.stringify({
    type: MessageTypeEditorEdit,
    op,
    x: editor.cursor.x,
    y: editor.cursor.y,
    element: editor.brush.element,
    color: editor.brush.color,
    copied: editor.brush.copied,
    char,
  }));
}
