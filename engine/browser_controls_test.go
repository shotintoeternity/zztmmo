package zztgo

// M16.10 - real-browser control, modal, and audio parity.
//
// WHAT THIS ADDS TO M16.9. M16.9 proved what the client DRAWS. This proves what
// it DOES with input, and what it does with sound. The existing
// engine/web/test/{keys,modal,title,sound,mobile_text_input}.test.mjs bundle one
// client module under Node and call its exports; that is a useful unit net and
// it is not evidence that a key works, because it cannot see a handler that
// never registered, a modal that swallowed the key first, a keymask the server
// decodes differently from the client that built it, or an AudioContext that was
// never unlocked. Everything here is a real KeyboardEvent (or a real
// composition, or a real socket drop) delivered to the built application, with
// every assertion made on the decoded canvas or on the server's own view.
//
// The world is fixtures/control.zwd rather than GOLDEN: the sweeps M16.9 needs
// are scenery, and what this task needs instead is one row of things to walk
// into, shoot, read, and listen to. It is hosted on the same harness M16.9 built
// (goldensNewHarnessFor), so the server objects, the tick lock, and the artifact
// handling are shared rather than reimplemented.

import (
	"os"
	"path/filepath"
	"testing"
)

const browserControlsWorld = "CONTROL"

// browserControlsControlWorld compiles fixtures/control.zwd. Unlike M16.9's world it is
// authored end to end - nothing is painted in by the harness, so what a reader
// of the .zwd sees is exactly what the browser drives.
func browserControlsControlWorld(t *testing.T) TWorld {
	t.Helper()

	src, err := os.ReadFile(filepath.Join("..", "fixtures", "control.zwd"))
	if err != nil {
		t.Fatalf("read fixtures/control.zwd: %v", err)
	}
	world, err := CompileZWDWorld(string(src))
	if err != nil {
		t.Fatalf("CompileZWDWorld(fixtures/control.zwd): %v", err)
	}

	// The scripts address boards and tiles by name and coordinate. If the
	// fixture is reshaped, fail here with the reason rather than fifty tiles
	// later with "timed out waiting for the lecture scroll".
	e := NewEngine()
	e.Headless = true
	e.World = world
	e.BoardOpen(goldensStartBoard)
	if e.Board.Name != "Control Field" {
		t.Fatalf("board %d is %q, want \"Control Field\" — fixtures/control.zwd changed shape", goldensStartBoard, e.Board.Name)
	}
	if got := e.Board.Stats[0]; got.X != 6 || got.Y != 12 {
		t.Fatalf("player starts at %d,%d, want 6,12 — fixtures/control.zwd changed shape", got.X, got.Y)
	}
	e.BoardClose()
	return world
}

func browserControlsNewHarness(t *testing.T) *goldensHarness {
	t.Helper()
	return goldensNewHarnessFor(t, browserControlsWorld, browserControlsControlWorld(t))
}

// TestBrowserControlVocabulary drives the whole play-mode key vocabulary
// through real KeyboardEvents on the built client: arrows and the numeric
// keypad, the removed WASD bindings, Shift+direction and Space shooting,
// torch/pause/sound/help/debug/save/quit, text-window navigation and a scroll
// link reply, and modal freeze. It closes on the DoD's snapshot/diff clause: the
// board region rendered from accumulated diffs must equal the same board
// rebuilt from a full snapshot after a passage round trip.
func TestBrowserControlVocabulary(t *testing.T) {
	h := browserControlsNewHarness(t)
	out := h.runBrowserScript("control_keys.test.mjs")
	t.Logf("browser control vocabulary:\n%s", out)
}

// TestBrowserControlsStaleCanvasCannotPassTheShotAssertion runs the same script with the
// browser's socket delivery deliberately behind: the two ticks of the Space shot
// are parked before the client can apply them, and released one per subsequent
// canvas read.
//
// That is the mechanism M16.10a was filed for. A diff reaches the canvas when
// the socket delivers it, and nothing in this harness makes that happen before
// the next CDP round trip - Chromium alone routes the frame through the network
// service and an IPC hop to the renderer, while /control/step's reply goes
// straight back to Node. Measured under load on an unmodified checkout, the read
// after the shot caught the previous frame in three runs out of eight; two
// frames behind is the same thing one step further, and produces exactly what
// M16.18a saw - "bullets found on rows []" over a sidebar still reading Ammo:4,
// for a shot the server had already fired.
//
// Forcing it here is what keeps the fix from being the kind of vacuous pass
// M16.18a found in `modal-help`: the script must now wait for the frame that
// carries the shot, and a wait that could be satisfied by the frame before it
// fails this test rather than waiting for a loaded machine to say so.
func TestBrowserControlsStaleCanvasCannotPassTheShotAssertion(t *testing.T) {
	h := browserControlsNewHarness(t)
	out := h.runBrowserScript("control_keys.test.mjs", "ZZT_HOLD_DIFFS=1")
	t.Logf("browser control vocabulary, canvas held two diffs behind:\n%s", out)
}

// TestBrowserAudioParity replaces window.AudioContext with an observable
// mock BEFORE the client loads, then makes the world produce sounds and asserts
// on the automation events the real ZztSound scheduled: that #play parsed into
// the right notes, that priority arbitration dropped what vanilla drops, that
// -1 appends, and that the 'B' toggle silences the synth.
func TestBrowserAudioParity(t *testing.T) {
	goldensParallel(t)
	h := browserControlsNewHarness(t)
	out := h.runBrowserScript("audio_parity.test.mjs")
	t.Logf("browser audio parity:\n%s", out)
}

// TestBrowserFocusAndProtocol covers the input surfaces that are not keys
// on the board: chat capture isolation (typing must never become movement), IME
// composition commit and delete through the real hidden text control, and a
// dropped WebSocket resuming in place.
func TestBrowserFocusAndProtocol(t *testing.T) {
	goldensParallel(t)
	h := browserControlsNewHarness(t)
	out := h.runBrowserScript("focus_input.test.mjs")
	t.Logf("browser focus/protocol parity:\n%s", out)
}
