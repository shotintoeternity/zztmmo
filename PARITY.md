# PARITY.md - the ZZTMMO feature-parity contract

## 1. Overview

This document explains how the project proves that its multiplayer server build
of ZZT behaves like ZZT 3.2 where it claims to, and where it deliberately does
not.

The claim is a machine-readable manifest, `fixtures/parity/manifest.json`. Each
row names one behaviour and the test that certifies it. Three pieces of code
hold the manifest to the tree:

- `engine/parity_manifest_test.go` validates it on every `go test ./...`. The
  build fails if an inventoried surface has no row, or a row points at a test
  or fixture that does not exist.
- `engine/cmd/zzt-parity` runs the clean gates, renders the manifest into a
  report, and lists every reason the tree is not certified.
- `make certify` runs that command and fails unless the verdict is `CERTIFIED`.
  CI runs it on every push and pull request.

The manifest currently holds 273 rows: 268 `pass` and 5 `deviation`. The
verdict is `CERTIFIED`. Section 8 says what that does and does not mean.

---

## 2. What parity means

Parity is not one relationship. Every row carries exactly one contract naming
which of three it must satisfy:

- **`V` - Vanilla.** Single-player simulation and file behaviour match ZZT 3.2.
  The reconstructed Pascal in `reference/reconstruction-of-zzt/SRC` is the
  semantic authority. Committed captures that prove a `V` row come from an
  independent executable implementation of that authority (the oracle, §7),
  never from this Go engine compared against itself.
- **`P` - Projection.** Given the same authoritative engine state, the
  RoomManager, JSON protocol, browser client, renderer, controls, modals and
  sound expose the same playable result as the terminal path. A `P` row is
  proven by showing that the projected artifact (protocol snapshot, browser
  canvas, audio graph) reconstructs the authoritative state.
- **`E` - Extension.** Multiplayer, persistence, accounts and chat, editor
  collaboration, Museum and Dream have no vanilla counterpart. An `E` row is
  proven against the feature's own stated behaviour, and it must preserve the
  `V` projection for each player except where an approved deviation (§4) says
  otherwise.

A surface with no parity claim carries the contract `out-of-scope` and must
justify itself in the row's `notes`. No row currently does.

**Certification.** The tree is certified when every manifest row is `pass`, an
approved `deviation`, or `out-of-scope`, every `pass` row names its test, every
clean gate (§8) passes, no test skips without declaring itself, and the device
matrix (§6a) explains itself. No percentage or coverage number is a parity
claim: parity is proven row by row, and aggregate line coverage is never
computed or consulted.

---

## 3. The manifest

### Dimensions

The manifest inventories eight dimensions. Four are derived mechanically from
code at validation time, so a newly added surface cannot go unlisted: the
validator fails until a row exists, and fails again if a row in one of these
dimensions maps to no code surface. Four are curated lists in
`engine/parity_manifest_test.go`; their rows may also be added by hand in the
manifest, and the validator enforces their internal consistency.

| Dimension | Derivation | Source |
|---|---|---|
| `element` | derived | every `E_` element constant, after `InitElementDefs()`; reflection annotates which draw/tick/touch procs differ from the defaults |
| `oop` | derived | the `OopWord`, `lookup` and `objectMessage` literals `oop.go` dispatches on, cross-checked both ways against the classification in `oopWordClasses()` |
| `protocol` | derived | `MessageType… = "…"` consts and `ProtocolEvent{Type: "…"}` literals scanned from `protocol.go` |
| `route` | derived | `mux.HandleFunc("/…"` registrations scanned from `web_api.go`, plus the `/ws` upgrade |
| `oop-structural` | curated | ZZT-OOP forms not reducible to one dispatch word: `:label`, `@name`, the `#` prefix, text lines, `!label;text` hyperlinks, `#play` sound, comments, `/dir` and `?dir` shorthands |
| `input` | curated | the play, title, text-window and editor key vocabulary (`ElementPlayerTick`, the title loop, `editor.go`, `web/src/keys.ts`) |
| `browser-mode` | curated | `web/src` modes and modal surfaces (title, playing, editor, each CP437 window family, mobile text entry and touch play) |
| `service` | curated | end-to-end workflows (save and restore, high scores, reconnect, recording and replay, auth, chat, Museum, world picker, Dream, solo and collaborative editor, world-file format) |

Add a ZZT-OOP command, a protocol event, an element or an HTTP route, and
`go test ./...` fails until the manifest gains a matching row.

### Schema

`fixtures/parity/manifest.json` has a `schemaVersion` (1), a `rows` array and a
`deviations` array (the §4 catalogue). A row:

```json
{
  "id": "oop.command.become",
  "dimension": "oop",
  "subject": "ZZT-OOP command BECOME",
  "contract": "V",
  "authority": "reference/reconstruction-of-zzt/SRC OOP.PAS; oop.go",
  "parity": "exact",
  "test": "TestOracleParityMorfScenario",
  "fixture": "fixtures/oracle/morf.capture.txt",
  "status": "pass",
  "assignedTask": "M16.6",
  "notes": "replaces the object with a coloured tile; the colour word is parsed by OopParseTile"
}
```

| Field | Meaning |
|---|---|
| `id` | stable and unique |
| `dimension` | one of the eight above |
| `subject` | what the surface is; for derived rows, written from code |
| `contract` | `V`, `P`, `E` or `out-of-scope` (§2) |
| `authority` | where the expected behaviour is defined; never empty |
| `parity` | `exact` or `deviation` |
| `deviation` | a catalogue id (§4); present exactly when `parity` is `deviation` |
| `test` | comma-separated names of the tests that certify the row |
| `fixture` | a committed file the evidence depends on, if any |
| `status` | see below |
| `assignedTask` | the certification sweep that owns the row (§5); an opaque label |
| `notes` | free text |

### Status vocabulary

- **`pass`** - certified by a named test. Requires a non-empty `test`.
- **`deviation`** - the row's certified behaviour is an approved divergence
  from vanilla. Requires a recognised `assignedTask`.
- **`out-of-scope`** - no parity claim. Requires `contract: out-of-scope` and a
  justifying note.
- **`unverified`** - not yet certified. Requires a recognised `assignedTask`.
  Blocks certification.
- **`gap`** - a known defect or unbuilt claim. Requires a recognised
  `assignedTask`. Blocks certification.

`parity` and `status` are separate. `parity: deviation` says the surface
diverges and names how; `status` says how the row is certified. Of the 19 rows
that name a deviation, 14 are `pass` and 5 are `deviation`.

### Validator rules

`TestParityManifest` enforces:

- row ids and deviation catalogue ids are unique;
- every expected inventory item, derived or curated, has a row;
- every row in a derived dimension maps to a real code surface (no stale rows);
- `dimension`, `contract`, `parity` and `status` hold a known value, and
  `subject` and `authority` are not empty;
- `parity: deviation` names a catalogued deviation, and a `deviation` id
  appears only with `parity: deviation`;
- the per-status requirements above. For `unverified`, `deviation` and `gap`
  the message reads `status="…" requires a later-M16 assignedTask`; on a `pass`
  row the field is not checked and may be empty;
- every name in `test` that looks like a Go test (`Test…`, no spaces) exists
  somewhere under `engine`, including `cmd/`. Other descriptors (browser or
  TypeScript tests) need only be non-empty;
- every `fixture` path exists.

---

## 4. Deviations catalogue

These are the approved, intentional divergences from vanilla. The catalogue is
defined in code (`seededDeviations` in `engine/parity_manifest_test.go`) and
written into the manifest's `deviations` array. A row whose behaviour is one of
them sets `parity: "deviation"` and `deviation: "<id>"`, and is certified by a
focused projection or boundary test.

| id | title | contract |
|---|---|---|
| `mp-respawn` | Death is a respawn (score penalty and brief invulnerability), not game over | E |
| `collision-pushout` | Two players on one square: the arriving player is pushed to a free adjacent square, never overlapping (`placement.go`) | E |
| `friendly-fire-policy` | Projectile and contact damage between players follows an explicit friendly-fire policy (`Engine.FriendlyFire`), not vanilla's single-player assumption | E |
| `per-player-modal-freeze` | Scroll, pause, save, quit, help and debug modals freeze only the acting player; the room keeps ticking for everyone else | E, P |
| `shared-world-flags` | `World.Info.Flags` are shared across all players in a world (co-op puzzle progress) | E |
| `snapshot-player-drop` | A restored room snapshot drops other players; a joiner arrives fresh at the start square (`World.Info` holds one player's stats) | E |
| `account-sidecar-restore` | Persistent per-player state (keys, inventory) lives in an account sidecar, not the world snapshot | E |
| `omitted-game-speed` | The title menu omits vanilla's `S` game-speed control: the server owns the tick | E, P |
| `score-on-quit` | A high score is entered on quit, not on death (death is a respawn) | E |
| `wasd-removed` | Movement is arrows and numpad `8/4/6/2` only; WASD is not bound because `S` is the save key | P |
| `per-player-sound` | Pickup, shot and damage sounds are attributed to the acting player; only `#play` from an object's own tick stays room-wide | E, P |
| `scroll-removal-timing` | A windowed scroll is consumed when its reply arrives, not the instant it is touched | P |
| `presentation-additions` | Presentation-only additions with no vanilla counterpart: launch name popup, world picker, player-identity overlay, chat panel, sound-toggle UI, Dream flow, help and debug windows | P, E |
| `mobile-touch-gap` | Mobile ships text entry only, with no touch gameplay. Retired: the touch controls ship, `mode.mobile-touchplay` is `pass` with `parity: exact`, and no row references this id. The entry remains in the catalogue. | E |

A row carries at most one `deviation` id, so a surface that diverges twice can
name only one. Three live deviations are therefore referenced by no row, and
each is pinned by name instead:

| deviation | where it lives | pinned by |
|---|---|---|
| `collision-pushout` | `elem.player` (which names `mp-respawn`) | `TestTwoPlayersReenterSameSquare`, `TestTwoPlayersRespawnSameSquare`, `TestPlayerCollisionNoOpenSquareStaysPut` |
| `shared-world-flags` | the world-scope seam | `TestRoomManagerSharesWorldFlagsAcrossLiveRooms`, `TestRoomManagerFlagVisibleToLaterRoomSameTick`, `TestRoomManagerFlagSurvivesFreezeThaw` |
| `scroll-removal-timing` | the scroll and modal surface | `TestScrollHyperlinkReplyGrantsRewardThenConsumes`, `TestScrollDismissConsumesWithoutReward`, oracle normalization `oracle-modal-hyperlink` (§7) |

---

## 5. Certification sweeps

Rows are certified in groups called sweeps, each covering one subject area
with its own tests and fixtures. A row's `assignedTask` field holds the id of
the sweep that owns it. The id is an opaque label: nothing reads meaning into
it beyond the validator's check in §3.

| Contract | Sweep subjects |
|---|---|
| `V` | player and terrain; movers and devices; creatures and combat; ZZT-OOP, scrolls and sound; world, title and file behaviour |
| `P` | engine, room and protocol equivalence; browser visual, control and audio; end-to-end journeys; multiplayer invariants |
| `E` | solo and collaborative editor; persistence; services (auth, chat, Museum, world picker); world generation (Dream); production boundary and load |

---

## 6. Maintaining the manifest

`PARITY_SCAFFOLD=1 go test -run TestParityManifestScaffold ./` (from `engine`)
rewrites the manifest from code. Regeneration is additive: it adds rows for
new code surfaces and changes nothing else.

- The deriver owns `id`, `dimension` and `subject`. Every other field belongs
  to whoever curates the row: the value on disk always wins, including an
  empty one. Derived values only populate rows that are new to the manifest.
- Rows the deriver cannot re-derive (curated rows added by hand) are carried
  forward. Deleting one requires naming its id in `PARITY_SCAFFOLD_DROP`
  (comma-separated). The scaffold refuses ids that the code still derives or
  that are not in the manifest.
- The scaffold logs what it added, preserved and dropped, which subjects it
  rewrote, and where a value on disk overrode a differing derived one.
- `TestParityManifestIsCanonical` asserts that the committed file is byte for
  byte what a regeneration writes. If it fails, regenerate and commit.

A new row from the scaffold arrives `unverified`. To certify it, write or find
the test, then set `test`, `fixture` and `status` by hand.

## 6a. The device and browser matrix

`fixtures/parity/device-matrix.json` is the platform half of the contract:
which browser engines and screens the client is certified on, which text
surfaces each one exercises, and the reason for anything it does not. It is
written by hand, not by a run.

Two checks hold it to reality from opposite sides. `TestPlatformMatrix` runs
every profile the file marks `covered` (a real Chromium, Firefox or WebKit at
that viewport and device scale factor, driving the built client on the
tick-locked browser harness) and fails if a run covered less, or more, than the
profile declares. `cmd/zzt-parity` renders the file into the report and refuses
to certify while the matrix is missing or has no profiles, or any profile is
skipped with no reason, is covered with no evidence or no surfaces, or carries
an unknown status. `TestDeviceMatrixIsWellFormed` asserts the same rules
without needing a browser.

The inventory of text surfaces is derived from the client: the modal kinds
`modalAcceptsTextInput` (`web/src/modal.ts`) accepts. A new editable modal
cannot be added without the matrix failing.

A profile may also declare `touchplay`, which asks that run to play the world
with no keyboard at all, through the on-screen controls in
`web/src/touch_controls.ts`. Those controls are a direction pad plus Fire,
Torch and Pause, each sending a key the keyboard already sends, and each on
screen only where it means something. Only a profile whose engine reports touch
points can declare it: the control bar is decided once at load from
`navigator.maxTouchPoints`. The declaration is checked from both sides like the
surface list. A run that skips an act fails, a run that performs acts its
profile does not declare fails, and a matrix with no `touchplay` profile fails,
because `mode.mobile-touchplay` would then be `pass` with nothing behind it.
The two Chromium touch profiles declare it.
`TestDeviceMatrixProductCopyMakesNoTouchGameplayClaim` ties the README's scope
statement to that row: if the row is ever `gap`, the README must state the
desktop scope and must not offer phones as supported.

---

## 7. The vanilla oracle

The independent ground truth for every `V` sweep is the real ZZT.EXE v3.2
(Museum of ZZT `zzt.zip`, Epic's freeware release) running under a pinned build
of the Zeta 8086 emulator with a custom headless frontend
(`oracle/frontend_oracle.c`): virtual clock, scripted keyboard schedule,
checkpoints read from emulated text VRAM, PC-speaker transitions logged. Every
input is sha256-pinned in `fixtures/oracle/provenance.json`. Captures are
committed under `fixtures/oracle`. `make oracle-regen` is the only way to
regenerate them, and tests never run the oracle (`oracle/README.md`).

**Compared surface.** The 80x25 text page is what a vanilla player observes and
what the oracle exposes.

- Board cells are compared raw.
- Player and world counters (including a timed board's remaining `Time:`) are
  parsed from the sidebar and compared against engine state.
- Title-screen checkpoints (taken before `play`) compare board cells only,
  since the sidebar shows the menu.
- Modal text windows are compared by content.
- Speaker tone onsets are compared as frequency sequences through a matcher
  that follows vanilla's sound interrupt. Vanilla plays one melody at a time
  and a newly accepted `SoundQueue` replaces whatever is still sounding, so
  each engine-queued melody may match only a prefix, a mid-play melody's
  remaining onsets may land after the checkpoint, and drum bursts match by
  onset count (several drum tables draw frequencies from `Random()` seeded at
  the oracle's boot). The leniency is one-sided: every tone the oracle played
  must appear, in order, at the engine's queue positions.

Board tiles, stats and RNG are covered through their screen projection. The
oracle does not capture memory from the emulated data segment.

**Scenario-design exclusions.** Scenarios are written to avoid the places where
an approved deviation makes vanilla and this engine legitimately differ:

- No checkpoint depends on a message that crossed the initial pause boundary,
  where vanilla's global freeze and the per-player freeze (deviation
  `per-player-modal-freeze`) tick board stats differently.
- Scenarios avoid vanilla's self-shot ricochet damage, which the friendly-fire
  policy suppresses (deviation `friendly-fire-policy`).
- No scenario drives the player to 0 health, because death is the `mp-respawn`
  deviation. `TestSinglePlayerDeathIsRespawnDeviation` covers that branch.
- No scenario runs `#endgame`, which sets health to 0 and lands in the same
  respawn path. `TestOopEndgameLeavesThePlayerInLimbo` covers that branch.
- The four random OOP directions are compared by outcome set, not draw by
  draw. Vanilla's `RandSeed` is seeded from its own boot clock, so no
  exact-cell comparison can follow an individual `RND`, `RNDNS`, `RNDNE` or
  `RNDP` draw. ORCLWALK compares what is invariant across draws: a chamber
  whose every legal outcome is walled must report `blocked` every time, and an
  object in open ground must never report `blocked`. A draw outside the legal
  set turns the object's glyph, and the checkpoint names the cell.
- ORCLNRG takes no checkpoint while the player is energized, because the flash
  colour depends on vanilla's randomized `CurrentTick`. Scenarios that declare
  a `phase` have it solved for instead (`oracleSolvePhases`), which is how
  ORCLHUNT compares the energizer flash like any other cell.

Point-blank shots are not excluded: ORCLFIRE fires point-blank both from the
player and at the player.

**Representation normalizations.** This is the complete list. Anything else
that differs is a defect.

| id | normalization | grounded in |
|---|---|---|
| `oracle-pause-blink` | Vanilla's interactive loop draws a paused player blinking (`02`/`1F` alternating with the square's content); the headless engine emits `PauseEvent` and leaves drawing to the client. The paused player's square accepts either blink phase. | deviation `per-player-modal-freeze` |
| `oracle-modal-scroll` | Vanilla freezes the simulation inside a modal text window drawn over the board; the engine emits `ScrollEvent`. Checkpoints with an open window compare window text against the event's lines and title. | deviation `per-player-modal-freeze` |
| `oracle-modal-hyperlink` | Vanilla draws a `!label;text` line as its caption alone (TXTWIND.PAS `TextWindowDrawLine` copies from the `;`) and runs the chosen label inside the same modal `OopExecute`; the engine emits the raw line in a `ScrollEvent` and re-enters on the reply. A window checkpoint compares captions, and the test adapter plays the client's part: cursor keys move a line cursor, ENTER and ESCAPE answer through `SubmitScrollReply`. | deviations `per-player-modal-freeze`, `scroll-removal-timing` |
| `oracle-sidebar-prompt-line` | `GamePromptEndPlay`'s `SidebarPromptYesNo` ("End this game? ") and `GameDebugPrompt`'s `PromptString` (an 11-wide field) draw into the sidebar at (63,5), which the board-cell comparison (columns 0-59) never inspects; the engine emits `QuitPromptEvent`/`DebugPromptEvent` and keeps ticking. A checkpoint taken while one is open is asserted against the oracle's own sidebar text alone. | deviation `per-player-modal-freeze` |

---

## 8. The certification run

| Command | What it does |
|---|---|
| `make certify` | runs every gate, writes the report, and exits non-zero unless the verdict is `CERTIFIED` |
| `make parity` | the same run without the verdict requirement; still exits non-zero if a gate fails |
| `make parity-report` | re-renders the report from the current manifest without running the gates. Every gate is recorded as skipped, so this report never reads `CERTIFIED` |
| `make browser` | not part of certification: builds the client, runs its unit suite, and runs the Go tests with the browser suites enabled, for everyday client work |

**The gates, in order.** The order is part of the contract.

| # | gate | dir | notes |
|---|---|---|---|
| 1 | `npm ci` | `engine/web` | the client's pinned dependencies |
| 2 | `npx playwright install chromium firefox webkit` | `engine/web` | the three engines the device matrix (§6a) covers |
| 3 | `npm run build` | `engine/web` | the bundle the server serves and every browser suite drives |
| 4 | `npm test` | `engine/web` | the TypeScript unit suites |
| 5 | `go build ./...` | `engine` | |
| 6 | `go vet ./...` | `engine` | |
| 7 | `go test -timeout 30m -count=1 ./...` | `engine` | includes the real-browser, service, security and bounded-load suites |
| 8 | `go test -race -timeout 30m -count=1 ./...` | `engine` | the race run |

The browser setup runs first because the real-browser suites live inside
`go test ./...` and skip themselves when the harness is absent. Installing it
after the Go gates would let a clean clone certify with every browser suite
skipped. A failed gate does not stop the run: all gates execute so the report
shows the whole picture.

**Browser suites.** Outside certification the real-browser suites are opt-in:
they skip, with a declared reason, unless `ZZT_BROWSER=1` is set, which keeps
an everyday `go test ./...` fast. Gate 7 sets `ZZT_PARITY_REQUIRE_BROWSER=1`,
which makes them mandatory and turns an absent harness into a failure. Gate 8
does not: running every Playwright suite under the race detector would repeat
what the wire-level concurrency tests already cover. The suites declare-skip
there, and the report records the skip against that gate.

**Skips.** Both Go gates run under `go test -json`, and every skipped test is
recorded by gate, package and name with the reason it printed. A skip blocks
certification unless its message contains `declared skip:`. The report lists
every skip, declared or not.

**Blockers.** `certificationBlockers` in `engine/cmd/zzt-parity/report.go`
returns every reason the tree is not certified. The verdict is `CERTIFIED`
only when the list is empty. A blocker is any of:

- a row that is `unverified`, `gap`, or carries an unrecognised status;
- a `pass` row that names no test;
- a gate that failed, timed out, or was skipped;
- a gate of the full plan missing from the run (`-race=false` or
  `-browser=false`), or the `go test` gate run without requiring the browsers;
- a test that skipped without declaring itself;
- a device matrix that is missing, empty, or fails the rules in §6a.

`engine/cmd/zzt-parity/report_test.go` holds a test for each of these, so the
gate is shown to close rather than assumed to.

**What the run writes.** Everything goes into `fixtures/parity` (the generated
files are gitignored), so a clean run leaves `git status` empty. The CI
`parity` job uploads all of the following as one artifact.

| file | contents | deterministic |
|---|---|---|
| `fixtures/parity/manifest.json` | the claim (committed) | yes |
| `fixtures/parity/device-matrix.json` | the platform claim (committed) | yes |
| `fixtures/parity/report.json`, `report.md` | status by dimension, each `pass` row with its test, gates, skips, device matrix, blockers | yes: byte-identical for one tree |
| `fixtures/parity/run.json` | commit, tree-dirty flag, OS and architecture, tool versions, per-gate wall clock | no |
| `fixtures/parity/load-metrics.txt` | the measured numbers from `TestThirtyNetworkClientLoadAndMetrics` | no |
| `engine/web/test-results/**` | browser diffs, screenshots and traces | no |

Timings and tool versions are kept out of the report on purpose: two runs of
one tree must render the same report bytes, and a duration is a fact about the
machine, not about the tree.

**What `CERTIFIED` means.** The product has feature parity within this
contract: this manifest's rows, with the deviations in §4, on the platforms
§6a covers. It does not mean bug-for-bug identity with vanilla ZZT in the
abstract. It is a statement about one tree, and it holds only while
`make certify` passes on that tree, which is why CI runs it on every push.

One limit applies. An independent review of the oracle chain (the emulator
build, the frontend, and the capture pipeline) has not been done. Two tests
stand in for it mechanically:
`TestCertificationOracleInputsMatchTheirPinnedHashes` and
`TestCertificationEveryOracleCaptureHasAPinnedScenario`.
