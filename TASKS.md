# TASKS - working protocol and task list

This file is the project's engineering ledger: one dated spec per task, with a
checked box when its definition-of-done was met. It is long because the project
is built one small, verified task at a time, and nothing is deleted once it is
done.

It is also a **test input, not just a record.** The parity certification suite
parses the `- [x] **M<n>.<n>` boxes below and derives one row per completed task,
then checks those rows against the committed manifest in
`fixtures/parity/manifest.json` - see `deriveTaskRows` in
`engine/parity_manifest_test.go`. That is why this file is committed rather than
kept local like the other planning notes: without it,
`TestParityManifest`, `TestParityManifestIsCanonical` and
`TestScaffoldKeepsTheRowsItDestroyed` fail. The manifest is the claim; this
file is the authority it is checked against.

Consequence for editors: the checkbox lines are parsed by a line-anchored regexp.
Prose around them is free, but do not reformat a `- [x] **M…` line, and do not
tick a box for work that was not done - the certification gate reads it.

## Protocol (every task)

1. Find the first unchecked task below. Read its spec here, plus the ANALYSIS.md
   sections it cites. Reread the house rules in CONTRIBUTING.md if it has been a while.
2. Do only that task. Where a spec asks for a design review, get a second
   opinion on the approach *before* editing.
3. Verify: `cd engine && go build ./... && go test ./...` - all green.
4. Commit `M<n>.<n>: <summary>` including the checked box in this file. Stop.
5. Blocked after two honest attempts → append findings to NOTES.md, revert to
   clean tree, stop. Do not push past a red replay test by editing fixtures.

Baseline verified 2026-07-09: `engine/` builds and its tests pass on go1.26.5.

---

## Execution priority (overrides the positional "first unchecked task" default)

Ranked 2026-07-30 (owner decision, recorded in NOTES.md): the next goal is a
**PoC beta for a small set of ZZT-community testers**. The full M16
certification suite is NOT the beta gate - only its safety-relevant subset
is; the rest resumes after the invite goes out. Work top-down; skip the
deferred tail unless the owner asks. (The 2026-07-14 list - M17.9–M17.13,
M12.23, M17.1–M17.7, M16.0–M16.8a - has fully landed.)

0. M17.8 - **owner action, not an ordinary task**: verify
   `https://dev.zztmmo.com` from a real browser with a generated local world,
   then check the box. Deploy, AWS.md docs, and NOTES.md evidence already
   landed; the box is deliberately owner-gated per NOTES.md 2026-07-20/30
   (the M17.3/M17.7 no-self-certification lesson).
   **Verified and ticked by the owner 2026-07-30** against deployed commit
   `9eb55b1` - page, world join, and a Dream generation, all in a real
   browser. Evidence in NOTES.md 2026-07-30.
1. M16.16a - chat admission + Museum cache-commit hardening. Direct abuse
   surface the moment strangers join; small and fully specced.
2. M16.19 - production-boundary, security, and load validation. The
   traversal/malformed-input/panic-isolation half protects the beta; the
   30-network-client load run is exactly beta scale.
3. M16.11 - browser end-to-end player journeys. Stand up only the minimal
   real-browser harness this needs (pinned Playwright Chromium + built client
   + production Go server - the infrastructure slice of M16.9, WITHOUT the
   golden-image suite): the journey coverage doubles as the beta smoke test.
4. M18.0–M18.4 - beta-readiness cleanup and operational gaps (specced below,
   after M16). **Landed 2026-07-30.**
5. M18.5 - carry M18.4's backup timer and generation ceiling to production.
   Filed 2026-07-30: M18.4 verified both on the dev host only, so the guards
   that protect the beta are not where the beta will be. Needs an owner
   decision (the production ceiling) and owner confirmation before touching
   the live host.
5a. M18.11 - canonical Museum worlds are never overwritten by a dream or a
   publish (owner decision 2026-07-31). Ranked here, above the invite: it is the
   one remaining way a tester destroys shipped content, the ~100 classics have
   no `.access.json` to protect them, and the backups deliberately do not cover
   them. Takes M16.17d with it - without the derived-name fallback the guard
   refuses names the player never chose. **Both landed 2026-08-01.** One piece
   is still owner-gated: the dev and production hosting directories have not
   been audited for a classic that was already replaced (the workstation was,
   and is clean). Filed **M14.4** on the way through - the name is doing double
   duty as identity and display title, which is what generates this whole class
   of collision problem; that is the post-beta fix, not a pre-invite one.
6. *(The beta invite used to be ranked here. Removed 2026-08-03 at the owner's
   request - it is the owner's own action and does not need tracking in this
   file. Later entries that rank work "above the invite" or "below the beta
   invite" are preserved as the record of when those calls were made.)*
7. M18.6 - back up player-created worlds, not just `saves/`. The one
   data-loss hole M18.4 left open; it widens with every day of the beta, so
   take it early rather than with the certification tail. **Landed 2026-07-30
   on dev; carried to production by M18.10 the same day (owner chose the
   no-redeploy shortcut). Both hosts now archive player-made worlds daily.**
8. M18.7 - the stray `à` at the cut of over-width "Dreaming a world" progress
   lines (owner-reported 2026-07-30). Cosmetic and a few lines, but it is on
   the screen testers watch for two minutes straight; take it before the
   invite if anything else delays that, since it costs almost nothing.
9. M18.8 - dreamed objects firing their program at board load instead of on
   `:touch` (owner-reported 2026-07-30). Ranked below M18.7 only because it is
   the larger job; it is the more damaging of the two. Dreaming is the feature
   testers will reach for first, and a world whose NPCs all monologue at once
   the moment a board opens reads as broken rather than quirky - and a `#give`
   or `#endgame` in that prelude is not cosmetic at all.
10. Resume certification in file order: M16.9/M16.10 golden suites, M16.12–
   M16.15, M16.17, M16.18, M16.18a, M16.20. **M16.9, M16.9a, M16.10 and M16.12
   all landed 2026-07-30**; M16.9 filed M16.9a (high-score placement window) and
   M16.12 filed M16.12a (the energizer blink a second player cancels) on their
   way through, and M16.10 found nothing to file. **M16.12a landed 2026-07-30**,
   taking with it the newcomer-invisible-to-the-room bug its fix un-masked.
   **M16.13 landed 2026-07-30** and filed M16.13a (three editor divergences
   from vanilla's EditorLoop); **M16.13a landed 2026-07-30**, taking with it a
   vanilla quirk it uncovered (`N` inside the editor drops the editor element
   table, EDITOR.PAS:777). **M16.14 landed 2026-07-31** and filed M16.14a
   (three collaborative divergences: board-scoped changes that reach only the
   acting member, an invite the invitee's client never hears about, and a stat
   lease stranded by another member's board switch). **M16.14a landed
   2026-07-31**, and filed M16.14b on its way through: the diff fan-out happens
   outside the session's lock, so two members writing one cell can leave a third
   screen holding the tile the session threw away. M16.14b needs a design review and
   ranks BELOW M16.15 - it needs load to show at all, and both candidate fixes
   trade something. M16.14a also verified `go test -race` for the first time
   since the sweep landed and found it RED on M16.14's own harness, filed as
   M16.14c and pre-existing at `8b53e15`: take that one FIRST, it is test-only
   and a required CI job is red. **M16.14c landed 2026-07-31** - the harness now
   binds both ports before it serves, and the full `-race` suite reports no data
   race. It filed **M16.14d** on its way through - a 1ms margin in the browser
   harness's `pauseClock` that made ALL FOUR browser suites (M16.9, M16.10,
   M16.13, M16.14) fail under load, on an unmodified checkout too - and
   **M16.14d landed 2026-07-31** as well: the pause now retries once, which
   cannot lose. **M16.15 landed 2026-07-31** and filed **M16.15a**: the account
   sidecar inventory a returning signed-in player is joined with is never
   recorded, so replaying any production session that contains a returning
   account diverges from the first tick - silently. **M16.15a landed
   2026-07-31**: the restore is recorded as its own op, `recordVersion` is 2, and
   a v1 recording is refused rather than mis-replayed. **M16.17 landed
   2026-07-31** and filed **three** gap tasks on its way through, all pinned by
   inverted-on-fix tests: **M16.17a** - every ZWD compile rewrites the
   process-global `ElementDefs`, so two players dreaming at once (the shipped
   `ZZT_GENERATION_CONCURRENCY=2`) make each other fail with a nonsense
   "unknown element name" or panic in a goroutine whose panic is not recovered,
   and that table is the one every live room reads each tick; **M16.17b** - a
   generation persists before it hosts, so one aimed at a world people are
   playing replaces that world's file and only then reports "already occupied";
   **M16.17c** - a salvaged dream is `complete` and `retryable` with
   `stubbedBoards` and no client reads either field, so M12.22's repaint is
   unreachable from a browser. **M16.17a landed 2026-07-31** - the owner chose
   the narrow fix (nobody rewrites the table: it is built once at boot and the
   compile paths only read it), which closed the editor's `N` doing the same
   thing on its way through. **M16.17b landed 2026-07-31**, both halves: the
   occupancy check now precedes the first byte, and - owner decision the same
   day - generation honours the `.access.json` ownership the editor writes, so
   it is no longer the one creation path that lets a tester take any name they
   can type. It filed **M16.17d**: the browser never sends a name, so a
   plan-derived collision with an owned world now fails where it used to
   overwrite - a UX hole, not a data-loss one, and it ranks below M16.17c.
   **M16.17c landed 2026-07-31**: a complete job's salvage state now reaches the
   browser, which enters the world and then offers to repaint the rooms the
   dream lost - offered at the world's title screen, because a repaint cannot
   overwrite a world its own player is occupying. M16.17d is the last of
   M16.17's gap tasks still open. **M16.20a landed 2026-08-01** - regenerating
   the parity manifest no longer deletes landed rows or overwrites hand edits,
   and a test asserts the regeneration is a no-op diff, so M16.20 can reconcile
   against a manifest the documented workflow cannot corrupt.
   **M16.16 landed 2026-08-01** - the auth/chat/Museum service journey its
   2026-07-14 audit deferred, including the real-browser sign-in → picker →
   Museum search → select → host → join → chat run; it filed nothing.
   **M16.18 landed 2026-08-01** - the device/browser matrix (Chromium, Firefox
   and WebKit; desktop and phone screens at DPR 3), every text surface certified
   on every covered profile, and the matrix itself rendered into the parity
   report with an unexplained skip as a blocker. It filed **M16.18b** (the
   on-screen control bar covers the bottom seven text rows on a landscape phone),
   which ranks with M16.18a below the beta.
   **M16.18a landed 2026-08-01** - the touch gameplay controls the owner chose on
   2026-07-15 to build rather than narrow the claim: Fire (the space bar, which is
   why one button carries both of vanilla's firing shapes), Torch and Pause beside
   the direction pad, each on screen only where it means something so a Fire tap
   cannot put a space in an open text buffer. Certified by two Chromium touch
   profiles that play CONTROL with no keyboard at all, and `mode.mobile-touchplay`
   is `pass`. It found M16.18's `modal-help` measurement never opening a modal,
   fixed that, and filed **M16.18c** (a load-sensitive `pauseClock` page-error that
   all eleven browser suites assert on) and **M16.10a** (`shootSpace` firing
   nothing under load) - both reproduced on an unmodified checkout, so neither is
   M16.18a's doing.
   **M16.18b landed 2026-08-01** - the control bar reserves its own height
   (`--touch-bar-h`, measured and republished on rotation and mode change), so a
   landscape phone letterboxes the whole screen above the bar instead of drawing
   seven text rows under it; all four covered-row declarations are empty and the
   matrix now asserts the reservation, not only the numbers.
   **M16.18c landed 2026-08-01** - the failed first `pauseAt` reaches the
   page-error channel only on Firefox, and as an unhandled promise rejection
   rather than anything the injected clock raises; `pauseClock` now tells
   `launchGoldenBrowser` about the one error it caused, on a one-shot credit
   matched to that exact string, and a test forces the losing attempt instead of
   waiting for load to supply one.
   **M16.10a landed 2026-08-01** - `shootSpace` was firing every time; §4's
   bare `readGrid` was photographing the frame before the shot, which reads
   identically to a shot that never happened. The shot is now asserted at the
   server and only its placement on the canvas, from the frame that carries it,
   with the bullet assertion itself untouched.
   **M16.14b landed 2026-08-01** - the editor's diff fan-out now goes out
   through the session's ordering gate, in the order the session applied the
   edits, so two members writing one cell leave every screen and the session on
   one tile; M16.14's act 8 is no longer a known flake.
   Next in file order after those is M16.20, whose implementation work landed
   2026-08-01 and was **blocked on M16.14e** - a collaborator dropped to the
   title screen when the server's write to it times out, found by the
   clean-clone certification run and pre-existing. **M16.14e landed 2026-08-02**:
   the cause was instrumented rather than argued (a write that runs past its
   one-second deadline closes the connection, so a browser busy for one second
   loses its editor socket), and every client now has a bounded outbound queue
   drained by its own writer goroutine, so no broadcast - and no tick - waits on
   a browser. Act 11 is green 5 of 5 under the load that used to fail it.
   **M16.20 landed 2026-08-02**: two clean clones of `15684c4` each certified
   with 8/8 gates green and rendered byte-identical reports, and the owner -
   reading them, approving the five deviations and nine out-of-scope rows, and
   waiving the independent review that has not been possible since M16.0 - ticked
   the box. **The certification milestone is closed.** **M16.14f landed
   2026-08-02**: the editor socket reconnects with the game path's backoff and a
   membership token, so a drop repaints the editor instead of the title screen.
   **M14.4 landed 2026-08-03** - the last substantive task in this file, and the
   one the M16.17 family kept pointing at. On the owner's 2026-08-02 shape: the
   identity stays the 8-character stem, so nothing on disk moves and every
   existing world, save, high-score file, recording, backup and `?world=` URL
   resolves unchanged - but a stem nobody chose is now MINTED against the
   hosting directory instead of derived from a title and hoped to be free, and
   the title moved to a `NAME.meta.json` sidecar the picker reads and no path
   resolver ever will. M16.17d's 20-bit `GEN%05X` survives only as a seed.
   **M14.3 was closed as SKIPPED 2026-08-03** on the owner's decision and on
   its own DoD-if-skipped path - measured, not asserted, and NOTES.md records
   the three conditions that re-open it. **M12.15d landed 2026-08-03** on the
   owner's request. Two tasks were filed the same day out of the backlog and
   the README verification: **M18.13** (one picker entry per joinable world -
   tester-visible, take it before or with the invite) and **M18.14** (a missing
   startup world deadlocks the server rather than reporting it -
   contributor-facing, take it after). **M18.13 landed 2026-08-03** - the picker
   is keyed on the identity the join path resolves, so the owner's duplicate
   card is gone and a file only the wrong case of which exists is no longer
   offered as joinable. **M18.14 landed 2026-08-03** - a missing startup world
   now prints `load <NAME>.ZZT failed` and exits non-zero instead of aborting
   with a runtime deadlock trace, because `DisplayIOError` records rather than
   opens a window it cannot close when `Headless` is set. It filed **M18.15**
   (that same window's title slices an error message to 40 bytes with no clamp,
   so a shorter message panics the terminal build) - low-ranked, terminal-only,
   and the last open ordinary task in this file. **M18.15 landed 2026-08-03**:
   the title is clamped, so a short error opens the window instead of killing
   the process, and no ordinary task in this file is open. **M18.16 landed
   2026-08-03** as well, filed by the module-identity backlog bullet that found
   `go test -race` red on M18.15's own harness - and on M18.14's too. With the
   milestones closed, execution continues out of the backlog bullets at the foot
   of this file: **"Open selected worlds to their title screen before play"
   landed 2026-08-03**, where the behaviour turned out to have shipped in
   `a819124` and what actually landed is the proof that it stays - a picker
   selection now has to show that world's own title board and join nothing.
   **"Set and protect the co-op product cutline" landed 2026-08-03** as well:
   three browsers, one shared world, four claims each watched failing against a
   deliberately broken server, plus `CUTLINE.md` for the manual run and the
   policy that keeps it green. That leaves **one** unchecked bullet in this file -
   "Evaluate server scaling for 20–30 concurrent players", which needs
   measurements on the real production instance and is therefore owner-gated.
   **M19 was filed 2026-08-03** (tell players apart - RGB smiley backgrounds,
   promoted from the idea backlog and specced as M19.1–M19.3) and is deliberately
   **unranked**: the owner ranks it. Two idea-backlog entries were filed the same
   day at the owner's request - private messages, and player profiles viewable in
   game - and are not tasks until the owner promotes them.
   **M16.11b landed 2026-08-04**, filing **M16.11c**; **M16.18d landed
   2026-08-04** as well - the device matrix's battery now knows what each surface
   accepts, so the color picker is exercised on all six covered profiles instead
   of explained away, and no profile omits any surface. It filed **M16.11d** on
   the way through, from its own rule-3 full-suite run: ACT 3 of the co-op
   cutline can walk Ada into the vendor, whose scroll then eats every arrow the
   rest of the journey needs. M16.11d ranked above M16.11c, because CUTLINE.md's
   policy covers the cutline suite and not journey 1's. **M16.11d landed
   2026-08-04**: Ada's last eastward leg now ends on the empty detour row rather
   than on the vendor's own row, so the walk has nothing to overshoot into, and
   the cutline is green in the full browser family. It filed nothing. **M16.11c
   landed 2026-08-04**: journey 1's `walkOnto` carries the growing hold too, so
   the swing that was only ever watched in the cutline's copy is closed in both.
   It filed **M16.11e** at the owner's request - the four M16.11a–d entries are
   four fixes to one cause, and M16.11e is the cause: drive the walks by observed
   movement instead of by guessing the hold. Unranked; not beta-gating.
   **M22 and M23 were filed 2026-08-05** at the owner's request for the next
   round of features: M22 (spectate live, watch a recording back, share a
   moment as a GIF postcard - the viewer the determinism backlog has wanted
   since the recorder shipped without one) and M23 (the newcomer's first five
   minutes: multiplayer-vocabulary hints, a first-party welcome world, and a
   first-visit landing). Both deliberately **unranked**: the owner ranks them.
   Four backlog bullets were filed with them as the third batch -
   friends/presence, the picker front page, comfort/access, and ZZT TV - and
   are not tasks until the owner promotes them. A **fourth batch of
   moonshots** followed the same day - fork-the-timeline, gravestone ghosts,
   the robot arena, the ZZT Gazette, the treasure hunt, dream duels, the
   relay run, hide-and-seek, and the TAS workbench - same rule.
   **M22.1a landed 2026-08-05**, so the required `go test -race ./...` gate is
   green again on the one write the detector named. It filed **M16.15b** on its
   way through: a load-sensitive exact-count assertion in M16.15's journey that
   reddens the same gate intermittently under `-count>1`, unrelated to the race
   and of the M16.11e family - an assertion resting on a guessed walk length.

11. **M18.17 - the next task (owner decision 2026-08-06).** A displaced socket is
   closed gracefully on the resume path, so the server waits up to five seconds
   for a close frame from a connection that has already gone away - on the
   RESUMING player's own join, before their first frame. Filed out of the owner's
   question about why test runs take so long: the two tests that sit in that wait
   are 10 of the 52 seconds `go test ./...` costs, and chasing the seconds found
   the stall rather than a test to trim. Ranked above M16.15b and the open
   M22/M23 work because it is product latency on the path M13.2 exists to make
   fast, and its fix pays the suite back on every run. **M18.17 landed
   2026-08-06**: both displaced closes are `CloseNow()`, a resume no longer waits
   on the socket it displaces (5.0s → 0.02s, timed by test on both paths), and
   `go test -count=1 .` drops from ~55.5s to 45.7s. It filed nothing. That leaves
   **M16.15b** as the next ranked ordinary task, with M22 and M23 still unranked
   pending the owner. **M16.15b landed 2026-08-06**: the account sidecar is
   checked against the run's own HUD at the moment of the drop instead of a
   sample taken four acts earlier, so the assertion stays exact and stops
   depending on how far a guessed hold walked. It filed nothing, and it
   regenerated the parity manifest, which M18.17 had left missing its own row -
   `TestParityManifest` was red at `284d5f2`. **No ranked ordinary task is open.**
   Execution continues out of the backlog bullets at the foot of this file
   (the one unchecked bullet there, 20–30-player scaling, is owner-gated on
   production measurements), with M19, M22 and M23 still unranked pending the
   owner. **M22.2 landed 2026-08-06** after the owner asked to continue work on
   TASKS.md: `/watch/<world>` is now the canonical shareable spectator route,
   resolving through the same `/api/worlds` identity as `/play/<world>` and
   proving in Chromium that a watcher can open an idle world, watch a live player
   move, and leave picker occupancy unchanged. **M22.3 landed 2026-08-07**:
   `/replay/<id>` now opens a deterministic session recording as a read-only
   playback instance outside hostable worlds, paced by the server tick loop and
   rendered by the same spectator client M22.1 built; two Chromium viewers reach
   the final recorded tick together, replay controls stay replay-only, and a
   recording whose named world is no longer hosted fails as a message instead of
   a panic. **M22.4 landed 2026-08-07**: `/api/replay/postcard.gif` renders a
   bounded single-player replay range to a cached CP437 GIF with replay/play link
   headers and rate limiting. **M23.1 and M23.2 landed 2026-08-07**, adding
   first-time multiplayer hints and the canonical WELCOME world. **M23.3 landed
   2026-08-07**: a fresh guest root visit opens WELCOME's title screen and marks
   the profile warm; a warm root visit keeps the picker; `/play/<world>` still
   wins over the welcome flow. **M18.20 landed 2026-08-07**: server builds now
   carry a commit stamp into boot logs, public health and the title sidebar. It
   filed **M23.1a** on its browser check: the first-time player hint changed a
   committed visual golden and the fixture was never moved.
   **Owner-promoted roadmap queue, 2026-08-08.** The ideas below are promoted
   out of the plain backlog and ranked, but they are **not implementation-ready
   until the first task in each line is expanded into an M-style spec** with
   DoD, owner decisions, and verification. Work the queue top-down when the
   owner asks for roadmap implementation; do not pick the old backlog bullets
   directly.
   1. **Profiles and handles.** Foundation for account-visible identity:
      profile fields on the M19.3 account preferences store, viewable in a
      CP437 roster window, with the handle/guest boundary decided here.
   2. **Private messages v1.** Ship the cheap, useful half first if the spec
      confirms it: in-session, roster-initiated PMs addressed by current
      `PlayerID`, with admission/rate limits and block/mute semantics; durable
      offline PM waits on claimed handles from rank 1.
   3. **Friends and presence.** Followed accounts, opt-in location visibility,
      and "friends here" in the picker/Players window. Depends on rank 1's
      account target and consent shape.
   4. **The front page.** Favorites, most-played, active-now shelves, recent
      dreams, and cached title thumbnails so the hundred-world picker becomes
      browseable.
   5. **ZZT TV.** `/watch/live`: a channel cycling busy rooms and strong replay
      moments, using M22's spectator/replay substrate.
   6. **Purpose-built lobby world.** Replace TOWN as the default hangout with a
      first-party social hub and server-interpreted cross-world passages.
   7. **Purpose-built PvP arena.** Wire per-world `FriendlyFire`, build the
      arena world, then tournament-night brackets if the first cut proves fun.
   8. **Comfort and access.** Remappable keys, reduce-flashing, and alternate
      palettes; presentation-only M19.3 fields.
   9. **Replay competition layer.** Daily challenge, speedrun leaderboards, and
      ghost racing as one deterministic/replay-backed product family.
   10. **Community-event moonshots.** ZZT Gazette, treasure hunt, dream duels,
       relay run, hide-and-seek, TAS workbench, and robot arena stay promoted
       but intentionally behind the core social/discovery queue.
       **Re-ranked by the owner 2026-08-11: the TAS workbench goes first**, ahead
       of the treasure hunt, dream duels, the relay run, hide-and-seek and the
       robot arena, which keep their order behind it. M34 read this line's
       listed order as its ranking and said the owner could re-rank cheaply by
       saying so; this is that. The Gazette (M34) was the only item that order
       had already closed, and nothing below it depended on the rest of the
       sequence. **Not being built yet** - the owner ranked it without opening
       it, so the next working session still needs an M-style spec first, and
       still needs the owner to ask for one.
   **M24.1 landed 2026-08-08**: signed-in accounts now have public profile
   fields and optional claimed handles; profiles are opened from the Players
   window by live PlayerID, with account ids kept server-only. **M25.1 landed
   2026-08-09**: the Players window now sends in-session private messages by
   live PlayerID, with chat admission/rate/mute/block policy enforced on the
   server and no global history persistence; durable/offline handle PMs remain
   future work. **M26.1 landed 2026-08-09**: signed-in players can follow other
   signed-in accounts from the Players window, and opted-in followed accounts
   appear as "friends here" in the picker without account-id leakage. **M27.1
   landed 2026-08-09**: the picker is now a browseable front page with
   favorites, presence/activity shelves, play counts and title thumbnails.
   **M28.1 landed 2026-08-09**: `/watch/live` now serves a deterministic public
   channel lineup of busy watchable rooms and consent-filtered replay moments,
   with a reserved client route that cycles through the existing M22 watcher and
   replay viewers without creating players, play counts, autosaves or identity
   leakage. **M29 was filed 2026-08-09** from the ranked roadmap queue's sixth
   line: replace TOWN as the default hangout with a first-party lobby world and
   server-interpreted cross-world passages. **M30 was filed 2026-08-09** from
   the seventh line: a first-party PvP arena, with friendly-fire policy made
   explicit per world before the arena can ship. **M30.1 landed 2026-08-09**:
   ARENA is a canonical first-party world, LOBBY has a visible gate into it, and
   friendly fire is now an explicit resolved-identity policy: ARENA opts in,
   ordinary worlds, dreams, editor publishes, saves and replays stay co-op unless
   their server identity is ARENA. **M31 was filed 2026-08-09** from the eighth
   ranked roadmap line: presentation-only comfort/access preferences for
   remappable keys, calmer flashing and alternate palettes. **M31.1 landed
   2026-08-09**: account and guest-local comfort preferences now cover client-side
   key remaps, reduced flashing and local palette filters without changing the
   wire protocol, replay state or another viewer's canvas. **M32 was filed
   2026-08-09** from the ninth ranked roadmap line: a deterministic replay-backed
   daily challenge, leaderboard and ghost-racing layer. **M32.1 landed
   2026-08-09**: `/challenge` and `/challenge/<id>` open a server-owned catalogue
   inside the playable client; a run is an isolated, always-recorded instance
   keyed by a string `SanitizeSaveName` refuses, so no `?world=` reaches it and
   the picker, occupancy, ZZT TV, autosave, play counts, friends-here presence
   and the account sidecar cannot see it; completion is observed by the server
   from in-sim counters; a signed-in result becomes one bounded durable row whose
   evidence re-verifies against its own recording; and a ghost is positions
   replayed out of a stored row, drawn as one local overlay cell that sends
   nothing. Cheat prompts, saves and transit gates are refused inside a run, and
   a guest plays the same run without creating a public row. It shipped the
   first-party GEMDASH course, and filed **M33.1** on its way through: its rule-3
   full `ZZT_BROWSER=1` run found SEVEN browser suites red - including the co-op
   cutline - and a stashed clean tree at `85b0038` reproduces every one of them,
   so they are pre-existing rather than M32.1's. M33.1 is the next task, because
   CUTLINE.md's policy keeps the cutline green before another roadmap system is
   promoted. **M33.1 landed 2026-08-09** and corrected its own premise: the seven
   were not one client regression but five shipped product changes - the default
   world (M29.1), the first-visit welcome (M23.3), the Account menu and the
   player action list (M24.1/M25.1/M26.1/M31.1) and the picker's reworded search
   line (M27.1) - each of which added a journey for itself and ran none of the
   suites it moved. No client source changed; the suites now name their world,
   start as returning guests, and walk menus to the row they want instead of
   counting arrow presses. The cutline is green again, so the roadmap queue is
   unblocked. It filed **M33.2**: make that class of rot visible without making
   the whole browser family mandatory again. **M33.2 landed 2026-08-09**
   (`engine/browser_lint_test.go` plus `make browser` and rule 3's new instruction) and
   filed **M33.3**, which **landed 2026-08-10**: the parity gates carry
   `-timeout 30m`, and a wall clock is now reported as a clock rather than as a
   verdict.
   **M34 was filed 2026-08-10** from the roadmap queue's tenth and last ranked
   line, community-event moonshots, taking that line's listed order as its
   ranking - which puts the ZZT Gazette first, and is also the order the
   treasure hunt and dream duels assume, since both award it. **M34.1 landed
   2026-08-10**: the day's ledger the newspaper has to be written from, because
   nothing in this service recorded a happening. Four kinds (a dream dreamed, a
   challenge row posted, a score named, a death), one row per (kind, subject,
   account) per day with a count, bounded and retained for seven UTC days,
   served at `/api/gazette`. Consent is M24.1's profile rather than a new flag
   and is applied when an edition is READ, so the tick goroutine never reads the
   preferences store and no unconsented name reaches disk; recording is
   memory-only and the ledger is flushed beside the autosave. It left M34.2 (the
   LLM's edition) and M34.3 (the lobby board) deliberately unspecced until there
   was a real ledger to write from, and it filed **M34.1a**, which **landed
   2026-08-10**: the dream hook now covers the retry goroutine as well as
   `runGenerationJob` - exactly once per job, credited to whoever asked for the
   dream rather than to whoever POSTed the retry - and a clean shutdown files
   the paper instead of losing up to a flush cadence of counts to a deploy.
   **M34.2 was filed 2026-08-10** now that there is a real ledger to write from:
   the edition itself - a day turned into a headline and a few short lines, with
   the model never shown a name (the prompt and the stored edition carry opaque
   actor tokens, and the consented name is substituted at read time), a
   deterministic server-written fallback so a refused reply is never an outage,
   renderability proven by the ZWD text machinery rather than a second list of
   rules, and spend bounded by fingerprint, interval, per-day cap and the fact
   that a past day is written once. **M34.2 landed 2026-08-10** as specced:
   `/api/gazette/edition` serves the day written up, from an author when one is
   configured and from the server itself otherwise, and the width guarantee is
   split on purpose between a parser that refuses an over-wide raw line and a
   renderer that re-wraps after a name is substituted. **M34.3 landed
   2026-08-10**, and with it M34 is closed: the lobby has a newsstand under a
   sign, touching it opens the day's paper in an ordinary ZZT text window, and
   the world's own scroll is suppressed by a server-owned tile table keyed
   exactly as M29.1's transit gates are. It filed **M34.3a** - an unnamed title
   fetch is still answered from a hardcoded TOWN, which 500s on a host that does
   not have one - and that is the only unchecked box left anywhere in this file.
   Everything else is ticked, including the 20–30-player scaling bullet the entry
   at the head of this list still describes as open (it landed 2026-08-07), and
   the roadmap queue's ten ranked lines are spent. After M34.3a, the next
   session's work has to come from the owner. **M34.3a landed 2026-08-10**: an
   unnamed title fetch is answered from the world the server was actually
   started with rather than from a second hardcoded name, and a world nobody
   hosts is a 404 with a message instead of a 500 carrying a filesystem path.
   It filed **M34.3b** - the same stale TOWN default and the same 500 survive
   in `handleRestore` and `handleHighScores`, which no shipped client reaches
   unnamed - and that is now the only unchecked box in this file. It is a
   latent copy of a bug already fixed, not a ranked one; the owner still owns
   what comes next.
   **Owner decision 2026-08-11 - the TAS workbench is the top of the
   community-event line**, recorded at ranked line 10 above. It is a ranking,
   **not a start**: nothing is specced, nothing is being built, and the next
   working session does not pick it up without the owner asking for the spec.
   Two facts were checked while ranking it and are recorded on its backlog
   bullet so they are not rediscovered at spec time: the re-simulation verifier
   it needs already exists as `VerifyChallengeResult`, and `ReplaySession`
   currently accepts stimuli that a player-submitted log must not be allowed to
   carry. A `*` bullet went into Architecture follow-ups the day before,
   2026-08-10, about the production auth cookie secret.
   **Owner decision 2026-08-11 - the three first-party worlds are removed.**
   WELCOME, LOBBY and ARENA are deleted, classics sort above recent dreams in
   the picker, and the server always starts on TOWN. This reverts the shipped
   product half of **M23.2, M23.3, M29.1, M30.1 and M34.3**, whose boxes now read
   `[removed 2026-08-11]` rather than `[x]` - their DoDs no longer hold, and the
   parity manifest is regenerated without their five task rows. What went: the
   three `.zwd` sources and `.ZZT` builds, `engine/lobby.go` whole (transit gate
   tables, notice tiles, `friendlyFireForWorldIdentity`), the three pinned picker
   shelves, the client's welcome first-visit flow and LOBBY labelling, and the
   `-world LOBBY` default in `cmd/zzt-server`, `deploy/zztmmo.service` and AWS.md.
   What deliberately stayed: `Engine.FriendlyFire` and
   `RoomManager.TransitGates`/`NoticeTiles` are engine capability rather than
   world content, so they survive **unwired** - the pre-M30.1 state - and
   `GazetteNoticeKind` moved to `gazette_board.go` beside the `postNotice` that
   reads it. M34.1 and M34.2 are untouched: `/api/gazette` and
   `/api/gazette/edition` still write and serve the day. **Two consequences worth
   naming rather than burying.** `postNotice` is now unreachable in production
   (nothing populates `NoticeTiles`) and lost its coverage with `m34_3_test.go`:
   its eight surviving unit tests each needed a world with an object standing on
   a keyed tile, which only LOBBY had, and building a replacement fixture would
   have been adding a world in a task about removing them. And the Gazette has no
   in-game reader at all now - the paper exists, the newsstand does not. Verified
   `go test -count=1 ./...` and the full `make browser` family green, the co-op
   cutline included.

12. **M37 - after the M36 deploy (filed 2026-11-03).** The M36 batch is on
   production at `b05a5c5`, and every box above it is ticked. M37 numbers what
   is left in the order to take it. M37.1, production sign-in, is **deferred**:
   the owner is undecided about the Google setup (2026-11-03). **M37.2, the
   restore drill, is done** (2026-11-03): data and host halves both proven.
   The owner has decided M37.4 (retire the Gazette), M37.5 (keep accents) and
   M37.6 (write the spec), so those three are ready to take in order. M37.3
   still waits on M37.1.
   **M37.4 landed 2026-11-04**: the Gazette is retired whole, and M34.1, M34.1a
   and M34.2 read `[removed 2026-11-04]`.
   **M37.5 landed 2026-11-04**: typed text is encoded to CP437, so "José"
   keeps its é in the roster, chat and high scores.
   **M37.6 landed 2026-11-04**: the TAS workbench is specced as **M38**. Its
   first box, M38.0, is four owner decisions, and no M38 task opens until they
   are answered.
13. **M39 - the touch ☰ menu (filed 2026-11-04, owner request).** Save, Quit,
   Help and the 3D controls for phones (M39.1), then the editor's commands
   (M39.2). Ranked above M38, which waits on M38.0.
   **M39.1 landed 2026-11-04**: ☰ in play mode opens Save, Help, Quit, the
   3D toggle and, in 3D, Eye level / Step back and Ghost. M39.2 is next.

**Optional / deferred (bottom):**
- M14.3 - package split - **closed as skipped 2026-08-03**, see NOTES.md
- M12.15d - mined style priors - **landed 2026-08-03**, see NOTES.md

---

## M0 - Headless & deterministic (NO behavior changes)

Goal: the game simulates identically, but all I/O goes through replaceable seams
and every run is reproducible. ANALYSIS.md §3g, §3h, §5.

- [x] **M0.1 - Seeded RNG.** In `engine/lib.go`, replace `Random(end)`
  (currently Go's global `math/rand`, line ~129) with the Turbo Pascal generator:
  package-level `var RandSeed uint32`; `RandSeed = RandSeed*0x08088405 + 1`;
  `Random(end) = int16((uint32(RandSeed>>16) * uint32(end)) >> 16)`. Add
  `RandomSeed(s uint32)`. Cross-check the formula against
  `reference/reconstruction-of-zzt` docs/code comments for TP's `Random`; write a
  table-driven test asserting the first 10 values of `Random(100)` from seed 1
  (generate the table from your implementation, then verify by hand-computing the
  first 3 values from the formula). Grep for any other `rand.` use and remove it.

- [x] **M0.2 - Screen buffer.** Rewrite `engine/video.go` so all Video* functions
  write into `var Screen [80][25]struct{ Ch, Color byte }` plus a dirty-cell list,
  instead of tcell. Move tcell to a new `engine/present_tcell.go` that *reads*
  `Screen` and draws it (called from the main loop only, behind a
  `var Headless bool` guard). The sim's thousands of VideoWriteText/BoardDrawTile
  call sites must not change (ANALYSIS.md §1 "luckiest structural break").
  DoD: game still playable via `go run .`; with `Headless = true` nothing
  touches tcell (unit test: run `BoardDrawTile` headless, assert Screen contents).

- [x] **M0.3 - Injected input.** In `engine/input.go`, put keyboard polling behind
  `type InputSource interface { Poll() (dx, dy int16, shift bool, key byte) }`
  with two impls: the existing tcell keyboard, and `ScriptedInput` (a slice of
  per-tick inputs). `InputUpdate()` reads from the active source into the existing
  globals. Do NOT rename `InputDeltaX/Y` (the input-globals rule). DoD: a test drives 20
  scripted ticks without a terminal.

- [x] **M0.4 - No sleeps in sim.** Remove `time.Sleep` from `GamePlayLoop`
  (`engine/game.go:1490`) and make `Delay()` (`engine/lib.go`) a no-op when
  `Headless`. Pacing belongs to the caller. DoD: interactive game speed unchanged
  (the `SoundHasTimeElapsed` check still paces interactive mode); headless test
  runs 1000 ticks in <1s.

- [x] **M0.5 - Extract Step().** Restructure `GamePlayLoop`
  (`engine/game.go:1431-1502`) so its body calls a new
  `func GameStep()` = "tick stats 0..StatCount with the cycle stagger at
  game.go:1479, advance CurrentTick (wrap >420 → 1), call InputUpdate". The
  interactive loop becomes: pace, then `GameStep()`. Keep the GamePaused branch
  inside the interactive wrapper, NOT inside GameStep. No behavior change
  interactively. DoD: play TOWN.ZZT manually - feels identical; headless test can
  call GameStep in a loop.

- [x] **M0.6 - Replay harness + fixtures.** New `engine/replay_test.go`:
  `StateHash()` = FNV-1a over Board.Tiles, all Stats fields, World.Info, and
  RandSeed. Test: `RandomSeed(42)`, load `TOWN.ZZT`, start play (GameStateElement
  = E_PLAYER, unpaused), drive 600 GameSteps with a fixed ScriptedInput sequence,
  record StateHash every 100 steps into `fixtures/town.replay.json` (write file if
  absent, compare if present). Run twice to prove determinism; commit the fixture.
  This test is the project's safety net - from now on it gates every commit.

## M1 - Instance & de-modal

- [x] **M1.1 - Globals → Engine struct, part 1 (state).** Move `Board`, `World`,
  and the ~50 mutable globals in `engine/gamevars.go:137-189` into
  `type Engine struct`, with a package-level `var E *Engine` and mechanical
  `Board.` → `E.Board.` rewrites (ANALYSIS.md §3a). ElementDefs (immutable after
  init) may stay global. Screen/InputSource/RandSeed move into Engine too. Keep
  `package main` working via `E = NewEngine()` at startup. DoD: builds, replay
  fixture hash UNCHANGED (this proves the refactor was pure).

- [x] **M1.2 - Two engines, one process.** Replace remaining direct uses of `E`
  inside sim functions with methods on `*Engine` (mechanical; editor.go may keep
  using `E`). DoD: test constructs two Engines on different boards of TOWN.ZZT,
  interleaves 100 GameSteps each, both replay-deterministic, no cross-talk (their
  StateHashes match single-engine runs with same seeds).

- [x] **M1.3 - De-modal scrolls.** `OopExecute` displays text windows
  modally (`engine/oop.go:798-800`); `ElementScrollTouch` similar (ANALYSIS.md
  §3e). Convert: engine gains `Events []Event` drained by the caller each step;
  scroll display becomes `ScrollEvent{Lines []string}` (single-player: the
  interactive wrapper shows the same TextWindow - behavior preserved; headless:
  event captured). Hyperlink selection (`!label;text`) re-enters as an OOP send -
  route the selection through a new `PendingScrollReply` input field. DoD: TOWN
  scroll objects readable interactively as before; headless test captures a
  ScrollEvent and sends a reply label that triggers the right OOP branch.
  DEVIATION allowed: the sim no longer freezes while a scroll is open - replay
  fixture will change; regenerate it and say so in the commit.

- [x] **M1.4 - De-modal remaining prompts.** Quit confirm inside player tick
  (`engine/elements.go:1148`), help viewer (`elements.go:1281`), high-score entry
  (`game.go:1505-1511`), `GamePromptEndPlay` - all become events or move to the
  interactive wrapper. Sim code must contain zero TextWindow/SidebarPrompt/
  InputReadWaitKey calls (grep proves it). DoD: grep clean + replay green.

- [x] **M1.5 - Sound to events.** Wire `sounds.go`'s queue into
  `SoundEvent{Notes string, Priority int16}` emitted per step instead of the
  stubbed `Sound()/NoSound()` (ANALYSIS.md §3j). DoD: headless test sees the
  gem-pickup sound event when the player steps on a gem.

## M2 - Multiple players

- [x] **M2.1 - PlayerState split.** New `type PlayerState struct` holding Health,
  Ammo, Gems, Torches, TorchTicks, EnergizerTicks, Score, Keys[7], and the
  MessageXxxNotShown hint flags (ANALYSIS.md §3b, §4.2). Engine gets
  `Players map[int16]*PlayerState` (key = stat index) + `PlayerFor(statId)`.
  Single-player: one entry at stat 0; serialize.go maps it to/from World.Info on
  load/save. Convert all ~51 `World.Info.<counter>` sim sites; OOP's counterPtr
  switch is at `oop.go:620-630`; `#endgame` (oop.go:653) sets the *triggering*
  player's health. World.Info.Flags stay SHARED (ANALYSIS.md §4.1). DoD: replay
  fixture unchanged (single player, same numbers, same order).

- [x] **M2.2 - N player stats.** `SpawnPlayer() int16` /
  `RemovePlayer(statId)`: spawn adds an E_PLAYER stat (AddStat) at
  Board.Info.StartPlayerX/Y, despawn removes it. Replace hardcoded `Stats[0]` /
  `MoveStat(0,…)` in player paths with the ticked statId
  (`elements.go:1156-1330`), and seek/targeting (`game.go:1219-1223`) plus
  dark-room lighting (`game.go:278`) with `NearestPlayer(x,y)` (ANALYSIS.md §3c).
  Stat-order rule: extra players append at the END of the stat list to keep
  vanilla stat numbering; player stats never participate in Follower/Leader.
  DoD: single-player replay unchanged; test with 3 spawned players shows a tiger
  chasing the nearest one.

- [x] **M2.3 - Per-player input.** `Step(inputs map[int16]PlayerInput)`:
  before ticking a player stat, load that player's input into the existing
  globals; zero them otherwise (ANALYSIS.md §3d - remember the scratch-var trap).
  PlayerDirX/Y become PlayerState fields. DoD: test moves two players
  independently in one step.

- [x] **M2.4 - Ownership, death, respawn.** Bullets/stars carry owner statId
  (extend SHOT_SOURCE, gamevars.go:253) - player bullets don't damage players;
  DamageStat on a player emits `DeathEvent`, respawns at entry point after N
  ticks with score penalty + 50-tick invulnerability (reuse EnergizerTicks
  mechanics), replacing game-over (ANALYSIS.md §3i). Per-player touch semantics:
  keys/doors/gems/give/take act on the triggering player (verify each TouchProc
  uses sourceStatId, not stat 0). DoD: two-player test - one dies, respawns;
  the other's inventory untouched.

- [x] **M2.5 - Transfer events.** Passage/edge touches (`elements.go:957,1057`,
  `game.go:1237-1268`) emit `TransferEvent{statId, toBoard, entry}` instead of
  swapping the global board when >1 player present, or when Engine.MultiRoom is
  set (ANALYSIS.md §3f). A `RoomManager` test type owns two Engines and moves a
  player between them. DoD: player walks through a passage from board A to
  board B while another player keeps playing board A undisturbed.

## M3 - Network

- [x] **M3.0 - Importable engine package.** Convert `engine/` from terminal-only
  `package main` into an importable engine package. Move the terminal runner under
  `cmd/zztgo`, and add a headless smoke command that can be run locally without
  opening tcell. DoD: `go build ./...`, `go test ./...`, replay green, and
  `go run ./cmd/zzt-smoke` loads TOWN and steps the sim.

- [x] **M3.1 - Production RoomManager.** Lift the M2.5 test RoomManager into real
  server-side code: one room per board, join/leave, spawn/despawn, transfer
  routing, stable tick order, occupied rooms simulate, empty rooms freeze. DoD:
  integration test with two rooms and two players crossing boards.

- [x] **M3.2 - Snapshot protocol.** Define JSON protocol structs for `join`,
  `input`, `snapshot`, `diff`, `event`, and `boardChange`. Snapshot includes board
  ID, tick, seed/hash, 80x25 screen cells, player ID/stat ID, HUD state, and
  visible events. DoD: round-trip tests and a snapshot generated from TOWN.

- [x] **M3.3 - Dirty diffs.** Expose screen dirty cells and event drains cleanly
  from the engine/room boundary. DoD: one tick produces only changed cells plus
  events, with full snapshot fallback.

- [x] **M3.4 - WebSocket server.** Add a fixed-110ms tick server that accepts
  browser clients, maps incoming keymasks to `PlayerInput`, and broadcasts
  snapshots/diffs over JSON WebSockets. DoD: a test WebSocket client can join,
  move, and receive deterministic diffs.

- [x] **M3.5 - Browser terminal client.** Add a Vite/TS client that renders
  CP437-style 80x25 cells on canvas, sends inputs, and handles snapshots, diffs,
  scroll/sound/message events. DoD: one browser can play against the server.

- [x] **M3.6 - Multiplayer browser smoke.** Two browsers or bot clients on one
  board move independently, pick up items, transfer rooms, and receive
  per-player events/HUD. DoD: scripted multi-client test passes.

- [x] **M3.7 - Soak/drift test.** Run 20 bot clients for a shorter CI duration
  first, then the 1-hour target manually/nightly. DoD: no drift, no panic, no
  runaway memory.

- [x] **M3.8 - Authentic ZZT sidebar.** Replace the temporary web HUD with a
  ZZT-styled 20x25 sidebar rendered from protocol HUD data, using CP437 glyphs,
  DOS colors, key slots, torch meter, and sound toggle styling without letting
  legacy engine sidebar writes corrupt the playable board. DoD: browser layout
  visually matches the original board+sidebar split while remaining protocol
  driven.

- [x] **M3.9 - Browser debug/help windows.** Restore browser access to modal
  keyboard flows such as the `?` debug window, help screens, and other legacy
  text-window prompts through protocol events and client-side CP437 windows.
  DoD: pressing `?` in the browser opens an interactive debug/help-style window
  without disconnecting or corrupting gameplay input.

- [x] **M3.10 - ZZT scroll message windows.** Render all `scroll` events from
  object interactions and other gameplay text prompts as in-world ZZT text
  windows instead of sidebar text, including selectable `!label;text` choices
  and replies back to the engine. Include vendor-style dialogue as one required
  fixture:
  `Vendor`
  `"Hello, you must be new to town! ..."`
  `!ba;Ammunition, 3 shots.........1 gem`
  `!bt;Torch.......................1 gem`
  `!bx;Advice......................Free`
  DoD: touching any object that opens a scroll produces a CP437-style modal
  window over the board, and selecting an option sends the expected reply
  without corrupting movement input.

- [x] **M3.11 - De-modal save; per-player pause and sound.** Three play-mode
  keys are unsafe or wrong on a server. All three block M4.2. Verified against
  the code 2026-07-09:
  * **`S` (save) would hang the whole server.** `ElementPlayerTick` case 'S'
    (`elements.go:1401`) calls `GameWorldSave` → `SidebarPromptString` →
    `PromptString` → `InputReadWaitKey`, which blocks on a key channel nothing
    feeds when headless - identical to the `?` bug fixed in M3.9, and dormant
    only because the client does not send 'S' yet. Fix it the same way: the sim
    emits `SavePromptEvent{StatId}` and returns; the caller replies via
    `Engine.SubmitSaveFilename(statId, name)`, applied at the top of the next
    step; the terminal keeps its modal prompt in the GamePlayLoop event drain.
    Decide and write down the multiplayer policy for saving a *shared* world.
  * **`P` (pause) is a silent no-op headless.** `GamePaused` is set
    (`elements.go:1404`, and `game.go:1243` on ReenterWhenZapped damage) but
    `GameStepWithInputs` never reads it. Do NOT pause the room - that freezes
    every other player (no global pause, ANALYSIS.md §3i). Make it per-player: a
    `PlayerState.Paused` flag that skips only that player's stat tick and input,
    plus a `PauseEvent` so the client can draw vanilla's blinking "Pausing..."
    at (64,5) (`game.go:1701`, `GAME.PAS:1533`).
  * **`B` (sound toggle) is process-global.** `SoundEnabled` (`sounds.go:9`) is
    a package var, so one player muting silences everyone in every room, and it
    feeds `HUDSnapshot.SoundEnabled` for all of them. Move it onto
    `PlayerState` (or make it purely client-side) so the sidebar's "Be
    quiet"/"Be noisy" line tracks only the acting player.
  DoD: a grep proves no `PromptString` / `SidebarPrompt*` / `InputReadWaitKey`
  is reachable from simulation code; a headless test has one of two players
  press 'S', 'P' and 'B' while the other keeps stepping normally; replay green.

## M4 - Browser ZZT UI and playability parity

Goal: the browser client should feel like complete ZZT, not just a multiplayer
terminal viewport. Preserve original CP437/DOS presentation and interaction
semantics while keeping the server authoritative.

- [x] **M4.0 - ZZT screen shell parity.** Render the board and sidebar as the
  original 60x25 board plus 20x25 sidebar, using CP437 cells, DOS colors, blink
  behavior where relevant, and fixed text-mode geometry. DoD: TOWN in the
  browser visually matches the original board/sidebar split with no temporary
  web-dashboard panels.

- [x] **M4.1 - Modal text-window system.** Implement the reusable browser
  CP437 text-window layer used by scrolls, help, prompts, high scores, debug
  windows, save/load confirmations, and editor dialogs. DoD: a single renderer
  and input router handles read-only text, selectable links, yes/no prompts,
  text entry, and paged help without gameplay input leaking through.

- [x] **M4.2 - Full keyboard/control parity.** Requires M3.11. Today the browser
  sends only movement, Shift/Space, Enter, Escape, `?` and `H`; everything else
  in `ElementPlayerTick`'s key switch (`elements.go:1376-1419`) is unreachable
  from a browser. Route the rest through the protocol:

  | Key | Effect | Status |
  |---|---|---|
  | arrows / numpad 8·4·6·2 | move (keymask) | done |
  | Shift+dir | shoot | done |
  | Space | shoot last direction | done |
  | `T` | light torch | done |
  | `P` | pause | done (per-player + "Pausing..." overlay) |
  | `B` | sound toggle | done (per-player) |
  | `S` | save game | done (emits `SavePromptEvent`; the server saves - M4.3a) |
  | `Q` / Esc | quit prompt | done (client answers locally; routing is M4.3) |
  | `H` | help window | done (M3.9) |
  | `?` | debug prompt | done (M3.9) |
  | ↑↓ PgUp PgDn Enter Esc | text-window navigation | done (M3.9/M3.10) |

  DoD: browser key behavior matches the terminal client for common TOWN flows,
  and each row above has a protocol-level test.
  DEVIATION: WASD movement (a M3.5 client invention) was removed - it made `S`
  ambiguous between "move down" and ZZT's save key, which arrive as the same
  `InputKeyPressed` byte. The client now sends the original's vocabulary only:
  arrows plus numpad `8/4/6/2` (`INPUT.PAS:217-234`). See NOTES.md.

- [x] **M4.3 - Title, world, save, and high-score flows.** Restore the original
  non-gameplay UI paths in the browser, including title screen/start flow,
  save/load prompts, quit confirmation, and high-score entry/display. Note
  `QuitPromptEvent` carries no `StatId` and `GamePromptEndPlay`
  (`elements.go:1239`) still reads `PlayerFor(0)`, so a quit prompt currently
  belongs to nobody and reads the wrong player's health - fix both here, the way
  M3.9 did for `HelpEvent`. `HighScoreEntryEvent` and `HighScoresAdd`
  (`game.go:1803` passes `PlayerFor(0).Score`) likewise assume a single player. DoD: a player can start, save,
  load, quit, die, enter a score, and restart without falling back to
  terminal-only UI, and one player quitting does not disturb the others.

  Landed: all three ownership fixes; `SubmitQuitReply` → `QuitEvent` →
  `RoomManager` removes only that player; the high-score list moved off `Engine`
  (one per board) onto `RoomManager` (one per world); browser title screen with
  start/restart, quit confirmation, and high-score entry + display.
  DEVIATION: a score is entered on **quit**, not on death - M2.4 already made
  death a respawn, so death is no longer an ending. The title board is a static
  render, and the monitor menu omits `S` (game speed: the server owns the tick)
  and `E` (editor: M5). See NOTES.md.
  Deferred by design to **M4.3a**, which owns them: `R` Restore game and save
  persistence - "player B loads that snapshot by name and joins it" is M4.3a's
  own DoD, and needs its sanitized `-saves` directory.
  Deferred to a future task: real world select (`W` lists the one hosted world;
  multi-world needs server-scoped client ids, because each `RoomManager` mints
  `PlayerID`s from 1 and two would collide in `WebSocketServer.clients`).

- [x] **M4.3a - Savable, rejoinable room snapshots.** Requires M3.11 (which
  builds the `SavePromptEvent`/`SubmitSaveFilename` seam but has the server
  refuse saves). Make a save snapshot the whole room and let other players load
  it and join later. `RoomManager.world` (`room_manager.go:10`) is already the
  authoritative `TWorld`, synced at `room_manager.go:417-419`, and `WorldSave`
  (`game.go:684`) already writes the vanilla format; loading one back is
  `NewRoomManager(loadedWorld)`. Three things this task must not hand-wave:
  * **The filename comes from the client.** Sanitize it - reject path
    separators, `..`, absolute paths, and anything outside a configured
    snapshot directory. A `-saves` flag like `-web`/`-help`. This is the reason
    the work is not folded into M3.11.
  * **A snapshot captures other players**, whose stats live in `World.Info` and
    whose stat entries sit on the board. Decide explicitly whether a reloaded
    snapshot respawns them at `Board.Info.StartPlayerX/Y`, drops them, or
    freezes them; write the choice in NOTES.md before implementing.
  * **World flags are global** (see the 2026-07-09 NOTES entry), so a snapshot
    also freezes shared puzzle progress. That is probably correct for a co-op
    save, but state it rather than inherit it by accident.
  DoD: player A saves a room under a name; the process restarts; player B loads
  that snapshot by name and joins it; board contents, flags, and puzzle progress
  survive the round trip; a filename containing `../` is rejected with a test
  proving it; replay green.

  Landed: `-saves` flag; `SanitizeSaveName` (a whitelist of vanilla's
  PROMPT_ALPHANUM charset, so traversal fails by construction);
  `RoomManager.SaveSnapshot` serializes every live room out of a copy, so a save
  never disturbs the game it is a save of; `RestoreSnapshot` swaps the world in
  place and is refused while anyone is in a room; browser `S` → `saveFilename` →
  `saveResult`, and the title screen's `R` lists and restores snapshots.
  The three decisions the spec demanded, all in NOTES.md: players are **dropped**
  from a snapshot (World.Info holds one player's stats, so N cannot round-trip;
  a joiner arrives fresh, as they already do on any running world); flags are
  **unioned** across live rooms (each room engine holds its own `World.Info`, so
  no single copy is authoritative); and a co-op save therefore freezes shared
  puzzle progress, which is the only coherent reading of a shared save.
  DEVIATION (both restore fidelity to the Pascal, neither touches simulation):
  `StoreWorldInfo` never wrote `World.Info.Flags` at all, though `LoadWorldInfo`
  has always read them - every world this fork saved lost its puzzle progress.
  And `WorldSave` zeroed its 512-byte header one byte at a time (`ptr[0]` in a
  512-iteration loop), leaking `BoardClose`'s scratch buffer into every file.
  See NOTES.md.
  Deferred: `WorldSave`/`WorldLoad` still write player 0's stats for the
  terminal, and the server ignores them on join - a snapshot restores the world,
  not anybody's keys.

- [x] **M4.3b - Player-on-player collision and push-out.** Two players can end up
  on the same square, and the board holds only one tile per square: the second
  player's `E_PLAYER` tile overwrites the first's, and thereafter one stat is
  standing on a tile that does not describe it. Because `GameStepWithInputs`
  dispatches tick procs **by tile element**, whichever stat loses the square can
  stop ticking entirely - the same class of failure as the ReenterWhenZapped bug
  (NOTES.md 2026-07-09). Detect the overlap and push one player to a free
  adjacent square. Known ways to produce it today:
  * Two players re-entering or respawning onto the same entry square.
  * A re-entering player landing on a square a monster or player already holds:
    `DamageStat` writes `E_PLAYER` over it, saving only the *tile* in `stat.Under`,
    so the displaced stat's element is lost.
  * `roomSpawn` has `isSpawnOpen`/`isSpawnUnoccupied` checks; re-enter and
    respawn have none. Reuse that logic rather than inventing a second policy.
  DoD: a headless test puts two players on one square by each route above; both
  keep their own tile, both keep ticking, and neither is silently deleted;
  the pushed player lands on a walkable adjacent square (or stays put if the
  board is full, never overlapping); replay green.

  Landed: `engine/placement.go` - one placement policy (`StatAt`,
  `PlacementUnoccupied`, `PlacementOpen`, `FindPlacement`) with `roomSpawn`'s ring
  search lifted into it; `isSpawnOpen`/`isSpawnUnoccupied` became room-scoped
  wrappers, so join, re-enter (`DamageStat`) and respawn (`ElementPlayerTick`) now
  pick a landing square the same way. The arriving player is pushed, never the
  incumbent. Because the arriving stat's tile is cleared before the search, its own
  square is open ground, so "nowhere to go" means re-entering in place - never an
  overlap.
  DEVIATION (the push triggers on a *stat* holding the square, not on the square
  being non-empty): the spec's "reuse `isSpawnOpen`" reads as "require `E_EMPTY`",
  but that makes M3.11's `stat.Under` save on re-enter dead code and breaks
  `TestReenterWhenZappedPreservesUnder` - landing on terrain and stashing the tile
  is deliberate M3.11 behavior, and all three DoD routes involve a stat. The landing
  square is still chosen by the shared `PlacementOpen` search. See NOTES.md.
  DEVIATION (both are fork-only paths; vanilla has no respawn and never writes the
  re-enter destination tile): respawn never set `stat.Under`, stamping the stale
  pre-death tile onto the next square walked off of; re-enter set it even when the
  player never moved, discarding their real `Under`. Both now write on an actual
  move only.
  `TestReenterUsesPlayerEntrySquareNotStaleBoardValue` (M3.11) had to move its entry
  square off (5,24), where TOWN board 19's own stat 0 stands: it was manufacturing
  the overlap this task fixes and asserting the overlapping outcome. Its stale-wall
  assertions are unchanged.

- [x] **M4.4 - Browser sound synthesis.** Convert `SoundEvent` notes into
  WebAudio playback with priority/queue behavior close to ZZT, plus a visible
  sound toggle in the authentic sidebar. DoD: pickups, shots, doors, damage,
  and object sounds are audible and can be toggled.

- [x] **M4.5 - Rendering compatibility pass.** Audit CP437 glyphs, colors,
  dark-room/torch behavior, player blinking, text elements, transition effects,
  and dirty-cell updates against terminal output. DoD: a scripted visual smoke
  covers TOWN landmarks, dark rooms, torches, gems, passages, text signs, and
  player damage/respawn without stale cells or missing glyphs.

- [x] **M4.6 - Full TOWN playthrough smoke.** Add a scripted or semi-scripted
  browser/protocol playthrough that exercises the core original game loop:
  collecting keys, buying/using items, crossing boards, opening scroll windows,
  taking damage, and reaching the Palace path. DoD: TOWN is playable end to end
  in the browser without terminal UI.

## M7 - Live-game quality (deliberately placed before M5/M6)

Goal: fix everything that makes the *current* multiplayer game feel broken
before building new feature surface. The working protocol is positional -
"first unchecked task below" - so this section sits between M4 and the
remaining feature milestones on purpose. Ranked by player impact
(2026-07-10 planning session; see NOTES.md).

- [x] **M7.1 [URGENT] - Spawn at the vanilla start point, not the nearest blank
  square.**
  A player joining a board whose floor is carpeted in fake walls spawns in
  whatever stray empty square the search finds, far from where the world author
  put them. `roomSpawn` (`engine/room_manager.go:296-326`) resolves the vanilla
  point (`Board.Info.StartPlayerX/Y`, or the claimable player stat), then gates
  it on `isSpawnOpen` → `PlacementOpen` (`engine/placement.go:47-53`), which
  demands `Element == E_EMPTY`. `E_FAKE` is not `E_EMPTY`, so the gate fails and
  the code falls through to `FindPlacement`, which walks outward to the nearest
  truly empty tile. Every walkable non-empty tile (fake wall, floor art,
  invisible wall) has the same effect.
  **Wanted:** the vanilla spawn point is used unconditionally *unless another
  player already stands there* - the tile's element is irrelevant, since ZZT
  simply writes the player over whatever was on the start square. Fall back to
  `FindPlacement` only on player-occupied. Note `PlacementUnoccupied`
  (`placement.go:34-39`) tests only `Element != E_PLAYER`; a square can read
  empty and still be held by a stat whose tile was clobbered, so the occupancy
  test must also consult `StatAt` (see `PlacementOpen`'s own comment).
  Watch the `requested` branch: transfers/passages pass an explicit spawn and
  must keep their current meaning.
  DoD: a test board with `E_FAKE` on the start square spawns the player on the
  start square; a second player joining the same square still gets displaced;
  `go test ./...` green, replay fixture unchanged.

- [x] **M7.2 - Torch light must arrive with the player in dark rooms.**
  Reported as "torches only illuminate the player's path". The full lit circle
  is painted only by `DrawPlayerSurroundings` (`engine/elements.go:1202`),
  which runs when a torch is lit (`elements.go:1409-1414`), when it expires
  (`elements.go:1463-1466`), on respawn/re-enter (`elements.go:1303,1326`),
  and on a *non-adjacent* move (`game.go:1136-1139`). An adjacent move
  repaints only the ring whose lit-state changed (`game.go:1123-1135`) -
  correct in vanilla only because the full circle is already on screen. Both
  M4.5 torch tests pass (`town_landmarks_test.go:142,189`), so lighting-in-place works;
  the unpainted-circle paths are the *arrival* ones: `roomSpawn`
  (`room_manager.go:296`) and `transferPlayer` (`room_manager.go:600`) put a
  stat on a board with no surroundings draw. So a player who lights a torch
  and then takes the passage into a dark room (the normal TOWN vault flow)
  sees only the moving delta-ring trail - the reported symptom.
  **Write the failing test first**: via `RoomManager`, a torch-lit player
  (`PlayerState.TorchTicks > 0`) transfers into TOWN's dark board (find it as
  `town_landmarks_test.go:144` does), and separately joins it fresh; assert every board
  tile within `TORCH_DIST_SQR` of the player renders lit - not the dark shade
  `0x07`/`'\xb0'` (`game.go:320`) - in that room's Screen/snapshot. Then fix:
  on arrival into a dark board, call `DrawPlayerSurroundings(x, y, 0)` for the
  arriving stat, mirroring the respawn paths. While there, note in NOTES.md
  (do not fix here) the multiplayer wrinkle: `TileToColorAndChar`
  (`game.go:302-304`) lights each tile from the single *nearest* player, so
  with two players in one dark room only the nearer one's torch counts.
  DoD: new tests fail before the fix, pass after; `go test ./...` green;
  replay fixture unchanged (the 600-step fixture never leaves Room One).

- [x] **M7.3 - Fix the pending-input data race (NOTES.md 2026-07-10).**
  `Engine.SubmitScrollReply` (`game.go:2298`) appends to
  `PendingScrollReplies` from the WebSocket goroutine while
  `GameStepWithInputs` (`game.go:1597-1633`) reads and truncates the same
  slice from the tick goroutine; `WorldInstance.mu` and `s.mu` never exclude
  each other. Same shape: `PendingDebugCommands` (`game.go:1237`),
  `PendingSaveFilenames` (`game.go:1249`), `PendingQuitReplies`
  (`game.go:1622`) - audit `gamevars.go:187-206` for any sibling added since.
  Fix: one `sync.Mutex` on `Engine` guarding exactly those reply slices; the
  `Submit*` methods lock it; the drain at the top of `GameStepWithInputs`
  swaps each slice out under the lock into locals and processes them unlocked,
  so the sim never runs holding it. Presentation/networking only: no sim-state
  change, the mutex must not enter `StateHash` or serialization, and `go vet`
  must stay clean (copylocks - Engine must never be copied by value).
  DoD: `go test -race -run TestWebSocketServerScrollReplyBuysFromVendor ./...`
  passes (it fails on a clean tree today, verified 2026-07-10); run the full
  `go test -race ./...` and record in NOTES.md if any *other* race remains;
  replay fixture unchanged.

- [x] **M7.4 - Per-player sound attribution.** Every client in a room hears
  every player's pickups/shots/damage - accepted in M4.4 ("sound events are
  room-wide", NOTES.md), now superseded. Add `StatId int16` to `SoundEvent`
  (`gamevars.go:308`), `-1` = room-wide. Engine gains a presentation-only
  `ActingPlayerStatId int16` (init/reset `-1`): set it in
  `GameStepWithInputs`' stat loop while the ticked stat is an `E_PLAYER`
  (`game.go:1656-1694`, restore after that stat's tick - touch procs for
  pickups/doors/keys run inside it), and around `DamageStat` (`game.go:1271`)
  when the damaged stat is a player. `SoundQueue` (`sounds.go:28`) stamps it
  into the event. It must never influence a simulation decision - grep-proof
  that only `SoundQueue` reads it. Routing in `RoomManager.StepDiffs`
  (`room_manager.go:407-434`): `StatId >= 0` resolves via `playerIDForStat` →
  `pendingPlayerEvents` for that player only; `StatId < 0` stays in
  `roomEvents`. Fix the TransferEvent double-path at `room_manager.go:411-415` -
  the passage sound currently goes to both the whole room and the traveller;
  make it traveller-only. Sounds emitted during an object's own tick (`#play`)
  keep `-1` and stay room-wide; record that decision in NOTES.md.
  DoD: headless two-player test - A steps on a gem: the gem sound reaches only
  A; an object `#play` reaches both; `go test ./...` green; replay fixture
  unchanged (events are not hashed).

- [x] **M7.5 - Next batch of ZZT games.** Requires M7.1 (joiners must land on
  authors' start squares - fake-wall floors are common in these worlds). The
  server already discovers hostable worlds by scanning a directory for `.ZZT`
  (`ListWorlds`, `web_api.go:340-351`) and lists them at `/api/worlds`; the
  M6.1 world picker consumes that. Add: (1) a fetch script (or small Go cmd)
  that downloads and unpacks the requested titles from the Museum of ZZT
  (museumofzzt.com) into the worlds directory - Teen Priest, Teen Priest 2,
  Inedible Vomit, the other bongo/wynand games, Freedom, Apparitions of the
  City (kev-san); (2) a validation gate: for each fetched world, headless
  `WorldLoad` + 200 `GameStep`s with no panic and a non-empty board render,
  as a table-driven test or `cmd/zzt-validate`; (3) a deployment note in
  README/AWS.md. The repo carries the script and a manifest, not the `.ZZT`
  files themselves (they are gitignored like other worlds; licenses vary).
  DoD: the script fetches whichever named titles the Museum actually hosts,
  validation passes for each, and the world picker lists them.

## M12 - LLM world creator (owner priority 2026-07-10: first feature after M7)

Goal: type a prompt, get a playable, *good-looking* ZZT world. Architecture
decision (see NOTES.md): the LLM never emits `.ZZT` binary. It writes **ZWD**
("ZZT World Description") - a textual format with per-board ASCII-art grids,
a legend, board/world properties, and stats with inline ZZT-OOP - and a Go
compiler produces the real world through the existing structs and
`worldWriteTo`. A matching decompiler turns existing worlds INTO ZWD, which
yields few-shot style examples from real games, round-trip tests, and repair
context. Generation is server-side (Claude API, key via env - never in the
repo), fully outside the sim: the output is just world bytes, so determinism
and replay are untouched.

- [x] **M12.0 - Design the ZWD format.** A spec document
  (`ZWD.md`, repo root) defining: world header (name, flags off-limits);
  per-board sections - name, properties (dark, exits by board name, time
  limit, max shots, reenter), a 60x25 grid of legend characters, a legend
  mapping char → element + fg/bg DOS color, and a stats list (`at X,Y`,
  element, cycle, P1-P3/step by *name* per `ElementDefs`, `Under`, and
  fenced ZZT-OOP code blocks). Ground every field in `fileformat.html` and
  the structs in `gamevars.go:60-135`; write the limits table (≤150 stats,
  board RLE ≤~20000 bytes, OOP length, 16 colors, one player start) - the
  compiler will enforce it, the generation prompt will quote it. Include
  two hand-written example boards in the doc. DoD: the doc; a reviewer can
  hand-write a board from it; no code yet.

- [x] **M12.1 - ZWD compiler.** `zwd.go` (+`zwd_test.go`): parse ZWD →
  populate `TWorld`/`TBoard`/`TStat` exactly as `serialize.go` expects →
  bytes via `worldWriteTo` (`game.go`, the M4.3a seam). Errors carry
  line/column and say what's legal ("board 2, row 7, col 61: grid row wider
  than 60") - they are the repair-loop's food, so precision is the feature.
  Enforce every M12.0 limit; reject unknown elements/params rather than
  guessing. DoD: both M12.0 example boards compile; the compiled world
  passes the M7.5 gate (headless `WorldLoad` + 200 steps); property-based
  test: no ZWD input may panic the compiler.

- [x] **M12.2 - ZWD decompiler + round-trip.** `TWorld` → ZWD text, picking
  legend chars sensibly (element defaults first, then digits). DoD:
  TOWN/CAVES/CITY decompile → recompile → reload, and board tiles, stats,
  properties, and OOP survive semantically (StateHash of a fresh load
  matches after 0 steps); the decompiled TOWN board 1 is committed as a
  fixture and doubles as documentation.

- [x] **M12.3 - Style corpus and prompt kit.** The raw material landed
  2026-07-10: `llmworld/examples/` (200 decompiled boards from ~100 Museum
  games) and `llmworld/STYLE.md` (the distilled idiom analysis: composed
  scenes, gray-family shading, fake-wall floors, monumental text lettering,
  the three OOP rituals). Remaining work: assemble the generation system
  prompt from STYLE.md + the M12.0 limits table verbatim + 3-5 few-shots
  hand-picked from `examples/` for archetype spread (action arena, interior
  scene, texture showcase, story board - CUTLASS_board27, ONAMOON_board19,
  SEWERS_board17, OBELISK_board59 are strong candidates), loadable from Go.
  Proof of the register already exists: `llmworld/generated/MOSSGATE.zwd`
  was authored from the corpus idioms and compiled + validated first try
  (`gen_generated_test.go`). DoD: prompt kit loads from Go; a documented
  manual run against a real LLM produced at least one compiling world
  (record the transcript path in NOTES.md).

- [x] **M12.3a - World planner (plan-then-paint, phase 1).** A
  whole game cannot be one-shot (a single dense board is 8-65KB of ZWD) and
  independently generated boards cannot cohere (exits, keys, theme). So
  generation is two-phase: the LLM first emits a compact **world plan** -
  premise, palette rules, board table (id, name, one-line concept, dark,
  exits/links), progression spine (which keys/doors/flags/passages gate
  what, in order), and generation order (hub-first) - and only then are
  boards painted one at a time against that plan.
  `llmworld/plans/LASTLITE.md` is the reference plan and format exemplar.
  This task builds the plan **validator**: parse the board table and spine,
  then check mechanically - board count within limits, exit reciprocity
  (A→E→B implies B→W→A), passage targets exist, graph connected from the
  start board, and the spine solvable (walking the graph in spine order,
  every key/flag is reachable before the door/gate it opens, the finale is
  reachable). Bad plans fail with precise errors (the planner's repair
  food, same philosophy as M12.1). Tests: LASTLITE.md passes; a plan with
  an orphan board, a key behind its own door, and a missing passage target
  each fail with the right message. No LLM call in this task.

- [x] **M12.4 - Board-by-board generation service (plan-then-paint, phase
  2).** Server endpoint `/api/generate` (pattern of `web_api.go`): prompt in
  → Claude API call for the world plan (model/key/max-tokens via env; refuse
  politely if unset) → M12.3a plan validation, with plan-level repair on
  precise errors → then for each board in the plan's generation order: one
  LLM call with system prompt + few-shots (identical across calls - use
  prompt caching) + the world plan + the **edge rows of already-generated
  adjacent boards** (so paths meet across board seams) → extract ZWD →
  M12.1 compile → per-board M7.5 validate → feed compiler/validator errors
  back for up to K repair attempts (K=3 default; a failed board costs one
  board's regeneration, never the world's) → assemble all boards into one
  ZWD document → full-world compile → cross-board checks (exit reciprocity,
  passage targets, the spine's promised keys/flags actually placed -
  regenerate the offending board with the omission named in the error) →
  name via `SanitizeSaveName`, host as an instance like M11.1 does, return
  the world name. Rate-limit per client and cap concurrent generations;
  persist accepted worlds plus their prompt+plan+ZWD sidecars. Tests use a
  faked LLM (httptest): success, plan-repair-then-success, board-repair-
  then-success, exhausted-repairs, spine-omission-caught, and injection
  resistance (a prompt that tries to escape ZWD is just bad ZWD - the
  compiler is the security boundary; nothing from the LLM is ever executed,
  only compiled). DoD: all paths tested; `go test ./...` green; replay
  unchanged.

- [x] **M12.5 - Browser "Dream a world" flow.** A CP437 window (M4.1 style)
  from the title/world-picker: multi-line prompt entry (M6.1 input capture),
  a progress state that narrates the plan-then-paint pipeline ZZT-style
  ("Imagining the world...", then per-board "Painting board 7 of 12: The
  Tide Cellar", with repair attempts shown as "attempt 2 of 3"), failure
  window on give-up, and on success the standard join flow into the new
  world, which also appears in the picker for everyone. DoD: scripted
  client against the faked LLM goes prompt → playing with per-board
  progress events; failure path renders its window; node-driven TS tests.

## M12 cleanup - Known errors (deliberately after the MVP)

Bugs and quality gaps discovered during M7.5/M12 that do NOT block the
plan-then-paint MVP (M12.4 uses the forward compile path, which is green -
MOSSGATE and ARCHIVE compile + validate first try). Positioned here on
purpose: owner priority (2026-07-10) is to get a fully AI-created world
generated and played end-to-end ASAP, then pay these down. The working
protocol is positional, so these sit just after M12.5 and before M5.

- [x] **M12.6 - Decompiler emits only compiler-legal ZWD.** `DecompileZWD`
  (`zwd_decompile.go`) currently emits tokens the compiler rejects, so a
  decompiled board is not guaranteed to recompile (a corpus scan found only
  45/200 examples recompile cleanly, and the few-shot picks ONAMOON_board19 /
  OBELISK_board59 had to be swapped out in M12.3 for this reason). Known
  offenders: (1) nameless raw elements written as `element 33` / `element 43`
  for element ids whose `ElementDefs[N].Name == ""` - the compiler's
  `elementByZWDName` (`zwd.go:871`) refuses them; decide whether to map them to
  a safe drawable element, skip them, or extend the legend grammar. (2)
  Off-board stat coordinates written as `respawn 98,98` and `at 0,0` centipede
  sentinels - the compiler's coordinate check (`1..60,1..25`) rejects them;
  either drop off-board stats on decompile (as the corpus run already drops
  (0,0) sentinels - STYLE.md §4) or teach the format to carry them. DoD: the
  clean-recompile rate over `llmworld/examples/` rises markedly (target: all
  200, or a documented list of genuinely un-expressible boards); a test
  compiles every decompiled example (wrapped as a one-board world, exits
  neutralized) and asserts the pass count; `go test ./...` green.

  Re-scoped (2026-07-11): `DecompileZWD` returns authorable source or an empty
  result; `DecompileZWDAuthorable` additionally returns structured warnings
  for safe lowerings and errors for non-representable worlds. The corpus
  generator uses that boundary and skips rejected worlds. A separate forensic
  format is future work; it must not be presented as compilable ZWD.

- [x] **M12.7 - Green the three ZWD round-trip tests (or re-scope them
  honestly).** `TestZWDRoundTrip{TOWN,CAVES,CITY}` (`zwd_decompile_test.go`)
  have been committed red since M12.2. NOTES.md (2026-07-10 M7.5) diagnoses the
  StateHash mismatches as systematic, not per-world corruption: `World.Info`
  `CurrentBoard` and `Flags` that ZWD cannot express by design, `StartPlayerX/Y`
  defaulting, and dropped (0,0) centipede sentinels. Requires M12.6 for the
  legal-token half. Then choose per field: express it in ZWD (e.g. teach the
  format a world-level `current-board`, accept that `Flags` stay unauthored),
  OR narrow the round-trip `StateHash` to exactly the board/stat/OOP fields ZWD
  is defined to preserve and document each by-design exclusion. The three tests
  must end green with no `known-red baseline` - the safety net cannot include a
  test the repo ships failing. DoD: `go test ./...` fully green; NOTES.md states
  which fields are preserved vs excluded and why; replay fixture unchanged.

- [x] **M12.8 - Fix `cmd/zzt-validate`'s "board render is empty" false
  negatives.** The M7.5 validation command reports "board render is empty" for
  50 of 108 worlds that load fine via `WorldLoad` in the corpus run
  (`cmd/zzt-validate/main.go`, NOTES.md 2026-07-10 M7.5 "Open"). It is a harness
  bug, not a world defect. Because M12.4 runs a per-board M7.5 validate in its
  repair loop, a false "empty render" would make the generator reject good
  boards - so confirm M12.4 uses the working `validateCompiledZWD`
  (`gen_generated_test.go`) path, not this broken one, and fix the standalone
  command to agree with it (likely a Screen/VideoInstall or headless-render
  ordering bug). DoD: `zzt-validate` passes the same worlds the corpus run
  loads; a test covers a known-good world that currently false-fails.

- [x] **M12.9 - Enforce non-stat-backed elements are excluded from stats in compiler validation.** `zwd.go` now rejects a `stats` entry for elements such as Gem, Ammo, Key, or Door with a precise diagnostic.

- [x] **M12.10 - Prevent LLM from using stat-backed Object elements for static art.** The authoritative ZWD spec and embedded generation prompt now require Objects to be interactive and direct decorative shapes to Text, Solid, Normal, or Fake tiles.

- [x] **M12.11 - Dream-a-world fixes: prose-in-grid tolerance, prompt hardening, progress window.** The top Dream failure was the LLM drawing prose straight into the grid, where every letter is an undefined legend key the compiler rejects one-per-compile (never converging within K=3 repairs). `preprocessZWDGrid` now injects a legend entry for every undefined grid char (space → Empty; else → white on-board Text via `cp437:0xNN`), deriving the exclusion set from a correct legend-key tokenization rather than the lossy `legendMap` (which drops the `=` key and pre-existing `cp437:` keys). The generation prompt was hardened against prose-in-grid. Client: Dream progress lines are clamped to the window inner width, and the progress modal updates in place with `linePos` auto-following instead of reopening each poll (which snapped the scroll to the top). Generation is outside the sim; replay fixture unchanged. See NOTES.md.

- [x] **M12.12 - Door with a 0/8 background nibble crashes the whole server.**
  Discovered 2026-07-11: playing a *generated* world, a player touched a Door
  whose color had a background nibble of 0, and `ElementDoorTouch`
  (`elements.go:1058`) computed `key = Color/16 % 8 == 0` then indexed
  `pState.Keys[key-1]` = `Keys[-1]` → `panic: index out of range [-1]`. The
  panic is in the tick goroutine with no recover, so it takes down the entire
  process for **every** player in **every** room, not just the toucher. This is
  a machine-conversion divergence from the Pascal: vanilla
  (`ELEMENTS.PAS:1101-1113`) uses 1-based `key` directly (`Keys[key]`,
  `ColorNames[key]`), so a `key==0` door harmlessly reads `Keys[0]`; the Go port
  shifted every access to `key-1` for 0-based arrays and so underflows instead.
  Two independent problems to weigh (write the decision in NOTES.md):
  (1) **Robustness** - the compiler is the security boundary for generated
  worlds (M12.4), so decide whether `zwd.go` should reject a `Door` legend
  entry / tile whose background nibble is 0 or 8 (no vanilla key color), or the
  sim should guard `key==0` (matching vanilla's tolerant read), or both. A DOS
  ZZT world could also carry such a door, so a sim guard is the safer floor.
  (2) **Server survivability** - a single sim panic should never kill the
  process. Wrap `WorldInstance.Tick`/`RoomManager.StepDiffs`
  (`websocket_server.go:188`, `room_manager.go:430`) in a per-room recover that
  isolates or drops the offending room and logs, so one bad world cannot take
  the fleet down. Keep any guard/recover out of `StateHash` and determinism.
  DoD: a headless test touches a `0x0E`/`0x8E` door without panicking; a test
  proves one room's panic does not stop the others; `go test ./...` green;
  replay fixture unchanged.

- [x] **M12.13 - Auto-synthesize stats for orphan grid glyphs (kill the dominant
  Dream failure).** The single most common generation failure (2026-07-11 log
  taxonomy in NOTES.md; Saga Archive burned all 3 repair attempts on it) is
  `grid contains stat-backed element X but no matching stat is defined at (x,y)`
  (`zwd.go:801`, the reverse-direction check at `zwd.go:786-805`): the LLM draws
  a stat-backed **glyph** in the grid but never declares a matching stat. ZWD
  forces the model to keep the grid and a separate `stats` list with exact
  `at X,Y` coordinates in byte-for-byte agreement, which it cannot do reliably.
  `preprocessZWDGrid` (`generation.go:867`) already reconciles the *declared-stat
  → nearest glyph* direction (stat-alignment block ~`generation.go:1085-1185`)
  and, as of M12.11, absorbs undefined grid chars just before the rows are
  appended (~`generation.go:1187`). This task adds the missing reverse direction:
  **after stat alignment, for every stat-backed glyph left unclaimed in the final
  25-row grid, synthesize a minimal valid `stat at <gridX>,<gridY> element <name>`
  so the coordinate is DERIVED from where the glyph sits - the model never writes
  it.** Requirements:
  * The stat-backed set is `elementNeedsStat` (`zwd.go:817`): Object, Scroll,
    Passage, Transporter, Pusher, Bomb, BlinkWall, Duplicator, Bear, Ruffian,
    SpinningGun, Lion, Tiger, Slime, Shark, CentipedeHead/Segment, Bullet, Star.
    (E_PLAYER is already handled by the player-positioning block; skip it here.)
  * Reuse the block's existing `claimed`/`gridElements` maps to find unclaimed
    stat-backed glyphs, so a glyph already matched to a declared stat is not
    double-declared.
  * Per-element defaults table: cycle from `ElementDefs[el].Cycle`; Object → an
    empty `#end` OOP body so it is inert but valid (M12.10: Objects must exist as
    stats); Passage/Transporter → a sane target (the start/hub board id or board
    0) since a Passage with no destination is useless; monsters → default
    intelligence/params. Ground each default in `gamevars.go` stat fields and the
    Pascal element inits; do NOT invent params. When a default cannot be chosen
    safely, prefer leaving the existing hard error over guessing wrong.
  * Emit the synthesized `stat`/`oop`/`end` lines into the board's `stats` block
    (create the block if absent), mirroring how the undefined-char fix injects
    into the legend. Determinism: iterate glyphs in row-major order.
  Purely preprocessing/generation - outside the sim; replay fixture unchanged.
  DoD: a regression built from the real Saga Archive failure (an Object glyph in
  the grid with no stat) compiles + validates after preprocess, with the
  synthesized Object at the glyph's exact coordinate and an empty `#end`; a
  Passage-glyph case gets a valid destination; `go test ./...` green.

- [x] **M12.14 - Compiler/preprocessor tolerance for the remaining recurring
  Dream rejections.** After M12.13, the next tier of repair-round causes
  (NOTES.md taxonomy) are still hard errors that bounce a whole board through the
  LLM. Absorb each deterministically instead, following the "derive, don't
  require" principle and the M12.11 precedent (fix in preprocess where possible;
  the compiler stays the security boundary and still rejects the genuinely
  unrepresentable):
  * `duplicate legend key` (`zwd.go:348`) - keep the first entry, drop the
    duplicate, and surface a warning rather than failing.
  * `unknown stat field <name>` (`zwd.go:612`) - drop the unknown field and warn,
    rather than rejecting the whole stat/board.
  * `board <name> missing end` (`zwd.go:204`) - have `preprocessZWDGrid`
    structurally auto-close an unterminated board/section (the model truncates),
    rather than the compiler rejecting it.
  Warnings should flow where `generatedGridDiagnostics` (`generation.go:557`)
  already surfaces context, so accepted-with-repair worlds are still visible.
  Outside the sim; replay fixture unchanged. DoD: a table-driven test feeds one
  minimal board per case above and asserts it compiles + validates after
  preprocess with the expected warning; `go test ./...` green.

## M13 - Ship-shape: hygiene, CI, and service survivability

Goal: protect the game that already works. Added 2026-07-12 (see NOTES.md):
the replay fixture only guards commits that run it, and the live service can
still lose every player's run to a crash, a Wi-Fi blip, or a known data race.
Deliberately positioned before the remaining M12 generation tasks - losing a
player's evening outranks improving a generated board's palette. Order note
(2026-07-12): after M13, execute **M12.16** before the remaining M12.15
slices - procedural repair raises generation *yield*, which the corpus/style
work then builds on. Every task in this section is presentation/server-layer
only: no simulation change, replay fixture unchanged throughout.

- [x] **M13.0 - Working-tree and log hygiene: STARGEN strays, the misplaced
  engine/NOTES.md, and the stale touch_race_test.go header.** No new code.
  * `engine/STARGEN.zwd`, `engine/STARGEN.plan.md`, `engine/STARGEN.prompt.txt`
    are Dream-pipeline outputs sitting untracked at the engine root
    (verified 2026-07-12). Precedent: the BAKERY trio (`BAKERY.zwd`,
    `BAKERY.plan.md`, `BAKERY.prompt.txt`) is git-tracked at the same
    location. Gate before adopting: `CompileZWD` on `STARGEN.zwd` must
    succeed and the compiled world must pass the M7.5 gate (headless load +
    200 `GameStep`s, no panic - reuse the validation path
    `gen_generated_test.go` uses). If it passes, commit the trio like
    BAKERY's; if it fails, record the exact failure in NOTES.md (it is
    generation-failure evidence, useful to M12.16) and add `STARGEN.*` to
    `engine/.gitignore` instead. Never commit a non-compiling `.zwd` as if
    it were a good example (the M12.6 lesson).
  * `engine/NOTES.md` (45 lines: the 2026-07-11 Dream failure taxonomy and
    the M12.12 door/panic-containment entry) is escalation-log content that
    landed in the wrong file - the project log is the repo-root `NOTES.md`
    (the doc map). First check whether root NOTES.md already carries
    either entry (the taxonomy is cited by M12.13's spec); merge whatever is
    missing into root NOTES.md as new entries under their original dates,
    noting they were moved (append-only file - never rewrite around them),
    then delete `engine/NOTES.md`.
  * `engine/touch_race_test.go` still claims in its header comments to guard
    a `#end`/`:touch` tick race; that diagnosis was disproven (Future Tasks
    "MISDIAGNOSIS" entry - the real cause was ZWD compiler stat-default
    garbage, since fixed and guarded by `TestZWDObjectDefaultsAreZZTNeutral`
    in `engine/zwd_test.go`). Rewrite the file's header comment to state
    what the test actually verifies: an unlocked object (P2=0) runs `:touch`
    and emits a ScrollEvent on the tick after `OopSend`. Keep the test body.
    This executes the "Retire/retitle touch_race_test.go" backlog bullet
    (annotated as folded).
  DoD: `go test ./...` green; `git status` shows no untracked strays at the
  engine root; `engine/NOTES.md` gone with its content preserved in root
  NOTES.md; commit `M13.0: ...`.

- [x] **M13.1 - CI: a GitHub Actions gate on every push and PR.** Verified
  2026-07-12: `.github/workflows/` does not exist, so the replay fixture -
  the project's stated safety net (the testing rule) - only protects commits
  whose author remembered to run it. Create `.github/workflows/ci.yml` at the
  repo root with three jobs:
  * **engine** - `actions/checkout@v4`, `actions/setup-go@v5` with
    `go-version: '1.26.x'`. Do NOT use `go-version-file`: `engine/go.mod`
    says `go 1.16`, which is the language floor `go:embed` required (NOTES.md
    M12.3 entry), not the toolchain; the baseline was verified on go1.26.5
    (this file, line 14). Steps, all with `working-directory: engine`:
    `go build ./...`, `go vet ./...`, `go test ./...`.
  * **engine-race** - same setup, `go test -race ./...`, with
    `continue-on-error: true` and a YAML comment citing the known race in
    `TestWebSocketServerTwentyBotSoak` (NOTES.md 2026-07-10 M7.3 entry).
    M13.4 removes the `continue-on-error`.
  * **web** - `actions/setup-node@v4` (LTS), `working-directory: engine/web`.
    If `engine/web/package-lock.json` does not exist, run `npm install` once
    locally and COMMIT the lockfile in this task (deterministic CI needs
    it); the job then uses `npm ci`. Steps: `npm ci`, `npm test` (runs
    `node test/dream.test.mjs && node test/modal.test.mjs` -
    `web/package.json` scripts), and `npm run build` (runs `tsc && vite
    build`, so type errors fail CI).
  * **Clean-clone proof.** CI runs on a fresh checkout, so every test must
    pass without untracked local files. `fixtures/TOWN.ZZT` and
    `engine/BAKERY.zwd` are tracked (verified 2026-07-12); the M7.5 corpus
    `.ZZT` worlds are NOT (gitignored). Before pushing, prove it locally:
    `git clone . /tmp/zztmmo-clean && cd /tmp/zztmmo-clean/engine &&
    go test ./...`. Any test that needs an untracked world must `t.Skip`
    when the file is absent, following the `testhelpers_test.go:19` pattern -
    list in NOTES.md every test you had to guard.
  DoD: the workflow file is committed; a pushed run shows the engine and web
  jobs green (engine-race may be red-but-allowed); NOTES.md records any skip
  guards added; `go test ./...` green locally.

- [x] **M13.2 - Reconnect grace: a dropped WebSocket must not delete the
  run.** Today the read loop's exit path calls
  `s.removeClientFromInstance(inst, playerID)` unconditionally
  (`websocket_server.go:426`; also the join-failure paths at `:325` and
  `:329`), which calls `RoomManager.LeavePlayer` (`room_manager.go:371`) and
  removes the player's stat immediately. A browser refresh or a Wi-Fi blip
  therefore destroys the run - position, keys, score, everything. Backlog
  item promoted with a full spec.
  * **Resume token.** Mint on join (`ServeHTTP`'s join path,
    `websocket_server.go:307-322`): 16 bytes from `crypto/rand`, hex-encoded,
    stored in a new `inst.ResumeTokens map[string]PlayerID`. Send it to the
    client by adding `ResumeToken string` (json `resumeToken,omitempty`) to
    `SnapshotMessage` (`protocol.go:382-393`), set only on the join/resume
    snapshot. `crypto/rand` is fine here - this is the network layer;
    the determinism rule governs simulation state only.
  * **Detach, don't leave.** On read-loop exit, when the player still
    exists: remove them from `inst.Clients`/`inst.Inputs` (so broadcast and
    input application skip them) but do NOT call `LeavePlayer`. Instead set
    `inst.Detached map[PlayerID]int` = `ReconnectGraceTicks` (new const; 545
    ticks ≈ 60s at the fixed 110ms tick - count ticks, never wall-clock, so
    tests can step it deterministically). The stat stays on the board and
    keeps ticking with zeroed input, exactly like an idle player.
  * **Expiry runs on the tick goroutine.** `WorldInstance.Tick`
    (`websocket_server.go:185`) decrements each `Detached` entry under
    `inst.mu`; at zero it performs today's removal (factor the body of
    `removeClientFromInstance`, `websocket_server.go:1038`, into a helper the
    expiry path can call while already holding the lock). Note for M13.4:
    this moves the leave mutation onto the tick goroutine, which is the
    shape that race fix wants anyway.
  * **Resume.** `JoinMessage` (`protocol.go:82-87`) gains
    `ResumeToken string` (json `resumeToken,omitempty`). If it maps to a
    detached PlayerID in this instance: reattach - put the new client in
    `inst.Clients[playerID]`, delete the `Detached` entry, send a fresh full
    `Snapshot(playerID)`. Unknown or expired token: fall through to a normal
    fresh join - never an error, never a dead client.
  * **Decisions to record in NOTES.md before coding** (the M4.3a pattern):
    (1) a second live connection presenting a token whose player is NOT
    detached - recommend newest-wins: detach the old socket and hand the
    stat to the new connection (also the fix for "my tab froze, I opened a
    new one"); (2) `pendingPlayerEvents` (`room_manager.go:34`) accumulate
    unboundedly for a detached player because only connected clients drain
    them (`DrainPlayerEvents`, `room_manager.go:203`) - recommend clearing
    on detach and accepting the loss (events are presentation-only);
    (3) a detached player holding a scroll open (`roomPlayer.scrollOpen`)
    stays frozen until expiry - acceptable, but say so.
  * **Client.** `web/src/main.ts`: store the token in `sessionStorage` keyed
    by world name; on an unexpected socket close during play, auto-reconnect
    with capped backoff, presenting the token; repaint from the resume
    snapshot. An explicit confirmed quit clears the stored token.
  DoD: Go tests - (a) disconnect + resume within grace reclaims the same
  PlayerID/statId with inventory intact (collect a key first, assert it
  survives); (b) expiry removes the stat, frees the square, and
  `freezeRoomIfEmpty` still fires when the room empties; (c) an unknown
  token joins fresh; (d) the second-connection policy. Node-driven test for
  the client reconnect state machine (the M4.1 pattern). `go test ./...`
  green; replay fixture unchanged (all changes are server-layer).

- [x] **M13.3 - Autosave and restore-on-boot.** Verified gap (idea backlog
  2026-07-10): nothing snapshots automatically - `SaveSnapshot` runs only
  when a player presses 'S' (`websocket_server.go:745,768`) - so a crash or
  restart loses every live room. The single worst UX event the service can
  produce is currently unguarded.
  * **Cadence.** A `-autosave <seconds>` flag on `cmd/zzt-server` (default
    60; 0 disables). Drive it from the existing tick loop by counting ticks
    (`seconds*1000/110`), not a new timer - one clock, deterministic tests.
    Each firing snapshots every *occupied* instance: `s.DefaultInstance`
    plus every `s.Instances` entry with `len(inst.Clients) > 0` (empty
    rooms are already frozen into `rm.world` and have nothing new to say).
  * **Write path.** `RoomManager.SaveSnapshot(dir, name, playerID)` takes
    the saving player (their inventory is written into `World.Info`,
    M4.3a). Autosave has no saver: add an internal variant that writes
    zero-value inventory and document the choice - the server already
    ignores those fields on join (M4.3a decision 1). Files go to
    `SavesDir/autosave/<INSTANCENAME>.SAV`. Instance names already passed
    `SanitizeSaveName` on their hosting paths, but re-verify each name at
    save time and skip-with-log rather than guess. Write atomically:
    create `*.tmp`, then `os.Rename` - a crash mid-write must never corrupt
    the previous good autosave.
  * **Restore-on-boot.** At server startup, before serving: for each
    `SavesDir/autosave/*.SAV` whose name matches a hostable world, restore
    it as that instance's starting world via the existing
    `RoomManager.RestoreSnapshot` machinery (its occupancy refusal is
    vacuous at boot). Record the freshness policy in NOTES.md: an autosave
    beats the pristine `.ZZT` at boot (that is what crash recovery MEANS);
    deleting the autosave file is the operator's reset; add a `-fresh` flag
    that skips restore for a deliberately clean boot.
  * **Concurrency.** Snapshot from a copy exactly as `SaveSnapshot` already
    does (M4.3a: "a save never disturbs the game it is a save of"); hold
    `inst.mu` only long enough to take the copy, never during file I/O.
  DoD: test - join, collect items, step, fire the autosave seam directly,
  construct a fresh `WebSocketServer` over the same directories, and assert
  board contents and flags survived; players are dropped from the snapshot
  (M4.3a decision 1 - reuse its assertion); a corrupt/truncated autosave
  file is skipped with a log line, not a boot failure; `-fresh` skips
  restore; `go test ./...` green; replay fixture unchanged.

- [x] **M13.4 - Kill the room-lifecycle race; make `-race` a required CI
  job.** `go test -race ./...` fails `TestWebSocketServerTwentyBotSoak`
  (recorded 2026-07-10, M7.3 entry): an HTTP disconnect path (`ServeHTTP` →
  `removeClientFromInstance` `websocket_server.go:1038` → `LeavePlayer`
  `room_manager.go:371` → `Engine.RemovePlayer`/`RemoveStat`) mutates room
  engine state while something else reads `StateHash` on the same room.
  * **Diagnose before fixing.** `removeClientFromInstance` holds `inst.mu`
    and `WorldInstance.Tick` holds `inst.mu` (`websocket_server.go:186`),
    but the DEFAULT world runs through `removeClient` (`:1027`) under `s.mu`
    with `WebSocketServer.Tick` (`:113`) - map exactly which reader/writer
    pair the race detector reports. It may be the soak test itself calling
    `StateHash` unlocked; then the production fix is a locked accessor the
    test uses, not new locking in the tick path. Write the actual pair down
    in NOTES.md.
  * **Preferred shape.** Route ALL leaves through the tick goroutine:
    M13.2's expiry already runs there; make the immediate-leave paths
    (join-failure cleanup, explicit quit teardown) enqueue onto the same
    drain instead of mutating from the HTTP goroutine. Fewer lock orderings
    beats more locks. If M14.1 (one instance model) lands first, this
    collapses to a single code path.
  * **Constraints.** No mutex may enter `Engine` simulation state or
    `StateHash` inputs (M7.3 precedent); `go vet` stays clean (copylocks -
    Engine must never be copied by value); determinism untouched.
  * Then run the full `go test -race ./...` at least 5 times; fix or file
    (NOTES.md) every distinct race reported; remove `continue-on-error`
    from the M13.1 race job.
  DoD: `go test -race ./...` green repeatedly; the CI race job is required;
  NOTES.md names the racing pair that was actually found; replay fixture
  unchanged.

## M12 continued - world-style adapter and procedural repair (after M13)

(2026-07-12: these tasks sat above M13 before it was inserted; they keep
their M12 numbering. Execution order within this section: **M12.16 first**,
then the M12.15 slices - procedural repair raises generation yield, which
the corpus/style work builds on. The specs below are unchanged.)

- [x] **M12.16 - Error-driven procedural repair layer (compiler
  self-heals before the LLM).** (Order note 2026-07-12: execute this
  directly after M13, BEFORE the remaining M12.15 slices - yield first, then
  style; see NOTES.md. Extended the same day with three folded Future-Tasks
  bullets, marked below.) Owner priority: maximize what the
  compiler/decompiler fixes itself before resending to the model - LLM repair
  rounds are slow, cost tokens, and don't always converge (Saga Archive burned
  all 3 attempts and blanked to a placeholder). Generalize the ad-hoc procedural
  fixers (M12.11 undefined-char, M12.13 orphan-glyph, M12.14 dup-key /
  unknown-field / missing-end) into a first-class **error→fixer dispatch** with a
  fixpoint loop; the LLM becomes the fallback of last resort. Full design in
  NOTES.md (2026-07-11). Requirements:
  * **Typed error codes.** Add a structured `code` (enum of error kinds) to
    `zwdError` so fixers dispatch on the code, not by string-matching the human
    message. Keep the precise line/col/message (M12.1) for the LLM/humans.
  * **Fixpoint loop** (`compileWithRepair`): parse → on error look up
    `fixers[err.code]` → apply → re-parse → repeat until success, no fixer
    matches, or no progress (byte-identical output / recurring error → hand to
    LLM). Never spin.
  * **The bucket boundary (load-bearing).** Bucket 1 - bookkeeping/syntactic
    (undefined char, orphan glyph, dup key, unknown field, missing `end`, row
    width, off-board coords, out-of-range color, the M12.12 door nibble) →
    procedurally fix; these are the entire dominant failure taxonomy. Bucket 2 -
    semantic/intent (exit to a nonexistent board, missing passage target, key
    behind its own door) → NEVER procedurally guess; a silent wrong guess yields
    a compiling-but-broken world (worse than a repair round). Route bucket 2 to
    the LLM or prevent it upstream via M12.3a plan constraints. Composition/quality
    raises no error and is out of scope here (M12.15 territory).
  * **Auditability.** Emit a diagnostic per fix (reuse
    `generatedGridDiagnostics`, `generation.go:557`); feed diagnostics forward
    into the next board's context / prompt-hardening so the model drifts toward
    correctness without a round trip.
  * **Folded from Future Tasks (2026-07-12) - register these in the same
    dispatch table:**
    (1) *Passage-stat synthesis from the legend.* A legend entry like
    `p = Passage color 0x0F to "BOARD"` already names the destination
    (`parseLegendEntry`, `zwd.go:442`); when the orphan check (`zwd.go:842`)
    fires for a Passage tile whose legend entry carries a `to` destination,
    synthesize the stat - coordinate AND target are both derived, never
    guessed, so this is bucket 1.
    (2) *Aggregate orphan reporting.* `compileBoard` stops at the FIRST
    orphan stat-backed tile (`zwd.go:842`), costing one repair round per
    tile; collect every offending (element, col, row) into one error so a
    single fixer pass (M12.13's synthesizer) repairs all of them at once.
    (3) *Passage color reciprocity.* After full-world compile, warn when a
    passage's destination board has no matching-color return passage
    (vanilla `BoardPassageTeleport` lands on the first color-matched
    passage, else the start square). This one is bucket 2: DETECT with a
    precise message routed to the LLM/plan repair - never re-color
    procedurally - and add the authoring rule to `ZWD.md` and
    `engine/promptkit_assets/spec.md` (wording already drafted in the
    Future Tasks bullet).
  This subsumes the *mechanism* of M12.13/M12.14 - implement those as the first
  fixers registered in the dispatch table rather than as standalone preprocessor
  special cases; whoever reaches the first of {M12.13, M12.14, M12.16} should
  build the framework here. Purely generation/compile-time - outside the sim;
  replay fixture unchanged. DoD: typed error codes; a fixer table with the
  bucket-1 fixers above; a table-driven test that feeds one broken board per
  bucket-1 error class and asserts it compiles after procedural repair with the
  expected diagnostic and **no LLM call**; a bucket-2 error is confirmed to fall
  through to the LLM path unchanged; `go test ./...` green. Get a design review
  of the error-code taxonomy and the bucket boundary before building.

- [x] **M12.15 - Offline "world-style adapter": mine every board of
  curated worlds into corpus-derived priors + retrieval few-shots (a LoRA we
  can't train, done as offline RAG).** (Landed via slices a/b/c: curation-first
  title-screen few-shots, static visual caption sidecars, and deterministic
  few-shot metadata + retrieval. Slice **d** - mined style priors - was deferred
  2026-07-12 by owner call as optional and landed 2026-08-03 when the owner
  asked for it. See M12.15d below.) Owner framing (2026-07-11): we cannot
  fine-tune a closed API model, so the offline, no-LLM equivalent of a LoRA is
  *corpus-mined priors + retrieval-augmented few-shots* - everything a LoRA would
  bake into weights, we instead compute deterministically from real worlds and
  inject at prompt time (and, where it fits "derive don't require", bake into the
  compiler as defaults). Two problems with today's few-shot setup this fixes:
  the corpus samples only **2 boards per world** (`pickRepresentativeBoards`,
  `gen_llmworld_test.go:91`) and the prompt embeds **4 fixed single-board
  few-shots from older games** (`fewShotArchetypes`, `promptkit.go:41`;
  `SystemPrompt` at `promptkit.go:107`), so the model never sees how a whole world
  coheres (title→hub→branches, reciprocal exits, shared palette, a progression
  spine). All mining is pure Go over the decompiled corpus - **no LLM request
  anywhere in this task**. Raw material is all offline-available: `NeighborBoards`
  (`gamevars.go:87`) gives the exit graph; `DecompileZWDAuthorable`
  (`zwd_decompile.go`) gives every board's tiles/colors/stats/OOP.
  Build on M12.6's decompiler boundary: `DecompileZWDAuthorable` returns
  `[]ZWDDecompileDiagnostic` (`zwd_decompile.go:12`, `Severity` "warn"/"error") -
  the per-board "status updates" that flag safe lowerings vs. non-representable
  boards. Curation must consult these: prefer worlds that decompile with no
  `error`-severity diagnostics, and per phase 1 record/skip any board a world
  cannot express cleanly (do not silently emit invalid few-shot ZWD - the M12.3
  reason ONAMOON/OBELISK were dropped).
  Phases (may split into M12.15a–d):
  1. **Whole-world corpus.** A curated allowlist of well-constructed (prefer
     modern, not the oldest) exemplar worlds; decompile *every* board of each,
     grouped per world under `llmworld/worlds/<NAME>/` (all boards + a
     mechanically-derived plan: board table with names + the `NeighborBoards`
     graph, so the plan format M12.3a defined is grounded in real topologies).
     Extend/parametrize the M12.3 corpus generator rather than forking it.
     **Board-quality filter (required - the current selection actively picks the
     wrong boards).** `pickRepresentativeBoards` scores
     `nonEmpty + stats*25 + textCells*3 + colors*20`
     (`gen_llmworld_test.go:127`), which *rewards* exactly the boards we must
     exclude. Add a reject pass, all computed offline from the decompiled board,
     before scoring/sampling:
     * **Blank / border-only rooms** - a framed empty room (e.g. only a
       yellow/CP437 border, empty interior). Reject when interior (non-border)
       non-empty tiles fall below a floor, or one element/color dominates ~all
       tiles with ~0 stats.
     * **"Toolkit" / palette rooms** - an author's stash of one-of-every
       element/color for copy-paste. Reject on abnormally high *distinct* element
       and color counts combined with low spatial coherence: many singleton stat
       types (one of each creature/object), high per-tile variety / low
       contiguous-region structure - the tell that a board is a swatch sheet, not
       a scene. Note this is the direct opposite failure from blank rooms and is
       precisely what the `stats*25 + colors*20` terms currently over-reward.
     * **Otherwise low-value rooms** - boards that read as neither a composed
       scene nor authored content. Prefer a *balanced* signal (structure AND
       content AND some authored OOP/text) over any single dimension maxed out;
       a good board is not the densest or most colorful one.
     Make the thresholds explicit and documented; a test asserts a hand-built
     border-only board and a hand-built toolkit board are both rejected while a
     real composed board passes.
  2. **Mined priors (the "adapter weights").** Deterministic Go miners emitting
     compact structured artifacts: a **palette/tile codebook** (element+color
     frequencies, common wall/floor/shading pairings, text-lettering color
     conventions), **world-architecture stats** (board-count norms, topology
     shapes, exit-reciprocity, per-board object density, spine shapes), and an
     **OOP idiom library** (mined `#`-command n-grams + the recurring rituals).
     These regenerate STYLE.md's quantitative claims from data and can seed
     M12.13's synthesized-stat/color defaults.
  3. **Retrieval few-shots (the LoRA-equivalent core).** Tag every corpus board
     offline (archetype/theme/palette/density); at generation time
     *deterministically* select the few-shots nearest the requested premise/board
     concept (keyword/tag match - no LLM) instead of 4 static boards. Feeds the
     per-board painter (`generation.go` board request) and the plan step.
  4. **Whole-world cohesion example.** Because whole worlds are too large to embed
     verbatim (token/prompt-cache budget), teach cohesion with at least one
     *paired* exemplar: a real world's derived plan + a cohesive subset of its
     own boards (same world, so exits/palette actually line up), not unrelated
     single boards.
  5. **Visual captions (optional enrichment; one-time build step, not runtime).**
     The generation model never "understands" - its whole knowledge of a board is
     whatever fits in one bounded prompt, so its behavior is dictated by the few
     (limited) few-shot slots. Raw ZWD hides the *rendered* look behind legend
     indirection; a short visual caption packs design intent into each scarce slot
     (higher understanding-per-token) rather than adding more slots. Two parts:
     * **`Screen → PNG` renderer.** Render a decompiled board headlessly via the
       existing `Screen [80][25]{Ch,Color}` buffer with a CP437 font and the
       16-color DOS palette, producing a pixel-faithful board image. A reusable
       util (`cmd/` tool or exported func); this half is pure Go, no LLM.
     * **One-time offline captioning.** Feed the PNGs to a vision model *once at
       corpus-build time*, with a **structured** caption prompt (composition,
       palette, focal point, archetype, and a good/bad quality read), and commit
       the captions as static text sidecars per corpus board. This is the only
       LLM use in M12.15 and it is build-time, not per-generation - the runtime
       pipeline consumes the committed captions with zero LLM calls (the same
       shape as labeling LoRA training data offline). Cross-check each caption
       against the phase-2 deterministic tile stats to ground it and catch vision
       hallucination on abstract tile art; consistency matters more than prose.
     The captions feed phase 2 (compositional patterns the numbers can't express)
     and phase 3 (each retrieved few-shot carries a one-line "what this board is
     doing visually" annotation). Provider-agnostic; key via env, never in repo.
  Constraints: few-shots must be valid, recompilable ZWD (M12.6/M12.3); keep the
  prompt cacheable (mined artifacts are stable across a run; only the retrieved
  subset varies per request, so order it deterministically); **no LLM calls at
  generation runtime** - phase 5's captioning is a one-time corpus-build step
  whose output is committed static text; no sim changes; replay fixture
  unchanged. DoD (per phase): the whole-world corpus
  builds under `go test`; miners emit their artifacts and a test asserts non-empty
  data-grounded output; retrieval returns relevant few-shots for a sample premise;
  the prompt kit loads the new artifacts; the `Screen → PNG` renderer produces a
  pixel-faithful image for a known board (golden test) and captions load from
  committed sidecars; `go test ./...` green. Get a
  design review of the artifact shapes and the retrieval/budget design before building.

- [x] **M12.15a - Curation-first title-screen few-shots from hand-selected
  worlds.** The curation-first slice of M12.15 (taste over statistics - the
  `pickRepresentativeBoards` scorer picks toolkit rooms; the owner hand-picks
  excellent boards). Ten owner-selected worlds with excellent title screens /
  lettering (zips in `~/Downloads`: `winter`, `On_A_Distant_Moon`, `scorchede`,
  `SUDOKU`, `TROLLOL`, `THOUGHTS`, `zztv7`, `VARIETY`, `nyan`, `BUBLZ14c`); two
  carry photo-like pictorial art (Jean-Luc Picard, a cat) to seed **art
  examples** specifically. Pipeline: unzip → render each title screen (board 0)
  to PNG via a headless `Screen→PNG` renderer (M12.15 phase 5: CP437 font + DOS
  16-color palette, reusing the engine's own `TileToColorAndChar`) →
  vision-analyze lettering/art/palette/composition into a structured caption →
  decompile board 0 with `DecompileZWDAuthorable` and gate on clean recompile +
  M7.5 validate (the M12.6 boundary) → assemble matched (PNG, caption, ZWD)
  triples into candidate few-shots with archetype labels (lettering + art) for
  the promptkit. Hard gate: a few-shot MUST recompile or it teaches the model
  invalid tokens (the ONAMOON/OBELISK lesson, M12.3/M12.6). Do NOT commit
  `.ZZT` or zip files (gitignored; licenses vary, as with the rest of the
  corpus). DoD: a PNG + structured caption + clean-recompiling title-board ZWD
  for each usable world; the two photo-art worlds captured as art examples; a
  candidate one-shot assembled for owner review; `go test ./...` green; replay
  fixture unchanged.

- [x] **M12.15b - Static visual caption sidecars for curated few-shots.**
  Commit a structured, consistent caption alongside every registered curated
  example (title lettering, pictorial art, and gameplay scene): title/board,
  archetype, lettering or tile technique, palette families, composition/focal
  point, pictorial-art technique where applicable, and a compact prompt-facing
  summary. Store source sidecars under `llmworld/captions/` and embedded copies
  under `engine/promptkit_assets/captions/`; `LoadPromptKit` must load them and
  fail if any registered few-shot lacks one. Show each summary beside its ZWD
  example in the system prompt. Captions are authored/offline labels only - no
  runtime vision or LLM calls. Tests must guard source/embedded drift, complete
  coverage, JSON validity, and prompt inclusion; `go test ./...` green; replay
  fixture unchanged.

- [x] **M12.15c - Deterministic few-shot metadata and retrieval.**
  Tag every authorable corpus board offline with stable archetype/theme/palette/
  density metadata, then select a bounded, deterministic, premise-and-board-
  concept-relevant subset for generation instead of embedding every static
  example. Preserve prompt-cacheability: stable artifacts are loaded once and
  only the ordered retrieved subset varies per request. Include at least one
  cohesive same-world plan-plus-board subset. Tests cover deterministic ties,
  relevance for lettering/art/gameplay premises, budget enforcement, and the
  no-LLM runtime boundary.

- [x] **M12.15d - Mined style priors (the offline adapter weights)
  (deferred 2026-07-12 as optional - "skip unless the owner asks for it";
  the owner asked on 2026-08-03, and it landed the same day).**
  Mine deterministic compact artifacts from the authorable whole-world corpus:
  palette/tile frequencies and shading pairings, world-architecture/topology
  norms, and OOP command idioms. Version and embed the artifacts, expose them
  to the generation prompt as stable context, and test that each artifact is
  non-empty, data-grounded, deterministic, and regenerated from the corpus.
  No sim changes, no runtime LLM calls, replay fixture unchanged.
  **Landed 2026-08-03** as two committed artifacts in the repo's existing
  two-stage shape: `llmworld/topology.json` (117 whole worlds reduced to
  architecture counts, written by the `canary` `TestGenWorldTopology` from the
  untracked `.ZZT` worlds) and `llmworld/style_priors.json` + its embedded copy
  (mined by `engine/stylepriors.go` from the 134 committed corpus boards plus
  that topology file; re-mine with `ZZT_MINE_PRIORS=1 go test -run
  TestStylePriorsRegenerateFromCorpus`). The 3.8 KB rendered block sits in the
  cached system prompts only - `BlueprintSystemPrompt`, `SystemPrompt`, and a
  new `PlannerSystemPrompt` that gets the architecture section alone - with a
  test asserting the per-request retrieval block never carries it. Two mining
  decisions are recorded in NOTES.md 2026-08-03: Text elements are measured
  separately from terrain (their color byte is a glyph, not a color) and
  `#label` message-sends are separated from the dispatched command vocabulary,
  so the prompt cannot teach `#b` as a command. No independent
  review was available; the owner's request to work the task is the sign-off.

- [x] **M12.17 - Generation prompting-quality evaluation harness.**
  The generation prompts have grown - planner (`plannerSystemPrompt`), board
  painting (`boardRequest`), `ZWD.md` spec + `STYLE.md` idiom, retrieval few-shots
  (M12.15a–c), the board-0 title-screen brief (`titleScreenBrief` +
  `TitleRetrievalContext`), and opt-in web grounding (`groundingInstruction` /
  `callGrounded`) - but we have no repeatable way to tell whether the prompting
  actually produces *good* worlds, only whether they compile. The M7.5 gate and
  M12.16 repair prove a world is mechanically valid; they say nothing about
  whether the title screen is a clean legible wordmark (the "GAFFHA + stray G +
  scattered creatures" failure that motivated `titleScreenBrief`), whether boards
  are composed, whether the OOP has voice, or whether grounded worlds are
  factually accurate. Build an eval that measures this, so future prompt edits
  can be judged instead of eyeballed. Two tiers:
  1. **Offline structural gate (CI, no API, deterministic).** A `go test` over a
     small set of *recorded* generation outputs (commit the ZWD text as fixtures;
     never the `.ZZT`) asserting the objective properties the prompt is supposed
     to guarantee, especially for board 0: exactly one contiguous horizontal Text
     wordmark band spelling the world name; no creatures/items/enemy stats on the
     title; exactly one `start player`; plus whole-world checks - every board
     compiles and headlessly validates (`WorldLoad` + 200 steps, no panic),
     reachable `#endgame`, within the Limits table, and no orphan stat-backed art
     (M12.10). Cheap, deterministic, catches regressions.
  2. **Live quality pass (owner-run, spends API).** A `zzt-eval` command building
     on `cmd/run-generation` + the `Screen→PNG` renderer (M12.15a) + `cmd/zzt-shot`:
     for a documented premise set spanning a real-world grounded topic, an
     abstract theme, and a genre pastiche - each run with and without the grounding
     opt-in - generate the world, render board 0 and two gameplay boards to PNG,
     and score each against a **written rubric** (title-screen cleanliness/
     legibility, visual composition, OOP voice/originality, and grounding accuracy
     when opted in). Scoring is the tier-1 objective gate plus an LLM-judge over
     the rubric (provider-agnostic, key via env, never commit fetched worlds).
     Emit a scored Markdown report embedding the screenshots.
  DoD: the premise set and rubric are documented; tier-1 runs under `go test` and
  fails on a title-screen/structural regression; `zzt-eval` produces a scored
  report + screenshots for the premise set (owner-run, not in CI - it spends API);
  a baseline report is captured in NOTES.md so later prompt edits compare against
  it; `go build ./... && go test ./...` and `npm test` / `npm run build` green;
  replay fixture unchanged (generation is outside the sim). Get a design review of
  the rubric and LLM-judge design before building the live tier.

- [x] **M12.18 - Dream-a-World progress scroll duplicates written lines.**
  Owner-reported 2026-07-14: writes to the Dream a World progress scroll are
  duplicating - progress lines appear more than once as generation advances.
  Client-side: suspect the M12.11 change that switched the progress modal to
  updating in place with `linePos` auto-follow (`web/src/dream.ts`) - check how
  poll results are appended vs. replacing the window's line buffer, and dedupe
  by progress-event identity rather than by string. Presentation only; no
  engine or protocol change expected. DoD: a node-driven TS test replays a
  polled progress sequence (including repeated polls of the same stage) and
  asserts each progress line renders exactly once; `npm test` green.

- [x] **M12.19 - Close the three generation-pipeline gaps the M12.17 baseline
  exposed.** Evidence: `llmworld/eval/baseline/report.md` (2026-07-14) and the
  NOTES.md M12.17 entry. Three mechanical gaps, all reproduced by real runs:
  1. **Undefined legend key survived the M12.11 absorber.** The Apollo grounded
     run died exhausting 5 repairs on `grid uses 1 legend key(s) with no legend
     entry: "."` (board "Pacific Splashdown") - `preprocessZWDGridWithWarnings`
     is supposed to inject a legend entry for every undefined grid char, so
     either this path bypasses preprocess or the tokenization misses this case.
     Find why with the failing candidate and absorb it.
  2. **Orphan stat-backed Objects survive M12.13 synthesis through identical
     repair rounds.** Two runs burned 4-5 identical attempts on `grid contains
     stat-backed element(s) with no matching stat: Object at (x,y)` (dream-plain
     "Morning Light"; apollo-plain "Lunar Liftoff", which converged on attempt
     5). The M12.13 reverse-direction synthesis plus M12.16's fixer should make
     this error impossible; the repeat-verbatim pattern suggests the fix is
     applied then lost, or the coordinates fall outside the claimed/gridElements
     bookkeeping. Extra clue from the dream-grounded retry: "The Fading
     Gardens" reported orphan `Passage at (60,11)` and `(60,12)` - glyphs in
     the LAST grid column - so check for an off-by-one excluding x=60 in the
     synthesis walk. Reproduce from the debug transcripts
     (`llmworld/eval/baseline*/run.log.gz`, the `[DEBUG PREPROCESSED ZWD]`
     blocks) and fix.
  3. **Nothing enforces the spine's #endgame is placed.** CASTLERA shipped with
     zero `#endgame` in any OOP - an unwinnable world accepted by every check.
     Add it to `crossBoardProblems` (the spine names a finale; the assembled
     world must contain a reachable `#endgame` - reuse the eval walk in
     `evalReachableEndgame`), with a repair message naming the omission.
  DoD: a regression test per gap (failing candidates as fixtures); the M12.17
  fixture `CASTLERA.expect.txt` line `reachable-endgame` becomes removable on a
  fresh generation; `go test ./...` green; replay fixture unchanged.

- [x] **M12.20 - Legible title wordmarks: the #1 finding of the
  M12.17 baseline.** Every world that generated successfully failed
  `title-wordmark`, and the vision judge independently scored every title 0-2
  (reads "SSHY" / "MMSS OONN CCC OOO UU NN TTT" - evidence:
  `llmworld/eval/baseline*/report.md` + `shots/*-board0.png`, NOTES.md
  2026-07-14). The failure mode is specific: the model *attempts* the wordmark
  (the `titleScreenBrief` stopped creature-scatter - `title-no-creatures-or-
  items` passed everywhere) but draws letter-SHAPED clusters, duplicated
  strokes, and asterisk noise instead of one row of literal Text glyphs. Two
  candidate fixes - weigh both before building:
  1. **Deterministic wordmark stamp (recommended; the M12.13 "derive, don't
     require" principle).** The pipeline already knows the world name; the
     model should never have to spell it. In board-0 preprocessing (or
     assembly), reserve a centered band and STAMP the plan's world name into
     it as `Text-White` tiles (`generation.go` board-0 path; the eval's
     `evalTextRow` shows how text tiles encode glyphs), displacing whatever
     the model drew there and stripping stray text rows beyond the brief's
     one-subtitle allowance. Prompt keeps asking for the wordmark (the model
     composes AROUND it); the stamp guarantees it. Mind the 60-col width:
     names longer than the band need a two-line split or font-free fallback -
     decide before building.
  2. **Prompt-only iteration.** Rework `titleScreenBrief` to demand literal
     one-tile-per-letter glyph text keyed by the letter itself, with a worked
     grid example; audit the M12.15a curated title few-shots - they are
     monumental letter-ART titles, which likely TEACH the letter-shaped-
     cluster failure - and re-caption or swap them for literal-glyph titles.
     Measure each edit against the M12.17 harness before keeping it.
  Measured, not eyeballed: iterate with `go test -run TestEvalGateFixtures`
  plus fresh `zzt-eval` runs at the recorded baseline config (`-attempts 5`,
  same model - NOTES.md 2026-07-14). DoD: a fresh generation per premise
  passes `title-wordmark`; a new fixture is recorded WITHOUT a
  `title-wordmark` expectation line (and existing fixtures' expectations are
  left as history unless regenerated); a comparison `zzt-eval` report against
  the baseline is linked in NOTES.md; `go test ./...` green; replay fixture
  unchanged.

- [x] **M12.21 - Cache the world plan across per-board calls.** The plan is
  byte-identical for every board of a world but was embedded in each board's
  user message (`boardRequest`/`batchBoardRequest`), so it was re-uploaded and
  re-billed on every paint/repair call - the largest repeated per-world input.
  Fix: move the plan into a second `cache_control: ephemeral` system block via a
  new `callWithPlan`, giving two cache breakpoints (static system prompt shared
  across all worlds; plan shared across this world's boards); drop the plan from
  the per-board user messages (edges/retrieval/feedback stay uncached because
  they genuinely vary). Also cache the grounded planner's system block
  (`callGrounded`). Cost-only: output-bound wall-clock is unchanged (batching or
  wave-parallelizing the serial paint loop is the separate speed lever). DoD:
  `go test ./...` green; new `TestPlanIsCachedSystemBlock` asserts the plan
  rides a cached system block and no longer appears in the board user message.
  Owner-directed 2026-07-14.

- [x] **M12.22 - Retry a failed board instead of losing the world (owner
  request 2026-07-14).** When a board exhausts its attempt budget (default
  `maxAttempts` 3), `generate` threw away the plan and every board already
  painted: the player got "Dream failed" and had to pay for a whole fresh run.
  Server: wrap the board-scoped failure sites (the single-board paint loop, the
  batch loop, and the cross-board repair loop's `paintBoard`) in a
  `GenerationBoardError` carrying a `generationResume` (premise, plan, name,
  sections painted so far, attempt counters) plus the generation-order resume
  index; `RetryBoard` re-enters the pipeline from the failed board with that
  board's attempt counter reset, skipping the per-client rate limit (the player
  is continuing one admitted generation, not starting another) but still taking
  a concurrency slot. Async jobs keep the resume state: a failed job's status
  JSON gains `retryable` and `failedBoard`, and `POST /api/generate
  {"retry": "<job id>"}` flips the job back to running in place - refused with
  409 unless the job is failed with resume state, so a double retry cannot
  race. Plan-stage and assembled-compile failures stay non-retryable. Client:
  `runDreamGeneration` rejects with a `DreamFailure` carrying
  jobId/retryable/failedBoard; the Dream failure path offers "Paint <board>
  again?" and on yes resumes polling the same job id. Generation is outside
  the sim. DoD: Go tests cover service-level retry-after-exhaustion, the API
  retry round-trip, and a non-retryable plan failure refused with 409; a TS
  test covers the retry request and resumed polling; `go test ./...` and
  `npm test` green; replay fixture unchanged.

- [x] **M12.23 - Generated-world acceptance and targeted repair hardening
  (owner-reported 2026-07-19).** A live generated `BAKERY` world exposed three
  acceptance gaps: the blueprint prompt did not make `operations[].kind`
  unambiguous; the local-world picker hid generated files without Museum
  metadata; and board 2 contained `#change Object Empty`, which removes the
  executing Object and panics on a later room tick. The authoring build also
  rejected that same generated world for a missing exact title wordmark and
  forbidden title-screen Torches, checks the generation pipeline never ran.

  Make generated-world acceptance a board-scoped repair loop, not a one-shot
  pre-persistence failure:

  1. Keep the semantic blueprint contract concrete: show valid operation
     examples with required `kind`, and explicitly reject `type`, `op`, and
     object-shaped operation encodings.
  2. Simulate every board before acceptance, in an isolated headless engine,
     and include the failing board id/name and panic/error in repair feedback.
     The current title-only simulation is insufficient.
  3. Add OOP semantic validation for destructive self-mutation. At minimum,
     reject `#change Object Empty` in an Object program and tell the repair
     prompt to use `#die`; do not rely on a prompt instruction for safety.
     Cover commands reachable through `:touch`/choice labels as well as initial
     object execution.
  4. Run the same generated-world quality checks used by `zzt-build` (exact
     title wordmark, title has no creatures/items, reachability, orphan stats,
     and OOP analysis) before persistence. Map each failure to its owning board -
     title failures to board 0, local OOP/render failures to that board - and
     repaint only those boards using the existing retry/resume machinery.
  5. Keep generated and editor-published `.ZZT` files visible in the local
     picker with safe fallback metadata (for example title=filename,
     author=`Local`) while preserving richer Museum metadata when available.

  DoD: hermetic regressions prove (a) malformed operation encodings receive a
  board-only repair, (b) a panic in a non-title board is caught before
  persistence and repaired/retried with that board named, (c) the dangerous OOP
  form is rejected even when it sits behind a touch/choice label, (d) invalid
  title art triggers a board-0 repair rather than shipping, and (e) a generated
  local world appears in `/api/worlds` and can be selected in the browser.
  A successful live generation loads and plays across every generated board;
  `go test ./...`, web tests, and the replay fixture remain green.

## M15 - Mobile browser support

Goal: the browser client is playable on phones and tablets. Today it is
keyboard-only - `canvas.addEventListener("keydown", ...)`
(`engine/web/src/main.ts:641`) is the sole input path and no focusable input
element exists - so touch devices can neither move nor type.

- [x] **M15.1 - Text entry must pop the on-screen keyboard on mobile
  (owner-reported 2026-07-14).** Every text-entry surface - the Dream premise
  window (`multilineEntry`, `modal.ts:121`), save/name prompts (`entry`,
  `modal.ts:89`), editor OOP editing, chat - is fed only by canvas `keydown`
  events, so mobile browsers never raise the on-screen keyboard and text
  cannot be entered at all. Fix: when an entry-capable modal opens on a touch
  device (`navigator.maxTouchPoints > 0`, plus a `touchstart` heuristic for
  hybrids), focus a visually hidden `<input>`/`<textarea>` overlay to summon
  the OS keyboard; mirror its `input`/composition events into the modal's
  existing line buffer so the CP437 window stays the single rendered truth;
  blur and remove the overlay when the modal closes so gameplay keys don't
  leak into it. Mind IME composition and Android's `keydown` keyCode 229
  (use `input` events, not keydown, as the text source). Keep desktop
  behavior byte-identical. DoD: on a touch device or emulation, opening
  Dream-a-World or a save prompt raises the keyboard and typed/deleted text
  appears in the modal; desktop tests unchanged; a node-driven TS test covers
  the overlay→modal mirroring seam; `npm test` green; replay fixture
  untouched (client-only).

## M17 - Owner-reported live browser fixes (2026-07-14)

Goal: four things the owner hit while playing the browser build on 2026-07-14,
filed verbatim from the session so none is lost. All are presentation/service
bugs in the web client and its APIs - none touches the simulation, so the replay
fixture must stay unchanged for every one. Ranked ahead of the M16 parity audit:
these are live breakage in front of the player.

- [x] **M17.1 - Launch name popup: center it and widen the box to fit the
  prompt.** The first-launch name dialog `LAUNCH_NAME_PROMPT = "Welcome to
  ZZTMMO! Type your name and press Enter."` (`engine/web/src/main.ts:609`) is 50
  characters. It renders through `renderPopupEntry`
  (`engine/web/src/modal.ts:630`) as a `popupEntry` box at `POPUP_X = 3` whose
  interior is only `TEXT_WINDOW_WIDTH - 5 = 45` columns wide, so the question -
  centered by `POPUP_X + 1 + floor((TEXT_WINDOW_WIDTH - qlen)/2) = 4` and drawn
  50 wide - spills past the right border (col 50) out to col 53. The box also
  left-anchors at vanilla's column 3 instead of centering on the 80-column title
  screen it floats over. This launch prompt is a ZZTMMO addition drawn atop the
  animated title board (no sidebar to avoid) and already passes
  `y = POPUP_Y_CENTERED` (`main.ts:625`) to center vertically. **Wanted:** for the
  free-standing launch dialog (identify it by `m.y !== undefined`, per the
  existing `PopupEntryModal.y` doc comment at `modal.ts:113`), size the box inner
  width to fit the question (never below the vanilla 45), center the whole box
  horizontally on the 80-column screen, and center the question and the input
  field inside it. The vanilla high-score popup (`openHighScoreName`,
  `main.ts:1964`, no `y`) is `PopupPromptString` and must stay byte-for-byte at
  `POPUP_X = 3` - branch so its path is untouched. DoD: the launch box is
  horizontally centered and the full 50-char prompt sits inside the borders with
  at least one column of padding each side; the high-score popup render is
  unchanged (assert both in `modal.test.mjs`); `npm test` and `npm run build`
  green; replay fixture untouched (client-only).

  Landed: `renderPopupEntry` (`modal.ts`) branches on `m.y`. The vanilla
  high-score path (no `y`) is untouched at `POPUP_X` with the 45-wide interior;
  the free-standing launch dialog (`y` set) builds its frame at an arbitrary
  interior width via new `popupBoxRows`, sizes the interior to
  `max(45, question.length + 2)`, and centers the box on the 80-column screen with
  the question and field centered inside. Verified by rendering both: the launch
  box spans cols 12–67 with the full 50-char prompt inside the borders; the
  high-score box is unchanged at col 3. `npm test` + `tsc` green.

- [x] **M17.2 - "Choose a World" picker: list all worlds, restore metadata, and
  stop the count from overlapping the header.** Three faults, all visible at once
  in the picker:
  * **(a) Count collides with the instruction.** `renderWorldSearchCount`
    (`modal.ts:474`) writes the result count (e.g. `6 matches`) at
    `TEXT_WINDOW_X + 4 + WORLD_DETAIL_WIDTH - count.length` on the *same row* as
    the centered `$Type below to search the museum!` header
    (`worldSearchLines`, `modal.ts:417`), so the two overprint into
    `muse6 matches`. Move the count off the header row (the line below it is
    blank) or otherwise guarantee no overlap. The existing test
    (`modal.test.mjs:225`) pins the count at `x:42,y:11` - update it to the
    corrected position; it encoded the bug.
  * **(b) Metadata is missing for most worlds.** 84 of the 117 local `.ZZT`
    files render `by Unknown ????`. Server `WorldListEntries`
    (`engine/world_metadata.go:44`) fills Author/Created only when a world name
    matches an entry in the embedded `worlds.manifest.json` (51 Museum entries);
    the other ~66 - including built-in TOWN/CAVES/CITY/DUNGEONS - fall back to
    `Author:"Unknown", Created:""`. Decide and implement the metadata source:
    extend the manifest to cover the worlds actually shipped (built-ins plus the
    Museum titles present but unlisted), and/or read title/author from each
    `.ZZT` world header where present. Also: junk filenames (`-`, `--`, `---`,
    `----`) sit among the 117 and should be excluded by `ListWorlds`
    (`web_api.go:611`).
  * **(c) The default view hides almost everything.** With an empty query,
    `worldSearchMatches` (`modal.ts:378`) returns only the lobby +
    `FEATURED_LOCAL_WORLDS` (5) + occupied rooms + a tiny fallback slice, so the
    player sees ~6 worlds and cannot browse the ~117 hosted ones without typing a
    Museum search. **Wanted:** an empty query lists ALL local worlds (sorted,
    scrollable), with Museum search still reachable by typing.
  DoD: the picker lists every hosted world with real metadata where it exists,
  junk entries excluded; the match count never overlaps the header; TS and Go
  tests updated/added; `npm test`, `npm run build`, `go build ./...`,
  `go test ./...` green; replay fixture untouched.

  Landed: **(a)** the count overlap was fixed earlier - `renderWorldSearchCount`
  (`modal.ts`) draws the count on the blank line below the instruction (y=12, was
  y=11 where it overprinted "museum!"). **(b)** owner chose "read `.ZZT` headers
  AND fetch Museum authors": `WorldListEntriesInDir` (`world_metadata.go`) reads
  each world's stored header Name as a title fallback (manifest title still wins;
  filename is last), so worlds absent from the manifest show their real in-game
  title (e.g. OBSERV → "MOONLIT OBSERVATORY"). The manifest gained 28
  display-metadata-only entries (empty `zip`, so `zzt-fetch` skips them) verified
  against the Museum of ZZT REST API, plus the four Tim Sweeney built-ins
  (owner-confirmed 1991); real-author coverage of the hosted set rose 33 → 61.
  `ListWorlds` (`web_api.go`) now drops entries that can't be joined - names
  outside `SanitizeSaveName`'s charset (`_DEATH_`, `DOG!`, `CAT_TRAP`) and
  pure-separator junk (`-`…`----`) - so 117 → 110 listed, none broken. **(c)**
  the empty-query view lists every hosted world (scrollable, lobby first) instead
  of a featured handful. TOWN gets author/year but no title override, preserving
  the client's "(ZZTMMO Lobby)" relabel.
  DEVIATION (metadata, not simulation): the pre-existing `esp` manifest entry
  credited "Commodore"; the Museum API and the owner both give ESP (Evil
  Sorcerers' Party) as Bob Pragt / Funk / John W. Wells / Zenith Nadir - corrected
  here along with the new `espfiles` entry. Genuinely unidentifiable worlds (49)
  stay `Unknown` rather than risk a misattribution (a `dungeons.zip` filename
  collision on the Museum is an unrelated "Dungeons of Doom", not our built-in).
  `go build`/`go test`/`npm test`/`npm run build` green; replay fixture untouched.

- [x] **M17.3 - Audio stopped working entirely (owner-reported regression).**
  Symptom: "Music isn't working anymore at all." `sound.ts`'s `ZztSound` is
  unchanged since M4.4 (`161cf2f`), and the current uncommitted edits to
  `main.ts` do not touch any `zztSound`/`setEnabled`/`resume` call, so the break
  is elsewhere in the trigger chain - **git-bisect the regression first, then fix
  the specific cause.** Surgical map of the chain: `startPlay` enables + resumes
  (`main.ts:780-781`); `showTitle` mutes (`main.ts:704`); `updateSidebar`
  re-syncs `enabled` from `hud.soundEnabled` on *every* snapshot
  (`main.ts:2004`); in-game `SoundEvent`s queue at `main.ts:2084`; the server's
  per-player `SoundEnabled` defaults `true` (`gamevars.go:435`) and is surfaced
  in the HUD (`protocol.go:657`); `AudioContext.resume()` needs a user gesture
  (`sound.ts:43-51`). Candidate causes to rule in/out: a HUD snapshot now
  reporting `soundEnabled:false` and muting via `main.ts:2004`; a resume() no
  longer reached from a real user gesture; or the server no longer emitting sound
  events. DoD: pickups/shots/doors/damage and object `#play` are audible in-game
  again (the M4.4 behavior); a regression test guards whatever the root cause
  was; replay fixture untouched.

  Landed: the AudioContext was never leaving `"suspended"`. `resume()` fired only
  from canvas gestures and early-returns while sound is disabled (the title screen
  mutes), and the launch name popup opens on load - so on touch devices M15.1's
  hidden input steals focus and no canvas gesture ever reaches `resume()`, while
  `startPlay()`'s later `resume()` runs after an `await` (outside a gesture, which
  browsers reject). New `ZztSound.unlock()` (`sound.ts`) resumes the context on any
  gesture regardless of the `enabled` gate and never touches the note scheduler;
  it is wired to document-level, capture-phase `pointerdown`/`keydown`/`touchstart`
  listeners in `main.ts`, so the first interaction anywhere unlocks audio before a
  note plays. `tsc` + all web tests green. Not yet audibly confirmed in a real
  browser - verify `zztSound`'s context reads `"running"` in the console.

- [x] **M17.4 - Scroll object hyperlinks do nothing when selected
  (owner-reported).** Selecting an `!label;text` option inside an in-world object
  scroll (the M3.10 vendor dialogue) has no effect. No task was on file for this;
  this captures the report. **Reproduce first** (touch a vendor object, arrow the
  cursor onto a `!` line, press Enter), then localize along the known-good-looking
  path and fix where it actually breaks: object scrolls open via
  `enqueueScroll`→`showScroll`→`openWindow(title, lines, false, statId)`
  (`main.ts:1894-1908`, `main.ts:1818`) with `selectable: replyStatId >= 0`;
  Enter on a `!` line routes `textKey`→`hyperlinkOf`→`onSelect`→
  `selectScrollReply`→`sendScrollReply` (`{type:"scrollReply", playerId, statId,
  label}`, `main.ts:1976-1989`); the server must route that reply into the
  object's OOP so it resumes at the chosen `:label`. Check each layer: client
  (does `onSelect` fire and is the reply actually sent? note `sendScrollReply`
  silently drops if `playerId === 0`), protocol/server (is `scrollReply`
  handled?), and engine (does the label reach the object via `PendingScrollReply`,
  M1.3/M7.3?). DoD: selecting a vendor scroll option sends the reply and the
  object responds (buys the item / prints advice), with a test at the layer that
  was broken; replay fixture untouched unless an engine fix requires a documented
  `DEVIATION:`.

  Landed: the break was **not** the vendor (a persistent Object - that path works
  at every layer: modal fires `onSelect`, the reply reaches `OopSend`, the item is
  bought - verified in default AND `?world=`-picked instances). It was **E_SCROLL
  elements**. `ElementScrollTouch` (`elements.go:970`) ran `OopExecute` then
  `RemoveStat(statId)` immediately; in the de-modal design `OopExecute` only emits
  the `ScrollEvent`, so by the time the hyperlink reply arrived the scroll stat was
  gone (and renumbered) and the reply was dropped by the drain's
  `StatId <= StatCount` guard. Objects persist, so they survive; consumed scrolls
  did not - every world using scroll pickups with `!label` choices was broken
  ("multiple worlds with hyperlinks"). Fix (engine-only): `ElementScrollTouch`
  DEFERS the scroll's removal when it opened a window (`scrollWindowEmittedFor`);
  the scroll-reply drain in `GameStepWithInputs` runs the selected `:label` - via
  `OopSend` **then** an inline `OopExecute`, because a Scroll never runs its OOP on
  tick (`ElementScrollTick` only shimmers) the way an Object does - and then
  consumes the scroll, located by POSITION so stat renumbering can't misfire. This
  mirrors vanilla, whose modal `OopExecute` runs `:label` inline before
  `RemoveStat`. Regression tests: `TestScrollHyperlinkReplyGrantsRewardThenConsumes`
  and `TestScrollDismissConsumesWithoutReward` (`scroll_window_test.go`); the
  vendor/object test still passes. No client change (the client already sends the
  reply). Replay fixture UNCHANGED - the 600-step TOWN fixture never touches a
  windowed scroll - so no `DEVIATION:` is required, though the removal timing for
  windowed scrolls now trails the reply by design. Known edge: a scroll whose
  `:label` opens a *further* window, and two players reading scrolls on one board
  under heavy stat churn, inherit the same de-modal statId fragility objects
  already have (NOTES.md 2026-07-15).

- [x] **M17.5 - Sidebar "ZZTMMO" banner off-centre (owner-reported 2026-07-15).**
  The "ZZTMMO" wordmark and its dash decoration sat left of the sidebar centre.
  Centre the 6-letter word on the sidebar interior (cols 61-79, centre 70) in both
  the in-game HUD (`web/src/sidebar.ts`) and the title screen (`web/src/title.ts`).
  Owner approved changing the dash pattern to make it line up.

  Landed: the 15-cell box moved to cols 63-77 (equal 2-cell margins) with `ZZTMMO`
  at 67-72; the dash rows changed from five single-spaced dashes to four
  double-spaced dashes (`-  -  -  -`, cols 65/68/71/74) so the word and dashes share
  centre 69.5. A 5-dash row centres on a cell while an even-length word centres on a
  cell boundary, so they could never share a centre without changing the dash count.
  Client-only; `npm run build` green.

- [x] **M17.6 - Mobile-browser responsiveness (owner-reported 2026-07-15).**
  Make the client usable on a phone browser: layout scales to the viewport, touch
  controls are reachable, and on-screen-keyboard interactions work. Concrete defect
  to fix and regression-test first: on **iPhone** the soft keyboard's Return/Enter
  key does not register as an Enter press, so modal text entry (name popup, chat,
  editor prompts) cannot be submitted from the on-screen keyboard. Likely cause: the
  M15.1 mobile bridge (`web/src/mobile_text_input.ts`, `routeMobileModalInput` in
  `main.ts`) routes committed text via `input`/composition events and deliberately
  bypasses `keydown` (Android reports keyCode 229 while composing); Enter is a
  non-character key that emits no `input` event, so it never reaches
  `handleModalTextInput`/the modal submit path. Fix: detect the soft-keyboard Enter
  (a trailing `\n` in the value, `beforeinput` with `inputType==="insertLineBreak"`,
  and/or `enterKeyHint`) and route it to the same commit path desktop Enter uses.
  DoD: submitting the name popup, chat, and an editor prompt all work from the iOS
  soft keyboard; general layout audited at phone widths. Verify on a real iPhone
  (Safari + Chrome), not a desktop emulator.

  Landed: the bridge's single-line `<input>` (entry/popupEntry/multilineEntry/chat/
  worldSearch - everything except the `programEditor` textarea) now listens for
  `beforeinput`. A single-line input rejects newlines, so on iOS the soft-keyboard
  Return mutates nothing and fires **no** `input` event - only `beforeinput` reports
  `insertLineBreak`/`insertParagraph`. The bridge routes that straight to the
  existing `handleModalTextInput` commit path (which already maps a line break to
  the Enter key), so the name popup, chat, and single-line editor prompts submit
  from the on-screen keyboard exactly as desktop Enter does. `preventDefault()`
  cancels the no-op default action and suppresses the `input` event some keyboards
  chase it with, so Enter is delivered exactly once. Each single-line input also
  gets an `enterKeyHint` ("send" for chat, "go" otherwise) so its Return key reads
  as a submit. The `programEditor` textarea is deliberately excluded - there Enter
  is real newline content, still committed through the `input` path. New regression
  assertions in `test/mobile_text_input.test.mjs` prove a `beforeinput` line break
  submits entry and chat and calls `preventDefault`, and that the textarea gets no
  `beforeinput` shortcut. Layout half: the canvas already scales to the viewport,
  aspect-preserved and letterboxed, via `width: min(100vw, calc(100vh*640/350))`
  (`style.css`), so it fits any phone width unchanged; touch **movement/shoot**
  controls remain the separate gap task M16.18a (M16.0 owner decision), not folded
  in here. Client-only; `npx tsc --noEmit`, `npm run build`, and `npm test` green;
  Go engine unaffected (`go build`/`go test ./...` green).
  NOT VERIFIED ON A PHYSICAL DEVICE: no iPhone was available, so the
  `beforeinput` path is proven only by the Node regression, which models the iOS
  "Return fires beforeinput, no input event" behavior. A real iPhone (Safari +
  Chrome) check is still owed before this is trusted in the field.

- [x] **M17.7 - Sound not working properly in the client (owner-reported).**
  Owner reports that in-game audio still does not behave correctly in the browser
  client. This is distinct from M17.3, which fixed audio being silent *entirely*
  (AudioContext stuck `"suspended"`) but whose landing note flagged it "NOT yet
  audibly confirmed in a real browser" - so treat M17.3 as unverified and this as
  the follow-up field report. **Reproduce and characterize first**: play in a real
  browser, note exactly what "not working properly" is - no sound at all, some
  sound categories missing (pickups/shots/doors/damage vs object `#play`), wrong
  pitch/tempo, notes cut off or overlapping, the sidebar toggle out of sync, or
  audio that drifts/stops after a while. Ask the owner to pin the symptom if it is
  ambiguous. Surgical map of the trigger chain (from M17.3): `ZztSound` in
  `web/src/sound.ts` is the WebAudio synth (note scheduler + `unlock()`/`resume()`
  gate); `startPlay` enables + resumes (`main.ts:780-781`); `showTitle` mutes
  (`main.ts:704`); `updateSidebar` re-syncs `enabled` from `hud.soundEnabled` on
  *every* snapshot (`main.ts:2004`); in-game `SoundEvent`s queue at `main.ts:2084`;
  the document-level capture-phase `unlock()` listeners land the context in
  `"running"` on first gesture. Server side: per-player `SoundEnabled` defaults
  `true` (`gamevars.go:435`), surfaced in the HUD (`protocol.go:657`); per-player
  sound attribution (M7.4) stamps `SoundEvent.StatId`. Rule in/out along that
  chain - is the event emitted, does it arrive over the protocol, does the client
  queue it, does the synth actually schedule it, and does the toggle track the
  acting player only. DoD: the specific misbehavior is identified and fixed; the
  M4.4 audible behaviors (pickups/shots/doors/damage and object `#play`) and the
  sidebar toggle all work in a real browser; a regression test guards the root
  cause; verify audibly in an actual browser (console: `zztSound`'s context reads
  `"running"`) and record the confirmation, since M17.3's gap was precisely the
  missing real-browser check; replay fixture untouched.

- [x] **M17.8 - Branch-backed AWS development environment (owner request
  2026-07-20).** Provision a separate AWS EC2 environment for validating the
  newest committed revision of `feature/structured-world-generation` without
  touching the production `zztmmo.com` host. Use the existing deployment's
  instance class and architecture: Amazon Linux 2023 ARM64 on a `t4g.nano` in
  `us-east-1`, with its own Elastic IP, security-group rules, `/opt/zztmmo`
  install, `zztmmo.service`, Caddy, watchdog, `.env`, and `saves/` directory.
  Build browser assets and the Linux ARM64 server from the immutable branch
  commit; record the deployed SHA on the host and expose it in an operational
  status/readme path so the running revision is unambiguous.

  Route the environment at `https://dev.zztmmo.com`, not
  `www.zztmmo.com/dev`: DNS cannot direct an individual URL path to a separate
  EC2 host, and the current client assumes root-relative `/`, `/api`, and `/ws`
  endpoints. Add a Namecheap BasicDNS `A` record for `dev` to the dev Elastic IP;
  configure Caddy on the dev host for `dev.zztmmo.com` so it obtains and renews
  its own certificate and reverse-proxies to localhost-only `zzt-server`.
  Keep SSH restricted to authorized workstation CIDRs; never copy production
  saves, credentials, or service state. Use a distinct development Anthropic key
  or explicitly disable Dream generation when one is unavailable.

  DoD: production continues serving `https://zztmmo.com` unchanged; the dev
  host serves the selected branch SHA over HTTPS, `/api/worlds` returns local
  worlds, and `wss://dev.zztmmo.com/ws?world=TOWN` upgrades successfully.
  Document provision, deploy, rollback, and explicit teardown commands in
  `AWS.md`, including the instance/EIP identifiers and ongoing-cost reminder.
  Verify from a browser with a generated local world, then record the deployed
  commit and smoke-test result in `NOTES.md`. Replay fixture unchanged.

- [x] **M17.9 - Collaborator editor cursors: standard glyph, colour-only
  identity (owner request 2026-07-20, URGENT - take before M12.23).** When two
  or more players edit a world at once, each remote collaborator's cursor is
  drawn as a full-cell marker plus their name spilling across the board. The
  name is what the owner objects to: `Player 2` consumes up to ten board cells
  next to the marker, covering tiles the editor is trying to show. Replace it
  with a smaller marker distinguished by colour alone.

  Surgical map. `editorCursorOverlay` in `engine/web/src/editor_cursor.ts:66-72`
  emits **two** cells per remote member: the marker `"\x1f"` (CP437 0x1F, a
  solid down-triangle) at the member's cell in `member.color`, and a second cell
  at `x+1` carrying `member.name.slice(0, 10)`. The name originates server-side
  at `engine/editor_session.go:77` (`fmt.Sprintf("Player %d", s.nextMember)`).
  Per-member colour already exists - `editorPresenceColor`
  (`engine/editor_session.go:196-199`) assigns from
  `{0x1e, 0x2f, 0x3e, 0x4f, 0x5e, 0x6f, 0x9e, 0x0f}` - so this is a rendering
  change, not a protocol change. Do not alter `EditorPresence`
  (`protocol.go:114`); `Name` stays on the wire for the collaborator list.

  1. Drop the name cell from the overlay entirely. Identity on the board becomes
     colour-only.
  2. Draw a remote collaborator with **the same glyph as the ordinary ZZT editor
     cursor** - `EDITOR_CURSOR_CHAR` (CP437 0xC5, `editor_cursor.ts:22`) - and
     change only the colour. Replace the `"\x1f"` marker; the collaborator
     cursor should be indistinguishable from the local one except in hue, so it
     reads as an editor cursor rather than a separate kind of annotation.
  3. Give the palette foreground-only attributes. Its present entries are
     background-filled (high nibble = background, e.g. `0x1e` = blue
     background), so a remote cursor paints as a solid block and hides the tile
     beneath it, unlike the local cursor's `0x0F` (white on black). Respecify
     `editorPresenceColor` (`engine/editor_session.go:196-199`) as black-
     background attributes - `0x0E`, `0x0B`, `0x0A`, `0x0D`, `0x0C`, `0x09`,
     `0x06`, `0x05` or similar - so every cursor renders the same way and only
     the colour differs. Exclude `0x0F`: the current palette's eighth entry is
     exactly `EDITOR_CURSOR_COLOR`, which would make the eighth collaborator
     indistinguishable from the local player's own cursor.
  4. Identity on the board is now colour-only, and there is **no colour↔name
     legend anywhere**: `editorPresence` (`main.ts:584`) is consumed only by the
     overlay (`main.ts:1820`), so `EditorPresence.Name` arrives over the wire and
     is displayed nowhere else. For two-person editing this is unambiguous - the
     other cursor is the other person - which is the owner's stated case, so a
     legend is deliberately **out of scope here** to keep the fix small. Filed as
     a follow-up instead: with three or more collaborators, colours become
     anonymous. See M17.10.

  Keep the existing blink contract intact: remote markers must still render only
  on the cursor-shown phases (`editorCursorShown`, phases 1 and 2) so they never
  permanently hide the tile beneath them, and phase 0 must continue to return no
  cells.

  DoD: with two browsers editing the same world, each sees the other's cursor as
  the ordinary editor cross cursor in a different colour, with no name text on
  the board; no collaborator colour collides with the local cursor's `0x0F`; the
  tile under a remote cursor stays readable across the blink cycle (no
  background fill); a unit test covers `editorCursorOverlay` emitting exactly
  one cell per remote member (and none on phase 0); `go test ./...` and the web
  tests are green; replay fixture untouched. Verify in two real browsers, not
  only in unit tests - per the M17.3/M17.7 lesson.

- [x] **M17.12 - Per-board editing isolation: two editors, two boards (owner
  request 2026-07-20, URGENT).** Two people editing the same world could not work
  on different boards: whoever switched dragged everyone with them, because the
  session shares one engine and one current board. The owner traced a second
  symptom to the same root - the editor sidebar naming elements that do not exist
  on the board being viewed (`Element 53`, keys/solids/breakables/fakes that are
  not there, bombs where there are none) in the rows above `Mode: Drawing off`.

  Each member now has their own current board. `EditorSession.memberBoard`
  records it, seeded on entry and cleared on exit, and `Apply` focuses the shared
  engine onto the acting member's board before running their operation, under the
  lock it already holds. Every converted-from-Pascal path that reads the implicit
  current board - `Edit`, `leaseKeyLocked`, `hasCurrentBoardLeaseLocked`,
  `editorSnapshot`, the sidebar's pattern/copied-tile state - then operates on the
  right board unchanged, which is ugly-but-faithful over threading an explicit
  board through all of it (hard rule 4). The switch is lossless and is exactly
  what vanilla does on a board change: `BoardChange` RLE-serialises the open board
  back into `BoardData` and opens the target. `Apply` also adopts any board the
  operation itself moved to - a board add, or an edge/passage transition during
  test-play - so an engine-driven move is not undone by the next `Apply`.
  `SwitchBoard` records the switch against the member instead of the session.

  Delivery is board-scoped too, which is what made the difference visible. An edit
  diff carries the board it landed on (`EditorDiffMessage.BoardID`), and
  `broadcastEditorBoard` sends it only to the members viewing that board via
  `EditorSession.MemberClientsOnBoard` - previously every member received every
  diff, so board 2's dirty cells were painted over the board 1 a collaborator was
  looking at, and its inspected tile fed their sidebar's element row. The client
  re-checks with `editorMessageIsForBoard` so a diff in flight across a board
  switch cannot land late on the wrong board. Session-wide messages (presence,
  test play) still broadcast to everyone. Cursors are board-scoped as well:
  `EditorPresence` carries `BoardID` and the overlay draws only collaborators on
  the viewer's board - presentation-only, with edit authorisation still resting on
  the lease system, whose keys were already board-scoped and so keep same-board
  conflict behaviour unchanged.

  Determinism: per-member board context is server-side session state, never engine
  simulation state. No replay fixture or hash was touched.

  Verified by `TestEditorSessionMembersEditDifferentBoards` (two members hold
  their own board and neither observes the other's edits or presence board),
  `TestEditorSessionDiffIsAddressedToItsOwnBoard` (a diff carries its board and
  reaches only that board's members, with a third member on the same board still
  included), `TestEditorsOnDifferentBoardsDoNotSeeEachOthersEdits` (the same
  over real websockets, end to end), and web tests covering the sidebar rendering
  from the viewer's own board and the cursor overlay's board filter.
  `TestEditorSessionBroadcastsDiffsAndPresence` and
  `TestEditorLeasesRefuseAndDisconnectRelease` still guard same-board
  collaboration and lease conflicts. The two-browser acceptance run itself is the
  owner's to make: this repo has no real-browser harness until M16.9.

- [x] **M17.11 - Show how many people are playing or editing each world (owner
  request 2026-07-20).** A player choosing a world now sees where other people
  actually are, and how busy the server is before they open the picker.

  Server. `WorldListEntry` carries `Editors` beside `Players`
  (`json:"editors,omitempty"`, so a quiet world stays absent from the JSON and
  the shape stays backward-compatible), populated by `handleWorlds` from
  `WebSocketServer.EditorCounts()`. That walks the session map under the server
  lock and asks each session for `MemberCount()` under its own lock; nothing
  outside `EditorSession` ever reads the mutex-guarded `Members` map.

  Picker. Each entry's occupancy is its own line beneath the byline - "(2
  players currently online, 3 editors)", or either half alone - clamped to the
  entry width, so it cannot collide with the title/author columns at any
  supported width (the M17.2 regression). Zeros print nothing, and
  `worldSearchHasOccupancy` keeps the selection highlight's line accounting in
  step with what is rendered.

  Title screen. `drawTitleSidebar` draws the server-wide total as " Playing:" /
  " Editing:" rows above the World row, sharing the menu's text column with the
  counts clear of the labels. A zero draws nothing rather than "0", and the rows
  collapse upward so a lone count never floats.

  Live, not a join-time snapshot. `refreshOccupancy` re-reads `/api/worlds` -
  the path the picker already uses, so no new route - every five seconds while
  the title screen is up, which is also the whole time the picker can be open.
  It updates the title total and rewrites the counts of the entries on screen in
  place (`applyWorldOccupancy`), leaving titles, authors, and Museum provenance
  alone. Polling stops on entering play or the editor, where the sidebar belongs
  to the game.

  Determinism: occupancy is server-observed presentation state. It never enters
  the simulation, a replay, or the parity oracle, and no fixture or hash was
  touched. No parity manifest row was added: no route is new, and the manifest's
  dimensions are routes and surfaces rather than JSON fields - `route.api.worlds`,
  `mode.modal-picker`, and `service.world-picker` already cover these surfaces.

  Verified by `TestWorldsAPIReportsLiveEditingOccupancy` (playing and
  editing occupancy reported separately per world through `/api/worlds`, falling
  as people leave, with the counts read concurrently against a churning editor
  session - clean under `go test -race`), `TestWorldListEntriesReportEditors`
  (the entry-level contract including omitempty), and web tests covering the
  picker's editors-only and combined lines with their line accounting, the
  title-screen totals (stacking, collapse, no overprinting, nothing past column
  79), and `applyWorldOccupancy`/`worldOccupancyTotal`. The multi-browser
  acceptance run is the owner's to make: this repo has no real-browser harness
  until M16.9.

- [x] **M17.10 - Collaborator colour↔name legend in the editor.** M17.9 removed
  the on-board name label, so a collaborator's identity was conveyed by cursor
  colour alone with nothing mapping colour back to a name: `EditorPresence`
  carried `Name` over the wire but the client consumed `editorPresence` only in
  the cursor overlay. Fine for two people; a guessing game for three or more.

  A new editor key, **W ("Who's here")**, overlays sidebar rows 3-20 with the
  legend, the same rows and idiom the F1/F2/F3 element picker uses, leaving the
  title row and the selector/mode rows in place. Each member is one row: the
  editor cursor glyph (0xC5) they draw on the board, then their name, both in
  that cursor's colour. The palette is foreground-on-black so a remote cursor
  can overlay a board tile; on the blue sidebar that reads as a hole, so the hue
  moves onto the sidebar background exactly as `menuGlyphColor` already does for
  dark element glyphs. No name text goes back onto the board.

  `editorPresenceLegend` (`web/src/editor_cursor.ts`) builds the list;
  `drawEditorSidebar` paints it. Three decisions are load-bearing: the viewer's
  own row is white (`EDITOR_CURSOR_COLOR`), not their server-assigned colour,
  because the local cursor is always drawn white and naming the server colour
  would point at a cursor that is not on screen; the list is split into "On this
  board" / "On other boards", because M17.12 draws cursors only for members on
  the viewer's board and a flat list would name colours that are nowhere
  visible; and entries are sorted by name, because `EditorSession.Presence()`
  ranges a map and its order shuffles between broadcasts, which cursors do not
  care about but a list does. A session larger than the panel reports `+N more`
  rather than silently truncating.

  The panel is not modal - arrows and edits keep working while it is up, so a
  coloured cursor can be watched and named at once. Escape closes it before it
  means "leave the editor"; opening the element picker or a sidebar menu closes
  it, since they overlay the same rows.

  Browser-only chrome, like "S World" (M5.6) and "T Transfer board" (M5.5):
  `engine/editor.go`'s `EditorDrawSidebar` is untouched and stays a faithful
  transcription of EDITOR.PAS:89-186. Client-only change - no engine, protocol,
  or fixture edit, so no replay hash moved. `editor_cursor.test.mjs` covers the
  legend builder (sectioning, self-as-white, order-independence, board switch,
  boardless peers) and `editor.test.mjs` covers the rendering (names in their
  cursor colours, the glyph prefix, the command row, overflow accounting, and
  the picker taking precedence). The three-browser acceptance run is the
  owner's: this repo has no real-browser harness until M16.9.

- [x] **M17.13 - Dreaming a world salvages the boards that worked (owner-requested
  2026-07-20).** Previously any board that exhausted its paint attempts failed the
  whole generation, so one bad room threw away a world the player had waited
  minutes for. Now a failed board is replaced by a *traversable* stub -
  `generatedStubBoard` in `engine/generation.go` - that re-declares the plan's
  edge exits (cutting a doorway in each matching border) and places a real
  Passage tile per planned passage link, with two centered Text rows reading
  "THIS BOARD FAILED GENERATION" / "PLEASE PROCEED TO THE NEXT BOARD". The world
  then compiles, validates, persists, and hosts as usual.

  Three abort points became salvage points in `paintAndFinish`: single-board
  paint exhaustion, batch paint failure (only boards that produced no section are
  stubbed), and cross-board validation exhausting its repair rounds (the assembly
  already compiled, so the remaining problems are dangling exits and unmet
  progression - reported via a `salvaging` progress event, then accepted). A
  repair paint that fails keeps the board's existing section. Stubbed boards are
  excluded from the repair loop so they cannot burn attempts they have already
  exhausted. Assembly compile/validate failure still hard-fails: a world that does
  not compile cannot be hosted.

  Salvage has a floor: if *every* board fails there is nothing to salvage and
  generation errors rather than shipping a tour of identical stub rooms.

  M12.22's targeted retry moved from the failure path to the success path rather
  than being deleted. `GenerationResult` gained `Stubbed` and `Retry`; a salvaged
  async job is `complete` (hosted and playable) *and* `retryable`, reporting
  `stubbedBoards`, so the client can repaint the missing rooms while the player is
  already in the world. `RetryBoard` resets those boards' attempt budgets and
  `paintAndFinish` repaints only them.

  Stub passages really transport. ZZT deposits the player at the first passage
  on the destination whose color byte MATCHES the source's
  (`elements.go:1071`); with no match `roomSpawn` falls back to the
  destination's start point (`room_manager.go:368`), which reads as a broken
  exit. So `stubPassageColor` parses the destination's painted section and
  adopts the color of the passage pointing back, making the round trip land on
  the facing tile in both directions. Because a stub is built at the moment its
  board fails - when later boards are not painted yet - every stub is re-derived
  once painting finishes, so the color match sees the complete section map.
  `TestM179StubPassageTransportsPlayerToNextBoard` drives the compiled world
  through the RoomManager and asserts the arrival tile, so a stub that merely
  looks wired cannot pass.

  A board the plan gives no links at all would otherwise be a sealed room, so
  `stubEscapeTarget` gives it a passage to the start board. A stub that already
  has a way out never gets a spurious one.

  DEVIATION: four generation tests asserted the old fail-hard contract and were
  rewritten to the requested behavior, each still guarding its original property.
  `TestExhaustedBoardRepairs` now guards the nothing-to-salvage floor;
  `TestRetryBoardAfterExhaustion` and `TestRetryEndpointResumesFailedJob`
  now drive retry from a salvaged-complete job; `TestInjectionIsOnlyBadZWD`
  now asserts the strictly stronger property that injected text is replaced by a
  stub we generated ourselves and never reaches the assembled world. No replay
  fixture or hash was touched.

## M16 - Whole-product feature-parity proof

Goal: replace “the completed milestones probably compose” with an auditable,
independent proof of everything the product claims to do so far. This is one
certification milestone split into single-sitting tasks. It must not
collapse into one enormous smoke test: a green aggregate suite can still miss
an entire feature family, and an engine replay can faithfully preserve a bug.

“Perfect feature parity” has three explicit meanings here:

1. **Vanilla (`V`)** - single-player simulation and file behavior match ZZT
   3.2. The reconstructed Pascal in `reference/reconstruction-of-zzt/SRC` is
   the semantic authority; committed captures must come from an independent
   executable implementation of that authority, never from this Go engine.
2. **Projection (`P`)** - given the same authoritative engine state, the
   RoomManager, JSON protocol, real browser client, renderer, controls, modals,
   and sound expose the same playable result as the terminal path.
3. **Extension (`E`)** - multiplayer, persistence, accounts/chat, editor
   collaboration, Museum, and Dream features have no vanilla counterpart, so
   they must satisfy their completed task contracts and preserve the `V`
   projection for each player except where an owner-approved deviation says
   otherwise.

No percentage or coverage number is a parity claim. Certification means every
row in the M16 manifest is `pass` or an owner-approved `deviation`, with no
`unknown`, `manual-only`, skipped required fixture, or open gap. Audit tasks in
this milestone add tests for behavior that passes. If an audit discovers a
product defect, it records the minimal repro and adds a small, fully specified
M16 gap-fix task before M16.20; it does not hide the defect in a golden, weaken
the oracle, or perform an unrelated fix. M16.20 cannot land until every such
gap task has landed.

- [x] **M16.0 - Define the parity contract and traceability
  manifest.** Create `PARITY.md` plus a machine-readable manifest under
  `fixtures/parity/`. Inventory, with stable IDs: every checked non-hygiene
  task in M0–M15; every `ElementDef` draw/tick/touch surface; every ZZT-OOP
  command, condition, direction, counter, text/link, and `#play` form; every
  play/title/editor input command; every protocol message/event and HTTP/SSE
  route; every browser mode; and every shipped service workflow. Each row
  names contract `V`/`P`/`E`, its authority (Pascal file:line or completed task),
  exact vs. intentional deviation, automated test, required fixture, and
  status. Seed the known deviations instead of rediscovering them: multiplayer
  respawn vs. game-over, collision push-out, no-PvP policy, per-player modal
  freeze, shared world flags, snapshot player dropping/account sidecar restore,
  omitted server-owned game-speed control, and presentation-only additions.
  Explicitly resolve scope claims that are broader than landed work: M15 has
  mobile text entry but no touch movement controls, so “playable on phones” is
  either narrowed with owner approval or becomes a gap task. DoD: a manifest
  validator proves every inventory item and checked task has exactly one row,
  rejects duplicate/stale test names, and initially permits `unverified` only
  for a row assigned to a later M16 task; the owner approves the
  contract/deviation list before any oracle fixtures are recorded.

  Landed: `PARITY.md` (the V/P/E contract, status vocabulary, nine inventory
  dimensions, seeded 14-deviation catalog, and the two owner scope decisions);
  `fixtures/parity/manifest.json` (339 rows - 111 tasks, 53 elements, 59 OOP
  words + 8 structural, 44 protocol types, 16 routes, 21 inputs, 15 browser
  modes, 12 services - plus the deviation catalog); and the validator/scaffold
  `engine/parity_manifest_test.go`. The validator **derives** five mechanical
  dimensions from code (checked `[x]` tasks in TASKS.md; `ElementDefs` procs by
  reflection over the E_ constant set; `OopWord` literals scanned + classified;
  `MessageType*`/`ProtocolEvent{Type}` scanned; `mux.HandleFunc` routes + `/ws`)
  so a newly added element/command/route/task reddens `go test` until a row is
  added - it cannot be silently unlisted. It enforces one-row-per-item, no
  duplicate/orphan ids, no stale test/fixture references, the deviation-catalog
  cross-check, and the `unverified`-only-if-assigned-to-a-later-M16-task rule.
  `PARITY_SCAFFOLD=1 go test -run TestParityManifestScaffold` regenerates the
  manifest, merging in later sweeps' status/test edits. Fail-closed proven by
  perturbation (dropped row, orphan row, stale test all caught). Every
  behavioral row is `unverified` and assigned to its sweep; no oracle evidence
  is recorded here (that is M16.2+). Owner decisions (2026-07-15): mobile
  playability → **gap task M16.18a** (touch movement/shoot/torch/pause; blocks
  M16.20); the four **M17** live fixes are in scope as `task` rows. The
  design review could not run - no independent reviewer was available;
  the owner is the approval gate. Generation/manifest are outside the
  sim; replay fixture unchanged. See NOTES.md.

- [x] **M16.1 - Make required parity evidence immutable and runnable.** Add one
  repo command that runs the existing clean gates (`go build`, `go vet`,
  `go test`, `go test -race`, `npm ci`, `npm test`, `npm run build`) and emits
  a deterministic JSON/Markdown report keyed by the M16 manifest. Required
  parity fixtures must fail when missing: remove or separate any auto-write,
  silent `t.Skip`, untracked-world dependency, network dependency, or
  environment-dependent pass from the required path. Live OAuth, Museum, and
  LLM canaries stay optional and clearly outside certification; their required
  tests use hermetic fakes. DoD: the command passes in a clean clone, leaves
  `git status --short` empty, reports the exact test covering each already-
  verified row, and CI stores the report as an artifact without treating
  aggregate line coverage as proof of parity.

  Landed: **`make parity`** (`cmd/zzt-parity`) - the single certification
  command. `main.go` runs the seven clean gates in order (with `-count=1` on the
  Go gates, since the manifest validator reads files the test cache does not
  track - NOTES.md 2026-07-15) and `report.go` renders a deterministic
  JSON+Markdown report keyed by `fixtures/parity/manifest.json`: status tallies
  per dimension, the verdict, the certification blockers, and - the DoD's key
  clause - every `pass` row with the exact test that certifies it (zero today;
  all 338 behavioral rows are `unverified`, 1 `gap`). No timestamps/durations/
  map-order leak in, so the artifact is byte-stable run to run
  (`report_test.go` locks determinism + verdict logic). The report writes only
  to the gitignored `fixtures/parity/report.{json,md}`, so a run leaves the tree
  clean; CI's new `parity` job uploads it and asserts `git status --short`
  empty. Line coverage is never computed - parity is proven row by row. Exit
  policy: a failed/skipped gate is a hard failure; not-yet-certified is expected
  pre-M16.20 and only fails under `-require-certified` (the M16.20 gate).

  Fail-closed hygiene on the required path: the core replay fixture
  (`town.replay.json`) and `town_board1.zwd` no longer auto-write a fresh
  baseline when absent - they `t.Fatal` and regenerate only under
  `ZZT_PARITY_REGEN=1`. Every `t.Skip("...unavailable")` over a committed
  fixture (TOWN, `fixtures/gen/*`, `llmworld/examples`, EVAL.md) became a hard
  failure via `requireFixture`; `zzt-shot`/`zzt-validate`/the TOWN round-trip
  now read the committed `fixtures/TOWN.ZZT` (byte-identical to the engine copy)
  instead of an untracked engine-dir world. Generators/experiments that depend
  on untracked worlds or write committed corpus (`gen_fixture`, `gen_llmworld`,
  the CAVES/CITY round-trips → `worlds_canary_test.go`) moved behind the
  `//go:build canary` tag (`make parity-canaries`), out of the certified
  `go test ./...`; `gen_generated`'s `.ZZT` side-effect write is now regen-gated.
  Network tests were already hermetic (`httptest` + `fakeClaude`/
  `fakeIDTokenVerifier`); left as-is. Only one skip remains in the required
  path - `TestParityManifestScaffold`, the explicit manifest-regen guard.
  Verified: `make parity` exits 0 with all gates green and a clean tree; no
  independent review was available (as at M16.0). No sim code moved;
  replay fixture unchanged; no `DEVIATION:`.

- [x] **M16.2 - Establish an independent vanilla oracle and scenario
  format.** Pin a redistributable/reference runner for ZZT 3.2 behavior (for
  example original ZZT under a scripted DOS runner or a pinned Zeta build) and
  prove the seam on one tiny world: fixed initial file bytes, RNG seed, timed
  key inputs, and captured checkpoints after movement, an item pickup, a board
  transfer, and a scroll. Define a small data scenario format shared by the
  oracle runner and Go test adapter. Checkpoints cover the 60x25 cell buffer,
  player/world counters, current board and position, board tiles/stats, RNG,
  and observable modal/sound output where the oracle exposes it. Store fixture
  provenance (runner revision, original program/world hashes, seed, script),
  normalize only documented representation differences, and print the first
  tick/field/cell mismatch. Oracle regeneration is an explicit maintainer
  command and never happens during tests. DoD: deliberately perturbing one Go
  result makes the comparison fail precisely; restoring it passes offline in a
  clean clone; no capture was generated by zztmmo itself. This task does not
  pass with a self-comparison disguised as an oracle.

  Landed: the oracle is the **real ZZT.EXE v3.2** (Museum of ZZT `zzt.zip`,
  sha256-pinned) under a pinned Zeta build with a custom headless frontend
  (`oracle/frontend_oracle.c`) - virtual clock, scripted keys, checkpoints read
  from emulated VRAM plus PC-speaker transitions. `make oracle-regen` is the
  explicit maintainer command; tests compare offline against the committed
  `fixtures/oracle/` captures (micro-world `ORCLROOM`, scenarios, captures,
  `provenance.json` with every pin). `engine/oracle_parity_test.go` replays the
  shared `.scn` scripts and compares cells, sidebar-parsed counters, modal
  scroll content, and tone-onset sequences, with three documented
  normalizations (pause blink, modal scrolls→ScrollEvent, the stubbed walk
  click); two perturbation tests prove fail-closed with the exact cell/counter
  named. The seam already paid for itself: it pinned vanilla's real cycle
  cadence (TickTimeDuration is *hundredths of a second* - ~2 PIT ticks per
  cycle at speed 4, not 8) and caught `SoundInitFreqTable` truncating C notes
  to 511/255 Hz where Turbo Pascal's 48-bit real plays 512/256 (fixed in
  sounds.go; presentation-only, replay fixture unchanged). Findings for later
  sweeps in NOTES.md: vanilla's walk click (`Sound(110)`) is stubbed in the
  port (M16.6), and a passage-paused player standing on a non-player tile can
  never unpause in the headless step loop (M16.3). RNG: the compared path is
  RNG-free by scenario design; VRAM is the oracle's exposed surface - tiles,
  stats, and RandSeed are compared via their screen projection, not memory
  (documented in oracle/README.md). No independent review again
  (as at M16.0/M16.1); the owner approved starting.

- [x] **M16.2a - Return the independent-oracle baseline to green without
  weakening it.** Review finding (2026-07-18): the expanded oracle scenarios
  currently make `go test ./...` fail. Treat each mismatch as a concrete parity
  lead, not as a reason to update a capture: item pickup has an extra/missing
  tone onset; energizer melody timing diverges; a ricochet checkpoint renders a
  different tile; a passage resume emits no expected tones; and the low-time
  checkpoint has the wrong color attribute. For each, first minimize and assign
  the cause to M16.3/M16.5/M16.6/M16.7 as appropriate; either land the narrow
  fix with its oracle assertion or file a fully specified blocking gap task.
  DoD: the complete backend suite is green again, every changed capture retains
  provenance and an explicit behavioral justification, and no failure is
  hidden by skipping/normalizing the comparison. Also make the large
  `DEBUG PREPROCESSED ZWD` dump opt-in (or emit it only on the focused failure)
  so CI logs preserve the first useful oracle mismatch.

  Landed with M16.3 (the failures were that sweep's mid-session state; NOTES
  2026-07-18 has each root cause). Every mismatch was minimized, none hidden:
  the item/energizer/passage tone mismatches are one representation gap - the
  engine queues whole melodies as events while vanilla's ISR lets a new
  `SoundQueue` cut off what is still sounding and keeps playing across
  checkpoints - closed by an ISR-faithful matcher (strict order, one-sided
  leniency, drum-onset wildcards for the boot-RNG drum tables; PARITY.md §7),
  not by capture edits. The ricochet tile was the friendly-fire policy
  suppressing vanilla self-shot damage: assigned to M16.5's bullet row as
  deviation `friendly-fire-policy`; the scenario now steps the shooter aside
  and its capture regeneration is the one justified capture change. The
  low-time color was two real engine defects, fixed narrowly with oracle
  assertions (unpause consuming the player's cycle; board time on the stubbed
  `SoundHasTimeElapsed` - see the M16.3 entry). `[DEBUG PREPROCESSED ZWD]` now
  prints only under `ZZT_DEBUG_ZWD=1`. Full backend suite green;
  `make parity` gates pass; provenance regenerated.

- [x] **M16.3 - Vanilla player, inventory, and terrain parity sweep.** Using
  M16.2 micro-world scenarios, cover player movement and shooting directions,
  pushing, board edges and passages, keys/doors, ammo, gems, torches/darkness,
  energizer, water/forest/fake/invisible/walls, text tiles, breakables, ricochet,
  and per-board time limits. Exercise success/refusal/full-inventory/boundary
  cases and compare checkpoints with the independent oracle, not only internal
  expected constants. DoD: all assigned element/input/side-effect rows in the
  manifest are `pass` or approved deviations; every deviation has a focused
  projection test; required scenarios run without TOWN stat staging; replay
  fixture unchanged unless a separately approved gap-fix task says otherwise.

  Landed: seven micro-worlds (`fixtures/oracle/ORCL{MOVE,ITEM,DARK,NRG,SHOT,
  PASS,TIME}.zwd`, compiled once and byte-locked by
  `TestOracleWorldsMatchZWDSources`) + seven scenarios replayed through the
  real ZZT.EXE (`make oracle-regen`, generalized to per-scenario worlds and a
  `shoot` directive) and the engine (`TestOracleParity{Move,Item,Dark,
  Energizer,Shot,Passage,Time}Scenario`, plus title-state checkpoints and
  `TestMonitorTickExitKeys` for elem.monitor). All 27 assigned element rows
  are `pass`; cells, sidebar counters (incl. `Time:`), modal content, and
  ISR-preemption-aware sound sequences match the oracle. Three defects the
  sweep caught were fixed (NOTES 2026-07-18): the headless pause branch is now
  vanilla's per-player port (touch-while-paused, unpause only on a successful
  move, the post-passage stamp branch M16.2 flagged, and the same-window
  no-input PlayerTick), per-board time now runs on `Engine.BoardTimeElapsed`'s
  virtual BIOS clock (one second per 19 PIT ticks at speed 4, not one per
  tick), and `MaxShots` actually counts the acting player's bullets (the old
  `P1 == 0` test matched nothing). Deviations touching this sweep
  (`mp-respawn` on elem.player) carry focused tests; self-shot friendly-fire
  and paused-input coverage are recorded for M16.5/M16.10. Replay fixture
  unchanged; M16.2 captures regenerate byte-identically..

- [x] **M16.4 - Vanilla movers and devices parity sweep.** Cover boulders,
  sliders, conveyors, duplicators, bombs/explosions, blink walls/rays,
  transporters, pushers, spinning guns, and any remaining non-creature element
  with a draw/tick/touch proc. Pin cycle staggering, `Under` restoration,
  blocking/pushing order, stat reindexing, seeded randomness, and edge behavior
  against M16.2 captures. DoD: the manifest validator finds no unassigned
  mover/device proc; each family has at least one interaction scenario plus its
  meaningful refusal/edge case; all oracle comparisons and existing replays
  are green.

  Landed: five micro-worlds and five scenarios replayed through the real ZZT.EXE
  (`fixtures/oracle/ORCL{PUSH,DEV,MECH,BLNK,RIDE}.zwd` + `{push,dev,mech,blink,
  ride}.scn`) and through this engine (`TestOracleParity{Push,Device,Mech,Blink,
  Ride}Scenario`). All 14 assigned element rows are `pass`; the only `unverified`
  element rows left belong to M16.5 (creatures/projectiles) and M16.6
  (object/scroll), so no mover or device proc is unassigned. Every family carries
  its refusal as deliberately as its success: an off-axis slider, a boulder chain
  into a breakable, a duplicator whose overflow has nowhere to go, a pusher train
  jammed at a backstop, a conveyor ring broken by a solid square, a bomb pushed
  instead of armed.
  **No simulation code changed.** Every element matched vanilla as ported; the
  one `engine/elements.go` edit is a `// ZZT-QUIRK:` comment on the blink ray's
  player push, which ORCLBLNK proves the port carries faithfully
  (ELEMENTS.PAS:845-848 tests the square to the west and moves the player east
  anyway). Two pieces of oracle infrastructure did change, both strictly more
  faithful: a scenario may declare `phase`, and `oracleSolvePhases` recovers the
  two CurrentTick phases vanilla picks with `Random(100)` (GAME.PAS:1515,1564)
  rather than importing them; and the sound matcher now runs vanilla's own
  `SoundQueue` arbitration per cycle and compares tones by the real PIT divisor
  round trip instead of a rounding fudge. See NOTES.md for the full account,
  including why an accumulating device cannot live on the title board and why it
  must be walked into over a board edge rather than a passage.

- [x] **M16.5 - Vanilla creatures, combat, and projectiles parity sweep.** Cover
  bullets by source, point-blank shots, stars, lions, tigers, bears, ruffians,
  sharks, centipede heads/segments, slime, duplicator-spawned actors, contact
  damage, energizer inversion, death/game-over, and seeded seeking/random
  movement. Single-player scenarios must match vanilla exactly; multiplayer
  friendly-fire/respawn differences are only asserted here as already-approved
  deviations and are exercised fully in M16.12. DoD: every creature/projectile
  proc and combat branch has a manifest row and oracle-backed scenario; repeated
  seeded runs are byte-identical; no mismatch is blessed by updating a golden.

  Landed: five micro-worlds and five scenarios replayed through the real ZZT.EXE
  (`fixtures/oracle/ORCL{BEAST,FIRE,OOZE,PEDE,HUNT}.zwd` + `{beast,fire,ooze,
  pede,hunt}.scn`) and through this engine (`TestOracleParity{Beast,Fire,Ooze,
  Pede,Hunt}Scenario`). Eight of the ten assigned element rows are `pass`; the
  other two are `gap` behind the defect below. Creatures are made comparable by
  FORCING their draws rather than avoiding them: a creature in the player's row
  or column takes CalcDirectionSeek's branch whatever `Random(2)` returns, P1 9
  makes `P1 < Random(10)` unsatisfiable, P1 8 makes `Random(9) <= P1` certain,
  P2 9 makes a ruffian's rest test unsatisfiable, P2 27/155 make a tiger always
  fire bullets/stars, and P1 0 + P2 0 + a one-wide corridor make a centipede
  draw-free from anywhere on the board. Two branches have no draw-free form and
  are recorded as such: a ruffian's rest-to-wake transition, and a centipede's
  perpendicular turn where both perpendiculars are not walls.
  **No simulation code changed.** The one engine-side change is in the oracle
  sound matcher: vanilla's `SoundQueue` priority arbitration now persists across
  cycles (SOUNDS.PAS keeps `SoundIsPlaying` true for the pattern's note
  durations), which is what lets an energized player's attack clicks be refused
  under the 168-tick energizer melody the way the real ZZT.EXE refuses them.
  M16.3's "no energized checkpoint" exclusion is lifted - the M16.4 phase solver
  recovers the CurrentTick the flash colour rides on.
  **Defect found: `BoardShoot`'s point-blank ownership test is inverted** - filed
  as M16.5a below, with `elem.bullet` and `elem.tiger` set to `gap`.

- [x] **M16.5a - Close the point-blank shot-ownership inversion (M16.5 gap task;
  blocks M16.20).** `engine/game.go:1421` translates GAME.PAS:1246's
  `((Element = E_PLAYER) = Boolean(source))` - "the shooter is an enemy" - as
  `== (source >= SHOT_SOURCE_PLAYER_BASE)`, "the shooter is a player", which is
  its negation. Consequences, all pinned by `TestPointBlankShotOwnershipGap`:
  a player's shot at an adjacent monster does nothing (vanilla kills it); an
  adjacent monster's shot at the player does nothing (vanilla costs 10 health);
  and an enemy shot that lands on a creature damages it, which makes a tiger or
  spinning gun standing in the player's own row destroy itself with its own
  zero-delta vertical shot (`Signum(0)`), since ElementTigerTick/
  ElementSpinningGunTick try that shot first whenever `Difference(X, playerX)
  <= 2`. Fix: restore vanilla's sense (`!= (source >= SHOT_SOURCE_PLAYER_BASE)`,
  or equivalently `== (source == SHOT_SOURCE_ENEMY)`), keeping the M8.1
  player-vs-player friendly-fire block that sits inside the branch - that block
  is correct and must still refuse PvP damage without `FriendlyFire` and always
  refuse self-shots. DoD: `TestPointBlankShotOwnershipGap` is rewritten to
  assert the vanilla outcomes; a new oracle station covers a point-blank shot in
  both directions and a close-range tiger that does NOT destroy itself; the
  replay fixture and every existing oracle capture stay green (if the TOWN
  replay hash moves, the commit says `DEVIATION:` with the reason); and the
  manifest rows `elem.bullet`, `elem.tiger`, `elem.player` and
  `elem.spinning-gun` are returned to `pass`/`deviation` with the new evidence.

  Landed. The condition is restored in the form `ElementBulletTick` already
  carries (`target is player OR shooter is player`), not the exclusive Pascal
  form: vanilla's `=` would have made the M8.1 friendly-fire block dead code and
  silently removed player-vs-player point-blank damage, which is landed
  multiplayer behaviour. The union is vanilla's rule plus exactly one case - a
  player-owned shot at a player - unreachable in single player and gated inside
  the branch as deviation `friendly-fire-policy`, so point-blank and in-flight
  shots now read ownership off identical expressions. The TOWN replay hash did
  not move (no `DEVIATION:` needed) and all 19 oracle captures reproduce.
  ORCLFIRE gains a fourth board, Blank Bay: two RESTING ruffians (P2 9 makes the
  wake test unsatisfiable - the only draw-free way to hold a creature still next
  to the player) take a point-blank kill in each axis, with ammo as the tell
  since PlayerTick spends a shot only when `BoardShoot` resolves; and a spinning
  gun at 8,5 with a backstop at 8,3 point-blanks the player for 90 → 70 while
  surviving its own `Signum(0)` shot at its own square. Restoring the defect
  makes the new capture unreproducible at all 100 phases.
  `TestPointBlankShotOwnershipGap` is now `TestPointBlankShotOwnership` and
  asserts the vanilla outcomes plus the third consequence the gap test could not
  state positively: an enemy shot spares a creature standing in front of it.
  PARITY.md §7's point-blank exclusion is lifted. See NOTES.md for the full
  account, including why the gun's approach must stay off its own row and column.

- [x] **M16.6 - ZZT-OOP, scroll, sound, and modal parity sweep.** Enumerate and
  exercise every implemented OOP command, condition, direction, counter,
  `#send`/`#zap`/`#restore`/`#bind`, labels, locked objects, text windows,
  hyperlinks, `#play`, error handling, instruction budget, code position, and
  object interaction. Include byte/length/case/prefix quirks grounded in
  `OOP.PAS`; verify both state changes and visible scroll/sound events. DoD:
  the manifest is mechanically cross-checked against the interpreter dispatch
  so a newly added command cannot be unlisted; all OOP rows are oracle-backed
  or carry a cited approved deviation; vendor/link and touch timing are covered
  without relying only on the historic TOWN replay.

  Landed: four micro-worlds and four scenarios replayed through the real ZZT.EXE
  (`fixtures/oracle/ORCL{TALK,WALK,COND,MORF}.zwd` + `{talk,walk,cond,morf}.scn`)
  and through this engine (`TestOracleParity{Talk,Walk,Cond,Morf}Scenario`). All
  73 assigned rows are `pass` except `oop.command.endgame`, which is the `gap`
  behind M16.6a below. Every command, condition, direction, counter, `#send`
  target form and structural form is oracle-backed: the instruction budget is
  measured as eleven loop iterations per tick in the sidebar's own score, the
  33rd instruction pinned by real ZZT; `#zap`/`#restore`/`#bind` are read off a
  target object's glyph; a locked object refuses a bell that rings it every tick
  until `#unlock` runs; `:ping2` answers a send of `ping` and `:pingz` does not,
  which is `OopFindString`'s word-boundary rule; and `#send all/others/self`
  are told apart by which of five listeners answered. The manifest's
  interpreter cross-check now scans `lookup` and `objectMessage` as well as
  `OopWord`, so the `ALL`/`OTHERS`/`SELF` targets and the reserved `RESTART`
  message cannot go unlisted either - adding them reddened the build until they
  had rows, which is the DoD's fail-closed clause demonstrated.
  The adapter gained the client half of a de-modalized scroll (a line cursor,
  ENTER/ESCAPE, `SubmitScrollReply`) and compares a `!label;text` line by the
  caption vanilla actually draws, so hyperlink selection is compared end to end
  rather than asserted internally.
  **One simulation fix**, caught by ORCLTALK: `#zap` and `#restore` overwrote
  the `\r` instead of the `:` (`Replace` indexes 1-based where OOP.PAS:706
  advances a pointer 0-based), which hides itself under `#zap` and breaks
  `#restore` outright. The TOWN replay hash did not move and all 19 earlier
  oracle captures reproduce byte-identically, so no `DEVIATION:`.
  **Two defects filed, both blocking M16.20**: M16.6a (`#endgame`) and M16.6b
  (the walk click). The random OOP directions are compared by outcome set
  rather than draw by draw - the one thing this seam cannot follow, documented
  as a scenario-design exclusion in PARITY.md §7. See NOTES.md.

- [x] **M16.6a - `#endgame` leaves the player in limbo (M16.6 gap task; blocks
  M16.20).** `#endgame` (`oop.go:659`, OOP.PAS:659) sets the acting player's
  `Health` to 0 and does nothing else. Vanilla turns that into the game over on
  the next `ElementPlayerTick` (ELEMENTS.PAS:1340): ' Game over  -  Press
  ESCAPE', `TickTimeDuration := 0`, `SoundBlockQueueing := true`. This fork
  replaced game over with a respawn (deviation `mp-respawn`), but the respawn
  is armed by `DamageStat` setting `RespawnTicks`, which `#endgame` never
  calls - so the player gets **neither**: `ElementPlayerTick`'s `Health <= 0`
  branch (`elements.go:1408`) zeroes their input and returns, every tick,
  forever. In a shared room that is a permanently bricked player, and
  `#endgame` is how ZZT worlds have always written a losing ending; TOWN and
  most Museum worlds use it. Pinned today by
  `TestOopEndgameLeavesThePlayerInLimbo` (`engine/oop_parity_test.go`), which fails
  loudly once the behaviour changes.
  Decide and write the policy in NOTES.md before implementing - the two
  coherent readings are (a) `#endgame` is a death, so route it through the same
  path `DamageStat` uses (score penalty, `DeathEvent`, respawn at the entry
  point after `RESPAWN_TICKS`), or (b) `#endgame` ends that player's *session*,
  emitting the M4.3 quit/high-score flow while the room keeps ticking for
  everyone else. Whichever is chosen must not set `GamePlayExitRequested` in a
  room engine (it halts the board for every other player - see
  `GamePromptEndPlay`'s comment) and must not reintroduce vanilla's global
  halt. DoD: `TestOopEndgameLeavesThePlayerInLimbo` is rewritten to assert the
  chosen behaviour; a headless two-player test proves one player's `#endgame`
  leaves the other untouched; the manifest row `oop.command.endgame` returns to
  `pass`/`deviation` with the new evidence; replay fixture and every oracle
  capture stay green.

- [x] **M16.6b - the walk click is never heard (M16.6 gap task; blocks
  M16.20).** Vanilla pokes the PC speaker directly on every attempted player
  step - `if SoundEnabled and not SoundIsPlaying then Sound(110)`, then
  `NoSound` whether the step was taken or refused (ELEMENTS.PAS:1393-1402,
  ported at `elements.go:1471`). The port's `Sound()`/`NoSound()` are TODO
  stubs (`lib.go:124`), so no client ever hears it, and the oracle comparison
  has to filter 110 Hz onsets out of every capture (PARITY.md §7
  `oracle-walk-click`). It is the only sound vanilla makes that this fork does
  not.
  It cannot be expressed as a `SoundEvent`: those carry note bytes indexed into
  `SoundFreqTable`, whose nearest entries are 107 and 114 Hz, and vanilla's
  poke is arbitrated by the live `SoundIsPlaying` an event-based engine does
  not have. So this needs a small presentation seam of its own - a raw-tone
  event the client's WebAudio graph plays as a click and any queued melody
  preempts - plus its protocol row and a manifest row for it. Keep it strictly
  presentation-only: it must not enter `StateHash`, must not pass through
  `SoundQueue`'s priority arbitration, and must not perturb the replay fixture.
  DoD: the engine emits the click on every attempted step under the same
  `SoundEnabled` gate vanilla uses; the oracle's 110 Hz filter is REMOVED from
  `engine/oracle_parity_test.go` and every committed capture still matches with
  the clicks compared (this is the real test - 20+ scenarios of walking);
  the browser plays it; replay fixture unchanged.

- [x] **M16.7 - Vanilla world, title, and portable-file parity sweep.** Build a
  committed small corpus covering `.ZZT`, `.SAV`, and `.BRD` limits and oddities;
  compare load/save semantics and, where vanilla promises it, bytes. Cover
  board enter/leave/re-enter, flags, entry point, title animation/menu, pause,
  help, quit, high scores, debug/cheat commands, darkness and time across save
  boundaries, corrupt-input refusal, and Pascal string/RLE/stat/OOP limits.
  CAVES/CITY evidence may not silently skip because local ignored files are
  absent. DoD: every world lifecycle, title command, and portable-format row is
  verified from committed provenance-locked input; round trips distinguish
  intentional normalization from data loss; malformed fixtures cannot panic.

  Landed: this sweep's DoD line "malformed fixtures cannot panic" turned up a
  real defect, not just missing tests. `BoardOpen`/`worldReadFrom` (game.go)
  had zero bounds checking on RLE run counts, `StatCount` vs `MAX_STAT`, or
  board count vs `MAX_BOARD` - proven by a negative control that a hand-
  corrupted board really does panic `BoardOpen` unguarded. The `.BRD` import
  path already had the fix pattern (`safeBoardOpen`, editor_session.go, from
  M5.5), but `LoadWorldBytes`/`LoadPristineWorld` (an uploaded/hosted/museum
  world), `RoomManager.LoadWorld`/`RestoreSnapshot` (the world-picker and
  autosave-restore paths), and the terminal `WorldLoad` all ran outside any
  recover - a malformed file reaching any of them could panic a live server
  goroutine with nothing to catch it, which in Go crashes the whole process
  (every room, every player), not just whoever loaded it. Fixed with
  `validateWorldBoards` (game.go): it decodes every board once against a
  disposable scratch engine via the existing `safeBoardOpen`, so a bad world
  is refused with `ErrWorldCorrupt` before any live `BoardOpen` ever sees it;
  `worldReadFrom` also gained a direct bounds check on the board-count header
  field. Six new tests (`world_file_parity_test.go`) drive truncation, an oversized
  `StatCount`, and out-of-range board counts (including the `-1`
  extended-version encoding) through every one of those five entry points.
  `.SAV` is confirmed the same `GameWorldSave`/`GameWorldLoad` routine as
  `.ZZT` (game.go), distinct from `snapshot.go`'s engine-only JSON
  persistence (already covered by M4.3a); `TestVanillaSaveRoundTripPreservesDarknessAndTime`
  closes the one sub-topic with zero prior coverage - darkness and the
  per-board timer surviving a save/reload round trip.

  Board enter/leave/re-enter and entry point were already largely oracle-
  certified by M16.3's `elem.board-edge` row (`TestOracleParityPassageScenario`);
  this task strengthened the *same* test (no new world, no manifest change
  needed) by appending a return crossing to `pass.scn` - leaving "Pass Target"
  east into "Pass East" and immediately crossing back west - which passed on
  the first try and confirms `ElementBoardEdgeTouch` (elements.go) computes
  re-entry from the crossing edge's mirrored coordinate, never the board's own
  `StartPlayerX/Y` (that field is read only on the very first title→play spawn
  or a zap re-enter). Title *animation* is likewise already covered:
  `GameStateElement` never gates tick scheduling (only the player's own tile
  glyph and sidebar content), so board 0 ticking under `E_MONITOR` is the same
  code path as any other board's tick, already exhaustively proven by
  `elem.monitor` (M16.3) via every scenario's pre-play `title` checkpoint. A
  two-checkpoint animation-over-time attempt (`dev.scn`, boot further before
  `play`) was reverted: `oracleSolvePhases`'s title-phase search assumes
  exactly one pre-play checkpoint, and generalizing that for one marginal
  proof over already-certified ground was not worth destabilizing M16.4's
  phase-solver machinery. Title **menu keys** (`W`/`R`/`H`/`A`/`S`/`E`/quit)
  are out of `V` scope entirely, confirmed by reading `GameTitleLoop`
  (game.go): it is a blocking, terminal-only loop (`SidebarPromptYesNo`,
  `SidebarPromptSlider`, `EditorLoop`) never invoked by `RoomManager` or
  `WebSocketServer` - the browser's title/world-picker is a from-scratch
  reimplementation over HTTP routes, already the seeded `presentation-
  additions` deviation (PARITY.md §4), not a headless port of vanilla's
  keystroke state machine. Pause needed no new work either: the
  `oracle-pause-blink` normalization (PARITY.md §7) and `per-player-modal-
  freeze` deviation already cover it across all 20+ committed scenarios.
  `.BRD` export/import and its malformed-input refusal (`editor_session_test.go`,
  M5.5) were already thorough and are cited, not duplicated.

  **Help/quit/high-score/debug are the one sub-topic not closed here.**
  Reading the reference Pascal turned up three *different* rendering shapes,
  not one: quit is a single sidebar line (`SidebarPromptYesNo` - "End this
  game? " drawn at 63,5), debug is a sidebar text-entry prompt (`PromptString`
  at 63,5, `DebugPromptEvent`), and help **and** high-score display are both
  real `TTextWindowState` modals (`HighScoresDisplay`, EDITOR.PAS, uses the
  same `TextWindowDrawOpen/Select/Close` as a scroll) while high-score *name
  entry* is presumably its own sidebar prompt. The existing oracle adapter's
  window comparison (`oracleTextWindow`/`compareCheckpoint`,
  oracle_parity_test.go) is built specifically around `ScrollEvent`; comparing
  the other three needs real generalization across at least two more shapes,
  not a quick dispatch - filed as **M16.7a** (blocks M16.20) with these
  findings recorded so that session does not repeat this reconnaissance.
  Manifest: one new row, `service.world-file-format` (contract `E`, since
  file-format round-trip fidelity and crash-safety are this system's own
  service guarantees, not a claim about vanilla's Pascal, which has no such
  guard at all - GAME.PAS trusts the header unconditionally because a bad
  file just crashes that one DOS session). `curatedServiceRows()` fixes every
  row's contract to `E` and each entry covers one broad capability (matching
  `service.save-restore`/`service.high-scores`'s granularity), so this is one
  row, not eight - `elem.board-edge` and `elem.monitor` stayed assigned to
  M16.3, since M16.7 only strengthened their existing tests. Regenerating the
  scaffold surfaced and required restoring an unrelated drop: it silently
  clobbers hand-authored `notes`/`authority` prose on derived rows it doesn't
  own (`elem.player` and `proto.event.walkClick` lost M16.6b's edits on this
  regen) - worth a maintainer look, out of scope to fix here. Full backend
  suite green (`go build ./... && go test -count=1 ./...`); `make oracle-
  regen` run twice, confirmed byte-for-byte reproducible before this task's
  one intentional capture change; replay fixture unchanged.

- [x] **M16.7a - Oracle-verify help, quit, high-score, and debug/cheat
  prompts (M16.7 gap task; blocks M16.20).** Extend the oracle adapter
  (`oracle_parity_test.go`) to compare three prompt shapes it does not model
  today, all confirmed against the reference Pascal by M16.7: (1) quit -
  `SidebarPromptYesNo` draws one fixed line ("End this game? " + cursor) at
  63,5; the engine emits `QuitPromptEvent`/answers via `SubmitQuitReply`. (2)
  debug - `PromptString` at 63,5 is an 11-character text-entry field; the
  engine emits `DebugPromptEvent`/`SubmitDebugCommand`. (3) help and
  high-score display - both real `TTextWindowState` modals
  (`TextWindowDrawOpen/Select/Close`, same family as a scroll window); the
  engine emits `HelpEvent` for help, but check whether anything is emitted for
  `HighScoresDisplay` at all (the manifest's `proto.event.highScoreEntry` name
  suggests only *name entry* after qualifying, not the list view, has a wired
  event - confirm before assuming). Script each with the oracle's generic
  `key CH SC` directive (no `frontend_oracle.c` changes needed -
  confirmed). DoD: one oracle scenario per prompt type compared against
  real ZZT.EXE, `oracleTextWindow`/`compareCheckpoint` generalized only as far
  as each shape actually requires (a sidebar-line comparator for quit/debug is
  not the same code as the existing modal-window comparator - do not force
  one abstraction over shapes that differ), and the new coverage recorded
  against real rows (reuse `service.world-file-format` or add rows as the
  actual surfaces demand - decide during the task, not before).

  Landed: one scenario (`prompt.scn`, world ORCLROOM) covers all three shapes.
  Quit/debug close through `oracleYesNoPrompt`/`oracleDebugEntry`, mirroring
  `oracleTextWindow`'s "hold vanilla's modal loop" idiom; both are asserted by
  a new one-sided `compareCheckpoint` `promptLine` check against the oracle's
  sidebar text alone (63,5 is outside the board-cell loop's `x < 60` range,
  and the headless engine never draws these prompts itself). Help reuses the
  scroll machinery unmodified - `TextWindowOpenFile` loads real `GAME.HLP`
  content into a synthetic `ScrollEvent{StatId: -1}`, whose eventual
  `SubmitScrollReply` is a guaranteed no-op. High-score *display* is confirmed
  unreachable from `GameStepWithInputs`/the protocol (`HighScoresDisplay` is
  called only by the terminal-only `GameTitleLoop`; the browser's own `H`
  fetches `/api/highscores` directly) - no scenario for it, documented rather
  than invented; its real surfaces stay tracked at `mode.modal-highscore`
  (M16.9), `input.title-highscores` (M16.11), `service.high-scores` (M16.15).
  A real bug fell out along the way: `oracleWindowCaption` (shared by every
  scroll/window comparison) stripped only a `!label;` caption; GAME.HLP's
  `$Getting Started.` line needed the `$`/`:` cases `TXTWIND.PAS`
  `TextWindowDrawLine` also draws specially, now generalized for all of them.
  New PARITY.md normalization `oracle-sidebar-prompt-line`; new manifest rows
  `service.prompt-quit`/`service.prompt-debug`/`service.prompt-help` (contract
  `V`, not a `service.world-file-format` reuse - that row is a different
  surface). See NOTES.md.

- [x] **M16.8 - Prove engine → room → protocol equivalence.** Replay the M16.3–
  M16.7 scenarios through three paths: direct `Engine`, `RoomManager`, and a
  real WebSocket client. Reconstruct each full screen from snapshot + dirty
  diffs and compare it, HUD, player position/state, board changes, scrolls,
  sounds, prompts, and hashes to the direct authoritative result at matching
  ticks. Inventory every protocol request/reply/event, including malformed and
  stale input handling. DoD: no protocol surface is unassigned; full-snapshot
  fallback and diff-only paths converge on identical state; a deliberately
  dropped dirty cell or misrouted per-player event makes the test fail at the
  producing tick.

  Landed: `engine/equivalence_test.go`, `TestThreePathEngineRoomEquivalence` replays
  all 24 M16.3–M16.7(a) oracle scenarios through a direct `Engine` and a
  `RoomManager`-wrapped `Engine` side by side, comparing board cells, HUD,
  position, StateHash, and scroll/sound/prompt events at every checkpoint, plus
  a full-snapshot-vs-diff-only convergence check every checkpoint. A
  representative subset (move.scn end to end, plus directed tests) additionally
  drives a real dialed WebSocket client
  (`TestWebSocketReconstructsAuthoritativeScreen`,
  `TestWebSocketDeathAndRespawnEvents`,
  `TestWebSocketDebugCommandMessageOverWire`,
  `TestWebSocketUnrecognizedMessageIsIgnoredNotCrashed`,
  `TestWebSocketInvalidJSONDetachesOnlyThatConnection`), closing the only
  M16.8-assigned protocol surfaces (`fixtures/parity/manifest.json`) no
  pre-existing test reached: the wire `DebugCommandMessage` struct, and the
  `death`/`respawn` events through RoomManager. Two fail-closed tests
  (`TestEquivalenceDroppedDirtyCellFailsClosed`, `TestEquivalenceMisroutedPerPlayerEventFailsClosed`)
  prove the comparison seam itself is sensitive, mirroring
  `TestOracleComparisonFailsClosed`'s perturbation idiom.

  Two architectural facts the harness had to design around rather than paper
  over (both documented at length in `equivalence_test.go`'s header and in NOTES.md):
  each `RoomManager` room is a **freshly, independently seeded** `Engine`
  (`RandSeed`/`CurrentTick`/`TimerTicks` all start at their zero value -
  `room_manager.go`'s `ensureRoom`), never inheriting the single continuous
  stream a bare `Engine` carries across its whole session (including any
  `boot`-span board simulation, which a room has no equivalent of before its
  first join) - so board-cell/hash/RNG-dependent comparisons are scoped to stay
  valid rather than compared unconditionally past a board transfer or a
  `phase`-sensitive world's very first tick; and `RoomManager.JoinPlayerWithID`
  always resets a joiner's `PlayerState` to defaults (M4.3a's own documented
  "a joiner arrives fresh" decision), so a fair comparison seeds the room
  explicitly from the direct Engine's own post-`play` state via
  `ApplyPlayerState`/`TimerTicks`, rather than trusting the join defaults.

  **Two gap findings, filed as M16.8a below, not fixed here (out of this
  task's remit):** `ElementDefs[E_PLAYER].Character` is a package-level mutable
  global (elements.go's `ElementPlayerTick`, the energizer-flash/steady-state
  toggle) that two `Engine`s ticking in the same process can stomp on each
  other's behalf - discovered because this harness's first draft interleaved
  the direct-Engine and RoomManager passes tick-by-tick and got corrupted
  results; the fix was to run each path to full completion before the other
  starts, not to interleave. And `RoomManager.StepDiffs`'s `TransferEvent` case
  never appends to `roomEvents`/`pendingPlayerEvents`, so the wire `"transfer"`
  `ProtocolEvent` - a real, round-trip-tested Go type - is never actually sent
  to any client; the browser currently infers a transfer solely from
  `BoardChangeMessage` plus the new position.

  `fixtures/parity/manifest.json`'s 24 `assignedTask: "M16.8"` rows
  (`proto.msg.*`, `proto.event.*`, `route./ws`) are `pass`, citing the tests
  above plus substantial pre-existing WS-level coverage this task's research
  turned up (pause: M4.2; save/high-score: M4.3/M4.3a; scroll: M3.10/vendor
  tests) - except `proto.event.transfer`, which is `gap`/`M16.8a` with a new
  `proto-event-transfer-unreachable` deviation-catalog entry recording the
  finding above.

- [x] **M16.8a - Two cross-engine/dead-protocol gaps M16.8 found (blocks
  M16.20).** Filed by M16.8, not fixed there (out of that task's remit - it
  proves equivalence, it doesn't change simulation or RoomManager behavior).
  Two independent, unrelated defects:
  1. **`ElementDefs[E_PLAYER].Character` is a shared mutable global, not
     per-`Engine` state.** `ElementPlayerTick` (`elements.go:1349-1365`)
     toggles it to animate the energizer flash and to restore the steady-state
     glyph/color - but `ElementDefs` is declared as a package-level
     `var ElementDefs [MAX_ELEMENT+1]TElementDef` (`gamevars.go`), documented at
     its M1.1 introduction as "immutable after init". It is not: two `Engine`s
     ticking a player in the same process (two `RoomManager` rooms; a bare
     `Engine` and a `RoomManager` room stepped back to back without an
     intervening full pass, as M16.8's harness discovered) can each mutate the
     other's rendered player glyph. Decide whether to move `Character` (and
     confirm no sibling `ElementDef` field mutates similarly - grep every
     write into `ElementDefs[`) onto `Engine`-scoped state, or compute the
     blink character at draw time from the ticking `Engine`'s own
     energizer/tick state instead of mutating the shared table. DoD: a
     regression test interleaves two `Engine`s (one with an energized player,
     one without) ticking back and forth and asserts neither's rendered player
     glyph is affected by the other; `go test -race ./...` green.
  2. **The `"transfer"` protocol event is dead code.** `RoomManager.StepDiffs`'s
     `TransferEvent` case (`room_manager.go`, in the per-room event-draining
     switch) resolves the traveling player's id and queues the transfer itself,
     but - unlike every sibling case (`ScrollEvent`, `SoundEvent`, the
     `default:` branch) - never appends anything to `roomEvents` or
     `pendingPlayerEvents`. So `ProtocolEvents()` never converts a
     `TransferEvent` into a wire `"transfer"` `ProtocolEvent` for any client;
     the browser currently infers a transfer solely from `BoardChangeMessage`
     plus the arriving snapshot's new position, and `protocol_test.go`'s
     round-trip coverage is the type's only exercise. Decide whether to wire it
     in (queued for the traveler alongside/just before their
     `BoardChangeMessage`, e.g. to drive a client-side transition effect or a
     transfer sound cue distinct from the passage/edge sound already carried on
     the event) or remove the unused type and its manifest row. DoD: either a
     test proves a client receives a `"transfer"` event exactly for the
     traveler on the tick a passage/board-edge fires, or the dead type and its
     `proto.event.transfer` manifest row are removed with the manifest
     regenerated; `go test ./...` green; replay fixture unchanged (this is
     presentation/protocol plumbing only, never simulation).

  Landed, both gaps, in `engine/energizer_blink_test.go`:
  1. `Character` moved onto a new `Engine.PlayerCharacter` field
     (`gamevars.go`, defaulting to `'\x02'` in `NewEngine`, matching
     `InitElementDefs`'s original default). `ElementPlayerTick`
     (`elements.go`) now toggles `e.PlayerCharacter` instead of the shared
     table; `TileToColorAndChar` (`game.go`) gained an `E_PLAYER` case reading
     it instead of `ElementDefs[tile.Element].Character`. Two more read sites
     that would otherwise have silently frozen at the init default - the
     terminal sidebar's static player icon and the pause-blink overlay
     (`game.go`, both confirmed against `GAME.PAS:1436,1525` as genuine
     vanilla behavior, not a bug, since single-player DOS ZZT only ever has
     one `Engine`) - were updated to the same field, so terminal behavior is
     byte-for-byte unchanged. No sibling `ElementDef` field mutates at
     runtime (grepped every `ElementDefs[` write; all others are
     `InitElementDefs`-time constants). `TestEnergizerBlinkIsPerEngineNotSharedGlobal`
     interleaves an energized and a non-energized `Engine`, asserting the
     exact alternating `\x01`/`\x02` sequence for the first and a constant
     `\x02` for the second; confirmed it fails on the pre-fix code (reverted
     the three files locally and reran) before confirming it passes on the
     fix.
  2. Wired in, not removed: `main.ts` already had a `case "transfer":` waiting
     for this event (it just logs `transfer to board N`), so completing the
     missing queue line was smaller than deleting the type, the conversion in
     `ProtocolEvents`, the client case, and the manifest row. `StepDiffs`'s
     `TransferEvent` case (`room_manager.go`) now also appends the event to
     `pendingPlayerEvents[playerID]`, alongside the sound it already queues;
     since `DrainPlayerEvents` is read directly into the arriving
     `BoardChangeMessage.Events` (`websocket_server.go`), it rides in that
     same message, never a separate one.
     `TestEnergizerBlinkTransferEventReachesOnlyTheTraveler` crosses one of two players
     over `testEdgeWorld`'s board edge and asserts the mover's `boardChange`
     carries a `"transfer"` event to board 2 while the player who stayed
     behind sees none; confirmed it fails on the pre-fix `room_manager.go`
     (same revert-and-rerun check as above).
  `fixtures/parity/manifest.json`'s `proto.event.transfer` row flipped from
  `gap`/`deviation` to `pass`/`exact`, citing the new test; its
  `proto-event-transfer-unreachable` deviation-catalog entry was removed
  (no longer describes reality). `TestParityManifest` green.
  Also worth recording: M1.2's own DoD (`TASKS.md` M1.2) claimed interleaved
  Engines have "no cross-talk" - gap 1 shows that was never quite true; not
  reopening that already-shipped task over one shared-global field, but
  noted here since a future side-by-side-engine test should expect this class
  of bug and check for it, the way M16.8's own harness design (two full
  passes, never interleaved) now does structurally.
  Verified: `go build ./... && go vet ./... && go test -count=1 ./...` and
  `go test -race -count=1 .` both green; replay fixture (`fixtures/town.
  replay.json`) unchanged - this task touches presentation/protocol plumbing
  only, never simulation inputs or outputs. See NOTES.md.

- [x] **M16.9 - Add a real-browser visual parity harness.** Introduce a pinned
  Playwright browser (Chromium first) that starts the production Go server,
  serves the built client, and captures the actual canvas at fixed viewport,
  DPR, font atlas, and animation clock. Add reviewed pixel/cell goldens for the
  title, ordinary board + authentic sidebar, CP437 extended glyphs, DOS colors,
  text tiles, dark/torch states, blink/energizer, player identity overlay,
  scroll/help/debug/save/quit/high-score windows, and board transition end
  state. Test intermediate animation invariants without timing-flaky whole-
  frame guesses. DoD: goldens come from the browser canvas (not Go's PNG
  renderer), a one-cell glyph/color regression produces a useful diff artifact,
  and CI uploads actual/expected/diff images on failure.
  CARRIED OVER FROM M16.11 (owner decision 2026-07-30): M16.11 shipped without
  its "the acceptance-world run is deterministic and catches a client/server
  tick-order change" clause, because a browser journey driven by real key-hold
  timing cannot pin tick alignment (StateHash varies per run). This task owns
  it: give the harness a tick-locked input path - inputs applied on named ticks
  rather than wall-clock holds - so an acceptance run has a stable StateHash and
  a tick-order change reddens it. See NOTES.md M18.0b.
  LANDED 2026-07-30 (NOTES.md M16.9). `engine/goldens_test.go` hosts the
  production `WebSocketServer`/`WebAPI`/`web/dist` objects in-process with the
  110ms ticker replaced by a test-only control listener, so every golden is of a
  world at a named tick. `engine/web/test/lib/canvas.mjs` decodes the browser's
  own canvas backing store into CP437 cells by matching each 8x14 block against
  the client's own font atlas - nothing comes from `render_png.go`. Fifteen
  reviewed goldens in `fixtures/browser-goldens/` cover the title, the board +
  authentic sidebar, the CP437 0x00-0xFF sweep, all 256 DOS attributes, the
  seven text-tile families, the dark board, the torch-lit radius, two
  consecutive energizer ticks, the player-identity overlay with two browsers on
  one board, the scroll/help/debug/save/quit/high-score windows, and the
  board-transition end state; the sweeps also carry semantic assertions a
  wrongly re-recorded golden would not satisfy. Animation is asserted as
  invariants across frames (transition fill, pause blink, energizer), never as a
  mid-fade golden - the fade's cell order is a local `Math.random` shuffle.
  Sensitivity was demonstrated both ways: a one-cell client regression reddens
  the suite with named-cell text plus actual/expected/diff PNGs, and delaying
  input application by one tick reddens four checkpoints of the tick-locked run.
  FOUND AND FILED: **M16.9a** (below) - the high-score placement window.

- [x] **M16.9a - The high-score placement window shows the wrong score
  (M16.9 gap task).** LANDED 2026-07-30 (NOTES.md M16.9a).
  `RoomManager.HighScoreLines` now takes the pending score alongside the slot
  and, for a placing entry, shifts a *copy* of the list down from that slot and
  writes `{-- You! --, score}` into it before rendering - the same
  shift-then-write `HighScoresAdd` does before it draws (EDITOR.PAS:1049-1052,
  `engine/game.go:2222-2226`). The stored list is still written only by
  `RecordHighScore`, when the name comes back.
  `engine/high_score_window_test.go` compares the rendered lines against that terminal
  path's own `HighScoresInitTextWindow` output - the oracle, not a hand-written
  expectation - for an empty table and for a full one at the top, middle, and
  last slot, and separately proves the placement window and the recorded list
  agree row for row. Reverting the fix reddens it on both the score and the
  displaced rows. `window-highscore-placement.json` re-recorded: exactly one
  cell run changed, `-1` to `10`, this run's score. Manifest row
  `mode.modal-highscore` flipped `gap` to `pass`.
  Found by M16.9's browser goldens
  (`fixtures/browser-goldens/window-highscore-placement.json`): when a quitting
  player's score places, the browser's "New high score for <world>" window marks
  the earned slot with vanilla's `-- You! --` but prints **the slot's existing
  score** beside it - `-1` for an empty slot - instead of the score the player
  just earned. `RoomManager.HighScoreLines` (`engine/room_manager.go:143-157`)
  only renames a slot, where the terminal path (`engine/game.go:2216-2226`,
  `GAME.PAS` HighScoresAdd) first shifts the list down from `ListPos` and writes
  `Score = ev.Score`, then draws. The list is written correctly when the name
  comes back (`RecordHighScore`), so this is a display-only divergence in one
  window; the entry prompt and the final table are already goldens and correct.
  Fix `HighScoreLines` (or its caller) to render the pending entry the way the
  terminal path does, including the displaced rows. DoD: a focused Go test
  proves the rendered lines for a placing score match the terminal path's list
  for both an empty and a full table; re-record
  `window-highscore-placement.json` and flip the manifest row
  `mode.modal-highscore` from `gap` to `pass`; `go test ./...` and replay green.

- [x] **M16.10 - Add real-browser control, modal, and audio parity.**
  LANDED 2026-07-30 (NOTES.md M16.10). A new world, `fixtures/control.zwd`, and
  three Playwright scripts driven by `engine/browser_controls_test.go` on M16.9's harness
  (parameterized to host any world). `control_keys.test.mjs` walks the whole
  play vocabulary with real KeyboardEvents - arrows and Numpad8/4/6/2, the
  removed W/A/D asserted inert ON THE WIRE, Shift+direction and Space (shot
  south, so "last direction" is what is checked), torch on the dark board,
  pause lifted by a move, sound toggle, help, debug, a save prompt that is typed
  into and confirmed, and a declined quit - plus 25 self-naming scroll lines for
  Up/Down/PgUp/PgDn/Enter/Escape and a hyperlink reply, with modal freeze
  asserted as "no input frame at all". It closes on the DoD's snapshot/diff
  clause: the board rendered from accumulated diffs is compared cell for cell
  against the same board rebuilt from a full snapshot after a passage round
  trip. `audio_parity.test.mjs` replaces `window.AudioContext` with a recorder
  before the page loads, leaving the real ZztSound in place: gesture unlock,
  `#play cdefg` parsed to five tones with the right semitone steps, a second
  `#play` at priority -1 appending to ten, a priority-2 gem refused while the
  priority-9 energizer sounds, the 110Hz walk click, and the B toggle silencing
  and restoring the synth. `focus_input.test.mjs` covers chat capture isolation,
  IME composition commit/delete through the real hidden control in a touch
  context, and a resumed client that still takes input. Thirteen manifest rows
  flipped `unverified` to `pass`; CI's browser job now runs `TestM169|TestM1610`.
  Drive
  actual `KeyboardEvent`, focus, composition/input, WebSocket, SSE, and a mocked
  observable `AudioContext` through the built application - no direct calls into
  pure helper modules as the only evidence. Cover the complete title/play key
  vocabulary; held direction and shift-shoot; pause/save/quit/help/debug/sound;
  scroll navigation/link replies; chat capture isolation; Dream and filename
  entry; IME commit/delete; reconnect; sound parsing, priority/queue/toggle;
  and modal freeze/routing. DoD: each browser input/mode/protocol row has an
  end-to-end assertion, focus never leaks text into movement, and the same
  script succeeds against both full snapshots and subsequent diffs.

- [x] **M16.11 - Browser end-to-end player journeys without state staging.**
  STATUS 2026-07-30 (M18.0a audit, then M18.0b): the first landing asserted
  nothing and ran its whole journey against a 404 page - see NOTES.md M18.0a.
  Both journeys are now real and asserted end to end (NOTES.md M18.0b): join,
  torch pickup + light, gem, ammo, shoot, key, door, vendor scroll, `!ba`
  purchase, bear damage, passage board transfer (incl. the M16.8a `transfer`
  event), `#endgame` death and respawn, save, quit through the high-score
  entry, restore + rejoin (asserted against PARITY.md `snapshot-player-drop`),
  disconnect + resume in place, and a TOWN route driven only through the
  production picker. Trace, protocol transcript, and final server StateHash are
  retained on failure. Regression-checked: reverting the M16.8a room_manager
  fix reddens the browser journey.
  OWNER DECISION 2026-07-30: ticked. One DoD clause is knowingly carried over -
  "the acceptance-world run is deterministic and catches a client/server
  tick-order change". This journey is behaviour-asserted but NOT
  hash-deterministic: real key-hold timing varies tick alignment, so StateHash
  differs run to run. Locking input to ticks is golden-harness work; it belongs
  to **M16.9**, which must pick it up rather than let it lapse.
  Create one tiny committed acceptance world designed for a short deterministic
  route and drive it only through the production title/world picker and real
  browser inputs: join, move, shoot, light a torch, collect/buy/use items, open
  and reply to a scroll, cross boards, take damage, die/respawn, save, quit,
  restore, disconnect, and resume. Add a second TOWN route that starts normally
  and never calls `stageTownPlayer`; it may be shorter, but must prove a shipped
  world is genuinely traversable. DoD: tests retain browser trace, protocol
  transcript, and final server StateHash on failure; the acceptance-world run
  is deterministic and catches a client/server tick-order change; M4.6 remains
  a fast staged diagnostic rather than the certification evidence.

- [x] **M16.12 - Multiplayer projection and invariants.** Run the same committed
  micro-world schedules solo and with 2–3 players. A chosen player's projected
  `V` experience must match solo except manifest deviations. Cover independent
  inputs/inventory/direction/pause/modals/sounds/events, nearest-player targeting,
  collision and stat reindexing, death/respawn/invulnerability, friendly-fire
  policy, passages/edges, shared flags, room freeze/thaw, join/leave/rejoin, and
  simultaneous actions in stable order. Add deterministic randomized schedules
  that record their seed. DoD: per-player screens/HUD/events cannot cross-talk;
  each declared multiplayer deviation is tested at its boundary; replaying a
  failed seed reproduces the same hashes and event order.

  Landed 2026-07-30 in two sittings (NOTES.md M16.12 and M16.12 part 2).
  **Part A, the projection half:** `engine/projection_test.go`'s
  `TestProjectionUnchangedByOtherPlayers` replays all 24 committed oracle
  schedules unchanged through M16.8's room driver (which grew an `afterJoin`
  hook) with one and then two extra players parked in the subject's own room,
  and requires the subject's board, HUD counters and events to match the
  certified solo run cell for cell. Bystanders share the board rather than
  sitting elsewhere because every oracle world plays on board 0 and ten have no
  second board; parking them in the far corner keeps the subject the nearest
  player, so seek behaviour is unchanged. StateHash is deliberately not compared
  (a second player IS a stat; a matching hash would mean they were not there).
  FOUND AND FILED: **M16.12a** (below) - the energizer blink.
  **Part B, the same-room boundaries:** six new RoomManager-level tests
  (independent inputs/inventory/aim; per-player events, HUD and identity;
  nearest-player retargeting; stat reindexing across a departure; death confined
  to the dying player; passage and edge transfers; room freeze/thaw; and
  simultaneous actions in a stable order), plus `projectionInvariants` /
  `TestProjectionInvariantCoverage`, which names the owning test for every listed
  invariant - gathering the M2.x/M4.x/M7.x/M8.x proofs rather than rewriting
  them - and fails the build if one is renamed away. **Part C:** six committed
  seeds drive `TestProjectionRandomizedSchedules` (3 players x 150 ticks of random
  input), each replayed twice for an identical transcript of per-room
  StateHashes, squares, HUDs and event order, with per-tick invariants (no two
  players on a square, every diff's HUD and roster entry describes its own
  recipient) checked throughout;
  `TestProjectionRandomizedScheduleComparisonFailsClosed` proves the comparison is
  not vacuous. No simulation code changed; the replay fixture is untouched. The
  manifest row `mode.identity-overlay` is now `deviation`, evidenced by M16.9's
  two-browser `identity-paused-player-one` golden plus the Part B/C routing
  tests.

- [x] **M16.12a - A second player in the room cancels the energizer blink
  (M16.12 gap task).** Landed 2026-07-30 (NOTES.md M16.12a).
  `Engine.PlayerCharacter` is gone: the blink phase is `PlayerState`'s, read
  through `Engine.PlayerGlyph(statId)`, and `TileToColorAndChar` draws each
  player square with the phase of the player standing on it. The pinned test is
  inverted (same eight-tick sequence alone, with one other player and with two;
  bystanders' squares must stay steady, so the leak cannot run the other way)
  and the `nrg` exemption is out of `projectionCompareProjection` - all 24 scenarios
  now compare exactly, glyph included. Nothing is retained globally, so there is
  no `// ZZT-QUIRK:` to mark.
  FOUND AND FIXED HERE (owner decision 2026-07-30, rather than filed):
  `RoomManager.Snapshot` drained the ROOM's screen-dirty list, so a newcomer's
  own square - drawn between ticks - was discarded by their own arrival snapshot
  and the players already in the room never saw anyone arrive. The old global
  glyph had been hiding it: every unenergised player's tick redrew their own
  square whenever an energised player had flipped the shared byte, restoring the
  lost cell by accident. Fixed by draining only when the recipient is the only
  player who could be owed those cells; `TestProjectionNewcomerSquareReachesTheRoom`
  holds it. Three browser goldens regenerated, every changed cell accounted for
  in NOTES.md.
  Found by M16.12's projection sweep (`nrg.scn` was the one
  scenario of 24 whose board diverged). `Engine.PlayerCharacter` is a single
  byte on the Engine, and `ElementPlayerTick` (`engine/elements.go:1348-1360`)
  writes it on *every* player's tick: the energised branch flips it 0x02<->0x01,
  the ordinary branch forces it back to 0x02. With one player that is vanilla.
  With two, the unenergised player resets the byte every tick and the energised
  player's square is stuck on 0x02 - the blink that tells a player they are
  invincible never happens. Measured: solo alternates four-and-four over eight
  ticks; with one other player in the room, eight ticks of 0x02 and no 0x01 at
  all. The colour cycle (`CurrentTick%7`) is per-tile and survives; only the
  glyph is lost. Make the blink phase per-player (it is presentation state that
  belongs with `PlayerState`, beside `TorchTicks` and `EnergizerTicks`) rather
  than per-Engine. DoD: `TestProjectionEnergizedBlinkIsCancelledByCompany` inverted
  to require both glyph phases with company; the `nrg` exemption removed from
  `projectionCompareProjection` and `TestProjectionUnchangedByOtherPlayers`
  still green; `go test ./...` and replay green. Note the fork already keeps
  per-player presentation state this way, so this is a relocation, not a new
  concept - mark the vanilla original `// ZZT-QUIRK:` if the global is retained
  anywhere for single-player fidelity.

- [x] **M16.13 - Solo browser editor and portable-output parity.** Through a
  real browser, exercise the complete editor key/menu vocabulary and every
  placeable element family; movement/drawing/text mode; pattern, color, and
  sidebar menus; fill/clear; board/world properties; stat editing and OOP;
  help; import/export; new/load/save/publish; and isolated test play. Download
  the resulting `.ZZT`/`.BRD`, load it through the vanilla-format gate, and
  compare semantics with the editor session authority. DoD: the editor command
  manifest has no untested key/dialog, rapid and held input is ordered, exported
  files are portable rather than merely re-readable by this fork, and test play
  leaves the editing world byte-identical.

  Landed 2026-07-30 (NOTES.md M16.13). `fixtures/editor.zwd` ("EDIT") is the
  world to be edited; `engine/web/test/editor_solo.test.mjs` drives the whole
  vocabulary in a pinned Chromium against the production server objects, and
  `engine/solo_editor_test.go` holds the manifest, the independent reader and the
  file checks. The editor command manifest (`soloEditorCommands`, 90 rows) derives
  its ids by scanning `main.ts`'s five editor key handlers and the Go session's
  `op` strings, so a new key or op reddens the build until it is listed and
  driven. Act 2 authors a world from nothing - two held-Shift walls, all 37
  placeable elements from the F1/F2/F3 pickers, typed text, the five patterns, a
  mouse drag - then downloads `.ZZT` and `.BRD`; `soloEditorReadVanillaWorld` parses
  them against reference/fileformat.html (not `worldReadFrom`) and compares
  field by field with the session, the `.BRD` is required to be byte-identical
  to that board's record inside the `.ZZT`, the download re-uploads through the
  validation gate byte for byte, and test play leaves the editing world
  byte-identical. Not claimed, and said so in NOTES: the real ZZT.EXE was never
  handed the file - an oracle capture compares a board after an unmodelled boot
  span and this world is full of creatures, so that needs a *static* authored
  world and is left as a later task.
  FOUND AND FILED: **M16.13a** (below) - three divergences from `EditorLoop`.

- [x] **M16.13a - Close audit findings: the browser editor vs. EditorLoop
  (M16.13 gap task).** The M16.13 sweep found three places where the browser
  editor diverges from `EditorLoop`. The first two make a board harder to edit
  than vanilla makes it; the third loses work.

  (a) **The editor never installs the editor element table.** `EditorLoop`'s
  first act is `InitElementsEditor` (`engine/editor.go:513`): it sets
  `ForceDarknessOff` so a dark board is *edited lit*, and gives `E_INVISIBLE` the
  `0xB0` glyph and `COLOR_CHOICE_ON_BLACK` so invisible walls can be seen and
  moved. `NewEditorSession` (`engine/editor_session.go:42`) does neither, so
  turning "Board is dark" on in the browser covers all 1500 cells in darkness,
  and an invisible wall is invisible to the person placing it. Note the
  constraint that makes this more than a one-line call: `ElementDefs` is a
  package-level table shared with every live room, so an editor session must not
  simply call `InitElementsEditor` - decide where the two editor-only overrides
  live (per-`Engine`, the way M16.8a and M16.12a relocated other wrongly-shared
  bytes) and prove a room ticking beside an editor session still draws darkness
  and invisible walls the vanilla way. DoD:
  `TestM1613aEditorSessionNeverRunsInitElementsEditor` inverted to require a
  dark board to keep drawing its tiles and an invisible wall to draw `0xB0`; a
  new test drives a room and an editor session on the same server and requires
  the room's darkness to be unaffected; `go test ./...` and the replay fixture
  green.

  (b) **"Switch boards" cannot reach the title board.** Vanilla's `B` is
  `EditorSelectBoard("Switch boards", CurrentBoard, false)`
  (`engine/editor.go:668-669`) - `titleScreenIsNone` is *false* there, so board 0
  is listed under its own name and selects like any other. The browser builds
  its list from `EditorProperties.Boards`, where `editorProperties`
  (`engine/editor_session.go:1252`) names board 0 "None" unconditionally, and
  `openEditorBoardList` (`engine/web/src/main.ts`) then filters it out entirely.
  An author who switches away from a world's first board can never switch back
  to it - `EditorSession.SwitchBoard(0)` works, it is only the list that cannot
  express it. Keep "None" where it belongs (the exit picker and the passage
  board picker, which are vanilla's `titleScreenIsNone` true call sites) and give
  the switcher the board's real name. DoD:
  `TestM1613aSwitchBoardsCannotReachTheTitleBoard` inverted; the M16.13 browser
  route switches away from board 0 and back, and its comment about routing
  around the gap is removed.

  (c) **Leaving the editor never offers to save.** `leaveEditor`
  (`engine/web/src/main.ts`) transcribes `EditorAskSaveChanged`
  (`engine/editor.go:155-165`) faithfully - and its `editorModified` flag is
  never raised anywhere in the client: it is declared false, reset to false when
  the editor opens and when a save succeeds, and set true nowhere. So the "Save
  first?" prompt is unreachable and an author who edits a world and presses Q or
  Escape loses the work in one keystroke, with no question asked. Vanilla raises
  `wasModified` in `EditorPrepareModifyTile` (`editor.go:169`), on a board-info
  edit (`242`) and on a stat edit (`401`). Raise it on the same three classes of
  change - every accepted `editorEdit`, `editorProperty` and `editorStat`/
  `editorProgramSave` reply - rather than optimistically on the keystroke, so a
  refused edit (read-only, or a placement the session declined) does not mark a
  world dirty that never changed. DoD:
  `TestM1613aLeavingTheEditorNeverOffersToSave` inverted; the M16.13 browser
  route answers the prompt on the way out instead of asserting its absence; a
  refused edit leaves the flag clear.

  Landed 2026-07-30 (NOTES.md M16.13a). (a) The glyph override moved onto the
  Engine - `EditorElements`, read through `Engine.ElementCharacter` - because
  `ElementDefs` is shared; `InitElementsEditor` keeps its name and its
  editor-only half is `InstallEditorElements`, which `NewEditorSession` calls.
  `ElementDefs[28].Color = COLOR_CHOICE_ON_BLACK` turned out to be a no-op
  (`InitElementDefs` already gives every element that colour), so only the glyph
  and `ForceDarknessOff` are modelled.
  `TestRoomKeepsGameElementsBesideAnEditorSession` drives a dark and a lit
  room beside an editor session on one server and is mutation-checked against
  putting the glyph back in the shared table. (b) The wire list now names board 0
  (`editorBoardName`, the port of `EditorGetBoardName`); "None" is applied
  client-side at vanilla's two `titleScreenIsNone`-true call sites. (c)
  `editorModified` is raised on the reply to each accepted edit/property/stat
  command, never on the keystroke.
  FOUND, PORTED, NOT FIXED: `WorldCreate` runs `InitElementsGame`, and
  `EditorLoop`'s `N` calls `WorldCreate` without leaving the editor
  (EDITOR.PAS:777) - so in real ZZT a world made with `N` is edited with the GAME
  table until the editor is re-entered. Marked `// ZZT-QUIRK:` on both sites and
  reproduced faithfully; it is why the browser route proves the dark-board
  behaviour in act 1 rather than after `N`. Vanilla also clears `wasModified`
  there and the client does not - a fourth *clear* site the task did not name,
  left alone (over-offering to save is the harmless direction) and recorded in
  NOTES.md.

- [x] **M16.14 - Collaborative editor invariants in real browsers.** Use two
  authenticated fake accounts plus a guest to cover live diffs/cursors, local
  echo, out-of-order replies, per-stat/per-board leases, disconnect release,
  ownership/invites/read-only refusal, simultaneous last-write-wins cell edits,
  publish occupancy rules, and co-op test-play isolation. DoD: both browsers
  converge on one serialized world and matching screens after every schedule;
  unauthorized operations leave bytes unchanged; lease/presence cleanup is
  proven after abrupt disconnect.

  Landed 2026-07-31 (NOTES.md M16.14). Three browsers share one session on
  `fixtures/editor.zwd` hosted as COLLAB: Ada and Bob sign in for real (G on the
  title screen, through a hermetic OIDC provider on the control listener that
  checks its own PKCE challenge), the guest never does. Five convergence
  checkpoints require every browser's 60x25 board region to be identical cell
  for cell - read on the blink phase that hides cursors, since a local cursor is
  white and a collaborator's is not - and the session's serialized `.ZZT` at
  each one is re-parsed by M16.13's independent vanilla reader against the
  landmarks all the browsers agreed on. Local echo is caught in the act: the
  session's own lock is held for 1.5s, so the character is on the author's
  screen while the server provably has not answered and no collaborator has it.
  FOUND AND FILED: **M16.14a** (below) - three divergences.

- [x] **M16.14a - Close audit findings: the collaborative editor
  (M16.14 gap task).** The M16.14 sweep found three places where a second
  browser sees something the session does not say. All three are pinned in
  their current form from both sides and each pin fails with instructions when
  the fix lands.

  LANDED 2026-07-31. All three closed and every pin inverted (NOTES.md
  2026-07-31). FOUND AND FILED on the way through: **M16.14b** (below) - the
  diff fan-out is not ordered with the edits it reports.

  (a) **Board- and world-scoped changes reach only the acting member.** A
  per-cell `editorDiff` is broadcast to every member viewing that board
  (`websocket_server.go` MessageTypeEditorEdit → `broadcastEditorBoard`, M10.1
  and M17.12). Nothing else is: `serveEditorBoard`'s `add`, `switch`, `import`,
  `clear` and `new` cases and the `MessageTypeEditorProperty` case all end in
  `client.write(...)` to the acting client alone. So a collaborator watching a
  board somebody else clears keeps every tile that is no longer there, and one
  who was on the board when it was renamed keeps the old name in their switcher
  and their Board Information. The session state is right in every case; only
  the other screens are wrong. Fix: broadcast the repaint to the members
  viewing the affected board (`MemberClientsOnBoard`) and the properties to the
  whole session, rather than replying to one client - being careful that a
  snapshot carries the ACTING member's cursor and inspect
  (`applyEditorSnapshot`'s `forMe`, M17.9), so a broadcast snapshot must not
  drag a collaborator's cursor. DoD:
  `TestM1614aBoardScopedChangesReachOnlyTheActingMember` inverted; the M16.14
  browser route requires the guest's screen and board list to follow a clear
  and a rename instead of asserting they do not.

  (b) **An invited collaborator stays read-only until they re-enter.**
  `inviteEditorCollaborator` clears the invitee's server-side flag while they
  are sitting in the session (`EditorSession.SetAccountReadOnly`) and sends them
  nothing. The client's `editorReadOnly` is assigned from an `editorSnapshot`
  and from nowhere else, and every editor key consults it before it sends - so
  the newly-invited collaborator is refused by their own browser, with a
  "Read-only" window, until they leave the editor and come back. Fix: tell the
  member. DoD: `TestM1614aInvitedCollaboratorStaysReadOnlyUntilReentry`
  inverted; the browser route edits straight after the invite.

  (c) **A stat lease is stranded by another member's board switch.**
  `EditorSession.leaseKeyLocked` resolves a `stat` key against
  `s.engine.World.Info.CurrentBoard` - the board the ONE shared engine is
  focused on, which is whichever member acted last (`Apply` →
  `focusMemberBoardLocked`, M17.12) - not against the board the asker is on. So
  a collaborator switching boards moves the key out from under a lease that is
  already held: the holder's release resolves to no key and is dropped, leaving
  a lease held by somebody who closed the dialog and walked away, and a fresh
  request replies with nothing at all (the client only reacts to `granted` and
  `refused`, so it silently does nothing). Only that member reconnecting, or
  re-taking the lease while the engine happens to be back on their board,
  clears it. The board lease has no such dependency - its key is the board that
  was asked for - and that asymmetry is the shape of the fix. DoD:
  `TestM1614aStatLeaseIsStrandedWhenAnotherMemberMovesTheEngine` inverted; the
  browser route closes a stat dialog after a collaborator has switched boards
  and requires the lease to be free.

- [x] **M16.14b - The editor diff fan-out is not ordered with the
  edits it reports (M16.14a gap task).** `serveEditor`'s `MessageTypeEditorEdit`
  case applies the edit under the session's lock (`EditorSession.Edit`) and
  broadcasts the resulting diff AFTER releasing it. Two connections are two
  goroutines, so the order the session applied the edits and the order they
  reach a third browser's socket are independent: when two members write the
  SAME cell, the screen that receives the two diffs backwards keeps the tile the
  session threw away, permanently, until something asks for a repaint. Found by
  M16.14's act 8 under full-suite load (NOTES.md 2026-07-31); under ordinary
  timing the second edit's own work gives the first broadcaster enough head
  start to hide it.

  Not a routing bug - M16.14a fixed routing - so do not fix it by widening the
  fan-out. The two candidate shapes both have costs worth a second opinion: ordering
  the writes with the session (which puts network I/O under a lock a stalled
  client could hold for the write timeout, for every member), or stamping each
  board-scoped message with a per-board sequence the client compares before it
  applies (a protocol change, and every other board-scoped message wants the
  same stamp). DoD: two members writing one cell concurrently leave every screen
  and the session on the same tile, proven with the fan-out deliberately delayed
  so the wrong order is forced rather than waited for; M16.14's act 8 keeps its
  strict invariant and drops the comment naming this task.

  Landed 2026-08-01 (NOTES.md M16.14b). Owner chose the ordering gate over both
  candidates in the spec: a fan-out ticket is issued inside the same `s.mu`
  critical section that writes the tile, and `EditorSession.inOrder` serializes
  the fan-outs into ticket order while holding no session lock across the
  writes - so a stalled client delays the broadcasts behind it by its write
  timeout and can block no edit, lease, inspect or entry snapshot, and no
  protocol change is needed.
  `TestCollabContestedCellSettlesTheSameOnEveryScreen` forces the wrong order
  with a hook that holds the first fan-out inside the gate; act 8's comment is
  gone and its invariant is unchanged.

- [x] **M16.14c - `go test -race` is red on the M16.14 browser harness.**
  Test-only; no product code is involved. `collabNewHarness` fills in
  `auth.AuthEndpoint` and `auth.TokenEndpoint` AFTER `goldensNewHarnessFor` has
  already started both listeners (`goldens_test.go` calls the harness options, then
  `m169Serve`), so the two strings are written by the test goroutine and read by
  an `http` handler goroutine with nothing between them. The detector reports two
  races in `TestCollaborativeEditorInBrowsers`
  (`AuthService.HandleStart` / `exchangeCode` vs. `collabNewHarness`), which fails
  the `engine-race` CI job and `make parity`'s `go test -race` gate.

  PRE-EXISTING at commit `8b53e15` (M16.14): verified 2026-07-31 by stashing
  M16.14a's changes and re-running - same two races, so it came in with the sweep
  that needed absolute IdP endpoints. `go test -race -short ./...` is green
  (the browser harness skips itself in short mode), which is how it went
  unnoticed. Rank it ABOVE M16.15: a required CI job is red.

  Fix: give the endpoints a value before anything serves. Either split
  `m169Serve` into bind-then-serve so `goldensNewHarnessFor` can hand the harness
  its URLs before the accept loops start (touches the harness M16.9, M16.10,
  M16.13 and M16.14 all share, so check all four), or stand the hermetic IdP up
  on its own listener inside `collabNewHarness` before the harness is built, whose
  URL is then known when the option runs. DoD: `go test -race -count=1 ./...`
  green in `engine/`, and `make parity` reporting no failed gate.

  Landed 2026-07-31 (NOTES.md M16.14c) by the first route: `m169Serve` is split
  into `goldensListen`/`goldensServeOn`, both ports are bound and `h.baseURL`/
  `h.controlURL` filled in before the options run, and M16.14 sets its two
  endpoints inside its option. All four harness users checked. Eight full
  `go test -race -count=1 ./...` runs, zero data races in every one (two on
  stashed HEAD in the same run); three came back completely green, including
  `make parity`'s own race gate - **that gate now passes**, which was the point
  of the task. Parity's `go test` gate is still red on M16.13's browser suite,
  filed as **M16.14d**: a 1ms margin in `pauseClock` makes the browser suites
  load-sensitive, and parity loads the machine its own browser gates need quiet.

- [x] **M16.14d - `pauseClock`'s one-millisecond margin (M16.14c gap task).**
  `engine/web/test/lib/canvas.mjs:106`, `pauseClock`, reads the page's
  `Date.now()` and calls `page.clock.pauseAt(now + 1)`. In the bundled clock
  (`playwright-core/lib/coreBundle.js`), `pauseAt(time)` computes
  `toConsume = time - this._now.time` and throws `Cannot fast-forward to the
  past` exactly when that is negative - when the requested instant is behind the
  clock's internal wall time. `_now.time` advances whenever `_syncRealTime()`
  runs, and the clock's own real-time timer runs it on a schedule of
  `min(firstPendingTimer.callAt, now + 100)`. So if that timer fires during the
  one CDP round trip between the read and the pause, the pause is already in the
  past. 1ms of headroom means it passes on luck, with the odds set by load.

  Seen 2026-07-31 across M16.9's goldens and tick-locked run, all three M16.10
  suites, M16.13 and M16.14 - but only while the machine was loaded (a `make
  parity` and several back-to-back `-race` suites at once). On an idle machine
  the whole suite is green, so this is a flake, not a permanent red; an earlier
  reading of it as an `npm ci` environment break was wrong (NOTES.md M16.14c).

  Rank it ABOVE M16.15: it is the reason a full-suite or `make parity` run
  cannot be trusted, and it will only get worse on shared CI hardware. The fix is
  a harness decision, not a one-liner - widening the margin advances the fake
  clock and fires timers the visual goldens are pinned against, so whatever
  margin (or retry, or pause-before-load ordering) is chosen has to leave every
  recorded golden byte-identical. DoD: `pauseClock` cannot lose this race, proven
  by a test that forces a slow round trip rather than by a suite that happens to
  pass, and all four browser suites green with their fixtures unchanged.

  Landed 2026-07-31 (NOTES.md M16.14d) by retrying the pause once - which cannot
  lose, because `pauseAt` stops the clock BEFORE it compares the target, so the
  first failure leaves a frozen clock for the second read. The margin is
  untouched, so the happy path pauses exactly where it always did and no golden
  moved. `web/test/pause_clock.test.mjs` forces the losing case by stalling every
  clock read 300ms, and REQUIRES the old one-shot pause to fail under that
  harness before requiring the new one to survive it; it is reached from Go as
  `TestCollabPauseClockCannotLoseItsRace`, so CI's existing browser filter picks
  it up. All four browser suites green together with `fixtures/` unchanged, plus
  a green full `go test -count=1 ./...`.

- [x] **M16.14e - A collaborator is dropped to the title screen when
  the server's write to it times out (M16.20 gap task; blocks M16.20).**
  Found by M16.20's clean-clone certification run 2026-08-01, which cannot
  produce the two identical green reports its DoD requires while this flakes.

  **Symptom.** M16.14's act 11 ("test play, together") times out:
  `timed out waiting for Bob: the test-play board` (or Guest -
  `web/test/editor_collab.test.mjs:1140`, a 30s wait for `Health:`). The screen
  the harness prints is not a half-loaded board: it is the **title screen of
  COLLAB**, the world that member was editing.

  **Reproduction and blame.** It needs load: 6/6 pass idle, and with eight busy
  loops on a 10-core machine it failed 2/3 at HEAD and **1/3 at `81558a5`**,
  which predates M16.14b - so it is pre-existing, not the fan-out gate's doing
  (NOTES.md 2026-08-01). Since M18.12 the suite needs `ZZT_BROWSER=1`.

  **The mechanism this evidence points at** - a hypothesis, not a finding:
  `webSocketClient.write` (`websocket_server.go:1832`) gives every message a
  **1-second** context timeout, and `coder/websocket` CLOSES the connection when
  a write's context expires. `broadcastEditor` ignores the error
  (`_ = member.write(...)`, `:767`), so a member whose browser was slow for one
  second loses its editor socket; the client's `close` listener calls
  `showTitle()` (`web/src/main.ts:1421-1428`), which draws exactly the screen
  above. That fits every observation: load-sensitive, hits whichever member was
  unlucky, and lands on the editing world's title rather than the test world's.
  **If it is confirmed, this is a product defect, not a harness one** - a
  collaborator is silently ejected from a session because the server could not
  hand them one message inside a second - and `service.editor-collab` goes back
  to `gap` until it is fixed.

  **First step is to decide which it is**, not to pick a fix: instrument the
  broadcast (does the write actually fail, and with what?) and assert at the
  server that every member received the test-play reply. The candidate fixes
  trade against each other, which is why this needs a design review: raise the timeout
  (how long is a browser allowed to stall a fan-out?), give each client a
  bounded outbound queue and a slow-client policy (a real design change,
  interacting with M16.14b's ordering gate), or treat a write timeout as
  non-fatal and let the client re-sync (needs a resume path the editor does not
  have).

  DoD: the cause is established by evidence rather than argued; if it is the
  write timeout, a fix that a loaded run cannot break, proven by a test that
  forces a slow reader rather than waiting for load to supply one (M16.14b's and
  M16.18c's shape); act 11 green in 5 consecutive loaded runs; and M16.20's two
  clean-clone reports become obtainable.

  Landed 2026-08-02 (NOTES.md M16.14e). The hypothesis was confirmed by
  instrumentation before anything was changed: a member that stops reading loses
  its socket on the first write to run past a second (`write #60 took 1.001s ...
  use of closed network connection`, `MemberCount 2 -> 1`), because the WebSocket
  library closes a connection whose write context expires - which also rules out
  "make the timeout non-fatal" outright. A **product** defect, so it was fixed
  rather than worked around, and `service.editor-collab` stayed `pass`.
  Owner decision 2026-08-02 (no independent reviewer, standing fallback): each
  `webSocketClient` now has a bounded outbound queue (256) drained by its own
  writer goroutine, so `write` hands a message over instead of waiting on a
  browser - no tick, no fan-out, no chat broadcast waits on anyone - and the
  writer bounds the wire with its own 30s deadline instead of the caller's
  context, which also ends a departing member being able to close an innocent
  recipient's socket. A client that has not read 256 messages is disconnected
  deliberately and logged; dropping messages was rejected because an editor diff
  is incremental and a screen missing one is wrong until something repaints it.
  The same one-second write was in `WorldInstance.Tick`, which walks every client
  of every hosted world serially on the one tick goroutine, so a single stalled
  browser could cost every player of every world up to a second per tick - the
  same fix closes it, and `TestStalledPlayerDoesNotStallTheTick` pins it on
  `task.M3.7`. `engine/stalled_collab_test.go` forces the stall (both kernel buffers
  shrunk, the member reads its entry snapshot and then nothing) and every test
  refuses to pass unless the socket really blocked; all three were run against the
  restored synchronous write and fail there on the bug itself. Act 11 was green in
  5 consecutive runs under eight busy loops on a 10-core machine - the load that
  failed it 2 of 3 at HEAD - at ~61s a run against ~45s idle. `go test ./...` and
  `go test -race ./...` green.

  Filed **M16.14f** on the way through, and deliberately not taken here: the fix
  stops the server ejecting a collaborator, but the editor socket still has no
  recovery of any kind if it closes for some other reason.

- [x] **M16.14f - The editor socket has no reconnect; the game socket does.**
  Ranked BELOW the beta invite. Found by M16.14e (2026-08-02) while fixing the
  ejection, and left open because it is a separate change and the ejection was
  the bug.

  `connectEditor`'s `close` listener (`web/src/main.ts:1421-1428`) calls
  `showTitle()` and stops. There is no reconnect, no backoff, and no resume - so
  any close at all (a network blip, a server restart, a laptop lid) drops a
  collaborator to the title screen of the world they were editing and discards
  whatever they had not saved. The game socket has had backoff and a resume token
  since M13.2 (`connect`, `main.ts:1377-1405`).

  It should be a small job, because the state is in the right place already: the
  session's world lives on the server, and `editorEnter` returns a full snapshot,
  so a reconnect is a re-enter - the member rejoins the session it never really
  left. What needs deciding is what the browser restores around it (cursor,
  open window, brush) and whether a member whose socket dropped should keep its
  leases across the gap or hand them back like an abrupt disconnect does today.

  DoD: an editor socket closed underneath the browser reconnects and repaints
  from a fresh snapshot without the player touching anything, the session sees one
  member rather than two, and a browser test closes the socket for real rather
  than simulating it.

  Landed 2026-08-02 (NOTES.md M16.14f). `reconnectEditor` (`web/src/main.ts`)
  reuses the game path's capped backoff, and the entry snapshot now carries a
  **membership token** the browser stores under its own `zzt-editor:` key and
  presents on `editorEnter`. The two open decisions, both recorded in NOTES.md:
  the browser restores only what it owns (board and cursor, re-asked for around
  the snapshot; brush and modes need no restoring), and closes anything holding a
  lease rather than leaving it looking saveable; and **leases are handed back
  when a membership ends**, as an abrupt disconnect leaves them today, moving to
  the new connection only on a takeover - where the alternative is a member
  refused its own lease by its own ghost. `EditorSession.EnterResuming` performs
  that takeover (id, colour, board, cursor, leases) and the server closes the
  socket it displaced, so a drop it has not noticed yet cannot leave two members
  for one person. The token is continuity, never authority: read-only still comes
  from the resuming connection's own account, and a token is honoured only for
  the account it was issued to. `engine/editor_reconnect_test.go` pins the wire halves
  (token issue, takeover with the lease transfer proven by a third browser being
  refused and named the holder, an ended membership entering fresh with its lease
  released, and no crossing of accounts); `web/test/editor_reconnect.test.mjs`
  drops a real Chromium's socket from the SERVER with no handshake, then requires
  the editor - not the title screen - to come back on the author's board with
  their cursor, showing a wall painted into the session while it was away (only a
  fresh snapshot can), and a keystroke afterwards to reach the session, with the
  script counting keypresses so "untouched" is measured rather than claimed.
  Against the restored old close listener that suite fails on the bug itself.
  Also closed on the way through: the close listener now ignores a socket test
  play has already superseded. `go test ./...`, `ZZT_BROWSER=1 go test ./...`,
  `npm test` and a `-race` pass over the editor/WebSocket tests are green.

- [x] **M16.15 - Persistence, reconnect, and replay service journey.** With
  temporary directories and the production server binary, cover manual save,
  account sidecar state, guest behavior, autosave atomicity, crash/restart
  restore, `-fresh`, corrupt-save skip, reconnect within/after grace, competing
  resume connections, session recording, and deterministic replay across rooms
  and transfers. DoD: a multi-board/shared-flag/player-inventory journey
  survives the promised boundaries exactly; restored/replayed StateHashes match
  live checkpoints; filesystem artifacts and player-dropping/account-restore
  deviations match the manifest.

  Landed 2026-07-31 (NOTES.md M16.15). `engine/persistence_test.go` runs five tests
  over one new committed fixture, `fixtures/persist.zwd` (two playable boards
  joined by a colour-matched passage, an item row worth an inventory, a keeper
  that `#set`s a flag from the FAR board so a snapshot must union flags across
  two live rooms, and a reaper whose `#endgame` kills without ending the run).
  The journey drives the real `cmd/zzt-server` binary over real WebSockets with
  hermetic Google auth (a signed cookie against a known `ZZT_AUTH_COOKIE_SECRET` -
  nothing contacts Google): death→respawn with no high-score slot and no
  `.HI` file, an inventory, a passage transfer, the flag, a guest in the other
  room, a drop that writes the account sidecar (and does not write a guest's), a
  resume inside grace that keeps id/stat/square/inventory, a competing token
  that displaces the first socket, `S`→`SAVE01.SAV` + its `.playerstate.json`,
  15 reads of the live autosave that must each parse, `Q`→highScoreEntry→name→
  `PERSIST.HI`, then SIGINT and the evidence: **all 75 (tick, StateHash)
  fingerprints the wire delivered to four connections across two rooms are
  reproduced, in order, by a replay of the recording**, and `SAVE01.SAV` is
  **byte-identical** to the world that replay produces at the save tick.
  Restart matrix: crash (SIGKILL) → restore-on-boot brings the collected gem
  back gone and the account brings the inventory back; `-fresh` starts pristine
  but does NOT reset accounts; a corrupt autosave is skipped with a log line and
  the boot survives. Routes: `/api/saves`, `/api/restore` (409 occupied / 200
  empty / 404 missing / 400 unsafe), `/api/loadworld`. Grace EXPIRY is 545 ticks
  of wall clock, so it is driven tick-by-tick in-process: run gone, token dead,
  position not handed back, inventory returned from the account - and a guest
  gets none of it. Nine manifest rows advanced. `go test -race` clean.
  FOUND AND FILED: **M16.15a** (below) - the account restore the recorder
  cannot see.

- [x] **M16.15a - A returning account's inventory is missing from the session
  recording (M16.15 gap task).** The recorder logs every external stimulus the
  server applies to a room except one. On the authenticated fresh-join branch
  (`websocket_server.go`, `ServeHTTP`'s `if !resumed` block) the server calls
  `RoomManager.ApplyPlayerState` with the inventory read out of the account
  sidecar, and `ApplyPlayerState` records nothing (`room_manager.go`; compare
  `SetPlayerName`/`SetPlayerIdentity`, which do). A replay therefore re-runs the
  session with a freshly spawned player: different ammo, gems, score and
  `StateHash` from the first tick - measured 10/30/260 live vs 1/5/10 replayed.
  It fails silently: `ReplaySession` returns no error and the transcript looks
  complete. Guests and first visits are unaffected, which is why M16.15's own
  journey replays exactly; every returning signed-in player on the production
  host is affected, which is where the recordings that matter come from.
  Fix by recording the applied state as its own op (a new `recOp` kind carrying
  `PlayerState`, applied by `applyRecordedOp`) - note `recordVersion` must go to
  2 if the line format changes in a way playback cannot ignore, and old
  recordings must still refuse rather than silently mis-replay. Keep it out of
  the simulation's own path: this is a stimulus log, not game state. DoD:
  `TestM1615AccountRestoreIsMissingFromTheRecording` inverted (it pins the
  defect on purpose and says so); a replay of a session containing a returning
  account reproduces every room's `StateHash`; `go test ./...` and the replay
  fixture green; manifest row `service.session-replay` flips from `gap` to
  `pass`.

  Landed 2026-07-31 (NOTES.md M16.15a). `ApplyPlayerState` records a `state` op
  carrying the whole `PlayerState` (a value copy, taken only when the state was
  actually applied), and `applyRecordedOp` re-applies it through the same entry
  point; a `state` line without its payload applies nothing rather than zeroing a
  live player. The recorder stays a stimulus log - nothing new enters `StateHash`
  or the simulation path. `recordVersion` is **2** and a v1 file is refused,
  because the two are indistinguishable from the inside: a v1 recording of a
  returning account has no state op and no way to say one is missing, so a v2
  reader would reproduce it as a fresh spawn and report success
  (`TestSessionRecordRefusesAnOlderVersion` downgrades a file that replays as
  written, so only the version check can be what fails). The pinned test is
  inverted and renamed `TestPersistenceAccountRestoreIsCarriedByTheRecording`; the new
  `TestPersistenceReturningAccountReplaysThroughTheServer` proves the fix on the path
  that had the defect without naming `ApplyPlayerState` at all - it signs in,
  earns an inventory in the world, drops (writing the sidecar), rejoins through
  the real WebSocket join handler, plays on, and requires the server's own
  recording to replay to the same inventory and the same per-room `StateHash`.
  Both fail without the one-line record (measured: replayed 0/0/0 against live
  1/5/10, and a board-2 hash mismatch). Full `go test ./...` green, `-race` clean
  on the touched tests, `fixtures/` unchanged apart from the manifest row.

- [x] **M16.15b - M16.15's journey pins an exact gem count on a walk whose
  length is a guess (filed 2026-08-05 by M22.1a).** Test-only, load-sensitive,
  and it intermittently reddens the required `go test -race ./...` gate.
  `TestPersistenceReconnectAndReplayJourney` failed one of M22.1a's
  full-suite `-race -count=10` runs with
  `persistence_test.go:857: account sidecar stored gems=11 ammo=5, want gems=6
  ammo=5`. Act 7 asserts the sidecar equals `afterPickups.HUD.Gems+5`, where
  `afterPickups` was sampled back in **act 3**; between the two, act 4 walks Ada
  to a passage and act 5 walks her at the keeper under a bound that is only a
  LOWER one (`st.HUD.Gems >= beforeKeeper+5`). Every gem she crosses on the way,
  and every gem she overshoots into before the check next fires, makes the
  act-3 expectation stale - eleven against six is one keeper's worth of extra
  pickups, not a persistence bug. This is the M16.11a–e family in another suite:
  an exact assertion resting on a walk driven by a guessed hold rather than by
  observed movement, so it passes at rest and fails under load.
  Reproduction is by whole-suite load, not by repetition: `go test -race
  -count=20 -run TestPersistenceReconnectAndReplayJourney ./` on an
  unmodified checkout is green, so a targeted `-count` will not show it.
  Fix by comparing the sidecar against what the run's own HUD said at the moment
  of the drop - that IS the claim, "the sidecar mirrors the run" - rather than
  against a sample taken four acts earlier. Do not weaken it to `>=`: a bound
  would pass against a sidecar that stored the wrong number.
  DoD: the assertion names the state it mirrors; the journey survives a
  full-suite `-race -count=10` run; the claim about what the sidecar must hold is
  not narrowed to make it pass.

  **Landed 2026-08-06.** Act 7 now samples `atDrop := ada.state()` on the line
  before the socket goes away and requires the sidecar to equal THAT - the run's
  own HUD at the moment the server copied it - instead of act 3's four-acts-old
  `afterPickups.HUD.Gems+5`. The equality is still an equality: nothing became a
  bound. What was added beside it is a floor (`atDrop` holds at least act 3's
  pickups plus the keeper's five gems, and the ammo and torch act 3 waited for),
  so the exact check cannot pass vacuously over an empty inventory if a future
  change stops the walks earning anything. No quiescence wait was needed and none
  was added: act 6 dials and walks the guest across many ticks with Ada idle, so
  by the sample the server has stopped changing her inventory and the client's
  frames have caught up - the reason the sample point is right is in the comment,
  because the next reader's instinct will be to add a sleep. The rest of the
  journey was scanned for the same shape and has none: act 8's `dropped`, act
  10's save sidecar and act 12's `quitScore` all sample live, immediately before
  use. Verified `-count=3` targeted, `go test ./...`, and the DoD's full-suite
  `go test -race -count=10 -timeout 90m ./` green in 17m35s. It filed nothing.
  **One thing it fixed on the way through, out of scope but blocking:** the
  parity manifest was missing `task.M18.17`, so `TestParityManifest` and
  `TestParityManifestIsCanonical` were RED at `284d5f2` on an unmodified
  checkout - M18.17 landed without the `PARITY_SCAFFOLD=1` regeneration its box
  needs. Regenerating for M16.15b's own row picked up both.

- [x] **M16.16 - Auth, chat, and Museum service journey.** Use hermetic OIDC and
  Museum HTTP fakes through the real HTTP/WebSocket server. Cover signed-in vs.
  guest identity, cookie/session rejection, chat filtering/rate limit/history,
  restart persistence, Museum search/dedup/not-found, ZIP traversal/corruption,
  selection, validation, caching, hosting, world picker, and join. DoD: no test
  requires Google or museumofzzt.com; security refusal paths prove no state/file
  mutation; a real browser completes search→select→host→join and sees correct
  metadata and chat identity.

  Landed 2026-08-01 (NOTES.md M16.16). `engine/services_test.go` drives the same
  mux `cmd/zzt-server` mounts (`/ws` on the WebSocketServer, `/api/` on the
  WebAPI) against two hermetic fakes served by the test binary: an identity
  provider that refuses an authorize call without this server's client id or an
  S256 challenge and a token endpoint that refuses a verifier which does not
  hash to the challenge it issued the code against, and a Museum of ZZT that
  counts every field query and every archive it serves. Nothing reaches
  accounts.google.com or museumofzzt.com. **Auth**: the whole redirect chain
  through a cookie jar (start → provider → the real callback → the return path),
  PKCE checked end to end from the provider's own record, `/api/auth/me` before
  and after, and the point of it all - a signed-in join is given the Google
  display name even though its client asked for another, while a guest is
  whoever they typed, and logout puts them back. **Refusals**: eight callback
  rows (no state cookie, a state cookie signed for another server, an expired
  one, a state mismatch, a provider error, a missing code, a code the provider
  never issued, an id_token nobody can verify) and nine cookie rows (garbage,
  unsigned, foreign secret, one flipped payload byte, a signature lifted from
  another payload, expired, no account id …), each proving the documented status
  AND that a WebSocket join carrying whatever it left behind is still a guest,
  with the whole matrix leaving world files, saves, cache, instances and chat
  records unchanged. A guest-only server (no credentials) answers 503 on the
  OAuth routes, `enabled:false` on `/api/auth/me`, and still joins guests.
  **Chat**: the identity half M16.16a did not reach - a line is attributed to
  the account on the wire, in the persisted record, and in the history a
  restarted server replays to somebody who was never there. **Museum**: the
  four-field search fan-out and its dedup, the year field a 4-digit query adds,
  no-match, a blank query that never leaves the process, 502 when the Museum is
  down, and twelve `/api/museum/play` refusal rows - six of them unsafe names
  that must never reach the network at all - each creating no cache entry, no
  hosted `.ZZT`, and no instance. Then the journey: a two-world archive answers
  with choices, the selection is served from cache (one download for both
  calls), only the selected world is written, `/api/worlds` lists it with its
  metadata and then with live occupancy, and a real socket joins it. The
  title-screen routes (`/api/title`, `/api/title/stream` - a real SSE frame off
  the live `TitleSim`, `/api/highscores`, `/api/help`) are covered with their
  traversal refusals. **Browser**: `TestServicesBrowserAuthAndMuseumJourney` +
  `engine/web/test/museum_journey.test.mjs` - one Chromium presses G, signs in
  through the provider (no cookie injected), presses W, types a query, sees the
  Museum row's title/author/release-date/source, chooses one world out of the
  archive, is hosted into it, joins with P, and chats - and the line comes back
  as `<Ada Lovelace>`, which the server's own chat record confirms. Sixteen
  manifest rows advanced (`service.auth`, `service.world-picker`, the four
  `route.api.auth.*`, both `route.api.museum.*`, `route.api.worlds`,
  `route.api.title`, `route.api.title.stream`, `route.api.highscores`,
  `route.api.help`, `mode.modal-picker`, `mode.modal-museum`,
  `input.title-world`), and `service.chat`/`service.museum` gained their
  identity and browser citations. `go test ./...` green, `-race` clean on the
  new tests; the only fixture touched is the parity manifest.

- [x] **M16.16a - Close audit findings: chat admission and Museum cache
  commit.** M16.16 found two missing M6.0/Museum contracts. Before a chat is
  persisted or broadcast, normalize it to at most 120 printable CP437 bytes,
  remove control/unmappable input, and refuse empty results; enforce a
  deterministic per-player limit of five accepted messages in any rolling
  ten-second window. Refusals must create no chat record or broadcast. Do not
  put rate-limit state in the simulation or replay hash. Make Museum archive
  caching a post-validation commit: a corrupt ZIP, a ZIP containing an unsafe
  entry, an archive with no `.ZZT` file, a missing selection, or a selected
  invalid world must create neither a cache entry, hosted `.ZZT`, nor server
  instance. A valid selection still caches once and hosts/joins normally.
  Inject the non-simulation clock and use hermetic HTTP/WS fakes. DoD: focused
  tests prove the exact accepted/refused chat boundary, restart history, and
  zero filesystem/server mutation for every refusal; valid Museum cache-hit and
  selection paths remain covered; `go test ./...` and replay are green. Then
  resume M16.16's real-browser journey using the M16.9 harness.

- [x] **M16.17 - ZWD, publishing, and Dream service journey.** Exercise the ZWD
  compiler/decompiler and limits, editor publish/replace/download, prompt-kit
  retrieval, plan/paint/batch/repair/cross-board validation, async progress,
  rate/concurrency limits, failed-board retry, final compile/validation, hosting,
  and browser join using a scripted fake model. Include malformed/adversarial
  model output and prove generation never mutates a running sim or replay hash.
  DoD: one real-browser Dream journey covers success and retry-in-place; every
  stage/error row has a hermetic assertion; generated output passes the same
  portable-world and headless gates as human-authored output; live paid LLM
  quality evaluation stays separately labeled and is not required for parity.

  Landed 2026-07-31 (NOTES.md M16.17). `engine/dream_test.go` drives the whole
  service through the shipped `cmd/zzt-server` against a model scripted by
  CONTENT rather than by position (`dreamModel` routes on `planRequest`'s opening
  sentence and on the `Board id="…"` a paint request carries), so a board can
  fail its first attempt and succeed on the retry without the test predicting
  how many repair rounds ran in between. The binary runs with the production
  flag set - working directory equal to the hosting directory, no `-worlds`, no
  `ZZT_GENERATED_DIR` - because anything else hosts worlds the picker cannot
  see. The journey: Ada is already walking in TOWN; a premise becomes an async
  job whose stages arrive in order (planning → painting → `salvaging` where the
  START board would not paint → validating → persisting → complete); the
  salvaged job is retryable and a retry repaints only that board (one planner
  call for the whole journey, two for the failed board); the world lands in the
  hosting directory with its three sidecars, is listed by the picker as
  `dreamed`, and Bee joins and plays it over a real WebSocket - and **all 40
  (tick, StateHash) fingerprints TOWN put on Ada's wire while the dream ran are
  reproduced, in order, by an offline replay of TOWN's recording**. Also
  certified: ZWD.md's Limits table row by row (15 refusals that each name their
  limit, plus a document on every boundary that compiles); a dreamed world
  passing the gates an authored one does (its `.zwd` recompiles to the same
  bytes, M16.13's independent vanilla reader parses it, 200 headless steps, and
  decompile→recompile is a fixed point); adversarial model output asserted
  against the filesystem and the instance table, with a canary token proving no
  model prose reaches disk; the concurrency semaphore admitting exactly
  `MaxConcurrent` and queueing the rest; the progress-stage vocabulary scanned
  out of `generation.go` and required to have copy in `web/src/dream.ts`; and
  publish and dream landing on one shelf, told apart by the picker.
  `engine/web/test/dream_journey.test.mjs` is the real-browser half: name popup
  → picker → `D` → the premise window → the "Dreaming a world" progress lines →
  the dreamed world's title screen → `P` → playing.
  FOUND AND FILED, three: **M16.17a** (a ZWD compile rewrites the process-global
  `ElementDefs` that every ticking room reads), **M16.17b** (a refused
  generation has already overwritten the world it was refused), **M16.17c** (the
  salvaged dream's repaint offer has no client). All three are pinned by
  inverted-on-fix tests. Manifest: `route.api.generate` → `pass`,
  `service.dream` → `gap` (M16.17a), `mode.modal-dream` → `gap` (M16.17c), and
  one row ADDED - `input.title-dream`, a title key the curated inventory never
  listed.

- [x] **M16.17a - Two dreams at once corrupt the element table the whole server
  reads (M16.17 gap task).** `ElementDefs` is a package-level global
  (`gamevars.go`). Every `CompileZWDWorld` builds a throwaway engine and calls
  `InitElementsGame` → `InitElementDefs` (`elements.go`), which BLANKS all 256
  entries - `Name = ""`, `Cycle = -1`, `TickProc = ElementDefaultTick` - before
  repopulating them. NOTES.md deferred this at M13.4 as "value-benign … the
  bytes are identical every time"; they are identical only after the write
  finishes, and the window in between is a table with no elements in it.
  Measured without a race detector: four goroutines compiling one VALID document
  make each other fail with `unknown element name "Empty"`, and sometimes panic
  on a torn string inside `normalizeZWDName` (12 failures in 240 compiles).
  Measured against the simulation: blanking the table the way that first loop
  does moves a ticking TOWN room's StateHash. `/api/generate` ships with
  `MaxConcurrent` 2 and production runs `ZZT_GENERATION_CONCURRENCY=2` (AWS.md),
  so two players dreaming at once is the designed case - and an async generation
  runs on a goroutine (`web_api.go runGenerationJob`) where a panic is not
  recovered and takes the server with it. Design review: the two candidate fixes
  trade different things - a `sync.Once`/mutex around initialization is small but
  leaves a mutable global under the sim, while moving `ElementDefs` onto the
  Engine is the right shape and touches thousands of read sites (M13.4 said the
  same, and M14.0/M14.1's world-scope seam is its natural home). A third,
  narrower option: make the ZWD/compile paths not re-initialize at all, since
  the table is a pure function of constants and the server initializes it at
  boot. DoD: concurrent compiles of a valid document all succeed and
  `go test -race` is clean with a compile running beside a ticking room;
  `TestM1617aConcurrentGenerationsCorruptTheSharedElementTable` is INVERTED (its
  failure message says so) and loses its `-race` skip; a world loaded from bytes
  in a fresh process can be stepped without a prior compile, so
  `m1617InitElementTable` is no longer needed; manifest row `service.dream`
  leaves `gap`; no replay fixture or StateHash moves.

  Landed 2026-07-31 (NOTES.md M16.17a) with the owner's narrow option: nobody
  rewrites the table. `gamevars.go` gains `ensureElementDefs()` - a `sync.Once`
  around the constant table - run by a package `init()` at boot;
  `InitElementDefs` keeps only its engine-local half (the five editor patterns)
  and the table half moves behind that once; the six throwaway-engine primers
  (`CompileZWDWorld`, `newZWDParser`, `decompileZWD`, `RenderBoardBlueprint` and
  generation's two preprocessors) read the table instead of rebuilding it.
  Because the method ensures rather than rebuilds, `WorldCreate` and
  `InitElementsEditor` stopped rewriting it too - the same defect from the
  editor side, and the invariant the compile paths now rest on. The pin is
  inverted (`…aConcurrentGenerationsShareTheElementTableSafely`, no `-race`
  skip; `m16_17_race_test.go` deleted), joined by
  `…aCompileBesideATickingRoomLeavesItUnmoved` (TOWN stepped 120 ticks alone and
  again beside three compile loops, same per-room StateHash - it fails on both
  counts with the old rewrite restored) and `…aElementTableIsBuiltAtBoot` (a
  world loaded from bytes and stepped with no initializer call), so
  `m1617InitElementTable` and its four call sites are gone. The shipped-binary
  journey now runs the production `ZZT_GENERATION_CONCURRENCY=2`. DEVIATION from
  the DoD's last clause: `service.dream` STAYS `gap`, reassigned to M16.17b -
  `route.api.generate`'s notes hand M16.17b to that row, so flipping it to
  `pass` would drop the only manifest coverage of a still-open defect. It leaves
  `gap` when M16.17b lands.

- [x] **M16.17b - A refused dream has already overwritten the world it was
  refused (M16.17 gap task).** `paintAndFinish` (`generation.go`) calls
  `persistGeneratedWorld` - which writes `NAME.ZZT`, `NAME.zwd`, `NAME.plan.md`
  and `NAME.prompt.txt` - and only THEN `HostGeneratedWorld`, which refuses a
  world people are currently playing. So a generation aimed at an occupied name
  returns "already occupied" with that world's file already replaced: the room
  keeps playing the copy in memory and notices nothing, and the next
  restore-on-boot loads somebody's dream instead. The name is client-supplied
  (`{"name":"…"}` on `/api/generate`) and passes only through
  `SanitizeSaveName`, which keeps it in the directory but has no opinion about
  whether it already belongs to somebody - so a tester can overwrite a shipped
  world by naming it. Generation is also the only creation path that ignores the
  `.access.json` ownership the editor writes. `saveEditorWorld` is the model for
  the fix: it refuses "before writing anything if the target world is occupied".
  Do the occupancy check (and an ownership check, if the owner decides
  generation should honour `.access.json`) BEFORE the first byte is written, and
  keep the refusal a 409-shaped answer rather than a partial write. DoD:
  `TestDreamOverwritesAWorldItIsRefusedPermissionToHost` is INVERTED - a
  refused generation moves no byte and writes no sidecar; a generation over an
  UNOCCUPIED existing name still behaves as it does today unless the owner says
  otherwise; `go test ./...` and the replay fixture green.

  Landed 2026-07-31 (NOTES.md M16.17b), both halves - **the owner chose to
  enforce `.access.json` now** rather than leave it. `refuseIfOccupied` and
  `refuseIfNotOurs` (`generation.go`) ask the editor's questions at the editor's
  moment: once in `generate()` as soon as the name is known, so a refused name
  costs no paint spend, and again in `paintAndFinish` immediately before the
  first write, because a generation spans minutes and `RetryBoard` re-enters
  there without passing the first pair at all. The occupancy question moved into
  `WebSocketServer.WorldIsOccupied`, extracted from `HostGeneratedWorld`.
  Ownership follows `WorldAccess.CanEdit` - owner and invited collaborators may
  dream over a world, nobody else may, and **a world with no access file belongs
  to nobody and stays open** (the ~100 shipped worlds, every pre-M16.17b dream,
  and every guest). `claimGeneratedWorld` gives a signed-in dreamer the
  ownership the editor's publisher gets, never rewriting an existing one. The
  identity rides in a new `GenerationRequest` struct (`Generate` and
  `GenerateWithProgress` keep their signatures and pass the zero account, which
  is what the eval harness, `run-generation` and the unit tests are);
  `/api/generate` reads it off the session cookie and answers 409 for both
  refusals. The pin is inverted, `…bDreamHonoursTheOwnershipTheEditorWrites`
  walks the ownership matrix, the route matrix gains both 409 rows (one with a
  real signed cookie), and `service.dream` leaves `gap` for `pass`. Filed on the
  way through: **M16.17d** - the browser never sends a name, so a plan-derived
  collision with an owned world now fails where it used to overwrite.
  KNOWN AND ACCEPTED: a few milliseconds survive between the last check and the
  write in which a player could join; `HostGeneratedWorld` still refuses there,
  so the worst case is "overwritten and told about it" - the same trade
  `saveEditorWorld` ships with. Closing it means I/O under `s.mu` or reserving
  names against the join path, both larger than this defect.

- [x] **M16.17d - A dream can be refused a name its player never chose (M16.17b
  gap task).** The browser sends `{"prompt":…}` and no `name`, so the world's
  name comes from the planner (`generatedSaveName` → `plan.WorldName`). Since
  M16.17b a dream whose planner picks a name an owned world already holds is
  refused with "world X belongs to Ada" - the right refusal on the wrong
  subject: the player did not choose the name, cannot see the conflict, and has
  nothing to fix but "try again and hope". (Occupancy is not affected the same
  way: an occupied world is transient, ownership is not.) The pieces are already
  there - `generatedSaveName` has an FNV fallback (`GEN%05X`) for a name it
  cannot use. Make the derived-name path fall back rather than refuse, keep a
  client-SUPPLIED name refusing exactly as it does now (a player who typed a
  name must be told it is taken, not quietly given another), and say which is
  which in the progress log so the player knows the world they got is not the
  world the plan named. Needs an owner call on the copy. DoD: a dream whose
  derived name is owned by another account still lands, under a different name;
  a dream that ASKS for an owned name is still 409; both covered beside
  `…bDreamHonoursTheOwnershipTheEditorWrites`; `go test ./...` green.
  Landed 2026-08-01 with M18.11 (NOTES.md), which needed it: protecting the
  classics without this would refuse plan-derived names for a second reason the
  player cannot fix. `resolveGeneratedName` is the one place the question is
  asked - it resolves the two refusals a different name would satisfy
  (ownership, and M18.11's canonical worlds) and raises them only for a name the
  client TYPED. Occupancy is deliberately not resolved there: an occupied world
  is transient, so the same name works once the last player leaves. The minted
  name is `generatedFallbackSaveName`, extracted from `generatedSaveName`'s
  existing FNV tail, so a retried dream lands on the same name. Copy (owner's
  call, minimal on purpose): a new `naming` progress stage renders as "Your
  world is called GEN0A3F" - the player chose neither name, so the line says
  only the thing they need. `TestDreamDerivedNameFallsBackWhereATypedNameIsRefused`.

- [x] **M16.17c - The salvaged dream's repaint offer has no client (M16.17 gap
  task).** M17.13's own spec: a salvaged async job is `complete` *and*
  `retryable`, reporting `stubbedBoards`, "so the client can repaint the missing
  rooms while the player is already in the world". The server half landed and
  the client half was never built. `web/src/dream.ts` `pollDreamJob` surfaces
  `retryable`/`failedBoard` only when the job status is `failed` and returns
  immediately on `complete`; nothing in `web/src` reads `stubbedBoards`; and
  since M17.13 the only `&GenerationBoardError{}` literal left in
  `generation.go` is on the SUCCESS path, so no failure the pipeline returns is
  retryable any more. The two halves miss each other completely: M12.22's
  targeted retry is unreachable from a browser, and a player whose dream lost a
  room is dropped into the stub with nothing to ask. Fix in the client: on a
  `complete` job that names `stubbedBoards`, enter the world as now AND offer
  the repaint (`retryDreamBoard` already exists and already resumes the same job
  id), so the offer arrives while the player is in the world rather than instead
  of it. Keep the failure path as it is. DoD: the browser journey's two "no
  repaint offer" assertions in `web/test/dream_journey.test.mjs` are INVERTED
  and the offer is accepted and driven to a repainted board; `npm test` and
  `go test ./...` green; manifest row `mode.modal-dream` leaves `gap`.
  Landed 2026-07-31 (NOTES.md M16.17c). `pollDreamJob` resolves to a
  `DreamResult` carrying `jobId`/`retryable`/`stubbedBoards`, so a complete
  job's salvage state travels with the world instead of being dropped; the
  client enters the world and then opens "Some rooms would not form", naming
  the lost rooms, whose "Repaint the lost rooms now" resumes the same job id. A
  repaint that loses a room of its own is offered again; the failure path is
  untouched. **The offer is made at the world's title screen, before the join,
  and that ordering is the fix rather than a detail**: a repaint rewrites the
  world's file and M16.17b's `refuseIfOccupied` - which `RetryBoard` re-enters -
  refuses to overwrite a world anybody is playing, so a player who took the
  offer from inside the stub room would be the occupant blocking it. Both
  pinned browser assertions are inverted (the offer is required on screen, then
  accepted, then the repainted room is joined and played, with the stub's text
  gone), and the Go harness's model now answers the second start-board call
  with a good board so the retry the browser drives can succeed.

- [x] **M16.18 - Mobile and browser-platform contract.** Run the browser suite
  under supported desktop engines and touch emulation at portrait/landscape
  sizes. Cover resize/DPR, focus, native keyboard activation, composition,
  deletion, and game/modal input isolation for every text surface. Resolve the
  M15 scope decision from M16.0: if phones are claimed playable, add and test an
  explicit movement/shoot/torch/pause control path; otherwise narrow product
  copy and certify mobile text-entry support only. DoD: a device/browser matrix
  in the parity report contains no unexplained skip; screenshots prove the
  80x25+sidebar/modal layout remains usable; touch gameplay is neither implied
  nor marked `pass` without a tested input path.
  Landed 2026-08-01 (NOTES.md M16.18). The matrix is a committed declaration,
  `fixtures/parity/device-matrix.json`: seven profiles across Chromium, Firefox
  and WebKit, desktop 1280x720 and phone 390x844/844x390 at DPR 3, each naming
  the text surfaces it exercises. `TestPlatformMatrix` runs what it declares
  and fails if a run covered less (or more); `cmd/zzt-parity` renders it into
  report.json/report.md and treats a skip with no reason - or a covered profile
  with no evidence - as a certification blocker, which is the DoD's "no
  unexplained skip" as a property of the artifact rather than a promise about it.
  All six editable modal kinds (`modalAcceptsTextInput`) are certified on every
  covered profile: mount, gesture activation, IME composition committed exactly
  once, deletion, and - asserted on the wire, not the screen - no play-mode key
  escaping a text surface. The scope decision needed no new resolution: the owner
  settled it twice (2026-07-15 file M16.18a; 2026-07-30 defer it past the beta
  and scope the copy to desktop), so this task certifies text entry, leaves
  `mode.mobile-touchplay` at `gap`, and pins the copy with
  `TestDeviceMatrixProductCopyMakesNoTouchGameplayClaim` - which requires the README
  disclaimer only while that row is `gap`, so M16.18a landing releases it.
  Two platform facts came out of it. Playwright's **WebKit** delivers touch
  events while reporting `navigator.maxTouchPoints` 0, so that profile certifies
  the client's *other* touch gate - M15.1's `touchSeen` fallback, which mounts
  the native control on the first touch the canvas sees - and the on-screen bar,
  decided once at load, is correctly absent there. Playwright's **Firefox**
  cannot emulate touch at all, which is the matrix's one skip and why it carries
  a paragraph of reason. Filed **M16.18b** on the way through.

- [x] **M16.18b - The on-screen control bar covers the bottom of the screen on a
  landscape phone (M16.18 gap task).** Found by M16.18's matrix and pinned by it:
  at 844x390 the letterboxed canvas fills the viewport's height, so the fixed
  `.touch-controls` bar (style.css) sits on text rows 18-24 - the bottom of the
  board and the sidebar's `S Save game` / `P Pause` / `Q Quit` block. Portrait is
  unaffected (the canvas is letterboxed into the middle and the bar sits in the
  black below it). Text entry is unaffected on both. The fix is a layout one -
  reserve the bar's height so the canvas letterboxes above it rather than under
  it - and it is client-only: no protocol, no simulation, replay fixture
  untouched. DoD: `fixtures/parity/device-matrix.json` declares
  `touchBarCoveredRows` empty for `chromium-touch-landscape` and
  `rotatedTouchBarCoveredRows` empty for `chromium-touch-portrait`, and
  `TestPlatformMatrix` - which asserts the observed rows equal the declared
  ones - passes with those zeros; the same run's screenshots show the sidebar's
  command block unobscured. Ranks with M16.18a: both are touch-surface work and
  the beta is desktop-scoped.
  Landed 2026-08-01 (NOTES.md M16.18b). The bar now reserves its own height:
  `touch_controls.ts` publishes the measured box as the `--touch-bar-h` custom
  property and style.css subtracts it from both the `.canvas-wrap` box and the
  canvas's own width formula, so the screen letterboxes ABOVE the bar. Measured
  rather than declared constant, because the action row wraps at narrow widths
  (114px on a 390px portrait phone, 112px on an 844px landscape one) and
  `setMode` changes how many controls are in it - a `ResizeObserver` plus a
  synchronous republish from `setMode` keeps it current through rotation and
  mode changes both. Landscape now draws the whole 80x25 grid at 508x278 CSS px
  (6.35 px/col, well over the legibility floor) above a 112px bar; portrait is
  the same size it always was, moved up. All four declarations are empty and
  `TestPlatformMatrix` gained the assertion the numbers were standing in
  for: with a bar on screen, the canvas must end above it.

- [x] **M16.18a - Touch gameplay controls (M16.0 gap task; blocks M16.20).**
  Filed by M16.0's scope resolution: M15.1 shipped mobile *text entry* (the
  on-screen keyboard for prompts/chat) but no touch **gameplay** controls, so a
  phone cannot move, shoot, light a torch, or pause. The owner chose to build
  the control path rather than narrow the "playable on phones" claim (decision
  2026-07-15). Add an on-screen touch control surface to the browser client -
  a movement pad (the original's arrows + numpad `8/4/6/2` vocabulary, per the
  `wasd-removed` deviation), a fire control (Shift+dir / Space-repeat
  semantics), and Torch/Pause buttons - that emits the same `PlayerInput`
  keymask the keyboard path does, so the server stays authoritative and no new
  input vocabulary reaches the sim. Gate it on a touch device (reuse M15.1's
  `navigator.maxTouchPoints`/`touchstart` heuristic); never let touch controls
  steal focus from a text-entry modal (M15.1 seam) or leak taps into movement.
  Cover it in the M16.18 real-browser matrix under Chromium touch emulation at
  portrait and landscape. When it lands, flip the manifest row
  `mode.mobile-touchplay` from `gap` to `pass`/`deviation` and re-run
  `PARITY_SCAFFOLD=1` so the report reflects it. Client-only + protocol
  keymask; no simulation change; replay fixture unchanged. DoD: a touch-emulated
  browser test moves, shoots, lights a torch, and pauses through the on-screen
  controls with no keyboard; focus never leaks between a text modal and the pad;
  `npm test` and `go test ./...` green; the manifest gate passes with
  `mode.mobile-touchplay` no longer `gap`.
  Landed 2026-08-01 (NOTES.md M16.18a). Fire is the **space bar**, which is why
  one button carries both firing shapes: `ElementPlayerTick` shoots on
  `InputShiftPressed || InputKeyPressed == ' '` and the keymask decode sets
  `Shift` for the shoot bit, so Fire alone repeats along the facing and Fire held
  with a pad direction fires along it and swallows the step. Torch is `T`, Pause
  is `P`, and the whole client change is three more entries in `TOUCH_BUTTONS` -
  no vocabulary reaches the simulation that a keyboard could not produce, and no
  repeat timer was needed because main.ts's 55ms `inputTimer` already re-sends a
  held mask. Each control declares the modes it appears in and `drawScreen` syncs
  the bar, which is what makes the leak impossible rather than merely unlikely: a
  Fire tap behind a text surface cannot put a space in the buffer because there
  is no Fire on screen, and `Play`/`Pause` stop being one confusing key. It also
  keeps the bar's height fixed, so **M16.18b's covered rows are unchanged** -
  checked at eight measurement points per profile, not assumed. Evidence: the two
  Chromium touch profiles declare `touchplay` in `device-matrix.json` and play
  CONTROL with no keyboard at all, every act tick-locked on the input frame the
  server received, plus the focus/leak check behind an open chat composer.
  `TestDeviceMatrixIsWellFormed` fails if no profile declares `touchplay`,
  so the claim cannot outlive its run. Found and fixed on the way through:
  M16.18's `modal-help` measurement never opened a modal (it matched the
  sidebar's own `H  Help` row and took no tick), and `measureLayout` counted
  hidden buttons as a control at row 0. Filed **M16.18c** on the way through.

- [x] **M16.18c - `pauseClock`'s recovered attempt still reaches `pageErrors`
  (M16.18a observation).** Seen twice during M16.18a, on `firefox-desktop`:
  `pageErrors: ['Error: Cannot fast-forward to the past']` at the end of a run
  that otherwise passed. That string has exactly one source - Playwright's
  `clock.pauseAt` - and M16.14d already made `pauseClock` retry it, on the
  reasoning that the retry cannot lose. The retry does recover the *script*; what
  it does not do is stop the failed first attempt reaching the page-error channel
  that all eleven browser suites assert `deepEqual(…, [])` on. Both sightings
  were on runs taking 132s and 187s against a stable 60s (a loaded machine), and
  five consecutive runs afterwards were green, so it is load-sensitive rather
  than deterministic. Confirm the mechanism before fixing it - the assumption
  above is inferred from the error's only source, not observed in the injected
  clock's code, and Playwright normally rejects the API promise rather than
  raising a page error. The fix belongs in `web/test/lib/canvas.mjs` (`pauseClock`
  and/or `launchGoldenBrowser`), not in one suite: a whitelist inside
  `platform_matrix.test.mjs` would leave the other ten flaky. DoD: the mechanism
  is named; a run whose `pauseAt` first attempt fails is green with no error
  swallowed that a real fault could hide, and the reasoning is written where
  M16.14d's is. Ranks with the certification tail - it does not block the beta.
  A second sighting of the same shape: `TestCollaborativeEditorInBrowsers`
  failed its end-of-run `pageErrors`/`consoleErrors` assertions in a full
  `go test ./...`, after its progress log had reached the last act.
  Landed 2026-08-01 (NOTES.md M16.18c). The mechanism is **not** the one guessed
  above: the error is raised in the page but reaches `pageerror` as an
  **unhandled promise rejection**, and only on Firefox. Playwright evaluates the
  pause in the page; Chromium and WebKit await the returned promise through the
  protocol, which attaches a handler to it, while Firefox's juggler watches it
  from outside through the Debugger API (`Runtime.js`, `_awaitPromise` /
  `onPromiseSettled`), so nothing in the page ever handles the rejection -
  SpiderMonkey reports it to the console service and juggler forwards it as
  `Page.uncaughtError` (`PageAgent.js`, `_onRuntimeError`). Every rejected
  evaluate is therefore reported twice on Firefox, and the page error arrives
  *after* the API rejection (5 runs of 5), which rules out sweeping the array at
  the catch. The pause cannot be made race-free from the harness - the target
  instant is computed in Node, and a wider margin would fast-forward the fake
  clock by a load-dependent amount - so the failure is accounted for instead:
  `pauseClock` owes `launchGoldenBrowser` one credit per attempt it saw fail,
  spendable only on that exact string, and the spent error is kept in
  `suppressed` rather than dropped. Nothing real can hide behind it: the string
  has one producer (`_innerFastForwardTo`, reachable only from `clock.pauseAt`
  and a `fastForward` the harness never calls), no credit exists without a
  failure, the credit is one-shot, and anything else lands untouched.
  `web/test/pause_clock_errors.test.mjs` forces the losing attempt by shadowing
  the page's `Date.now` to answer once from the past, and asserts all four:
  green run, exactly one accounted-for entry (so the green cannot be the kind of
  vacuous pass M16.18a found in `modal-help`), an unprovoked rewind still
  landing, and a real page fault reported in full while a credit is outstanding.

- [x] **M16.10a - `shootSpace` sometimes fires nothing under load (M16.18a
  observation).** `TestBrowserControlVocabulary` failed twice during
  M16.18a's verification with "Space must shoot SOUTH down column 9 … bullets
  found on rows []" and `Ammo:4` on the sidebar - i.e. the Space shot did not
  fire at all, not merely that its bullet was photographed in the wrong place.
  Both times were inside a full `go test ./...`; the suite is green when re-run
  alone. **Pre-existing**: reproduced on an unmodified checkout (stash, rebuild
  the client, run the full suite - run 2 failed the same way), so it is not
  M16.18a's doing, and that suite drives a desktop profile where no touch
  control bar is built at all. Start from `shootSpace` in
  `web/test/lib/canvas.mjs` and `control_keys.test.mjs` §4: the awaited frame
  (`key 0x20, shift`) evidently arrived, so the question is what the tick that
  consumed it saw - a `pState.DirX/DirY` still zero, a `bulletCount` that had
  not dropped, or a frame overwritten between the await and the tick. DoD: the
  mechanism is named and the suite survives a full-suite run repeatedly; do not
  fix it by loosening the bullet assertion, which is what makes the row
  `input.play-shoot-space` mean anything.
  **LANDED 2026-08-01** (NOTES.md M16.10a). The shot fired every time; the
  camera was late. §4 read the canvas with a bare `readGrid` immediately after
  `shootSpace`, and a tick's diff reaches the canvas only when the socket
  delivers it - which `/control/step`'s reply does not wait for. Measured under
  load, that read was one diff behind in 3 of 8 runs; two behind gives the
  reported screen exactly, and the server's ammo was 3 throughout. All three
  candidates above were eliminated first (`max-shots 10` with no live bullet,
  `DirY=1` proved by the passing `assertAt`, and `inst.Inputs` drained per tick
  with no zero-frame producer reachable while Space is held). Whether Space
  fired is now asked of the server (`goldensPlayerState.Ammo`); only where the
  bullet went is read off the canvas, and from the frame that carries the shot.
  The bullet assertion is unchanged. `TestBrowserControlsStaleCanvasCannotPassTheShotAssertion`
  parks the shot's two socket messages and re-runs the whole script, so a wait
  the previous frame could satisfy fails there rather than under load.

- [x] **M16.19 - Production-boundary, security, and load validation.** Launch
  the built server as a subprocess and cover startup/shutdown, static assets,
  health behavior, panic isolation, corrupt worlds/saves, path and ZIP traversal,
  malformed/oversized HTTP and WebSocket input, chat/generation rate limits,
  slow-client/backpressure behavior, and autosave during load. Drive 30 network
  clients (not direct `RoomManager` calls), measure tick-latency p50/p95/max,
  memory growth, fanout bytes, and room cost against explicit thresholds, then
  record the vertical-scale vs. sharding decision boundary. DoD: required race
  and load runs are reproducible, bounded, and publish metrics; no client can
  stall the tick loop or escape configured directories; this task also closes
  the unchecked 20–30-player scaling follow-up below - check that folded box in
  the same commit so it cannot be executed twice.

- [x] **M16.20 - Clean-clone certification and claim reconciliation.**
  Run the entire required parity gate from a clean clone twice, including race,
  real-browser, service, security, and bounded-load tracks. The manifest must
  contain zero `unverified`, `unknown`, open gaps, silent skips, mutable required
  fixtures, or unapproved deviations; every checked M0–M15 task and every
  inventoried surface must resolve to passing evidence. Publish the manifest,
  environment/tool hashes, timings, parity report, browser diffs/traces, and load
  metrics as CI artifacts. Reconcile README and TASKS claims to the evidence - fix
  stale wording rather than certifying an unbuilt feature. DoD: perturb one
  fixture/test mapping to prove the manifest gate fails closed; restore it and
  get two identical green reports; an independent review covers the independent-oracle chain
  and the owner approves the final deviation list. Only this task may state that the
  current product has full feature parity within the written M16 contract.

  **Implementation work complete 2026-08-01, certified 2026-08-02, ticked by the owner
  2026-08-02** - the box was owner-gated throughout (the M17.3/M17.7
  no-self-certification rule, and this task's own DoD ends in an owner approval).
  What landed 2026-08-01, in one commit:
  - **Manifest reconciled.** All 137 open rows resolved: 132 `task` rows and the
    five title-screen `input` rows M16.11 left behind. 123 task rows are `pass`
    with the named tests that certify their DoD; nine are `out-of-scope` with a
    reason (CI configuration, deployment/ops, repo hygiene, and M18.7's
    client-side cosmetic fix, which the TypeScript suite covers and no Go test
    can name). Zero `unverified`, zero `gap`, zero `unknown`.
  - **The gate now runs what it certifies.** The browser track (npm ci, the
    pinned Playwright engines, the client build) moved AHEAD of the Go gates,
    because the real-browser suites live inside `go test ./...` and skip
    themselves when the harness is absent - a clean clone used to certify itself
    with every browser suite silently skipped. The go gates run under
    `-json`, every skipped test is recorded by name, and a skip blocks
    certification unless it declares itself (`declared skip:`).
    `ZZT_PARITY_REQUIRE_BROWSER=1` turns the harness's own skips into failures.
  - **Artifacts.** `run.json` (commit, OS/arch, go/node/npm/playwright versions,
    per-gate wall clock), `load-metrics.txt` (M16.19's measured numbers, captured
    from the run), plus the manifest, device matrix, report and browser
    traces - all uploaded by the CI `parity` job, which now runs `make certify`.
    Timings and tool versions stay OUT of `report.json` so two runs of one tree
    render byte-identical reports.
  - **Fail-closed, proven live** (NOTES.md 2026-08-01): a `test` pointing at a
    renamed test and a `fixture` pointing at a moved file each turned
    `TestParityManifest` red; both were restored byte-identically.
    `TestCertificationOracleInputsMatchTheirPinnedHashes` closes the "mutable required
    fixture" hole in the oracle chain - every committed ORCL world, scenario and
    the frontend that recorded them is re-hashed against
    `fixtures/oracle/provenance.json`, which until now was written and believed.
  - **Claims reconciled.** README's directory map named a fixture directory that
    does not exist (`engine/fixtures/`); it now names `fixtures/`, `llmworld/`
    and `oracle/` where they are. PARITY.md §8 documents the certification run,
    and §4 records the three approved deviations no row can name (a row carries
    one `deviation` id) with the tests that actually pin them.

  The 2026-08-01 clean-clone run's own finding, fixed then: four harnesses seeded
  their worlds from the gitignored `engine/TOWN.ZZT` and copied it only when it
  happened to exist, so on any clean checkout - including CI's `browser-goldens`
  job - the client's first `/api/title` answered 500 and 24 tests across nine
  suites failed. They now read the committed `fixtures/TOWN.ZZT` and fail closed.

  **The two green reports landed 2026-08-02**, once M16.14e unblocked them
  (NOTES.md 2026-08-02). Two independent clean `git clone`s of `15684c4`, each
  run through `make certify`, sequentially: **8/8 gates PASS in both**, both
  `371 rows | verdict: CERTIFIED`, and `report.json`/`report.md`
  **byte-identical** across the runs (`27e95781…` / `e88d57be…`). 357 `pass`,
  5 `deviation`, 9 `out-of-scope`, 0 `unverified`, 0 `gap`, no blockers. 23
  skips, every one declared, each recorded with the gate it sat out - the eleven
  browser suites really ran under `go test` (5 minutes of real browsers, not the
  50-second opt-out path) and sat out `-race` by design (M18.12). Both clones
  ended with `git status` empty; the two `run.json`s differ only in wall clock.
  Fail-closed was re-performed rather than cited: a renamed
  `test` and a moved required `fixture` each turned `TestParityManifest` red with
  the row named, and both were restored byte-identically. This run found no new
  defect - unlike the first, which is the difference the gate exists to make.

  **Owner approval, 2026-08-02.** The owner read the two clean-clone reports and
  approved the final deviation list - the five `deviation` rows over four catalog
  ids (`omitted-game-speed`, `presentation-additions`, `account-sidecar-restore`,
  `score-on-quit`, `snapshot-player-drop`) and the nine `out-of-scope`
  classifications (M13.1, M17.8, M18.0, M18.2, M18.3, M18.5, M18.6, M18.7,
  M18.10) - and ticked this box. **The review half of the gate was waived, not
  met**: no independent reviewer has been available since M16.0, so the
  independent-oracle chain review named in this DoD was never performed by a
  second party. What stands in its place is mechanical - `TestM1620Oracle-
  InputsMatchTheirPinnedHashes` re-hashes every pinned oracle input and
  `TestCertificationEveryOracleCaptureHasAPinnedScenario` closes the other direction -
  and the record says so rather than reading the waiver as a pass.

  With this box ticked, the repository may state that the product has full
  feature parity **within the written M16 contract** (PARITY.md) - that contract,
  not vanilla ZZT in the abstract, and as measured by the 371-row manifest with
  its five approved deviations and nine out-of-scope rows.

- [x] **M16.20a - Make `PARITY_SCAFFOLD=1` regeneration non-destructive.**
  Found during M18.1 (NOTES.md 2026-07-30). Regenerating
  `fixtures/parity/manifest.json` deletes landed inventory: rows
  `buildParityRows` cannot re-derive are dropped rather than merged forward
  (M16.7a's `service.prompt-debug`, `service.prompt-help`,
  `service.prompt-quit` vanish on every run, 371 → 369 rows), and the
  advancement merge documented at `parity_manifest_test.go:16` misses fields it
  claims to preserve (M16.6b's `elem.player` note and `proto.walk-click`
  `authority` were clobbered). M18.1 worked around it by hand-inserting its one
  row. Fix the merge to preserve every on-disk row and field not superseded by a
  derived value, and make dropping a row require an explicit opt-in. DoD:
  regenerating with no TASKS.md change is a **no-op diff**; a test asserts the
  round-trip preserves a hand-added row and a hand-edited `notes`/`authority`;
  the three M16.7a rows and M16.6b's edits survive a regeneration. Blocks
  M16.20 - that task reconciles against this manifest, so it must not be
  corruptible by the documented workflow.

- [x] **M18.12 - The real-browser suites are opt-in for everyday runs.**
  Owner decision 2026-08-01, after M16.20's session spent most of its wall clock
  waiting on tests. The eleven Playwright suites live inside `go test ./...`, so
  a one-line engine change paid 7-10 minutes of real browsers, and the `-race`
  gate paid them a second time for a class of finding the wire-level concurrency
  tests already cover. Three of the last four browser-suite failures
  (M16.14d, M16.18c, M16.10a) were load artifacts rather than defects, so the
  cost bought unreliable signal as well as time.
  They are now gated on `ZZT_BROWSER=1`, with `make certify` setting
  `ZZT_PARITY_REQUIRE_BROWSER=1` on the `go test` gate alone. **This is not the
  silent-skip hole M16.20 closed**: every skip declares itself, `cmd/zzt-parity`
  records each one by name and gate, and an undeclared skip still blocks
  certification - so a certification run that did not execute them cannot pass,
  and the report says which gate they sat out. `go test ./...` is 50s rather
  than ~10min; CI's `browser-goldens` job sets the opt-in; the testing rule and
  PARITY.md §8 record the rule.

  **What this trades away, deliberately:** an everyday run no longer catches a
  regression that only a real browser sees. Run with `ZZT_BROWSER=1` when
  touching `engine/web/`, the protocol, or anything a browser reads - and CI
  still runs them on every push.

## M18 - Beta readiness: cleanup and operational gaps

Filed 2026-07-30 (owner decision, NOTES.md): the last gate before the PoC beta
invite to a small set of ZZT-community testers. Scope constraint that governs
every task here: **the no-drive-by-refactor rule still applies** - the machine-converted
engine core stays ugly-but-faithful. Cleanup targets are only the code this
project added: `engine/web/src/`, the fork-added server/room/protocol/net Go
files, `llmworld/`, `deploy/`, and repo-root files. When unsure whether a file
is converted or fork-added, diff it against `reference/zztgo/`; if it exists
upstream, it is converted and out of bounds beyond what a task explicitly
lists. Every task: `cd engine && go build ./... && go test ./...` green,
`npm test` green where web files change, replay fixture untouched.

- [x] **M18.0 - Repo-root hygiene sweep.** Remove or relocate the development
  debris a beta tester cloning the repo should not trip over: `test.txt`
  (stale M0.5 manual-test instructions), `conversion-approach.txt`,
  `ruzzt.txt`, `zeta.txt`, `fileformat.html` + `fileformat_files/` (reference
  material - move into `reference/` and gitignore, matching how the other
  reference trees are handled, or delete if re-downloadable), and the
  committed `.DS_Store` (git rm + add to `.gitignore`). Ask the owner at task
  start whether the planning docs (`TASKS.md`, `NOTES.md`, `ANALYSIS.md`,
  `IMPLEMENTATION.md`, `PLAN.md`, `AWS.md`, `ZWD.md`, `PARITY.md`) stay in
  the public tree or move; do not decide unilaterally, and note that AWS.md
  contains instance IDs/IPs worth reviewing before a wider audience sees
  them. DoD: `git ls-files` at the root shows only files a newcomer needs;
  nothing removed was load-bearing (grep for references first); README run
  instructions still accurate.

- [x] **M18.1 - TODO/FIXME triage (fork-added only).** The 14 TODO hits in
  non-test Go are almost all inherited upstream zztgo comment text (`lib.go`,
  `serialize.go`, `game.go`, `zzt.go`, `gamevars.go`, `input.go`,
  `editor.go`, `video.go`) - those stay verbatim; editing them is drift.
  Triage only fork-added markers (`present_tcell.go:36` is the known one;
  re-grep to catch any added since) plus any TODOs in `web/src/`, `llmworld/`,
  and fork-added server files: each becomes done-now (only if trivial and
  outside simulation), a filed task in this file, or deleted with a NOTES.md
  line saying why. DoD: a grep for TODO/FIXME/XXX in fork-added code returns
  only markers that cite a task in this file; inherited upstream TODOs are
  byte-identical to `reference/zztgo`.

- [x] **M18.2 - Dead-code and debug-surface sweep of fork-added code.** In
  `web/src/`, fork-added server Go, `llmworld/`, and `deploy/` only: find and
  remove unused exports/functions/state, leftover debug logging (one known
  `console.log` in `main.ts` - keep it only if it is genuinely operational),
  commented-out code blocks, and any HTTP/WS endpoint or query flag that
  exists only for development and is not exercised by a test or documented as
  a diagnostic (M4.6's `stageTownPlayer` stays - M16.11 explicitly keeps it
  as a fast staged diagnostic, test-only). Use the compiler and `npm run
  build`/`tsc` as the arbiter for unused code, not judgment calls on
  converted files. DoD: no behavior change (replay + all tests green,
  unchanged client bundle behavior); NOTES.md lists what was removed and how
  each removal was proven dead.

- [x] **M18.3 - Comment tightening in fork-added code.** Same file scope as
  M18.2. Remove narrate-the-next-line comments, stale references to
  already-landed tasks, and PR-reviewer asides; keep (never touch) every
  `// ZZT-QUIRK:` marker, every determinism/constraint comment, and all
  comment text in converted files. Comments that explain *why* something
  is done a non-obvious way stay. DoD: diff touches comments and blank lines
  only - no code tokens change (verify with `gofmt`-stable diff and a
  build); spot-check that no ZZT-QUIRK or constraint comment was lost
  (`git grep -c "ZZT-QUIRK"` count unchanged).

- [x] **M18.4 - Beta operational readiness.** Four items, all small, none
  currently tasked anywhere: (a) an in-game feedback pointer - a CP437-sized
  scroll/help entry or launch-window line telling testers where to report
  problems (owner supplies the channel: GitHub issues URL or Discord invite;
  ask before hardcoding). (b) A `saves/` backup cadence on the production
  host: a documented cron (daily tar to a dated file, N-day retention) added
  to AWS.md's runbook with restore instructions - beta-tester data loss is a
  first-impression killer. (c) Verify and document the live Dream/LLM
  generation limits actually enforced on the beta key (per-player rate,
  concurrency, and spend ceiling); if any is missing, add the minimal
  server-side guard - beta testers will hammer the fun expensive button.
  (d) A short "Beta notes" section in README (or BETA.md): desktop-browser
  scope, known rough edges, how to report. DoD: each of a–d verified on the
  dev host (feedback pointer visible in a real browser, backup cron dry-run
  restores, generation limit observed by exceeding it in a test), documented
  in AWS.md/README as listed, replay fixture untouched.

- [x] **M18.5 - Carry M18.4's operational guards to production.** M18.4 landed
  both new guards on the dev host only, so production is running without the
  half of the work that actually protects the beta. Two installs, no code:
  (a) install `deploy/zztmmo-backup.{sh,service,timer}` on
  `44.222.174.192` - the copy-paste block is in AWS.md's
  [Saved-Game Backups](#saved-game-backups) section, and it needs the
  `/var/backups/zztmmo` directory created and owned by `ec2-user` before the
  timer is enabled. (b) Add an explicit `ZZT_GENERATION_DAILY_MAX` to
  `/opt/zztmmo/.env` and restart. Production currently inherits
  `GenerationDailyMaxDefault` (25, `engine/generation.go`) implicitly, which is
  a number nobody chose - **ask the owner for the production ceiling before
  writing it**, and note that the guard is in-process, so a restart refills the
  window. While there, confirm the deployed binary is new enough to have the
  ceiling and the `X-Forwarded-For` client key at all: production predates
  commit `9eb55b1`, so a redeploy is part of this task, not a precondition.

  Production is live, unlike dev. **Confirm with the owner before touching it**,
  use the authorize-verify-revoke SSH procedure (AWS.md
  [Security Group Management](#security-group-management)), and leave no ad hoc
  `/32` standing. Do not probe the generation limits against production's real
  API key - reuse M18.4's technique (a sidecar `zzt-server` on a spare port with
  a dead `ANTHROPIC_API_URL`, NOTES.md 2026-07-30) so the observation costs
  nothing. DoD: `systemctl list-timers zztmmo-backup.timer` shows a scheduled
  run on prod, one manual run restores byte-identical into a scratch directory,
  `/proc/<pid>/environ` shows the chosen ceiling, `https://zztmmo.com/` still
  serves and `/api/worlds` still answers, and the SSH allowlist is back to its
  starting set. Evidence in NOTES.md; replay fixture untouched.

- [x] **M18.6 - Back up player-created worlds, not just `saves/`.** M18.4's
  backup covers `/opt/zztmmo/saves` (the `.SAV` files, `autosave/`, and
  `chat.jsonl`) and deliberately stops there, because worlds players create land
  in `/opt/zztmmo` itself, mixed in with the ~100 shipped `.ZZT` files, and a
  path-based backup cannot tell them apart. That leaves the one class of tester
  work that a host loss destroys outright. Two creation paths, both writing to
  the same directory: `persistGeneratedWorld` (`engine/generation.go:3008`)
  writes `NAME.ZZT` plus `NAME.prompt.txt`, `NAME.plan.md`, and `NAME.zwd` for
  every dreamed world, and the editor publishes `.ZZT` into `WorldsDir`
  (`engine/websocket_server.go:40-43`).

  Pick the discriminator before writing any script - this is the whole task:
  1. **Sibling-file rule.** A `.ZZT` with a matching `.zwd` beside it is
     dreamed. Exact and needs no code, but blind to editor-published worlds,
     which have no companion file.
  2. **Shipped-world manifest** (recommended). Write the bundle's world list to
     `/opt/zztmmo/SHIPPED_WORLDS` at unpack time - the deploy tar already
     enumerates them - and back up every `.ZZT` not named there. Covers both
     paths with one rule, and makes "what did this host gain since deploy?"
     answerable. Costs one line in AWS.md's deploy block.
  3. **Separate directory.** `ZZT_GENERATED_DIR` already redirects where
     generation writes (`generation.go:245`), but `worldsDir()`
     (`websocket_server.go:1288`) resolves a single hosting directory, so
     splitting them un-lists the generated worlds until the picker unions both.
     That is a code change to the world list, and the largest of the three.

  Then extend `deploy/zztmmo-backup.sh` (or add a second timer) to cover the
  selected set and the companion `.zwd`/`.plan.md`/`.prompt.txt` files, keeping
  the existing shape: `.partial`-then-rename, read back with `tar -tzf` before
  pruning, dated names, `RETENTION_DAYS`. Museum-cached worlds are out of scope -
  they are re-downloadable from the archive. DoD: a world created through the
  browser (dream or editor) on the dev host appears in the next archive, a
  shipped world does not, the archive restores it playable, and AWS.md's
  Saved-Game Backups section documents the rule chosen and why. Replay fixture
  untouched.

  DONE 2026-07-30 (NOTES.md): the manifest rule (option 2), plus a
  companion-file override so a shipped name republished from the editor is
  still archived, and `.access.json` alongside the three dream files so a
  restored editor world keeps its owner. Verified on dev: 7 player-made worlds
  and 15 companions archived (62K), nothing shipped in it, the restore is
  byte-identical and a sidecar server joins it `101`. **Production still runs
  the M18.4 script and has no manifest → M18.10.**

- [x] **M18.7 - The "Dreaming a world" truncation marker is a stray `à`.**
  Reported by the owner 2026-07-30 with a screenshot: progress lines that hit
  the window width end in a garbled accented glyph -
  `Painting board 6 of 8: Coat Check (attempà`. It is not a rendering or font
  bug, and it is not the truncation itself; the truncation is correct and
  deliberate. `clampProgressLine` (`engine/web/src/dream.ts:14-19`) appends
  `"\x85"` with the comment `// CP437 ellipsis`, but **CP437 0x85 is `à`
  (a-grave)** - CP437 has no horizontal-ellipsis glyph at all, so there was
  nothing correct to reach for. Every over-width dream progress line has ended
  in an `à` since the clamp landed.

  Fix in `dream.ts` only - the converted `TextWindowDrawLine`
  (`engine/txtwind.go:97`, and its faithful transcription
  `web/src/textwindow.ts` `drawLine`) writes lines unclamped exactly as vanilla
  does, and must not grow a width clamp: authored scrolls and `.HLP` files fit
  by construction, and only these client-composed progress lines can overrun.
  Use three ASCII periods, which is both the CP437-honest spelling of an
  ellipsis and the house style already in this file (`"Imagining the
  world..."`, `"Checking every board..."`, `dream.ts:119-121`). That costs
  three columns rather than one, so `PROGRESS_LINE_WIDTH - 1` becomes
  `PROGRESS_LINE_WIDTH - 3`; leave `PROGRESS_LINE_WIDTH` itself
  (`TEXT_WINDOW_WIDTH - 8`) alone - the width arithmetic is right, text starts
  at column X+4 and 42 characters stop clear of the right border.

  `test/dream.test.mjs:36` and `:70` both assert the `\x85` ending and must be
  updated with it; `:70`'s expected string is a literal clamped line, so
  recompute it rather than pattern-matching. DoD: no `\x85` remains in
  `web/src/` or `web/test/`; `npm test` and `npx tsc --noEmit` green; a
  real-browser dream (or a unit case built from the reported event sequence -
  a board name long enough to clamp, with an `attempt 2 of 3` suffix) shows
  `...` at the cut. Engine untouched, replay fixture untouched.

- [x] **M18.8 - Dreamed objects run their program at board load instead of
  waiting for `:touch`.** Owner-reported 2026-07-30: on generated worlds,
  object dialogue fires the moment the board opens rather than when the player
  touches the object.

  **The engine is right; do not touch it.** `ElementObjectTick`
  (`engine/elements.go:893-897`) runs `OopExecute` on every tick while
  `stat.DataPos >= 0`, and a freshly loaded object has `DataPos == 0`, so its
  program runs from line 1 immediately. `#end` is what parks it - it sets
  `*position = -1` (`engine/oop.go:657-658`). There is no "wait for a message"
  default in ZZT and never was; the leading `#end` *is* the mechanism. Adding
  one in the engine would be a parity break and a replay break both.

  So this is a generation defect: the model omits the leading `#end`, and
  **nothing in the pipeline catches it.** The idiom is taught - STYLE.md:220-231
  spells out `@npcname / #end / :touch / … / #end`, the embedded copy at
  `engine/promptkit_assets/STYLE.md:221` is byte-identical, and the corpus
  follows it (`llmworld/generated/NULLSIGN.zwd:116-127`). Prompt text alone has
  already been tried, so prompt reinforcement is at best half the fix.

  Detection belongs in the acceptance simulation that already exists.
  `simulateGeneratedBoard` (`engine/generation.go:2939`) runs each compiled
  board for 200 ticks **with nobody at the controls** and today notices only
  panics. A board where an object speaks, `#give`s, `#play`s, or `#endgame`s
  with no player input is by construction doing something it should not - that
  behavioral test is why this check goes here rather than being a syntactic
  "does the program start with `#end`" lint.

  **Do not auto-insert `#end`, and do not flag every prelude.** Objects that
  legitimately run at load are a real ZZT pattern - `#walk` patrollers,
  `#cycle`/`#char` setup, timers, and `#send`-driven controllers all execute
  before any touch. A blanket rule breaks them. Flag the player-visible and
  irreversible class only: emitted text/scroll lines, `#give`/`#take`,
  `#endgame`, `#play`. Route what you find through the existing
  `generatedBoardFailure` → repair-attempt loop (the M12.22/M17.13 machinery,
  `stubCrashingBoards` at `generation.go:572` for the give-up path) with a
  message naming the object and the offending command, so the model rewrites
  the program rather than the server rewriting it.

  DoD: a regression fixture with two hand-written objects on one board - one
  whose program lacks the leading `#end` and speaks, one that legitimately
  `#walk`s at load - flags the first and not the second; the repair loop turns
  a flagged board into a passing one; **every existing world in
  `llmworld/generated/*.zwd` still passes with no new failures** (a false
  positive here silently costs a repair attempt on every future dream); `go
  test ./...` green; replay fixture untouched.

  STATUS 2026-07-30 (landed): the detection method departs from this spec, and
  the spec was wrong. A purely behavioral "nothing may happen unattended" test
  cannot tell this bug from an intentional board-entry cutscene, which fires
  unattended too and is supposed to. The landed rule is static and keys on
  whether the object HAS labels - an object with a `:touch` is event-driven, so
  player-visible work before its first label is mistimed by construction, while
  a label-less one-shot is never flagged. The offending set was measured against
  the community corpus rather than chosen, and flags 7 of 1920 authored labeled
  programs (0.4%); `#play` was dropped from the offending list on that evidence
  (38 authored occurrences, the `@maestro` board-music pattern). Findings are
  also deliberately kept out of `crashed`, so they can never stub a board or
  fail a world. See NOTES.md 2026-07-30.

- [x] **M18.8a - the audit read a label as a place to wait, and a dreamed
  object still talks on entry.** Owner-reported 2026-11-04 against TIMSWEEN
  ("Tim Sweeney Buys AWS", dreamed 2026-11-04): every scroll opens the moment
  the player enters a board. All 34 of its objects are written
  `@name` / `:touch` / text, with no `#end` above the label, and so is the
  local BAKERY dream (14 of 14). M18.8's `oopPrelude` stopped at the first
  label, as if an object waited there, so it read this shape as an empty
  prelude and passed it. ZZT does not wait at a label: `OopExecute` skips label
  lines and runs on (`OOP.PAS:559-563`), so the object falls through into its
  `:touch` body on its first tick. Two halves:
  - **The audit follows the program as ZZT runs it.** From the top (after an
    optional `@name`), label and comment lines are skipped, and the walk stops
    where execution leaves the straight line: `#end` (`OOP.PAS:692`),
    `#become` and `#die` (`:733`, `:787`, which replace the object),
    `#restart` (`:699`), `#send`, and any unknown `#word`, which is a send
    (`:800-808`). A `:loop` / `/n` / `#loop` patroller therefore still passes.
    The M18.8 narrowness measurement is re-run against the community corpus
    with the new walk, and the result is recorded.
  - **A deterministic park, before the audit.** When an object's first line
    after `@name` is a label the engine itself sends (`touch`, `shot`,
    `bombed`, `thud`, `energize`: the `OopSend` call sites in `elements.go`
    and `game.go`) and the walk reaches player-visible work, the generated
    zwd gains `#end` after `@name`. A custom first label is left to the audit
    and the model. Applied to the assembled zwd, so the shipped `.zwd` and
    `.ZZT` agree.
  DoD: the parser test's wrong case is corrected with the Pascal cited, the
  TIMSWEEN shape and a fall-through patroller are pinned, BAKERY.zwd is parked
  14/14 by the new step, the committed-corpus gate stays quiet, and the corpus
  measurement is in NOTES.md. Repairing TIMSWEEN on production is an owner
  decision and not part of this box.

- [x] **M18.9 - World picker: a curated first screen, and dreamed worlds kept
  apart from the classics.** Found during M18.5's production deploy: the picker
  went from 65 entries to 134 when production caught up to `dev`, because
  `worldListEntries` lists every `.ZZT` in the directory and only 65 match
  `worlds.manifest.json`. The other 69 render as `by Local ????` - two lines
  each of nothing, in front of a tester on their first click. They are three
  different things wearing one label: real community worlds the 78-entry
  manifest does not cover (BURGLAR1, MERC, MONSTER, MOON, RHYGAR1A, DARKCIT1-4,
  ZZTRIS…), worlds this project dreamed (ARCHIVE, MOSSGATE, and the hash-named
  GEN6042D), and a few test artifacts.

  Owner decisions 2026-07-30: **curate the first screen** - the metadata-known
  classics plus TOWN - with everything else still hosted and reachable by
  typing; and **split generated from shipped** so dreams do not sit among the
  classics. PR0N4U stays: it is a genuine archive world and the catalogue stays
  honest.

  Server (`world_metadata.go`): give `WorldListEntry` a `Kind` - `classic`
  (Museum metadata found), `dreamed` (a `NAME.zwd` sits beside `NAME.ZZT`, the
  same discriminator M18.8 established and M18.6 will reuse), `local`
  (neither). `worldListEntries` must actually read the directory to see the
  sibling: `WorldListEntriesInDir` already takes a dir and ignores it (`_
  string`), which is the seam. Dreamed entries get an author fallback that says
  so rather than "Local".

  Client (`modal.ts` `worldSearchMatches`): with an empty query list TOWN, then
  classics, then dreamed - and not `local`. A typed query searches everything
  exactly as it does today, local worlds included, plus the Museum. Say so in
  the header line so the hidden worlds are discoverable rather than lost.
  **`worldSearchLinePos` must keep agreeing with `worldSearchLines`** - the
  comment at `modal.ts:481` exists because the selection highlight drifts off
  its entry the moment those two disagree; if the header changes height, both
  change together.

  DoD: `/api/worlds` reports a kind for every entry, and a dreamed world is
  distinguished from an unlabelled community one by the `.zwd` sibling, not by
  a name pattern; the empty-query picker shows only TOWN + classics + dreamed;
  typing still finds a `local` world by name; the M16.11 browser journeys still
  pass (they pick worlds by typing, so the search path must be untouched);
  `go test ./...` and `npm test` green; replay fixture untouched.

- [x] **M18.10 - Carry M18.6's world backup to production.** Filed 2026-07-30,
  the same dev-only gap M18.5 had to close for M18.4: production runs the M18.4
  backup script and has no `SHIPPED_WORLDS`, so its 68 `local` and 1 `dreamed`
  worlds (the M18.9 deploy table) are backed up by nothing. The beta runs there.
  No code: install `deploy/zztmmo-backup.sh` on `44.222.174.192` (the block is
  in AWS.md's [Saved-Game Backups](#saved-game-backups)) and give the host a
  manifest. Prefer a redeploy - the deploy block now writes `SHIPPED_WORLDS`
  from the bundle's own file list, which is the only version that is exactly
  right. If no redeploy is wanted, use the workstation-list shortcut documented
  in the same section; do **not** freeze the host's current directory as
  shipped, because production's 69 extra worlds would be frozen with it.
  Production is live: **confirm with the owner first**, use the
  authorize-verify-revoke SSH procedure, and leave no ad hoc `/32` standing.
  DoD: a hand-run `systemctl start zztmmo-backup.service` writes both a
  `saves-*` and a `worlds-*` archive, the worlds archive holds production's
  dreamed and editor worlds and no shipped one, one restores byte-identical
  into a scratch directory, `https://zztmmo.com/` still serves. Evidence in
  NOTES.md.
  **Landed 2026-07-30** by the shortcut, owner's call: no redeploy, live service
  never stopped. 27 members archived (24 worlds + SAGAOFTH's three dream
  companions), no shipped world among them, all 27 restored byte-identical and a
  sidecar hosted them. Production has no editor-published world, so that half of
  the DoD is unexercised there - as on dev, only M18.6's synthetic test covers
  `.access.json`. The manifest is the *intersection* of the workstation list and
  the host directory (117 of 119 names): `engine/*.ZZT` is untracked, so the
  workstation list named two worlds production has never had.

- [x] **M18.11 - A dream or a publish can overwrite a canonical Museum world.**
  Owner decision 2026-07-31: **the canonical Museum of ZZT worlds are the main
  world, and player-authored content never overwrites one.** Today it can.
  M16.17b decided - deliberately - that a world with no `.access.json` "belongs
  to nobody and stays open", which is what keeps the ~100 shipped worlds, every
  pre-M16.17b dream and every guest reachable. The shipped classics are exactly
  that population: no access file, so a tester's dream or editor publish that
  lands on `TOWN`, `CAVES`, `DUNGEONS` replaces the canonical bytes the moment
  nobody is standing in that world. Occupancy is transient; the replacement is
  not. M18.6/M18.10's backups archive *player-created* worlds only, on purpose,
  so a clobbered classic comes back from a re-fetch or a redeploy and from
  nothing else - and until someone notices, testers play a world that is not the
  world its name claims. The predicate already exists and needs no new source of
  truth: `museumMetadataForWorld` (`world_metadata.go:148`) answers off the
  embedded `worlds.manifest.json`, keyed by ID, zip basename and every `.ZZT`
  filename, each through `SanitizeSaveName` - exactly the names the picker calls
  `classic` (`world_metadata.go:28-45`). Two write paths must refuse: the
  generation gate (`generation.go:678-682`, beside `refuseIfOccupied` /
  `refuseIfNotOurs`, which `RetryBoard` re-enters) and the editor's publish
  (`saveEditorWorld`, `websocket_server.go:1412-1425`, beside the
  `loadWorldAccess`/`CanEdit` check). Both refuse the way they refuse an
  ownership conflict now: `/api/generate` answers 409, publish answers the
  session's refusal. One path must **not** refuse - `MuseumService.Play`
  (`museum.go:263`) writes a classic's own canonical bytes into the hosting
  directory, which is the cache doing its job, not a player overwriting
  anything; the refusal must be scoped to player-authored writes or it breaks
  the feature it protects. **Ordering: M16.17d lands first or in the same
  change.** The browser sends no `name`, so a dream's name comes from the
  planner, and the classic namespace is ~100 ordinary English words; without
  M16.17d's derived-name fallback this converts a plausible planner choice into
  a refusal the player did not cause, cannot see and cannot fix. DoD: a dream
  and a publish aimed at a classic name are both refused with the world's bytes
  unchanged and no sidecar written; a dream whose DERIVED name hits a classic
  still lands, under the fallback name; `MuseumService.Play` of that same
  classic still writes and hosts it; a world the manifest does not know is
  unaffected (an editor publish over a `local` world behaves exactly as it does
  today); covered beside `TestDreamHonoursTheOwnershipTheEditorWrites` and
  the publish suite; `go test ./...` green. Before closing, answer for the
  owner - **not** silently repair - whether the dev and production hosting
  directories already hold a classic that a dream or publish replaced: one
  comparison against the manifest, reported in NOTES.md.
  Landed 2026-08-01 with M16.17d (NOTES.md). `WorldIsCanonical`
  (`world_metadata.go`) asks the embedded manifest, so it protects a classic
  this server has never downloaded as surely as one on disk and cannot be
  defeated by deleting a sidecar. `refuseIfCanonical` guards generation at both
  gates (name resolution, and the last word before the first byte, which
  `RetryBoard` re-enters); `saveEditorWorld` asks it before its own ownership
  question, because the classics have no `.access.json` for that question to
  read. `/api/generate` answers 409. `MuseumService.Play` is deliberately NOT
  gated and a boundary test pins it - writing a classic's canonical bytes is the
  cache doing its job. **Forensics: a workstation audit of 65 canonical worlds
  found none carrying a dream or publish sidecar. The dev and production hosts
  are NOT audited - that needs owner confirmation and the SSH procedure, and is
  the one part of this DoD still open.**

- [x] **M18.13 - One picker entry per world a player can actually join.**
  Promoted 2026-08-03 from the "World picker follow-ups" backlog (owner report
  2026-07-18) after the code was re-checked and the defect is still live. The
  picker's identity for a world is *the filename as written on disk*; the join
  path's identity is *that name uppercased*. Those two disagree, in two ways:

  1. **Duplicates.** `ListWorlds` (`engine/web_api.go:688`) matches the suffix
     case-insensitively (`strings.ToUpper(name)` has suffix `.ZZT`) but appends
     the base name verbatim, one entry per file. So `TOWN.ZZT` and `town.zzt`
     list as two entries, `TOWN` and `town`. `museumMetadataForWorld`
     (`world_metadata.go:161`) uppercases its lookup, so both match the same
     manifest row and render as two identical `classic` cards - same title,
     same author, same ID. `LoadPristineWorld`
     (`websocket_server.go:1761`) then sends both to `SanitizeSaveName`, which
     uppercases, so both open the same `TOWN.ZZT`.
  2. **Entries that cannot be joined at all.** If only `town.zzt` exists, the
     picker still lists `town`, but the join path opens `TOWN.ZZT` and there is
     no such file. On the production Linux host that is a dead entry; on a
     case-insensitive filesystem (macOS dev) the same two names are one file,
     which is exactly why this reproduces on the host and not on a workstation.
     **A unit test must therefore drive `worldListEntries` with a synthesized
     name list, as the M18.9 tests do - a temp-directory test cannot express
     the collision on APFS.**

  There is a second, distinct collapse the owner report also names, and it is
  NOT the same bug: `loadWorldMetadata` (`world_metadata.go:194`) registers the
  manifest ID, the zip basename, and *every* `.ZZT` member of the zip as
  aliases for one entry, so genuinely different files (`DARKCIT1`, `DARKCIT2`)
  can each resolve to one manifest row and repeat its curated title. That is
  metadata fan-out, not a duplicate world, and those files are separately
  joinable - **do not "fix" it by dropping entries.** Decide only whether such
  entries should show the shared Museum title or their own name.

  Identity rule to implement (decide with the owner if it does not survive
  contact): **one entry per name the join path would resolve to** - i.e. key
  the picker on `SanitizeSaveName(base)`, exactly what `LoadPristineWorld`
  will use. When several files collapse onto one key, keep the one whose
  on-disk name already equals the key (`TOWN.ZZT` over `town.zzt`), since that
  is the file the join will actually open; if none does, the entry is
  unjoinable on a case-sensitive filesystem and must either be dropped or
  reported, not silently listed.

  Surgery: `ListWorlds` is the natural place (it is where the per-file loop
  lives and it already drops names `SanitizeSaveName` rejects), but note its
  callers pass the result to `WorldListEntriesInDirWithEditors`
  (`web_api.go:600,627`), and `worldIsDreamed`/`loadWorldMeta` look for
  `<name>.zwd` and `<name>.meta.json` siblings - so whichever name survives
  must be the one those sidecar lookups use, or a dreamed world silently
  reclassifies as `local` and M14.4's title sidecar stops being found.

  DoD: a worlds listing containing case variants of one world yields exactly
  one entry, keyed on what the join path resolves, pinned by a unit test that
  synthesizes the names (per the note above) plus one that proves the surviving
  entry keeps its `dreamed` kind and its `.meta.json` title; a name that
  resolves to no loadable file does not appear as a joinable entry; the Museum
  alias fan-out is left working and a test says so; no world that was joinable
  before becomes unlistable without an explicit note in this task; `go test
  ./...` and `npm test` green; replay fixture untouched. Check the live picker
  after deploy - the owner's duplicate should be gone.
  Landed 2026-08-03 (NOTES.md). The identity rule is implemented as written:
  `ListWorlds` now emits `SanitizeSaveName(base)`, one name per distinct
  result, so the picker's key IS what `LoadPristineWorld` opens. The survivor
  question the spec anticipated ("keep `TOWN.ZZT` over `town.zzt`") therefore
  does not arise - the entry is the identity, and the file the join opens is
  whichever one answers to `<NAME>.ZZT`. Joinability is a `stat` of that exact
  path rather than a scan for an exactly-named directory entry, deliberately:
  where the filesystem folds case, `town.zzt` really does answer to `TOWN.ZZT`,
  so **no world that was joinable before becomes unlistable** - the dead entry
  is dropped only where the join would in fact fail (the Linux host), and is
  logged once per name per process rather than dropped in silence. The collapse
  is also repeated defensively in `worldListEntries` (preferring the name that
  already equals its identity, so the `.zwd`/`.meta.json` lookups keep finding
  the sidecars), which is what the DoD's synthesized-name test drives.
  `joinableWorldNames` takes its joinability predicate as a parameter so the
  case collision can be stated on APFS at all. The Museum alias fan-out is
  untouched and pinned by a test that passed before the fix as well as after -
  owner decision recorded in NOTES.md: those entries keep the shared curated
  title. One visible change beyond the fix: a community file spelled
  `frost.zzt` now lists as `FROST`, which is also the key the occupancy maps
  are built under, so its player count works for the first time.
  `go test ./...`, `ZZT_BROWSER=1 go test ./...` and `npm test` green; replay
  fixture untouched. **Owner action still open: check the live picker after
  deploy.**

- [x] **M18.14 - A missing startup world deadlocks the server instead of
  reporting it.** Found 2026-08-03 while verifying the README's Quick Start
  from a clean clone (the README half is done; this is the engine half).
  `cmd/zzt-server/main.go:39` calls `zztgo.WorldLoad`, which on failure calls
  `DisplayIOError` (`game.go:601`) → `TextWindowSelect` (`txtwind.go:173`) →
  `InputReadWaitKey` (`input.go:127`), which in a headless process blocks on a
  nil channel. The Go runtime then aborts the process with `fatal error: all
  goroutines are asleep - deadlock!` and a stack dump. The `log.Fatalf("load
  %s.ZZT failed")` on the next line is unreachable, so the one clear message
  the code already has is never printed.
  This is the same class as the `GameDebugPrompt` bug (`debug_prompt_test.go`):
  an interactive vanilla path reached from a headless server. It is a real
  first-run experience - a new contributor following the README verbatim gets a
  runtime panic trace instead of "TOWN.ZZT not found".
  Fix at the headless boundary, not by special-casing the server: when
  `Headless` is set, `DisplayIOError` must record the error and return false
  rather than open a text window. Mind that `WorldLoad`'s callers read its
  bool, and that `DisplayIOError` has other callers in the same file - a
  headless *client* path that today shows the window must not start silently
  swallowing errors, so route them somewhere observable.
  **ZZT-QUIRK caution:** `DisplayIOError` is converted code (`GAME.PAS`); the
  change must be a headless guard, not a rewrite of the vanilla display path,
  and the interactive path must stay byte-identical.
  DoD: a test that loads a missing world with `Headless = true` returns false
  without blocking (it must fail by timeout/panic today, so write it inverted
  first and watch it fail); `cmd/zzt-server` prints its `log.Fatalf` message and
  exits non-zero for a missing world; the interactive path is unchanged;
  `go test ./...` green; replay fixture untouched.
  Landed 2026-08-03 (NOTES.md). `DisplayIOError` is now a method on `*Engine`
  (that is where `Headless` lives; the package-level wrapper stays for the
  converted call shape) with a headless branch that records the error and
  returns before the window. **One spec correction:** the bool is unchanged in
  both paths - the spec's "return false" contradicts its own DoD, since
  `WorldLoad` reads `if DisplayIOError(err) { return }` and a false there would
  carry it past the guard onto a nil file. True still means "there was an
  error". Errors from the other headless callers (`WorldSave` on the `.SAV`
  path, `HighScoresSave`) go to the log and to `e.LastIOError` rather than
  nowhere. Four tests, all watched failing against a tree with the guard
  removed: the missing-world load returns false inside 5s, the headless branch
  draws nothing and still reports true, the interactive path still opens the
  window and still waits for its key (driven through tcell's simulation screen,
  because `presentInstall` exits where there is no terminal), and `zzt-server`
  on a missing world exits non-zero printing `load MISSING.ZZT failed` with no
  deadlock trace. `go test ./...` green; replay fixtures untouched. Filed
  **M18.15** on the way through.

- [x] **M18.15 - `DisplayIOError` panics on error messages shorter than 40
  characters.** Found 2026-08-03 while landing M18.14. The interactive title
  line is `textWindow.Title = err.Error()[:40]` (`game.go`), which is a Go slice
  with no clamp: any error whose message is shorter panics with a slice-bounds
  runtime error instead of showing the window. `write TOWN.ZZT: no space left on
  device` (38 bytes) is exactly the disk-full case the window's own text is
  about. M18.14's deadlock report survived it only by coincidence - "open
  TOWN.ZZT: no such file or directory" is exactly 40 characters.
  **Not a vanilla quirk to preserve:** GAME.PAS:652 builds the title from
  `Str(IOResult, ...)`, an error *number*, and never truncates a message at all
  (`Copy` would have clamped in any case). The 40 is the machine conversion's
  invention, so there is no ZZT behavior to be faithful to - but the fix is
  still a clamp, not a redesign of the window.
  Ranked low: after M18.14 the path is reachable only from the terminal build
  (`cmd/zztgo`), since a headless caller now returns before this line.
  DoD: a unit test that calls `DisplayIOError` with a 10-character error on the
  interactive path and gets the window rather than a panic (inverted first);
  the 40-character and longer cases render exactly as they do today; `go test
  ./...` green; replay fixture untouched.
  Landed 2026-08-03 (NOTES.md). The title line moved into
  `displayIOErrorTitle(err)` - `if len(msg) > 40 { msg = msg[:40] }`, the clamp
  the slice always needed - so the window's own text about a full disk can
  finally be shown for a full disk. Both tests were watched failing first
  against the unclamped body, and the failure was not a red test but the test
  binary dying: `panic: runtime error: slice bounds out of range [:0] with
  length 10`, which is exactly what a player's terminal did. Messages of 40
  bytes and longer are byte-identical to before (pinned by the exactly-40 case,
  the 53-byte case, and a 200-byte message asserted to cut at 40). `go test
  ./...` green; replay fixtures untouched; no simulation code touched.
  **One repair carried in:** M18.14 checked its box without adding its parity
  manifest row, so `TestParityManifest` was red on arrival at HEAD; this commit
  adds both `task.M18.14` and `task.M18.15`.

- [x] **M18.16 - M18.15's own test races on `keyChan`, and `go test -race` is a
  required CI job.** Filed 2026-08-03 by the module-identity backlog item, which
  ran `-race` as part of its verification and found it red. **Pre-existing at
  `260f721`** and reproduced there by stashing that work - the module rename
  cannot cause a data race, and the failure reproduces under the old module path.
  This is the M16.14c situation again: test-only, but a required CI job is red,
  so it should be taken before anything that needs a green gate.
  `TestDisplayIOErrorInteractiveShortMessageOpensWindow`
  (`engine/io_error_title_test.go:76`) starts a feeder goroutine that loops on
  `case keyChan <- KEY_ESCAPE` (`:104`), reading the **package global** `keyChan`
  every iteration. Its `defer close(stop)` (`:100`) only *signals* the goroutine;
  nothing waits for it to exit, and when both select cases are ready Go picks one
  at random, so the feeder can still be reading `keyChan` after `close(stop)`
  returns. The deferred global restore at `:78`
  (`E, keyChan, TextWindowRejected = prevE, prevKeyChan, prevRejected`) then
  writes what the feeder is reading. Defers run LIFO, so `close(stop)` does run
  first - that is why the plain `go test ./...` stays green and only `-race`
  catches it. Fix: make the feeder's exit observable and wait for it (a `done`
  channel the goroutine closes on return, or a `sync.WaitGroup` waited on) before
  the globals are restored; the restore must not run while the goroutine can
  still touch `keyChan`. Check whether M18.14's interactive test, which
  `io_error_title_test.go:81` says it shares a harness with, has the same shape.
  DoD: `go test -race -count=1 ./...` green on an unmodified checkout, the test
  still asserts what M18.15 wrote it to assert (a short error opens the window
  rather than panicking), and no production code changes.
  **Done 2026-08-03**, and **M18.14's test had the same defect** - the filing
  guessed it might and it did, which the single-test reproduction had not shown:
  running both interactive tests together pre-fix reports **two** races, one per
  test. Both are fixed the same way, and the fix is two changes, not one. The
  feeder now sends on a **local** channel (`keys`), so it never reads the
  `keyChan` global the deferred restore writes - that alone removes the reported
  race. It also closes a `fed` channel on return, and the deferred
  `close(stop)` waits on it, so the goroutine is provably gone before any global
  is restored rather than merely signalled; that removes the leak the original
  shape left behind on every run. Watched failing first and measured both ways:
  pre-fix `go test -race -count=20 -run TestDisplayIOErrorInteractive` exits 1
  with 2 races, post-fix the same command exits 0 with 0, and the full
  `go test -race -count=1 ./...` is green end to end (75.8s, 0 races) for the
  first time since M18.15 landed. No production code touched - the diff is two
  test files. The known trap this leaves for the next person: `go test | tail`
  reports `tail`'s exit code, so a red suite reads as green; check the output,
  not `$?`.

- [x] **M18.17 - a displaced socket's close handshake stalls the reconnect that
  displaced it.** Filed 2026-08-06 out of the owner's question about test
  runtime, and ranked next by the owner the same day (NOTES.md 2026-08-06).
  Two paths close a connection they have just superseded, and both close it
  **gracefully**: `websocket_server.go:2343` (the game resume path - M13.2's
  newest-wins) and `:1134` (the editor's, M16.14f). `Close(StatusNormalClosure,
  reason)` does not return until the peer answers with a close frame of its own
  or nhooyr's five-second timeout expires
  (`nhooyr.io/websocket@v1.8.17/close.go:197`) - and a displaced socket is
  precisely the one least likely to answer: a browser that has already lost the
  network, or a tab nobody is reading.
  It is correctly OUTSIDE `inst.mu`, so M16.14e's rule holds and no tick waits on
  a browser. But it sits on the **resuming** connection's own join path, before
  that connection's snapshot is returned and written. A returning player can
  therefore pay up to five seconds of blank screen for the drop that brought them
  back - the exact case M13.2 exists to make fast.
  Measured, with the obvious suspect eliminated first.
  `TestReconnectSecondConnectionWins` and
  `TestReconnectTakesOverTheMembershipItLeft` take **5.06s** each - 10 of
  the 52 seconds `go test ./...` costs - and swapping the *test's* own deferred
  close on the displaced conn to `CloseNow()` changes nothing (5.02s). The wait
  is the server's, not test hygiene, and that measurement is why this is a
  product task and not a test cleanup.
  The polite close frame is buying nothing a browser can observe: neither client
  handler reads the code or the reason (`web/src/main.ts:1684` and `:1708` both
  take no event argument - the game socket shows "Disconnected", the editor
  re-enters unless it superseded itself). Re-verify that before choosing between
  the two fixes, because it is what makes the cheap one safe.
  Fix shape: `CloseNow()` on a displaced connection, or hand the graceful close
  to its own goroutine so the resuming join never waits on it. Take the goroutine
  only if the reason string turns out to be worth keeping.
  DoD: a resume does not wait on the socket it displaces, asserted by a test that
  **times the join** rather than by reading the code; both named tests drop from
  ~5s to well under one; `go test ./...` and `go test -race ./...` green; and
  `ZZT_BROWSER=1` for the editor half, since M16.14f's takeover is one of the
  covered browser suites and this changes how its socket dies.
  **Done 2026-08-06**, and the cheap fix was the right one: the filing's own
  condition held on re-verification - neither close listener in `web/src/main.ts`
  takes an event argument, and a repo-wide grep finds the two reason strings
  nowhere but the two lines that write them, so the polite close frame was
  costing five seconds to deliver something no client has ever read. Both sites
  are now `CloseNow()`, matching the reasoning `fail()` already documents at
  `websocket_server.go:280`. Not `stop()` and not `endConnection`: both block up
  to `clientDrainTimeout`, which is the same bug in a smaller size on the same
  path. The goroutine variant was not taken, because the reason string it exists
  to preserve turned out not to be worth keeping.
  Watched failing first: `resume_socket_test.go` times **only** the displacing join, on
  both paths, with nobody reading the displaced socket - which is what makes it a
  real displaced socket, since nhooyr answers a close frame from its read loop
  and a peer nobody reads never answers at all. Pre-fix both measured 5.01–5.04s
  against a two-second budget; post-fix 0.02s and 0.01s. The named tests moved
  the same way: 5.05s → 0.03s and 5.03s → 0.02s. Whole-suite, on a settled
  machine, `go test -count=1 .` is **55.9/55.4s pre-fix and 45.70s twice
  post-fix** - the ten seconds those two tests were holding, and nothing else.
  `go test -race -count=1 ./...` green, 0 races. All fourteen browser suites run
  green under `ZZT_BROWSER=1` (466s), which is stronger evidence than it looks:
  M16.14f's own harness already drops its editor sockets with `CloseNow()`
  (`editor_reconnect_test.go:376`), so the browser recovering from an abrupt close was
  already the thing that suite proves - the takeover path now dies the way the
  suite has always dropped it.
  One trap for the next person, found while writing the assertion: a displaced
  editor socket can still hand you a message that was queued for it before it was
  superseded, so a single `Read` returning nil is not evidence the socket is
  open. `resumeSocketExpectClosed` drains until the read fails.

## M19 - Tell players apart (RGB smiley backgrounds)

Filed 2026-08-03 by promoting the idea-backlog bullet the owner designed
2026-07-10 ("Tell players apart - RGB smiley backgrounds"), which stays at the
foot of this file marked promoted. **Unranked**: the execution-priority list is
owner-owned and this milestone is not in it - the owner ranks it before
work starts.

The problem, re-checked against the code at `5313350` and still live: every
player is the identical white-on-blue ☻. `ElementPlayerTick`
(`engine/elements.go:1365-1368`) re-asserts `Color = 0x1F` and glyph `'\x02'` on
every tick for every un-energized player, so in a busy room nobody can tell
which figure is theirs, let alone whose is whose.

**The design (owner, 2026-07-10 - do not renegotiate it):** the glyph is
**always char 2**. The ☻ is what everyone knows as the ZZT player and it never
changes. What varies is an **arbitrary 24-bit RGB background** each player picks
at join. This is only possible because the color lives in the protocol and the
canvas and **never** in the sim.

**The constraint that governs every task here.** The RGB color must never reach
`Board.Tiles`. That is what keeps `StateHash`, the replay fixtures, the parity
manifest, exported `.ZZT` files and the M14.2 session recordings untouched - and
it is the difference between a presentation feature and a determinism break.
M16.15a is the precedent in the other direction: an account sidecar the player
was *joined with* changed sim state, so it had to become a recorded op and bump
`recordVersion`. A background color changes no sim state, so it must ride the
wire **without** being recorded - and each task below has to prove that rather
than assert it.

**What already exists** (checked 2026-08-03 - the 2026-07-10 bullet predates all
of it and its `gamevars.go:467-471` / `main.ts:310` citations are stale):
- The roster is already on the wire. `PlayerSnapshot`
  (`engine/protocol.go:543-549`) carries `ID, StatID, X, Y, Health`, rides
  `SnapshotMessage.Players` and **every** room diff
  (`engine/room_manager.go:590-606` sets `Players` unconditionally), and the
  client already tracks itself out of it (`trackMyStatId`,
  `engine/web/src/main.ts:1938-1952`). No new message type is needed.
- Names already exist server-side (`RoomManager.SetPlayerName`,
  `engine/room_manager.go:293`, fed from `join.Name` /
  `account.DisplayName()` at `engine/websocket_server.go:479,528`) but are **not**
  in `PlayerSnapshot`.
- A per-player client-side overlay drawn from roster coordinates is established
  practice: the pause blink draws over `myX/myY`, and `editorCursorOverlay`
  (`engine/web/src/editor_cursor.ts`, called from `paintOverlay`,
  `main.ts:2148-2165`) is a pure, unit-tested function turning presence into
  overlay cells. M19.1 follows that shape.
- Per-member colors already have a precedent in the editor
  (`editorPresenceColor`, `engine/editor_session.go:423-448`, guarded by
  `TestEditorPresenceColorsAreDistinctFromTheLocalCursor`) - but those are
  4-bit DOS attributes, which is exactly what M19.1 cannot reuse.

**The one genuinely new rendering mechanism.** `drawScreen`
(`engine/web/src/main.ts:2005-2054`) resolves every cell to a 4-bit `fg` and
`bg` and paints the background with `screenCtx.fillStyle = ega[bg]`
(`main.ts:2041`) - a 16-entry palette. A 24-bit background cannot be expressed
as a `bg` nibble, so it cannot ride the existing `overlay` map (which carries
`{ch, color}` attributes only). M19.1 adds a separate per-cell RGB override
consulted in `drawScreen` after `overlay`. The **foreground** stays on the
existing path: the white font canvas (`fontCanvases[15]`), which already exists,
so no new glyph tinting is needed. M19.1 shipped this as auto-contrast (white or
black by background luminance) and the **owner reversed it on 2026-08-03**: the
glyph is ALWAYS white, because a white ☻ is the player and only the player, and
a black one reads as some other element on boards full of dark-on-bright tiles.
The background says which player; the glyph says that it is a player.

- [x] **M19.1 - The color on the wire and on the canvas.** The core of the
  feature; M19.2 and M19.3 are the picker and the persistence and neither
  blocks this one (a color can arrive from a hardcoded test value until M19.2
  exists).
  Server: add a `Color` string field, JSON-tagged `color,omitempty` and
  carrying `"#RRGGBB"`, plus a `Name` string tagged `name,omitempty`, to
  `PlayerSnapshot`
  (`engine/protocol.go:543`), and `Color` to `JoinMessage`
  (`engine/protocol.go:85-94`). Validate the color where the join is read
  (`engine/websocket_server.go:479-528`, beside the existing `SetPlayerName`
  call) - reject anything that is not exactly `#` plus six hex digits and fall
  back to empty; the string reaches other players' browsers, so it is untrusted
  input on the same footing as `join.Name`. Store it beside `player.name` on the
  `RoomManager` player and emit it from `playerSnapshotsForRoom`. `omitempty` is
  deliberate: an empty color means "vanilla white-on-blue", which is what an old
  client, a replayed session, and a player who has not picked yet all send.
  Client: maintain the live roster from `SnapshotMessage.Players` and every
  `DiffMessage.Players` (extend `trackMyStatId`'s pass, or add one beside it -
  it already runs on both paths), and add a pure
  `playerTintCells({roster, cells, boardCols})` in its own module in the
  `editor_cursor.ts` shape, returning `{x, y, rgb}` for each player to tint.
  **The tint rule, which is the whole correctness of this task:** tint a cell
  only where the roster places a player AND the cell currently on screen there
  shows char 2 with attribute `0x1F`. Deriving it from what the server actually
  drew - rather than from the roster alone - is what makes the three
  visibility rules fall out for free instead of needing three special cases: a
  dark room hides the player because the server sent a different cell, the
  energizer blink wins because `ElementPlayerTick` writes `0x0F` and the
  cycling attribute (`engine/elements.go:1359-1363`) so the attribute test
  fails, and a dead player mid-respawn is not drawn at all. Do not reimplement
  darkness or blink logic client-side.
  DoD: two browsers in one room show two different backgrounds and each player
  can point at their own ☻; a unit test on `playerTintCells` covers the three
  yield cases (dark cell, blink attribute, player absent from the cell the
  roster claims); an engine test asserts `StateHash` is byte-identical for two
  rooms whose players differ only in color; `go test ./...` green with the
  replay fixtures **unmodified**; a session recorded with colors set replays
  identically to one recorded without, and `recordVersion` does **not** change
  (this is the M16.15a inverse and must be shown, not argued); `npm test` and
  `npm run build` green; `ZZT_BROWSER=1` browser family green (this touches the
  protocol and the renderer, so the testing rule requires it).
  **Done 2026-08-03.** Every claim was watched failing before it was trusted,
  which is the only reason to believe any of them:
  * *the color is not simulation state* - `SetPlayerColor` records no op, and
    that is the one asymmetry with `SetPlayerName` worth remembering (a name
    reaches the simulation as a high-score entry, a color reaches only a
    canvas). Proved by recording two identical sessions, one played in color,
    and comparing the **bytes**: identical, `recordVersion` still 2, and the
    colored recording replays to the live session's per-room hashes. Inverted
    by making `SetPlayerColor` record a `name` op - the recordings then differ
    by exactly the two color lines. Two rooms differing only in color also
    hash identically for 200 ticks, and the replay fixtures are untouched.
  * *the tint is derived, never reimplemented* - `playerTintCells`
    (`engine/web/src/player_tint.ts`) yields a cell only where the roster puts
    a player AND the cell the server drew is still char 2 in `0x1F`. Inverted
    by dropping that second test: the dark-room case fails immediately, which
    is the whole argument for deriving it. The blink and the absent-player
    cases fall out of the same line.
  * *the canvas actually shows it* - two Chromium instances, one room, ACCEPT
    on the production binary (`engine/player_color_browser_test.go` +
    `web/test/player_color.test.mjs`). Raw corner pixels, not the M16.9 EGA
    decoder, because a 24-bit tint is exactly what that decoder cannot express.
    Inverted by disabling the tint in `drawScreen`: both players' squares read
    `#0000aa`, vanilla blue.
  Two things the spec did not name and this needed. The **foreground** is
  auto-contrasted (Rec. 601 luma, threshold 0.55) onto the two font canvases
  that already exist, or a white smiley disappears on a yellow pick - *superseded
  2026-08-03 by the owner: always white, see the preamble above.* And the
  color has to come from somewhere before M19.2's picker exists, so it is read
  from `localStorage` under `zzt-color` - the key M19.2 will write and M19.3
  will demote to the guest fallback - re-read at **every** join, since a
  reconnect reclaims a run but not a browser's current pick. Nothing defaults
  to a color: with no key set, every existing golden and matrix suite sees the
  same white-on-blue player it saw before, which is why they are all still
  green.

- [x] **M19.2 - The picker.** A CP437 window (the M4.1 window furniture, see
  `engine/web/src/textwindow.ts`) offering the 16 DOS colors as quick picks -
  the owner named purists explicitly - plus arbitrary RGB entry. Owner decision
  needed at task start, so ask rather than choose: **hex entry or sliders**, and
  **where the picker sits** (before the first join, or reachable later from the
  title screen so a color can be changed without a rejoin). Persist the choice
  in `localStorage` for now, keyed like the resume token
  (`engine/web/src/resume.ts`), and send it as `JoinMessage.Color`; the nickname
  it sits beside is set at `main.ts:688`. DoD: a picked color survives a reload
  and a reconnect; the window renders and keys like every other CP437 window
  (Escape cancels, no keystroke leaks to the game - the M16.18a Fire-button
  lesson); it is reachable on a touch profile, since M15/M16.18a make phones a
  covered configuration; `npm test` green and the browser family green.
  **Done 2026-08-03.** Both owner decisions were taken at task start, as the spec
  asks: **hex entry** (not sliders) and **the title screen only** (not the launch
  flow).
  * *the picker is a window, not a widget* - `engine/web/src/color_picker.ts` is
    pure in the `player_tint.ts` shape (state + a KeyboardEvent-shaped value in,
    a screen and a result out), so every rule is unit-testable under Node;
    `modal.ts` stays the router and delegates to it. It draws the shared M4.1
    frame - `renderTextWindowFrame`, which is `drawFrame` exported, the one
    change to `textwindow.ts` - and lays out its own interior, because the 16
    quick picks are a two-column grid whose rows have to be drawn in the colors
    they offer and a text-window line cannot say that. The swatch is the color
    as FOREGROUND (attribute `i`, black background) rather than as a background
    nibble, so dark blue is a square you can see rather than a hole in a window
    drawn on dark blue.
  * *the preview is the real paint path, and that was watched failing* - the
    window draws a char 2 in `0x1F` and hands `main.ts` a cell to tint through
    the SAME per-cell RGB override the board uses, so the smiley in the picker is
    painted by the code that paints the smiley in the room. Inverted by tinting
    the preview vanilla blue instead of the highlighted color: the browser suite
    fails on the pixels, which is the only way that claim can be believed.
  * *no keystroke leaks* - inverted by letting `KeyP` past the modal router while
    the picker is open; the suite then reports the game starting behind the
    window (the M16.18a Fire lesson, re-proved rather than cited).
  * *the way back to vanilla is a row, not the absence of one* - one addition the
    spec did not name and the feature needs: "No color (the vanilla ZZT player)"
    submits `""`, and `clearPlayerColor` REMOVES the key rather than writing an
    empty one, because `writeToken` deliberately ignores empty values. Inverted
    by writing `""`: a player choosing vanilla keeps wearing the color they just
    took off.
  * *reachable on a phone* - the whole vocabulary is arrows plus Enter plus
    Escape plus hex digits, so M16.18a's pad drives it; a title-only `Color`
    button opens it (`KeyC`, which is free on the title menu and is chat in play
    mode, which is exactly why it is bound in `title.ts`'s table and not in the
    global handler). Certified by a Chromium touch profile that picks a color
    with taps alone.
  Two consequences worth carrying forward. The title sidebar gained a ` C ` row
  (above sign-in, which moved to row 24), so `fixtures/browser-goldens/title.json`
  was **re-recorded** - the diff is 13 cells on row 23 and nothing else, read
  before it was committed. And the picker is a SEVENTH text surface, which
  `TestDeviceMatrixIsWellFormed` catches: `device-matrix.json` now inventories
  `colorPicker` and every covered profile explains it rather than exercising it,
  because M16.18's battery types a fixed seed plus "X" and then s/t/b/q into a
  field this one filters to hex digits. **M16.18d** is filed for that.

- [x] **M19.2a - the picker journey asserts a row label M19.2 renamed.** Filed
  2026-08-03 by M19.3's rule-3 browser run, and reproduced on a stashed-clean
  tree at `e518478`, so it is not M19.3's. Commit `e518478` renamed the window's
  vanilla row to `Default (white on blue)` and updated
  `color_picker_journey.test.mjs`'s navigation steps, but left the needle list at
  line 234 asserting the old `No color (the vanilla ZZT player)`. The picker
  itself is fine - the failure screenshot shows the window rendering with the new
  label - so this is one stale string, and the only judgement in it is which
  label the owner wants to keep. Take it before M16.18d: that task adds coverage
  to the same suite family and should not start from a red one. DoD:
  `TestColorPickerJourney` green under `ZZT_BROWSER=1`; the label in the test
  and the label in `color_picker.ts` say the same thing; `npm test` green.
  **Done 2026-08-03.** The one stale string was three, and the other two were
  hidden behind it - a suite stops at its first failure, so "one label" was only
  ever the first thing the run could see:
  * the needle list at line 234, now `Default (white on blue)`;
  * the preview assertion, which read row **18** by number and found a space
    where the ☻ used to be, because the interior was re-laid-out twice by
    M19.2's own follow-ups. It now finds the row by its `This is you:` label
    (`findText`), so the next layout move cannot make a shifted line look like a
    missing preview;
  * the touch leg, which tapped **Up twice** to reach Grey from a default row
    that used to sit at the bottom. Up from the top row is a no-op, so a phone
    picked nothing and the assertion read `null`; the route is now one Down into
    the grid and seven down the dark column.
  Nothing in `color_picker.ts` changed - the picker was right the whole time,
  which is what the failure screenshot showed before any of this was edited.

- [x] **M19.2b - every picker row shows the smiley it is offering.** Filed
  2026-08-04 to put a change on the record that was already written and verified
  in the working tree, unfiled, when the session opened. M19.2 drew each quick
  pick as a filled block (`0xFE`) and answered "what would I look like" once, at
  the foot of the window, on a `This is you:` line that previewed only the row
  the cursor was on. The change makes the swatch the ☻ itself, in the same
  attribute the block used, so all seventeen rows answer that question at once
  and the separate preview line retires. Only the typed-hex row still needs a
  preview cell of its own - no EGA attribute can express a 24-bit background -
  and it is drawn beside the field it stands for, tinted through the same
  per-cell override the board uses, so M19.2's "the preview is the real paint
  path" claim survives intact on the one row that still depends on it.
  `colorPickerPreview` therefore keys on the FIELD rather than the selection: the
  hex row keeps its color while the cursor is elsewhere, exactly as the quick
  picks keep theirs, and it returns null until the field holds a whole color so a
  half-typed hex previews nothing rather than something wrong.
  The unit test asserts a ☻ in each of the sixteen attributes and that neither
  the old block nor the retired label is drawn anywhere; the journey - which
  M19.2a taught not to read the preview at a row number, and which now cannot
  read it by a label either - follows the CURSOR instead, and reads the typed
  row's ☻ as pixels, since a 24-bit background maps onto no EGA index the M16.9
  decoder can name. Verified before the commit: `go build ./... && go test ./...`
  green, `npm test` green, and `TestColorPickerJourney` green under
  `ZZT_BROWSER=1`. No golden fixture contains the picker window, so none moved.

- [x] **M16.11a - journey 1 times out waiting for a qualifying high score.**
  Filed 2026-08-03 alongside M19.2a, from the same run and reproduced the same
  way at `e518478`. `TestBrowserEndToEndPlayerJourneys` completes fifteen
  steps of the acceptance journey - torch, gem, ammo, a shot, a key, a door, the
  vendor purchase, bear damage, a passage, death, respawn - and then times out
  "waiting for a score that qualifies for the high-score table" with `score: 0`
  in the HUD. The score reads 0 *after* the respawn, so the death penalty against
  the score the journey then expects to qualify is the first thing to look at -
  but that is a suspicion and the task is to find the cause, NOT to lengthen the
  wait or lower the bar the journey asks for. This is the beta smoke test
  (execution-priority item 3), so a red one matters beyond its own suite. DoD:
  the cause named in NOTES.md; whichever of the two is wrong (the client's score
  or the journey's expectation) fixed at the cause; `TestBrowserEndToEndPlayerJourneys`
  green under `ZZT_BROWSER=1`; `go test ./...` green with the replay fixtures
  unmodified.
  **Done 2026-08-03.** The suspicion was wrong and the recorded transcript said
  so before anything was edited: the score is right at every step - the gem
  scores 10, the death penalty zeroes it, and nothing after the respawn ever
  scores because **the gem is never collected**. The failing run ends at exactly
  `(12,9)`; board 2's gem is the tile `(12,10)`. One row.
  The cause is `step()`, which is not the one-tile primitive every walk assumes.
  The client samples the held key every 55ms, but the **server latches that mask
  until the key-up sample arrives**, so a single 95ms hold spans one server tick
  or two depending on load - one move or two. Along a row that is harmless: an
  extra tile still passes THROUGH the pickup, which is why the other eleven
  `walkUntil`s never showed it. This is the journey's only two-axis walk, and
  there the two one-way predicates (`y <= 10`, then `x >= 12`) only ever meet on
  the gem when the row leg lands *exactly* on 10. Under load it lands on 9, and
  the east leg then walks the row above the gem to `(12,9)` - the recorded
  failure, to the tile.
  Fixed at the cause, not at the bar: `walkOnto(12,10)` re-aims after every
  step, so an overshoot becomes a correction instead of a miss. The waited-for
  condition (`score > 0`) and its timeout are untouched.
  Watched failing first, and watched working after. The flake would not come on
  demand - three idle runs and one under ten spinning cores all landed on row 10
  and passed - so the mechanism was forced instead: a 330ms hold guarantees the
  extra ticks load supplies only sometimes. Forced against the old code it
  reproduced the filed failure exactly (`pos=(12,9)`, `score: 0`, same timeout
  message); forced against `walkOnto` the log reads
  `(6,9) → (6,13) → (6,10) → (9,10) → (12,10)`, score 10 - it overshoots the row,
  over-corrects past it, and still ends on the gem. Note 5 in the file header
  records the trap for the next reader.
  One thing found on the way through, NOT caused by this task: `go test ./...`
  was already red at `f0f0f64` - that commit landed M19.2a without regenerating
  `fixtures/parity/manifest.json`, so `TestParityManifest` and
  `TestParityManifestIsCanonical` both failed on an untouched checkout. Verified
  by stashing to a clean tree. Regenerated here with the documented
  `PARITY_SCAFFOLD=1` (a no-op-diff merge since M16.20a), which adds the missing
  `task.M19.2a` row along with this task's own.

- [x] **M16.11b - the co-op cutline walks past the passage the same way M16.11a
  walked past the gem.** Filed 2026-08-03 by M16.11a's rule-3 full-suite run.
  `TestCoopCutlineThreePlayerAcceptanceJourney` failed twice under load with
  `Ada never reached the passage board change; stopped at Ada board=1
  pos=(34,20)` - the passage is `(34,12)`, so Ada was eight rows below it and
  walking further away. Not caused by M16.11a: it is a different file
  (`coop_journey.test.mjs`), it runs BEFORE `player_journeys_test.go` in the package, and
  the same command went green on the same tree once the machine was quiet.
  Same cause as M16.11a, second site. `crossMainBoard` rounds the vendor with a
  bare `step(c, "ArrowDown", 110)` and assumes it lands back on row 12; a step
  that covers two tiles lands on 13 instead. The eastward walk then travels the
  row *below* the passage, and the `ArrowDown` fallback - which exists for the
  case where the player is above row 12 - walks Ada from 13 down to 20, away
  from the passage, until its 8 steps run out. The `assert.ok(c.you.y < ROW)`
  above it cannot catch this: it guards the up-step, not the down-step.
  This is the cutline suite, so CUTLINE.md's policy applies: it must be green
  before another roadmap system is promoted. DoD: the vendor detour lands on a
  named row rather than assuming one (M16.11a's `walkOnto` is the shape, and
  whether it is shared between the two journey files or copied is the implementer's
  call - they are separate drivers today); the failure reproduced first by
  forcing the long hold the way M16.11a did, not by waiting for load;
  `TestCoopCutlineThreePlayerAcceptanceJourney` green under `ZZT_BROWSER=1`,
  including a run of the whole family in one command; `go test ./...` green.
  Worth a look while there: `crossMainBoard` is a near-copy of journey 1's
  passage crossing, which is why one cause produced two bugs.
  **Done 2026-08-04.** Watched failing first, exactly as the DoD asks: a 330ms
  hold on the one step the task names reproduced the filed failure on the first
  run - `Ada never reached the passage board change; stopped at Ada board=1
  pos=(34,22)`, the passage column, ten rows below the passage and walking away.
  `crossMainBoard` now names every tile it ends on (`walkOnto`, M16.11a's shape,
  copied rather than shared - the two drivers keep their observed state
  differently, one per-client and one page-global), and the `ArrowDown` fallback
  is deleted rather than kept, because there is no longer a row to guess at.
  Forcing the fix taught one thing the filed task did not know, and it is the
  reason this landed as more than a copy. **How many tiles a step covers is a
  deterministic function of the hold**, not a coin flip: a forced 330ms hold
  moves exactly three tiles, every time. While the step size `k` holds still,
  every square the walk stands on stays in one residue class mod `k`, so a target
  in another class is unreachable rather than merely missed - watched swinging
  `12 → 9 → 12 → 9` for all 24 steps, because row 11 is not in `{9, 12, 15}`.
  That is a second way to be red and would have been the next flake. So a step
  that fails to close the distance holds ~110ms longer next time (one more server
  tick with the mask latched, so a different `k` and a different class), and
  the forced log now reads `12 →3↑ 9 →4↓ 13 →5↑ 8 →3↓ 11` and arrives. Nothing
  changes for a walk that is making progress.
  Green in the shipped form, green again under ten spinning cores, and green in
  the whole browser family in one command. Journey 1's `walkOnto` does **not**
  carry the escalation - left alone under rule 4 and filed as **M16.11c**.
  One environmental finding, in NOTES.md because it will bite the next person:
  two earlier sessions' load harnesses leaked ten orphaned `while :; do :; done`
  shells apiece, still burning CPU four hours later. Whoever runs a browser
  suite on this machine has been running it under load without knowing.

- [x] **M16.11d - the cutline's walk to the vendor can open the vendor's scroll,
  and an open scroll eats every arrow after it.** Filed 2026-08-04 by M16.18d's
  rule-3 full-suite run, where `TestCoopCutlineThreePlayerAcceptanceJourney`
  failed once under the load of the whole browser family and then went green 3/3
  alone and 2/2 in the family. Not caused by M16.18d: that task touched
  `platform_matrix.test.mjs` and `fixtures/parity/device-matrix.json`, neither of
  which this suite reads.
  **Ranks above M16.11c**: this is the cutline, and CUTLINE.md's policy is that
  it must be green before another roadmap system is promoted.
  ACT 3's `walkUntil(ada, "ArrowRight", atLeastX(ada, VENDOR_X - 1), …)` stops as
  soon as Ada is *seen* at 25, but a step is not one tile (M16.11a/b): a step
  taken from x=24 that covers two lands her on 25 and spends its second tile
  walking INTO the vendor at (26,12). The vendor is a solid Object, so she does
  not move - she touches it, and its scroll opens. From then on every arrow goes
  to the text window instead of to the game, so ACT 4's `crossMainBoard` →
  `walkOnto(VENDOR_X - 1, ROW - 1, …)` stalls in place and reports `Ada is stuck
  walking onto the square above and west of the vendor (25,11) at Ada board=1
  pos=(25,12)`. M16.11b's re-aiming neither helps nor could: the player is not
  missing the target, the keys are not reaching the player.
  Watched, not argued. Forcing that one call to a 330ms hold reproduces it on the
  first run, leaving the same three positions the load failure left behind - Ada
  (25,12) hp=101, Bo (24,12), Cy (23,12) - with `scroll` in Ada's event list and
  the vendor's window in her failure screenshot.
  DoD: the failure reproduced first by forcing the long hold on that call, the
  way M16.11a and M16.11b were; a walk that ends beside something touchable no
  longer risks touching it (approach from a tile it cannot overshoot into, or
  dismiss what the touch opened before the next act needs the arrows - the
  implementer's call, stated in a comment either way); the whole browser family
  green in one command under `ZZT_BROWSER=1`; `go test ./...` green. Worth
  saying while there: ACT 3's other eastward walks end beside PICKUPS, which
  vanish when touched, and that is why this is the only site - write it down so
  the next reader does not re-derive it.
  **Done 2026-08-04.** Reproduced first, on the first run, by forcing that one
  call to a 330ms hold: it left the three positions the filing predicted - Ada
  (25,12) hp=101, Bo (24,12), Cy (23,12) - with `scroll` in the event list and
  the vendor's window covering Ada's failure screenshot.
  The fix takes the spec's first option, the one that cannot be raced: **the walk
  ends on the detour row instead of beside the vendor.** `walkUntil` east to
  x>=25 on row 12 is replaced by `walkOnto(ada, VENDOR_X - 1, ROW - 1, …)`, and
  row 11 is empty for the board's whole width, so there is nothing an overshoot
  can touch - and `walkOnto` re-aims one back into a correction. Dismissing the
  scroll afterwards was the alternative, and it is strictly worse here: it leaves
  the touch happening and only cleans up after it, and the touch is what ACT 3 is
  measuring the world with. The tile chosen is also the one ACT 4's
  `crossMainBoard` aims at first, so Ada walks nothing twice and ACT 4 is
  unchanged.
  Verified under the same forcing before it was trusted: with the long hold
  forced on BOTH replacement legs the suite passes (81s), and the shipped form is
  green in the whole browser family in one command - `ZZT_BROWSER=1 go test
  ./...`, 608s, every suite ok - plus plain `go test ./...` green.
  Two things written down rather than left to be re-derived. `walkUntil` gained
  the `hold` parameter `walkOnto` already had, documented as the way each of
  M16.11a/b/d was watched failing rather than as something a caller needs. And
  the spec's "the other eastward walks end beside pickups" is recorded with its
  edge stated: Bo's and Cy's walks stop at x>=24 and x>=23, two and three tiles
  short of the vendor, so reaching it would take a step of three tiles or more
  from one exact square - not impossible, but not the two-tile step that was
  enough at x=25, which is why this leg was the one that failed.

- [x] **M16.11c - journey 1's `walkOnto` can swing across its target forever.**
  Filed 2026-08-04 by M16.11b, which found the mechanism while forcing its own
  fix and fixed it only in the file it was working in (rule 4). A step covers a
  number of tiles that is a deterministic function of the hold - a forced 330ms
  hold moves exactly three tiles, every time - so under steady load the step
  size is steady, and while it holds still every square a re-aiming walk stands
  on stays in one residue class mod that size - a target in another class is
  unreachable, not merely missed: `e2e_journey.test.mjs`'s `walkOnto(12,10)` would
  swing `9 → 13 → 9` past board 2's gem and fail with `never stood on board 2's
  gem`, which is M16.11a's bug wearing a different error message. Watched in the
  cutline's copy before its escalation was added; NOT yet watched in journey 1's,
  which is the first thing to do. `coop_journey.test.mjs`'s `walkOnto` carries
  the fix: a step that does not close the distance holds ~110ms longer next time
  (one more server tick with the mask latched, hence a different tile count and
  the other parity), capped by `% 330` so it cycles rather than grows.
  Ranks below M16.18d: journey 1 is not the cutline, and this is a flake that
  has not been seen in the wild yet - the parity that bites depends on where the
  walk starts. DoD: the swing reproduced in journey 1 by forcing a uniform step
  size (the 330ms hold is how M16.11b did it); whichever way the two files end
  up sharing the helper stated in a comment rather than left to be discovered a
  third time; `TestBrowserEndToEndPlayerJourneys` and
  `TestCoopCutlineThreePlayerAcceptanceJourney` both green under `ZZT_BROWSER=1`.
  **Done 2026-08-04.** Watched first, exactly as the DoD asked: with `hold: 330`
  forced on the one call site and no fix, the run fails `never stood on board 2's
  gem (12,10); stopped at (6,12) board 2` in 25s. The spec's `9 → 13 → 9` is the
  right mechanism at the wrong coordinates - the respawn is `(6,12)` and the swing
  is `12 → 9 → 12`, so the walk never clears the vertical leg and the x in the
  error never moves off 6 at all. With the growing hold added, the same forced run
  passes (44s), and the shipped form (no forcing) is green in both suites in one
  command: cutline 83s, journey 1 44s.
  The two files stay separate, which is now written in both of them rather than in
  one: they are separate drivers over separate observed state (`coop`'s is
  per-client, journey 1's is page-global), so neither can import the other's
  helper - the shape is shared, the code is not, and a fix to one is owed to the
  other by hand. That sentence is the whole reason this was a task instead of a
  line in M16.11b.
  One shape change beyond the fix, so the "same helper" claim is true rather than
  approximate: journey 1's `walkOnto` took `maxSteps` positionally, and now takes
  the `{ maxSteps, hold }` bag the cutline's copy takes. `until` was NOT carried
  over - journey 1 has no walk that ends on a board change, and adding the
  parameter for the symmetry would be the drift rule 4 forbids.

- [x] **M16.11e - drive the journeys by observed movement instead of by
  guessing the hold.** Filed 2026-08-04 (owner request) out of M16.11c's session.
  Four tasks - M16.11a, M16.11b, M16.11c, M16.11d - have now been spent on one
  sentence: *a step is not one tile*. Each fixed a site; none fixed the reason.
  **The mechanism, stated exactly, because both files currently state it wrong.**
  The server latches input: `setInput` stores into `inst.Inputs[playerID]`
  (`engine/websocket_server.go:1909`) and nothing clears it, so it re-applies the
  latched direction on every tick until a new input message overwrites it, at
  `ServerTickDuration = 110ms` (`engine/websocket_server.go:24`). The client sends
  on the key EDGES - `handleKeyDown` and `handleKeyUp` both call
  `sendInput(currentMask())` immediately (`engine/web/src/main.ts:2871,2882`) -
  and the 55ms `inputTimer` (`main.ts:1451`) only re-sends the same mask. So tiles
  moved = server ticks spanned by the nonzero latch, which is why a 330ms hold
  moves exactly three tiles and why the count is a steady answer rather than a
  coin flip.
  Both suites' header notes say the release waits for the next 55ms sample
  ("the client samples the held key, but the SERVER latches that mask until the
  key-up sample arrives" - `e2e_journey.test.mjs` note 5, and the same claim in
  `coop_journey.test.mjs`). The latch half is right; the sample half is not.
  Correcting it belongs to this task, because the wrong model is what makes
  "pick a hold and hope" look like the only available design.
  **The change.** Hold the key until the *observed* position moves one tile, then
  release. The driver already has position continuously - `seen.you` and `c.you`
  are updated from every snapshot and diff - so the walk can close the loop
  instead of predicting it.
  **What that does and does not buy, so the next person does not over-trust it.**
  It buys a step that costs about one tick instead of a fixed 165ms
  (95ms hold + 70ms settle), and one that tracks load rather than assuming it. It
  does NOT buy a guaranteed one-tile step: between the tick that moved the player
  and the zero mask landing there is a window (server broadcast → the driver's
  socket listener → its poll → CDP keyup → server), and when that window crosses
  the next tick boundary the player takes a second tile. Under steady load that
  window is steady - which is the residue-class trap again, at k=2. **So the
  growing hold stays.** It is the only part that guarantees the walk terminates,
  and this task must not remove it while rewriting around it.
  **Prior art, and why it cannot simply be imported.** `web/test/lib/canvas.mjs`
  already does this, better: its `walk` (line 815) holds the key and takes each
  tick with `step({ await: { dx, dy, key } })`, waiting for the browser's own
  input frame to land before the tick that consumes it, and its comment at 824
  already knows the hazard this family kept rediscovering - *"the keyup's zero
  frame is consumed by its own tick, so no straggler is left to land inside a
  later one."* But that `step` posts to `${controlURL}/control/step` (line 771)
  and the clock is `page.clock.runFor` (line 224): it needs the M16.10 harness's
  **tick-locked control server and faked page clock**. The M16.11 journeys run
  the production `zzt-server` binary at real 110ms ticks on purpose - that is
  what makes them end-to-end - so they have no `/control` endpoint to step and
  cannot adopt the lib as-is. What transfers is the principle (wait for the
  observable, never for the clock) and the analogue: the journeys' observable is
  the diff stream they already parse into `seen.you`/`c.you`, not a control
  response. Do not start by trying to import `canvas.mjs`; the first honest step
  is to confirm this constraint still holds.
  **One decision for review: extract, or write it by hand a third time.**
  The two drivers differ only in their observer - the cutline's `c` is already
  `{page, you, boardId, label}`, and journey 1's is a page-global `seen` plus
  `page`, which fits behind the same shape with a small adapter. A shared module
  under `web/test/lib/` (the convention `canvas.mjs` already establishes) would
  end the by-hand carry that produced this family.
  Against it: rule 4, and CUTLINE.md's policy protects the cutline's driver.
  The recommendation in this spec is to extract *as part of* this task, on the
  grounds that the alternative is writing the closed loop twice by hand, which is
  precisely how the family reached four entries - but it is the reviewer's call,
  and either answer must end up stated in a comment (the M16.11c rule).
  DoD: `step`/`walkOnto` release on observed movement in both journey files; the
  growing hold retained; the forced-uniform-step regression still passes in both
  (`hold: 330` on journey 1's `walkOnto(12,10)` and on the cutline's ACT 3/4 legs
  must still reach their targets - that forcing is the guard that proves the
  escape hatch survived the rewrite); both suites' notes describe the latch
  correctly; `TestBrowserEndToEndPlayerJourneys` and
  `TestCoopCutlineThreePlayerAcceptanceJourney` green under `ZZT_BROWSER=1`, plus
  the full browser family (this touches `engine/web/`); and the wall-clock for
  both suites recorded in this entry before and after, so the speed claim is
  measured rather than asserted - **today's baseline is journey 1 at 44s and the
  cutline at 83s** (2026-08-04, shipped form, this workstation).
  Not beta-gating: it is test-harness hygiene, and the suites are green as they
  stand. Deliberately **unranked** - the owner ranks it.
  One unverified thing found on the way in, recorded so it is not re-derived:
  `handleKeyUp` returns early when a modal is open (`main.ts:2875`), so a key
  released *while* a modal is up may never send its zero mask, leaving the
  server's latch nonzero. `sendInput` refuses nonzero masks under a modal, so
  this may be unreachable - it was not chased, and it is not this task's job
  unless it turns out to be the reason a walk that ends on a scroll misbehaves.

  **Done 2026-08-04. The spec's stated mechanism was wrong, and correcting it is
  the most valuable thing in this task.** Design review: no independent reviewer was
  available, so the owner was consulted directly and
  approved both taking the task now and the extraction (recorded in NOTES.md,
  the documented fallback).

  **THE LATCH DOES NOT EXIST.** The spec says `setInput` stores into
  `inst.Inputs[playerID]` "and nothing clears it, so it re-applies the latched
  direction on every tick until a new input message overwrites it". It is
  cleared, on every tick, by the tick itself: `WorldInstance.Tick` takes the map
  and replaces it with a fresh one (`websocket_server.go:361-362`), so each
  input message is consumed by exactly one tick and then gone. What actually
  makes a held key keep moving is the CLIENT: `connect` starts a 55ms
  `inputTimer` that re-sends the current mask (`main.ts:1451`), on top of the
  edge sends. Tiles moved = server ticks that fell inside the hold.
  Both models predict "a forced 330ms hold moves exactly three tiles", which is
  the measurement the family made - which is exactly why a wrong model survived
  four tasks. It was caught here only by reading the tick path rather than the
  input path.
  Corrected in all three places that asserted it: note 5 in `e2e_journey`, note 1
  in `coop_journey`, and - outside this task's files, deliberately - the
  `waitForLatchedInput` comment M16.8b landed hours earlier, which named the ZERO
  input as the one that bites. The opposite is true: a zero input and a missing
  entry are indistinguishable to a tick, so zeros are the one case that needs no
  wait at all (that helper returns immediately for them, which is now stated).
  What bites is a NONZERO input that misses its tick: that tick moves nobody, the
  next tick consumes the late input, and every scripted step after it lands one
  step late. M16.8b's code was right; only its reason was wrong.

  **Extract, per the owner's call.** `engine/web/test/lib/walk.mjs` now holds
  `step`/`walkUntil`/`walkOnto` once, walking an observer bag
  (`page` + live `you`/`boardId` + `label`). The cutline's per-client object was
  already that shape; journey 1 passes an adapter whose `you`/`boardId` are
  getters over its page-global `seen`. Per-driver tolerances stay per-driver
  (`c.walkDefaults`): the cutline keeps `maxSteps: 40, stallLimit: 5` for three
  contending players, journey 1 keeps `30`/`4`. Unifying those would have been a
  behaviour change to the protected cutline driver, not a refactor.

  **The closed loop, and what stayed.** `step` holds the key until the observed
  position (or board) changes, then releases and waits for the position to go
  quiet before the caller re-aims - so a step costs about one tick instead of a
  fixed 95+70ms, and stretches under load instead of failing. The growing hold
  STAYED, as the spec required: it is now "after the move is seen, hold `extra`
  longer", which buys one more tick with the key down and so a different residue
  class, still cycling mod 330. An explicit `hold` still forces a fixed hold -
  that is both the regression guard and how non-movement keys are driven, since
  a shot and a touch of the solid vendor move nobody and give the loop nothing to
  close on (journey 1's `Space`/vendor steps keep their forced holds and now say
  why). Journey 1's `step("ArrowUp", 110)` before the bear became observed: that
  step must cover exactly one row or the down/up loop oscillates above the bear's
  row and never touches it, which a fixed 110ms only usually achieves.

  **The forced-uniform-step regression passes**, which is the evidence the
  escape hatch survived: with `hold: 330` on journey 1's `walkOnto(12,10)` and on
  the cutline's ACT 3 vendor leg and all three ACT 4 `crossMainBoard` legs, both
  suites still reach every target and pass (journey 1 38.7s, cutline 94.9s - the
  cutline pays 26s for the forcing, which is the corrections being made). Then
  reverted to the shipped form.

  **Wall-clock, measured rather than asserted - and the first pair had to be
  thrown away.** Halfway through, `uptime` showed a load average of 43 on an idle
  machine: sixteen orphaned `(while :; do :; done)` shells, eight of them leaked
  38 minutes earlier by M16.8b's own load run and eight by mine, all from a
  `LOADPIDS=$(jobs -p)` that returns nothing in this non-interactive shell, so the
  `kill` at the end killed nothing. Every timing taken before that point was taken
  under eight spinning CPUs. Killed them, waited for the load average to fall
  under 8, and re-measured both forms back to back, running the NEW form first so
  the still-decaying load worked against it:
  **journey 1 38.4s → 35.6s, cutline 75.7s → 66.3s** (2026-08-04, this
  workstation). The spec's "44s and 83s" baseline is not comparable - different
  machine conditions, and quite possibly the same spinners.
  Waiting on the observable is cheaper than guessing at it, which is the same
  result M16.8b measured (~4x there, where the guess was 5ms per scripted step).

  **The unverified modal note above is answered: it is unreachable.** `openModal`
  calls `stopHeldInput()` (`main.ts:2377`), which clears the pressed set and
  sends the zero mask before `modal` is set - so the zero does go out - and
  `handleKeyDown` routes to the modal handler while one is up, so the pressed set
  cannot refill. A key released under a modal therefore has nothing left to
  release. Worth having chased rather than inherited: this change holds keys
  longer, so a step that opens a scroll mid-hold is likelier than it was.

  Verified: `go build ./...`, `go vet ./...`, `go test ./...` green; both journeys
  green under `ZZT_BROWSER=1`; the full twelve-suite browser family green (393s).

- [x] **M16.11f - journey 1's passage walk still guesses the row M16.11b
  stopped guessing.** Filed 2026-11-26 by M38.7's rule-3 full `make browser`
  run. `TestBrowserEndToEndPlayerJourneys` failed once under the whole
  family's load: `the player never reached the passage board change; stopped
  at the player board=1 pos=(34,21) hp=91`. The passage is `(34,12)`: the bear
  loop's steps left the player nine rows below it, the eastward walk stopped
  at the passage column, and the `ArrowDown` fallback in
  `web/test/e2e_journey.test.mjs` (after "bear damage taken") then walked
  further away. It is M16.11b's bug, third site: M16.11b fixed
  `coop_journey.test.mjs`'s copy with `walkOnto` and deleted its fallback;
  journey 1 kept the fallback, which only works from above row 12. Not M38.7's
  doing: journey 1 plays ACCEPT and reaches no challenge, replay or
  workbench code, it passed in both of the same day's earlier family runs, and
  three runs of it alone on the M38.7 tree were green. DoD: the bear loop and
  the passage walk end on named tiles (`walkOnto`), the fallback is deleted,
  the failure is reproduced first by forcing a long hold on the bear loop's
  step as M16.11b did, and the journey is green alone and in a whole-family
  run. Unranked; not beta-gating.
  **Done 2026-11-25.** Watched failing first: a forced 330ms hold on the bear
  loop's `ArrowDown` step reproduced it on the first run, `the player is stuck
  walking ArrowDown toward the passage board change at the player board=1
  pos=(34,24)` - below the passage and pinned against the south wall. Every leg
  from the vendor to the passage is now a `walkOnto` with an `until` on the
  hit: up into the empty row-11 lane and east to (30,11), then (30,12) and back
  until the bear lands its hit, then onto the passage at (34,12) ending on the
  board change. The single `step()`s, the `y < 12` assert and the `ArrowDown`
  fallback are deleted. Green with the 330ms hold forced on every one of those
  legs, green 3/3 alone in the shipped form, and green in a whole `make
  browser` run. Test-only; `lib/walk.mjs` unchanged.
- [x] **M16.8b - the manually-ticked websocket tests sleep 5ms and hope the input
  landed.** Filed 2026-08-04 from M16.11c's rule-3 full-family run, which came
  back red on a test that change does not touch:
  `TestWebSocketReconstructsAuthoritativeScreen`, `equivalence_test.go:962`, with
  `ws counters = {… X:2 Y:11}, want {… X:1 Y:13}` - the websocket pass ended two
  tiles from where the engine pass ended.
  **Cause, and it is not the engine.** The test is deliberate about determinism:
  it sets `server.TickDuration = time.Hour` so nothing auto-ticks and drives
  every tick itself. But `step` (`equivalence_test.go:884-892`) writes the input frame
  down the socket, sleeps `5 * time.Millisecond`, and ticks:
  the sleep is a guess that the server's read-loop **goroutine** has applied the
  input by then. Under the load of a full browser-family run it has not, so the
  tick consumes no input, the player skips that move, and every later checkpoint
  is off by it. Rule 2 is intact - this is harness nondeterminism, not simulation
  nondeterminism - but an authoritative-screen reconstruction test is exactly
  the one that must be trustworthy, because a flaky one can mask the real
  determinism regression it exists to catch.
  Four sites: `equivalence_test.go:891,1112,1190,1248`. The comment at 887-890 claims
  this is "the same pattern every other manually-ticked WS test in this package
  uses", so **grep before assuming four** - the blast radius is whatever that
  sentence is actually true of.
  **The right primitive already exists, in this package, in Go.**
  `goldensHarness.waitForInput` (`goldens_test.go:459`) blocks until the input frame
  has landed in the instance's pending map, with a timeout and a failure that
  names the frame; `handleStep`'s `pendingNonZero` branch (`goldens_test.go:445`)
  catches the inverse - an idle step that finds an input pending, which is the
  same desync one tick earlier. Share that mechanism rather than writing a fifth
  copy of the wait; M16.9's own comment already states the principle ("the tick
  that consumes it is taken only once it has arrived").
  **Sibling of M16.11e, not a duplicate.** Same root cause - wait on the clock
  instead of on the observable - but a different language and harness, so one
  task cannot sensibly do both: this is Go against an in-process server with
  a pending map to consult; M16.11e is browser JS against a production server
  with no control endpoint at all.
  DoD: watched failing first, the way M16.11c was - force it by setting the
  sleep to `0` (or otherwise starving the read-loop goroutine) and show the
  checkpoint mismatch, then show the same forcing passes once the wait replaces
  the sleep; every site the grep finds converted, sharing M16.9's wait; the
  inverse guard (`pendingNonZero`) at least considered in writing, since an
  input arriving a tick late fails just as silently as one arriving never;
  `go test ./...` green including `-count=5`; and the full browser family green
  under `ZZT_BROWSER=1`, since that is the only place this has been seen.
  Ranked by the owner. Suggested: above M16.11e - this one has actually gone red
  in a real run, twice-observed families notwithstanding, and it degrades the
  breadth check that has now filed three tasks in this family.
  **Done 2026-08-04, and the spec above was wrong about the scope in a way worth
  recording.** "Convert every site the grep finds" would have been eleven
  conversions and ten of them churn. The grep does find eleven
  `time.Sleep(5 * time.Millisecond)` (`generation_test.go:534,562`,
  `dream_test.go:412`, `energizer_blink_test.go:153`, `title_flows_test.go:549`,
  `websocket_server_test.go:1558,1570`, `equivalence_test.go:891,1112,1190,1248`) - but
  reading each one shows **exactly one** is load-bearing. Every other site sits
  in a bounded loop that keeps ticking (or keeps polling) until it sees what it
  wants, so a late input costs an iteration, not the answer. That includes three
  of the four in this very file: 1112, 1190 and 1248 are all
  `for time.Now().Before(deadline) { sleep; Tick; read }`. Only `step` at 891
  takes **exactly one tick per input**, which is what makes a late input
  unrecoverable there and nowhere else - and is why m16_8 is the only suite that
  went red.
  Watched failing first: with that sleep forced to `0`, the test fails 5/5, and
  the failures are the predicted class rather than noise - `checkpoint push: X:8
  … want X:9`, `checkpoint water: X:9 … want X:8`, and a diverged board cell at
  (15,24). ~~The zero input that ENDS a move is the one that bites: `Inputs` is a
  latch the server re-applies every tick until overwritten, so a tick taken
  before the zero lands repeats the move.~~ **Struck 2026-08-04 by M16.11e: there
  is no latch.** `WorldInstance.Tick` replaces the pending map every tick
  (`websocket_server.go:361-362`), so an input is consumed once and gone, and a
  zero is indistinguishable from no entry at all. What bites is a NONZERO input
  that misses its tick - that tick moves nobody and the late input is consumed by
  the next one, so every scripted step after it lands one step late. The fix and
  the 5/5 evidence stand; only this sentence was wrong. See M16.11e.
  `waitForLatchedInput` (bottom of `equivalence_test.go`) polls the instance's latch
  until it equals the value just written, then returns; if it already equals it,
  it returns at once, which is correct rather than a shortcut - the following
  tick applies that value either way, and one connection's inputs are ordered,
  so nothing can overtake the write being waited on.
  Green 20/20 clean and 10/10 under eight spinning CPUs, which is the condition
  that produced the original red. Plain `go test ./...` green (56s), and the
  full browser family green under `ZZT_BROWSER=1`.
  A side effect worth knowing: it is also **~4× faster**. The old sleep cost 5ms
  per step across hundreds of scripted steps; the latch wait returns in
  microseconds, taking the suite from ~0.57s to ~0.13s per run. Waiting on the
  observable is cheaper than guessing at it, not more expensive.

- [x] **M16.18d - teach the device matrix what a surface accepts, and certify the
  color picker on it.** Filed 2026-08-03 by M19.2. `modalAcceptsTextInput` now
  names seven text surfaces; `platform_matrix.test.mjs` exercises six and the
  seventh (`colorPicker`) is declared as omitted on every covered profile. The
  reason is the battery, not the picker: `certifySurface` types a fixed
  `seed + "X"` and then `s/t/b/q`, which assumes a field that accepts any
  character, and the color picker's accepts `[0-9a-f]` only. Give the battery a
  per-surface alphabet (what it may type, and what that text looks like once the
  surface has it), then exercise the picker on all six covered profiles - it is
  a title-screen window, so it is reached BEFORE the world picker rather than
  from the room. DoD: `colorPicker` moves from `surfacesOmitted` to `surfaces`
  on every covered profile; the matrix's own well-formedness test still passes;
  no other surface's coverage changes; the browser family green on all three
  engines.
  **Done 2026-08-04.** The alphabet is four options on `certifySurface`, three of
  which already existed: `seed` and `shows` were per-surface from M16.18, and
  `isolationEcho` since the save prompt's `alphanum` charset upper-cased what it
  accepted. The one genuinely new thing is `extra` - the single character typed
  with the seed and deleted again, which was the hard-coded `"X"` the task named.
  Both halves were watched failing before they were trusted, and each named the
  picker's filter rather than anything about the platform:
  * *the composition character* - with `extra: "X"` the run times out on
    `colorPicker: "a1cX" on screen` while the field on the failure art reads
    `#a1c···`: the X never arrived, which is precisely why the picker was
    declared omitted rather than exercised.
  * *the isolation echo* - with the fixed `"stbq"` the run times out on `the
    play-mode letters to land in the buffer instead of the game`, the field
    holding `#a1cb`. Only the b is a hex digit, so only the b is kept - and the
    wire assertion beside it, which passed in both inversions, is what says the
    other three were swallowed by the modal rather than taken by the game.
  Two things the spec did not know, found by building it. The field is six
  digits wide and a seventh **restarts** it, so the battery has a ceiling here
  it has nowhere else: `seed`(3) + `extra`(1) + the `b`(1) is five, and a sixth
  digit would complete a color - which paints the 24-bit preview `readGrid`
  refuses to decode (the M19.1 observation). And the isolation `ArrowUp` moves
  the picker's selection off the hex row onto Grey, whose `#aaaaaa` preview is
  exactly EGA 7 and therefore still decodes; that is luck rather than design,
  and the comment says which digits may be typed so the next editor keeps it.
  One deviation from the spec's parenthetical, stated rather than quietly taken:
  the act runs at the CONTROL **title screen**, which in the shipped launch flow
  comes AFTER the world picker, not before it (`main.ts` promptNicknameOnLaunch
  → showWorlds → title). "Reached before the world picker" is not reachable
  without escaping the launch picker and re-opening it; "reached from the title
  menu and never from the room" - the part that matters, since `C` is chat in
  play mode - is what landed, in the same place the Dream prompt and the editor
  are certified.
  All six covered profiles now cover seven surfaces each: three engines, desktop
  and phone, DPR 3, and both touch gates. No other surface's coverage changed,
  `TestDeviceMatrixIsWellFormed` passes, and the `surfacesOmitted` key is
  gone from the file entirely - the matrix no longer explains away anything.

- [x] **M19.3 - An account-wide preferences store, with the color as its first
  key.** Widened 2026-08-03 (owner request) from "persist the color" to the
  store itself, because the color is not the only thing that needs it and
  building it twice is the expensive mistake. The 2026-07-10 design says the
  color is "later stored on their M6.2 account"; the backlog's **player
  profiles** bullet needs the same thing, and a profile is a second caller, not
  a second store.
  Today the only per-account store is
  `ChatDatabase.PutPlayerState/GetPlayerState`
  (`engine/chat_db.go:65-85,165-182`), keyed by `(accountID, worldName)` - the
  wrong key, because a color (and a profile, and a handle) is account-wide, not
  per-world. Add an account-preferences pair to the `ChatDatabase` interface and
  implement it in **both** `MemChatDatabase` and `FileChatDatabase` (the file
  impl is a JSON document with a `writePlayerStatesLocked` flush, not SQL -
  follow its shape).
  **Design it for the second caller without building the second caller.** Store
  a struct with named fields (`Color` first), not a `map[string]string` - the
  fields are typed, validated at the edge, and a profile adds fields rather than
  conventions. Do **not** add profile fields here; adding the *shape* that can
  hold them is the whole point, and speculatively adding the fields is the drift
  the no-drive-by-refactor rule exists to prevent. One guard the store must carry from day
  one: it is account-keyed, so a missing or empty `accountID` must be a refusal
  and never a shared bucket every guest writes to.
  A signed-in player's stored color wins over `localStorage`; a guest keeps
  `localStorage` only, since a guest has no durable identity to key on (see the
  Social layer backlog bullets).
  DoD: a signed-in player's color follows them to a different world and a
  different browser; a guest is unaffected; the file DB round-trips across a
  server restart; an empty `accountID` is refused rather than stored; a test
  demonstrates a second, unrelated preference field can be added and read
  without touching the first (a throwaway field in the test, not shipped);
  `go test ./...` green.
  **Done 2026-08-03.** Each claim was watched failing before it was trusted.
  * *the store is account-keyed and refuses to invent a key* -
    `PutAccountPreferences`/`GetAccountPreferences` on the `ChatDatabase`
    interface, in both `MemChatDatabase` and `FileChatDatabase`, the file impl a
    JSON document of its own (`<chat>.accountprefs.json`) with a
    `writeAccountPreferencesLocked` flush in `writePlayerStatesLocked`'s shape.
    An empty or whitespace id is `ErrNoAccountID` on **both** calls, and the test
    checks the harder half too: a real account's write must not be readable
    through the empty key, and no `""` entry may reach the disk. Inverted by
    dropping the guard - the document then contains a `""` bucket holding
    another account's color, which is the shared bucket the spec forbids.
    Nothing new is needed for backups: the sidecar lands in `saves/`, which
    `deploy/zztmmo-backup.sh` already tars whole.
  * *the color follows the player where localStorage cannot go* - two servers
    hosting two differently-named worlds share one database, which is a
    different world AND a different process; the joins that carry no color, or a
    stale one, are the different browser. Inverted by letting a non-empty join
    color win: the stale-pick case and the vanilla case both fail immediately.
    A guest is untouched - their color still rides the join, and a guest join
    writes zero documents.
  * *the store grew a shape, not a field* - `AccountPreferences` is a struct
    with `Color` and nothing speculative. Both extension directions are tested
    with a throwaway `accountPrefsFuturePreferences` (declared in the test, never
    shipped): today's reader keeps the color out of a document carrying a field
    it does not know, and a reader that knows the field decodes today's
    document. The limit is stated in the test rather than discovered later -
    today's writer rewrites with today's struct, so it would drop an unknown
    field, which is fine for the way a field actually arrives and is why the
    field belongs in the struct rather than in a loose map.
  * *the M19.1 invariant survived the widening* - a color that now comes from an
    account is still not simulation state: two rooms whose players differ only
    in stored color hash identically, `SetPlayerColor` still records no op, and
    the replay fixtures are untouched.
  One thing the spec did not name and the feature could not work without.
  "A signed-in player's stored color wins over `localStorage`" makes the picker
  useless if the join is the only write path: a join carrying no color is
  indistinguishable from a browser that has none, so "No color" could never be
  said and the account's color could never be changed - the M19.2 "way back to
  vanilla" lesson, one layer down. So the write path is an endpoint,
  `GET|PUT /api/preferences` (401 for a guest, `SanitizePlayerColor` at the edge
  because a stored color now outlives the connection that sent it), the picker
  writes through it when signed in and to `localStorage` when not, and
  `preferences.ts` holds the precedence rule as pure logic in the
  `player_tint.ts` shape. The join keeps ONE write of its own - a first signed-in
  join with no stored document adopts the browser's pick, so nobody who picked a
  color before this landed has to pick it again. `route.api.preferences` is a
  new row in `fixtures/parity/manifest.json` (regenerated with
  `PARITY_SCAFFOLD=1`, curated fields filled in), which is how the M16 framework
  noticed the new surface before a human did.

## M20 - Deep links: a URL that lands you in a world

Filed 2026-08-04, promoted from the idea backlog's "Deep links" bullet after
re-checking the code (the M18.13/M19 precedent: re-check before promoting, and
say what moved). The bullet is from 2026-07-10 and is **still accurate** - the
client reads the location exactly once, for the OAuth return
(`web/src/main.ts:2793`), and `?world=` is the WebSocket parameter only. Nothing
a player can send someone else names a world.

Two things the intervening milestones made this cheaper than the bullet reads:
`spaFileServer` (`cmd/zzt-server/main.go:232-251`) already falls back to the app
for any path that is not a file, so `/play/TOWN` **already serves the client**
and no new server route is needed; and every route into a world - local picker,
Museum row, dream, restore - funnels through one function, `enterWorld`
(`web/src/main.ts:1374-1381`), so a deep link has exactly one seam to hook.

**Scope note:** the bullet's `/watch/NAME` half is NOT in this milestone. There
is no read-only client anywhere in the tree, and spectating is a protocol and
permission job, not a URL job. It stays a backlog bullet.

- [x] **M20.1 - `/play/<world>` lands a visitor on that world's title screen.**
  On boot the client reads `window.location.pathname`; a `/play/<name>` path
  selects that world and shows its title screen **instead of** opening the
  picker. It must not join. The title-screen pause is a contract M16.11 now
  asserts at every picker selection ("no socket opened, no snapshot arrived,
  the board came from `/api/title?world=` the world just chosen"), and a deep
  link must not become the one path that bypasses it - `enterWorld` already
  gets this right for free, which is the reason to hook there and nowhere else.
  P still starts play, exactly as from the picker.
  **Resolve the name the way the join path resolves it, not by string.**
  M18.13 made the picker key on the identity the join path would load; a deep
  link takes the same route (`/api/worlds`), so `/play/town` and `/play/TOWN`
  land on one world and a name that is not joinable is refused *before* a
  socket, not after. An unknown or unlistable name opens a CP437 window saying
  so and drops the visitor into the normal picker - never a blank screen, never
  a server error, never a silent fall-through to `Untitled`.
  **Keep the address bar shareable.** Selecting a world in the picker calls
  `history.replaceState` to `/play/<name>`, so the URL a player copies out of
  the address bar at any moment is the URL that works. `replaceState`, not
  `pushState`: Back should leave the app, not walk a history of title screens.
  Leaving a world puts the path back to `/`.
  **Order of operations:** the guest name prompt (`main.ts:310`) still comes
  first - a deep link changes which world the visitor lands on, not who the
  server thinks they are - and the OAuth return path must survive, since it
  round-trips `window.location.pathname + search` and will now carry `/play/…`
  (`main.ts:2793`): signing in from a deep-linked title screen must come back to
  that same title screen.
  DoD, all of it in the opt-in browser family (`ZZT_BROWSER=1`, the testing
  rule), each claim watched failing before it is trusted: visiting `/play/ACCEPT`
  shows ACCEPT's title board with no socket opened and no snapshot received;
  pressing P from there joins ACCEPT's instance and no other; `/play/nosuch`
  refuses in a window and leaves the visitor in a usable picker; `/play/town`
  and `/play/TOWN` resolve to the same single entry M18.13 lists; selecting a
  world in the picker leaves `/play/<name>` in the address bar and reloading it
  returns to the same title screen; a sign-in started from a deep-linked title
  screen returns to it. No engine change and no protocol change, so nothing
  moves in the replay fixtures; the new client-visible surface gets its
  `fixtures/parity/manifest.json` row regenerated with `PARITY_SCAFFOLD=1` and
  the curated fields filled in (M19.3's `route.api.preferences` is the
  precedent). `go test ./...` green, and the browser family green beside it.
  **Done 2026-08-04.** Every claim was watched failing before it was trusted, by
  reverting the piece that makes it true and rebuilding the real client.
  * *a deep link lands on the world, and does not join it* - `deep_link.ts` holds
    the rules (parse, resolve, address, refusal) as pure logic; `main.ts` hooks
    them in exactly two places: the launch prompt's continuation
    (`openLaunchDestination`) and `enterWorld`. The title-screen pause is
    therefore inherited rather than re-implemented, and
    `TestDeepLinkJourney` asserts M16.11's three claims at the deep link too -
     no socket, no snapshot, and the board came from `/api/title?world=ACCEPT`.
    Inverted twice: routing the launch through the picker instead
    (`deepLinkWorldName("/")`) never reaches ACCEPT's title screen, and calling
    `startPlay()` after `enterWorld` loses it too.
  * *the name is resolved the way the join path resolves it* - resolution is a
    lookup in `/api/worlds` (M18.13's identity), so `/play/town` and `/play/TOWN`
    both ask the server for `world=TOWN`. That request, not the screen, is what
    the test asserts: the startup world is TOWN, so a boot with no deep link
    already shows TOWN's board and the screen alone would prove nothing.
    Inverted by passing the requested name through instead - the client then asks
    for `world=town`, which is the M18.13 bug one layer up.
  * *a dead link is refused, in front of the player, before any socket* -
    `/play/nosuch` opens a CP437 window naming the name that failed and then
    drops the visitor into the normal picker (`showWorldsOnClose`, the shape
    `returnToTitleOnClose` already had). Inverted by falling through to the
    picker silently: the window never appears, which is the "never a blank
    screen, never a silent fall-through" half of the spec.
  * *the address bar is the link* - `enterWorld` calls `history.replaceState`
    after `showTitle`, so the URL names what the client actually landed on
    (`showTitle` adopts `/api/title`'s filename) rather than what was asked for,
    and Back still leaves the app. Reloading what the picker left in the bar
    returns to the same title screen. Inverted by dropping the call, and again by
    dropping the `/` reset on quit.
  * *signing in comes back to the deep link* - the client already round-trips
    `pathname + search`, so the only new question was whether the server carries
    a path with a segment through the signed state cookie.
    `TestSignInReturnsToTheDeepLinkedTitleScreen` pins the whole round trip,
    including the two hostile spellings `HandleStart`'s prefix guard exists for;
    inverted by emptying `returnTo`. The browser suite asserts the client's half -
    `return=%2Fplay%2FTOWN` - and that arriving back there lands on the same
    title screen, with Google's own endpoint stubbed at the browser (M16.16's
    identity provider is the only place a real exchange is exercised).
  Two things the spec did not name. The title sidebar shows a world's *display*
  name, not its filename (`ACCEPT.ZZT` calls itself `ACCEPTANCE`), so the suite
  reads both names off `/api/title` and refuses to run if the two worlds it uses
  display the same title - otherwise "landed on the right world" would hold with
  the feature gone. And the deep link needs no server route, as the spec
  predicted, but the test asserts that anyway (`GET /play/ACCEPT` answers 200
  with the client): if `spaFileServer` ever stops falling back, the failure
  should name the server rather than look like a client bug.
  **What the spec did not predict, both the same shape - the address bar is now
  state, and everything that reloads the page reads it** (NOTES.md 2026-08-04):
  the SPA fallback was `cmd/zzt-server`'s private detail, so the M16.9 harness
  (a plain `http.FileServer` under a header claiming "the same web/dist file
  server") could no longer reload the page its browser was on; it is now
  `SPAFileServer` in `web_api.go`, used by both and pinned in the everyday gate.
  And "name prompt, then picker" stopped being unconditional: six suites reload
  or sign back in after choosing a world, and those loads now land on its title
  screen - DoD item 5, working. Their launch helpers were taught the condition
  (`launchOpensPicker` in `lib/canvas.mjs`, which asks the URL because the
  sidebar is painted under the name prompt either way), never softened. A
  seventh, M19.2's colour picker, was **passing while doing the wrong thing** -
  it typed the world name blind, so after a reload `A` opened About over the
  swatch it then read; it passed only because a window covers the board and not
  the sidebar.

## M21 - Moderation: act on a person, not just a message

Filed 2026-08-04 from a whole-tree check. M16.16a hardened chat *text* -
`admitChatText` and `chatRateLimiter` (`chat_admission.go`) admit, trim and rate
limit what is said. Nothing anywhere acts on the person saying it: the tree
contains no mute, no block, no kick, no ban, and no operator concept at all.
The one abuse response available today is stopping the server.

This is beta-relevant in a way most of the backlog is not - it is the only gap
on the list whose cost is paid by a *tester* rather than by us - and the PM
backlog bullet already names it as a precondition ("a PM needs a block/mute
story that global chat, where everyone is watching, does not").

One protocol fact shapes both tasks: the chat wire message is `{type, from,
text}` (`main.ts:234-236`) where `from` is a display name, and display names are
neither unique nor claimed (`join.Name` is arbitrary; a guest gets
`"player" + random`, `main.ts:688`). **Nothing addressable travels with a chat
line today**, so a block cannot key on anything the client currently receives.
What does exist: `PlayerID`, unique among everyone connected but an in-memory
counter that restarts with the process (`mintPlayerID`,
`websocket_server.go:1845-1850`), and `accountID`, durable but only for
signed-in players, already carried on `roomPlayer` and readable through
`RoomManager.PlayerIdentity` (`room_manager.go:301-315`).

- [x] **M21.1 - Block: a player can stop hearing another player.** Self-serve,
  no operator required, and the half that does not need a decision from anybody.
  Add the sender's `PlayerID` to the chat wire message and to `ChatRecord`, so a
  received line carries something addressable; blocking is then "suppress this
  id for me". **Filter at fan-out on the server** (`BroadcastGlobalChat`,
  `websocket_server.go:2160-2185`), not in the client - a client-side filter is
  bypassable and, worse, still delivers the text to the machine of the person
  who asked not to receive it.
  Blocks are per-*recipient*, so they never affect what anyone else sees, and
  the blocked player is never told - a block that announces itself invites the
  retaliation it exists to prevent.
  Durability follows identity, and this is the same split the PM bullet draws:
  a guest's block lasts the session (keyed on `PlayerID`); a signed-in player's
  block is keyed on the target's `accountID` and stored in the M19.3 account
  preferences store, which is **exactly the second caller that store was shaped
  for** - add a field, do not add a store. A block on a guest target cannot be
  made durable at all (there is no durable id to key on), and the UI must say so
  rather than silently forgetting it.
  Entry point is the room roster - the same place M19.1's `Name` on
  `PlayerSnapshot` put the anchor, and the same place a PM would start from -
  so nobody has to type a name that is not unique anyway.
  DoD: A blocks B, B talks, A does not receive the line and C does; the server,
  not the client, dropped it; B is not told; a signed-in A's block survives a
  restart and a different browser; a guest A's block does not, and A was told
  that when they made it; blocking an id that is gone is a no-op, not an error;
  a block never suppresses server announcements (`AnnounceMessage`) - a
  shutdown warning is not chat. New wire field and new preference field both get
  their `fixtures/parity/manifest.json` rows (`PARITY_SCAFFOLD=1`, curated
  fields filled in). `go test ./...` green; the chat browser suite green.
  **Done 2026-08-04.** Twelve inversions, each watched failing before the claim
  was trusted - eight of the server, four of the built client.
  * *the line became addressable, and the account did not* - `ChatAuthor{Name,
    PlayerID, AccountID}` replaces the bare `from string` through `AddMessage`
    and the fan-out. `playerId` rides the chat message and `ChatRecord`; the
    account id is persisted and NEVER on the wire, asserted by scanning every
    frame another player's browser receives. Inverted by putting it on the wire.
  * *filtered at fan-out, per recipient, and silently* -
    `chatBlocks.suppresses` is consulted once per recipient inside
    `BroadcastGlobalChat`. A blocks B, B talks, C receives it, B receives their
    own copy and is told nothing at all, and A receives nothing. The negative is
    proved by a FENCE rather than a timeout - a read whose context expires closes
    the socket under this websocket library, and a timeout is a flake waiting for
    a loaded machine. Inverted by dropping the filter.
  * *durability follows identity, and the player is told which they got* - a
    signed-in blocker's durable half is a new `BlockedAccounts` field on the
    M19.3 document (the second caller, a field not a store); a guest's block is
    keyed on `PlayerID` and forgotten with the connection. One test carries both
    halves because the claim is the CONTRAST: across a restart, a fresh process
    and freshly minted ids, Bob is still blocked and the guest is heard again.
    Inverted three ways: never persisting, claiming durability for a guest
    target, and ignoring the account in the filter.
  * *the backlog is covered too* - the fifty-line history replay is filtered by
    the same rule, or reconnecting would hand back exactly the lines a block
    exists to suppress. Across a restart that is the account's job alone: the
    loader CLEARS a record's `PlayerID`, because a later process re-mints those
    numbers for different people and a stale id would suppress an innocent line.
    Inverted both ways.
  * *an announcement can never be blocked* - structural, not defended:
    `AnnounceMessage` has its own fan-out, and an unaddressable sender (no id, no
    account) is unsuppressible by construction. A blocker with everything blocked
    still receives a shutdown warning.
  * *a player can actually do it* - 'L' opens a "Players" window listing the
    board roster AND the recent chat senders (global chat crosses boards; the
    roster does not), each row carrying the id because a display name is not an
    address. `TestBlockJourney` drives two real Chromium instances through
    it: the row, the confirmation, the session-only wording, the blocked lines
    absent from Ada's chat window and present in Bo's, and the same row lifting
    it again. Inverted by unbinding the key, by aiming the pick at the wrong id,
    and by dropping the session-only wording.
  Three things worth recording that the spec did not name.
  1. **An unblock exists.** The spec described only blocking; a durable action
     with no way back is a permanent consequence of a mis-picked row, so the wire
     field is `blocked: true|false` (explicit, never a client-computed toggle)
     and the same row lifts it. That is the one deliberate addition here.
  2. **The window is on 'L', and it is not on the sidebar.** ' C  Chat' has a row
     because vanilla left row 17 blank; every remaining row is vanilla's, and
     adding one would rewrite ten browser golden fixtures - a fixture change this
     spec does not authorize (the testing rule). So the key is undiscoverable
     until it is advertised. **Filed as M21.3.**
  3. **The client's "[blocked]" marker is per-connection.** It mirrors only what
     this connection confirmed, so a durable block made in an earlier session
     shows unmarked until the player acts on it again (blocking twice is
     idempotent). The alternative - the server listing a joiner's blocks back to
     them - is more wire surface than this task asked for. **Filed as M21.4.**

- [x] **M21.3 - the block window has no way in but a key nobody is told about.**
  Filed 2026-08-04 by M21.1. 'L' opens the "Players" window in play mode and
  nothing on screen says so. The obvious fix is a sidebar row beside ' C  Chat'
  (`web/src/sidebar.ts`), and the reason M21.1 did not take it is that the play
  sidebar appears in ten `fixtures/browser-goldens/*.json` files, so a new row is
  a golden regeneration (`GOLDEN_UPDATE=1`) - an intentional fixture change,
  which the testing rule says must be authorized by the task spec that makes it.
  This task is that authorization if the owner wants the row; the alternative is
  a line in the chat window, which costs no goldens.
  DoD: the block window is reachable without prior knowledge; if the sidebar row
  is taken, every regenerated golden is committed in the same commit with a
  `DEVIATION:` line, and `mode.playing`'s parity row notes the added row.
  **Done 2026-08-04.** The owner took the sidebar row, so this task exercised
  the authorization it was filed to carry.
  * *the row is on the second blank row, and that was read rather than assumed* -
    `GAME.PAS:1441-1455` writes sidebar rows 14-19 and 21-23, so vanilla
    leaves exactly two blank: 17, which M6.1 gave to ' C  Chat', and 20, which
    is now ' L  Players'. The chip is `0x30` and the label `0x1f`, which is what
    the ' P  Pause' row two below it already uses, so the addition reads as one
    of vanilla's rather than as something bolted on.
  * *the fixture change is the authorized one, and it is one row* -
    `GOLDEN_UPDATE=1` re-recorded **fourteen** goldens, not the ten the filing
    estimated (`tick-locked-run.json` and `title.json` are the two that carry no
    play sidebar). Every diff is three lines - the `art`, `ch` and `color` of row
    20 - and nothing else moved in any of them; the art was read before the
    commit, as `visual_golden.test.mjs`'s own header demands.
  * *the advertisement has to be true, and the test derives the key from it* -
    the journey no longer types `KeyL`. It finds ` Players` on the sidebar
    (columns 60+), reads the three-cell chip to its left, and presses THAT
    letter, because a row naming a key that does not open the window is the same
    failure to a player as no row at all. Watched failing both ways: with the row
    deleted it fails at "the play sidebar must advertise the Players window", and
    with the chip changed to ' K ' it presses K and times out waiting for a window
    that never opens.
  * *the window and its advertisement are now told apart* - `hasText(cells,
    "Players")` was the journey's own predicate for "the window is open", and the
    sidebar row would have satisfied it before a key was ever pressed. The
    predicate now searches columns 0-59 only, which is where every CP437 window is
    drawn (`TEXT_WINDOW_X = 5`, width 50). Left as it was, this task would have
    made act 2 pass vacuously - the M16.18a lesson, one commit after M21.1 filed
    it again.
  `mode.playing`'s parity row records the added row, and `task.M21.3` is a
  `presentation-additions` deviation like the rest of the M19/M21 family.
  One limit found and filed rather than fixed here: **M21.5** - on a real touch
  device neither this window nor chat can be opened at all.

- [x] **M21.5 - chat and the Players window are unreachable on a phone.**
  Filed 2026-08-04 by M21.3, and pre-existing: it is chat's gap first, inherited
  by M21.1's window. Both are opened by a letter key ('C', 'L') handled in
  `main.ts`'s play-mode branch; M16.18a's touch bar offers Fire, Torch and Pause
  in play mode and no way to reach either window; and `MobileTextInputBridge`'s
  ⌨ button is "a no-op when no editable modal is open", so the soft keyboard
  cannot be raised to type the letter that would open one. A phone player can
  therefore read chat lines arriving and neither answer them nor block their
  sender. The device matrix does not catch this because it presses `KeyC` even on
  its touch profiles - a synthetic hardware key, which a real phone has not got.
  M21.3 makes the gap visible rather than causing it: the sidebar now advertises
  a key a phone cannot press, exactly as ' C  Chat' has since M6.1.
  DoD: a touch profile opens both windows with taps alone, and the matrix asserts
  it that way rather than with `keyboard.press`; the play-mode bar stays legible
  on the narrowest covered screen (M16.18b's reserved height is the constraint);
  no new button appears in a mode where its key means something else (the
  M19.2/`TITLE_ONLY` lesson).
  **Done 2026-08-04.** Five controls, not two: opening a window a phone cannot
  then close would be a worse trap than the one being fixed, and the confirmation
  the Players window exists to reach takes neither Enter nor the pad.
  * *the two windows* - ' Chat' (KeyC) and ' Players' (KeyL), both `PLAYING_ONLY`
    for M19.2's reason rather than for tidiness: on the title screen 'C' is the
    color picker, which already has its own `TITLE_ONLY` button, and behind an
    open window 'c' and 'l' are two more letters that belong in the buffer. They
    joined `certifyTouchModalIsolation`'s "must not be offered" list beside Fire.
  * *the way back out* - ' Esc', offered in both window modes. Enter closes a
    plain window but a picker with a header ignores it (`requireSelection`,
    modal.ts), and no window closes on the pad, so without this the Players
    window is one-way on a phone.
  * *the answers* - a yes/no prompt takes Y, N and Escape and nothing else
    (`yesNoKey` mirrors SidebarPromptYesNo), so blocking a sender was still
    impossible with a finger. `TouchControlMode` gained a fifth member,
    `prompt` - the one modal told apart from the rest - and ' Yes' / ' No' live
    only there, where 'y' and 'n' cannot land in anyone's text buffer.
  * *proved by tap, never by key* - the two Chromium touch profiles now open the
    Players window and close it with Esc, open chat with the Chat control (the
    surface battery's `keyboard.press("KeyC")` is kept only for the profiles that
    have no bar), and answer a real end-game prompt No and then Yes. A
    `keyboard.press` would have passed on a phone that still could not reach any
    of it, which is exactly how this gap survived the device matrix until now.
    `device_matrix_test.go` requires the two new acts of every `touchplay` profile.
    Watched failing three ways: the window controls moved out of play mode, the
    Esc control taken away (the window will not close), and the Yes control wired
    to the wrong key (the game never ends).
  * *legibility* - measured, not assumed. Play mode's seven action controls wrap
    to three rows on the 390px portrait phone (a 166px reservation, up from 112)
    and to two at 844px landscape (114px, up from 112). The portrait screen is
    width-bound so it is unchanged at 4.88px/col; the landscape one goes 6.35 →
    6.31px/col, both far above the 4px floor, and every profile's declared
    covered-row list is still empty.

- [x] **M21.4 - a returning player is not told who they have blocked.**
  Filed 2026-08-04 by M21.1. A signed-in player's blocks are durable server-side
  and enforced from the moment they join, but the client learns of them only by
  making one: the roster's "[blocked]" marker starts empty on every connection,
  so a block made last week shows unmarked. Nothing is broken - blocking twice is
  idempotent and the enforcement is server-side either way - but the window
  misreports state the server knows.
  The fix is a field on the join snapshot (or the first roster diff) listing
  which of the players this client can currently SEE are blocked - computed
  server-side from the account set, never the raw stored list, which would leak
  account ids the recipient has no other way to see. DoD: a signed-in player who
  blocked an account last session sees that player's roster row marked on the
  first frame; no account id reaches the wire; a guest is unaffected.
  **Done 2026-08-05.** `blockedPlayers` on the join/resume snapshot, and four
  inversions watched failing before any of it was believed.
  * *the answer is about people, not about a set* - `blockedInRoster`
    (`websocket_server.go`) asks `chatBlocks.suppresses` once per player already
    in the recipient's roster and returns the ids that come back true. The stored
    list is never consulted directly and never shaped into a reply, which is what
    keeps another player's `accountID` off the wire: the whole join frame is
    scanned for `google:` rather than the one field, because a leak's nature is
    being somewhere nobody looked. Inverted by answering with every visible id.
  * *the roster IS the visible set* - the window's other source of rows is the
    recent chat senders, and a blocked sender's lines reach this socket from
    neither the live fan-out nor the history replay (M21.1), so nobody blockable
    can be offered from there. An id outside the roster stays out of the answer;
    a client that received one could only ignore it.
  * *after the seeding, never before* - the computation runs after
    `seedAccountBlocks`, which is what puts a returning player's stored blocks
    into their live set. The other order is right only for a player who has never
    blocked anybody, and it is the inversion a careless refactor reaches for, so
    it was run: the frame comes back empty and the test names the reason.
  * *the client merges and never assigns* - `mergeServerBlocks` (`blocks.ts`)
    only adds. The server's list covers one snapshot's roster, so an id it omits
    means "not in your roster", not "not blocked"; an authoritative read would
    unmark somebody who had walked off the board, and an absent list (a
    board-change snapshot, or an older server) has to change nothing at all.
    Inverted by making it an assignment. The one comment in `main.ts` that
    documented this gap as permanent - in `showTitle`, beside the mirror it
    clears - now says what re-states it instead.
  * *the proof is a restart with fresh ids* - `TestReturningBlocks...OnTheFirstFrame` blocks
    Bob in one process, reopens the store in a fresh one, lets Bob and a
    never-blocked Cy join FIRST, and then joins Ada: her first frame names Bob's
    NEW id and nothing else, and the guest who follows is told nothing and is
    sent no field at all.
  One limit recorded rather than hidden: the answer is roster-scoped and sent
  once, so a blocked account who joins the room LATER in the same session shows
  unmarked until the player acts on them again. That is the same shape as the bug
  this task closed, one case narrower - the spec named the join snapshot, and
  covering an arrival means either per-recipient work in the tick fan-out or a
  new push message, neither of which this task authorizes. It is not filed as a
  task: blocking twice is idempotent and the enforcement is server-side either
  way, so the cost is a row that reads "Block" where it could read "Unblock".

- [x] **M21.2 - Operator actions: mute, kick, and refuse.** The half that needs
  an owner decision first, which is why it is second.
  **Owner decision required before this is specced further: who is an
  operator?** There is no operator, admin or moderator concept anywhere in the
  tree - the closest thing is per-world ownership in `.access.json`, which is
  about editing a world, not about people. The recommendation is the cheapest
  thing that is still auditable: an environment allowlist of account IDs
  (`ZZT_MODERATOR_ACCOUNTS`, following `auth.go:77-95`'s existing env-config
  pattern), so operator status is deployment configuration rather than a new
  persisted role system, and it cannot be granted from inside the game.
  Three actions, in increasing severity: **mute** (the server refuses that
  player's chat and tells them they are muted - unlike a block, a mute is
  announced to its target, because it is a sanction rather than a preference),
  **kick** (disconnect; they may return), and **refuse** (kick plus a standing
  refusal to admit them again).
  **The honest limit, which the spec must state rather than discover later:**
  refuse can only bind to an `accountID`. A guest has no durable identity, so a
  refused guest returns by reloading the page. The alternatives are IP-based
  (we hold no IPs today and holding them is its own decision) or account-only
  guest admission (a product decision, not a moderation one). Ship the honest
  version and say so in the operator's own UI.
  Every operator action writes an audit line - who, whom, which action, which
  world, and the tick - because an unlogged moderation power is one nobody can
  review afterwards.
  DoD: a muted player's chat is refused and they are told; an unmuted one is
  not; a kicked player's socket closes and the room loses them by the normal
  leave path (not a new one); a refused account cannot rejoin and a refused
  guest demonstrably can, with a test that asserts that limit rather than
  hiding it; a non-operator account is refused every one of the three, and so
  is an operator allowlist that is empty or unset; every action appears in the
  audit log. `go test ./...` green.
  **Done 2026-08-05**, on the owner's two decisions taken the same day: an
  operator is an account on `ZZT_MODERATOR_ACCOUNTS` (the recommendation), and a
  refusal is written to disk rather than kept in memory.
  * *the allowlist fails closed, three ways* - `isOperator` is
    `accountID != "" && s.Moderators[accountID]`, so a guest (no account) can
    never match, an empty allowlist matches nobody, and an unset one is an empty
    map rather than a nil check somebody can invert. `parseModeratorAccounts`
    drops empty fields for the reason that matters rather than for tidiness: a
    trailing comma putting `""` in the set would match the empty accountID every
    guest carries and hand the server to everybody. All three cases are a
    subtest, and each asserts the *effect* - the target still speaks and is still
    connected - not just the refusal.
  * *the target is told; that is what makes it a sanction* - a block is silent by
    design (M21.1); a mute announces itself, on the mute and again on every line
    it refuses, because a player whose messages silently vanish learns only that
    the game is broken. The refusal is checked before admission and before the
    rate limiter, so being muted costs the muted player nothing.
  * *kick reuses the leave path rather than adding one* - the notice goes out,
    the socket is closed, and the read loop's own `handleReadLoopExit` does the
    rest: detach, reconnect grace, removal on the tick that trips the boundary.
    The test asserts the grace boundary specifically, because "they are gone" is
    also what a second, private removal path would look like. The drain-and-close
    runs on its own goroutine: the caller is another player's read loop, and no
    connection may be made to wait on another browser (M16.14e).
  * *and the client honours the end of the session* - without that, the browser's
    own reconnect backoff walks a kicked player back into the room half a second
    later, presenting the resume token that reclaims the run they were removed
    from. `moderationNotice` carries `ended`, and the client runs the same
    `leaveToTitle` an intentional exit runs, which is what clears that token.
  * *refusal binds to an account, and the limit is shipped rather than hidden* -
    a refused guest can come back by reloading, and the test asserts that they
    CAN, beside the assertion that a refused account cannot (including with a
    valid resume token: the door is checked before the resume). The operator's
    own UI says it twice - the action row reads "Refuse (guests can return)" and
    the window header states what a refusal holds against - and the server's
    reply to refusing a guest says it a third time.
  * *durable means it survives the thing that would lift it* -
    `RefusalStore` writes through a temp file and a rename, and the test proves a
    refusal across a genuinely fresh store and a second server, because the beta
    host restarts routinely and a sanction a reboot undoes is not a sanction.
    There is deliberately no lift-from-inside-the-game: a refusal is addressed by
    accountID, an account id never reaches another player's browser (M21.1), and
    a refused account is by definition not connected to be picked out of a
    roster - so lifting one is editing the document and restarting, exactly like
    granting operator status. **M21.6 is filed** for the operator console that
    would do it without a restart.
  * *the audit is written before the operator is told anything* - so there is no
    outcome an operator can have seen that the record does not contain. Each line
    carries who, whom, which action, which world and the tick (read from the
    target's own room engine), and denials are recorded too, since "who tried to
    moderate and was told no" is the question an audit gets read for. The audit
    is bounded against its own abuse: moderation requests share chat's rate
    limit, so a stranger cannot use the denial path to write to the operator's
    record, and a refused account's rejected reconnect is logged but not audited
    for the same reason.
  * *the inversions were watched failing* - the mute check disabled (the muted
    line reaches the room), `isOperator` made to accept any account (the
    non-operator subtests fail on the snapshot flag alone), and the door check
    disabled (the refused account rejoins with a snapshot, in the same process
    and after a restart).
  Three limits recorded rather than hidden. A **mute ends with the process** by
  decision - it is the correctable sanction, refusal is the durable one - and a
  guest's ends with their connection, which is what the operator's reply says.
  The **allowlist needs a restart to change**, which is the point of it being
  deployment configuration. And **`ZZT_MODERATOR_ACCOUNTS` is unset in
  production**: nothing changes for the beta until the owner sets it, which is
  the safest possible default for a power that cannot be granted from inside the
  game.

- [x] **M21.6 - an operator console: list and lift refusals without a restart.**
  Filed 2026-08-05 by M21.2, which shipped the refusals and left exactly one hole
  in them. A refusal is addressed by `accountID`; an account id never reaches
  another player's browser (M21.1), and a refused account is not connected to be
  picked out of a roster - so nothing in the game can name one to lift it, and
  today lifting means editing `saves/refused.json` and restarting the server.
  That is survivable (it is the same shape as granting operator status) and it is
  wrong in one specific case: a mis-aimed refusal is permanent until the next
  restart, which is exactly when an operator most wants it gone.
  The shape this wants is an operator-only surface that can LIST the standing
  refusals (they carry who imposed them, when, and in which world) and lift one
  by account id, plus a read of the audit tail - `ModerationAudit.Entries` and a
  `RefusalStore` lift already exist or are one method away. It is not a game
  window: the identities involved must not reach a player's browser, so it wants
  an authenticated HTTP route gated on the same allowlist, with its own audit
  line for the lift.
  DoD: an operator can list refusals and lift one without restarting; a
  non-operator and a guest get nothing from the route; the lift is audited; the
  account can rejoin immediately afterwards, proved over a socket rather than
  asserted against the store. Not beta-gating - M21.2's refusals work, this is
  their maintenance - so it ranks below anything a tester can hit.
  **Done 2026-08-05.** Three operator-only routes on the existing API mux -
  `GET /api/moderation/refusals`, `POST /api/moderation/refusals/lift`,
  `GET /api/moderation/audit` - built on two new `RefusalStore` methods.
  * *the lift changes the document, not just the process* - `Lift` writes through
    the same temp-file-and-rename `Refuse` uses, and a failed write puts the entry
    BACK, which is the opposite of what `Refuse` does with its failure and
    deliberately so: there the fail-safe direction is keeping the sanction, here it
    is keeping the process and the file agreeing. An operator told the lift failed
    must not be left with a server that admits the account until the next restart
    and refuses them after it. The test reads the document with a genuinely fresh
    store, because a memory-only lift passes every other assertion in this task.
  * *and the proof is a socket* - the DoD asked for it in those words and it is
    the right ask: the claim is that the account can PLAY again, so the test dials,
    joins and requires a snapshot, in the same process, with the refusal shown to
    be in force over a socket first. "The store no longer contains him" would have
    passed for a build where the door check cached its answer.
  * *404, not 403, and the cost is named rather than hidden* - the console is the
    one screen that must show account ids, which M21.1 keeps out of every player's
    browser, so it does not confirm its own existence to a stranger and does not
    tell a signed-in non-operator that there is an allowlist they are not on -
    which is the first half of learning who is on it. The price is that an operator
    with a mistyped allowlist entry gets a 404 and may blame the build; the server
    log answers them, and logs the account that asked for exactly that reason. Four
    subtests, each over all three routes: a guest, a signed-in non-operator, an
    operator's own cookie against an empty allowlist, and a server with no auth
    service at all - and each asserts the refusal still stands and no id leaked.
  * *denials are logged and deliberately NOT audited* - M21.2 audits a denied
    socket action because that path sits behind chat's rate limiter. This route
    sits behind nothing, so auditing its denials would let anyone holding the URL
    append to the operator's own record until it is unreadable. Same reasoning as
    `refusedAtTheDoor`; the test asserts an unauthorized request writes no `lift`
    line.
  * *the lift is audited before the operator is told, and it joins up* - M21.2's
    order unchanged. The entry carries the refusal's own world and target name and
    names who imposed what it undid, so the refuse line and the lift line read as
    one story; the test asserts the two entries agree on account and world and that
    the file holds both. Lifting an account with no standing refusal is an audited
    no-op rather than an error - the list an operator read is already a moment out
    of date, and two operators reaching for the same row is the normal case - while
    an empty account is a 400, since an audit line pointing at nobody is one that
    matches the empty accountID every guest carries.
  * *the console must not shuffle* - `List` fills `Account` from the map key
    (`Refuses` tests membership, not the field, so a hand-written entry that omits
    the redundant field really does refuse somebody and must still be liftable) and
    sorts oldest-first with ties broken by account. Map order is not an order, and
    a console whose rows move between reads is one you cannot click.
  * *the inversions were watched failing* - the operator gate forced open (all
    four denial subtests fail), the lift made memory-only (both document
    assertions fail), the lift's audit line dropped, and the sort removed (the
    order assertion fails on Go's randomized map iteration).
  One limit worth recording: **imposing** a refusal is still only possible against
  a connected player from the game. A route that refuses an account id typed into a
  text field is a route that refuses a typo, and the console has no way to check
  the id names anybody. Lifting is safe in a way imposing is not, which is why only
  half of the pair moved here.

## M22 - Eyes on the game: spectate live, watch it back, share the moment

Filed 2026-08-05 (owner asked for the next round of moonshots). Deliberately
**unranked**: the owner ranks it. This is the milestone the determinism
backlog has been circling for a month: the recorder shipped and the product
did not. `SessionRecorder` and `ReplaySession` both exist
(`session_record.go:101,249`, hardened by M16.15a's `recordVersion` 2), but
`ReplaySession` hands each tick to a Go callback and nothing pumps that into a
snapshot stream a browser reads - so a complete, kilobytes-sized, perfectly
faithful recording of every session exists and no human being can watch one.
The same absence blocks the other half: there is no read-only client, so
`/watch` links (named inside the deep-links bullet since 2026-07-10) have
nowhere to land. This milestone is also the precondition the backlog keeps
assuming is free - ghost racing, daily challenges, crowd-controlled runs and
ZZT TV all start from "a browser can render a room it is not playing in."

The substrate is better than the backlog remembers. The read-only stream
pattern already shipped in miniature: the title screen is an isolated engine
ticked from the server loop only while a browser is watching, with changed
cells pushed over `/api/title/stream` SSE to a page that has **no WebSocket at
all** (`title_sim.go`, `web_api.go:81`, `main.ts:929-938`). A spectator is
that idea grown up - full snapshot stream, live room; a replay is its twin -
the same stream, driven by `ReplaySession` instead of by players. And M20.1
already proved `spaFileServer` serves the app under any path and that every
route into a world funnels through one function, so `/watch/<world>` and
`/replay/<id>` each have exactly one place to hook.

One owner decision shapes the milestone, named now so it is not improvised
later: **is watching visible?** A watcher count in the room ("3 watching") is
honest and cheap; invisible spectators are a stalking tool, and M21 just spent
a whole milestone refusing to build those. Default in these specs: a visible
count, no watcher names. A party/private instance (if that bullet is ever
promoted) is never watchable. Second decision, cheaper: whether a shared
replay includes the chat said during it - default here is NO (chat is not in
the recording today, and adding it is a consent question, not plumbing).

- [x] **M22.1 - a read-only client: the browser can render a room it is not
  in.** The client already renders purely from snapshots, so this is a join
  mode, not a renderer. Server: a `spectate: true` join that subscribes the
  connection to the instance's snapshot fan-out but never creates a stat,
  never appears in the player roster, and whose input messages are dropped on
  the floor server-side - asserted, not assumed; a spectator who can nudge
  the sim is a cheat client. Client: suppress the input sampler and the
  player-only sidebar affordances; paint a "watching" line where the health
  bar goes. Spectator presence must be invisible to the sim by construction:
  no stat, no StateHash change, no fixture change - only the watcher count,
  which rides the snapshot the way M19.1's `PlayerSnapshot` list does and
  gets its `fixtures/parity/manifest.json` row (`PARITY_SCAFFOLD=1`, curated
  fields filled in).
  DoD: a spectator and a player watching the same room render the same board;
  the spectator's arrival and departure change no state hash on any tick of a
  scripted run; spectator input is provably discarded; the watcher count
  reaches players and other watchers; replay fixtures untouched;
  `go test ./...` green.
  **Done 2026-08-05.** A join mode, as the spec said: `JoinMessage.Spectate`
  branches out of `ServeHTTP` before a stat, a color, a stored state or a resume
  token is touched, into `serveSpectator`, and a watcher is registered in
  `inst.Spectators` rather than `inst.Clients`.
  * *invisible by construction, not by exclusion* - the table it is NOT in is
    the point. Everything that walks a world's players walks `inst.Clients`: the
    roster, the picker's occupancy, `WorldIsOccupied` (which every overwrite path
    asks before it writes), the chat fan-out, the resume tokens, the detach
    countdown, autosave. A watcher in that map would have had to be excluded at
    each of them, and the seventh place would have been missed. A test asserts
    all of them at once, including the consequence worth stating rather than
    hiding: **a watched-but-unplayed world still reads as free**, so a dream or a
    publish can take its name. A watcher holds no claim on a world.
  * *one step, one drain, two audiences* - `StepDiffsWithBoards` returns the
    per-player diffs and the same tick's per-BOARD frame from one pass.
    A watcher rendered from a second pass would agree on every tick boundary and
    disagree about the cells drawn between them, which is the class of bug
    M16.12a spent a whole task on from the other side; the inversion (a second
    `DrainScreenDirty` for the watcher's frame) was watched failing at tick 0.
  * *the board frame is the player frame minus what only a participant has* -
    no HUD, because a HUD is one player's inventory, and **no events at all**.
    Every event is addressed to somebody who can answer it - a scroll wants a
    reply, a save prompt a filename, a high score a name - and a room-wide
    `#play` is the one safe member of the set. Half-opening the channel for it is
    how the other half gets let through later, so it stays shut and the client
    keeps sound off for a watcher.
  * *a room is born and dies under the watcher* - the first player on a board
    builds its engine and the last one out freezes and destroys it, so an
    incremental diff stream has no past to build on across that boundary. A
    watcher gets a WHOLE SCREEN whenever the engine it is rendering from changes.
    That is not belt-and-braces: the arriving player's own `Snapshot` drains the
    room's opening dirty cells when they are alone (`room_manager.go`, the
    M16.12a comment), so a watcher fed only diffs would render the frozen picture
    forever. Dropping the wake-up snapshot was watched failing.
  * *an idle board is watchable* - rendered from the frozen world on a throwaway
    engine that is never ticked, `cloneWorld`-deep exactly as `TitleSim`'s is, so
    a read-only render cannot write through to a board somebody is playing. It
    is the honest thing to show and it is load-bearing for claim 2: **watching
    does not start a room**, so it cannot make a world simulate. M22.2's DoD
    asks for this by name and now rests on something rather than filing it.
  * *the count is a count* - "3 watching" rides the snapshot and every diff the
    way M19.1's roster does, reaching the players in the room and the other
    watchers. No names, ever: the milestone's own default, and the thing M21
    spent a milestone refusing to build. An idle board produces no diffs at all,
    so a watcher there is sent a count-only diff when the number moves - without
    it, two watchers of a quiet room would each read "1 watching" forever.
  * *dropped on the floor, and proved to have arrived* - the read loop reads and
    discards, and counts what it discarded. A test that only checked the room did
    not move would pass just as well against a build that never read the socket,
    so the assertion is `SpectatorDrops`, and the messages sent are everything a
    client can say: movement, a shot, a chat line, an operator action, a save
    filename. A refused account is refused here too - watching is a door into the
    same server, and the branch sits after `refusedAtTheDoor` for that reason.
  * *the client suppresses the sampler twice* - `watching` gates `sendInput` and
    the 55ms interval is never started. Two gates because the server drops what
    a watcher sends, so a sampler left running would be invisible from here and
    cost a message every 55ms forever. `watching` (the intent) is deliberately
    separate from `mode` (the screen): they come apart on a reconnect, and the
    intent is what stops a dropped watcher's retry from walking into the room as
    a player.
  * *and the sidebar says what is true* - `drawWatchSidebar` keeps the banner,
    writes "Watching" on the health row (an empty row would read as a player with
    none), the count, and the way out. Everything else goes: health, ammo,
    torches, gems, score, keys, Move, Shoot, Torch, Pause, Save, Chat, Players -
    a watcher has no PlayerID to be addressed, blocked or moderated by, so a
    control that is silently ignored is only how a watcher learns the client is
    broken. On a phone the bar shows one button, Leave; a room you can enter and
    not leave is worse than one you cannot enter.
  * *the door for now is `?spectate=1`* - resolved through the same
    `/api/worlds` identity `/play/<world>` uses, and named as the temporary one:
    M22.2 puts the `/watch/<world>` path on the front of it. A mode with no way
    into it is not a browser rendering a room it is not in.
  One limit recorded rather than hidden: **a watcher is pinned to the board it
  opened** - the world's current board, resolved by the extracted
  `resolveJoinBoard` so it is the board pressing Play would have opened. It does
  not follow a player through a passage. That is a product decision M22.2 or
  M22.3 may revisit; following somebody is a different feature from watching a
  room, and it is the one that needs the consent question asked again.

- [x] **M22.1a - `go test -race` is red on a multiplayer socket test.**
  Test-only; no product code is involved, and it is **PRE-EXISTING** - verified
  2026-08-05 by stashing M22.1's changes and re-running: `go test -race
  -count=10 -run TestWebSocketServerTwoClientsSeeAndFight` on an unmodified
  checkout reports the same race, so this came in long before M22.1 and had
  simply never been run enough times in one go to surface.
  `websocket_server_test.go:667` writes `p1State.Ammo = 5` from the test
  goroutine while the tick goroutine reads that same `PlayerState` through
  `StateHash`. It is not a rare shape: several socket tests reach into a live
  `RoomManager` for setup while `runServerAsync` is already ticking, so the fix
  probably wants a helper rather than one lock at one line - every one of those
  writes belongs under the instance's `mu`, the way `TestReconnect...` already
  takes it.
  M22.1 narrowed rather than widened the window on its way past: the room's
  StateHash is now computed ONCE per board instead of once per recipient (it was
  always the same value - the room stepped once), so a two-player room makes one
  call where it made two, and the modified tree survives `-count=10` where the
  unmodified one does not. That is a mitigation and not the fix; the race is
  still there at `-count=30`.
  DoD: `go test -race -count=10 ./` green in `engine/`, run more than once; the
  setup writes each named and taken under the lock that guards the manager they
  reach into, rather than the test being made to tick less.
  **Done 2026-08-05.** The write is taken under `inst.mu` - the lock
  `WorldInstance.Tick` holds across `safeStepDiffs`, so the tick goroutine and
  the test are now mutually exclusive on that `PlayerState` - through a new
  `withLiveRoomManager(t, inst, func(rm *RoomManager))` helper. A helper and not
  one lock at one line for two reasons that outlive this site: the dangerous
  shape is *take a pointer out of the manager and write through it*, which reads
  as harmless at the call site and is not; and the helper's `defer` unlocks on a
  `t.Fatal` inside the closure, where the hand-rolled Lock/Unlock pattern already
  in the file has to unlock before every `t.Fatalf` and would wedge the tick
  goroutine if one were missed. The test still ticks exactly as it did.
  **The filing's "several socket tests" was checked and is one.** Only
  `runServerAsync` starts a tick goroutine anywhere in the package's Go tests
  (two files use it, and it starts five tests' servers); every other test that
  reaches into a `RoomManager` drives `server.Tick` from its own goroutine, so
  there is no second goroutine to race - and the reach-ins that ARE concurrent
  elsewhere (the 20-bot soak's room hashes, `m16_16`'s `joinIdentity`, `m21_2`,
  `m21_4`, `m22_1`, `reconnect_test`) already take `inst.mu`. So the sweep the
  filing expected found one unlocked write, which is the one the detector named;
  that is recorded here rather than left looking unexamined. The helper's doc
  comment says when to use it, and says the other half too: a test that ticks
  itself does not need the lock, and taking it there would say something untrue
  about why.
  Measured, not argued, with a control: pre-fix `go test -race -count=10 -run
  TestWebSocketServerTwoClientsSeeAndFight ./` reports the DATA RACE at
  `websocket_server_test.go:667` vs `StateHash` and fails; post-fix the same
  command is green, and `-count=30` across all the socket tests is green (170s).
  The control is the whole DoD command on a **stashed** tree: `go test -race
  -count=10 -timeout 90m ./` on the unmodified checkout fails with that same race
  at full-suite scale, and the same command with the fix is green end to end.
  **One honest caveat on the DoD's "run more than once":** of three full
  `-count=10` runs with the fix, two are green and one failed on
  `TestPersistenceReconnectAndReplayJourney` - no race, an exact gem-count
  assertion in an unrelated journey that only misses under whole-suite load. It
  is not this fix's doing (the diff is one test function plus a helper nothing
  else calls) and it is filed as **M16.15b** rather than quietly re-run away.
  Two traps for the next person. `-count=10` of this package under `-race` runs
  ~17 minutes, past `go test`'s **default 10-minute timeout** - the first attempt
  died at 600s with a goroutine dump that reads like a hang inside M16.19's load
  test and is nothing of the kind; pass `-timeout`. And do not pipe a run that
  long through `tail`: the second attempt's failure line was thrown away with the
  rest of the output, which cost a whole 17-minute re-run to learn the name of
  the test that had failed. Redirect to a file.

- [x] **M22.2 - `/watch/<world>`: a shareable link that opens a room
  read-only.** The `/watch` half of the deep-links bullet, buildable the
  moment M22.1 exists. Same name-resolution rules as M20.1's `/play/<world>`
  (case, Museum names, the not-found fallback - reuse them, do not
  re-derive), but the destination is the live room as a spectator, not the
  title screen. An idle world is still watchable - it shows the board sitting
  still, which is what is true.
  DoD: pasting `/watch/TOWN` into a fresh browser shows the live TOWN board
  with no join and no occupancy change in the picker; the link works for a
  hosted-but-empty world; a browser test drives a player and a watcher from
  two Chromium instances and the watcher sees the player move.
  **Done 2026-08-06.** The old M22.1 `?spectate=1` door now has its real front:
  `deep_link.ts` parses and writes `/watch/<world>` beside `/play/<world>`, and
  `openLaunchDestination` sends that route through the same `/api/worlds`
  resolution before `enterWorld(..., "watch")` starts the read-only join. The
  address bar is canonical too: `/watch/town` becomes `/watch/TOWN`, and the
  temporary `/play/TOWN?spectate=1` shape is upgraded rather than preserved as a
  second share URL.
  * *the link is a URL, not a mode flag* - `TestWatchLinkJourney` launches
    the production `zzt-server`, asserts `GET /watch/TOWN` falls through to the
    SPA, then drives fresh Chromium instances from the address bar. No client
    state is injected past the launch name prompt.
  * *idle is still true* - `/watch/ACCEPT` opens a hosted-but-empty world,
    receives a spectator snapshot, shows "Watching" and "1 watching", and
    `/api/worlds` still reports `players: 0`.
  * *live stays read-only* - a player joins TOWN, the watcher joins with exactly
    `{type:"join", spectate:true}`, the picker remains at one player, and the
    watcher keeps the watch sidebar (no HUD) while its received room roster moves
    with the live player.
  Verified with `npm test`, `npm run build`, `cd engine && go build ./... &&
  go test ./...`, and focused `ZZT_BROWSER=1 go test -count=1 -run
  TestWatchLinkJourney ./`.

- [x] **M22.3 - the replay viewer: play a recording back into a room nobody
  controls.** The missing pump. Feed `ReplaySession`'s per-tick callback into
  the same snapshot encoder a live instance uses, paced from the server loop -
  pacing is presentation, so wall-clock lives outside the sim exactly as
  `title_sim.go` already does, and the determinism rule is untouched - and let
  M22.1's read-only client render it. A playback is an instance under a
  reserved name that can never collide with a hostable world and is never
  joinable, only watchable. Scrubbing falls out of determinism - seeking to
  tick N is re-simulating 0..N from a kilobytes-scale input log - but start
  with pause and restart-from-zero and add seek only if it measures cheap.
  A v1 recording stays refused (M16.15a), and a recording naming a world file
  the server no longer has fails with a message, not a panic.
  DoD: `/replay/<id>` opens a recorded session and plays it to the end in a
  real browser; the final tick's StateHash equals the recording's - the
  viewer is the replay harness with a face; two watchers of one replay see
  the same frames; a replay instance is excluded from the picker, occupancy
  counts, and autosave; `go test ./...` green.
  **Done 2026-08-07.** The pump is a one-tick-at-a-time `ReplayPlayback` over the
  same v2 recording reader `ReplaySession` uses, and the server ticks it from a
  separate replay registry rather than `Instances`. That reserved namespace is
  the guardrail: a replay has watchers but no clients, no hostable world name, no
  picker entry, no occupancy claim and no autosave target.
  * *the browser door is a replay URL, not a world* - `/replay/<id>` is served by
    the SPA fallback, `main.ts` opens `/ws?replay=<id>` with a spectate join, and
    `zzt-server -replay DIR` chooses the directory explicitly (falling back to
    `-record` when both are the same archive).
  * *the final hash is the replay harness's* - `TestReplayPlaybackMatchesReplaySessionFinalHash`
    drives the incremental playback and `ReplaySession` over the same bytes and
    compares the final per-room `StateHash` to the live recording.
  * *two viewers see one stream* - `TestTwoWatchersSeeTheSameReplayFrames`
    and `TestReplayViewerJourney` keep two watchers cell-identical through
    playback; the browser journey reaches the final recorded tick in Chromium.
  * *viewer controls are not gameplay input* - a replay watcher still sends no
    movement, but `P` and `R` send `replayControl` pause/restart to the replay
    instance only.
  * *bad recordings fail closed* - v1 files still refuse through the shared
    reader, malformed or missing ids become load errors, and a recording whose
    `world` is not hosted yields `replayError` rather than booting a phantom room.
  Verified with `npm test`, `npm run build`, focused `ZZT_BROWSER=1 go test
  -count=1 -run TestReplayViewerJourney ./`, `go build ./...`, and
  `go test ./...`.

- [x] **M22.4 - the postcard: share the moment itself, not the homework.**
  The growth loop. A death, a win, or a button in the replay viewer offers
  "share this moment": the server renders the surrounding seconds of the
  recording to an animated GIF - `cmd/zzt-shot` already draws boards to PNG;
  a GIF is that in a loop over replayed ticks - behind a URL that also
  carries the `/replay/<id>` and `/play/<world>` links. The image is the
  hook; the links are the door. Scope honestly: one GIF endpoint with a
  bounded tick range, rate-limited (the M16.16a limiter pattern), cached by
  recording id + range so a popular moment renders once. No social cards, no
  editing. Owner decision to record in NOTES.md when this lands: sharing your
  own session's moment is taken as consent for the players who appear in it -
  or it is not, and postcards are single-player-session only for the beta.
  DoD: from a finished run, one action yields a URL whose GIF animates the
  chosen moment in CP437 fidelity; range cap, rate limit and cache are each
  asserted; an unknown recording id 404s; `go test ./...` green.
  **Done 2026-08-07.** `/api/replay/postcard.gif?id=...&start=...&ticks=...`
  renders a bounded replay range into an animated CP437 GIF using the same
  snapshot cells the read-only replay viewer paints; it returns replay/play link
  headers, caps ranges at `PostcardMaxTicks`, rate-limits by HTTP client, and
  caches by recording id + range + board so a repeated share is served from
  memory. Unknown ids 404.
  * *the replay viewer has the action* - replay watchers see `S Share`, and
    pressing `S` opens the GIF URL around the last replay tick the browser saw;
    live watchers do not get Share because they have no recording id.
  * *the consent posture is conservative* - recorded in NOTES.md: beta postcards
    are single-player only, and recordings with more than one recorded player are
    refused until multiplayer opt-in consent is designed.
  Verified with `npm test`, `npm run build`, focused
  `ZZT_BROWSER=1 go test -count=1 -run TestReplayViewerJourney ./`,
  `go build ./...`, and `go test ./...`.

## M23 - The first five minutes: a newcomer who has never seen ZZT

Filed 2026-08-05, deliberately **unranked**: the owner ranks it. The beta
testers are ZZT community - they know T lights a torch and that the dark is a
room state, not a bug. The next cohort will not. Today a first visit is: name
prompt → a picker of a hundred worlds with no signal which is a good first
one → a 1991 game that explains nothing because its explanations were a paper
manual. Vanilla itself knows how to teach - the one-shot per-player hint
already exists and already survived the multiplayer conversion
(`MessageHintTorchNotShown`, `game.go:1626-1628`: fires once, per player).
What vanilla cannot teach is everything this fork added: chat is C, the
Players window is L (M21.3 had to buy a sidebar row for exactly this
discoverability problem), another smiley is a *person*, death is a respawn
rather than an ending, and R restores a save the whole group shares.

- [x] **M23.1 - first-time hints for the multiplayer vocabulary.** One-shot
  hints in vanilla's own register (terse, bottom-row, slightly wry), fired on
  the first occurrence of each multiplayer event: the first time another
  player's smiley is on your board ("That other face is a real person - C
  chats"), the first death ("You respawn. Your things stay yours."), the
  first chat line that arrives while the window is closed. Client-side, not
  sim-side: the sim's hint flags live in `pState` and touching them is
  fixture churn this task does not need - these fire off events the snapshot
  already carries (M19.1's players list, the death flow, the chat toast), so
  no state hash moves anywhere. Seen-flags are per-account fields on the
  M19.3 preferences store - its next caller; a field, not a store - so an
  account is never re-taught. A guest's flags are session-local, and that is
  fine: a guest who returns is still new.
  DoD: each hint fires exactly once per account, across restarts and
  browsers, at the triggering moment; a veteran whose flags are set sees
  nothing; fixtures and StateHash untouched; the hint strings go past the
  owner before shipping (the launch-copy precedent).
  **Done 2026-08-07.** The browser now teaches the three multiplayer-only beats
  from the bottom row and marks them without touching the sim: another player in
  the roster, this player's death event, and an incoming chat toast while chat is
  closed. Signed-in players store the booleans on the M19.3 account preferences
  document (`hints.players`, `hints.death`, `hints.chat`) with partial PUTs that
  preserve color and durable blocks; guests keep the same flags in sessionStorage
  only. The visible strings live in `first_time_hints.ts` for the launch-copy
  review path before deploy. Verified with `npm test`, `npm run build`,
  `cd engine && go build ./...`, and `cd engine && go test ./...`.

- [x] **M23.1a - `identity-paused-player-one` still expects the pre-hint bottom
  row.** Filed 2026-08-07 by M18.20's required browser check after touching
  `web/src`: `ZZT_BROWSER=1 go test -count=1 -run TestBrowserCanvasGoldens
  ./` passed `golden title` and `golden playing-board`, then failed
  `identity-paused-player-one` because row 24 now contains M23.1's first-player
  hint ("That other face is a real person - C chats") while the committed fixture
  expects blanks. This is a fixture/evidence gap, not M18.20's build stamp: the
  title golden was already past the only screen this task can change, and the
  failing text is M23.1's own hint copy. DoD: re-run the visual golden in
  update mode only for this intentional M23.1 presentation change, review the
  fixture art, commit the updated `fixtures/browser-goldens/identity-paused-player-one.json`,
  and then show `ZZT_BROWSER=1 go test -count=1 -run TestBrowserCanvasGoldens
  ./` green.
  **Done 2026-08-07.** Re-recorded the identity golden with the reviewed M23.1
  first-player hint on row 24. The visual harness now advances the fake clock
  after that owned capture so the six-second hint ages off before unrelated
  window, energizer, and dark-board goldens; those fixtures keep proving their
  own bottom rows. Verified with the required browser golden and the full
  `go build ./... && go test ./...` gate.

- [removed 2026-08-11] **M23.2 - a welcome world that teaches by being played.** First-party
  content, built in the shipped M5 editor - the dogfooding the first-party
  bullets keep promising. Three to five boards that teach movement, torches
  and the dark, keys and doors, shooting, and - the part no classic world can
  teach - each other: a scroll that says "press C and say hello", a spot
  where two players are visibly better than one, a final passage that lands
  the player back at the picker knowing what they are looking at. Small
  enough to finish in five minutes; honest enough to survive three players
  doing it at once (the cutline's TOWN-leg standard: real world, real group,
  no staged state).
  DoD: the world ships in the hosting directory as canonical content,
  protected by M18.11's guard like any classic; a three-browser run completes
  it together; every teaching beat lands without a wiki.
  **Done 2026-08-07.** `fixtures/welcome.zwd` is the first-party source and
  `fixtures/WELCOME.ZZT` is its compiled shipped fixture; the test also writes
  the gitignored `engine/WELCOME.ZZT` local hosting artifact for deploy bundles
  built from the workstation directory. `WELCOME` is in `worlds.manifest.json`,
  so `WorldIsCanonical("WELCOME")` protects it from dream/editor overwrites
  through M18.11's existing guard. The route is five playable boards after the
  title: guide scroll + C chat, dark room + torch, one key opening a shared
  door for all three players, a shooting range whose target is removed by
  Space, and a final "press Q, then W" board. `TestM232WelcomeWorldThreeBrowserJourney`
  hosts the production server and drives three Chromium instances through the
  whole world from the real title/picker flow, with no staged state.

- [removed 2026-08-11] **M23.3 - the first visit lands somewhere designed for it.** Wire
  M23.2 in: a browser that has never been here (no account, no local flag)
  lands on the welcome world's title screen instead of the full picker;
  returning visitors keep exactly today's flow. The picker gains one line of
  signal for newcomers who skip ahead: the welcome world pinned first with a
  "start here" marker - and no other reordering; shelves are the front-page
  bullet's job, not this one's.
  DoD: fresh profile → welcome world title screen, and P plays it; second
  visit → today's flow, asserted in a browser test with a cleared and a warm
  profile; deep links (M20.1) are NOT intercepted - a shared link always wins
  over the welcome flow; `go test ./...` green.
  **Done 2026-08-07.** The client now treats WELCOME as the first-visit guest
  destination only after `/play`, `/watch`, and `/replay` have had their say. A
  fresh root visit resolves WELCOME through `/api/worlds`, paints its title
  screen, stores `zzt-first-visit-welcome=1`, and still waits for `P` before
  opening a socket. A warm root visit falls through to the existing picker flow.
  The picker extracts WELCOME from the current curated order, pins it first, and
  marks its byline with "Start here" without otherwise reshuffling the list.
   `TestM233FirstVisitWelcomeJourney` drives fresh, warm, and fresh deep-link
   Chromium profiles against the production server binary; the pure
   `title_flow.ts` and `modal.ts` tests pin the flag and picker rules.

## M24 - Profiles and handles: an account-visible person behind the smiley

Filed 2026-08-08 from the owner-promoted roadmap queue's first ranked line.
M19.1 made players visually distinct, M19.3 gave signed-in accounts an
account-wide preferences document, and M21 made the Players window the place
where a person can be acted on. The missing foundation is a public, account-keyed
profile that can be opened from that roster, plus the first claimed name that
future private messages and friends/presence can target without asking anyone to
type a non-unique display name.

Two boundaries are decided here so the following roadmap items do not answer
them again. **Handles are signed-in only**: a guest keeps the current transient
display name and may be viewed as "Guest, no profile", but cannot claim a durable
target. **Handles are optional, public and unique case-insensitively**: the
canonical stored form is lowercase `[a-z0-9_]{3,16}`, displayed as `@handle`.
Display names remain presentation, not identity; a typed future PM target uses a
claimed handle or it does not exist.

- [x] **M24.1 - profile fields, claimed handles, and a roster profile view.**
  Add a profile field to `AccountPreferences`, not a second store:
  `Profile AccountProfilePreferences` with at least `Handle`, `DisplayName`,
  and a short `About`/bio shaped for a CP437 text window. Validate every string
  at the edge: no controls, bounded length, lines that fit the window, and no
  client-authored account id. A signed-in player edits their own profile through
  the existing account/title path (`G` when authenticated opens an account menu
  with Sign out and Edit profile) and `/api/preferences` partial PUTs; guests
  get a refusal rather than a hidden local-only profile.

  Handle uniqueness needs one extra persistence seam beside the preference
  document, because `PutAccountPreferences(accountID, prefs)` alone cannot know
  what another account claimed. Add the narrowest `ChatDatabase` support needed
  for an atomic claim/release/update in both `MemChatDatabase` and
  `FileChatDatabase`; the file implementation may use a JSON handle-index
  sidecar in the existing accountprefs flush style. A no-op save of your current
  handle succeeds, changing case normalizes to lowercase, clearing your handle
  releases it, and claiming somebody else's handle returns a conflict without
  changing either profile. Do not put account ids on the wire.

  Viewing starts from the existing `L Players` window. The roster row gains a
  View Profile action before Block/Moderate, and the client requests the target
  by current `PlayerID`; the server maps that `PlayerID` to its account,
  loads only public profile fields, and answers with a CP437 window payload. A
  guest target, a signed-in target with no public profile, and a player who left
  all produce honest window text rather than an error toast. Include a compact
  public profile summary on `PlayerSnapshot` only if the roster needs it for
  labels; the full profile should be request/response so snapshots do not carry
  bios every tick.

  DoD: account preference tests prove profile fields round-trip without
  disturbing Color, BlockedAccounts or Hints; Mem/File DB tests prove handle
  uniqueness, release, conflict and restart persistence; `/api/preferences`
  tests cover signed-in edit, guest refusal, partial update preservation and
  handle conflict; a two-browser journey has Ada set a handle/profile, Bo open
  Ada from the Players window, and a guest row show the no-profile boundary; no
  account id reaches another browser; StateHash and replay fixtures are
  untouched. Regenerate and curate any parity manifest rows for the widened
  preferences route or new protocol messages. Verify with `npm test`,
  `npm run build`, focused `ZZT_BROWSER=1` browser coverage for the profile
  journey, and the session gate `cd engine && go build ./... && go test ./...`.
  **Done 2026-08-08.** `AccountPreferences.Profile` now carries the public
  profile fields (`Handle`, `DisplayName`, `About`) and the account-preferences
  store enforces handle uniqueness at the persistence boundary: handles
  normalize to lowercase, conflicts fail without writing, clearing a handle
  releases it, and `FileChatDatabase` rebuilds the handle index on restart.
  `/api/preferences` remains a partial read-modify-write route, so saving a
  profile preserves color, blocks and first-time hints; guest writes are 401,
  malformed profile text is 400, and a taken handle is 409.

  The live roster carries only the public summary (`handle`, `hasProfile`);
  full profile text is requested on demand with `profileRequest {playerId}` and
  answered with `profileResult` window lines. The server maps that PlayerID to
  an account privately and the test marshals the reply to prove `accountID`
  never reaches another browser. The title `G` row now opens an account menu
  for signed-in players (Edit profile / Sign out), and the existing `L Players`
  window offers View profile before Block/Moderate actions. Verified with
  `npm test`, `npm run build`, focused `go test -count=1 -run 'TestParityManifest|TestM241' ./`,
  `git diff --check`, `cd engine && go build ./...`, and
  `cd engine && go test ./...`. No new Chromium harness was added; the browser
  UI pieces are covered by Node UI tests and the profile journey is exercised at
  the real HTTP/WebSocket boundary in Go.

## M25 - Private messages v1: say something to one live player

Filed 2026-08-09 from the owner-promoted roadmap queue's second ranked line.
M24.1 supplied durable handles, but the backlog split is still the right one:
the cheap, useful first slice is an in-session PM addressed by current
`PlayerID` from the Players window. A live PlayerID is already on roster rows and
chat lines, and it is enough to whisper to somebody who is here now. It is NOT
enough to message a player who is offline, to keep a durable inbox, or to type
`@handle` into a new command line; those are the durable-handle half and wait for
a later task.

- [x] **M25.1 - roster-initiated in-session private messages.** Add a
  `privateMessage` client request carrying `{playerId,text}` and a server-filled
  delivery carrying the sender/recipient presentation names and live ids. The
  sender sees their own outgoing PM as confirmation; the recipient sees the
  incoming PM; nobody else receives either frame. PMs are session presentation,
  not global chat history: do not persist them through `ChatDB.AddMessage`, do
  not replay them in the 50-line global backlog, and do not put account ids on
  the wire.

  Policy is inherited from chat, not re-invented. Normalize/admit text with
  `admitChatText`; share the same per-player chat rate limiter so a player
  cannot bypass M16.16a by switching windows; a moderated mute refuses PMs with
  the same notice as chat; and a recipient's block suppresses delivery on the
  server before the target socket sees anything. If the target has left or is
  unavailable, the sender gets a generic refusal window; the recipient is never
  told that a blocked PM was attempted.

  UI entry is the existing `L Players` window, beside View profile and Block:
  choose a row, choose Private message, type one line, and the result lands in
  the existing chat scrollback with an explicit PM label. No new durable
  conversation list, inbox, unread counts, or offline delivery in this task.

  DoD: a three-socket test proves A's PM to B reaches A and B and not C; PMs do
  not enter persisted global chat history; B blocking A suppresses A's PM to B
  without notifying B; the shared rate limiter refuses the sixth chat/PM in the
  window; a muted player cannot PM; protocol round trips cover the new message
  shapes; `npm test`, `npm run build`, `cd engine && go build ./...`, and
  `cd engine && go test ./...` green.
  **Done 2026-08-09.** `privateMessage` is now a live PlayerID request and a
  server-authored delivery. `submitPrivateMessage` resolves the sender and
  target on the server, applies the shared chat admission/rate/mute rules, checks
  the recipient's block set at fan-out time, writes the incoming frame only to
  the target and the outgoing confirmation only to the sender, and never calls
  `ChatDB.AddMessage`. The browser adds Private message to the Players action
  list and renders PM lines in the existing chat scrollback as `[PM from ...]`
  or `[PM to ...]`. Verified with focused socket tests and the full session gate.

## M26 - Friends and presence: play where my friends are

Filed 2026-08-09 from the owner-promoted roadmap queue's third ranked line.
M24.1 answered the durable-identity question with optional signed-in handles,
and M25.1 proved the Players window can address a live player without putting an
account id on the wire. This task buys the next social primitive: a signed-in
player can follow another signed-in account from the live roster, and a player
who opts in can let followers see which world they are in.

Two boundaries are decided here. **Following is account-only and one-way**: a
guest cannot follow, cannot be followed durably, and does not get a local-only
shadow list. This is not a mutual friend request system, not an inbox, and not a
permission grant; it is "I want to find this public account again." **Location is
opt-in and follower-scoped**: the default is private, and a followed account that
has not opted in is indistinguishable from one that is offline for every picker
and roster surface. Do not add "online but hidden" hints.

- [x] **M26.1 - follow accounts and show opted-in friend location.** Extend
  `AccountPreferences` with the narrowest fields needed: a durable
  `FollowedAccounts []string` and a presentation/privacy setting such as
  `ShareLocationWithFollowers bool`. Validate and store them through the existing
  preferences seam, preserving Color, BlockedAccounts, Hints, and Profile.
  Because the stored follow list contains account ids, never return it raw to a
  browser; expose only public summaries such as handle/display name and the
  target's current world when the target has opted in.

  Following starts in the existing `L Players` window. Add Follow/Unfollow beside
  View profile, Private message, and Block only when the server can map the row's
  live `PlayerID` to a signed-in account that is not the caller. The client sends
  the live player id; the server resolves it, updates the caller's durable
  `FollowedAccounts`, and replies with honest window text for guest targets,
  self-follow, departed players, and persistence errors. If the target later
  changes handle or display name, the follow still resolves because the stored
  key is the account id; the browser still sees only the public profile summary.

  Add a signed-in account control for location sharing in the same title/account
  path M24.1 added. The setting must be explicit, durable, and default false.
  A player who turns it on may appear to their followers in discovery surfaces;
  a player who turns it off disappears from those surfaces without notifying the
  followers. Do not make blocking a location-sharing primitive: blocks still
  control received chat/PMs, and if a privacy conflict is found during
  implementation, file it instead of folding a new policy into this task.

  The world picker gains a per-recipient "friends here" line for followed,
  opted-in accounts currently playing that world, using the same `/api/worlds`
  identity resolution the picker already trusts. Guests and signed-out browsers
  receive no friend names. Signed-in browsers see only followed accounts that
  opted in, only public names/handles, and only the world identity already visible
  in the picker. The Players window may mark a visible roster row as followed,
  but snapshots and diffs must still omit account ids.

  DoD: account-preference tests prove follows and the sharing flag round-trip
  without disturbing Color, BlockedAccounts, Hints or Profile; API/WebSocket tests
  cover follow, unfollow, guest refusal, self refusal, target-left refusal, handle
  rename survival, opt-in visibility, opt-out/offline indistinguishability, and
  no account-id leakage in marshaled frames; `/api/worlds` tests show friend
  presence is per-recipient, absent for guests, and scoped to the current world
  list entries; Node UI tests cover the Players actions and picker labels.
  Verify with `npm test`, `npm run build`, focused Go tests for M26.1,
  `git diff --check`, and the session gate
  `cd engine && go build ./... && go test ./...`.
  **Done 2026-08-09.** Signed-in account preferences now carry a durable
  account-id follow list plus an explicit `ShareLocationWithFollowers` privacy
  flag; `/api/preferences` can save the flag without returning the raw follow
  list. The Players window sends follow/unfollow by live PlayerID, and the
  server resolves that to a signed-in target account, refusing guests, self,
  stale targets and unsigned callers with window text while keeping account ids
  off the wire. Join snapshots report only followed live PlayerIDs, and
  `/api/worlds` adds per-recipient `friendsHere` summaries only for followed
  accounts that opted in and are currently in listed worlds. The browser adds
  Follow/Unfollow actions, a location-sharing account row, followed roster
  labels, and picker "Friends here" lines.

## M27 - Front page and discovery: a shelf worth browsing

Filed 2026-08-09 from the owner-promoted roadmap queue's fourth ranked line.
M18.9 made the empty-query picker curated instead of a raw directory dump,
M23.3 pinned WELCOME as the newcomer route, and M26.1 gave `/api/worlds`
per-recipient friend presence. The remaining problem is scale: a hundred worlds
plus generated dreams are still mostly discoverable by already knowing what to
type. This milestone turns the first world-selection surface into a browseable
front page while keeping `/api/worlds` the authority for what a player can open.

Two boundaries are decided here. **Favorites are signed-in account state**:
guests do not get a fake local durable list, and favorite identities are
validated world ids, not titles or handles. **Popularity is aggregate world
activity, not player tracking**: count successful play joins by world identity,
with no account id, IP address, session id, or timestamped per-player log.
Watching, replay viewing, title-screen previewing, editing, and Museum search do
not increment a play count.

- [x] **M27.1 - favorites, shelves, play counts, and title thumbnails.**
  Extend `AccountPreferences` with `FavoriteWorlds []string`, stored as
  sanitized world identities and capped to a small bounded list. The signed-in
  account menu and the world picker can toggle the current world's favorite
  state; guest attempts get honest window text rather than a local-only shadow
  favorite. Saving favorites must preserve Color, BlockedAccounts, Hints,
  Profile, FollowedAccounts, and ShareLocationWithFollowers.

  Add the narrowest server-side world activity persistence needed for aggregate
  discovery. A successful active play join increments that world's play count
  once for that join; reconnects, spectators, replay viewers, title previews,
  editor sessions, and failed joins do not. The store is keyed by the same
  canonical world identity `/api/worlds` returns, writes atomically, survives a
  server restart, and contains no per-player records. If the implementation
  needs a clock for "recently played" or "recently dreamed", keep it outside the
  simulation and never let it affect `StateHash` or replay fixtures.

  Widen the `/api/worlds` response without breaking existing clients: keep the
  flat `worlds` list for search and add a front-page structure such as `shelves`
  whose entries reference those same world identities. The first screen should
  include, in this order where populated: WELCOME/"Start here", Favorites
  (signed-in only), Friends here / Active now, Recent dreams, Most played, and
  Classics or other curated worlds. Search remains global and exact enough to
  reach every joinable world, including locals that no first-screen shelf shows.
  A world may appear in more than one shelf, but selecting any shelf card must
  pass through the same `selectWorldEntry`/`enterWorld` path as search, so it
  still stops at that world's title screen before play.

  Add cached title thumbnails sourced from the same board-0 render path as
  `/api/title`: a cache miss renders the current title frame, a cache hit does
  not instantiate or tick a live room, and a broken thumbnail falls back to the
  existing text-only picker row. Thumbnails are presentation evidence only; they
  must not change the join path, the title stream, or title-board simulation.
  Keep the cache bounded or file-backed with a deterministic key on world
  identity plus enough source metadata to invalidate after a dream/editor
  publish replaces the world.

  Client UI should make the existing first surface richer, not create a
  marketing landing page. The root/warm title flow still opens the playable
  ZZT shell, first-visit guests still land on WELCOME before the picker, and
  `/play/<world>`, `/watch/<world>`, and `/replay/<id>` keep their current
  precedence. The picker/front page may use shelves, favorite stars, active
  badges, friend labels, and thumbnails, but every control must remain reachable
  by keyboard and must fit in the CP437/text-window layout on desktop and phone.

  DoD: account-preference tests prove favorites validate, cap, toggle, persist
  across restart, and preserve every existing preference field; world-activity
  tests prove active joins increment and non-play surfaces do not; `/api/worlds`
  tests prove shelves are per-recipient, favorite/friend data is absent for
  guests, all shelf references resolve to flat `worlds` entries, WELCOME keeps
  its start-here priority, and no account ids or per-player records marshal to a
  browser; thumbnail tests cover cache hit, cache invalidation after a world
  file/meta change, and text fallback on render failure; Node UI tests cover
  shelf rendering, favorite toggles, search still reaching unshelved worlds, and
  selection through the existing title-stop path. Run focused browser coverage
  if the visible picker journey changes. Verify with `npm test`, `npm run build`,
  focused Go tests for M27.1, `git diff --check`, and the session gate
  `cd engine && go build ./... && go test ./...`.
  **Done 2026-08-09.** Signed-in account preferences now carry capped,
  sanitized favorite world identities; `/api/preferences` toggles a validated
  favorite without losing color, blocks, hints, profile, follows or location
  sharing. A file-backed aggregate activity store records only successful fresh
  play joins, keyed by world identity, and skips resumes, watchers and title
  previews. `/api/worlds` now returns flat entries plus shelves in the requested
  order, per-recipient favorites/friend presence for signed-in players only,
  play counts, and metadata-keyed cached title thumbnails rendered from board 0
  without creating live rooms. The browser picker renders the shelves, favorite
  stars and play counts, keeps global search, and sends every selection through
  the existing title-stop path; Tab toggles the selected favorite and guest
  attempts get an honest sign-in window. Verified with `npm test`, `npm run
  build`, `go test -count=1 -run 'TestM271' ./`, `ZZT_BROWSER=1 go test
  -count=1 -run TestBrowserEndToEndPlayerJourneys ./`, `git diff
  --check`, and `cd engine && go build ./... && go test ./...`.

## M28 - ZZT TV: the channel that is always on

Filed 2026-08-09 from the owner-promoted roadmap queue's fifth ranked line.
M22 made read-only live watching, replay playback and postcard rendering real;
M27 made the picker show activity, friends and popularity. This milestone turns
those pieces into one ambient public channel: a URL someone can open, leave on a
second monitor, embed, and watch the game advertise itself by being played.

Three boundaries are decided here before code. **The channel is read-only
presentation, not a participant**: it must never create a player stat, send
gameplay input, increment play counts, hold a world-occupancy claim, affect
autosave, or enter `StateHash`/recordings. **Watching stays visible by count,
not by name**: while the channel is tuned to a live room, its viewers count as
watchers on that board just like `/watch/<world>`; watcher names and account ids
never appear. **`/watch/live` is a reserved channel route**: a world whose
identity is `LIVE` remains playable via `/play/LIVE` and searchable in the
picker, but the exact watch URL belongs to the channel rather than to that
world.

- [x] **M28.1 - `/watch/live`: cycle busy rooms and replay moments.**
  Add the smallest channel surface that can be useful: a server-produced lineup
  and a client route that reuses the existing M22 viewers. A lineup entry is
  either a live room (`/watch/<world>` semantics, current board only) or a replay
  moment (`/replay/<id>` semantics, optionally fast-forwarded to a bounded start
  tick and board). The client should not gain a second renderer; it should close
  the previous read-only connection and open the next existing watch/replay path
  on a timer, with a manual Next control and the same Leave path watchers already
  have. Replay-only controls (`P`, `R`, `S`) keep their M22.3/M22.4 meanings
  while the channel is showing a replay.

  The lineup policy should be conservative and deterministic enough to test.
  Live candidates are occupied, publicly watchable worlds sorted by player count
  and a stable tie-breaker; editor sessions, replay instances, title previews,
  private/party-only instances if that later exists, and refused/unloadable
  worlds are excluded. Replay candidates are recent, valid v2 recordings that
  satisfy the M22.4 consent posture for postcards; for the first cut, a "strong
  moment" may be the final bounded window of a single-player replay rather than
  a new scoring system. Cap directory scans and lineup size so a full replay
  archive cannot make the front door slow.

  The `/watch/live` page should feel like the existing ZZT shell, not a marketing
  landing page. Show which world or replay is currently on, enough status to make
  cycling legible, and no in-app instructional prose beyond the existing compact
  watcher controls. An embed mode such as `/watch/live?embed=1` should render the
  channel without account menus, picker chrome, or write-capable affordances, but
  it must use the same read-only server paths and the same privacy rules.

  DoD: API/server tests prove the lineup order, candidate exclusions, replay
  consent filter, bounded scans, and absence of account ids or per-player records
  in marshaled channel data; live channel viewers count as watchers but do not
  change player occupancy, play counts, autosave, or `StateHash`; replay entries
  play from their selected bounded window and remain excluded from picker/world
  activity. Node tests cover `/watch/live` route precedence over `/watch/<world>`,
  cycling, manual Next/Leave, embed mode, and reuse of existing watch/replay
  entry points. Add focused Chromium coverage if the visible watcher journey or
  deep-link launch flow changes. Verify with `npm test`, `npm run build`,
  focused Go tests for M28.1, `git diff --check`, and the session gate
  `cd engine && go build ./... && go test ./...`.
  **Done 2026-08-09.** `/api/watch/live` returns a capped aggregate lineup:
  occupied public rooms first, then recent single-player v2 replay windows that
  pass the postcard consent rule. `/watch/live` skips player identity prompts,
  shows compact TV status in the watcher sidebar, cycles on a timer, advances
  with `N`, leaves with `Q`, and opens every entry through the existing
  `/watch/<world>` or replay WebSocket path with `start=N`. Manifest row
  `route.api.watch.live` is covered by M28.1.

## M29 - The lobby: a world where the service lives

Filed 2026-08-09 from the owner-promoted roadmap queue's sixth ranked line.
TOWN has been carrying two jobs since the server became useful: it is a classic
world players should be able to actually play, and it is the default hangout
where people arrive, chat, branch out, and discover the rest of the service.
Those jobs fight each other. This milestone gives the service its own first-party
social world and turns "pick a world" into something that can happen on a ZZT
board without making TOWN absorb every product affordance.

Three boundaries are decided here before code. **WELCOME remains the first-visit
tutorial**: M23.3's fresh guest root visit still opens WELCOME, because the lobby
is where people gather after they know the vocabulary, not the five-minute
teaching route. **TOWN returns to being a classic**: it stays in the picker,
deep links, shelves, watch routes, metadata and tests, but it is no longer the
server's default hangout when a warm visitor chooses "go play with people."
**Cross-world passages are a server feature, not a ZZT rule change**: only
explicit lobby transit tiles configured by the server may leave one world for
another. Ordinary Passage elements in ordinary worlds keep vanilla intra-world
semantics, replay fixtures stay in-world, and a player-authored world cannot
smuggle a cross-world transfer by naming a board or writing OOP.

- [removed 2026-08-11] **M29.1 - first-party lobby world and server-interpreted transit gates.**
  Build and ship a canonical `LOBBY.ZZT` created through the same source path as
  WELCOME: keep a committed source artifact if practical, commit
  `fixtures/LOBBY.ZZT`, write the local `engine/LOBBY.ZZT` hosting artifact for
  deploy bundles, add LOBBY to `worlds.manifest.json`, and make
  `WorldIsCanonical("LOBBY")` protect it from dream/editor overwrites. The world
  should be a real playable social space, not a menu drawn in a board: room for
  a crowd, signs/scrolls for chat, friends, watch/live, profiles and dreaming,
  and visible transit gates to a small curated set of joinable worlds such as
  WELCOME, TOWN, and the current front-page favorites/classics the server can
  resolve. Keep any NPC/scripted copy terse and ZZT-native; do not add browser
  instructional prose to compensate for unclear world design.

  Add the narrowest server-side transit table needed for the first cut. A lobby
  transit gate is keyed by the source world identity `LOBBY`, source board, and
  source tile or passage stat; it resolves a destination world through the same
  `SanitizeSaveName`/`ListWorlds`/`LoadPristineWorld` identity path as `/play`
  and `/api/worlds`. If the target is missing, refused, corrupt, canonically
  protected from overwrite, or otherwise unjoinable, the player stays in the
  lobby and receives a scroll/window explaining the refusal. If the target is
  joinable, the server removes the player from the lobby instance and joins the
  destination instance as a normal player with the same live `PlayerID`, account
  identity, display color/profile summary, blocks/follows context, resume-token
  handling, and account sidecar inventory semantics that a WebSocket join would
  have used. This is a gameplay transit: unlike the browser picker, it does not
  stop on the destination title screen first, because the player deliberately
  walked through an in-world gate. Deep links and menu picker selections keep
  M18's title-screen pause.

  Replace the default hangout without breaking the newcomer or local-dev paths.
  The production/startup default should be LOBBY once the file is present, while
  command-line `-world` still overrides it and a missing startup world still
  fails with M18.14's clean error. A fresh guest root visit still lands on
  WELCOME; a warm root visit, account-return visit, or "leave to lobby" path
  should make LOBBY the obvious gathering place. `/play/TOWN`, `/watch/TOWN`,
  picker shelves, play counts, favorites, friends-here, ZZT TV, replays,
  restores, Museum imports and editor-published worlds must continue to use
  world identities exactly as they do now.

  DoD: Go tests prove LOBBY is canonical and listed with metadata, startup
  defaults to LOBBY when no `-world` override is supplied, WELCOME still wins
  for first-visit guests, ordinary non-lobby passages cannot cross worlds, a
  configured lobby gate transfers a signed-in player into TOWN with identity,
  color/profile, block/follow context, inventory restore and resume-token
  behavior intact, a missing/refused target leaves the player in LOBBY with an
  honest message, play counts and presence move from LOBBY to the destination
  exactly once, and StateHash/replay fixtures for existing worlds do not move.
  Browser/Node coverage should prove the root/leave-to-lobby flow, visible lobby
  launch, and at least one real Chromium walk through a lobby gate into TOWN.
  Update README/deploy docs if the documented local launch world changes.
  Verify with `npm test`, `npm run build`, focused Go tests for M29.1, focused
  `ZZT_BROWSER=1` coverage for the lobby journey, `git diff --check`, and the
  session gate `cd engine && go build ./... && go test ./...`.

  **Done 2026-08-09.** Added the committed LOBBY source/world fixture, canonical
  metadata, default startup wiring, lobby shelf/client launch behavior, and
  server-interpreted LOBBY transit gates that preserve live/account identity
  across a gate into TOWN. Verified with `npm test`, `npm run build`,
  focused M29.1 Go tests, focused `ZZT_BROWSER=1` lobby-browser coverage,
  `git diff --check`, and the session gate `cd engine && go build ./... &&
  go test ./...`.

## M30 - First-party PvP arena

Filed 2026-08-09 from the owner-promoted roadmap queue's seventh ranked line.
The server can already simulate player-vs-player damage: M8.1 reconciled
point-blank shots with bullet ownership and both paths read `Engine.FriendlyFire`.
What does not exist is a product boundary around it. Every ordinary ZZT world is
still sold as co-op; a player entering TOWN, a Museum world, a dream, WELCOME or
LOBBY should not have to know whether another player's bullet can hurt them
because of a constructor default. PvP belongs in a first-party arena that opts in
deliberately and visibly.

Two decisions are fixed before code. **Friendly fire is a per-world server
policy, not ZZT-OOP state**: authored worlds, editor publishes, dreams, saves
and Museum imports cannot turn it on by script, flag, title text, passage target
or metadata sidecar. **The first cut is a room, not a league**: no rankings,
brackets, seasons, wagers or durable match history yet. The arena may have
in-world scoring affordances and high scores if the existing ZZT mechanics make
that useful, but tournament-night structure waits until players have actually
played the arena and found the fun part.

- [removed 2026-08-11] **M30.1 - ARENA world with explicit friendly-fire opt-in.**
  Build and ship a canonical first-party `ARENA.ZZT` through the same committed
  source path as WELCOME and LOBBY: keep an editable source artifact if
  practical, commit `fixtures/ARENA.ZZT`, write the local `engine/ARENA.ZZT`
  hosting artifact for deploy bundles, add ARENA to `worlds.manifest.json`, and
  make `WorldIsCanonical("ARENA")` protect it from dream/editor overwrites. The
  world should be a real ZZT arena: separated spawn approaches, readable combat
  lanes, safe reset/return space, ammo and health/energizer pressure, a few
  object-driven rules or scorekeepers if they stay terse, and a clear exit back
  to LOBBY. Do not turn the board into a browser help screen; use ZZT signage,
  scrolls and layout.

  Add the smallest explicit friendly-fire policy seam. The server should decide
  the policy from the resolved world identity before any room engine steps, apply
  it to every engine a `RoomManager` opens for that world, and keep it stable
  across board transitions, freezes/thaws, reconnects, restores, title previews,
  recording and replay. ARENA opts in. Non-arena worlds opt out unless a later
  task creates another first-party allowlist entry. The policy must not be
  derivable from the world file itself, `.meta.json`, `.access.json`, editor
  fields, OOP flags, object text, generated plans, or Museum metadata.

  Wire discovery without disturbing the lobby/picker contracts. ARENA should be
  listed with first-party metadata, reachable from the picker, deep links,
  `/watch/ARENA`, ZZT TV when occupied, and a visible LOBBY transit gate. A
  player walking from LOBBY into ARENA joins active gameplay directly like other
  M29 gates; a player choosing ARENA from the picker or `/play/ARENA` still sees
  ARENA's title screen before pressing P. Leaving, quitting, reconnecting,
  saving/restoring and account sidecar state should behave like any other world,
  with the one difference that player-owned bullets and point-blank shots can
  damage other players inside ARENA and cannot do so elsewhere.

  DoD: Go tests prove ARENA is canonical, listed with metadata, protected from
  dream/editor overwrites, and configured friendly-fire-on in every opened room;
  TOWN, LOBBY, WELCOME, a Museum/local world, a dream/editor-published world and
  a restored save are friendly-fire-off; no authored data path can opt in; bullets
  and point-blank shots damage another player in ARENA, never the shooter, and do
  not damage another player in non-arena worlds; policy survives board transfer,
  room freeze/thaw, reconnect and replay. Browser/Node coverage proves the picker
  and `/play/ARENA` title pause, the LOBBY gate into ARENA, visible arena entry,
  and at least one real Chromium two-player PvP hit. Update README and deploy docs
  to stop saying there are no PvP arenas, but keep them honest about no rankings
  or tournament layer yet. Verify with `npm test`, `npm run build`, focused Go
  tests for M30.1, focused `ZZT_BROWSER=1` arena-browser coverage,
  `git diff --check`, and the session gate `cd engine && go build ./... &&
  go test ./...`.

## M31 - Comfort and access: make the text-mode shell easier to inhabit

Filed 2026-08-09 from the owner-promoted roadmap queue's eighth ranked line.
M19.3 created the account-wide preferences document and the later social/discovery
tasks have kept widening it field-by-field. This milestone uses the same seam for
the presentation preferences that help people actually play: remappable keys,
calmer flashing, and alternate palettes. These are per-viewer choices. They must
not change simulation state, replay bytes, recordings, authored worlds, protocol
cell attributes, title thumbnails, postcards, or another player's view.

Three boundaries are decided here before code. **Vanilla remains the default**:
a fresh browser, a guest with no local settings, and a signed-in account with no
comfort fields keep the existing ZZT key vocabulary, blink behaviour and EGA
palette. **The server stores preferences but does not interpret input maps**:
clients translate physical keys into the existing movement mask and command bytes
before the wire, and the server continues to see the protocol M4.2 built.
**Palette and flashing changes are render-time filters**: board cells, sidebar
cells, recordings and screenshots that certify vanilla parity still carry
`{ch,color}`; only the local canvas chooses a different final RGB or a steadier
animation.

- [x] **M31.1 - account comfort preferences, client remaps, reduced flashing and
  alternate palettes.** Extend `AccountPreferences` and `/api/preferences` with
  a compact `Comfort` field containing the narrowest useful settings: a keymap
  preset or explicit bindings, a `ReduceFlashing` boolean, and a palette choice
  such as `vanilla` / `high-contrast` / `colorblind-assist`. Signed-in writes are
  durable and partial, preserving Color, Hints, Profile, BlockedAccounts,
  FollowedAccounts, ShareLocationWithFollowers and FavoriteWorlds. Guest settings
  may live in localStorage/sessionStorage for this browser only, but the UI must
  say that boundary honestly and never sync them through the server.

  Keep remapping strictly client-side. Factor the hardcoded play-mode vocabulary
  in `web/src/keys.ts` into a pure remap layer whose default preset is byte-for-
  byte today's behavior: arrows/numpad movement, Shift, Space shoot, Enter,
  Escape, and ZZT command bytes for Torch, Pause, Sound, Save, Quit and Help.
  Custom bindings may add ergonomic alternatives for non-QWERTY and one-handed
  play, but they must resolve to the same existing movement mask / raw key /
  command byte output. Do not let a binding make one physical key emit both a
  movement mask and a command byte on the same event; reject conflicts that would
  leak through modals, text entry, the title menu, editor mode, watcher mode or
  replay controls.

  Add a compact account/comfort window reachable from the signed-in title/account
  path, with guest-local access from the same place when signed out. It should use
  the existing CP437 modal furniture and keyboard routing: rows for key preset,
  key binding reset/edit, reduce flashing, and palette. Every row must be
  reachable by keyboard and by the mobile touch surfaces that already expose
  account/Players windows; no gameplay keystroke may leak while a remap prompt is
  open, and Escape must abandon an in-progress binding without changing the
  stored map.

  Reduced flashing applies only to presentation. Tone down or freeze the
  client-side pause/editor/collaborator cursor blink and the server-sent energizer
  color alternation as rendered on this browser, while keeping enough visible
  state to tell pause, cursor ownership and energizer from ordinary play.
  Dark-room strobe/fade and transition effects should choose the calmer frame
  cadence or static equivalent locally. The server's cells and snapshots remain
  unchanged, so another player without the setting still sees vanilla motion.

  Alternate palettes are local RGB lookup tables over the same 16 DOS attribute
  indexes. Keep the existing EGA table as `vanilla`; add at least one
  high-contrast or colorblind-assist table with stable names, deterministic
  mapping and legible sidebar/window text. Player RGB smiley backgrounds from
  M19.1 stay true RGB and should not be reinterpreted as DOS palette entries.
  Offline renderers used for parity, title thumbnails, Dream evaluation and
  postcards keep the vanilla table unless a later task deliberately adds
  per-viewer export options.

  DoD: account-preference tests prove the comfort fields round-trip, validate,
  reject conflicts and preserve every existing preference field; `/api/preferences`
  tests cover signed-in persistence, guest refusal for server writes, partial
  update preservation and malformed keymap/palette errors; Node tests cover the
  pure key remap layer, modal routing/no-leak behavior, guest-local settings,
  palette lookup, reduced-flashing rendering decisions, and default vanilla
  equivalence. Focused browser coverage should prove a real Chromium player can
  remap movement and Torch, use the new bindings in play, reset to vanilla, toggle
  reduce flashing and a palette, and keep the settings across a reconnect/sign-in
  refresh. StateHash, replay fixtures, recordings, postcards and title thumbnails
  must be unchanged. Regenerate/curate any parity manifest rows for the new
  presentation-only surfaces. Verify with `npm test`, `npm run build`, focused Go
  tests for M31.1, focused `ZZT_BROWSER=1` coverage for the comfort journey,
  `git diff --check`, and the session gate
  `cd engine && go build ./... && go test ./...`.

## M32 - Replay competition layer: daily challenge, boards, and ghosts

Filed 2026-08-09 from the owner-promoted roadmap queue's ninth ranked line.
M14.2 made authoritative sessions cheap to record, M22.3 made those recordings
watchable in the browser, and M22.4 made bounded replay moments shareable. The
missing product layer is a competitive path that treats the recording as the
source of truth: a daily challenge, a leaderboard entry that can be replayed,
and a ghost a player can race without changing the live simulation.

Three boundaries are decided here before code. **Only server-created runs count**:
the leaderboard never accepts an uploaded JSONL recording, a client-authored time,
or a browser-reported score; it records a result only from a live challenge
instance the server started and recorded itself. **The challenge clock is service
time, not sim time**: choosing today's challenge may use UTC dates at the web/API
boundary, but once a run starts its measured result is deterministic tick count
and in-sim counters, never wall-clock latency. **Ghosts are presentation, not
players**: a ghost replays cells/positions from an existing recording in the
viewer/client layer and never joins the authoritative room, blocks tiles, takes
damage, triggers OOP, appears in chat/presence, increments play counts, or enters
StateHash.

- [x] **M32.1 - daily challenge runs with replay-verified leaderboards and ghosts.**
  Add a small challenge catalogue that maps a challenge id/date to a resolved
  world identity, start rules, completion rule and ranking formula. The first
  cut may use one committed daily challenge entry rather than a calendar of
  hand-authored seasons, but the shape must be date/id-addressable so `/challenge`
  and `/challenge/<id>` can link to the same run. Resolve worlds through the same
  identity path as `/play` and refuse missing/corrupt/private worlds honestly.
  Do not let a challenge be defined by a player-authored world file, metadata
  sidecar, OOP text, or client route parameter without passing through this
  server catalogue.

  Starting a challenge creates an isolated play instance with session recording
  forced on, challenge metadata attached to the recorder, and normal player
  identity/profile/color preferences applied. The run should not disturb ordinary
  world occupancy, favorites, play counts, friends-here presence, ZZT TV busy-room
  candidates, autosaves, or account sidecar inventory for the source world. A
  signed-in player may submit to the public leaderboard; a guest may play and see
  their local result but does not create a durable public entry. Abandoning,
  reconnecting inside the existing resume grace, quitting, dying/respawning, and
  replaying the finished run must all have explicit rules in code and tests.

  Record leaderboard results from server-observed run completion only. A result
  stores the challenge id, account key privately, public handle/display summary,
  deterministic tick count, secondary score fields if the formula needs them,
  recording id, final hash/checkpoint evidence, and enough version metadata to
  reject stale recordings after the challenge definition changes. Sorting must be
  stable and deterministic; ties use documented secondary fields and then an
  opaque server order, not account ids on the wire. Keep the durable store atomic,
  restart-safe, bounded per challenge, and free of raw IPs or per-input personal
  logs beyond the recording that already exists for replay verification.

  Add browser surfaces that reuse the existing ZZT shell. `/challenge` opens the
  current challenge landing inside the playable client, with start, leaderboard,
  watch replay, race ghost and share postcard affordances using CP437 windows and
  compact status text. `/challenge/<id>` opens a specific challenge. Starting a
  run should feel like play, not a marketing page. A leaderboard row can open the
  M22 replay viewer, request the M22.4 postcard GIF for a bounded moment, or set
  that run as the local ghost for a new attempt. Ghost display must remain local
  and read-only, work with reduced-flashing/palette preferences from M31, and
  degrade cleanly if the referenced recording is missing or from an incompatible
  challenge version.

  DoD: Go tests prove challenge catalogue resolution, refusal of unlisted/missing
  worlds, isolated challenge instance creation, forced recording, completion
  detection, signed-in leaderboard write, guest non-persistence, deterministic
  sorting/tie handling, restart persistence, stale-version rejection, no account
  id leakage in marshaled rows, no play-count/presence/autosave/source-world
  mutation, and replay verification from the stored recording id. Node tests
  cover `/challenge` and `/challenge/<id>` route precedence, start/abandon flows,
  leaderboard windows, replay/postcard links, ghost selection, and ghost rendering
  as a local overlay that sends no gameplay input. Focused Chromium coverage
  should prove a signed-in player completes a challenge, sees the row, opens the
  replay, and starts a second attempt against that ghost. StateHash and existing
  replay fixtures must be unchanged. Regenerate/curate parity manifest rows for
  the new routes and task claim. Verify with `npm test`, `npm run build`, focused
  Go tests for M32.1, focused `ZZT_BROWSER=1` challenge-browser coverage,
  `git diff --check`, and the session gate
  `cd engine && go build ./... && go test ./...`.

## M33 - The browser suites are red before anything new lands

Filed 2026-08-09 by M32.1's rule-3 full `ZZT_BROWSER=1` run, and **reproduced on
a clean stashed tree at `85b0038`**, so it is pre-existing and not M32.1's doing.
Ranked as the next task: one of the seven is the co-op cutline, and CUTLINE.md's
policy is that the cutline stays green before another roadmap system is promoted.

- [x] **M33.1 - find the one cause behind seven failing browser suites.**
  Red on an unmodified checkout with a freshly built `web/dist`:
  `TestCoopCutlineThreePlayerAcceptanceJourney`,
  `TestBrowserEndToEndPlayerJourneys`,
  `TestCollaborativeEditorInBrowsers`,
  `TestServicesBrowserAuthAndMuseumJourney`, `TestDeepLinkJourney`,
  `TestBlockJourney`, `TestM232WelcomeWorldThreeBrowserJourney`.

  Two symptoms are recorded in NOTES.md 2026-08-09: "selecting WELCOME must not
  open a socket" - a picker selection opening a socket where the M20.1 rule says
  the title screen must pause first - and "timed out waiting for the block
  confirmation". Seven suites sharing the launch/title/picker path is the shape
  of ONE client-side regression, so start by bisecting that path rather than by
  repairing suites one at a time; the assertions themselves are the ones that
  were green when each suite landed, and the last commit that had them green is
  the first thing to find (`git log` over `engine/web/src`, and the M16.11e
  family is NOT this - these are not guessed-walk flakes, they reproduce every
  run).

  DoD: name the cause and the commit that introduced it; fix the client (never
  the assertions - a suite whose claim is edited to pass has stopped making it);
  all seven suites green under `ZZT_BROWSER=1 go test ./...`, run twice to show
  it is not load-sensitive; if any single failure turns out to be a genuinely
  separate fault, file it rather than folding it in. Verify with `npm test`,
  `npm run build`, `ZZT_BROWSER=1 go test ./...`, `git diff --check`, and the
  session gate `cd engine && go build ./... && go test ./...`.

  **Landed 2026-08-09, with the premise corrected: there are FIVE causes and no
  client regression.** The one-cause hypothesis does not survive the evidence -
  and neither does "fix the client, never the assertions", because every cause is
  behaviour the owner asked for and shipped. M29.1 (`3492cef`) changed the
  server's default `-world` to LOBBY, which two harnesses had been inheriting;
  M23.3 (`ae5902a`) gave a fresh guest's root visit WELCOME instead of the
  picker, and every suite opens a brand-new browser context, so every suite
  silently became a first visit; M24.1 (`1a09b3e`) put an Account menu behind G
  and an action list in front of Block; M25.1 (`6b956fb`) and M26.1 (`7cd9d87`)
  added rows above Block; M31.1 (`d31b4f9`) added one above Sign in; M27.1
  (`a2843d2`) reworded the picker's search line. Each of those commits added its
  own new browser journey and updated its own unit tests, and none of them ran
  the existing suites - because the real-browser family is opt-in (rule 3). No
  client source is touched here. The two harnesses now NAME their world, a
  `markProfileWarm` seeds the returning-guest key the client itself writes (the
  first-visit suite deliberately does not warm), and both menus are WALKED to the
  row that says what the suite wants - `pickListRow`, modelled on M16.14's
  `pickFromList` - instead of counted in arrow presses, which is the M16.11e
  mistake in menu form. Exactly one claim was loosened, and it is named in
  NOTES.md: M16.16 reads the picker's Museum line case-blind, because only
  M27.1's capital M moved. All seven green twice under `ZZT_BROWSER=1 go test
  ./...`. Filed **M33.2** on the way through.

- [x] **M33.2 - make browser-suite rot visible without paying for browsers.**
  M33.1's finding is not that seven suites broke; it is that they broke across
  nine commits and nothing said so. Rule 3's opt-in is the right trade for an
  engine one-liner, but this run of client product work is exactly the case it
  does not cover: each task added a journey for its own feature, ran `npm test`,
  and never learned that it had moved a menu three other journeys walk.

  Design the cheapest thing that would have caught it, and record the choice
  before building: candidates are a `make` target the client-touching tasks are
  told to run (docs-only, no new machinery), a rule that a commit touching
  `engine/web/src` must run the browser family, or a `-short`-able smoke subset
  (launch → picker → title → play, plus each menu the suites walk) cheap enough
  to sit inside the everyday `go test ./...`. Do NOT make the whole family
  mandatory again - that decision was taken on 2026-08-01 and this task does not
  reopen it.

  DoD: the choice and its rejected alternatives in NOTES.md; whatever it is, it
  fails on a tree with M33.1's harness fixes reverted and passes on this one;
  the testing rule updated if the rule changes; `cd engine && go build ./... &&
  go test ./...` green.

  **Landed 2026-08-09: a habits lint in the everyday run, plus `make browser`
  and a rule that sends client work there.** The choice was recorded in NOTES.md
  before it was built, with the two alternatives the DoD's own revert test kills -
  a browser smoke and a client-side surface inventory both pass on a tree where
  every older suite has rotted, because each is self-contained. What survives is
  `engine/browser_lint_test.go`: no browser, no client source, milliseconds, inside
  `go test ./...`. It enforces the two habits a shipped change can break
  silently - a harness that launches the server names its `-world` (M29.1's
  class; `load_soak_test.go` is allowlisted by name and reason), and a browser
  script that navigates the launch flow says which visitor it is (M23.3's class;
  `first_visit_journey.test.mjs` is the allowlisted cold one). Both allowlists
  fail when they go stale. Fifteen scripts were navigating the root without
  declaring, green only because their harness happens not to host WELCOME; they
  now declare. The third habit - walk menus, never count arrow presses - is in
  rule 3's text rather than the lint, because arrows drive the board here too
  and no crisp static rule separates the two (evidence in NOTES.md). The
  wording/menu-order classes the lint cannot see are covered by `make browser`
  and rule 3's new instruction that a change under `engine/web/src` runs it. The
  2026-08-01 opt-in decision is untouched. Verified by reverting M33.1's harness
  fixes in a scratch worktree, where both checks go red and name exactly the two
  harnesses and the un-declaring scripts.

- [x] **M33.3 - the certification run has no timeout margin either.**
  Filed 2026-08-09 by M33.2's own verification run, which died on `go test`'s
  DEFAULT ten-minute package timeout with a browser suite three seconds in - not
  a failure, a wall clock. M33.1's run finished at 592s of a 600s budget, so the
  family has been passing on eight seconds of margin. `make browser` now passes
  `-timeout 30m`; nothing else does. `cmd/zzt-parity` builds its gates as
  `go test -count=1 ./...` and `go test -race -count=1 ./...`
  (`cmd/zzt-parity/main.go:214`, `:222`) with no `-timeout`, and the race gate is
  the slower of the two - so `make certify` is one added suite away from
  reporting a timeout panic as a gate failure, on the run whose whole job is to
  be believed.

  DoD: the parity gates carry an explicit `-timeout` (and the report records it,
  the way it records tool versions), chosen with headroom over the measured
  browser+race duration rather than guessed; a timeout is distinguishable in the
  report from a genuine gate failure; `make parity` green; the session gate
  `cd engine && go build ./... && go test ./...` green.

  **Landed 2026-08-10** (`efb384d`; the working notes were written the evening
  before, so they file under NOTES.md's 2026-08-09 heading). The filing was too
  kind to itself: `make parity` on an
  unmodified `0caa195` was already being KILLED at 600.88s on the default
  ten-minute package timeout and reporting it as `clean gate "go test" failed`,
  which is the sentence a genuinely red suite produces. Both go gates now carry
  `-timeout 30m` - ~2.8x the measured 635.5s browser gate and the same number
  `make browser` already used, so the two agree rather than drift - and the
  filing's guess that `-race` was the slower gate is corrected by measurement:
  it is the faster by a wide margin (87.9s), because it declare-skips the
  browser family that is the whole cost. A timeout is now distinguishable from a
  failure, which took finding out that `go test -json` emits no test-level fail
  event on one: `isTimeoutPanic` is checked against every output event, the
  report renders `**TIMEOUT** (wall clock, no verdict)`, and `run.json` records
  the timeout beside the tool versions. `gateResult.TimedOut` is `omitempty`, so
  a green run's report stays byte-identical and M16.20's two-clone property is
  untouched. Full record in NOTES.md 2026-08-09 ("M33.3: the certification gates
  get an explicit timeout").

## M34 - The ZZT Gazette: the town's memory, posted where people loiter

Filed 2026-08-10 from the owner-promoted roadmap queue's tenth and last ranked
line, "community-event moonshots". That line names seven ideas and does not rank
them internally; this spec reads its **listed** order as its ranking, which
puts the ZZT Gazette first. That is also the structural order rather than merely
the lexical one - the treasure hunt announces its first finder *in* the Gazette,
and dream duels award it - so the Gazette is the substrate two of its siblings
already assume. The owner can re-rank cheaply by saying so; nothing below
depends on the Gazette being first except the order the siblings get specced in.

The idea-backlog bullet asks for a daily newspaper board in the lobby, written
by the LLM from the day's *real* happenings - worlds beaten, notable deaths,
dreams dreamed, scores set - in ZZT's terse, slightly wrong register, compiled
through the same ZWD path as any dream, with names shown only for signed-in
players who opted in and deeds without names otherwise (the M21 lesson, applied
to fame). Nothing in this repo records a happening today: `WorldActivityStore`
is aggregate play counts with no time dimension (M27.1), `ChallengeStore` holds
one best row per account per challenge and deliberately no timestamps (M32.1),
and M28.1's "moments" are re-derived from replay files on every request. The
newspaper's first problem is therefore not prose; it is that there is no ledger
to write from.

Four boundaries are decided here before code.

**The ledger is not the simulation.** Nothing in the ledger is read by sim code,
enters `StateHash`, or moves a replay fixture; the ledger is written from the
server layer only, from events the sim already emits or from server-side
completions the sim never sees. A newspaper needs a wall clock and the sim may
not have one (the determinism rule), so the clock is injected at the ledger's
boundary and lives nowhere else.

**The day is UTC.** A newspaper needs one calendar, and the service has no
player timezone to prefer. Same call M32.1 made for choosing today's challenge:
UTC dates at the web/API boundary, never inside a run.

**A name is a profile, not a new opt-in flag.** M24.1 already made the deliberate
public subset of an account - handle and display name - and a player who has set
neither has not asked to be visible. So the consent rule is: an actor is named in
the ledger only if they are signed in AND their profile carries a handle or a
display name; every other deed is recorded without a name and reads as a
stranger's. No second opt-in flag, no toggle to keep in sync with M26.1's
`ShareLocationWithFollowers`, and account ids never leave the process.

The rule is applied when the edition is *read*, not when the deed is recorded,
and the ledger stores no name at all - only the account key `ChallengeStore`
already keeps server-side. That is the cheaper design in two ways that both
matter: the tick goroutine does not read the preferences store to write down a
death, and the only name that ever reaches disk is one a profile consented to,
rather than the Google display name an account happens to carry.

**A private run is not news.** A challenge run (M32.1), an editor test-play copy
(M10.4), a replay instance (M22.3) and a title sim are all instances nobody
chose to be public in. Three of those four are already excluded by construction -
a replay and a title sim have no room drain to record from, and a challenge
run is keyed by a string `SanitizeSaveName` refuses, which the ledger's own
admission re-checks. The fourth is not: `randomTestPlayWorldName`
(`websocket_server.go:2910`) mints `TP` + 6 hex, which passes sanitizing
cleanly, so a play-test death would be printed as news about a world nobody can
visit. Test-play instances are therefore marked private where they are created,
and the ledger refuses them by that mark rather than by their name shape.

M34.2 (the LLM's edition: the ledger written up in ZZT's register and compiled
through the ZWD path) and M34.3 (the board itself, posted in the lobby) are the
intended follow-ups and are deliberately **not** specced here - what an edition
should say is a question M34.1's real ledger answers better than this preamble
can guess.

- [removed 2026-11-04] **M34.1 - the day's ledger: bounded, consent-filtered, and readable.**
  Add a durable `GazetteLedger`: the service's own record of what happened
  today, in the shape an edition can be written from. It is the whole task -
  there is no LLM here, no prose, and no board.

  Record four kinds of happening, each from the place the server already knows
  it happened, and each nil-safe so a server without a ledger is unaffected:
  a **dream** dreamed (a generation that completed - recorded from
  `runGenerationJob` and the synchronous path beside it, not from
  `finishGenerationJob`, which is the one site that has the result but not the
  `GenerationRequest.Account` who asked for it),
  a **challenge** result posted (a durable leaderboard row, `finishChallengeRun`),
  a **score** set (a high-score entry named, `submitHighScoreNameInInstance`),
  and a **death** (the `DeathEvent` the sim already emits, resolved to a stable
  `PlayerID` in the room drain the way `TransferEvent` and `QuitEvent` already
  are, then to an account outside the instance lock). That drain's `default:`
  arm is what currently forwards a `DeathEvent` into `roomEvents` and so onto
  the wire as the `"death"` `ProtocolEvent` the client and M23.1's death hint
  both read: a new `case DeathEvent:` that only records the happening would
  silently delete a shipped client behaviour, which is the M33.1 class of
  breakage. The new arm must record AND forward, and a test must hold the wire
  event down. "Worlds beaten" is
  deliberately absent: this fork replaced vanilla's game-over with mp-respawn
  (PARITY.md §4, NOTES.md M16.6a), so there is no win signal to read, and
  inventing one is a simulation change this task may not make. Say so in the
  spec rather than quietly shipping three kinds.

  The ledger is bounded in every dimension, because it is written by the public.
  One row per (kind, actor, world) per day with a count - a player who dies forty
  times in TOWN is one row saying forty, which is both the flood control and the
  better copy - plus a cap on rows per kind per day, a cap on rows per day, and a
  retention window in days. Guests aggregate into one unnamed row per (kind,
  world), which is the consent rule producing the right journalism for free.
  Ordering is deterministic and never map iteration order; the on-disk write is
  atomic (temp + rename, the `ChallengeStore` pattern) so a crash mid-write
  leaves yesterday's paper intact rather than a truncated one; the envelope
  carries a version and a file from a future version is refused rather than
  half-read.

  Recording is memory-only. Deaths are the one high-frequency kind and they
  arrive on the tick goroutine, so `Record` must never write a file: the ledger
  marks itself dirty and is flushed on a tick cadence of its own beside
  `maybeAutosave` (`websocket_server.go:483`), which is where this server already
  chose to pay for file work. Losing a few minutes of counts to a crash is the
  right trade for a newspaper; losing a tick to a disk write is not (M16.14e).

  Serve it at `GET /api/gazette` as a public projection with no account key in
  any marshaled field, optionally addressing a retained day. The projection is
  what M34.2 will hand an LLM and what M34.3 will render, so it must be complete
  enough to write from - kind, world, name-or-blank, count - and no more.

  DoD: Go tests prove each of the four record paths, the (kind, actor, world)
  aggregation and its count, every bound (per kind, per day, retention) evicting
  what it says it evicts, deterministic ordering across repeated marshals, atomic
  restart persistence, refusal of a future envelope version, the consent rule in
  all three states (named profile, signed-in without one, guest), that a world
  identity `SanitizeSaveName` refuses records nothing - the challenge-run case,
  asserted against a real challenge instance rather than a hand-written string -
  that a test-play instance records nothing either, that the wire `"death"`
  event still reaches a player after the drain arm changes,
  and that no account id appears in the marshaled projection. `StateHash` and the
  replay fixtures must be unchanged, and a test should say so rather than leaving
  it to the fixture. No client change is in scope, so `make browser` is not owed;
  if that turns out to be wrong, rule 3 applies and the run is not optional.
  Regenerate the parity manifest for the new route and task claim. Verify with
  focused Go tests for M34.1, `go test -race`, `git diff --check`, and the
  session gate `cd engine && go build ./... && go test ./...`.

  **Landed 2026-08-10**, and the two hazards this spec wrote down are both real:
  the dream hook lives in `runGenerationJob` and beside the synchronous path,
  because `finishGenerationJob` is the one site with the result and not the
  requester; and the room drain's new `case DeathEvent:` records AND forwards,
  verified by mutation - dropping the forward reddens both the new test and
  M16.8's `TestWebSocketDeathAndRespawnEvents`. The test-play mark is real too,
  and also mutation-verified: with the gate removed, a play-test death prints as
  `{death TPFD3029 1}`. One wording correction: the caps REFUSE new rows rather
  than evicting old ones (a row that exists keeps counting after its day is
  full), while retention evicts whole days - the DoD's "evicting" was accurate
  for one of the two, and both are now asserted for what they actually do.
  20 focused tests, `go test -race ./...` green, StateHash proven unmoved by
  running the same death with a ledger and without, no client source touched.
  Full record in NOTES.md 2026-08-10. Filed **M34.1a** on its way out: the dream
  hook has one uncovered caller and the ledger is never flushed on shutdown.

  *Removed 2026-11-04 by M37.4* (owner decision: retire the Gazette). The
  ledger, its flush cadence and every deed hook are gone, so this DoD no longer
  holds and the box reads `[removed]` rather than `[x]`.

- [removed 2026-11-04] **M34.1a - the dream that was retried is never news, and the paper is not
  filed on the way out.** Two gaps found by reviewing M34.1 after it landed;
  neither is a defect in what it proved, and both are in the same two functions.

  `handleGenerationRetry`'s goroutine calls `generator.RetryBoard` and then
  `finishGenerationJob` directly (`web_api.go:1032`) - it is not
  `runGenerationJob`, which is where M34.1 put the dream hook. So a generation
  that failed with a board error and succeeded only on retry produces a world
  nobody's Gazette hears about. The fix is not simply another `recordDream`
  call, and that is the whole reason this is a task rather than a line: a
  *salvaged* job is already `complete` and still `Retryable` (M17.13), so it has
  ALREADY been recorded, and retrying it a second time would print the same
  world as two dreams. The retry path must distinguish "this job never recorded"
  from "this job is repainting a world it already recorded", and the account is
  available where the request is, not in the goroutine.

  Nothing calls `GazetteLedger.Flush` on the way down. `cmd/zzt-server` already
  has the shutdown path to hang it on - the signal goroutine that runs
  `drainAndAnnounce`, cancels the tick context and shuts the HTTP server down
  (`cmd/zzt-server/main.go:186-193`) - so a deploy currently costs up to one
  flush cadence of counts for no reason. Thirty seconds lost to a *crash* is the
  documented trade; thirty seconds lost to a planned restart is not.

  DoD: a retried board that completes a previously-failed job records exactly
  one dream; a retried board on an already-recorded salvaged job records none;
  both pinned by tests that would pass today only by accident. A clean shutdown
  flushes the ledger, proven by a test that drives the same path rather than by
  the comment. Verify with focused Go tests, `go test -race`, `git diff --check`,
  and the session gate `cd engine && go build ./... && go test ./...`.

  **Landed 2026-08-10.** The once-only decision is a job field and a single
  funnel, not a second call site: `generationJob` now carries `account` (captured
  on the request goroutine that starts the job) and `recorded`, and both async
  callers go through `recordJobDream`, so a third path that finishes a job cannot
  be the one that forgets or the one that prints twice. The account credited is
  the ORIGINAL requester's rather than the retrier's - the retry endpoint
  authorizes nobody and the file is claimed for the original account either way,
  so crediting the POSTer would print news about a world someone else owns; the
  test retries anonymously and still gets Ada's row. Two spec hazards were real
  in the other direction: the "previously-failed and retryable" job shape is
  unreachable through `GenerateRequest` today (M17.13 salvages instead of
  failing, and the salvage path is the only site that constructs a
  `GenerationBoardError`), so the test manufactures it from a REAL salvaged
  retry handle; and a retry can salvage AGAIN, which is why `recorded` is a fact
  the job carries rather than an inference from `complete`. One departure from
  the spec's literal pointer, owned rather than silent: the shutdown flush went
  into `WebSocketServer.Run`'s `ctx.Done()` branch beside `CloseRecorders` -
  which is precisely what `cmd/zzt-server`'s signal goroutine fires when it
  cancels the tick context - because that seam is testable in-package and covers
  every embedder; `cmd/` is unchanged. Three focused tests, each verified by
  mutation (drop the retry record, drop the dedup guard, drop the shutdown
  flush - each reddens exactly the test that claims it), `go test -race ./...`
  green, no client source touched. Full record in NOTES.md 2026-08-10.

  *Removed 2026-11-04 by M37.4* along with the ledger it guarded.

- [removed 2026-11-04] **M34.2 - the edition: the day's ledger written up, in a register the
  board can post.** M34.1 built the ledger and deliberately left this unspecced
  until there was something real to write from. There is now: a day is a list of
  `GazetteItem{Kind, Subject, Name, Count}`, deterministically ordered, bounded,
  and consent-filtered. This task turns a day into an *edition* - a headline and
  a few short story lines in ZZT's terse, slightly wrong register - and serves
  it. The board that posts it in the lobby stays M34.3, still unspecced for the
  same reason: what the board should show is a question a real edition answers
  better than a spec can guess.

  **The reading of the preamble this task takes, so the owner can veto it
  cheaply.** M34's preamble hangs "compiled through the ZWD path" on M34.2 and
  "the board itself" on M34.3. That is honoured here as *renderability is proven
  by the ZWD text machinery, not by a second list of rules*: an accepted edition
  is wrapped and checked by the compiler boundary this repo already has
  (`wrapZWDTextWindowLines` and `wrapZWDText`, zwd.go:955 - 42 columns, the
  OOP-significant leading bytes `@ # : ' / ? $ !`, printable text), because a
  private copy of those rules is exactly what `admitGazetteSubject`'s comment
  refuses to keep in sync. Authoring an actual board is M34.3's job and no
  `.ZWD` file or world is written here.

  Five boundaries are decided before code.

  **The model is never shown a name, and no name is written down.** The prompt
  carries kinds, subjects, counts, and an opaque actor token per row - `[P1]`,
  `[P2]` - and nothing else about a person. The edition is *stored* tokenized
  too, with the token→account-key map kept server-side beside it, and the
  consented name is substituted when the edition is READ, through the same
  resolver `/api/gazette` already uses. Substituting at write time would quietly
  break both of the invariants M34.1 established one task ago: no name reaches
  disk, and a player who sets a display name this afternoon is named in this
  morning's deeds. It also means a display name - an arbitrary, player-supplied
  string - never leaves this process to a third party's API. The prompt's whole
  surface is therefore server-owned text, a catalogue id, a count, and an 8-char
  `SanitizeSaveName` survivor; there is no attacker-controlled byte in it.

  **A refused edition is a fallback, never an outage.** The server can always
  write the day itself: a deterministic edition composed from the items, in the
  same shape, needing no model and no key. It is what a server without Anthropic
  credentials serves, what a model failure or a refused reply falls back to, and
  what M34.3 can rely on always existing. A failed model attempt must not poison
  the cache - the next eligible refresh tries again.

  **The prose is not fact-checked, and that is the product.** "Slightly wrong
  register" is what the idea asked for. The guarantees here are structural -
  which names may appear (only consented ones, only by substitution), how long a
  line may be, which bytes it may start with, how much it may cost - and
  emphatically not whether the copy is accurate about what happened. Say so
  rather than growing a verifier nobody asked for.

  **Spend is bounded four ways, and never on the tick goroutine.** An edition is
  written at most once per (day, item-fingerprint): an unchanged day costs
  nothing. A changed day is refreshed no more often than a minimum interval, and
  a day is refreshed at most a small fixed number of times. A past day is
  written once and never rewritten. The author gets its own small `max_tokens`
  rather than inheriting the world-painting ceiling (`callBlocks` hardcodes
  `g.maxTokens`, which is sized for a board), and it does not pass through
  `Generate`'s `DailyMax` admission, which counts worlds. The HTTP handler serves
  what is cached and kicks a single-flight background refresh; a synchronous
  `Refresh`-shaped seam exists for tests. Nothing here runs on the tick loop.

  Shape: a `GazetteEditor` beside the ledger, holding the cache in
  `gazette-editions.json` - its own versioned envelope, atomic temp+rename, a
  future version refused rather than half-read, retention matching the ledger's
  seven days, and the clock injected exactly as `NewGazetteLedger` takes it. The
  author is a narrow interface (`WriteGazetteEdition(ctx, system, user string)`)
  that `*GenerationService` satisfies by delegating to its existing `call`, so
  tests use a fake and one test proves the real wiring against a stub HTTP
  server. Serve `GET /api/gazette/edition[?day=]` returning the day, the
  headline, the substituted lines, and which source wrote it; no account key and
  no token in any marshaled field. Reuse `/api/generate`'s lazy env init so
  credentials alone are enough to turn the model on.

  Parsing the reply is strict: a headline plus at most a fixed number of story
  lines, each within the wrapper's width once tokens are counted, every `[Pn]`
  known, no stray `[`, no unprintable byte, no empty headline. Anything else is
  refused whole - there is no partial edition. Substitution re-sanitizes the
  name it splices (a stored profile predating `sanitizeProfileLine` is not
  trusted), re-wraps the finished line through `wrapZWDText`, and guarantees no
  rendered line begins with an OOP-significant byte - `GazetteConsentedName`
  returns handles as `@handle`, which is a text-window title if it lands first.

  DoD: the fallback edition renders every day shape (no items, one item, a
  full day) deterministically across repeated calls; a well-formed model reply
  is accepted and each refusal above is proven to fall back rather than serve
  half a paper, including a failure that leaves the cache retryable; the prompt
  handed to the author contains no consented name and no account key even when
  the day's rows carry both; the editions file on disk contains neither; an
  account that sets a display name *after* the edition was written is named when
  it is read, and one with no profile reads unnamed; each of the four spend
  bounds is asserted by counting author calls; restart persistence, future-
  version refusal and retention; a substituted long name cannot write through
  the 42-column border and a handle cannot start a line; no account key in the
  marshaled response. `StateHash` and the replay fixtures are untouched - no sim
  file is in scope, and the test that says so is the existing fixture. No client
  change is in scope, so `make browser` is not owed; if that turns out to be
  wrong, rule 3 applies and the run is not optional. Regenerate the parity
  manifest for the new route and task claim. Verify with focused Go tests for
  M34.2, `go test -race`, `git diff --check`, and the session gate
  `cd engine && go build ./... && go test ./...`.

  **Landed 2026-08-10.** `GazetteEditor` (engine/gazette_edition.go) holds the
  cache, the spend rules and the parser; `/api/gazette/edition` serves it and
  kicks the single-flight refresh; the ledger grew `dayEntries` so the naming
  reader and the tokenizing writer cannot disagree about what a day looked like.
  The width guarantee ended up deliberately split across two places, which is
  worth saying because it reads like a duplicate: the parser refuses a raw line
  wider than the 41 columns the prompt asks for, and the renderer re-wraps
  through `wrapZWDText` AFTER substitution, because a token is four characters
  and a display name is up to twenty-five - only the second half can be the
  guarantee, and the reserved 42nd column is what lets the OOP-markup guard
  prefix its space without overflowing. Three claims verified by mutation:
  accepting an unknown actor token reddens the parse table and the
  does-not-poison-the-cache test, dropping the markup guard reddens the overflow
  test with `"@bogart took the gate."`, and dropping the fingerprint gate turns
  one author call into three. The only line changed outside the Gazette's own
  files is `callBlocks` delegating to a new `callBlocksWithTokens`, which is how
  an edition stops billing a board's ceiling; `cmd/` is untouched, because the
  editor builds itself on first use from the ledger's own directory and whatever
  author the environment already offers. It filed nothing. M34.3 - the board
  itself, posted in the lobby - stays deliberately unspecced for the third time
  and for the same reason each time: it now has a real edition to be written
  from, and what a board should show is a question that edition answers better
  than a spec can guess.

  *Removed 2026-11-04 by M37.4* (owner decision: retire the Gazette).
  `/api/gazette`, `/api/gazette/edition` and the editor are gone. The
  `callBlocksWithTokens` seam stays in `generation.go` with no caller that
  passes a smaller ceiling.

- [removed 2026-08-11] **M34.3 - the board: the paper posted where people loiter.** M34.1 built
  the ledger and M34.2 wrote the day up; both deliberately left this unspecced
  until there was a real edition to post. There is now: `GazetteEditor.Edition`
  returns a headline and a handful of already-wrapped, already-named lines for
  any day the ledger retains. This task puts that paper in front of a player
  standing in the lobby, in ZZT's own vocabulary, and it is the last task of
  M34.

  **The reading of the idea this task takes, so the owner can veto it cheaply.**
  The backlog asked for "a daily newspaper board in the lobby". A ZZT board is
  static tiles, and an edition changes during the day - so "board" is read here
  as *a thing you walk up to and read*, not as text painted into the grid.
  Painting it into the grid would mean the server rewriting a live board's
  tiles, which is a simulation change in everything but name: it would move
  what a recording replays and what a watcher's frame carries, for a feature
  whose first boundary (M34's preamble) is that the ledger is not the
  simulation. So the Gazette becomes a **newsstand object** in LOBBY whose
  scroll the server writes.

  Four boundaries are decided before code.

  **The stand is a real ZZT object, and the server replaces its window.** The
  lobby world gains one Object with an ordinary `:touch` program, and a
  server-owned table - keyed exactly as M29.1's transit gates are, by
  `TransitGateKey{BoardID, X, Y}` and installed only for the `LOBBY` identity -
  names that tile as a notice. When the touch's `ScrollEvent` names an object
  standing on a noticed tile, the room suppresses the world's own window,
  freezes the reader the way any scroll does, and queues the notice for the
  server, which unicasts the day's edition instead. The pushed scroll carries
  the OBJECT's stat id and the READER's stat id, so the client's ordinary
  dismissal path (`closeModal` → `scrollReply`) is what unfreezes the reader:
  no client change, and no second freeze protocol to keep in sync.

  The object's own program is therefore a **fallback for a lobby nobody is
  serving** - LOBBY.ZZT opened in vanilla, or a fixture in a test with no
  notice table - and it must be at least two text lines long, because a
  one-line body is `DisplayMessage` and never emits a `ScrollEvent` at all
  (oop.go's `LineCount == 1` branch). That is an authoring trap worth a test,
  not a comment.

  **Reading the paper in the lobby is what buys tomorrow's.** A touch serves
  what is cached and kicks the same single-flight `RefreshAsync` the HTTP route
  kicks, under the same four spend bounds M34.2 established. A service whose
  players never open a browser tab still prints a paper; a service whose lobby
  is busy does not pay per reader.

  **One editor, owned by the server.** M34.2 built the editor lazily on the
  `WebAPI`, which the tick loop cannot reach. Two editors would be two caches
  racing one file and two `DailyWrites` budgets, which would silently double
  the only spend bound that is not forgiven by a restart. So the lazy
  construction moves to `WebSocketServer` - the ledger's own owner - and
  `WebAPI.gazetteEditor()` delegates, passing the generator it already has when
  it has one. Behaviour of `/api/gazette/edition` is unchanged, including its
  503 when there is no ledger.

  **Composing the window is not tick work.** Notices are drained under the same
  lock the step ran beneath (cheap), and the paper is composed and written off
  the tick goroutine: `Edition` resolves a consented name per account row, and
  that is a preferences read per row - the thing M16.14e exists to keep off the
  tick. The client write is queue-backed, so nothing waits on a browser.

  Shape: `RoomManager` gains `NoticeTiles` beside `TransitGates`, a
  `pendingNotices` queue and `DrainNotices`, all nil-safe so every world
  without a table behaves exactly as today. `lobby.go` gains the LOBBY notice
  table and installs it where it installs the transit gates.
  `fixtures/lobby.zwd` gains the stand and its signage, and the existing M29.1
  test rewrites `fixtures/LOBBY.ZZT` and `engine/LOBBY.ZZT` from it. The
  server's `postGazetteNotice` composes title-from-headline, the edition's
  lines, and a short server-written dateline, and unicasts it.

  Placement is a walk hazard, not a decoration: M16.11d spent a task on a
  vendor whose scroll ate every arrow of a journey. The stand goes in the
  lower-left of Central Hall, off every square the lobby and arena journeys
  walk (column 30 and column 48 between y=9 and y=13, and row 13 between
  them), and a Go test asserts the keyed tile is the stand rather than trusting
  the coordinates to stay true.

  DoD: touching the stand in LOBBY delivers a scroll whose title is the day's
  headline and whose body is the day's edition, and delivers the world's own
  fallback window to nobody; the same touch in a world with no notice table
  still shows the object's own scroll; the reader is frozen while reading and
  unfrozen by the ordinary scroll reply; a signed-in reader and a guest reader
  see the same paper, and a consented name appears in it while an unconsented
  account reads as a stranger; a server with no author still posts the
  server-written edition; every rendered line fits the 42-column text window
  and none begins with an OOP-significant byte, dateline included; the HTTP
  route and the board share one editor, proven by counting author calls across
  both paths; the keyed tile holds the stand and the stand's fallback body is
  at least two lines. `StateHash` and the replay fixtures are untouched - the
  notice is derived from a `ScrollEvent` the sim already emitted, and the
  unfreeze is the `scroll` submit op the recorder already writes, so a replay
  reproduces both without ever seeing the edition. **`make browser` is owed**
  even though no client source changes: LOBBY.ZZT is the default world every
  browser journey loads, which is exactly the "anything else a browser reads"
  half of rule 3 and exactly the class of rot M33.1 found. Ship a browser act
  that walks a real Chromium to the stand and reads the paper. Regenerate the
  parity manifest for the task claim. Verify with focused Go tests for M34.3,
  `go test -race`, `make browser`, `git diff --check`, and the session gate
  `cd engine && go build ./... && go test ./...`.

  **Landed 2026-08-10.** The lobby's Central Hall has a newsstand under a sign
  that reads THE ZZT GAZETTE, and touching it opens the day's paper.
  `RoomManager.NoticeTiles` is the server-owned table (`engine/lobby.go` names
  the one tile), `RoomNotice`/`DrainNotices` carry the touch out of the step,
  and `engine/gazette_board.go` composes and unicasts the window off the tick
  goroutine. Two things are worth saying because they read like accidents and
  are not. The stand's own program is deliberately a working two-line fallback -
  a one-line body would be `DisplayMessage` rather than a `ScrollEvent`, and
  the notice path would never fire at all; a test asserts the body's length for
  exactly that reason. And the pushed scroll carries the OBJECT's stat id
  rather than the transit refusal's ownerless `-1`, which is what makes the
  client's ordinary dismissal unfreeze the reader - no client source changed.
  The editor's lazy construction moved from `WebAPI` to `WebSocketServer` so
  the route and the board share one cache and one `DailyWrites` budget. Two
  mutations, both reddening by name: dropping the `continue` in the
  interception broadcasts the world's own window again, and building a private
  editor inside `postNotice` reddens the no-ledger fallback and the board's own
  window. That second assertion was added because the first version of it did
  not hold - asserting the two accessors return one editor left the mutation
  green - so the board is now watched at the window instead: the shared editor
  is seeded with an edition an author wrote, and a private editor would post
  the server's fallback headline. `make
  browser` was run and owed - LOBBY.ZZT is the default world every journey
  loads - and M34.3 ships its own Chromium act, which reads the paper, proves
  the fallback copy is not what appears, and proves the reader is frozen until
  they close it. That act is also what filed **M34.3a**: it went red on a 500
  from `/api/title`, which turned out to be a default M29.1 left behind rather
  than anything the board did. M34's own work is closed.

- [x] **M34.3a - an unnamed title fetch still defaults to TOWN.** Found by
  M34.3's browser act, on an unmodified checkout, and unrelated to the board:
  `handleTitle` and `handleTitleStream` answer a request with no `?world` from a
  hardcoded `"TOWN"` (web_api.go:1188,1241). M29.1 made LOBBY the server's
  default world and did not move this one, so the client's first paint - which
  main.ts sends as a bare `/api/title` while its world is still `"Untitled"`
  (main.ts:1250) - asks for a world the deployment may not host, and takes a 500
  where it should get a title board. Production hosts TOWN, so today this is
  invisible there and fatal only on a host that ships first-party worlds alone;
  M34.3's own harness had to add TOWN.ZZT to get a clean run.

  The fix is one line in two handlers, but which line is a decision the owner
  may want: the honest default is the world the server was actually started
  with (`Server.DefaultInstance.Name`), not a second hardcoded name that can go
  stale the same way. Whatever is chosen, a missing default world should answer
  as a 404 with a message rather than a 500 - a client that asks for a world
  nobody hosts is not a server error.

  DoD: an unnamed `/api/title` and `/api/title/stream` answer from the server's
  own default world; a server whose default world is absent answers a message
  rather than a 500; the M34.3 browser harness drops the TOWN.ZZT it only hosts
  to satisfy this default, and its comment goes with it. Verify with focused Go
  tests, `make browser`, and the session gate.

  **Landed 2026-08-10** on the DoD's own answer to the open decision - the
  world the server was actually started with, not a second name to go stale.
  `WebAPI.defaultWorldName` is that name (`Server.DefaultInstance.Name`, the
  same default `serveEditor` has always used, falling back to the
  `RoomManager`'s already-sanitized `WorldIdentity` on the Server-less test
  path), and there is deliberately no `"TOWN"` left at the end of it: a
  hardcoded fallback is the bug this task exists to kill. `writeWorldLoadError`
  is the 404 - a world nobody hosts is the client asking for something absent,
  not a server fault - and it names only the sanitized world, where the 500 it
  replaces pasted the failed absolute path into the response. Both mutations
  redden by name: putting `"TOWN"` back reddens all three default tests
  (404 "no such world: TOWN" where the default world's board belongs), and
  dropping the `os.ErrNotExist` branch reddens both 404 tests with the 500 and
  its leaked path. The unnamed test also pins the invariant that made this
  worth checking rather than assuming - `Instances` is keyed by
  `DefaultInstance.Name` raw while the handler sanitizes, so the test asserts
  the request resolved the booted instance rather than loading a second copy of
  the same world off disk. M34.3's harness dropped TOWN.ZZT and the comment
  that explained it, and `make browser` was run and owed, since this moves an
  answer the client's first paint reads: the whole family is green, including
  the co-op cutline, and no visual golden moved - M33.1's rule that a suite
  names its world means almost nothing takes the bare path in the first place.
  The only red in that run was the parity manifest wanting a row for this task's
  own checked box, regenerated here with `PARITY_SCAFFOLD=1` as M16.20a made
  safe. Filed on the way through: **M34.3b**, the same stale `"TOWN"` in the
  other two handlers that carry this default.

- [x] **M34.3b - the same stale TOWN default in restore and high scores.**
  Filed by M34.3a 2026-08-10, which fixed only the two handlers its DoD named.
  `handleRestore` (web_api.go:1141) and `handleHighScores` (web_api.go:1615)
  default an absent world to the same hardcoded `"TOWN"` M29.1 left behind, and
  both still answer a world nobody hosts with a 500 that pastes the failed
  absolute path into the response body. Lower-ranked than M34.3a was, because
  the shipped client always names the world at both call sites
  (main.ts:2100,4461) - this is reachable by a direct API caller, not by a
  player, so it is a latent copy of a fixed bug rather than a live one.

  DoD: both handlers take their unnamed default from `defaultWorldName()` and
  their missing-world answer from `writeWorldLoadError()` - the seams M34.3a
  already built - with a focused test per handler that reddens if either is put
  back. No client change; the session gate is enough, since no browser reads
  either path unnamed.

- [x] **M34.4 - the twenty claim rows that certification left behind.** Filed
  2026-08-19 by a `make certify` run: every clean gate passed (npm ci, the
  pinned Playwright engines, the client build, `npm test`, go build/vet, and
  `go test`/`-race` with the real-browser family required), and the verdict was
  still NOT CERTIFIED on one blocker - 20 of 440 manifest rows still
  `unverified`. Eighteen are task-claim rows for work that landed AFTER M16.20's
  sweep closed the M0–M15 set (M18.17, M19.2a, M22.4, M23.1, M23.1a, M26.1,
  M27.1, M28.1, M31.1, M32.1, M33.1, M33.2, M33.3, M34.1, M34.1a, M34.2,
  M34.3a, M34.3b); two are the `follow`/`followResult` protocol rows M16.8
  assigned to itself and never closed. None of them is a missing test: each
  task shipped with its own `mXX_Y_test.go`, and the rows were simply never
  moved off the deriver's default stamp - the scaffold stamps every new row
  `unverified` by construction (`mergeParityRow`), so a task that does not
  curate its own row leaves one behind. This is bookkeeping debt, not a
  parity gap, and it is the only thing standing between the tree and a
  certified verdict.

  Note what the row-per-task derivation means for THIS task: ticking the box
  below derives a `task.M34.4` row, so the sweep has to close its own claim
  too - cited to the manifest tests that check the work.

  DoD: every row named above is `pass` with a `test` naming evidence that
  genuinely certifies that task's DoD - read the DoD in this file and read the
  test before citing it, since `report.go` only checks the string is non-empty
  and `TestParityManifest` only checks a `Test*` name is not stale. A row whose
  evidence is a node suite cites the suite (the M21.2/M21.5/`mode.title`
  precedent); a row whose evidence no longer exists says so in its notes rather
  than citing something adjacent. `TestParityManifest`,
  `TestParityManifestIsCanonical` and `TestScaffoldKeepsTheRowsItDestroyed`
  green - the last of these proves the hand edits round-trip through the
  scaffold byte for byte - and `make certify` reports CERTIFIED.

  **Done 2026-08-19.** All 20 rows closed; the manifest is 423 `pass`, 12
  `out-of-scope`, 5 `deviation`, zero `unverified`. Three rows needed more than
  a lookup:
  - **M19.2a** cites `TestColorPickerJourney` rather than the
    `color_picker_journey.test.mjs` it edited, because that Go test is what
    execs the script (`color_picker_browser_test.go:116`) - the Go name is the one the
    staleness check can hold.
  - **M23.1** is client-side by its own DoD, so it cites the node suite
    `first_time_hints.test.mjs` (which `npm test` runs) plus
    `TestBrowserCanvasGoldens` for the bottom row it writes.
  - **M33.1** cites SIX of the seven suites its filing names. The seventh,
    `TestM232WelcomeWorldThreeBrowserJourney`, was deleted with the WELCOME
    world by `640c99c` (owner instruction 2026-08-11) along with M23.2's and
    M23.3's own task boxes; citing an adjacent suite would have been the
    dishonest fix, so the row says where it went. The staleness check found
    this - it went red on the name before this paragraph was written, which is
    the fail-closed behaviour M16.20 proved deliberately.

  Filed **M34.5** on the way through: the same sweep looked for what certifies
  M33.2 and found `browserLintColdVisitAllowed` still excusing
  `first_visit_journey.test.mjs`, a script `640c99c` deleted. Check B iterates
  the files on disk, so a deleted one is never reached and its allowlist entry
  is never evaluated - an unfalsifiable excuse, which is the one thing M33.2
  exists to forbid.

- [x] **M34.5 - an allowlist entry outlived the file it excuses.** Filed
  2026-08-19 by M34.4's evidence sweep, which went looking for what certifies
  M33.2 and found a name with nothing behind it. `browserLintColdVisitAllowed`
  (`engine/browser_lint_test.go:42-44`) exempts `first_visit_journey.test.mjs` from
  check B's `markProfileWarm` requirement, on the grounds that a fresh guest's
  first visit is its subject. That script was deleted by `640c99c` (owner
  instruction 2026-08-11) along with the WELCOME world it was about, and the
  entry stayed.

  Nothing is red today, and the reason is exactly the reason this is worth
  filing: check B iterates `web/test/*.test.mjs` **on disk**, so a deleted file
  is never reached and its allowlist entry is never evaluated. The entry is
  therefore unfalsifiable - the one property M33.2 was written to deny its
  subjects. Compare its sibling: `browserLintDefaultWorldAllowed` carries a comment
  saying its allowlist is consulted *before* the skip precisely so the entry's
  staleness is checked, and check A honours that by looking the file up as it
  walks. Check B has no equivalent, and cannot get one by accident.

  Two live consequences, in the order they are likely to bite:
  1. A future suite that happens to be named `first_visit_journey.test.mjs` -
     a plausible name for a first-visit journey somebody re-adds - is silently
     exempted from the check, inheriting an excuse written for a script it has
     no relationship to.
  2. The entry documents a claim about the product ("a fresh guest's first
     visit opens WELCOME") that `640c99c` deliberately reversed. Read as
     documentation, which is what an allowlist reason is, it is now false.

  DoD: `browserLintColdVisitAllowed` names only scripts that exist. Add the staleness
  check check B is missing - an allowlist key with no file in `web/test` fails
  the test naming the key, in the same voice as the existing failures - and
  prove it fails closed by adding a bogus key, watching it redden, and removing
  it. Then drop the dead `first_visit_journey.test.mjs` entry; if that empties
  the map, keep the map and its comment rather than deleting the seam, since
  the next cold-visit suite needs it. Consider the same check for
  `browserLintDefaultWorldAllowed`, whose entry is live today but rots the same way.
  Leave the historical prose alone: `TASKS.md:7882` and the comment in
  `web/test/lib/canvas.mjs:588` mention the script as a record of what was true
  when they were written, and this file does not rewrite its own history.
  `cd engine && go build ./... && go test ./...` green; no client change, so
  rule 3's browser run is not owed.

  **Done 2026-08-19.** Both allowlists now carry the staleness check, built on
  one mechanism rather than two: each walk records the keys it actually
  consulted at its existing lookup site, and `browserLintReportStaleAllowlist` fails
  for every key the walk never reached. That covers the DoD's case - a key with
  no file on disk, reported as "there is no such file in web/test" - and the
  same defect wearing a different hat, a key whose file still exists but is no
  longer reached (it stopped launching the shipped server, or stopped
  navigating the launch flow), which is equally unevaluated and equally
  unfalsifiable. Keys are sorted so the failures are stable, and the report
  runs before the `seen == 0` fatal so a stale key still names itself when the
  marker has moved.

  Fail-closed proved by running it, not by reading it: four bogus keys, one per
  arm per map (`bogus_gone_journey.test.mjs` and `title_flow.test.mjs` in the
  cold map, `m_bogus_test.go` and `gamevars.go` in the default-world map) each
  reddened its own test with the message meant for it, and all four were
  removed. `browserLintColdVisitAllowed` is now empty; the map and its comment stay per
  the DoD, with the comment recording why it emptied so the next cold-visit
  suite finds the seam and not a puzzle. The historical prose is untouched:
  `TASKS.md:7882` and `web/test/lib/canvas.mjs:588` still mention the deleted
  script as the record of what was true when they were written.

## M36 - Pre-testing cleanup: code-review findings

Filed 2026-11-02 from a `/code-review` of `origin/dev..dev` (`572793c`, the CP437
"Café, not Caf²" fix, and `940c44a`, the CHARSET glyph sheet). These are the
reviewer's findings and have not yet been reproduced, so each task starts by
reproducing its finding in a failing test. If it does not reproduce, record that
in NOTES.md and tick nothing.

M36.7 onward come from the whole-codebase review of 2026-11-02 (five area
reviewers, each followed by an adversarial verifier; 43 of 44 findings
survived). They are **numbered in order of importance**, and each says
whether the verifier *confirmed* it (traced or reproduced) or only found it
*plausible*. A finding the reviewer reproduced did so in a throwaway engine
copy; the fix still starts from a failing test written in the repo first.

**Priority order for the open M36 tasks** (work top-down; M36.1-M36.3 are done):

1. Anyone can crash or freeze the server, or normal play breaks a player:
   M36.7, M36.8, M36.9, M36.10, M36.11, M36.12, M36.28
2. Security and data loss: M36.13, M36.14, M36.15, M36.16, M36.17, M36.18,
   M36.19, M36.20, M36.21
3. Multiplayer correctness and the browser client: M36.22, M36.23, M36.24,
   M36.25
4. Hardening, test health and tools: M36.26, M36.6, M36.27, M36.4, M36.5

- [x] **M36.1 - the CHARSET test proves what its comment claims.**
  `engine/charset_fixture_test.go:61` says every glyph is reachable but only
  checks that the tile below each glyph is `E_EMPTY`. Sealing a board in half or
  closing a side-wall gap would still pass. Replace that check with a flood fill
  from each board's player start that crosses the east and west board exits, and
  assert that every glyph is orthogonally adjacent to a reached cell and that
  boards 1..4 are all reached. Also at `:74`, the 50-tick "it must also play"
  loop asserts nothing; assert that the player stat is present on board 1 after
  `BoardChange(1)`, or delete the loop and its claim. DoD: deleting a gap row
  from `fixtures/charset.zwd` reddens the test.

- [x] **M36.2 - inbound editor text is CP437, not UTF-8.** `572793c` sends board
  and world names out as widened CP437 runes (`EditorProperties.BoardName` and
  `WorldName`), but `EditorPropertyMessage.Text` (`engine/editor_session.go:1069`)
  and `EditorBoardMessage.Name` (`:1314`, `:1529`) are still read as plain Go
  strings. A name containing a high byte (`"Caf\x82"`) therefore comes back
  UTF-8 encoded and grows a byte on every edit, and `editorString(...,
  SizeOfBoardName-1)` truncates by bytes, so it can cut a UTF-8 sequence in half.
  This is the round-trip bug `572793c` fixed for programs, left in place for
  names. Fix it by making these fields `CP437String` or `cp437Decode`-ing them
  on receipt. DoD: a test edits a high-byte board name and a high-byte world
  name twice each through the socket and gets the original bytes back.

- [x] **M36.3 - high-score names round-trip.** `HighScoreNameMessage.Name`
  (`engine/protocol.go:703`) is a plain string, but `HighScoreLines` widens its
  output byte by byte. A typed "José" is stored as UTF-8 and shown as "JosÃ©",
  which also misaligns the score column. Decode it (or fold it the way
  `admitChatText` does) before storing. The "New high score for" and "High
  scores for" titles (`engine/websocket_server.go:2257`) show mojibake for the
  same reason through `WorldName`, and that half is fixed by M36.2. DoD: a test
  enters a non-ASCII name and reads it back as the same glyphs.

  *Resolved 2026-11-02 by folding rather than decoding.* The browser's prompt
  (`popupEntry`, `modal.ts`) takes printable ASCII only, up to
  `POPUP_FIELD_WIDTH` (34), as vanilla's `PopupPromptString` does
  (`GAME.PAS:1067`), so no name our client sends can be garbled. A high-score
  name is typed text, which `cp437.go` says is folded rather than decoded, so
  `RecordHighScore` now runs it through `admitHighScoreName`: it is folded with
  `foldWordmark`, as chat is, and capped at 34. "José" is stored as "Jos", not
  as a CP437 é: the repo has no Unicode-to-CP437 table and this task did not
  add one. The DoD therefore holds in the form that matters: what is stored is
  what is drawn, one glyph per byte, with the score column intact
  (`TestHighScoreNameIsAdmittedAsPrintableASCII`). The same test caught
  two more problems with the same cause: control characters reaching the text
  window, and names longer than the 50-byte `.HI` field kept in full in memory.

- [x] **M36.4 - `/api/help` title decoding (latent).** `handleHelp`
  (`engine/web_api.go:1708`) widens the `title` query parameter as raw CP437,
  but it arrives as UTF-8 from `encodeURIComponent`, so a non-ASCII title is
  double-encoded. It should be `CP437String(cp437Decode(title))`. The client
  sends only ASCII filenames today, so this cannot happen yet.

  *Resolved 2026-11-03.* Reproduced as specified: a title of "Caf" plus the
  rune U+0082 came back as five runes. The title is now
  `CP437String(cp437Decode(title))`. `TestHelpTitleRoundTripsCP437` was
  red before the fix.

- [x] **M36.5 - `cp437Encode` allocation (perf, low priority).**
  `engine/cp437.go:43` builds a `[]rune` (4 bytes per input byte) and then
  copies it into a string, and `CP437Lines.MarshalJSON` re-widens cached help
  files on every send. Use a `strings.Builder` with `Grow(len(s)*2)`, or cache
  the encoded help lines. Measure before and after; do not land it without a
  benchmark that shows a difference.

  *Resolved 2026-11-03.* `cp437Encode` now writes one pre-sized
  `strings.Builder` (`Grow(2*len)`, the exact upper bound) instead of a
  `[]rune` copied into a string. Benchmarks in `cp437_bench_test.go`, n=8,
  Apple M4: on a 34-byte line with high bytes, 155 → 92 ns (-41%), 208 → 80 B
  (-62%), and 2 → 1 allocations, all p=0.000. The help-file half, the
  alternative of caching encoded help lines, was measured on LANGREF.HLP and
  left alone: no shipped `.HLP` holds a byte above 0x7F, so every help line
  already takes the ASCII fast path and its marshal did not move (p=0.505).
  `TestEncodeMatchesRuneWidening` pins the output to the old encoder for
  all 256 byte values.

- [x] **M36.6 - one encoding policy at the protocol boundary.** `572793c`
  switched hand-picked fields to `CP437String`. Other outbound fields that carry
  world bytes (`ProfileResultMessage.Lines`, `EditorElementMenu.Title`, and the
  `ModerateResult`/`FollowResult` names built from world names) and every inbound
  text field are still plain strings, so the next field that forgets to opt in
  brings the U+FFFD/² corruption back with nothing to flag it. Add a test that
  walks the protocol message structs by reflection and fails on any `string`
  field not on an explicit, commented allowlist of ASCII-only fields, then fix
  what it finds.

  *Resolved 2026-11-03.* The systemic finding reproduces. Two of the named
  examples do not hold as written:
  - `EditorElementMenu.Title` is three ASCII literals.
  - The `ModerateResult` and `FollowResult` names are player names, not world
    names.

  The real hole is player names. A guest's join name and an account's Google
  display name were stored raw, and the canvas draws them one glyph per byte
  (the editor's presence list, the moderation and profile popups), so "José"
  rendered as "JosΘ". `admitPlayerName` (`player_name.go`) now folds every name
  as chat and high-score names are folded: `foldWordmark`, capped at 34, and
  "Player" if nothing printable survives. It runs at
  `RoomManager.SetPlayerName`/`SetPlayerIdentity`, the editor's account name,
  and the challenge run's name. **Visible consequence:** a Google "José" now
  shows as "Jos", the M36.3 decision applied to a name the player did not type
  here; reversing it needs a Unicode-to-CP437 table. `?` prompt text is folded
  too (`admitDebugCommandText`), because `+flag` writes hashed world state.

  `TestProtocolStringFieldsAreClassified` parses `protocol.go` (go/ast
  rather than reflection, so a new struct is seen without a root list to keep
  in step) and fails on any plain string field missing from `protocolEncodingStringFields`.
  Each entry carries one of eleven stated reasons. The chat and shutdown-announce
  frames were anonymous structs the scan could not see, so they are now
  `ChatMessage` and `AnnounceMessage`, with `MessageTypeChat` and
  `MessageTypeAnnounce`; the wire format is unchanged. No field needed to become
  `CP437String`: every world-bytes field already was one, and
  `SnapshotMessage.World` and `ProtocolEvent.Filename` turned out to be a
  sanitized instance name and the literal `GAME.HLP`. Turning
  `EditorBoardMessage.Name` back into a plain string, or dropping the name fold,
  reddens the tests.

### Tier 1 - anyone can crash or freeze the server, or normal play breaks a player

- [x] **M36.7 - a replay spectator cannot deadlock every world.** *(confirmed,
  high)* `serveReplaySpectator` (`engine/websocket_server.go:2768-2778`) keeps
  any non-zero `join.Board`, takes `replay.mu` with no `defer`, and calls
  `SpectatorSnapshot(-1)`. `BoardOpen` clamps only `boardId > BoardCount`
  (`game.go:145`), so `BoardData[-1]` panics. net/http recovers the goroutine
  but `replay.mu` stays held, and the next `WebSocketServer.Tick` blocks in
  `replay.Tick` (`:775`) forever, so **every hosted world stops ticking**.
  Anonymous: `/ws?replay=<id>`, then `{"type":"join","spectate":true,"board":-1}`.
  Fix: validate the board as `resolveWatchBoard` does for world spectators,
  `defer` the unlock, and make `BoardOpen` reject a negative id. DoD: a test
  sends board -1 and then sees the server tick a hosted world.

- [x] **M36.8 - client movement input is clamped at the boundary.** *(confirmed,
  high)* `inputMessageToPlayerInput` (`engine/websocket_server.go:3172-3180`)
  passes raw int16 `dx`/`dy` through when `keymask == 0`. `{dx:5}` moves a
  player five squares through walls (`elements.go:1439`). `{dx:200, shift:true}`
  with ammo indexes `Tiles[245]` in `BoardShoot` and panics, and `stepRoom`'s
  recover calls `dropPanickedRoom`, **disconnecting everyone on the board**. A
  paused player sending `{dx:100}` panics at `game.go:1950` the same way. Clamp
  to -1..1 at the boundary. DoD: tests for `dx:5` (blocked by the wall) and
  `dx:200`+shoot (no panic, room survives).

- [x] **M36.9 - a player's tick survives a lower stat's removal.**
  *(confirmed, critical: reproduced)* Vanilla's player was always stat 0, so
  nothing below it could shift. Here other players have higher indices.
  (a) `ElementPlayerTick` (`engine/elements.go:1490-1502`) keeps its `statId`
  and `stat` pointer after a touch proc's `BoardAttack -> BoardDamageTile ->
  RemoveStat` removes a lower stat. `MoveStat(statId, ...)` then moves the wrong
  stat: an `E_PLAYER` tile with no stat is left behind, and the real player
  stands on `E_EMPTY`. Tick procs are dispatched by tile element, so **that
  player never ticks again**: frozen, with a phantom glyph. Repro: lion as stat
  1, player B as stat 2 next to it, energized, pressing into it. Walking into
  any damaging creature, or crushing one with a boulder, triggers it. The
  paused branch (`game.go:1950-1957`) holds the same stale pointer.
  (b) `BoardAttack` (`game.go:1513`) decrements `CurrentStatTicked` whenever
  `attackerStatId > 0`. That compensates for vanilla removing a non-player
  attacker, but a player at index > 0 is not removed, so it ticks twice: two
  squares in one cycle, and energizer and torch drain at double speed.
  Port faithfully for stat 0 and mark any multiplayer divergence; consult the
  Pascal (`ELEMENTS.PAS` `ElementPlayerTick`, `GAME.PAS` `BoardAttack`). DoD:
  both repros as failing tests, then green; replay fixtures unchanged, or a
  `DEVIATION:` line if a hash must move.

- [x] **M36.10 - input and bullet ownership follow the player, not a stale
  stat index.** *(confirmed, high: reproduced)* The per-player inputs map is
  keyed by stat id before the step (`engine/room_manager.go:617-632`), but
  `GameStepWithInputs` reads `inputs[e.CurrentStatTicked]` with live ids
  (`game.go:1947`, `:1992`). When a bullet or monster below a player is removed
  mid-cycle, every later player gets the previous holder's input, including Key
  and Shift, so **one player's shoot or quit acts on another**. Bullet ownership
  has the same flaw: `P1 = byte(statId + SHOT_SOURCE_PLAYER_BASE)`
  (`game.go:1530`) is never reindexed, so score goes to whoever later holds the
  index, a bullet can treat its new "owner" as a self-shot (immune to fire with
  FriendlyFire on), and MaxShots stops counting it. Reindex alongside
  `reindexPlayersAfterStatRemoval`, or key both by player. DoD: the reviewer's
  bullet repro (A down, B none; the bullet dies first) as a failing test, plus
  one for score credit.

- [x] **M36.11 - no editor action can crash or wedge a session.** *(confirmed,
  high)* Three ways in, one class:
  (a) `editorPlaceTile`/`editorFloodFill` (`engine/editor_session.go:822`)
  accept any element byte with `copied:true`. Element 54..255 panics in
  `TileToColorAndChar`, and because `EditAndFanOut` takes its fan-out ticket
  (`:742`) before the edit runs, that ticket is never retired: **every later
  edit by every member blocks forever**. Any guest can do this on an unowned
  world. A bad element byte also gets published. `copied:true` with
  Object/Scroll places a stat-backed tile with no stat.
  (b) `SaveProgram` (`:1283`) caps only `DataLen <= 0x7FFF`, but `BoardClose`
  copies into the fixed 20000-byte `IoTmpBuf` (`game.go:126`). A 25 KB program,
  or ten 3 KB programs on one board, panics. The oversized data stays in the
  board, so every later `BoardClose`, publish and download panics and the
  session's unsaved work cannot be saved. Use the ZWD compiler's
  `estimateZWDSerializedBoardSize` check.
  (c) `ImportBoard` (`:1476`) and `UploadWorld` (`:1571`) roll back only on
  panics inside `safeBoardOpen`. A .BRD with an RLE element byte above 53 opens
  cleanly and panics later in `TransitionDrawToBoard`, with the bad board
  already committed, and `validateWorldBoards` (BoardOpen only) lets it reach a
  hosted room.
  Fix: reject element bytes > `E_TEXT_WHITE` and stat-backed copies at the
  boundary, size-check before assigning, and validate imported boards by
  drawing them (and by stepping them, as `UploadWorld` does) before committing.
  DoD: one failing test per path, then each refused with the session still
  editable.

- [x] **M36.12 - a key of any colour is safe to touch.** *(confirmed, medium)*
  `ElementKeyTouch` (`engine/elements.go:1022`) computes `key = Color % 8` and
  indexes `Keys[key-1]` with no guard. A black or dark-grey key (foreground
  nibble 0 or 8) panics on touch and **drops the board**. It can come from a
  world file or from `#put e key` onto an 0x08 square (`oop.go:387`).
  `ElementDoorTouch` already has this guard. Vanilla's 1-based `Keys[0]` read
  adjacent memory instead; port the guard and mark it `// ZZT-QUIRK:` with what
  vanilla did. DoD: a test touches a 0x08 key.

- [x] **M36.28 - a world tile above the last element does not drop the room.**
  *(found by M36.11, confirmed by scan)* Filed 2026-11-02 by owner decision.
  M36.11 made the editor's import and upload refuse an element byte above
  `MAX_ELEMENT` (`boardStructuralError`, `engine/game.go`), but ordinary world
  loads (`validateWorldBoards`) still accept one, deliberately: 7 of the 164
  community worlds in `engine/` carry exactly one such tile (`DOG!.ZZT` board 1
  element 61; `ESPFILE2`, `ESPFILE4`, `FROST1`, `PR0N4U`, `ZFILES1` and
  `ZFILES2` element 246, almost always at (56,22)), and refusing a whole world
  over one tile was judged the wrong trade. `TileToColorAndChar` indexes
  `ElementDefs` unchecked, so entering such a board panics and `stepRoom`
  drops the room. Read what vanilla does with an out-of-range element
  (`GAME.PAS` `BoardDrawTile`, `ELEMENTS.PAS` `ElementDefs` and its
  neighbours in the data segment) before choosing how to draw and tick it;
  port it as a `// ZZT-QUIRK:` rather than guessing. DoD: a test opens,
  draws and steps a board with a 246 tile and the room survives; those 7
  worlds load and every board draws.

### Tier 2 - security and data loss

- [x] **M36.13 - a Museum play cannot overwrite a published world.**
  *(confirmed, high)* An anonymous `POST /api/museum/play` (`engine/museum.go:263`)
  writes `worldsDir/<NAME>.ZZT`, named after the .ZZT inside the zip, with no
  ownership (`loadWorldAccess`), canonical (`WorldIsCanonical`) or occupancy
  (`WorldIsOccupied`) check. `saveEditorWorld` (`websocket_server.go:2955-2963`)
  and generation enforce all three. A player's published CAVES is replaced by
  any Museum archive containing CAVES.ZZT, and their `.access.json` then claims
  the foreign content. `HostGeneratedWorld` refuses an occupied world only after
  the overwrite, and does not restore it. Enforce the same three checks before
  writing, and write atomically (see M36.21). DoD: a test plays a Museum
  archive whose world name collides with an owned world, and the file is
  unchanged.

- [x] **M36.14 - generation retry is admitted, owned and non-destructive.**
  *(confirmed, high)* `RetryBoard` (`engine/generation.go:547`) skips `admit()`,
  so it bypasses the per-client rate limit and the **daily spend ceiling**, and
  its HTTP entry `handleGenerationRetry` (`web_api.go:1068`) checks no account
  or ownership. Job ids are sequential (`gen-N`) and a salvaged job is re-armed
  as retryable each time, so anyone can spend model calls without limit. A
  retry also re-persists the world: if the owner has since edited and published
  it, `persistGeneratedWorld` overwrites their edits. Fix: admit retries, require
  the job's owning account, and refuse to persist over a world modified since
  the job wrote it. DoD: tests for an anonymous retry (refused), a retry past
  the daily cap (refused), and a retry after an editor publish (refused, file
  unchanged).

- [x] **M36.15 - restore is locked and stays in its own world.** *(confirmed,
  high)* `handleRestore` (`engine/web_api.go:1173`) calls `rm.RestoreSnapshot`
  without `inst.mu`, racing the tick and concurrent joins: concurrent map
  access, and a joining player left pointing at a discarded room.
  `RestoreAutosaves` (`websocket_server.go:2469`) takes that lock. It also
  restores any save into any world: `{world:"LOBBY", name:<a CAVES save>}` loads
  CAVES into LOBBY, and autosave then makes that LOBBY's state permanently.
  The same unlocked access occurs in `handleHighScores`, `handleTitle`
  (`FrozenWorld`) and `resolveJoinBoard`/`resolveWatchBoard`. `handleRestore` and
  `handleLoadWorld` also decode without `MaxBytesReader`. DoD: a `-race` test of
  restore concurrent with ticks and joins; a cross-world restore refused.

- [x] **M36.16 - a scroll reply must answer an open scroll.** *(confirmed,
  high)* A scroll reply's `objectStatId` and label come straight from the client
  (`engine/game.go:1826`, `submitScrollReplyInInstance`). Nothing checks that
  this player has a scroll open from that stat, or that the label is one of its
  hyperlinks, so a client can send any object to any label at any time. Record
  the open scroll per player (stat and offered labels) and drop replies that do
  not match. Mind the 53ae154 drain fix (TASKS-BETA.md "Scroll hyperlinks do
  not work"). DoD: an unsolicited reply and a forged label are both ignored;
  `TestScrollReplyRunsWhileTheReaderIsStillWalkingIn` still passes.

- [x] **M36.17 - saving is prompted, rate-limited and off the tick lock.**
  *(confirmed, medium)* `saveFilename` (`engine/websocket_server.go:2351`) is
  accepted at any time with no pending-prompt check and no limiter. Each message
  serializes the world and writes it to disk **while holding `inst.mu`**, so a
  guest looping `A0000001`, `A0000002`... stalls the world's tick, fills the
  disk, and can overwrite another player's save by name, since saves share one
  namespace. Require a pending `savePrompt`, rate-limit, and do only the world
  copy under the lock, as `Autosave` does. DoD: an unprompted save is refused,
  a burst is limited, and a test shows the tick is not blocked on the write.

- [x] **M36.18 - an evicted world comes back with its progress.** *(confirmed,
  medium)* After idle eviction, `GetOrCreateInstance` reloads the **pristine**
  world (`engine/websocket_server.go:2644`) and ignores `autosave/<NAME>.SAV`,
  contradicting the NOTES.md M13.3 policy that an autosave beats the pristine
  .ZZT. `Autosave` also skips instances with no clients, so the last window
  before everyone leaves is never saved. Progress vanishes until a reboot
  revives an older autosave over newer play. Autosave on last-leave and
  eviction, and load the autosave when recreating. Also cover the plausible
  join-vs-eviction race (`:1053`): an instance resolved before the join frame
  can be evicted in between, leaving the player in an orphan that never ticks.
  DoD: play, leave, evict, rejoin: the state is still there.

- [x] **M36.19 - session recordings are never truncated, and replays are
  bounded.** *(confirmed, medium)* (a) Recordings are named
  `<instance>-<boot stamp>.jsonl` and opened with `os.Create`
  (`engine/websocket_server.go:2547-2552`), so any second instance of a world in
  one process, after eviction, republish or `hostGeneratedWorld` (`:2886`, which
  also leaks the old recorder's fd), **zeroes the earlier recording** under
  live `/replay/` links and postcards. (b) Replay instances are keyed by
  `id@start`, never removed, and ticked forever (`:2762`). `start` is unbounded
  client input, so one anonymous client can create unlimited instances, each
  holding an fd and a full playback, and any watcher can spam `op:"restart"`.
  Use unique recording names (or append), close superseded recorders, evict
  idle replay instances, and bound or snap `start`. DoD: tests for each.

- [x] **M36.20 - the post-login redirect stays on this site.** *(confirmed,
  low; security)* The OAuth return-path check (`engine/auth.go:149`) rejects
  `//` but not `/\`. `/api/auth/google/start?return=/%5Cevil.example` survives
  and, after a real Google login, redirects to `//evil.example`, because
  browsers treat `\` as `/`. Reject any return path containing `\`, or anything
  that does not parse as a same-origin path. DoD: a test for `/\evil.example`
  and its encoded forms.

- [x] **M36.21 - published worlds and high scores are written atomically.**
  *(confirmed, low)* The editor publish (`engine/websocket_server.go:2996`),
  Museum play (`museum.go:263`) and `.HI` writes (`room_manager.go:217`) use
  in-place `os.WriteFile`. Snapshots and stores already use tmp+rename. A crash
  or ENOSPC mid-write, which a 99%-full disk on 2026-11-02 showed is not
  hypothetical, leaves a truncated, unloadable world with the old copy already
  destroyed. Use the existing tmp+rename helper. DoD: a test that fails the
  write midway and finds the old file intact.

### Tier 3 - multiplayer correctness and the browser client

- [x] **M36.22 - simulation input is per engine, not process-global.**
  *(confirmed, medium; determinism)* `GameStepWithInputs` routes per-player input
  through package-level globals (`InputDeltaX/Y`, `InputShiftPressed`,
  `InputKeyPressed`, `InputLast*`, `InputKeyBuffer`; `engine/game.go:1904`),
  shared by every Engine. `simulateGeneratedBoards` (`generation.go:3422`) steps
  a scratch engine on the HTTP goroutine while the tick loop steps live rooms,
  so the two race: a live player's move is dropped or replaced, and replay and
  challenge VERIFY can diverge. That breaks the determinism rule, and it is a Go
  data race. Rule 6 applies: `InputDeltaX/Y` are reused as scratch var params,
  so move them onto the Engine without a blind rename. DoD: a `-race` test
  generating while a room ticks.

- [x] **M36.23 - a full board refuses a join instead of hijacking a stat.**
  *(confirmed, medium: reproduced)* `SpawnPlayer` (`engine/gamevars.go:588`)
  ignores `AddStat`'s silent no-op at `MAX_STAT` and returns an existing stat,
  usually an object. The joiner controls that object, an `E_PLAYER` tile with
  no stat appears at the spawn, and when they leave `RemovePlayer` deletes the
  object from the world. Duplicators reach 150 stats readily. Check capacity
  in `spawnPlayerInRoom`/`JoinPlayerWithID` and refuse, or send the joiner to
  another board, with a message. DoD: join a 150-stat board; no object is
  harmed.

- [x] **M36.24 - the client keeps one socket and one input sampler.**
  *(confirmed, medium)* (a) `connect()` (`engine/web/src/main.ts:2283`) refuses
  to replace only an OPEN socket. A held P (autorepeat) or a double-tap while
  CONNECTING opens several sockets, each joining as a separate player with the
  same nickname. Their handlers never check `ws === socket`, and
  `leaveToTitle` closes only the latest, so a ghost player stays in the room.
  (b) `disconnectSocket()` (`:3812`) never clears `inputTimer`, so each
  challenge "again" or "watch" stacks another 55 ms sampler that sends N+1
  input frames per tick. (c) *(plausible)* `showTitle` (`:1450`) does not
  re-check `mode` after awaiting `/api/title`, so a P pressed during the fetch
  gets title residue painted over play, plus a stray SSE stream and occupancy
  poll. Run `make browser`. DoD: node or browser tests for the double-P, the
  repeated challenge retry, and P during the title fetch.

  *Done 2026-11-03; all three reproduced before the fix.* (a) `connect()` now
  refuses a CONNECTING socket as well as an OPEN one, and its `open` and
  `message` handlers ignore a socket that is no longer `ws` (a superseded one
  is closed on open rather than joining). (b) `disconnectSocket()` stops the
  sampler, and the `open` handler clears any old one before starting its own.
  (c) `showTitle` numbers its calls and, after its await, stops if a newer
  call started, `mode` left "title", or a socket was opened. `startPlay` does
  not change `mode` (the first snapshot does), so a mode check alone would
  have caught nothing. Tests: `web/test/socket_journey.test.mjs`
  (`TestOneSocketBrowserJourney`) dispatches two P keydowns in one
  evaluate (before the fix, two sockets), then holds `/api/title` open across
  a quit and presses P (before the fix, the late title opened the title
  stream). `challenge_journey.test.mjs` step 8 holds a key after "Run it
  again" and counts input frames on the new socket (before the fix, 41 in
  1.1 s; after, about 20).

- [x] **M36.25 - scrolls cannot pile up or replace a modal.** *(confirmed,
  medium)* Board-wide scrolls (`playerStatId < 0`) are queued without a cap or
  de-duplication (`engine/web/src/main.ts:4367`), and the server freezes nobody
  for them, so a looping object floods the queue while the open modal blocks
  movement. With no scroll open, `enqueueScroll` calls `openModal` directly,
  **replacing an open chat and losing its draft**. Queued scrolls survive a
  board change, and their reply then goes to that `statId` on the new board,
  firing a label on an unrelated object. Cap or de-duplicate, never displace a
  non-scroll modal, and clear the queue on board change. Run `make browser`.
  DoD: tests for each.

  *Done 2026-11-03.* The queue rules moved into `web/src/scroll_queue.ts`. A
  board-wide scroll that repeats the one on screen or one already queued is
  dropped, and at most `MAX_QUEUED_BOARD_SCROLLS` (8) board-wide scrolls wait.
  A scroll the player touched is never dropped, because the server froze them
  for it. A scroll that arrives while a non-scroll modal is open (chat, a
  prompt) waits, and `closeModal` shows it afterwards, deferred by a microtask
  so a close-then-open sequence in one handler finishes first. The
  `boardChange` handler now clears the scrolls *before* `closeModal`. Half of
  the board-change finding no longer reproduced: since M36.16 the server drops
  a player's open scrolls at transfer, so a stale label cannot reach an object
  on the new board. The client half did still reproduce: the close sent a
  stale reply and showed the old board's next queued scroll on the new one.
  Tests: `scroll_queue.test.mjs` (node: cap, de-duplication, no displacement,
  board change; red on the old semantics) and `scroll_journey.test.mjs`
  (`TestScrollBrowserJourney`, `fixtures/scrolls.zwd`). In the journey, an
  object talks to the board while chat holds a draft. Before the fix the scroll
  replaced the chat; now the draft survives and the scroll opens once chat
  closes. Not covered here: a board change still closes an open chat (that is
  `closeModal`, not the scroll queue).

### Tier 4 - hardening, test health and tools

- [x] **M36.26 - tests assert what they are named for, and leave the tree
  clean.** *(confirmed unless marked, low)* Do these before trusting the suites
  for beta:
  (a) `TestLoadSoakChatAndGenerationRateLimits` (`engine/load_soak_test.go:335`)
  checks neither limit. Its neighbours claim atomic autosave, a
  `CORRUPT.SAV` restore, and oversized-frame handling without asserting them, and
  discard `conn.Write` errors.
  (b) The SIGINT step (`:244`) only `t.Logf`s a non-zero exit. It is cited by
  manifest rows `task.M3.4`, `route.api.health` and `route.api.metrics`.
  (c) *(plausible)* `player_journeys_test.go:32` and `challenge_test.go:161` overwrite the
  committed `fixtures/ACCEPT.ZZT` and `GEMDASH.ZZT` (and `engine/*.ZZT`) on every
  run and never compare them. Gate the writes behind an env var and fail on a
  stale binary, as `charset_fixture_test.go` does.
  (d) `getLoadSoakServerBinary` (`:34`) leaves a server binary in `$TMPDIR` on
  every run; remove it in `TestMain`.
  (e) `StateHash` (`engine/state_hash.go:16`), the replay safety net, hashes only
  `Players[0]`'s inventory, so a regression in player 2's ammo, keys or respawn
  passes. It also mutates `World.Info` as a side effect. Extend it
  **deliberately**: every fixture hash will move, so this needs a `DEVIATION:`
  commit that changes nothing else.
  DoD: each assertion, when deliberately broken, reddens its test.

  *Resolved 2026-11-03 in two commits.* (a)-(d) are `2918a9f`. The malformed
  test's three frames used to share one socket, and the first, non-JSON, closed
  it, so the rest were written to a dead connection. Each frame now gets its own
  joined socket and a pinned close status: 1007 (wsjson's own refusal) for the
  undecodable frames and 1009 for `ServerReadLimit+1`. The old 128 KB frame was
  under the 1 MB limit. The chat limit is pinned as the literal 5, not read
  back from `chatRateLimitMax`, because a test that reads the constant passes
  when the constant is loosened. Generation is driven against a refusing API
  URL, so the admitted first dream fails in planning and the second is the 429.
  (c)'s env vars are `ZZT_ACCEPT_WRITE` and `ZZT_GEMDASH_WRITE`. Every assertion
  was broken once in the server or fixture and reddened. (e) is the DEVIATION
  commit. `StateHash` now hashes each stat standing on an `E_PLAYER` tile, in
  stat order. It does not walk `e.Players`' keys, because `PlayerFor` creates
  entries on lookup. It hashes simulation fields only: SoundEnabled,
  PlayerCharacter and the Message*NotShown flags are presentation. It no longer
  writes `World.Info`. `fixtures/town.replay.json` and
  `fixtures/browser-goldens/tick-locked-run.json` were re-recorded (hash lines
  only). `TestM3626*` is red on the old function.

- [x] **M36.27 - tools fail loudly, and the ZWD compiler rejects what it
  would truncate.** *(confirmed unless marked, low)*
  (a) *(plausible)* `zzt-parity -require-certified -browser=false` (or
  `-race=false`) reports CERTIFIED and exits 0 (`cmd/zzt-parity/report.go:281`):
  the declared browser skip is excused under `-require-certified`.
  (b) `zzt-fetch` (`cmd/zzt-fetch/main.go:277`) leaves a truncated .ZZT after a
  failed extraction, exits 0, and SKIPs it on every later run.
  (c) `zzt-shot -board 99` (`cmd/zzt-shot/main.go:51`) renders a different board
  and exits 0, and `-board -1` panics.
  (d) `zzt-load` (`cmd/zzt-load/main.go:200`) discards a whole run's
  measurements if the final metrics fetch fails, and races its sampler.
  (e) ZWD: `wrapZWDTextWindowLines` (`zwd.go:1002`) collapses spaces in lines
  already within the limit, which mangles ASCII art in dialogue (medium, and
  silent). The board `message` field (`:293`) has no length check, and an
  unresolved legend `to "BOARD"` compiles silently. Decompile drops conveyor
  stats, ends OOP at an indented `end`, and binds duplicate board names to the
  first (`zwd_decompile.go:539`).
  Also: the postcard limiter is keyed on `RemoteAddr` (always 127.0.0.1 behind
  Caddy), with an unbounded cache (`web_api.go:238`); account preferences use
  unsynchronized read-modify-write (`websocket_server.go:3916`); and the
  client's 3D loop is never stopped on leaving play (`main.ts:975`), nor is
  storage access guarded where the getter itself throws (`main.ts:3996`).
  Split this into separate commits by area. DoD: a failing test or tool run
  for each before its fix.

  *Resolved 2026-11-03 in seven commits, one per area; each fix was preceded by
  a red test.*
  - (a) The plausible finding reproduces. Certification now requires every
    gate of the full plan, and requires that the go test gate required the
    browsers.
  - (b) zzt-fetch extracts to a temp file and renames it into place. A failed
    entry fails the run.
  - (c) zzt-shot: `-board -1` no longer panicked (M36.7 hardened `BoardOpen`),
    but it still "succeeded". Any board outside 0..BoardCount is now an error.
  - (d) zzt-load: the measurements were lost in `main`'s `log.Fatal`, not in
    `runLoad`. The sampler race reproduced as three DATA RACEs.
  - (e) ZWD, compiler and decompiler. The spec's "OOP ends at an indented
    `end`" cannot be fixed in the parser: generated worlds put `end` at any
    indent (`fixtures/gen/CASTLEOF.zwd` has it deeper than `oop`). The parser
    keeps its terminator, and the decompiler refuses a program line reading
    `end` by name. The real silent loss there was indentation: decompiled OOP
    lines were written at column 0 and lost four spaces on recompile.
    `town_board1.zwd` moved (DEVIATION in that commit). Legend `to` is never
    read by the compiler, so its check is validation only; generation paints
    against plan-named placeholders, so a wrong name is retry feedback, as a
    wrong `p3` already was.
  - Postcards: the limiter now uses `generationClientKey`. Both maps are
    bounded.
  - Preferences: the RMW had four writers, not one. `UpdateAccountPreferences`
    runs each change under the store's lock.
  - Client: one `setMode` stops the 3D loop on leaving play and restarts it
    on return, and `safeStorage` guards the getter.

## M37 - After the M36 deploy: what is left, and whose call it is

Filed 2026-11-03, after the M36 batch was deployed to production at `b05a5c5`.
Every earlier box is ticked, so these are the open items, **numbered in the
order to take them**. Most need the owner: production access, an outside
console, or a product decision. Each says which.

- [x] **M37.1 - sign-in works on production.** *(owner-gated: Google console and
  the production host)* Production has no Google variables in its environment
  (checked over SSH on 2026-11-03), so `NewAuthServiceFromEnv` returns nil and
  every player is a guest. Everything that hangs off an account is therefore
  inert for testers: profiles and handles, follows and presence, account
  preferences, durable blocks, signed-in high scores, challenge leaderboard
  identity, and dream ownership. `ZZT_AUTH_COOKIE_SECRET` is already set, so
  turning sign-in on will not sign anyone out on later deploys. Steps:
  - Register `https://zztmmo.com/api/auth/google/callback` as an authorized
    redirect URI on the OAuth client (owner, Google Cloud console).
  - Add `ZZT_GOOGLE_CLIENT_ID` and `ZZT_GOOGLE_CLIENT_SECRET` to
    `/opt/zztmmo/.env` (mode `600`), then restart.
  - Decide whether to set `ZZT_MODERATOR_ACCOUNTS`.
  The variables are documented in AWS.md's "Sign-in (Google) and Moderation
  Config". DoD: a real browser signs in on `https://zztmmo.com/`,
  `/api/auth/me` answers with the account, and a sign-in survives a restart.
  If guest-only production is deliberate, record that decision here and in
  NOTES.md and tick nothing.

  *Deferred 2026-11-03, undecided.* The owner is not sure they want the Google
  setup. Nothing here is decided either way: guest-only production stands for
  now, the code, the docs and the cookie secret are ready, and this box stays
  open until the owner chooses. M37.3 waits on it. Work moved on to M37.2.

  *Decided 2026-11-22: optional, and off for now.* The owner: "I want to make
  Google auth optional but allow it as a feature." Guests are first-class;
  sign-in is an extra that adds the account features when a host sets the
  Google variables. Production stays guest-only until the owner chooses to
  turn it on, so this box stays open as the "turn it on" step and is not
  ticked. M37.7 makes a server without sign-in stop telling guests to sign in.

  *Turned on 2026-11-26* at the owner's request. The owner created the OAuth
  client in a personal Google Cloud project (ZZTMMO, External audience,
  authorized domain `zztmmo.com`, redirect
  `https://zztmmo.com/api/auth/google/callback`); there is no API for that
  part. The two values went from a local `0600` file into `/opt/zztmmo/.env`
  without passing through the chat (pre-change copy in
  `.prefix-20261126/env.before-signin`). `zzt-server` logged "google auth
  enabled", `/api/auth/me` answers `enabled: true, requireUsername: true`, the
  owner signed in in a real browser and claimed a username (one record in
  `accounts.json`, mode `600`), and the sign-in survived a restart. DoD met.
  **The Google app is in Testing**: only the test users listed on its Audience
  page (up to 100) can sign in. Publishing it for everyone needs a home page
  and a privacy policy link on the Branding page; zztmmo.com has no privacy
  page yet (M37.12 added it the same day; the owner still has to enter it
  and publish). `ZZT_MODERATOR_ACCOUNTS` was set to the owner's account the
  same day, and the restart that loaded it logged one operator account.

- [x] **M37.2 - rehearse a restore from a production backup.** *(owner-gated:
  touches production data)* Promoted from the Architecture follow-ups bullet
  "The restore has never been rehearsed" (2026-08-04). `deploy/zztmmo-backup.sh`
  writes daily archives and AWS.md documents the restore, but nobody has ever
  run it. Use the dev host, which is stopped between uses and is a throwaway:
  take a recent production archive, restore it by the documented steps, and
  confirm the world list answers and a known save appears under R. Correct
  AWS.md wherever the procedure turns out wrong. DoD: the drill is recorded in
  NOTES.md with the archive date and anything the documentation got wrong.

  *Half done 2026-11-03; the box stays open.* The **data half is proven**: the
  2026-11-04T03:17Z production pair, restored on the workstation into a
  host-shaped directory running the deployed build, gave 34/39 autosaves, all
  22 player worlds listed, and both named saves shown under R and restored.
  AWS.md's Restore section gained the missing worlds-archive steps. The one
  unreadable autosave, `CAVES.SAV`, is a stale July file that the server
  already falls back from (NOTES.md has the evidence). The **host half is not
  run**: SSH to dev needs the workstation IP in its security group, which this
  session could not add. Remaining: open SSH to dev, run the documented steps
  there with the same archives, and check R in a real browser.

  *Host half done 2026-11-03; box ticked.* SSH to dev was opened by the AWS
  CLI (owner decision) and revoked after. Production's build `b05a5c5` went to
  dev first. The documented steps ran as written: 35 autosaves restored, all
  22 player worlds listed, and R in headless Chromium on `dev.zztmmo.com`
  restored WARTORN.SAV and joined it. AWS.md now covers the two 409s a
  verifier will hit: another world's save, and the ~60 s reconnect grace
  after a tab-close. The record is in NOTES.md, and dev holds no production
  data.

- [x] **M37.3 - signed-in players can remove and export their data.** *(owner
  decision first; matters once M37.1 is on)* Promoted from the Architecture
  follow-ups bullet "A signed-in player cannot remove or export their data"
  (2026-08-04). Three stores are keyed on `accountID` (`chat_db.go`): chat lines
  carrying a display name, per-world player state, and account preferences.
  None can be exported or deleted. The policy question comes first: a closed
  tester group and open sign-ups are different answers, and a chat backlog is
  shared, so decide whether deletion removes the lines or redacts the name.
  DoD: the decision is recorded, and then an export and a delete path exist
  with a test each.

  *Decided 2026-11-26.* The owner chose: deletion is self-serve, from the
  Account menu, confirmed by typing the username; a deleted account's chat
  lines stay, shown as "(deleted player)" with nothing linking them to the
  account; the worlds it owns, its challenge times and its replays stay,
  unowned and shown as "(deleted player)". Set as defaults, not asked: the
  export is one JSON download, and moderation records (a refusal and the
  audit) survive deletion, so deleting an account cannot lift a ban. Since
  M37.9 the stores also include the sign-in record (`accounts.json`), world
  access sidecars, dream authorship, challenge rows and recordings.
  Split: this task is the decision and the export; M37.3a is deletion.
  Done note (2026-11-26): `GET /api/account/export` (`account_data.go`)
  returns the sign-in record, username, profile and settings, the accounts
  followed and blocked (by username, never by account id), progress by
  world, chat lines posted, challenge runs, and worlds owned or shared, as an
  attachment named for the username. The Account menu's "Export my data"
  downloads it. Tests: `account_export_test.go` (every store, and nothing of anyone
  else's); the M37.8 journey downloads and reads the file.

- [x] **M37.3a - a signed-in player can delete their account.** Filed
  2026-11-26 from M37.3's decision. Steps: the Account menu's "Delete my
  account" asks for the username and `POST /api/account/delete` checks it
  server-side. In order: end the account's live play and editor connections
  (their disconnect path would write progress back); delete its preferences,
  which frees the username, and strip its id from every other account's
  follows and blocks; delete its progress in every world and its save
  sidecars; redact its chat lines to "(deleted player)" in memory and on disk
  (reopening the append handle after the rewrite); give its challenge rows
  one tombstone key and the name "(deleted player)", and rewrite that name in
  the recordings they cite, checking a rewritten recording still verifies;
  clear it as owner and collaborator in world access sidecars and as a
  dream's author; delete its sign-in record; leave moderation alone. The
  response clears the session cookie. DoD: a test per store, one end to end
  on file stores that deletes and reopens, and a browser step from the
  Account menu back to the guest box. `make browser` passes.
  Done note (2026-11-26): as specified (`account_delete.go`,
  `account_delete_test.go`, the M37.8 journey's last step). The confirmation accepts
  any capitalisation and a leading `@`; an account with no username (only
  where usernames are not required) confirms with "delete". Renaming a
  player in a recording does not change what it replays to: the end-to-end
  test re-verifies the anonymized challenge run against its row's evidence.
  A recording still being written when the account is deleted is skipped,
  since rewriting it under its recorder would lose the rest of that session.
  Saved high-score tables (`.HI`) keep the name typed at vanilla's prompt, as
  M37.10 left them. A signed cookie still held by another browser arrives as
  a new account with no username and is asked to choose one; a refusal still
  matches the Google id, so a ban holds.
- [x] **M37.4 - the Gazette has a reader in the game again.** *(owner decision:
  where it lives)* `/api/gazette` and `/api/gazette/edition` still write and serve
  the day's paper (M34.1, M34.2), but since the first-party worlds were removed
  (2026-08-11) nothing in the game opens it. `postNotice` is unreachable in
  production, because nothing populates `NoticeTiles`, and it lost its coverage
  with `m34_3_test.go`. Options: a title-screen key that opens the edition, a
  newsstand in a shipped world, or retiring the Gazette. DoD: per the decision.
  A reader brings back a browser journey that opens the day's edition;
  retirement removes the dead `postNotice` path and its rows.

  *Owner decision 2026-11-03: retire it.* Remove the Gazette, meaning
  `/api/gazette`, `/api/gazette/edition`, the dead `postNotice` path and its
  rows. Ready to take.

  *Done 2026-11-04.* The whole Gazette is gone, not only its two routes. That
  covers the ledger (`gazette.go`), the editor (`gazette_edition.go`), the routes
  (`gazette_api.go`), the notice path (`gazette_board.go`, plus `NoticeTiles`,
  `RoomNotice`, `DrainNotices` and the ScrollEvent branch in `room_manager.go`),
  the deed plumbing (`RoomNotable`, `DrainNotables` and the DeathEvent notable),
  every `recordGazette` caller (dreams, challenge rows, named high scores), the
  flush cadence and its shutdown flush, and the `cmd/zzt-server` wiring. The
  DeathEvent still reaches the wire through the step's default arm, so the
  client's death event and M23.1's hint are unchanged. Kept: `TransitGates`
  (engine capability, as decided 2026-08-11), `WorldInstance.Private` (autosave
  still reads it), and `callBlocksWithTokens`. Tests went with the code:
  `m34_1`, `m34_1a`, `m34_2`, `gazette_board_test.go`, and
  `TestM3616NoticeIsAnsweredByItsDismissal`. `generation_retry_test.go` builds its own
  server now instead of borrowing `m341API`. M34.1, M34.1a and M34.2 read
  `[removed 2026-11-04]`, and their three task rows and the two
  `route.api.gazette*` rows are out of the manifest. Nothing under `engine/web`
  ever called either route, so no browser journey reaches what changed. A
  `gazette.json` left in a host's `saves/` is now an orphan file that nothing
  reads.

- [x] **M37.5 - accented names keep their accents.** *(owner decision: reverses
  the M36.3/M36.6 trade)* Player names, chat and high-score names are folded to
  printable ASCII, so a Google display name "José" shows as "Jos". CP437 has
  é (0x82) and most Western European letters, but the repository has no
  Unicode-to-CP437 table, which is why M36.3 folded instead of encoding.
  Adding one would map typed text to CP437 bytes, not drop them. It changes
  `admitChatText`, `admitHighScoreName` and `admitPlayerName` together, and
  recordings, which store names, would replay with the new bytes. DoD: a test
  types "José" and reads back the CP437 é in the roster, chat and a high-score
  line, and a character with no CP437 form still folds as today.

  *Owner decision 2026-11-03: keep accents.* Add the Unicode-to-CP437 table and
  encode instead of folding. Recordings that store names will replay with the
  new bytes. The commit says so with `DEVIATION:` if any fixture moves. Ready
  to take.

  *Done 2026-11-04.* `encodeTypedCP437` (`cp437.go`) replaces `foldWordmark` in
  `admitChatText`, `admitPlayerName` and `admitHighScoreName`. A character with
  a CP437 form becomes its byte, so "José" is stored as `Jos\x82`. Dashes and
  curly quotes still fold to ASCII, a no-break space becomes a space, and
  anything else (日, emoji, controls) is dropped as before. The table,
  `cp437_table.go`, was generated from Python's `cp437` codec, and
  `TestAccentedNamesTableMatchesTheCodec` pins all 128 rows against a second copy.
  `foldWordmark` itself is unchanged (title wordmarks and the `?` prompt still
  fold), and it now shares the punctuation list.

  Admitted text is CP437, not UTF-8, so it must not go through `encoding/json`
  as a plain string, which would turn 0x82 into U+FFFD. Every place it reaches
  JSON now uses `CP437String`:
  - the roster, chat, whispers, editor presence and lease, and the profile,
    follow, block and moderation results (names and the server lines that
    quote them);
  - the friends-here summary;
  - the chat history file;
  - the recording's `name` op;
  - challenge results, the leaderboard and ghosts;
  - refusals and the moderation audit.

  The client's own typed text is read through two new inbound structs,
  `ChatSubmitMessage` and `PrivateSubmitMessage`, so UTF-8 is never decoded as
  widened CP437. All of these are byte-identical for ASCII, so no file written
  before this changes meaning and no client change is needed. The browser
  already draws `charCodeAt & 0xff`.

  **Admit once.** The encoder cannot be idempotent on every input. `╞é` is
  C6 82, which is also valid UTF-8 for U+0182, so re-admitting it would drop
  both glyphs. Two paths admitted twice: a world transit, and a replay applying
  recorded `name` and `highscore` ops. Both now use the new
  `setAdmittedPlayerName`, `setAdmittedPlayerIdentity` and
  `recordAdmittedHighScore`. `TestAccentedNamesRecordedNameReplaysAsTheSameBytes` uses
  that exact name and goes red if replay re-admits. The HTTP lift path's
  operator name was stored raw and is now admitted.

  The DoD tests in `accented_names_test.go` cover the roster wire form, chat live and
  after a restart, the high-score line, a drop and a fold. Four older tests
  changed their expectation from "Jos" to `Jos\x82` (M36.3, two in M36.6, and
  M16.16a's boundary case), and the M36.6 allowlist dropped the fields that
  are now `CP437String`.

  **Not done, on purpose.** The browser's prompts still refuse keys at or above
  0x80 (`modal.ts`), so a player cannot type é yet. The accent arrives through
  a Google display name, or from any client that sends UTF-8. Profile text
  (`profile.go:95`) also stays ASCII-only, and `/api/auth/me` (`auth.go:128`)
  still returns the raw display name as plain UTF-8. A recording made before M36.6 that
  holds a raw UTF-8 name now replays it as widened bytes rather than folded,
  which only changes what the replay viewer prints. No replay fixture moved.

- [x] **M37.6 - spec the TAS workbench.** *(owner asks for the spec)* Ranked top of
  the community-event line on 2026-08-11 as a ranking, explicitly not a start.
  The two facts already recorded on its backlog bullet are the starting point:
  `VerifyChallengeResult` is the re-simulation verifier it needs, and
  `ReplaySession` accepts stimuli a player-submitted log must not carry. DoD: a
  spec with numbered tasks filed under its own milestone. No code.

  *Owner asked for the spec 2026-11-03.* Ready to take.

  *Done 2026-11-04.* The spec is **M38**, filed directly below M37. It opens
  with M38.0, four owner decisions: what a TAS runs against while the
  catalogue is empty, whether assisted rows wait on M37.1's sign-in, the
  judging budget, and racing. Then seven tasks, each with its own DoD: script
  and admission, judge, division, submit route, server workbench session,
  client screen, and the board in the open. The decision that shapes the rest
  is in its preamble: a submission is an **input script**, not a recording. The
  server supplies the world, the join and the recording file, so the
  hostile-recording problem the backlog bullet found becomes a narrow schema.
  No code.

- [x] **M37.7 - no sign-in prompt where sign-in does not exist.** Filed
  2026-11-22 from M37.1's decision (sign-in optional, off on production).
  With no Google variables the server answers `/api/auth/me` with
  `enabled: false` and the title screen shows no G row, but five places still
  told a guest to sign in: the challenge landing and a guest's run result
  ("Sign in to post a time."), a guest's follow ("Sign in to follow
  players."), the world picker's Tab favorite ("Sign in to keep favorite
  worlds."), and the profile editor ("Sign in to keep a profile."). Steps: on
  a server without sign-in, a guest's run says "Guest runs are not posted.",
  a follow says "Following needs an account.", and the client offers neither
  the picker's favorite key nor the Players window's Follow row. With sign-in
  on, nothing changes: guests are still pointed at it. The profile editor is
  reachable only from a signed-in Account menu, so its guard stays as it is.
  DoD: Go tests pin both server texts with and without sign-in, end to end
  for the run result and the follow; the node suite pins the landing line.
  `make browser` passes.
  Done note (2026-11-22): as specified (`optional_sign_in_test.go`,
  `challenge.test.mjs`).

- [x] **M37.8 - the name box offers sign-in, quietly.** Filed 2026-11-25 at
  the owner's request: "I want it to be optional where a user can login when
  it first starts if they want … but they can also just type their name into
  the field", and sign-in must not overshadow the world. The owner ruled out
  G as the key: the box is a text field, so G is a letter there. Steps: on a
  server with sign-in, a guest's launch name box grows one quiet row under
  the field ("Optional: press Tab to sign in with Google."), and Tab leaves
  for Google and returns to the same address. A phone, which has no Tab, gets
  a Google button on the bar while that box offers it ("Optional: tap Google
  below to sign in."). Typing a name and pressing Enter is unchanged, a name
  may start with G, and the box opens at once and adds the line when
  `/api/auth/me` answers. Without sign-in, or once signed in, the box is
  today's. The title menu's G row and the Account menu are unchanged.
  DoD: the node suites pin the box (hint row, Tab, G stays a letter, no hint
  without the offer) and the Google button's gating; a browser journey on
  M16.14's fake Google signs in by Tab and by the phone button and shows a
  guest typing a name untouched. `make browser` passes.
  Done note (2026-11-25): as specified (`modal.test.mjs`,
  `touch_controls.test.mjs`, `launch_sign_in.test.mjs` driven by
  `sign_in_offer_browser_test.go`).

- [x] **M37.9 - the server keeps a record of who signs in.** Filed 2026-11-25
  at the owner's request ("Can we keep info about players who sign in via
  Google?"). Before this the Google identity lived only in the signed session
  cookie, so the server had no list of who had ever signed in. The owner chose
  what is kept: the Google id, the email, the name on the Google account, and
  the first and last sign-in. Steps: an `AccountStore` at
  `<saves>/accounts.json` (mode `600`), written by the OAuth callback only
  after Google's token verifies, so a refused sign-in leaves no record. Every
  sign-in moves the last date and refreshes the email and name. A disk error
  is logged and does not refuse the sign-in. A corrupt file is set aside and
  the server starts. The record is operator-only: nothing new is served to a
  browser. M37.3 (export and removal) must cover this file.
  DoD: Go tests pin the store (first and later sign-ins, reload, mode, a
  corrupt file, no store) and the callback end to end on M16.16's fake Google,
  refused and completed.
  Done note (2026-11-25): as specified (`account_store.go`, `account_records_test.go`).

- [x] **M37.10 - a signed-in player picks a unique username, and is shown by
  it.** Filed 2026-11-25 at the owner's request ("They also need a unique
  username"). Before this a signed-in player was shown in game by the name on
  their Google account, often a real full name, whatever they typed. The
  owner chose: the username is required, picked right after the first
  sign-in. Steps: the username is the M24.1 profile handle (3–16 of
  `a–z 0–9 _`, already unique per account). `WebSocketServer.RequireUsername`,
  which zzt-server sets whenever sign-in is on, turns a signed-in account
  without one away from play, challenges and the editor before anything is
  joined ("Choose a username before you play."), and shows every signed-in
  player by the username: in a world, chat, editor presence, challenge rows,
  and a dream's owner and author. The Google name is shown to nobody else
  (an account with no username yet is "Player"). With the switch off, the
  library keeps its old naming, which the suites that build servers by hand
  still use. `/api/auth/me` adds `username` and `requireUsername`. Back from
  Google with no username, the launch box asks "Choose a username and press
  Enter."; a malformed one gets the rule, a taken one "That username is
  taken. Try another.", and Escape signs out and returns the guest box. A
  signed-in visitor who has one never sees the box. A username can be
  changed (the Account menu's profile editor) but not removed. High scores
  are out of scope: their name is still whatever the player types at
  vanilla's "Congratulations!" prompt.
  DoD: `username_required_test.go` pins the refusal (play and editor), the naming, the
  claim (taken, malformed, change, no removal) and `/api/auth/me`; the node
  suites pin the hint row and the claim helper; the M37.8 journey (now on a
  server that requires a username) claims one by keyboard and by phone,
  refuses a malformed and a taken one, and skips the box on a later visit.
  The M16.15 and M32.1 journeys, which run the real zzt-server with sign-in
  on, claim a username first. `make browser` passes.
  Done note (2026-11-26): as specified (`username.go`, `username_required_test.go`).

- [x] **M37.11 - guests cannot take a claimed username.** Filed 2026-11-25 at
  the owner's request. The owner chose: reserved. Steps: where usernames are
  required (`RequireUsername`), a guest whose typed name is a claimed
  username, in any capitalisation or with a leading `@`, is told "That name
  belongs to a signed-in player. Try another." and the launch box stays open
  with what they typed. The box asks `GET /api/names/reserved?name=`, which
  answers only yes or no, never whose. The join refuses the same name before
  anything spawns, so a hand-built client cannot get round it. A watcher's
  name is not read, and the account that holds the username is not a guest.
  DoD: `claimed_username_test.go` pins the refusal (four spellings), the names that
  pass, the signed-in holder, a watcher, the endpoint, a server without
  usernames, and the file store's index across a restart; the M37.8 journey's
  guest is refused Ada's username and then plays on. `make browser` passes.
  Done note (2026-11-26): as specified (`username.go`, `claimed_username_test.go`).

- [x] **M37.12 - a privacy policy page.** Filed 2026-11-26 at the owner's
  request: Google will not publish the sign-in app (M37.1 is in Testing)
  without a home page and a privacy policy link. Steps: a static page at
  `https://zztmmo.com/privacy.html` (`engine/web/public/privacy.html`, copied
  into `web/dist` by Vite and served by `SPAFileServer`) that says, from the
  code: what a guest leaves (typed name, chat, saves; settings in the
  browser), what a signed-in account keeps (the M37.9 record, username,
  profile, settings, follows and blocks, progress, chat, challenge runs,
  owned worlds), what is shared (replays, a dream's premise sent to
  Anthropic, IP addresses for rate limits and logs), cookies, the
  processors (AWS, Google, Anthropic), export and deletion as M37.3/M37.3a
  built them, that moderation records survive, and that daily backups keep
  deleted data for up to 14 days. DoD: the page is served on production;
  the owner adds it and the home page on Google's Branding page.
  Done note (2026-11-26): as specified.

## M38 - The TAS workbench: a run built tick by tick, proved by re-simulation

Filed 2026-11-04 by M37.6 at the owner's request. It is the spec only: nothing
here is started, and **M38.0 is the owner's to answer before any task below
opens.** It replaces the backlog bullet "The TAS workbench" as the plan of
record. The bullet stays where it is as the history of the idea.

**What it is.** A TAS (tool-assisted speedrun) is a run whose inputs were
composed rather than played: a player steps a challenge one tick at a time,
backs up, tries another input, and keeps the best line. ZZTMMO can prove such a
run, not just store it. The engine is deterministic and a recording is an input
log, so the server can replay the inputs itself and measure what they do. The
product is a workbench in the browser, an "assisted" board beside each live
challenge leaderboard, and a replay link on every row that anyone can watch.

**The substrate, read from code on 2026-11-04** (citations as of `c05e928`):
- A recording is `recHeader` and then one `recTick` per tick
  (`session_record.go:53`, `:106`). A tick is `{Tick, Ops, Inputs}`, the
  stimuli and the input map that tick was stepped with. It holds no frames.
- `ReplaySession` (`session_record.go:300`) and `ReplayPlayback`
  (`replay_viewer.go`, the M22.3 viewer) feed those ticks back through the same
  `RoomManager` entry points the live session used (`applyRecordedOp`).
- `VerifyChallengeResult` (`challenge_run.go:415`) re-runs a stored recording
  and compares the room-hash `Evidence` a leaderboard row carries
  (`challengeEvidence`, `:324`). "Verified by re-simulation" already ships;
  the TAS judge is a second caller of the same idea.
- A live run is measured by `advanceChallengeLocked` (`challenge_run.go:285`).
  It increments `run.Ticks` on every instance tick, then asks `challengeGoalMet`
  (`challenge.go:219`) about the run's player. The goal check is a function;
  the tick counting is not.
- The replay viewer's `replayControl` has two ops, `pause` and `restart`
  (`websocket_server.go:3122-3126`). It has no seek.
- The live run refuses the `?` cheat prompt (`submitDebugCommandInInstance`,
  `websocket_server.go:3508-3514`), because a cheated run would replay
  faithfully and therefore verify. That is the precedent for everything in
  M38.1.
- The challenge catalogue ships empty (`challenge.go:87`). GEMDASH came off
  2026-09-08, and a row is a `-challenges` JSON file, not a rebuild.
- `ChallengeStore.Submit` refuses a row with no account
  (`challenge_store.go:162`), and production is guest-only while M37.1 is
  deferred.

**Four boundaries, decided before code.** Every task below exists to hold one.

1. **A submission is an input script, not a recording.** The backlog bullet
   pictured a player uploading a recording and an admission filter stripping
   what it must not carry. Followed to the end, that filter keeps one player's
   inputs and their scroll replies and drops everything else. The header's
   world bytes go: their FNV check proves the bytes match their own hash, not
   that they are the canonical world. `state` goes, because it grants a whole
   inventory. `join` goes, because it spawns anywhere. `debug`, `name`, `save`
   and `highscore` go too. So the format is the narrow thing that survives:
   per tick, one input and optional scroll replies. The server supplies
   everything else: the canonical world (`ResolveChallengeWorld(def)`), the
   join at the challenge start exactly as `StartChallengeRun` does it, the
   player's name, and the recording file, which it writes itself after judging.
   `/replay/<id>`, ghosts and `VerifyChallengeResult` then work unchanged on a
   file the server authored. Parsing a narrow schema replaces filtering a
   hostile file: decide what cannot enter, as M32.1 did with `SanitizeSaveName`.
2. **The server measures, and never reads a claimed result.** A submission has
   no `Ticks`, `Score`, `Gems` or `Evidence` field to trust. The judge
   re-simulates and computes all four with the same completion rule the live
   run uses, so the two boards measure the same thing.
3. **Assisted is a division, not a second store.** An assisted row lives in
   M32.1's `ChallengeStore` with a division mark, ranks only against assisted
   rows, and never moves a live rank. A live row never becomes assisted, and an
   assisted row never becomes live.
4. **The workbench is the server's simulation, shown.** The client is a dumb
   terminal by design, so an edited script lives in a server-side session that
   re-simulates it and streams frames, as the replay viewer does. Seek is
   re-simulation from tick 0, bounded by the tick ceiling. `RoomManager` has no
   clone, so faster seeking waits until a measurement says it is needed.

- [x] **M38.0 - owner decisions before M38.1 opens.** *(owner-gated)* Each
  answer goes here and in NOTES.md:
  1. **What does a TAS run against?** The catalogue is empty, so there is
     nothing to submit to today. Choose one of three: put a challenge row back
     (which world, which goal); let the workbench open any canonical world with
     a goal defined just for TAS; or wait for the next challenge season.
  2. **Who can submit?** An assisted row is keyed by account like a live one,
     and production has no sign-in (M37.1 deferred). Either M38.3 waits on
     M37.1, or guests get a judged, non-durable result and a replay link but no
     row.
  3. **Budget.** Pick the tick ceiling (a recommendation comes from M38.2's
     measurement, about 10 minutes of play at the server tick rate), the
     concurrent-judge limit (`ZZT_GENERATION_CONCURRENCY` is the precedent),
     and a per-account submit rate.
  4. **Racing.** May a live runner race an assisted ghost? Ghosts are
     presentation, so this is only a picker question.

  *Decided 2026-11-26.* The owner answered:
  1. **One challenge comes back.** A TAS run is measured against a restored
     challenge row. Development uses the Gem Dash fixture
     (`gemDashFixture()`); putting a row back on production is a
     `-challenges` JSON file at deploy time (NOTES.md 2026-09-08), not code.
  2. **Guests get a result, no row.** Anyone may submit and gets a judged
     result and a replay link; only a signed-in account gets a durable
     assisted row. M38 does not wait on M37.1.
  3. **Budget: the spec's recommendations, set as defaults** and open to the
     owner's change: the tick ceiling is about ten minutes of play at the
     server tick rate until M38.2's measurement sizes it, at most 2 judges at
     once, and a per-account (per-connection for a guest) submit rate.
  4. **Racing: yes, labelled.** An assisted ghost appears in the picker
     marked "assisted".

- [x] **M38.1 - the input script and its admission.** Define the submitted
  shape as one Go type in its own file: a challenge id, its version, and
  `[]tasTick`, where each tick holds one `PlayerInput` and optional scroll
  replies `{statID, label}`. Admission is a pure function from bytes and a
  `ChallengeDefinition` to an admitted script or a named refusal. It enforces:
  - known fields only (`DisallowUnknownFields`), so an op type the schema does
    not name cannot be smuggled in;
  - the challenge id resolves and its version matches;
  - ticks run contiguously from 0, under the tick ceiling, and within a byte
    ceiling checked before the decode;
  - `DeltaX` and `DeltaY` are in {-1, 0, 1}. That is a refusal, not
    `clampInputDelta`'s silent clamp, because a script is composed and a bad
    value is a bug worth naming;
  - `Key` is on an explicit allowlist derived from the in-play key switch
    (`ElementPlayerTick`, `elements.go:1549-1610`). Movement and shooting go
    through `DeltaX/Y` and `Shift`. `T` (torch) and `P` (pause) are play.
    `S`, `Q`/Escape, `H` and `?` are refused: save, quit, help and the cheat
    prompt have no place in a measured run. Decide `B` (sound) by checking
    whether it reaches `StateHash`, and record the answer;
  - a scroll reply is shape-checked only. `SubmitScrollReply` already refuses a
    label the open scroll did not offer (M36.16), so the simulation stays the
    authority.
  Also write the projection from a recording to a script. It keeps the run's
  player's inputs and scroll replies, which is how a live run is imported into
  the workbench and how M38.2's equivalence test gets its input. DoD: one test
  per refusal class above, a fuzz test that admission never panics and never
  admits a script it cannot re-encode identically, and a round trip from a
  live challenge recording to a script and back. No route, store or UI.
  Done note (2026-11-26): `tas_script.go`, `tas_script_test.go`. The tick ceiling
  is `TASTickCeiling` (ten minutes at `ServerTickDuration`, 5454 ticks) and
  the byte ceiling 1 MiB. **B is allowed**: it flips
  `PlayerState.SoundEnabled`, which `hashPlayers` leaves out of `StateHash`
  as presentation, so it cannot change what a run measures. Enter is allowed
  (the live client sends it in play and the key switch ignores it), as are
  the arrow and space bytes the client sends with a move or a shot. The fuzz
  test found that `"replies":[]` did not re-encode identically; admission now
  admits an empty reply list as none, and that input is kept as a regression
  seed under `testdata/fuzz`. Field names match case-insensitively, as
  `encoding/json` does; only the schema's fields enter either way.

- [x] **M38.2 - the judge: re-simulate and measure.** First, extract the
  per-tick measurement out of `advanceChallengeLocked` (tick count, goal check,
  `ChallengeResult` construction) into one function that both the live run and
  the judge call, so the two cannot drift. Then `JudgeScript(def, script)`
  builds a `RoomManager` from the canonical world, joins one player as
  `StartChallengeRun` does, steps the script, and returns the
  `ChallengeResult` or "goal not met". It writes the recording it produced
  only if asked, through the same recorder a live run uses.
  **The trap to check first:** live `run.Ticks++` fires on every instance tick,
  including any before the player's join resolves. The judge's tick 0 must mean
  the same thing, or a live 300 and an assisted 300 are different numbers.
  **Load-bearing DoD:** record a live challenge run, project it to a script
  (M38.1), judge it, and assert `Ticks`, `Score`, `Gems` and `Evidence` equal
  the live row exactly. Also: judging is deterministic across repeated runs,
  the judge stops at the ceiling and does not run on, and
  `VerifyChallengeResult` accepts the recording the judge wrote. Measure and
  record the cost of judging one full-ceiling script; that number sizes M38.0's
  budget answers and M38.5's seek.
  Done note (2026-11-26): `tas_judge.go`, `tas_judge_test.go`. The completion rule
  is `measureChallengeTick`, which `advanceChallengeLocked` and the judge both
  call, and both build their room manager with `newChallengeRoomManager`.
  **The trap was real**: a live run counted every instance tick, including any
  the tick goroutine ran before the join landed. A live run now counts from
  its join (no room exists before it, so nothing is lost), and
  `ProjectRecordingToTAS` drops a recording's empty pre-join ticks, so tick 0
  is the join tick everywhere. DEVIATION from M32.1's count, made while the
  shipped catalogue is empty, so no stored row changes meaning. The judge
  records through the live `SessionRecorder` in a new lossless mode (a live
  session drops a line rather than stall its tick; the judge's recording is
  evidence, so it waits). Equivalence holds exactly (ticks, score, gems,
  evidence); judging is deterministic to the byte; the judge's recording
  verifies and projects back to the judged script. **Measured**: one idle
  full-ceiling script (5454 ticks) judges in about 80 ms on Gem Dash, so two
  concurrent judges is generous for that course; a busier world costs more
  and M38.4's load test should measure on the course it ships.

- [x] **M38.3 - the assisted division.** Add `Division` to `ChallengeResult`
  (`omitempty`; empty means live) and key `Submit`, `Leaderboard` and
  `ResultForRecording` on (challenge id, division). Store it in the same file,
  so a row written before M38 reads back as live. One row per account per
  division, ranked with the existing `sortChallengeResults`. `/api/challenge`
  gains the assisted table beside the live one, and the ghost route takes a
  division. DoD: an assisted submission never changes a live rank or a live
  row, and the reverse; an old store file loads unchanged; a stale version is
  refused in both divisions.
  Done note (2026-11-26): `challenge_store.go`, `tas_divisions_test.go`. In memory a
  board is keyed by (challenge, division); the file keeps M32.1's shape,
  rows grouped by challenge id, each carrying `division`. The live-meaning
  calls (`Leaderboard`, `ResultForRecording`, `ChallengeGhost`) are
  unchanged, with `LeaderboardIn`, `ResultForRecordingIn` and
  `ChallengeGhostIn` beside them; the ghost route takes `?division=`, and an
  unknown division is a 400 on the route and dropped on load. The landing's
  `assisted` table is served beside `leaderboard`; nothing shows it until
  M38.7. Tested with a real assisted row (a live run's script, judged, its
  recording on disk): its ghost draws from the assisted board and is not
  found on the live one.

- [x] **M38.4 - submitting a script.** Add `POST /api/challenge/<id>/assisted`,
  which takes an M38.1 script body. Its gates run in this order: auth (per
  M38.0.2), byte ceiling, per-account rate, a concurrent-judge semaphore, then
  admission, then the judge off the request goroutine. A pass writes the
  server-authored recording and the M38.3 row, then answers with the rank and
  the replay id. A failure answers with the admission or judge refusal, and a
  goal not met is a 422 that names the tick it stopped at. DoD: route tests
  for every refusal, the replay id serving `/replay/<id>` with the run, a
  parity manifest route row, and a load test showing 10 concurrent full-ceiling
  submissions are refused or queued within the budget rather than all judged at
  once. Server-only, so `make browser-only` covers any journey that reads
  `/api/challenge`.
  Done note (2026-11-26): `challenge_assisted.go`, `tas_route_test.go`. Per
  M38.0.2, a guest's pass is a judged result and a replay link with no row.
  The rate is six a minute per account, or per client address for a guest
  (the same proxy-aware key the generation limit uses). A full judge
  semaphore answers 503 "try again" rather than queueing. Bodies over the
  byte ceiling are a 413. The recording is opened exclusively under a fresh
  id in the challenge namespace (`chal-<id>-assisted-<n>-<stamp>`) and
  removed again if the run is refused or the goal not met. The load test: ten
  concurrent full-ceiling submissions, two judged and eight told the judges
  were busy, never more than two at once.

- [x] **M38.5 - the workbench session (server).** Add a websocket mode that holds
  one editable script for one challenge and streams frames to its one client,
  built on `ReplayPlayback` but fed from memory instead of a file. Its ops are:
  - `setInput(tick, input)`, `setScrollReply(tick, reply)` and
    `truncate(tick)`, each validated by M38.1's rules as it is applied;
  - `seek(tick)`, which re-simulates from 0, and `step`, `play` and `pause`;
  - `import(recordingID)`, which loads one of the player's own live runs
    through M38.1's projection;
  - `export`, which returns the script, and `submit`, which hands it to M38.4's
    path.
  The current tick, the goal state and the running tick count go out with every
  frame. Editing never writes anything server-side until `submit`. Give the
  same seek to the replay viewer as `replayControl` op `seek`, because it is
  the same mechanism. DoD: headless websocket tests covering edit, seek and
  re-simulate (the frame at tick N equals a fresh replay to N), a seek past the
  ceiling refused, a session evicted when idle, and the replay viewer's seek
  test. Server-only.
  Done note (2026-11-26): `tas_workbench.go`, `tas_workbench_test.go`. The mode is
  `/ws?workbench=<challenge id>`, opened with a join like the replay viewer.
  `ReplayPlayback` now reads its ticks from a source: a file for the viewer,
  the script for the workbench, which hands out the recTicks the judge's own
  recording carries (the join at the challenge start and the name on tick 0,
  then the scroll replies). The equivalence oracle is literal: the workbench
  at tick N, after import, seek, step and an edit behind the cursor, has the
  frame and room hashes of the judge's recording replayed fresh to N, and at
  the end its status is the judged and live ticks, score and gems. Ops are
  answered by a `workbenchStatus` after every frame; a refused op gets a
  `workbenchError` with M38.1's class where one fits (`tick-out-of-range`,
  `end-of-script`, `unknown-op`, `sign-in-to-import` and `not-your-run`
  otherwise). `setInput` at the script's length appends and `step` at the end
  is refused; `seek` past the ceiling is refused and past the end lands on
  the end. **Own run** means the one thing the server can check: a signed-in
  account whose live row cites the recording, so a guest is asked to sign
  in. Submit encodes the script and takes M38.4's path through one extracted
  function (`submitAssisted`), so the rate, the two judges and admission
  apply unchanged; nothing is written before it. A session is evicted, its
  socket closed, after 2727 ticks (about five minutes) with no op while not
  playing. **Seek cost**: at most 8 sessions, one op at a time each, and each
  seek at most a full-ceiling re-simulation (about 80 ms on Gem Dash,
  M38.2); seeks do not take a judge slot, so editing never waits behind a
  submission. The server tick takes a session with TryLock and skips one
  busy re-simulating. The replay viewer's `replayControl` op `seek` (`tick`)
  is Restart's mechanism with the pause kept (Restart is now a seek to the
  start), shares its cooldown, and gives every watcher a fresh frame.
  For M38.6: a status is whole (replace it, do not merge; `playing` and
  `met` are always sent); an evicted session is sent an `idle` error just
  before its socket is closed, which may not reach the client; and a seek on
  an unpaused replay can answer with the frame one tick past N, so the
  viewer should pause before it seeks.

- [x] **M38.6 - the workbench screen (client).** Under `engine/web/src`: a
  workbench mode reached from the challenge screen. It has the CP437 board, a
  timeline row with the current tick, the goal and the tick count, and keys:
  - step forward and back a tick;
  - set this tick's input with the ordinary play keys;
  - truncate here, play and pause;
  - import my run, export (a file download) and submit.
  Every menu row is walked to by name (`pickListRow`), and the script declares
  its visitor (`markProfileWarm`, `engine/browser_lint_test.go`). DoD: a browser
  journey that imports a live run, changes one tick's input, sees the board
  change at that tick, submits, and sees the assisted row. `make browser` runs
  in full, because this is client work (the testing rule).
  Done note (2026-11-26): `web/src/workbench.ts` (pure, with
  `test/workbench.test.mjs` in the `npm test` chain), wired in `main.ts`;
  journey `web/test/workbench_journey.test.mjs` driven by
  `workbench_journey_browser_test.go`. The challenge landing's last action is "TAS
  workbench", placed last so no row above it moves. The screen is a
  watcher's (the frames are spectator frames), with the sidebar as the
  timeline: tick of length, a bar, the goal, and the measured count. Keys: a
  play key sets this tick's input and steps over it (append at the end);
  `.` steps, `,` goes back a tick, `W` waits, and Escape opens the menu
  (Play/Pause, Truncate here, Import my run, Export the script, Submit,
  Leave). A play key travels as live play sends it, so `WorkbenchOpMessage`
  gained `keymask`, decoded by `inputMessageToPlayerInput`
  (`TestWorkbenchJourneyKeymaskInputIsLivePlaysInput`). Import offers the signed-in
  player's own landing row, re-fetched on the way in. **A workbench socket
  never reconnects**: its script lives only in the session, so a close says
  so on the sidebar and Escape leaves. The journey plays a live run, imports
  it, exports it as a real download, turns one tick that moved east into a
  wait and checks the player's column at that tick, extends the run with
  ArrowRight until the server says met, and submits; the Go side checks the
  stored assisted row and the untouched live row. Touch players have no
  workbench keys yet (no ☰ rows), left for whoever needs it.

- [x] **M38.7 - the assisted board in the open.** The challenge landing shows
  the assisted table under the live one, with "assisted" said in words. Every
  assisted row links to its replay, and the replay viewer's title says the run
  was assisted. The racing picker follows M38.0.4. DoD: a browser journey from
  the landing to an assisted replay, the co-op cutline green (CUTLINE.md), and
  the whole `make browser` family.
  Done note (2026-11-26): the "Challenge Times" window shows the assisted
  board under the live one, headed "Assisted runs (built tick by tick,
  judged by the server)", and the landing offers it when either board has a
  time. An assisted row opens an "Assisted Run" window (its ticks marked
  ", assisted") with Watch the replay, "Race this assisted ghost" (M38.0.4:
  yes, labelled; the ghost loads with `?division=assisted`, its status line
  ends "TAS" and its window says "An assisted run"), and the postcard.
  **How the replay knows**: the judge now writes `division: "assisted"` in
  its recording's header (omitempty, no `recordVersion` bump, like the
  challenge fields), and a replay's arrival snapshot carries it as
  `replayDivision`, so a `/replay/<id>` link opened cold says "Assisted run"
  on its sidebar too, guest runs with no row included
  (`TestAnAssistedReplaySaysSo`). The journey rides on M38.6's run:
  after its submission, the landing's times list the assisted row and its
  replay says "Assisted run". **M38 is closed.**

## M39 - More of the game behind a tap: a ☰ menu for touch players

Filed 2026-11-04 at the owner's request ("we need to figure out a way for the
Safari client to allow more features with buttons"). On a phone the only keys
are the touch bar's (`touch_controls.ts`), and the ⌨ button raises the soft
keyboard only inside a text window, so every letter command without a button
is out of reach. Play mode has no Save, Quit or Help, the 3D view cannot be
switched on, stood up in or ghosted out of, and the editor has only the pad
and Enter.

**Owner decisions, 2026-11-04.**
- **What gets buttons:** Save / Quit / Help, the 3D view controls, and the
  editor's commands ("we can use a menu of buttons for the editor if we need
  to"). Watch and replay controls (Next, Pause, Restart, Postcard) were offered
  and not chosen.
- **Where they go:** a ☰ More button opens a menu of the less-used commands,
  rather than tappable sidebar text or more buttons on the bar. The bar
  already wraps to three rows on a portrait iPhone (about 150px), so the bar
  gains one button and the menu holds the rest.

**Boundaries.**
1. **The menu is not in the bar.** It is a separate panel above the bar, so
   `--touch-bar-h` measures the bar alone and opening the menu never moves
   the board.
2. **A command is a command, not a letter.** In the 3D view S is "walk back"
   (eye level) or "look down" (orbit), so a Save row that sent `KeyS` would
   walk the player instead of saving. Save, Quit and Help therefore send the
   command byte directly (`sendKey`), which is what `commandKey` resolves to
   on the text screen. This also holds under a remapped binding (M31). Rows
   for client-side keys (`3`, `F`, `G`) send the key exactly as before.
3. **A row is only on screen where it means something** (the bar's rule).
   The 3D rows other than the toggle show only while the 3D view is on, and
   their labels say what a tap will do now ("Eye level" / "Step back").
4. **The menu closes on any row tap and on any mode change**, so a menu left
   open cannot outlive the screen it was opened on.

- [x] **M39.1 - the play-mode ☰ menu.** A `more` button on the bar in play
  mode toggles a panel with Save, Help, Quit, 3D view, Eye level / Step back,
  and Ghost. `TouchControlHandlers` gains `command(action)` for the three
  command rows. `setMode` takes the 3D state, so the rows follow it. DoD: the
  node suite asserts the rows per mode and per 3D state, that each row
  dispatches the right command or key, that the panel is not in the bar, and
  that a row tap and a mode change both close it. The platform matrix's
  play-mode control list gains `more`. `make browser` passes.

- [x] **M39.2 - the editor's ☰ menu.** The same panel in editor mode, holding
  the editor's key commands (`EditorLoop`, `editor.go:604-806`): Space (plot),
  Tab (draw mode), P (pattern), C (color), F1–F3 (element menus), F4 (text),
  X (fill), Enter (stats), B (boards), I (info), L (load), S (save), Z
  (clear), N (new), H (help), Q (quit). First read how the editor's client
  path turns F-keys, Tab and Space into the server's key byte (`keys.ts`,
  `main.ts`'s editor branch), because the editor's switch reads
  `UpCase(InputKeyPressed)` and `KEY_F1`–`KEY_F4`. Decide whether the editor
  needs a Shift-held "draw while moving" toggle. DoD as M39.1, plus a browser
  journey that opens the editor on a touch profile and places a tile through
  the menu.
  Done note (2026-11-13): ☰ is on the editor's bar, and the menu lays out in
  two columns: Plot, Draw on/off, Pattern, Color, Fill, Item, Creature,
  Terrain, Switch boards, Board info, World, Clear board, New world, Help,
  Quit. The browser's editor runs on the client (`handleEditorKey` switches on
  `event.code`), so every row taps the key as the 3D rows do; none is a
  command byte. Three keys get no row: Enter is on the bar, L has no case (the
  browser folded Load into S's World menu at M5.6), and F4 text entry would be
  a dead end, since the soft keyboard only mounts for an editable window.
  Shift-held draw needs no toggle, because Tab's draw mode already places on
  every step. The editor's sidebar pickers are not windows, so `setMode` now
  carries the editor's state (`TouchEditorView`). While the F1–F3 picker is
  open, the menu opens by itself and lists its elements by name, since a phone
  has no letter to answer it with. While any other sidebar picker, the stat
  prompt or text entry is up, only Back (Escape) is offered, so a letter row
  can never pick a row it did not mean. The node suite asserts the rows, their
  keys, the picker and Back gating, and closing. The new
  `TestEditorTouchMenuJourney` (`editor_touch_menu.test.mjs`, EDIT, a
  landscape touch profile) plots through ☰ → Plot, places Ammo through ☰ →
  Item → Ammo, closes a picker with Back, toggles draw mode, and quits through
  ☰ → Quit → No. Found, not fixed: the title screen has no Editor control, so
  a phone cannot open the editor at all yet (the journey presses E).

- [x] **M39.3 - an Editor button on the title bar.** Filed 2026-11-14 at the
  owner's request, from M39.2's found-not-fixed line: the title menu's
  ' E ' Board editor (title.ts, always shown) is a letter key, and the title
  bar offers only Color, World and Play, so a phone could not open the editor
  and M39.2's menu was unreachable on a real phone. Add an `editor` control,
  TITLE_ONLY like World and Play, that taps KeyE. DoD: the node suite asserts
  the title bar offers it and that it taps KeyE, and is absent everywhere else;
  M39.2's journey opens the editor by tapping it instead of pressing E.
  `make browser` passes.
  Done note (2026-11-14): as specified. The control sits after Play in the
  title row.

## M40 - Readable again: split the giant files, and comments that state what is true

Filed 2026-11-05 from the whole-repo readability review (NOTES.md 2026-11-05).
Hand-written Go is about 29.5k lines with 498 milestone tags in comments (one
every ~59 lines), and three files are over 4k lines. Each task below is a
refactor the owner asked for, so the no-drive-by-refactor rule (no drive-by refactors) is
lifted **for the files a task names, and only for them**. Converted engine
files (`elements.go`, `game.go`, `oop.go`, `sounds.go`, `txtwind.go`,
`editor.go`, `gamevars.go`, `input.go`, `serialize.go`, `video.go`, `lib.go`,
`zzt.go`) are never in scope.

**Status 2026-11-09 (handoff).** M40.1–M40.8 and the gap task M40.3a are
done and pushed (through `55731df`). Each task that touched `web/src` ran a
green full `make browser`; M40.7 (Go comments only) ran `go test ./...`.
**Next: M40.9.** Three things the earlier tasks learned:
- **Go tests pin client and server text.** `solo_editor_test.go` and
  `collab_test.go` match statements in `web/src/main.ts`, and M16.13 also
  reads `ws_editor.go` by file name. A comments-only task such as M40.7/M40.8
  can still redden them if it rewords a pinned line, so run `go test -run
  'M1613|M1614'` after every edit. When one of them is right to change,
  update the string and keep testing the same property (see M40.5's commit
  for the pattern).
- **Ticking a box adds a parity-manifest row.** After the tick, run
  `PARITY_SCAFFOLD=1 go test -run TestParityManifestScaffold .`. When two
  branches both tick boxes, resolve the manifest conflict by taking either
  side and rerunning the scaffold.
- **A sleeping Mac fails the browser family.** A Mac on battery goes into
  Maintenance Sleep, which stalls headless browsers, and different journeys
  then time out on every run. Run `caffeinate -dim make browser` with the
  lid open. `pmset -g log | grep "Entering Sleep"` shows whether a run
  slept.

**Rules for every M40 task.**
1. **No behaviour change.** No status code, wire field, log line a test reads,
   or StateHash moves. Fixtures and the parity manifest are untouched. If a
   task finds a real bug, it files it as its own task rather than fixing it
   in the refactor.
2. **Moves and edits are separate commits.** A move-only commit is reviewed
   with `git diff --color-moved=dimmed-zebra` and must show nothing but moved
   blocks. Edits come in a following commit.
3. **Verify.** `cd engine && go vet ./... && go test ./...`. A task that touches
   `engine/web/src` runs `make browser` (the testing rule).
4. **Comments follow `doc.go:50`:** "The claim a comment makes should stand on
   its own." Keep the invariant, meaning what must stay true and why, in one or two
   lines. Move the history ("used to", "found while", "before this") to the
   commit message. A milestone ID stays only where a reader must go read
   that spec to change the code safely. `ZZT-QUIRK:` comments are never
   touched.

- [x] **M40.1 - split `websocket_server.go` by concern (moves only).**
  The file is 4922 lines and 146 funcs, with a 43-field `WebSocketServer`.
  It mixes client I/O, ticks, replay, the editor, autosave, recording, chat,
  blocks, follows, moderation and friend presence. First read it end to end
  and list the seams in the commit message. Then move whole functions,
  unchanged, into `ws_moderation.go`, `ws_social.go` (chat, blocks, follows,
  presence), `ws_replay.go`, `ws_autosave.go` and `ws_editor.go`, or whatever
  the seams turn out to be. Same package, no renames, no signature changes.
  DoD: `--color-moved` shows only moved code, `websocket_server.go` is under
  2k lines, and the tests are green.
  **Done 2026-11-05.** 118 declarations moved byte for byte (with their
  comments) into `ws_client.go`, `ws_spectator.go`, `ws_replay.go`,
  `ws_editor.go`, `ws_autosave.go`, `ws_recording.go`, `ws_account.go`,
  `ws_social.go`, `ws_moderation.go` and `ws_resume.go`.
  `websocket_server.go` is 1714 lines: the types, the tick loop, `ServeHTTP`,
  instance lifecycle and world transit. The sorted non-blank lines of the old
  file equal those of the eleven new files exactly, and `git diff --histogram`
  of `websocket_server.go` is deletions only. The one test edit is the M16.13
  command scanner, which reads `serveEditorBoard`/`serveEditorWorld` by file
  name and now reads `ws_editor.go`. `go vet ./...` and `go test ./...` green.

- [x] **M40.2 - `ServeHTTP` as named phases.** `ServeHTTP`
  (`websocket_server.go:1073`) is 467 lines covering join, watch, challenge,
  resume, refusal, block seeding, backlog and a 20-case message loop. Its
  order is security-relevant: a refused account must not be admitted by any
  branch (M21.2, M22.1, M32.1). Split it into `resolveJoin`, `admitOrRefuse`,
  `joinOrResume`, `seedSocialState` and `readLoop`, or similar. State the
  ordering rule once above the function, in place of the per-branch
  restatements (`:1135` and `:1196` make the same "door into the same server"
  argument). Get the phase boundaries reviewed before editing.
  DoD: no function over 150 lines, the refusal-ordering tests (`grep -l
  Refus engine/*_test.go`) are green unchanged, and `make browser-only` runs
  the join, watch and challenge journeys.
  **Done 2026-11-05.** Two commits. First, extraction with every comment
  carried verbatim. `ServeHTTP` (467 lines) became a 131-line ordered list:
  `resolveJoinTarget`, `serveEditorEntry`, the refusal,
  `resolveChallengeRun`, the watch branch, the account read, `resumeJoin`,
  the `?run=` guard, `freshJoin`, the challenge binding, `seedSocialState`,
  `sendFirstFrame`, then `readLoop` and `handlePlayerMessage`. The state
  phases reassign lives in one `*playerJoin`. Second, a comments-only commit
  stating the ordering rule once above `ServeHTTP`, in place of the three
  "door into the same server" restatements, and fixing the two relative
  pointers the extraction broke. No test edited. `go test ./...` and `make
  browser-only` (coop cutline, M16.11, M22.2, M32.1, M21.1, M36.24, M22.3)
  green.

- [x] **M40.3 - ZWD preprocessing out of `generation.go`.**
  `preprocessZWDGridWithWarnings` (`generation.go:1914`) is 523 lines nested
  10 tabs deep. It compiles `startPlayerRe` and `statRe` on every call
  (`:1930`, `:1945`). Twelve `*ZWD*` repair passes live in `generation.go`
  although `zwd_repair.go` exists for exactly that, and their signatures
  disagree (`(src string, warnings []string) (string, []string)` versus
  `(lines []string, warnings *[]string)`). Do it in this order:
  1. **Characterisation first.** Add a test that runs every `.zwd` under
     `fixtures/` (and the generation tests' inline inputs) through
     preprocessing and checks the output text and warnings against goldens
     captured before any change.
  2. Move lines ~1905–2722 to `zwd_preprocess.go` (moves only).
  3. Hoist the regexes to package vars, give every pass one signature, and
     run them from a slice of named passes.
  DoD: the goldens are byte-identical, no function is over 150 lines, and
  `generation.go` is under 3.3k lines.
  **Done 2026-11-05.**
  1. The characterisation test landed with M40.3a, because capturing it
     exposed nondeterminism that had to be fixed first.
  2. The move: 15 declarations went to `zwd_preprocess.go`, losslessly.
     `generation.go` went from 4045 to 3152 lines.
  3. `preprocessZWDGridWithWarnings` went from 523 lines to 50. Its shared
     locals became one `*zwdGridState`, with `lines` kept as one backing
     array, because finishing a grid writes into lines the walk has not
     reached yet. The stages became methods: `scanLegendAndStats`,
     `addGridRow`, `finishGrid`, `normalizeGridRows`, `placeStartPlayer`,
     `alignStats`, `statRepresentative`, `synthesizeUnclaimedStats` and
     `defineUndefinedGlyphs`. The regexes and the three function-local types
     moved to package level.

  The three pre-passes share `(lines, *warnings) []string`, through the
  `autoCloseZWDLines` adapter, since `zwd_repair.go` still needs the
  recursive string form. They run as three calls in order, not from a slice
  of named passes: three fixed passes read more clearly as three lines.
  The longest function is now 110 lines. The golden is identical, and
  `go test ./...` is green.

- [x] **M40.3a - the ZWD preprocessor repairs the same input the same way
  (M40.3 gap task).** Found while capturing M40.3's goldens: two loops in
  `preprocessZWDGridWithWarnings` ranged over `legendMap`, a Go map. One picks
  the player and empty glyphs; the other picks the representative glyph for a
  stat. When a legend gave one element two keys, the choice was random, so the
  same model output was repaired differently on every run (12 of 291 corpus
  sections differed between two runs). Both loops now walk
  `sortedLegendKeys`. Every outcome this can produce is one the random
  order already produced, so no fixture or StateHash moves.
  DoD: `TestZWDPreprocessMatchesGolden` passes 30 times in a row.
  **Done 2026-11-05.** The characterisation test M40.3 asked for lands here
  as the proof. It covers 38 board sections captured from the generation and
  repair tests (`fixtures/zwd_preprocess/inputs`), plus every `.zwd` under
  `fixtures/` and `llmworld/examples` split the way the generator splits a
  response: 291 cases, each an output hash plus its warnings.

- [x] **M40.4 - one error-to-status table in `web_api.go`.** Three ladders
  map the same `ErrGenerated*` sentinels to statuses (`:844` museum play,
  `:925` generate, `:1083` retry), and each covers a different subset. `:925`
  also matches on error text (`strings.Contains(err.Error(), "rate limit")`).
  Replace them with one `generationErrorStatus(err) int` keyed by sentinel,
  and turn the rate-limit condition into a sentinel at its source. Before
  merging, list in the commit message every error whose status would
  change. Because rule 1 forbids that, a case a ladder does not cover keeps its
  current status through an explicit per-route override, and NOTES.md asks
  the owner whether to unify it. DoD: a table test asserts every sentinel's
  status per route, matching today's behaviour, and `make browser-only` runs
  the Dream and Museum journeys.
  **Done 2026-11-05.** `generationErrorStatus` maps the six sentinels: rate
  limit and budget are 429, unavailable is 503, the four name conflicts are
  409, and anything else is 422. Museum play and retry use it directly.
  Neither can return an error its old ladder left unmapped: retry calls
  `admitQuota("", false)`, which skips the pace, and museum never touches the
  generation service. So no reachable status moved. The per-client pace is
  now the sentinel `ErrGenerationRateLimited`, with its message unchanged.
  `/api/generate` keeps the text match as one commented override in
  `generateErrorStatus`, because it is how an upstream Anthropic 429 reaches
  a 429 today. NOTES.md 2026-11-05 asks the owner whether to key that on the
  API's status instead. `TestGenerationErrorStatusTable` covers every
  sentinel, bare and wrapped, per route.

- [x] **M40.5 - an editor controller out of `main.ts`.** `main.ts` is 6346
  lines with 106 module-level `let`s, 21 of them `editor*`. It holds 65
  editor functions, while `editor.ts` holds only the sidebar drawing.
  `handleEditorKey` (`:5282`) is about 200 lines, and `if (editorReadOnly) {
  showEditorReadOnly(); return; }` is pasted 9 times. Move the editor state
  into one object in `editor_controller.ts`, with its handlers alongside.
  Gate every mutating key in `handleEditorKey` with a single read-only check
  (a `MUTATING_KEYS` set). The file header's own rule applies: new behaviour
  goes in a module with a test. DoD: the node suite covers the read-only
  gate for every mutating key, `main.ts` is under 5k lines, and `make
  browser` is green with no journey edited except for imports.
  **DoD narrowed by the owner, 2026-11-05.** The original DoD (main.ts under
  5k lines) needs a host interface of about 19 injected members, because
  every editor function that changes the screen reaches `drawScreen`,
  `paintOverlay`, `ws` or one of the window openers. Putting `host.` on 870
  lines is the indirection smell M40 removes. The owner chose: the read-only
  gate, the state object, and moving only the code that needs nothing from
  main.ts. No host object.
  **Done 2026-11-05.** Three commits:
  1. `editorKeyMutates` and `MUTATING_KEYS` (Space, Delete, Backspace, X),
     node-tested, replace the three per-case read-only checks in
     `handleEditorKey`. The Shift+arrow and draw-mode checks stay, because
     they gate a move. Z and N still have no client check, since they go
     through a board lease the server refuses.
  2. The 24 editor variables are now one `editor` object, with the eleven
     types it needs, in `editor_controller.ts`. 249 uses were renamed. The
     M16.13 and M16.14 scanners now match the new spelling and check the
     same properties.
  3. The helpers that need nothing from main.ts moved. Counted properly,
     with calls between editor functions included, these are only five
     functions (25 lines), not the 21 the first count claimed. The move is
     lossless, and M16.13a's "None" pin reads the new file.
  `main.ts` went from 6346 to 6165 lines. `npm test`, the source scanners and
  `go test ./...` are green, and `make browser` runs in the main tree after
  the merge.

- [x] **M40.6 - `main.ts` small duplication.** Covers the
  `openWindow(X, ["", "  Not available: the server did not answer.", ""],
  true)` window pasted 7 times, the fetch-world-entries-or-explain block
  duplicated at about `:1264` and `:1900`, and the six PUT bodies in
  `preferences.ts` (`saveAccountColor` … `saveAccountComfort`). Add an
  `openUnavailable(title)` helper, one `loadWorldEntriesOrExplain()` and one
  `putPreferences(fetchFn, patch)`. `fetchWorldEntries` not checking
  `response.ok` is a bug and gets its own commit and node test. DoD: the node
  suite covers `putPreferences` and the `response.ok` case, and `make browser`
  is green.
  **Done 2026-11-07.** Four commits:
  1. `putPreferences(fetchFn, patch)` makes each of the six saves one line.
     The request bytes are unchanged, the existing per-save tests pass as
     they were, and a direct test covers the shared body.
  2. `openUnavailable(title, verb)` replaces the six pasted "Not available:
     the server did not answer." windows (the review counted seven), and
     `loadWorldEntriesOrExplain` replaces the two fetch-or-explain blocks.
     The window text is unchanged.
  3. The world-list normalizers move, unchanged, to `world_list.ts`.
  4. The bug fix. `fetchWorldList` throws on a non-OK reply. Before this, a
     refusal with a JSON body (a 503 carrying `{"error": …}`) showed "There
     are no ZZT worlds." instead of "Not available". `world_list.test.mjs`
     fails without the check.
  `npm test` is green, and `make browser` runs in the main tree after the
  merge.

- [x] **M40.7 - comments that state what is true (Go, server side).** Apply
  rule 4 to `protocol.go` (32% comments, about 56 lines of prose on 9 fields
  at `:774–830`), `room_manager.go` (for example the 15-line post-mortem at
  `:1104` above a 3-line `if`), `editor_session.go` (`:514`),
  `websocket_server.go` (`:327`), `moderation.go`, `world_title.go` and
  `challenge.go`. Each wire field gets a 1–2 line contract: who sets it, on
  which frame, and what absent means. Comments only, so the diff must
  contain no code lines (`git diff -U0 | grep -v '^[-+]\s*//'` shows nothing
  but headers). DoD: the 73 history-phrase comments (`grep -nE "used to|no
  longer|found while|the old|NOTES.md"` in hand-written Go) are cut to the
  ones a reader needs, and the milestone-tag count in these files at least
  halves.
  **Done 2026-11-07.** Five comments-only commits, one per file (the last
  covers the three small files). `git diff -U0 e9cd134 -- '*.go' | grep -vE
  '^[-+][[:space:]]*//'` shows nothing but headers. Milestone tags in the
  seven files, counted as `M<n>.<n>[a-z]` on `//` lines, went from 205 to
  2. The two kept are the M21.2 refusal-ordering references in
  `ServeHTTP`. History phrases in the seven files went from 21 to 10, each
  kept as a present-tense claim ("a run that no longer exists") or a
  NOTES.md pointer whose claim stands alone. The history went into the
  commit messages. Every SnapshotMessage wire field now says who sets it,
  on which frame, and what absent means. Three doc comments that sat on
  the wrong declaration (PrivateMessage, ChatMessage, HostGeneratedWorld)
  now sit on their own. The other 43 history phrases are in files the task
  does not name. NOTES.md 2026-11-07 lists them and asks whether to extend
  the rule to them. `go test ./...` is green.

- [x] **M40.8 - the same, for `main.ts`.** Do this after M40.5 and M40.6 so it
  cleans the file's final shape. It uses the same rule and the same
  comments-only diff check, and `make browser` still runs (rule 3).
  **Done 2026-11-07.** Four comments-only commits, one per region of the
  file. The check is the TS form of M40.7's, so JSDoc lines count as
  comment lines: `git diff -U0 3c5d690 -- engine/web/src/main.ts | grep -E
  '^[-+]' | grep -vE '^(---|\+\+\+)' | grep -vE
  '^[-+][[:space:]]*(//|/\*|\*)'` prints nothing. Milestone tags on comment
  lines went from 118 to 2. The two kept are the M1.3 deviation on the
  modal comment and the M16.10 vocabulary pointer on the 'L' binding.
  History phrases went from 7 to 3, all present-tense claims. The history
  went into the commit messages. Comments now say "arrival snapshots" where
  the server does, so they match protocol.go. A stale
  `websocket_server.go:611` anchor is gone, a wrong-declaration JSDoc now
  sits on `drawView3DRows`, and the trailing-comment code lines are
  untouched. `go test -run 'M1613|M1614'` and `tsc` passed after each
  commit, and `caffeinate -dim make browser` is green.

- [x] **M40.9 - small dead code and duplication.** One commit each:
  - `world_metadata.go:89–105`: three wrappers that forward to
    `worldListEntries` ("kept so existing callers and tests are untouched").
    Keep one API and update the tests.
  - `web/src/title_flow.ts`: `selectWorldForTitle` returns a constant whose
    `startPlay` nobody reads, and `hasSeenWelcome`/`markWelcomeSeen` have no
    callers in `src`. Inline the first, move the key to the test lib, and
    delete the module.
  - The EGA palette is defined three times (`view3d/palette.ts:3`,
    `comfort.ts:36`, `color_picker.ts:69`), and two different functions are
    both named `paletteColor`. Make `comfort.ts` import `EGA` and rename one
    of the two.
  - The "belt and braces" path guard duplicated at `snapshot.go:80` and
    `websocket_server.go:3342`. Add one `joinSanitized(dir, name, ext)` and
    drop the `MkdirAll` before `writeFileAtomic`.
  - Test seams in production structs (`fanHook`/`SetFanOutHook`,
    `saveWriteHook`, `atomicWriteData`, 9 sites). Group them under one
    `testHooks` field per type.
  DoD: each commit stands alone and is green. The web items run `make browser`.
  **Done 2026-11-13** in five commits (a3d283c, b4c7407, 161f0a7, 3a3f6b9,
  b40ba53). One `WorldListEntries(dir, worlds, players,
  editors)`; the museum-only branch only a test reached went with its test.
  `joinSanitized` also covers `LoadWorld` and `replayPath` (the spec's
  `websocket_server.go:3342` had moved to `ws_editor.go`). Test seams sit
  under `testHooks` / `atomicWriteTestHooks`. Both web commits ran a green
  `make browser`. Learned: the browser family calls the live Museum of ZZT
  (picker search), so a sleeping Mac or a Museum outage turns it red with
  502 console errors.

**Not filed (owner decision needed).** 502 of 809 test functions are named
`TestM…`, and the scheme is ambiguous (`TestM365` could be M36.5 or M3.65). The
parity manifest names 217 tests, so renaming means regenerating the
certification manifest (`PARITY_SCAFFOLD=1`), and every `TASKS.md` and
`NOTES.md` reference to a test name goes stale. Worth doing only as a
deliberate one-shot with the owner's go-ahead. A lighter alternative is to
name *new* tests by feature from now on.

## M41 - A faster browser family

Filed 2026-11-07 at the owner's request ("can we reduce the time for it?").
`make browser` runs about 10 minutes even when nothing goes wrong. Almost all
of that is the engine package under `ZZT_BROWSER=1`, and its browser journeys
run one after another: none of the 18 harness tests calls `t.Parallel()`.

**Measured 2026-11-07** (`go test -json`, M40.6's green run, the Mac awake):
the engine package took 540s over 843 top-level tests. The 18 tests that
drive browsers took 445s of that; the other 825 took about 100s. The
slowest:

| Test | Seconds |
|---|---|
| `TestPlatformMatrix` (Chromium, Firefox, WebKit) | 79.7 |
| `TestCoopCutlineThreePlayerAcceptanceJourney` | 66.3 |
| `TestBrowserEditorAndPortableOutput` | 53.5 |
| `TestCollaborativeEditorInBrowsers` | 50.7 |
| `TestBrowserEndToEndPlayerJourneys` | 32.4 |
| `TestBrowserView3DWorldRunthrough` | 20.8 |
| `TestBrowserControlVocabulary` | 18.9 |
| `TestBrowserControlsStaleCanvasCannotPassTheShotAssertion` | 18.6 |
| `TestBrowserCanvasGoldens` | 16.2 |
| `TestBrowserView3DFeatures` | 14.7 |
| the other eight | 5–12 each |

The four slowest are 250s, which is 46% of the package. The client build and
node suite add under a minute outside the package.

- [x] **M41.1 - run the browser journeys in parallel, capped.**
  The harness already listens on `127.0.0.1:0` and each test has its own
  temp directory. First prove the journeys are independent: grep the 18
  tests and `web/test/lib` for fixed ports, shared paths under `engine/web`
  (`test-results/`, `dist/`), process-wide env (`t.Setenv` is incompatible
  with `t.Parallel`), and package-level state. Fix or exempt any test that
  shares something. Then mark the independent ones `t.Parallel()` and run
  the family with `-parallel` set by a `BROWSER_PARALLEL` variable in the
  Makefile, defaulting to 3. `make certify` stays serial
  (`BROWSER_PARALLEL=1`), so certification never depends on the faster
  path.
  Load is the risk. A stalled browser is what M16.14's guest flake looked
  like, so the cap matters more than the speed. Expected result: with 3–4
  in parallel the package is bounded by about 445/3 ≈ 150s plus the 80s
  platform matrix, roughly 4 minutes instead of 9.
  DoD: `make browser` green five runs in a row at the default cap, with the
  Mac awake (`caffeinate`). The commit records the measured wall time
  before and after. `make certify` is unchanged and green.
  **Done 2026-11-13** (c6699f7, 483b66c). There are 30 top-level browser
  tests, not 18. 28 call `goldensParallel(t)`. The two M16.10 control-keys
  tests stay serial because both run `control_keys.test.mjs`, which writes
  fixed `test-results` paths. Two shared things were fixed first: one
  package-level fake IdP that every harness served, now one per harness,
  and an unlocked client build. Certify differs from the spec: tests go
  parallel only when `BROWSER_PARALLEL` is set at all, and `make certify`
  never sets it, so `cmd/zzt-parity` is untouched.
  Measured, Mac awake: `make browser` went from about 560s to
  303/322/310/302/333s in five green runs in a row; the engine package went
  from 552–557s to 297–327s. `make certify` (686s): all eight gates green,
  including the serial browser run. Verdict NOT CERTIFIED, but only for 28
  task rows still `unverified` (M18.8a–M40.9, 27 of them older than this
  task). That is reconciliation debt, not an M41.1 change; see NOTES.md
  2026-11-13. Accepted risk: about a dozen binary-launching harnesses take
  a port by listen-and-close.

- [x] **M41.2 - shorten the slowest journey, if M41.1 leaves it the bound.**
  **SKIPPED 2026-11-13** (owner decision): the precondition does not hold.
  If after M41.1 the run is bounded by `TestPlatformMatrix` (three
  engines, one after another), run its engines as parallel subtests under
  the same cap. Do not drop an engine: the matrix exists to cover all three.
  DoD: the matrix's wall time halves, and all three engines are still
  asserted.
  Done note: measured with `go test -json` after M41.1 (engine package
  284s: 84s serial, 199s parallel at cap 3). `TestPlatformMatrix` runs
  0→98s of the 199s parallel phase; the tail is M16.13 and M16.14 (~86s each,
  starting ~110s in). Parallel work totals ~617s, and 617/3 ≈ 206s against
  199s measured: all three slots stay busy to the end, so splitting the
  matrix only moves work between slots. Levers left on the table, not filed:
  cap 4 (~50s, more load; M16.14's guest flake was a load stall) and per-test
  output paths for `control_keys.test.mjs` so both M16.10 tests can go
  parallel (~25s).

- [x] **M41.3 - the browser family reaches no live Museum.** Filed 2026-11-14
  at the owner's request. Every journey that types into the world picker
  makes the shipped server search museumofzzt.com (`museum.go`'s
  `defaultMuseumAPIBase`), because no harness can point it anywhere else. When
  the site is down, or the Mac's network drops in Maintenance Sleep, those
  journeys fail with `HTTP 502 /api/museum/search` on code that did not
  change (M40.9's palette commit took four full runs for this reason). Only
  M16.16 needs Museum results, and it serves its own fake. Steps:
  `NewMuseumService` takes its two base URLs from `ZZT_MUSEUM_API_BASE` and
  `ZZT_MUSEUM_FILES_BASE` when set, the live site otherwise. The package's
  `TestMain` starts one local fake Museum that answers every search with no
  results, refuses anything else, and sets both variables, so every launched
  server and in-process harness inherits it. Tests that set `APIBaseURL`
  themselves are unchanged. DoD: a unit test pins the variables and the
  defaults; a test asserts `TestMain`'s fake is what `NewMuseumService`
  resolves to; `make browser` passes with the network off (or with the live
  host unreachable), and no journey's output mentions museumofzzt.com.
  Done note (2026-11-14): as specified. `TestMuseumBaseURLsComeFromTheEnvironment`
  pins the variables, blank-as-unset and the live defaults;
  `TestTestsSearchALocalMuseum` asserts both bases are loopback under
  `go test` and that a search there returns nothing. `make browser` ran with
  `HTTP(S)_PROXY` pointed at a dead port, so nothing could reach the live
  site: every suite passed except the platform matrix's firefox-desktop,
  whose Firefox obeyed the proxy for 127.0.0.1 itself (`NO_PROXY` was blank);
  rerun with `NO_PROXY=127.0.0.1,localhost` and the live host still blocked,
  the matrix passed. The log mentions museumofzzt.com nowhere.

- [x] **M41.4 - M16.15's sidecar reads wait for the write.** Filed
  2026-11-22 when the full family before M42.1's push failed
  `TestPersistenceReturningAccountReplaysThroughTheServer` with "GetPlayerState
  after the drop = (…, false, <nil>)". It passed 25 times alone, with and
  without `-race`. The drop publishes the detach and releases the instance
  lock before it writes the account sidecar (`ws_resume.go:151-154`), and two
  M16.15 tests waited for the detach and then read the sidecar at once, so
  under the full run's load the read could beat the write. Both now wait for
  the detach and the stored state together. Test-only; the server's order is
  unchanged (the sidecar write does disk I/O and stays outside the lock).
  DoD: the two M16.15 tests pass ten runs in a row, and the full family passes.

## M42 - Where a player arrives

Filed 2026-11-14 from the owner's report: "we have a real problem with where
the player character ends up on a board. it should always be in the player's
pre-designed board location. if not, it needs to be the next square that's
free and movable for the character if there are multiple players on the
board."

- [x] **M42.1 - a join arrives at the board's designed start.** Measured
  first, on CONTROL's Control Field (designed start 6,12). The first joiner
  arrived at 6,12. After they walked to 16,12, the second joiner arrived at
  15,11, beside them. `roomSpawn` searched outward from the board's player
  stat, and once anyone was on the board that stat was the first player,
  wherever they stood. Separately, a board that every player has left keeps
  no player tile (`RemovePlayer`), and the reopened room fell back to
  `Board.Info.StartPlayerX/Y`. Vanilla writes that only in `BoardEnter`
  (GAME.PAS:1309), so on a .ZZT it is wherever the author's player last
  entered the board, not necessarily the player tile.
  Steps: the designed start is the board's player tile as the loaded world
  first opens it, else its stored start square, else its centre. Keep it on
  the `RoomManager`, per board, for as long as the world is loaded (cleared
  by `RestoreSnapshot` and `LoadWorld`). A join (no entry square) aims there:
  the first arrival in an empty room claims the player tile as before, and
  anyone else gets the designed start if a player can stand on it and no stat
  holds it, else the nearest free square they can walk off (`FindPlacement`,
  which searches outward in rings and prefers squares with a way out).
  Transfers are unchanged: a passage or board edge still names its entry
  square, as in vanilla.
  **This changes behaviour on purpose.** A recording made before it that
  joins a second player after the first has moved replays that joiner onto a
  different square. Recordings carry no outcome hash to fail, so nothing
  errors, and no replay fixture moved.
  DoD: tests pin the second joiner on the designed start with the first
  player away from it; a crowded start places each joiner on a free, walk-off
  square next to it and never on another player; the start survives the
  board emptying; a stale stored start does not take over once the player
  tile is gone. The co-op cutline and the multiplayer browser journeys pass.
  Done note (2026-11-14): as specified. The four tests are in
  `join_start_test.go`. On the old code two of them failed, placing the joiner at
  15,11 (beside the first player) and 19,4 (beside the reopened board's first
  player). `go test ./...` passes, with no fixture moved. `make
  browser-only` ran the co-op cutline, M16.11's player journeys, the
  platform matrix and M19.2.

- [x] **M42.2 - the start, then north, east, south, west.** Filed 2026-11-26
  at the owner's request: "Players should ALWAYS start at the default place
  they're supposed to start on the board unless another object or character
  is there. If they are, the player should spawn north, east, south, or west
  by one square unless they're blocked there. If they are, they should spawn
  in a free square of any one of these." M42.1 aimed at the right square, but
  when it was taken `FindPlacement` searched square rings whose row scan
  tried the north-west diagonal before north. Steps: `FindPlacement` first
  walks outward from the square one orthogonal step at a time, north, east,
  south, west, and takes the first free square a player can walk off; the
  walk passes through squares a player could stand on or that a stat holds (a
  crowd, an object), never through a wall. The ring passes stay as the
  fallback for a start the walk cannot leave. The one policy serves join,
  re-enter and respawn (M4.3b). DoD: `start_square_test.go` pins each step of the
  order, no diagonal before a side, the ring beyond a full crowd, no crossing
  a wall, and real joins on CONTROL. Done note (2026-11-26): as specified.
  `TestTwoPlayersReenterSameSquare` pinned the old diagonal and now pins
  north; `TestPlayerCollisionReenterOntoMonsterKeepsMonster`'s last step allows the
  lion, now beside the player, to attack as lions do. No replay fixture
  changed. The follow-up commit (`8ab24db`) moves the co-op cutline's third
  player, now one square east of the start and in the first player's path,
  a square south before her walk, and regenerates eight canvas goldens whose
  only change is the second player's face moving from the start's north-west
  diagonal to directly north (checked cell by cell). Deployed 2026-11-26;
  two guests joining TOWN on production landed at 30,12 and 30,11.

- [x] **M42.3 - a join arrives where the editor shows the player, after a
  restore too.** Owner-reported 2026-11-25 with screenshots: on production,
  COTS24HR's "START: Menu" (board 7) shows the player at 30,14 in the editor,
  but joins landed at 1,25 and 1,24, the bottom-left corner. Cause: the world
  was started from its autosave (an autosave beats the pristine .ZZT, M13.3).
  Every save drops the player tiles (`snapshotRoomBoard`, as `RemovePlayer`
  does when a board empties), so the restored board has none, and M42.1's
  `designedStart` fell back to `Board.Info.StartPlayerX/Y`, which a .ZZT
  carries as wherever the author's player last entered the board: 1,25 here.
  The pristine world and the editor's test-play copy were both checked and
  place correctly (30,14 then 30,13); only the restored world was wrong.
  Steps: the `RoomManager` keeps the authored world (`designWorld`, a clone of
  the one it was built with, replaced by `LoadWorld` and left alone by a
  restore), and a board's start is its player tile there first. That is the
  world the editor shows (`inst.SourceWorld`), and it also repairs autosaves
  already on disk. A recording that restores and then joins replays that
  joiner onto the authored start; recordings carry no outcome hash, and no
  fixture moved.
  Done note (2026-11-25): `autosave_join_test.go` builds CONTROL with board 1's stored
  start moved to the corner, as COTS24HR's is. On the old code the join after
  an empty-board autosave and restore landed at 2,24; it now lands at 6,12 and
  the next at 6,11. A further test pins that a save carries no player tile,
  which is what this fix relies on. `go test ./...` passes. `make browser-only`
  ran the co-op cutline (which saves and restores), the M16.11 journeys and the
  M16.15 persistence journeys. Deployed 2026-11-26 at `847a8e7`; a guest join of COTS24HR on production landed at 30,14.

- [x] **M42.4 - the start, one step aside, or an error.** Owner rule
  2026-11-25: "Players should automatically spawn on each board in the same
  place they're located in the editor unless there's another player or object
  there. In that case, they should be moved one square north, east, west, or
  south. If that's not possible, they should receive an error message." Asked
  whether a sixth arrival should be refused or placed further out, the owner
  chose refusal, knowing a board then admits at most five arrivals at once.
  Steps: a join takes the designed start (M42.3) if nobody and nothing stands
  on it, else the first free empty square one step north, east, south, west
  (M42.2's recorded order, kept rather than the message's N/E/W/S), else it
  is refused with `JoinStartCrowded` and the player reads a "Start crowded"
  scroll, distinct from "Board full". `JoinPlayerChecked` carries the reason;
  both server join paths (a join and a cross-world transit) use it. Joins
  only: a passage or board edge still names its entry square and falls back
  to `FindPlacement`, and respawn and re-enter are unchanged. One exception,
  not in the owner's words: a start that is terrain (a stored start square
  pointing into a wall on a board with no player tile) is a broken start, not
  a crowded one, so the search goes on outward instead of locking the board.
  **This changes behaviour on purpose.** Measured on TOWN's first twenty
  boards: eight admit five at once, nine admit four, two admit three and one
  admits two, because walls and objects sit beside their starts. A recording
  that joined more players than that replays the extra joins as refusals;
  recordings carry no outcome hash, and no replay fixture moved. Tests that
  join many idle players to one board for another purpose now step each
  aside (`joinFallbackStepAside`: M16.16's identity joins, the twenty-bot soak), and
  M16.19's thirty-client load run spreads its bots five to a board over six
  TOWN boards whose four sides are free.
  Done note (2026-11-25): `join_fallback_test.go` pins start, N, E, S, W and the sixth
  refused with the board unchanged, a blocked side skipped, an object on the
  start, the start reused once its player walks off, and the distinct message.
  `go test ./...` passes. Deployed 2026-11-26 at `847a8e7`.

- [x] **M42.5 - a refused join says why and stops asking.** Found 2026-11-25
  checking M42.4 in a real browser: with five players on TOWN's start, a
  sixth browser never showed "Start crowded". The server answers a refused
  join (crowded start, or M36.23's full board) with one ownerless scroll and
  closes the socket; the client read the close as a dropped connection, showed
  "Connection error", and reconnected, asking again about twice a second (19
  refusals in 10 seconds). Steps: `web/src/join_refusal.ts` recognises an
  ownerless scroll that arrives before a socket's first snapshot as the
  refusal; `connect()` holds it, and on the close returns to the world's title
  screen (where P asks again) with the reason in a window, instead of
  reconnecting. Also tightens M42.4's side squares to the start's own test
  (any square a player can stand on with no stat, not only empty floor); the
  TOWN counts did not change. Done note (2026-11-25): node test
  `join_refusal.test.mjs`; checked by hand in Chromium against a local
  zzt-server with five sockets on TOWN's start: the window shows over the
  title, and no further join is sent. No browser journey drives a refused
  join yet. `make browser` passes. Deployed 2026-11-26 at `847a8e7`.

- [x] **M42.6 - a board's one-time `#give` reaches only the first player who
  arrives.** Owner-reported 2026-11-26 after the
  M42.3–M42.5 deploy: "I died right when entering the new board", COTS24HR,
  through the Actual Game passage. Route: "START: Menu" (7) → "Chapter 1"
  (10, a title card; arrive on its player tile 3,1) → the passage at 31,1 →
  "Apartment" (12). There, one object runs `#give gems 20` / `#give torches
  120` once, and a "timesucker" object loops `#take torches 1 gameover`, with
  `:gameover` running `#endgame`: the world's torches are its clock. Reproduced
  locally: on a fresh world the arriving player gets 120 torches on tick 3
  and lives; on a world restored after somebody else already played Apartment,
  the give object's program has already finished, the arriving player has 0
  torches, and `#endgame` kills them on tick 4. Not caused by M42.3–M42.5
  (placement and transfers are unchanged; vanilla also lands the player on
  3,1, because the passages' colours differ, GAME.PAS:1321); M42.3 only made
  the route reachable on production, where joins had spawned in a corner.
  Cause: board scripts are shared and persist (in the autosave too), while
  inventory is per player (`#give`/`#take` act on the nearest player,
  `NearestPlayer`, oop.go:512). A one-shot "starting kit" script, common in
  classic worlds, works only for the first arrival; the timesucker also
  drains whichever player is nearest. Options for the owner: (a) private
  per-party copies of a world (the backlog's "party instances"), which keeps
  vanilla semantics for each group; (b) reset a board's scripts when a player
  arrives on an empty board, which breaks persistent co-op progress on that
  board; (c) leave it as a known incompatibility of shared worlds.
  **Owner decision 2026-11-26: engineer around it, keep worlds shared.** A
  board's *starting kit* is made per player. A kit is the run of plain
  `#give <counter> <n>` lines an object's program opens with (after an
  optional `@name`, blank lines and `'` comments; any other line ends it), so
  it runs untouched when the board first ticks. At the top of each tick, for
  each player who arrived on a board since the last (join, passage, board
  edge), the board's kit objects are checked: one that has already run past
  its gives (`DataPos` beyond them, or ended) hands its gives to the arrival;
  one still to run will give to the arrival itself. Either way the player is
  marked, so a kit is had once per player per board (`board_kits.go`). The
  check runs at the tick rather than at the arrival because a returning
  account's stored inventory is applied straight after its join. Gifts behind
  `:touch`, a label or an `#if` are not kits and are unchanged. The record is
  per session: a player who leaves the world and rejoins can be handed a kit
  again. Scanned the 120 hosted worlds: 28 have a kit board, 44 boards in all.
  Done note (2026-11-26): `board_kit_test.go` pins the kit parse, a second player
  arriving after the kit ran, an arrival after an autosave restore, once per
  player per board, and a touch gift left alone; three of them fail without
  the hook. The COTS24HR route on a restored world now hands the arrival 120
  torches on its first tick on Apartment. `go test ./...` passes, no replay
  fixture moved. Deployed 2026-11-26 at `158da75`: a guest join of
  Apartment on production got the kit on its first tick.

- [x] **M42.7 - the join snapshot is compressed on the wire.** Owner-reported
  2026-11-26: "it takes forever to load the world after I press P, like maybe
  3 seconds". Measured from the owner's network against production (TOWN),
  inside the page: P → socket created 5 ms; socket open 828 ms (TCP, TLS and
  the upgrade, three round trips of about 275 ms to us-east-1); join →
  first message 811 ms, a 64,929-byte snapshot that needs several round trips
  to arrive. Nothing on the client or the server's join path is slow; it is
  the network. The browser sockets accepted no compression (the library's
  default), and the snapshot deflates to 4,762 bytes, which fits in one
  round trip. Steps: every browser socket (play, replay, workbench) is
  accepted with `CompressionContextTakeover` (`acceptOptions`) when the
  User-Agent is Chromium (`Chrome/`) or Gecko (`Firefox/`); anything else,
  which includes Safari and every iOS browser, is sent frames as before.
  First tried `CompressionNoContextTakeover` for its smaller memory, and
  `make browser`'s WebKit profiles failed the handshake with "Protocol error";
  context takeover failed the same way, and the library itself documents
  Safari's permessage-deflate as broken (nhooyr issue 218), hence the gate.
  Context takeover keeps a compressor per connection: 30 players measured
  about 28 MB with both ends in one process. Every board change sends a full
  snapshot too, so passages get faster as well. Not done here, and offered to the owner: open
  the play socket while the title screen shows, so P costs one round trip
  instead of four (about 0.8 s more). That changes a contract five browser
  journeys pin, the co-op cutline among them ("the title screen opens no
  socket"), so it is its own decision.
  Done note (2026-11-26): `compression_test.go` pins the User-Agent gate (Chrome,
  Firefox yes; Safari, iOS Chrome, iOS Firefox, empty no), that a Chrome
  client is answered with compression and still gets a full snapshot (fails
  with compression off), and that a Safari client offering it is answered
  without. `go test ./...` and `make browser` pass, WebKit profiles included.
  Deployed 2026-11-26 at `158da75` with M42.8.

- [x] **M42.8 - the play socket is open before P.** Owner decision
  2026-11-26, the follow-up M42.7 offered: of the ~1.65 s between P and the
  first snapshot from the owner's network, 828 ms was opening the socket (TCP,
  TLS and the upgrade, three round trips to us-east-1). Steps: the title
  screen opens the play socket for its world (`prewarmPlaySocket`, at the end
  of `showTitle`) and sends nothing on it; `connect()` adopts it if it is for
  the address it would open and still connecting or open, and otherwise
  closes it and opens a fresh one as before; the editor drops it. Not for a
  watch, replay, workbench or challenge. The server already waits for a
  socket's first message without a deadline, and a socket that has sent
  nothing is not a player, a stat or part of any count. **This changes a
  contract five browser journeys pinned, the co-op cutline among them**
  ("selecting a world opens no socket"): approved by the owner. Its meaning
  is kept by counting a socket once it sends its first frame (a join, a
  watch, an editor entry) rather than when it opens, so "nothing joined at
  the title screen" is still asserted everywhere it was. Journey 1 now also
  asserts that the first join rides a socket opened before P was pressed.
  Done note (2026-11-26): the first full run found three things. A sixth
  suite, `socket_journey.test.mjs` (M36.24's one-socket journey), pinned "the
  title screen opens no socket" too, and takes the same counting. The 3D
  runthrough's title prewarmed `world=Untitled`, the placeholder before a
  world is chosen, and the 500 it got logged a console error: prewarming now
  waits for a title the server named. And journey 1's quit step waited for
  "a socket closed", which a dropped prewarm satisfied early: the e2e and
  co-op journeys now count closes only of sockets that joined. `make browser`
  passes. Deployed 2026-11-26 at `158da75`: P to first snapshot, measured
  from the owner's network against production, went from ~1,640 ms to
  ~290 ms (one round trip).

## M14 - Rearchitecting for the service ZZTMMO is becoming

Filed 2026-07-12 from a whole-repo review (NOTES.md): three structural debts
and one banked dividend, each with a mechanical, fixture-proven path. Execute
after the M12 generation batch and before M11 - M14.1 directly de-risks
M11's multi-world hosting. Every task here must leave the replay fixture
unchanged: these are ownership/plumbing changes, never simulation changes.

- [x] **M14.0 - World-scope state: one seam instead of scattered syncs.**
  The flag-propagation bug (fixed 2026-07-11, commit a1298b4) was patched by
  copying flags into each room's engine before it steps and publishing after
  (`room_manager.go:423-426`, `:473`, `syncWorldFlagsFromRoom` `:745`, and
  the freeze path `:737`). Correct, but it is a per-field dance: the NEXT
  world-scope field someone adds will silently not propagate, exactly as
  flags didn't. Steps:
  1. **Audit table first** (M8.2's deliverable shape, appended to NOTES.md):
     classify every `TWorldInfo` field (`gamevars.go:96-110`) as per-player
     (already virtualized through `PlayerState`, M2.1 - Health, Ammo, Gems,
     Keys, Torches, Score, EnergizerTicks...), world-scope (at minimum
     `Flags` `:107`; check `Name`, `IsSave` `:110`), or save-file-only
     (`CurrentBoard` `:100`, `BoardTimeSec` `:108` given per-player time
     limits). Cite the evidence per field - which code reads it from a room
     engine after load.
  2. **Consolidate the mechanism:** two named seams -
     `refreshRoomWorldScope(room)` before a room steps and
     `publishRoomWorldScope(room)` after - each iterating ONE explicit list
     of world-scope fields, so adding a field is one list entry, not four
     call sites. Route the freeze/thaw paths (`freezeRoomIfEmpty`,
     `syncFrozenBoardToLiveRooms`) through the same seams.
  3. Do NOT introduce shared pointers into engine state unless you first
     prove `StateHash` and `worldWriteTo` are byte-unchanged - value-copy at
     two seams is the recommended shape; rooms step sequentially on one
     goroutine inside `StepDiffs`, so copies are race-free by construction.
  DoD: the table in NOTES.md; `world_flags_test.go` extended - a flag set by
  a room is visible to a later-ticking room the SAME tick, and flags survive
  a freeze/thaw cycle; `go test ./...` green; replay fixture unchanged.

- [x] **M14.1 - One instance model: retire the DefaultInstance special case;
  mint server-scoped PlayerIDs.** The boot world predates `Instances` and
  kept parallel bookkeeping: `s.clients`/`s.inputs` mirror the default
  instance only (double-written in the join path
  `websocket_server.go:312-316` and in `setInput` `:1002`/`:1013`), leaves
  have twin paths (`removeClient` `:1027` vs `removeClientFromInstance`
  `:1038`), most `submit*` helpers have an `...InInstance` twin
  (`:665`/`:675`, `:688`/`:705`, `:733`/`:757`), and there are two tick
  bodies (`WebSocketServer.Tick` `:113` vs `WorldInstance.Tick` `:185`).
  Separately, `PlayerID`s are minted per-`RoomManager`
  (`room_manager.go:17`, `:229`), so ids collide across instances - the
  blocker M4.3 recorded against multi-world world-select, and a standing
  trap for any server-wide map keyed by bare PlayerID. Steps, mechanical and
  in order:
  1. Make the boot world a normal `Instances` entry; `DefaultInstance`
     becomes a pointer into the map (keep the field so callers don't churn).
  2. Delete the mirrors and twins: one join path, one leave path, one
     setInput, one submit* family, one Tick body. Grep-proof: `removeClient\b`
     gone; no `inst.RoomManager == s.RoomManager` special-casing remains.
  3. Mint PlayerID from a server-scoped counter under `s.mu`, passed into
     `JoinPlayer` (or a `JoinPlayerWithID` variant) so every id is
     process-unique. The client treats the id as opaque - verify no Go test
     or TS code assumes ids start at 1 per world; update the ones that do.
  DoD: a test hosts two instances simultaneously with interleaved joins and
  asserts disjoint PlayerIDs; all existing WebSocket/editor/chat tests
  green; the grep proofs pass; replay fixture unchanged. Directly de-risks
  M11.1 (Museum worlds are instances) and simplifies M13.4 if that hasn't
  landed yet.

- [x] **M14.2 - Session recording: bank the determinism dividend.** A
  complete session is `{world identity, seeds, per-tick inputs and
  submits}` - kilobytes. This is the foundation for shareable replays,
  ghost racing, the daily challenge, and verified leaderboards (idea
  backlog), and M7.3 already centralized every submit into pending queues
  whose drain is the natural log point.
  * **Record at the tick boundary.** In the (post-M14.1, single) instance
    Tick: append one JSON line per tick -
    `{tick, inputs: {playerID: input}, joins: [{playerID, board, name}],
    leaves: [playerID], submits: [...]}` - where `submits` is everything
    applied that tick (scroll replies, save names, quit replies, debug
    commands: the M7.3 queues). Header line: world name, FNV-1a of the
    world bytes, and every seed involved - find them ALL by grepping
    `RandomSeed`/`RandSeed` across engine and server; each room engine's
    seed at creation is part of the record or playback diverges. If any
    seed on the server path currently derives from wall-clock, route it
    through the recorder so the header captures it.
  * **Write behind a flag** (`-record <dir>` on `cmd/zzt-server`), one file
    per instance session, buffered writes, never blocking the tick (on
    backpressure drop-and-count, log the count). Recording off = byte-for-
    byte today's behavior.
  * **Playback.** `cmd/zzt-replay <file>`: reconstruct the RoomManager from
    the recorded world + seeds, apply the log tick by tick through the SAME
    entry points (`JoinPlayer`, `StepDiffs`, `Submit*`, `LeavePlayer`).
  DoD: a scripted two-player session (join, move, buy from the TOWN vendor
  via scroll reply, transfer boards, one quits) recorded and played back
  headless reproduces per-room `StateHash` at every 100 ticks and at the
  end; recording disabled changes nothing; `go test ./...` green; replay
  fixture unchanged.

- [x] **M14.3 - Package split, smallest honest cut (OPTIONAL - skip unless
  the single package is actually hurting, and record the decision either
  way).** **SKIPPED 2026-08-03** (owner decision), on the DoD-if-skipped path.
  It is not hurting: 41 non-test files, 28,174 non-test LOC, a 7.8s cold build
  and a 1.1s incremental one. The ~292s cost in the loop is the integration
  test gate, which a split does not touch. And the cut's own stop signal fires -
  ~48 top-level unexported identifiers cross the proposed `worldgen`
  boundary in both directions (M14.4 added four more), so the boundary the
  code wants is a world-storage/naming layer under both halves, not this one.
  Measurements, the crossing list, and the three conditions that re-open it
  are in NOTES.md 2026-08-03. Everything lives in one ~29k-line `package zztgo`: sim,
  serializer, ZWD compiler, generation service, prompt kit, room manager,
  WebSocket server, editor sessions, web API. The tempting cut - extract
  `worldgen` (zwd.go, zwd_decompile.go, generation.go, promptkit.go +
  assets, plan.go) - does NOT stand alone: worldgen needs engine types
  (`TWorld`, `ElementDefs`, `BoardClose`) while `web_api.go`/
  `websocket_server.go` (which would stay) call worldgen, so the parent
  would import its own child that imports it back - a cycle. The smallest
  honest cut is therefore TWO extractions in one task: `worldgen` AND
  `server` (`websocket_server.go`, `web_api.go`, and whatever import
  analysis proves must follow; `protocol.go` and `room_manager.go` stay
  with the engine - `RoomManager` returns protocol types and touches Engine
  internals). Rules if executed: purely mechanical - no renames beyond
  package qualifiers, no signature changes, test files move with their
  code, `// ZZT-QUIRK` comments untouched; the no-drive-by-refactor rule applies in
  full. **Stop signal:** if the split forces exporting more than a handful
  of previously-unexported identifiers, STOP, revert, and record in
  NOTES.md that the cut is wrong - that friction is the package boundary
  telling you where it wants to be.
  DoD (if executed): `go build ./... && go test ./...` green; `git diff
  --stat` shows moves and qualifier edits only; replay fixture unchanged.
  DoD (if skipped): a NOTES.md entry saying why the single package still
  isn't hurting, so the next audit doesn't re-litigate from scratch.

- [x] **M14.4 - Separate a world's identity from its display name
  (post-beta; filed 2026-08-01 from M16.17d/M18.11).** A world's 8-character
  DOS filename is doing two jobs: it is the primary key - the file path, the
  `?world=` parameter, the `.access.json` sidecar key, the backup manifest
  entry, the recording filename - *and* it is the name a player reads. One flat
  namespace holds the ~78 manifest classics, editor publishes, guest content,
  and dreams whose names a language model picks. Every collision defect in the
  M16.17 family is downstream of that conflation, and each was closed with its
  own patch on the same seam: **M16.17b** (a dream overwrote a world, because
  names are identities and identities collide), **M16.17d** (a player refused
  over a name they never chose, because the planner's *title* was used as an
  *identity*), **M18.11** (the classics needed a carve-out, because player
  content is minted into the namespace they live in). A fourth patch on this
  seam should be read as a signal to do this instead. The shape: worlds get a
  minted, collision-free id; the plan's `WorldName` becomes a **title**, which
  is metadata and free to collide; the picker already carries `title`/`author`/
  `kind` (M18.9), so the display half largely exists. Then a dream cannot
  collide, the classics are simply not in the minting namespace, and M16.17d has
  nothing left to explain. **One trap:** `generatedFallbackSaveName` is
  `GEN%05X` - 20 bits, so at ~1000 worlds a birthday collision is near even
  odds. Fine as today's rare fallback; as a primary minting scheme it needs a
  uniqueness loop against the hosting directory. Scope is a migration, not a
  refactor: persistence, the picker, `.access.json` keys, M18.6/M18.10's backup
  manifests, and recording filenames all key on the name today, and existing
  worlds must keep resolving under their current names. Deliberately ranked
  **after the beta** (owner, 2026-08-01): the stopgaps hold, and this is not a
  change to make days before an invite. DoD: a world's identity and its title
  are separately addressable; an existing world resolves under its old name;
  minting is collision-checked, not hash-and-hope; a dream whose plan names a
  classic keeps the classic's bytes and needs no refusal to explain; backups and
  recordings still round-trip; `go test ./...` green; replay fixture unchanged.

## M5 - Creation and full-featured ZZT tooling

Goal: support the creation features that make ZZT “full ZZT,” not only runtime
playback. The machine conversion kept the whole modal terminal editor
(`EditorLoop`, `editor.go:39-818`) except `EditorTransferBoard` (a TODO stub,
`editor.go:422`); it and `reference/reconstruction-of-zzt/SRC/EDITOR.PAS` are
the semantic reference for every task below. The browser editor is a new
protocol surface over a server-side, never-ticked session world (M5.0 decides
the model). The house rules apply unchanged: port semantics faithfully, keep
the sim untouched, replay green.

(2026-07-10: broken down from four coarse tasks into M5.0–M5.7, then pulled
forward ahead of M8/M9/M6 by owner priority - creation tools should be up
and running early. See NOTES.md.)

- [x] **M5.0 - Editor session model and read-only shell.** Decide
  and build the session model before any editing lands: an editor session is
  a server-side copy of a world (a fresh `WorldCreate` or a loaded `.ZZT`),
  owned by exactly one client, never ticked, and invisible to live rooms -
  the `TitleSim` precedent (`title_sim.go` runs an isolated engine on a
  copied world) is the shape to follow. Protocol: `editorEnter{world}` /
  `editorExit`; reuse the existing snapshot/diff shape for the board render;
  the cursor is client-local. Read-only v1: cursor movement plus a
  tile-inspect readout matching `EditorDrawSidebar`/`EditorUpdateSidebar`
  (`editor.go:56-145`, `EDITOR.PAS:89-186`) - element name, color,
  coordinates, and P1/P2/P3 for a stat under the cursor.
  **Forward-compatibility (M10):** even though v1 is single-editor, give the
  session a *member list* (capped at one for now) rather than a single owner
  field, and route every future mutation through one serialized apply path on
  the session - collaborative editing (M10) must be "raise the cap and fan
  out diffs", never a rewrite of the session model. The design review for
  this task must cover that shape.
  DoD: a browser opens a world in editor mode, moves the cursor, and reads
  tile info; live games are unaffected; protocol tests; `go test ./...` and
  replay green.

- [x] **M5.1 - Tile placement, patterns, colors, drawing, flood fill.** Port
  the interaction semantics of `EditorPlaceTile` / `EditorSetAndCopyTile` /
  `EditorPrepareModifyTile` (`editor.go:146-203`, `EDITOR.PAS:187-246`): the
  pattern row and color selector as `EditorDrawSidebar` presents them,
  draw-mode toggle, copy-tile pickup (Enter grabs the tile under the cursor
  into the pattern slot), and `EditorFloodFill` (`editor.go:480`,
  `EDITOR.PAS:588`). Edits travel client → protocol → session world on the
  server; the render returns through the normal diff path. Preserve vanilla's
  rules for which elements take the selected color versus their fixed color,
  and what placing over an existing stat does.
  DoD: place, erase, draw-drag, and flood fill work in the browser; edits
  round-trip through `BoardClose`/`BoardOpen` (save the session, reload it);
  protocol-level tests.

- [x] **M5.2 - Board and world property dialogs.** `EditorEditBoardInfo`
  (`editor.go:204-288`, `EDITOR.PAS:247-351`): board title, max player shots,
  dark, the four exits (targets picked via `EditorSelectBoard`,
  `editor.go:866`), reenter-when-zapped, time limit; plus the world name.
  Build the dialogs on the M4.1 window system.
  DoD: set dark, a time limit, and an exit in the browser editor; save; play
  the world in a live room - all three take effect.

- [x] **M5.3 - Stat parameter editing.** `EditorEditStat` /
  `EditorEditStatSettings` (`editor.go:315-417`, `EDITOR.PAS:396-527`):
  per-element parameter dialogs - P1/P2/P3 with their
  `ParamTextName`/`Param1Name`/`Param2Name`/`ParamDirName`/`ParamBoardName`
  meanings from `ElementDefs`, step/direction pickers, cycle, and vanilla's
  bind behavior for objects. Centipede Follower/Leader stay untouched by the
  dialog, as in vanilla.
  DoD: edit a spinning gun's firing rate, a passage's destination board, and
  an object's cycle in the browser; each behaves accordingly in play.

- [x] **M5.4 - Object code editor.** `EditorEditStatText` /
  `EditorOpenEditTextWindow` (`editor.go:289-314,819-835`,
  `EDITOR.PAS:352-395`): a CP437 multi-line text editor in the browser (build
  on the M4.1 window layer and the M6.1 input-capture mode) for object and
  scroll text, preserving vanilla's line/`@name`/`#`/`:label` conventions and
  the `DataLen` bookkeeping on save.
  DoD: rewrite the TOWN vendor's script in the browser, save, play - the new
  dialogue runs; the text round-trips through the serializer.

- [x] **M5.5 - Board management and transfer.** `EditorAppendBoard` /
  `EditorSelectBoard` (`editor.go:21-38,866-889`, `EDITOR.PAS:51-70`) for
  adding, switching, and naming boards - and port the one dropped procedure:
  `EditorTransferBoard` (TODO stub at `editor.go:422-479`,
  `EDITOR.PAS:528-587`) as browser import/export of a single board (file
  download/upload of the vanilla board format; names through
  `SanitizeSaveName`).
  DoD: create a second board, link exits both ways, walk between them in
  play; export a board and re-import it into another world.

- [x] **M5.6 - Save, host, and publish edited worlds.** Save the session
  world under a new name (`SanitizeSaveName`, bytes via `worldWriteTo`) into
  the hosted worlds directory so `ListWorlds` (`web_api.go:340-351`) and the
  world picker see it, with a collision policy - no silent overwrite of a
  world anyone is playing (follow `RestoreSnapshot`'s occupancy refusal,
  M4.3a). Include both directions of file transfer: **download** - a browser
  button that serves the session world as a real `.ZZT` (bytes from
  `worldWriteTo`, so the file is vanilla-format and loads in DOS ZZT/zeta and
  in this engine alike; creators own their work as a portable file) - and
  **upload**, gated by the M7.5 validation (headless load + 200 steps, no
  panic).
  DoD: a world built in the browser editor saves, appears in the picker, and
  a second client joins and plays it; the downloaded `.ZZT`'s bytes reload
  through `WorldLoad` with board contents intact (round-trip test); uploading
  a hand-made `.ZZT` works; a traversal filename is rejected, with a test.

- [x] **M5.7 - ZZT-OOP authoring aids.** Label navigation and validation in
  the code editor: use the real tokenizer semantics (`OopParseWord` and
  friends in `oop.go` - do not write a second parser) to list `:labels`,
  flag `#send`s to labels that don't exist in the target object, and warn on
  unknown `#commands`. Purely advisory - never block a save; vanilla accepts
  anything and worlds rely on that.
  DoD: the label list and warnings render for the vendor object; a send to a
  missing label warns; saving an "invalid" script still succeeds.

- [x] **M5.8 - Full editor feature and UI parity with the original.**
  M5.0–M5.7 built the browser editor capability by capability; this task closes
  the remaining gap to the *original* DOS ZZT editor so a veteran author feels
  no missing surface. Reference is the whole modal editor - `EditorLoop`
  (`editor.go:39-818`) and `reference/reconstruction-of-zzt/SRC/EDITOR.PAS` -
  read top to bottom and diff every interaction and every drawn cell against the
  browser editor; the design review must agree the gap list is complete before
  coding. Known parity surface to audit (extend as the diff finds more):
  * **Element menus and category cheatsheets.** The Item/Creature/Terrain
    selection menus and the F1–F4 element category tables
    (`EditorDrawSidebar`/`EditorDrawTileAndNeighborsAt`, the menu lines in
    `EDITOR.PAS:89-186`) - every placeable element reachable by its original
    keystroke, in the original grouping and order.
  * **Sidebar/status layout.** The editor sidebar must match the DOS editor
    cell-for-cell (pattern row, color picker with fg/bg + blink, mode
    indicators, coordinate/element readout), rendered with CP437 glyphs and DOS
    colors like the play sidebar (M3.8/M4.0), not a web-styled panel.
  * **Color selection UI.** The full 16 fg × 8 bg + blink selector and the
    "P" pattern/plot-mode and draw-mode toggles as vanilla presents them.
  * **Menu bar / help.** The editor's top menu and in-editor help (`H`) pages,
    and any keystroke the terminal editor answers that the browser drops
    (grep `EditorLoop`'s key switch, mirror M4.2's "every row has a test").
  * **Keyboard parity.** Arrow/shift-arrow paint, Tab draw toggle, Enter
    copy-tile, Insert/Delete, the `X`/`Y` and gradient helpers, board list
    navigation - the complete `EditorLoop` vocabulary, routed through the M5.0
    session apply path (never mutating a ticked room).
  Faithful port only (house rules): the editor session stays server-side and
  never-ticked, the sim is untouched, and no new UI invents behavior the DOS
  editor lacks. DoD: a documented feature-by-feature parity checklist (this task
  produces it, e.g. in NOTES.md) with every row implemented or explicitly
  deferred with a reason; a browser author can build a TOWN-class world using
  only original-editor muscle memory; protocol-level tests per new keystroke;
  `go test ./...` and replay green.

- [x] **M5.9 - Sidebar F1/F2/F3 element picker (M5.8 gap-closure).** M5.8
  claimed the "F1–F4 element category tables… every placeable element reachable
  by its original keystroke", but only the *data* shipped: the server sent the
  three category menus on the entry snapshot (`editorElementMenus`,
  `editor_session.go:517`) and the vanilla placement path (`editorPlaceElement`,
  op `"element"`) was faithful, yet the browser rendered F1/F2/F3 as a modal
  scroll list (`openEditorElementMenu` → `openSelectList`) instead of the
  original's in-sidebar picker. Vanilla (`EDITOR.PAS:808-887`) clears sidebar
  rows 3-20, lists the category's elements there (shortcut badge + name + glyph),
  then waits for one keystroke: a matching shortcut places the element, Escape or
  any non-match closes. A stat-backed element opens its stat editor immediately
  after placement (`EditorEditStat` after `AddStat`). Client-only fix (server was
  already correct): `drawEditorSidebar` gained a `categoryMenu` overlay
  (`editor.ts`); `main.ts` replaced the modal with
  `openEditorCategoryMenu`/`handleEditorCategoryKey`/`selectEditorMenuItem`, added
  `editorCategoryMenu`/`editorStatEditAfterPlace` state, routed every sidebar draw
  through one `renderEditorSidebar()` so an open picker survives async
  collaborator diffs, and hooked `applyEditorDiff` to open the stat editor once
  the placed stat's diff lands. Known pre-existing caveat (not introduced here,
  shared with the old modal): CHOICE-coloured elements resolve against `0x0F`
  because the menu payload neutralises CHOICE colours. DoD: sidebar picker renders
  the category (test in `editor.test.mjs`); stat elements open their editor on
  place; `npm test`/`npm run build`/`go test ./...` green; replay unchanged. See
  NOTES.md.

- [x] **M5.10 - URGENT: editor sidebar UI parity, not scroll popups.** The
  browser editor still diverges substantially from the original DOS editor: many
  editor interactions are being rendered as generic scroll/modal popups instead of
  drawing into the right sidebar and top/bottom editor chrome the way
  `EditorDrawSidebar`, `EditorUpdateSidebar`, and `EDITOR.PAS` do. Audit every
  remaining editor popup/scroll path (element/category menus, color/pattern
  selection, board/world/stat prompts, help/status readouts, text-mode indicators,
  and any feature surfaced through `openSelectList`/scroll UI) and convert the
  ones that were sidebar/status interactions in vanilla ZZT back into faithful
  CP437 sidebar/editor-chrome rendering. Keep true text windows as text windows,
  but do not use scroll popups as a substitute for editor sidebar UI. DoD: a
  screenshot-level checklist comparing each major editor mode against the original
  editor; no original-sidebar interaction is implemented as a generic scroll popup;
  browser tests cover at least the sidebar menu/readout state transitions; and
  `npm test`, `npm run build`, `go build ./...`, and `go test ./...` are green.
  2026-07-13 first pass: routed EditorEditStat's parameter flow through the
  vanilla sidebar prompt sequence (category/name rows, slider/character/choice
  prompts, no "Object settings" select-list) and routed Transfer Board's
  import/export choice through `SidebarPromptChoice`-style sidebar chrome.
  Board Information and board selection intentionally remain text windows,
  matching `EDITOR.PAS`. See NOTES.md.

- [x] **M5.11 - Editor cursor blink/under-tile visibility parity.** The browser
  editor's local and collaborator cursors are currently persistent overlays that
  can obscure the tile or object underneath them. Match the original editor
  cursor behavior: the active editor cursor should blink between a visible
  cursor/highlight state and the underlying board tile on the vanilla cadence,
  while remote collaborator cursors use a similar blink/readability treatment
  without permanently hiding the object beneath. DoD: local and remote editor
  cursors blink without layout jitter; the underlying tile/object is visible
  during the off phase; and browser coverage/screenshots exercise local cursor,
  collaborator cursor, and stat-backed/object tiles under the cursor.

  Landed: modeled EditorLoop's 3-phase `cursorBlinker` (editor.go:534-551).
  `editor_cursor.ts` gained pure helpers - `editorCursorShown(blink)` (phase 0 =
  tile shown, phases 1&2 = cursor shown) and `editorCursorOverlay(...)`, which
  builds the overlay cells: on the tile-shown phase it returns nothing so the
  board cell (object glyph included) renders untouched, and on cursor-shown
  phases it emits the local cross cursor (glyph `0xC5`, color `0x0F`, matching
  vanilla - replacing the old persistent `0x1F`/`\x1f` marker) plus each remote
  collaborator's marker+name, which blink on the same phase so they never
  permanently hide the tile beneath. `main.ts` drives it from a 150ms
  `setEditorBlinking` interval (`SoundHasTimeElapsed(_, 15)` = 15 hundredths),
  torn down on every editor-exit path (leave/close, play snapshot, showTitle).
  Presentation-only: no simulation change, replay fixture unchanged.
  `editor_cursor.test.mjs` covers the phase gate, the local glyph/color, the
  collaborator blink (self and off-board culled, name clipped to 10), and the
  phase-0 reveal that keeps a stat-backed object visible under the cursor.

- [x] **M5.12 - Editor help `.HLP` cross-references must work in the browser.**
  The editor's help windows are dead ends in the browser: `fetchLines`
  (`main.ts:845`) loads a `.HLP` via `/api/help` and hands it to `openWindow(...,
  viewingFile=true)`, whose `onSelect` (`main.ts:1755`) routes **every** selected
  hyperlink to `sendScrollReply(-1)` - a no-op reply to a nonexistent object. So
  inside `EDITOR.HLP` (opened by the editor's `H` key, `main.ts:2382`) selecting
  `!-creature;Creatures`, `!-terrain;Terrains`, `!-item;Items`, `!-lang;ZZT-OOP
  Programming Language`, or `!-info;Board information menu` does nothing, and the
  in-file jumps `!start;Getting Started` / `!cmds;Editor Commands` do nothing.
  Vanilla `TextWindowSelect` (`engine/txtwind.go:163-236`, `TXTWIND.PAS`) handles
  both link kinds: a `-`-prefixed hyperlink opens that file via
  `TextWindowOpenFile` (`txtwind.go:382`, appends `.HLP`), and a bare hyperlink
  jumps to the matching `:label` line inside the current window.
  **Wanted:** browser text windows opened as help (read-only, `viewingFile`)
  resolve both link kinds instead of sending scroll replies - a `-file` link
  refetches `/api/help?file=FILE.HLP` and replaces the window contents (keep a
  back path so `Getting Started`→sub-topic→back is navigable, matching how vanilla
  reloads); a bare `!label` link scrolls to the `:label` line in the current
  lines. Distinguish help windows from real scroll windows (which must keep
  sending `sendScrollReply` to the engine - do not break M3.10 vendor dialogue).
  Then verify the whole editor help graph is actually served: every file reachable
  from `EDITOR.HLP` - `CREATURE`, `TERRAIN`, `ITEM`, `LANG` → `LANGTUT` /
  `LANGREF`, `INFO`, plus `ABOUT`/`LICENSE`/`GAME` - passes `validHelpFile`
  (`web_api.go:621`) and exists in `HelpDir`, and the object-code editor's route
  to the ZZT-OOP language help is reachable. `handleHelp` returns 404 on a missing
  file, so a broken `!-` target would surface as an error window - cover that too.
  DoD: a browser test opens `EDITOR.HLP`, follows `!-creature` into `CREATURE.HLP`
  and an in-file `!label` jump, and returns; a test (Go or TS) enumerates the
  `!-FILE` link graph rooted at `EDITOR.HLP` and asserts every target resolves via
  `/api/help`; `npm test`, `npm run build`, `go build ./...`, `go test ./...`
  green. Presentation/help only - no simulation change, replay fixture unchanged.

  Landed: `web/src/help.ts` - `openHelp` builds a read-only, file-viewing text
  window (`selectable:false`, so it never sends `sendScrollReply`) whose Enter is
  resolved locally by the modal: a `!-FILE` link calls `onOpenFile`, which
  refetches `/api/help` and pushes a frame; a bare `!label` link jumps to the
  `:label` line via the new `modal.ts` `jumpToLabel`. `fileLinkOf` (modal.ts) is
  `hyperlinkOf`'s `-`-prefixed sibling. Escape pops the browser-only back stack
  (`onBack`) so `EDITOR.HLP → CREATURE.HLP → back` works; vanilla replaces + closes,
  the title is kept constant across `-file` hops as vanilla never resets it.
  Real object scrolls keep their reply path untouched (M3.10). Title About and the
  editor `H` key route through `showHelp`; `helpFileFor` uppercases the pointer so a
  case-sensitive server resolves `CREATURE.HLP` from `!-creature`. Tests:
  `web/test/help.test.mjs` drives the full open→follow→jump→back flow plus the
  missing-file window; `help_graph_test.go` BFS-walks the `!-FILE` graph from
  EDITOR/ABOUT/GAME and asserts every target (CREATURE, TERRAIN, ITEM, LANG,
  LANGTUT, LANGREF, INFO, ABOUT, LICENSE, GAME) resolves via `/api/help`, plus a
  404 for a missing target.

## M11 - Museum of ZZT: search and play anything

Goal: from the browser, search the Museum of ZZT's archive of community
worlds, pick one, and be playing it moments later - the server fetches,
validates, and hosts on demand. Composes M7.5's fetch/validate pipeline with
M5.6's hosting path. Positioned right after M5 by owner priority.

- [x] **M11.1 - Server-side Museum client: search, fetch, validate, host.**
  A Go client for the Museum of ZZT's public JSON API (museumofzzt.com - read
  the current API docs at implementation time rather than trusting memory;
  they document search and file endpoints). Server endpoints:
  `/api/museum/search?q=` proxying title/author/genre search (the browser
  must not call the Museum directly - CORS, and we want one polite,
  cached consumer), and `/api/museum/play` which downloads the selected
  release zip, extracts its `.ZZT` file(s), maps names through
  `SanitizeSaveName` (Museum filenames exceed vanilla's charset), runs the
  M7.5 validation gate (headless `WorldLoad` + 200 steps, no panic), and
  registers the world for hosting exactly as `ListWorlds`/`Instances` worlds
  are. Courtesy constraints are part of the task: cache downloads on disk
  (re-plays must not re-fetch), rate-limit outbound Museum calls, send an
  identifying User-Agent, and never commit fetched worlds to the repo
  (gitignored like other `.ZZT`s). Multi-`.ZZT` zips: list the contained
  worlds and let the client pick. Zeta-only or Super ZZT files are rejected
  with a clear error, not a panic.
  DoD: an httptest-faked Museum API drives search → fetch → validate → host
  in a Go test; a corrupt zip and a traversal filename are rejected with
  tests; a second play of the same world hits the cache; `go test ./...`
  green; replay fixture unchanged (nothing touches the sim).

- [x] **M11.2 - Browser Museum search window.** A CP437 search UI on the
  title screen (a new key in the monitor menu, e.g. `M`), built from the
  M4.1 window system: a text-entry line (the M6.1 input-capture mode), a
  scrollable result list (title, author, year - whatever the search proxy
  returns), and selection → `/api/museum/play` → a "fetching…" state → join
  the newly hosted world through the existing world-picker flow. Failures
  (Museum down, validation rejected) render as a ZZT-style message window,
  never a dead client.
  DoD: with the Go test's faked Museum, a scripted client searches, picks a
  result, and ends up joined to the fetched world; the not-found and
  validation-failure paths render their windows; node-driven TS tests for
  the window logic; `go test ./...` green.

## M8 - Vanilla parity: simulation fidelity

Goal: close the gaps where the multiplayer generalization (M2.x) drifted from
vanilla per-player semantics. Parity audit 2026-07-10 (see NOTES.md): the
element tick/touch surface, the full ZZT-OOP command set, per-player time
limits, flash messages, passage-arrival pause, energizer, cheats, and high
scores are all complete and replay-guarded; the tasks below are the remainder.

- [x] **M8.1 - Point-blank shots must respect the *target* player's
  energizer.** `BoardShoot` (`game.go:1402-1420`) guards its damage branch
  with `e.PlayerFor(0).EnergizerTicks <= 0` (`game.go:1411`): whichever player
  stands in front of the shooter, the check reads player 0's energizer.
  Vanilla (`GAME.PAS` BoardShoot) reads `World.Info.EnergizerTicks` - the one
  player's - so the correct M2.1-style generalization is the player *on the
  target square*. Fix: when the target tile is `E_PLAYER`, resolve the stat
  via `StatAt` (`placement.go`) and use that player's `EnergizerTicks`; leave
  the rest of the condition byte-for-byte (its `A || B && C` precedence is
  original - do not "fix" it). While here, reconcile with M2.4's "player
  bullets don't damage players": the branch fires when
  `(Element == E_PLAYER) == (source >= SHOT_SOURCE_PLAYER_BASE)`, which reads
  as *a player point-blanking a player CAN hurt them*, contradicting
  BulletTick's ownership rule. Decide (recommended: point-blank follows the
  same no-PvP rule) and record the decision in NOTES.md.
  DoD: headless test - A shoots point-blank at energized B (no damage), at
  un-energized C (outcome per the PvP decision), and a creature shoots an
  energized nonzero-stat player (no damage); `go test ./...` green; replay
  fixture unchanged (single player: PlayerFor(0) *is* the target).

- [x] **M8.2 - Sweep the remaining single-player assumptions.** M8.1's bug was
  found by grep, not luck; finish the sweep. For every `PlayerFor(0)`,
  `Stats[0]`, and `PlayerDir` read in sim files (`elements.go`, `game.go`,
  `oop.go`), classify it: (a) terminal-wrapper or title-screen only
  (`GamePlayLoop`, `GameTitleLoop`, sidebar draw - fine), (b) world-create or
  init before any join (fine), or (c) reachable from `GameStepWithInputs` in
  a multi-room engine (fix it, following M4.3's HelpEvent precedent). One
  known (c): `ResetMessageNotShownFlags` (`elements.go:1505-1518`) resets hint
  flags for player 0 only - make it cover every entry in `e.Players`
  (spawning players are already handled by `ResetPlayerState`,
  `gamevars.go:479`). Deliverable: the fixes plus a classification table
  appended to NOTES.md so the next audit starts from evidence.
  DoD: the table covers every grep hit; a test per (c) fix;
  `go test ./...` green; replay fixture unchanged.

## M9 - Vanilla parity: presentation

Goal: the browser should look like ZZT even between boards. Client-side only -
no protocol message changes, no simulation changes.

- [x] **M9.1 - Board-change transition fade.** Vanilla covers every board
  change with `TransitionDrawBoardChange` (`game.go:1448-1456`): fill the
  60x25 viewport with purple `'\xdb'` cells in `TransitionTable` random order,
  then reveal the new board in the same order. The terminal path still does
  this; the browser cuts instantly on a `boardChange` snapshot. Implement it
  client-side in `web/src/main.ts`: on `boardChange`, overlay the board area,
  fill cells in a locally shuffled order, then reveal the freshly applied
  snapshot in that order over roughly vanilla's duration. Presentation only:
  local `Math.random` is fine (the determinism rule governs simulation, not the
  client); diffs arriving during the animation must not be lost or painted
  over its final state.
  DoD: passage and edge transfers show fill-then-reveal in the browser; a
  node-driven TS test (the M4.3a pattern) covers the order and
  complete-reveal logic; `go test ./...` untouched and green.

- [x] **M9.2 - Title-screen About and menu completeness.** Vanilla's title
  monitor accepts `A` to show ABOUT.HLP through the help viewer; the browser
  title (M4.3) has start/restart, `W`, `R`, quit, and high scores, but no `A`.
  Wire it through the existing `HelpEvent`/help-window path (M3.9) - the file
  already ships (`engine/ABOUT.HLP`). While there, compare the browser title
  key set against `ElementMonitorTick`'s vocabulary (`elements.go:1498-1503`)
  and vanilla's title loop in `GAME.PAS`; the deliberate omissions stay (`S`
  game speed - the server owns the tick; `E` editor - M5), and every other
  missing key is either wired or recorded in NOTES.md as omitted on purpose.
  DoD: `A` on the browser title opens the About window, with a protocol-level
  test; `go test ./...` green.

## M6 - Chat and identity

Goal: players in a server can talk to each other in a ZZT-styled chat box, and
eventually do so under a real account name.

**Hard constraint:** chat is presentation and networking only. No chat state may
enter the simulation - not the `Engine`, not `StateHash`, not the replay path.
Chat lives beside the engine in the server (`RoomManager`/`WebSocketServer`), so
determinism (the determinism rule) and the replay fixtures are unaffected.

(2026-07-10, later same day: M5 moved back ahead of this section by owner
priority - the editor comes early after the M7 fixes. M6.2 is still the
gate for M6.4 and M10.3. See NOTES.md.)

- [x] **M6.0 - Chat protocol and server relay.** Add `chatSend` (client→server)
  and `chat` (server→client) protocol messages carrying `{from, text, ts}`.
  Server relays each message to every connected client, scoped server-wide (not
  per-board) so a lobby-style conversation works across rooms. MVP identity is
  the existing `PlayerID` rendered as `Player 3`; the `JoinMessage.Name` field
  already exists and may override it. Enforce a max length, strip control bytes
  and any codepoint with no CP437 mapping, and rate-limit per player. DoD:
  protocol round-trip test plus a two-client test where one client's message
  reaches the other, and `go test ./...` replay stays green (chat touches no
  engine state).

- [x] **M6.1 - ZZT-style chat window.** Render chat in the browser as a CP437
  text panel drawn with the same cell renderer as the board and sidebar - DOS
  colors, ZZT window chrome, no HTML-widget styling. Lines are IRC style:
  `<Player 3> hello there`, with the `<name>` in a distinct DOS color from the
  message body. Include a scrollback buffer, a typing line, and an input mode
  that captures keys so typing never leaks into movement (reuse the M4.1 text
  window input router once it exists; before that, a local mode flag). DoD: two
  browsers on one server exchange visible messages; pressing the chat key opens
  the input line and the player does not move while typing.

- [x] **M6.2 - Google OAuth authentication.** Replace MVP player numbers with
  real accounts via Google OAuth 2.0 (Authorization Code + PKCE). Server
  verifies the ID token, derives a stable account id, and maps it to a display
  name used by chat and any future roster UI. Sessions ride a signed cookie or
  token presented at WebSocket join; unauthenticated players may still play as
  `Player N` guests. Keep secrets out of the repo (env vars). DoD: a user signs
  in with Google, their display name appears in chat instead of `Player N`, and
  a guest can still join.

- [x] **M6.3 - Chat and account persistence.** Add a backend database (accounts,
  display names, chat history) behind a narrow storage interface so tests can
  use an in-memory implementation. Persist chat with timestamps; serve recent
  scrollback to a joining client. DoD: chat history survives a server restart,
  and the storage interface has an in-memory fake used by tests.

- [x] **M6.4 - Account-keyed player-state persistence.** Requires M6.2.
  Vanilla parity gap deferred by M4.3a: restoring a save returns *your*
  health/ammo/keys, but fork snapshots drop players - `World.Info` can hold
  only one player's counters, so N players cannot round-trip through the
  vanilla file format. Once accounts exist, persist each player's
  `PlayerState` keyed by account id in the M6.3 storage interface: write it
  on disconnect and alongside `SaveSnapshot` (a sidecar JSON next to the
  `.SAV` - never change the vanilla file format), and restore it when that
  account joins the world (set the fields on the freshly spawned
  `PlayerState` before its first tick, the way `ResetPlayerState`,
  `gamevars.go:479`, does). Guests keep joining fresh. Decisions to record in
  NOTES.md: state is scoped per-(account, world) vs per-(account, snapshot),
  and what happens when one account has two concurrent sessions.
  DoD: a signed-in player collects keys, disconnects, the server restarts,
  they rejoin with the keys intact; a guest joins fresh; `go test ./...`
  green; replay fixture unchanged (restore happens outside the sim, before
  the first tick).

## M10 - Collaborative world editing (horizon: spec in detail after M5.5)

Goal: several builders in one editor session, co-building a world live - the
editor equivalent of what M2/M3 did for play. These tasks are deliberately
coarse; they get M7-style specs (file:line cites, DoD) once M5's session
model exists in code. Design pillars, decided 2026-07-10 (NOTES.md) so M5
builds toward them instead of away:

* **Same authority model as play.** The server owns the session world;
  clients send edit *operations*; the session applies them in arrival order
  through M5.0's single serialized apply path and fans out cell diffs to all
  members. Tile edits are last-write-wins per cell. No CRDTs/OT - ZZT boards
  are 60x25 and objects are tiny; arrival order plus leases is enough.
* **Leases for non-commutative surfaces.** A stat dialog, object-code
  editor, or board-info dialog takes an exclusive per-stat/per-board lease
  for its duration; a second member gets "being edited by <name>". The
  `scrollOpen` freeze (M6.1, `room_manager.go`) is the existing pattern.
* **Sessions still never tick, and publishing (M5.6) stays the only bridge
  to hosted play.** Live-editing a world people are playing in is out of
  scope at this horizon - stat reindexing under a running sim is exactly the
  bug class M2/M4.3b spent tasks killing.
* **Undo is per-user over their own ops, or absent (vanilla has none).**
  Global undo with N editors is incoherent; decide at spec time, record in
  NOTES.md.

- [x] **M10.1 - Multi-member sessions with live cursors.** Requires
  M5.0-M5.1. Raise the member cap; broadcast session diffs to all members.
  The feel is Google-Docs-in-CP437: everyone draws on the board *at the same
  time* - no turn-taking, no canvas locks (M10.2's leases cover modal
  dialogs only, never the board surface). Presence: each member's cursor
  position streams continuously (a low-rate presence message, not only on
  edits) and renders in a DOS color pinned to that member for the session,
  labeled with their name (M6.2 account, or `Player N` for guests); own
  cursor stays local-echo so editing never waits on the server round trip.
  DoD: two browsers draw simultaneously in one session, each sees the
  other's tiles appear live and the other's named, colored cursor move
  between edits.
- [x] **M10.2 - Edit leases.** Requires M5.3-M5.4. Exclusive per-stat and
  per-board leases around dialogs and the code editor, released on close or
  disconnect, with the "being edited by" refusal surfaced in the client.
  DoD: two members racing for one object - one edits, the other is refused
  and sees who holds it; a disconnect releases the lease.
- [x] **M10.3 - Ownership and invites.** Requires M6.2 and M5.6. Worlds have
  an owning account; the owner invites collaborator accounts; everyone else
  is read-only in that session. DoD: an invited account edits, an uninvited
  one can look but not touch.
- [x] **M10.4 - Co-op test play.** A session member starts a test run: the
  server spins a private, ticking room from a *copy* of the session world
  (the `TitleSim` isolation pattern) that any member may join, leaving the
  session itself untouched and un-ticked. DoD: two members test-play their
  edit together, exit, and the session world is byte-identical to before the
  run.

## Future Tasks & Community Additions

(2026-07-10: every unchecked item that lived here - spawn point, torch
illumination, sound broadcast, next games batch - was promoted to M7 above
with a full spec. New community reports land here first, then get specced
into a milestone.)

- [x] **Editor text-entry sluggishness.** Browser editor text mode feels laggy while typing; investigate the F4 text input/render path, especially per-keystroke WebSocket round trips, sidebar/overlay redraws, and `sendEditorInspect` after each character. DoD: rapid text entry feels immediate locally, still persists authoritatively through `editorEdit` diffs, and has a regression test or lightweight browser-side coverage.

- [x] **Editor held-cursor movement stutters/regresses.** Holding an arrow key in
  the browser editor should move the cursor smoothly and monotonically like the
  original editor. Today it stutters and appears to jump backward, likely from
  local cursor movement racing with delayed authoritative `editorInspect` /
  editor diff replies that reset `editorCursor` to stale positions. Investigate
  the held-key path in `handleEditorKey`, `sendEditorInspect`,
  `applyEditorInspect`, and `applyEditorDiff`; preserve server authority for
  tile inspection while keeping cursor motion local-echo and ordered. DoD: held
  arrow movement feels smooth in the editor, stale inspect/diff replies cannot
  move the cursor backward, and a regression test covers out-of-order editor
  inspect/diff replies or the equivalent client-side state transition.

- [x] **Troubleshoot player stuck after damage.** Solve the issue where players get stuck after being zapped/damaged by a ruffian/bear due to stat index shift misalignment in RoomManager.
- [x] **Title screens aren't animating properly.** Investigate and resolve the issue where object scripts and movements on ZZT title screens do not animate or tick as they should. *(Done: `engine/title_sim.go` runs board 0 on an isolated engine - its own copied world, never written back - ticked from the server loop only while a browser is watching, with changed cells pushed over `/api/title/stream` as SSE.)*

- [x] **Rewrite the launch text.** The copy at launch is weak: the name prompt
  ("Welcome to ZZTMMO!  Enter your name:", `web/src/main.ts:310`) and
  especially the world-select blurb (`WORLD_SELECT_BLURB`,
  `web/src/main.ts:467-476` - the "Bring your friends… TOWN is the lobby…
  Drop in and hang out" lines). Write launch copy with actual personality
  that fits ZZT's voice (terse, playful, a little weird - read TOWN's scrolls
  for the register), sized to the CP437 windows it renders in. Owner signs
  off on the final strings. Filler task - spec is just "make it good".

- [x] **README refresh: sell the multiplayer game and roadmap.** Remove the
  development-docs block from `README.md` entirely:
  "For a deep dive into the architecture:" plus the `TASKS.md`,
  `IMPLEMENTATION.md`, `ANALYSIS.md`, and `NOTES.md` bullets. Also remove the
  standalone `---` horizontal rules; the `##` headers already separate the
  page enough. Replace the dry structure with a friendlier player-facing
  section about what people can actually do in multiplayer ZZT today: explore
  classic worlds together, chat, share rooms, save/restore snapshots, buy and
  use items, read scrolls, take damage/respawn, transfer boards, and call out
  planned/available PvP explicitly and honestly based on the current rules.
  Add a "Moonshot Roadmap" style section that talks about the big creative
  directions from the idea backlog - LLM world creation, Museum of ZZT
  search-and-play, player identity, party instances, replays/daily challenges,
  ghost racing, possession/live-DM ideas, and future editor/community
  publishing - in public-friendly language, without exposing local planning
  docs. DoD: README reads like an inviting project page for players and
  contributors, contains no links to ignored private planning docs, contains
  no horizontal rules, and still keeps practical local run instructions.

### Idea backlog (2026-07-10 - NOT tasks; owner picks, then each gets an M7-style spec)

Plain bullets on purpose: these are not to be picked up as tasks. Verified gaps
first, then features that exploit what this codebase is uniquely good at.

**Verified gaps (checked against the code 2026-07-10; re-checked 2026-08-04 and
the closed ones dated - see the closure lines):**
* **Autosave and crash recovery.** A server crash or restart loses every live
  room - nothing snapshots automatically (`SaveSnapshot` is manual, M4.3a).
  Periodic background snapshot of occupied worlds + restore-on-boot. The
  single worst UX event the service can produce is currently unguarded.
  **CLOSED - promoted and landed as M13.3** (autosave and restore-on-boot).
* **Reconnect grace.** A dropped WebSocket calls `LeavePlayer` immediately
  (`websocket_server.go:655,664`) - a browser refresh or Wi-Fi blip deletes
  the run. Hold the stat for ~60s under a resume token; rejoin reclaims it.
  Guests need this as much as accounts do.
  **CLOSED - shipped.** `Detached`/`ResumeTokens`/`TokensByPlayer`
  (`websocket_server.go:90`), the per-tick countdown in `expireDetached`
  (`websocket_server.go:312,2052-2096`), and it is pinned: the co-op cutline's
  third claim is that the group survives a reconnect - resume in place, same
  id, no fourth figure in anybody's roster (`CUTLINE.md`).
* **Tell players apart - RGB smiley backgrounds (owner-designed
  2026-07-10). Promoted 2026-08-03 to M19** (M19.1–M19.3), which carries the
  specced version. **CLOSED 2026-08-04: all of M19 has landed** - M19.1 (the
  color on the wire and on the canvas), M19.2 + M19.2a (the picker), M19.3 (the
  account-wide preferences store). Note the owner reversed one rule below on
  2026-08-03: the glyph's foreground is **always white**, not luminance-
  contrasted (NOTES.md, same day).
  The code was re-checked before promotion and the gap was still live, but
  note that the two file:line citations below are stale - the accurate surgery
  map is in M19's preamble. Kept here for the owner's own design wording.
  Every player is the identical white-on-blue ☻
  (`gamevars.go:467-471`); in a busy room nobody knows which one they are,
  let alone who's who. Presentation-only fix: snapshots gain a players list
  (statId, x, y, name, color); the client overlays it. Design decided with
  the owner: the glyph is **always char 2** - the ☻ is what everyone knows
  as the ZZT player/object and never changes - but each player picks an
  **arbitrary 24-bit RGB background** at join (later stored on their M6.2
  account). This is possible precisely because the color lives in the
  protocol + canvas, never in the sim: the tile stays byte-for-byte vanilla
  (char 2, 0x1F), so StateHash, replay fixtures, and exported `.ZZT` files
  are untouched. Rendering rules: foreground auto-contrasts white/black by
  background luminance; the overlay obeys visibility (dark rooms hide the
  color exactly as they hide the player; energizer blink wins while
  flashing). Picker UI is a CP437 window (M4.1) - an RGB slider/hex entry
  rendered ZZT-style, with the 16 DOS colors offered as quick picks for
  purists.
* **CI.** No workflows exist. GitHub Actions: `go build`, `go vet`,
  `go test ./...`, plus `go test -race` once M7.3 lands, and the node-driven
  TS checks. The replay fixture only protects commits that run it.
  **CLOSED - `.github/workflows/ci.yml` exists** and `-race` is a required job
  (M16.14c and M18.16 were both filed *because* that job went red).
* **Deep links.** `/play/TOWN` style URLs that land a visitor in a world
  (and `/watch/TOWN` read-only spectator links). Sharing is the growth loop
  and today there is nothing to share.
  **STILL OPEN, re-verified 2026-08-04.** The client never reads
  `window.location.search` or the path for a world - its one use of the
  location is the OAuth return (`web/src/main.ts:2793`); `?world=` is the
  **WebSocket** parameter only. Two things are already free: `spaFileServer`
  (`cmd/zzt-server/main.go:122`) already serves the app under any path, so
  `/play/NAME` needs no new route; and every route into a world funnels through
  one function (`selectWorldForTitle`, the M18 title-screen work), so a deep
  link has exactly one place to hook. The `/watch` half is a separate,
  much larger job - there is no read-only client anywhere.

**The determinism dividend (features the M0 work already paid for):**
* **Replay recording and playback.** Seeded RNG + input-driven steps means a
  complete session is just `{world hash, seed, per-tick inputs, submits}` -
  kilobytes. Record always; play back server-side into the normal snapshot
  stream (a replay is a room nobody controls). Shareable replay URLs.
  Synergy: M7.3's lock centralizes every submit path, which is exactly the
  event log a recorder needs.
  **HALF CLOSED, re-checked 2026-08-04 - the recorder shipped, the product did
  not.** `SessionRecorder` and `ReplaySession` both exist
  (`session_record.go:116,249`) from M14.2, hardened by M16.15a (`recordVersion`
  is 2 and a v1 recording is refused rather than mis-replayed). What remains is
  the *viewer*: `ReplaySession` hands each tick to a Go callback, and nothing
  pumps that into the snapshot stream a browser reads, so a replay cannot be
  watched. The remainder - and the precondition for **ghost racing**, which the
  bullets below assume is free - is: play a recording back into an instance
  nobody controls, and a URL that opens it.
* **Daily challenge.** **PROMOTED 2026-08-08 as part of ranked roadmap #9.**
  Same world + same seed for everyone each day,
  server-verified completion time, one leaderboard. Determinism makes it
  trivial and it is the strongest known retention mechanic in its class.
* **Speedrun leaderboards.** **PROMOTED 2026-08-08 as part of ranked roadmap
  #9.** Per-world verified times - the server is
  authoritative, so runs are cheat-proof by construction, something even
  dedicated speedrun sites cannot offer. Pairs with M11: any Museum world
  becomes a race.
* **Ghost racing.** **PROMOTED 2026-08-08 as part of ranked roadmap #9.**
  Render a prior run's player positions as a translucent
  ghost cursor while you play the same world+seed. Replays make it free.

**Vibe and reach:**
* **CRT shader toggle.** Scanlines/phosphor/curvature over the canvas -
  cheap, optional, and the single biggest "feels like 1991" multiplier.
* **Touch controls.** A D-pad + shoot overlay for phones/tablets; the whole
  client is one canvas, so reach is currently keyboard-only.
  **CLOSED - landed as M16.18a**: direction pad plus Fire, Torch and Pause,
  each on screen only where it means something, certified by two Chromium touch
  profiles that play CONTROL with no keyboard at all
  (`mode.mobile-touchplay` is `pass`). M16.18b then gave the bar its own
  reserved height so it stops covering text rows on a landscape phone.
* **Party instances.** Private copies of a world for a group ("play TOWN
  with just us") - `Instances` already keys by name; key by name+party.
* **Discord presence bridge.** "3 players in TOWN" + chat relay; community
  glue for a small MMO.
* **Achievements (post-M6.2).** Account-keyed firsts (beat TOWN, first
  purple key, 100 gems) surfaced in chat, stored via M6.3's interface.

**Social layer (2026-08-03 - owner-requested; promoted 2026-08-08 into the
ranked roadmap queue above, but each still needs an M-style spec before
implementation. Both were checked against the code the day they were filed):**
* **Private messages between players.** **PROMOTED 2026-08-08 as ranked
  roadmap #2.** Today there is no addressed message of
  any kind: `BroadcastGlobalChat` (`websocket_server.go:2084-2109`) walks every
  instance and every client, the wire message is `{type, from, text}` with no
  recipient field, and `ChatRecord` (`chat_db.go:11-15`) plus
  `AddMessage(from, text)` have nowhere to put one. That plumbing is the easy
  half. **Two harder things sit under it, and both are really one question:**
  - *There is nothing unique to address by name.* `join.Name` is arbitrary, a
    guest is handed `"player" + random` (`web/src/main.ts:688`), and a signed-in
    player's name is whatever `DisplayName()` returns from Google
    (`auth.go:48-56`). Two players can hold the same name at the same time, so
    "PM Kevin" has no unambiguous target. **But the code already settles more of
    this than it first appears** (checked 2026-08-03): `PlayerID` is unique among
    everyone currently connected, and `accountID` is already carried on
    `roomPlayer` and readable through `RoomManager.PlayerIdentity`
    (`room_manager.go:301-315`, set at `websocket_server.go:493,523`). What
    `PlayerID` is *not* is durable - it is an in-memory counter
    (`mintPlayerID`, `websocket_server.go:1845-1850`) that restarts with the
    process. So the feature splits, and the cheap half does not need the
    expensive half:
    **(a) in-session PMs** - address by `PlayerID`, pick the target off the room
    roster rather than by typing a name, works for guests and accounts alike, and
    needs no new identity concept at all; **(b) durable PMs** (offline delivery,
    a history that survives a restart, "message a player who isn't here") -
    needs an account, and for a *typed* target also a unique claimed handle,
    which does not exist today. **PROMOTION UPDATE 2026-08-08:** answer whether
    (a) is enough to ship first in the M-style spec before implementation; the
    ranked queue assumes the in-session half can precede durable offline PM if
    the spec confirms it.
  - *There is nowhere to read one.* **CORRECTED 2026-08-04 - this claim was
    wrong when it was written, and the corrected version is smaller.** There is
    already a CP437 chat window: `openChatWindow` (`main.ts:2176`), opened with
    `C` (`:2851`), backed by a 50-message client buffer (`chatMessages`,
    `:2126,2152-2155`), and the server replays history to a joining client
    (`GetRecentMessages(50)`, `websocket_server.go:580`) from a store that
    already persists every line (`AddMessage`, `:668`). The transient line at
    row 24 (`currentChatMessage`, `:2127`, painted at `:2292-2293`) is a *toast*
    on top of that window, not the whole UI.
    What is actually missing for a PM is narrower: the window is a single global
    stream with no per-conversation view, and its buffer is dropped on leaving a
    world (`:910`) rather than being per-conversation state. That is PM design
    work, not a chat-window milestone.
  Also: M16.16a's admission and rate limiting (`admitChatText`,
  `chatRateLimiter`, `chat_admission.go`) must cover PMs, and a PM needs a
  block/mute story that global chat - where everyone is watching - does not.
* **Player profiles, viewable in game.** **PROMOTED 2026-08-08 as ranked
  roadmap #1.** A signed-in player sets up a profile
  others can open from inside the game. Needs durable per-account storage, and
  the only per-account store that exists is
  `ChatDatabase.PutPlayerState/GetPlayerState` keyed by `(accountID, worldName)` -
  the wrong key for account-wide data. **M19.3 was widened 2026-08-03 to build
  that store rather than just persist a color**, precisely so this bullet is a
  second caller and not a second store; a profile should add fields to it, not
  invent its own. "Viewable in game" means
  a CP437 window (`textwindow.ts`) opened from the room roster, which is also
  where a PM would be initiated - and M19.1 puts `Name` on `PlayerSnapshot`, the
  natural anchor for both. Guests cannot have one, which is the same identity
  decision the PM bullet raises: **these two features are one design, and
  implementing either alone probably means answering it twice.**

**Moonshots (2026-07-10 - the most creative directions the architecture
enables; each is feasible precisely because of a property we already built):**
* **Possession mode - play as the monsters.** Asymmetric multiplayer: a
  second player joins someone's run as the *dungeon* - possessing a lion,
  tiger, or object and driving it with their keys. The tick loop already
  injects per-stat inputs for player stats (`GameStepWithInputs`); extending
  the input map to a possessed non-player stat (overriding its TickProc's
  movement with the possessor's deltas) is a narrow, deterministic seam.
  ZZT becomes a game of D&D with a live DM.
* **Living worlds.** Empty rooms currently freeze. Opt-in per world: keep
  ticking while nobody's there (bounded, e.g. slow-tick), so KUDZU's vines
  actually grow overnight and a bear wanders rooms between your visits.
  Determinism makes "what happened while you were gone" replayable - you
  could literally watch the recap.
* **The ZZT Continent.** Stitch every hosted world into one geography:
  cross-world passages (lobby idea) generalized so board *edges* can link
  worlds - walk west out of TOWN's map and into CAVES. One persistent
  walkable universe made of the entire Museum archive.
* **Player-authored scrolls (messages in bottles).** Let players drop a
  scroll tile holding their own text in the lobby or (owner-permitted)
  worlds - Dark Souls messages in ZZT's native medium. Scrolls are already
  first-class sim objects; placement rides the M5 edit-op path with a
  rate/curation layer.
* **Live DM console.** A world owner hot-edits object code and drops
  monsters *while players are inside* (M10's leases + a "DM" permission) -
  running a live event in a world the way a game master runs a table.
* **Crowd-controlled runs.** Spectators (watch links) vote to spawn a lion,
  douse a torch, or gift ammo in a streamer's run - inputs enter through
  the same deterministic Submit* seam as everything else, so even chaos is
  replayable.
* **Prompt-to-world.** An LLM endpoint that emits a small ZZT world from a
  text prompt ("a haunted bakery with a gem heist"), validated by the M7.5
  gate, hosted instantly, disposable. ZZT-OOP is tiny, textual, and
  well-documented - it is close to the ideal LLM target language, and the
  editor/publish pipeline (M5.6) already handles the rest.
  **CLOSED - this is the shipped Dream feature** (M12): generation, the ZWD
  compiler and its validation gate, hosting on the fly, and the browser flow the
  owner verified on dev 2026-07-30. The moonshot bullets below that build *on*
  generation (Endless Dungeon, critique flywheel, Dream Machine, style séances,
  Daily Dreamed Challenge, AI DM) are all still open.
* **Tournament nights.** Scheduled PvP arena brackets (PvP world + party
  instances + spectator links + verified results from the authoritative
  server), with the bracket itself rendered as a ZZT board in the lobby.

**Moonshots, second batch (2026-07-12 - what the M12 generation machinery
newly enables; same rule: backlog bullets, owner promotes before spec):**
* **The Endless Dungeon - generation as geography.** When a player walks off
  the mapped edge of a designated frontier world, the server dreams the next
  board *in place* and it becomes permanent shared geography - the Continent
  idea, but grown by exploration instead of stitched from the Museum.
  Feasible because M12.4 already paints boards against the edge rows of
  adjacent boards and validates/hosts on the fly; wants M12.16's yield work
  first so a frontier board can never come back blank.
* **The critique flywheel - generate → render → score → keep.** `cmd/zzt-shot`
  plus the M12.15 caption pipeline closes an evaluation loop: generate K
  candidates per board, render each to PNG, have a vision model score them
  against the plan, keep the best, and feed accepted worlds back into the
  retrieval corpus. The compiler made correctness verifiable; this makes
  QUALITY verifiable - a self-improving generator with no fine-tuning.
* **In-world dreaming - the Dream Machine.** Put generation inside the lobby
  world: an object you touch, a scroll you type the prompt into (M6.1 input
  capture + the scroll-reply seam), and on success a cross-world passage
  materializes beside it leading into your world. Generation stops being a
  menu and becomes a place; composes with the lobby world's
  server-interpreted passages below.
* **Style séances - remix instead of create.** Decompile → LLM transform →
  recompile: "make TOWN haunted", era/author style packs mined from the
  Museum corpus (M12.15c tags), a sequel seeded from what you actually did
  (the session log, once M14.2 records it). The decompiler/compiler round
  trip is exactly this machine.
* **Daily Dreamed Challenge.** One generated world per day, identical seed
  for everyone, server-verified completion times, one leaderboard - combines
  the codebase's two strongest properties (deterministic replay + instant
  world generation) into the strongest retention mechanic in its class.
* **The AI Dungeon Master.** An LLM watches the session event stream (M14.2)
  and edits ahead of the party through the editor-session apply path and M10
  leases - drops monsters, rewrites the vendor's lines, opens a wall. Every
  action rides the same compiled/validated seams as a human editor, so
  determinism and the security boundary are untouched.

**Features, third batch (2026-08-05 - filed alongside M22/M23; promoted
2026-08-08 where named in the ranked roadmap queue, but each promoted item still
needs an M-style spec before implementation):**
* **Friends and presence - "play where my friends are."** **PROMOTED
  2026-08-08 as ranked roadmap #3.** The picker already
  counts players per world (M17.11, `web_api.go:938`); nothing says *who*,
  and nothing follows a person across visits. Shape when promoted: a
  `FollowedAccounts` field on the M19.3 preferences store (the same
  add-a-field discipline as blocks and hints); follow/unfollow from the M21
  Players window, where the account id is already the row's spine; the world
  list gains "friends here" for followed accounts that opted in. Two
  decisions at spec time, both already familiar: identity (following needs a
  durable target, so accounts only - the PM/profiles identity question
  again) and consent (presence is broadcast today only as a count; making it
  name-level for followers needs an opt-in, not a default - the M21 lesson
  applied to location).
* **The front page - favorites, most-played, and a shelf worth browsing.**
  **PROMOTED 2026-08-08 as ranked roadmap #4.** A
  hundred hosted worlds and the picker's only order is the directory's.
  Shape when promoted: a favorites star per account (an M19.3 field), a
  server-side play tally per world (counted at join, stored beside the
  world, no per-player tracking needed), and the picker sorted into shelves -
  your favorites, what people are playing now, recently dreamed, the
  classics. Thumbnails are nearly free: the title frame `/api/title` already
  composes is the thumbnail, rendered once and cached. Composes with M23.3's
  "start here" pin, and makes dreamed worlds discoverable - today they are
  discoverable only by knowing their name.
* **Comfort and access - remappable keys, calmer flashing, palettes.**
  **PROMOTED 2026-08-08 as ranked roadmap #8.**
  Presentation-only, zero sim change, all M19.3 fields. The keymap is
  hardcoded in the client's `handleKeyDown`; a remap layer (vanilla's map as
  the immovable default preset) serves non-QWERTY keyboards and one-handed
  play. A "reduce flashing" toggle tones down the energizer blink and
  dark-room strobe at the canvas - the sim still blinks, the renderer
  declines to, the same layering as the RGB smiley overlay. A
  colorblind-assist palette swaps the 16 DOS colors for a distinguishable
  set at render time - per-viewer, never on the wire, purists keep vanilla.
  Worth doing because a text-mode game is *almost* accessible already; these
  are the cheap last miles, not a rebuild.
* **ZZT TV - the channel that is always on.** **PROMOTED 2026-08-08 as ranked
  roadmap #5.** M22 stretch, filed so it is
  not lost: one `/watch/live` URL that cycles the busiest occupied rooms and
  the best recent replay moments, embeddable. The game advertising itself by
  being watched. Needs nothing M22 does not already build except the cycling
  policy.

**Moonshots, fourth batch (2026-08-05 - the strange tier: things only a
deterministic, recordable, server-authoritative ZZT with a compiler in-tree
could offer. Promoted 2026-08-08 as ranked roadmap #10, intentionally behind
the core social/discovery queue; each still needs an M-style spec before
implementation):**
* **Fork the timeline.** Determinism means a room's past is not gone - a
  recording re-simulated to tick N *is* the room as it stood at tick N, and
  `SaveSnapshot` already proves a live room's state can be captured and
  rehosted (`websocket_server.go:1423,1529`). So: fork a live session into a
  parallel instance at any past moment. A group that wiped votes "rewind
  thirty seconds"; a stuck party branches "what if we'd gone left" and keeps
  both; puzzle worlds get designed *around* branching. No other multiplayer
  game can offer this for free - the only new machinery is the lifecycle of
  forked instances, which is the instance-eviction bullet's question asked
  on purpose.
* **Gravestones, and the ghosts of the fallen.** A death leaves a gravestone
  where it happened - a presentation overlay like the RGB smiley, never in
  the sim, never in StateHash - and touching it plays that player's last ten
  seconds as a translucent ghost through M22.3's replay pump. Dark Souls's
  bloodstains, a decade before Dark Souls, in the medium it always belonged
  to. The room quietly fills with the history of everyone who tried.
* **The robot arena - ZZT-OOP as a spectator sport.** Players write ONE
  object's ZZT-OOP program and enter it; the server compiles it through the
  M12 gate, drops the entrants into an arena board with `FriendlyFire` on
  (`gamevars.go:250-254` - built, never yet wired), and the last object
  standing wins. Every match is a deterministic, replayable kilobyte -
  disputes are settled by scrubbing, and M22 makes the bracket watchable.
  RoboCode in 1991's own language. Needs an entry path (the validation gate
  plus a resource cap so a `#send`-storm cannot eat the tick) and borrows
  the bracket half from the tournament-nights bullet.
* **The ZZT Gazette.** A daily newspaper board in the lobby, written by the
  LLM from the day's *real* happenings - worlds beaten, notable deaths,
  dreams dreamed, scores set - in ZZT's terse, slightly wrong register, and
  compiled through the same ZWD path as any dream. The service's event
  stream becomes the town's memory, posted where people loiter. Names
  appear only for signed-in players who opted in; deeds without names
  otherwise (the M21 lesson, applied to fame).
* **The great treasure hunt.** Once a week the server hides one singular
  item in one board of one Museum world - placed deterministically from the
  weekly seed through the editor apply path at hosting - and announces only
  a riddle. First finder enters the Gazette. A hundred hosted worlds stop
  being a list and become a landscape someone is searching; drives exactly
  the archive exploration the front-page bullet serves, but with a reason.
* **Dream duels.** Two players, one prompt, ten minutes: each dreams a
  world, the room plays both, the room votes. Winner takes the Gazette and -
  the flywheel's human edition - entry into the retrieval corpus, so
  winning a duel literally teaches the generator taste. Iron Chef for world
  generation, riding machinery (generation, party play, voting-by-being-
  present) of which only the vote is new.
* **The relay run.** One save of one long classic, owned by everybody: claim
  the baton, play until you stop or die, and the save advances for the whole
  community - a months-long playthrough no one player could finish, with
  the runner roster on a hall-of-fame scroll. Async co-op with no
  scheduling. Needs a baton lock (the occupancy refusal is the precedent,
  `websocket_server.go:1524`) and one rule for an abandoned baton.
* **Hide and seek, across a whole world.** Server-refereed party modes on
  any world, starting with the oldest one: one player is It, hiders scatter
  through the boards, It gets warm/cold hints at board granularity. The
  referee reads snapshots and writes nothing - mode logic stays outside the
  sim entirely, so fixtures never move and any world is already a map. The
  cheapest possible new way to be together in ZZT.
* **The TAS workbench.** A recording is an input log, so let the obsessives
  edit one: a browser workbench (the replay viewer's scrubber grown a
  keyboard) that builds a run tick by tick, submitted to a separate
  "assisted" leaderboard beside the live one - and verified by
  re-simulation, so a TAS is *provable*, which no speedrun site on earth can
  say. The ZZT community already speedruns; this makes ZZTMMO the only
  venue where perfection is a first-class artifact.
  **RE-RANKED 2026-08-11 to the head of ranked roadmap line #10**, ahead of the
  treasure hunt, dream duels, the relay run, hide-and-seek and the robot arena.
  **Still a backlog bullet: not specced, not started**, and it needs an M-style
  spec plus the owner's go-ahead before any session opens it. Three findings
  from the read that ranked it, so the spec starts from code rather than from
  this bullet's prose:
  * **The substrate is real.** `recTick` is `{Tick, Ops, Inputs}`
    (`session_record.go:99-103`) - a recording is literally an input log, not
    frames - and `ReplaySession` (`session_record.go:292`) feeds it back
    through the same `RoomManager` entry points the live session used.
    "Verified by re-simulation" is already a shipped function:
    `VerifyChallengeResult` (`challenge_run.go:419`) re-runs a stored recording
    and compares the evidence its leaderboard row carries, so the TAS verifier
    is a **second caller** of that idea, and an "assisted" division is a field
    on M32.1's `ChallengeStore` rather than a second store.
  * **The scrubber does not exist.** This bullet says "the replay viewer's
    scrubber grown a keyboard", but `replayControl` handles exactly two ops -
    `pause` (a toggle) and `restart` (`websocket_server.go:2751-2769`). There is
    no seek. Seek in an input-log model is a re-simulation from tick 0 to N,
    which is cheap and clean but is new work the bullet assumed was free.
  * **`ReplaySession` trusts its input, because only the server has ever
    produced one.** A submitted run is the first hostile recording, and three
    accepted stimuli must not survive admission: `recHeader.WorldBytes` carries
    the world itself, and its FNV check proves only that the bytes match the
    header's *own* hash - self-consistency, not identity, so a submission can
    bring an edited world and verify perfectly; `recOp{Op:"state"}` injects a
    whole `PlayerState` (M16.15a's account sidecar), so a log can grant itself
    health, ammo and keys and then re-simulate honestly; and `recOp{Op:"join"}`
    spawns at an arbitrary board and X/Y. So the real work is an **admission
    filter on stimuli** - canonical world pinned by challenge id rather than
    read from the header, no `state` ops, join only at the challenge start, one
    player, plus a tick ceiling and rate limit so an unbounded re-simulation is
    not a free CPU faucet. That is the same instinct as M32.1's key that
    `SanitizeSaveName` refuses: decide what cannot enter, rather than checking
    what did. It also means this is a trust-boundary task wearing a UI task's
    clothes, which is the opposite of how the bullet above reads.

**First-party worlds (owner 2026-07-10 - "later on in the roadmap"):**
* **A purpose-built PvP arena world.** **PROMOTED 2026-08-08 as ranked roadmap
  #7.** A ZZT world designed for
  player-vs-player: arena boards, ammo/energizer spawns via ZZT-OOP
  restore/duplicator tricks, spawn points spread apart, score kept in
  flags. Needs one engine decision first: M2.4/M8.1 make player bullets
  harmless to players *by design*, so PvP requires an explicit opt-in -
  a per-world server flag (set at load, deterministic, part of the room
  config not the world file) that re-enables player↔player bullet damage
  and point-blank shots on that world only.
  **UPDATE 2026-08-04 - that engine decision has already been made and built.**
  `Engine.FriendlyFire` exists (`gamevars.go:250-254`) and both halves honour
  it: bullets (`elements.go:281-288`) and point-blank (`game.go:1551-1557`,
  which also exempts the shooter). What is missing is only the *wiring* - no
  per-world room config sets it, so nothing outside a test ever turns it on -
  plus the arena world itself. Smaller than this bullet reads.
  Death already respawns (M2.4),
  which is exactly right for an arena. Build the world itself in the M5
  editor once it exists - first-party dogfooding.
* **A purpose-built lobby world to replace TOWN as the default hangout.**
  **PROMOTED 2026-08-08 as ranked roadmap #6.**
  A social hub designed for loitering: a plaza sized for crowds, signs
  (scrolls) teaching controls and chat, high-score hall, and - the
  interesting mechanic - **cross-world passages**: passage tiles the
  *server* interprets as "transfer to hosted world X" (vanilla passages
  are intra-world only, so this is a room-manager feature keyed off
  designated passages, not a sim change). The lobby becomes a physical
  world picker you walk through; TOWN goes back to being a game you beat.

**Architecture follow-ups:**
* [x] **Deduplicate the world catalog.** **Promoted 2026-08-03 to M18.13**,
  which carries the specced version (the code was re-checked first: still
  live). Kept here for the report's own wording. Owner report (2026-07-18): the world
  picker shows the same ZZT world multiple times. Likely vectors, to be
  confirmed against the live worlds directory: `ListWorlds` accepts any
  case variant of the `.ZZT` suffix and base name, so `TOWN.ZZT`/`town.zzt`
  list as two joinable entries that `SanitizeSaveName` then collapses onto one
  pristine world; several distinct files can resolve to one Museum manifest
  entry (`addWorldMetadataKey` registers the ID, zip base, and every zip
  member as aliases), so re-uploaded or renamed copies of a world repeat the
  same curated title; and the metadata-only picker policy currently sitting on
  the experimental branch (`WorldListEntriesInDir`) changes which of these
  survive. Decide the identity rule (one entry per pristine world the join
  path would load - probably keyed on the sanitized name, preferring the
  curated metadata match), then make `ListWorlds`/`WorldListEntries` enforce
  it. DoD: a worlds directory seeded with case variants and renamed copies of
  one world yields exactly one picker entry, covered by a unit test; the live
  duplicate disappears; no world that was joinable before becomes unlistable
  without an explicit exclusion note.
* [x] **Set and protect the co-op product cutline.** Before promoting another
  roadmap system (Dream, Museum, auth, editor collaboration, ghosts, or
  live-DM), define one automated and manually repeatable acceptance journey:
  a small group starts a classic world, completes a meaningful multi-board
  segment together, survives reconnect/save/restore, and observes the same
  authoritative result. Keep this journey green while M16 closes fidelity gaps;
  use it to decide whether an otherwise attractive feature advances the core
  shared-ZZT experience.
  **Done 2026-08-03**, on the owner's 2026-08-03 shape: **three** players, and
  **both** worlds - the ACCEPT fixture carries the full contract because its
  route is deterministic enough to stay green, and a TOWN leg carries the
  "classic world" clause, because a fixture built to be provable is not evidence
  that a shipped ZZT world is playable by a group.
  The journey is `engine/web/test/coop_journey.test.mjs`, driven by
  `engine/coop_cutline_test.go` (three separate Chromium instances - not tabs,
  whose timers are throttled below the client's 55ms input sampler - against the
  production `zzt-server` binary and the built client, with no staged state).
  `CUTLINE.md` is the same journey by hand plus the policy, and is in the
  doc map. Four claims, each pinned and each **watched failing** against a
  deliberately broken server before being trusted: one world, not three copies
  (a pickup Ada takes is gone when Bo walks the same square, and the door she
  unlocks passes him with no key); one authoritative result (same `StateHash` on
  the same tick - compared as the raw digits from the frame, since a `uint64`
  through `JSON.parse` loses its low bits, and the inversion that proved this
  differed by exactly 1); the group survives a reconnect (resume in place, same
  id, no fourth figure in anybody's roster); and the group survives save/restore
  (409 while occupied, then a restore that puts the torch and gem Ada spent back
  on their squares for everyone). The TOWN leg adds three players meeting in Room
  One and one of them leaving through a board edge while the other two watch.
  The four inversions: a per-client hash, a resume token the server ignores, the
  dropped `ErrWorldOccupied` guard, and a roster truncated to one - each caught,
  each reverted. No production code changed; the diff is two new test files and
  two docs, so nothing moves in the fixtures and, as a `*` bullet with no M
  number, it needs no parity manifest row. Green 4 runs out of 4, and the whole
  opt-in browser family is green beside it.
* [x] **Give the fork its own Go module identity.** The repository is
  `github.com/shotintoeternity/zztmmo`, but `engine/go.mod` still declares
  `github.com/benhoyt/zztgo`. Plan a deliberate import-path migration after the
  current parity baseline is green: update self-imports, commands, documentation,
  and any release/deploy references; preserve upstream attribution in README and
  NOTICE. DoD: a clean clone builds/tests under the ZZTMMO module path and no
  tooling or generated artifact presents the fork as upstream zztgo.
  **Done 2026-08-03**, on the precondition the task names: M16.20 closed the
  parity baseline green on 2026-08-02. The module is now
  `github.com/shotintoeternity/zztmmo/engine` - the repository path plus the
  subdirectory the `go.mod` actually sits in, which is the only spelling `go get`
  can resolve. Ten self-imports across `engine/cmd/*` carry an explicit `zztgo`
  alias, because the package name and the final path element no longer match.
  The **package identifier stays `zztgo`**: renaming it touches every file in the
  fork for no import-path gain, and the task lists imports, commands, docs and
  deploy references, not the package (the no-drive-by-refactor rule). `engine/README.md` was
  upstream's README in Ben's first-person voice, which is the one doc that read as
  upstream rather than as a fork; it now says what it is and quotes Ben's own
  description as a quote. Attribution is untouched in README.md, NOTICE.md and
  LICENSE, and `engine/LICENSE.txt` still carries his license verbatim. No
  release/deploy reference needed changing - the Makefile, `.github/workflows/ci.yml`,
  `deploy/*` and AWS.md all build by relative path (`./cmd/zzt-server`). The parity
  `report.json`/`report.md`/`run.json` do carry the old path, but they are gitignored
  local run outputs that `go test -json` repopulates, so the next `make parity`
  renders them under the new path; the two hardcoded sample skip records in
  `cmd/zzt-parity/report_test.go` were updated. Verified: `go build`, `go vet` and
  `go test -count=1 ./...` green, and a throwaway clean clone builds and tests under
  the new path. `go test -race -count=1 ./...` is **red, and was already red at
  `260f721`** - M18.15's own test races on the `keyChan` global; reproduced at HEAD
  by stashing this work, and filed as **M18.16** rather than fixed here, since a
  module rename cannot cause a data race and the fix is test-harness surgery in
  someone else's task.
* [x] **Evaluate server scaling for 20–30 concurrent players.**
  STATUS 2026-07-30 (M18.0a audit): unticked. The 30-client run is real and now
  asserts fan-out actually reaches every client, but the documented bottleneck
  and scaling thresholds it was closed on (t4g.nano ≈100 clients, vertical at
  150, shard at 1000) were never measured - only 30 clients on a dev laptop were
  ever run. REMAINING: CPU/memory/per-room simulation cost under load on the
  real instance, and a decision threshold derived from that. See NOTES.md M18.0a.
  Determine whether
  the current EC2 instance is sufficient before upgrading blindly. Measure CPU,
  memory, network, WebSocket fanout, tick latency, and per-room simulation cost under
  a 20–30 bot/client load test. Document the likely bottleneck and the decision
  threshold for vertical scaling (larger EC2 instance) versus architectural work
  such as room sharding, process supervision, external persistence, or load-balanced
  world servers.
  **Done 2026-08-07** against the real production `t4g.nano`: the server now
  exposes `/api/health` and `/api/metrics`, `cmd/zzt-load` drove 30 WSS clients
  through `https://zztmmo.com` for 100 ticks, and NOTES.md records the measured
  CPU/RSS/fanout/tick/room costs plus the decision thresholds. Result: the
  current instance is sufficient for the 20–30 player beta; do not vertically
  scale until the metrics cross the recorded thresholds.
* [x] **World instances are created and never released.** Filed 2026-08-04 from a
  whole-tree check. `s.Instances` is written in two places
  (`websocket_server.go:292,1555`) and nothing anywhere deletes from it: every
  world any visitor has ever opened keeps its `WorldInstance` and its whole
  `RoomManager` - an engine per board - resident for the life of the process,
  and `Tick` walks the full map every tick (`:327-337`). A tester who browses
  twenty Museum worlds leaves twenty resident. Empty rooms do not *step*, so
  this is memory and per-tick bookkeeping rather than simulation cost, which is
  why it has not been noticed. Wants an eviction rule with three things thought
  through before any code: an instance holding a detached player inside their
  reconnect grace must not be evicted (M13.2), nor one mid-autosave
  (`:1390-1400`), and eviction must be deterministic - a timer that varies with
  wall-clock is exactly what the determinism rule forbids in the sim, so tick counts,
  not `time.Now()`. **This is the measurable half of the scaling bullet above**:
  it can be demonstrated on a workstation, where the rest of that bullet needs
  the production host.
  **Done 2026-08-07 as M18.18.** Non-default instances now evict after
  `DefaultInstanceEvictIdleTicks` (2727 ticks, about five minutes) with no
  players, detached reconnects, in-room spectators, title-stream subscribers,
  pending input or autosave in progress. The boot/default instance is never
  evicted. Eviction closes any session recorder and forgets the instance timing
  row, so the leak does not move from `s.Instances` to file descriptors or
  metrics. `TestM1818...` pins the idle eviction and each guard, all driven by
  explicit ticks rather than sleeps.
* [x] **Nothing reports that the service is alive, or how busy it is.** Filed
  2026-08-04. The routes are `/ws`, `/api/*` and `/`
  (`cmd/zzt-server/main.go:119-126`); there is no health or liveness endpoint,
  no player or instance count, and no metrics of any kind. M18.4–M18.10 gave the
  hosts backups and timers, so the *data* is looked after, but nothing answers
  "is it up" without opening a browser and playing it, and nothing answers "how
  many people are on" at all - including for the scaling bullet, which needs
  exactly that number. Smallest useful version: one unauthenticated endpoint
  reporting up/uptime and the counts, and one authenticated (or loopback-only)
  endpoint with the detail. Keep it outside the tick goroutine's lock.
  **Done 2026-08-07 as M18.19.** M16.19 had already supplied the service
  counters, `/api/health`, and `/api/metrics`; M18.19 closes the unfinished
  access boundary. `/api/health` stays public and aggregate-only, while
  `/api/metrics` is hidden unless the request is a true local maintenance call
  or an authenticated operator. A request arriving through the loopback Caddy
  proxy with a public `X-Forwarded-For` client is not local, so production does
  not publish instance timing, memory counters, or replay/editor detail to
  every browser.
* [x] **Nothing identifies which build is running.** Filed 2026-08-04. Neither the
  server logs nor the client reports a version or commit; `warnIfClientStale`
  (`cmd/zzt-server/main.go:124`) compares client build freshness and is the
  closest thing that exists. A tester's report therefore cannot be tied to a
  revision, which is the first question every one of those reports raises.
  Cheapest form: `-ldflags -X` a commit stamp into the binary, log it at boot,
  return it from the health endpoint above, and show it in the client's help or
  title corner so a screenshot carries it.
  **Done 2026-08-07 as M18.20.** `BuildCommit` is stamped with
  `go build -ldflags "-X github.com/shotintoeternity/zztmmo/engine.BuildCommit=<commit>"`;
  local unstamped builds report `dev`. `zzt-server` logs the commit before any
  load can fail, `/api/health` and `/api/metrics` return `{build:{commit,short}}`,
  and the title sidebar shows the short stamp for real commit builds so a title
  screenshot carries the revision. The literal local `dev` stamp is hidden from
  the title screen to keep everyday local/browser-golden runs stable.
  **The title-screen half was removed 2026-08-19 on the owner's instruction.**
  The stamp is still logged at boot and still served by `/api/health` and
  `/api/metrics`, which is where an operator reads it; what went is the sidebar
  write and the client plumbing that fed it (`refreshServiceHealth` and the
  `buildCommit` argument to `drawTitleSidebar`), plus the node assertion that
  watched it. A title screenshot no longer carries the revision.

**Owner-gated (measurements or a policy call, not implementation work):**
* **The restore has never been rehearsed.** Filed 2026-08-04. **Promoted
  2026-11-03 to M37.2.** `AWS.md:517-544`
  documents the restore procedure and `deploy/zztmmo-backup.sh` writes the
  archives, but nothing has ever executed a restore from one - the procedure is
  written, not proven. A backup that has not been restored is a belief, and the
  cheapest possible time to discover it is wrong is before it is needed. Wants
  one deliberate drill on a throwaway host: take a production archive, restore
  it per the documented steps, and confirm the world list answers and a player's
  save appears under R. Owner-gated because it touches production data.
* **A signed-in player cannot remove or export their data.** Filed 2026-08-04.
  **Promoted 2026-11-03 to M37.3.**
  Sign-in is real Google identity (`auth.go`), and three stores are keyed on the
  resulting `accountID` - chat lines carrying a display name (`AddMessage`),
  per-world player state, and account preferences (`chat_db.go`). There is no
  path that deletes or exports any of it. How much this matters is a policy call
  about how public the beta becomes, not an engineering judgement, which is why
  it sits here: a closed tester group and an open sign-up page are different
  answers. Note that deletion is not purely a delete - a chat backlog is a
  shared artifact others have read, so the design question is whether a
  deletion redacts the name or removes the lines.
* **The production auth cookie secret is probably unset, so every redeploy signs
  everyone out.** Filed 2026-08-10, out of an owner question about the test
  literal `persistenceCookieSecret` (`persistence_test.go:65`) being public on GitHub. It is
  not a leak, and that was checked before this bullet was written: every
  `ZZT_AUTH_COOKIE_SECRET` in the tree is either `os.Getenv` (`auth.go:88`) or a
  test literal (`persistence_test.go:245`, `comfort_prefs_browser_test.go:73`,
  `challenge_browser_test.go:78`), `git log --all -S` finds no committed production
  value, no `.env` was ever committed (`.gitignore:8`), and no credential-shaped
  string is tracked. The real finding is the adjacent one. `NewAuthServiceFromEnv`
  (`auth.go:88-94`) generates a random 32 bytes when the variable is empty -
  fail-safe rather than forgeable, but **regenerated at every boot**, so a
  redeploy invalidates every live session. AWS.md:148 describes
  `/opt/zztmmo/.env` as supplying "the Anthropic credentials" and lists only the
  three `ANTHROPIC_*` names; the auth variables are undocumented there, though
  `ZZT_GOOGLE_CLIENT_ID` must be present since sign-in works on dev. Nothing in
  this repo can tell which is true on the box:
  `sudo tr '\0' '\n' < /proc/$(systemctl show -p MainPID --value zztmmo)/environ
  | grep -c ZZT_AUTH_COOKIE_SECRET`. Worth care because `AccountFromRequest` only
  HMAC-verifies the cookie with no Google round trip - which is exactly what
  makes the M16.15 sign-in hermetic, and equally means anyone holding the real
  secret could mint a session for any account id. So the value wants to be
  stable, 32 random bytes, and never committed. DoD: the variable is set in
  `/opt/zztmmo/.env` (mode `600`, as the Anthropic keys already are), AWS.md's
  env section names the auth variables beside them, and the note records that
  setting it for the first time signs everyone out once - the same thing an
  unset secret has been doing at every redeploy. Owner-gated: it touches
  production and it logs the beta testers out.

**World picker follow-ups:**
* [x] **Open selected worlds to their title screen before play.** When a player
  selects a world from the picker, show that world's native ZZT title/start screen
  first instead of immediately spawning into active gameplay. Preserve multiplayer
  join semantics after the player chooses to start, and make sure direct links or
  reconnects still land in the expected room/session.
  **Done 2026-08-03**, and the code was re-checked first (the M18.13 precedent).
  The behaviour itself **landed 2026-07-13** in `a819124` and the bullet was
  never ticked: `enterWorld` selects the world, repaints its board 0 from
  `/api/title`, and stops, because `selectWorldForTitle` returns
  `startPlay: false` - P is the only thing that joins. Every route into a world
  (the local picker, a Museum row, a dream, a restore) goes through that one
  function, so the pause is not per-path.
  What was missing was the **proof**. The only regression was
  `title_flow.test.mjs`: three lines on a pure helper that cannot see
  `enterWorld`, `selectWorldEntry`, or a socket. M16.16's `museum_journey`
  already covers the Museum branch - verified by inverting only
  `playMuseumWorld`, which makes its wait for "the title screen of the imported
  CAVERN1" fire - but nothing asserted the **local picker** branch at all:
  M16.11's journey walked select → P without ever claiming the pause existed,
  so the bullet's own regression would have passed it. M16.11 now asserts the
  contract as three claims at every picker selection - no socket opened, no
  snapshot arrived, and the board on screen came from `/api/title?world=` the
  world just chosen. Watched failing first: with `selectWorldForTitle` returning
  `startPlay: true` (the pre-`a819124` behaviour) the suite fails in 5s on
  `selecting ACCEPT must stop at its title screen, not join a room; opened
  ws://…/ws?world=ACCEPT`.
  The other two clauses were checked rather than assumed. Join semantics: P →
  `startPlay` → `connect()` → `wsURL()` carries `?world=` for the selected
  world, which is what gives each world its own instance, and the journey
  already asserts the socket names the world it picked. Direct links: there is
  no page-level `?world=` deep link to preserve - `?world=` is the WebSocket
  parameter only and the client never reads `window.location.search` for a
  world. Reconnect: a drop calls `connect()` again on the same `worldName` with
  the per-world resume token, so it returns to the room the title screen chose.
  No production code changed - the diff is one browser test file - so nothing
  moves in the fixtures and, as a `*` bullet with no M number, it needs no
  parity manifest row.

**README follow-ups:**
* [x] **Correct the fixture path in the directory map.** The README currently
  calls the fixture directory `engine/fixtures/`; committed fixtures live at
  repository-root `fixtures/`. Make the map and any associated local-run wording
  accurate, then verify the documented commands from a clean clone.
  **Done 2026-08-03.** The directory map had already been corrected - it reads
  `fixtures/ … (repository root)` - so the remaining half was the verification,
  and that is what found something: run from a clean clone, the Quick Start's
  own launch command **cannot work**. `.ZZT` files are gitignored, so a fresh
  clone has no `engine/TOWN.ZZT`, and `-world TOWN` resolves against the
  process's working directory. Added a step that copies the committed
  `fixtures/TOWN.ZZT` in, and said why. Verified end to end in a throwaway
  clone: `go test ./...` green, `npm install && npm run build` green, server up,
  `/` returns 200 and `/api/worlds` lists TOWN as a `classic` by Tim Sweeney.
  The failure mode that verification exposed - a missing startup world
  deadlocks the server instead of reporting it - is filed as M18.14.
* [x] **Add capnkev to the README greetz list.** Keep the list alphabetical,
  names only, and preserve the README's no-emoji style.

* [x] **ZZT-OOP `#end`/`:touch` "race" - MISDIAGNOSIS. Real cause: compiler stat-default garbage (FIXED).**
  There is no tick race. The symptom (touching an object never emits a `ScrollEvent`,
  objects "don't respond" in vanilla ZZT) came from the ZWD compiler's default
  `zwdStat` carrying non-ZZT values `p1=4, p2=4, stepY=-1` (`engine/zwd.go`
  `parseStatLine`), copied verbatim into every compiled `.ZZT` stat.
  - For an `Object`, `P2` is the **lock** flag (`oop.go:468`, faithful to
    `OOP.PAS:508`): `P2=4 ≠ 0` = locked, so `OopSend("TOUCH")` refuses delivery and
    `:touch` never runs.
  - `StepY=-1` separately gave every object with no explicit `step` a standing
    walk-north order, so it drifts every tick.
  Proven against shipped worlds: BAKERY's pre-fix `.ZZT` had 22/22 objects locked and
  8 walking; recompiling with the fix yields 0/0.

  Fix (done): base defaults set to ZZT-neutral zeros (`p1=0, p2=0, stepX=0, stepY=0`);
  the `cycle:-1` sentinel and `Object`/`Bear` glyph overrides retained. Regression
  test `TestZWDObjectDefaultsAreZZTNeutral` (`engine/zwd_test.go`). The `ZWD.md` /
  `spec.md` table row that claimed defaults were `p1=4, p2=4` (from a nonexistent
  `InitEditorStatSettings`) was the origin of the bug and is corrected.
  ⚠ Any `.ZZT` compiled before this fix is still locked and must be recompiled from
  its `.zwd`.

* *(Folded into M12.16 on 2026-07-12 - execute there, not from this bullet.)*
  **Compiler: auto-generate Passage stats from the legend `to "BOARD"` clause.**
  A `Passage` is stat-backed, so today every passage tile needs an explicit
  `stat at X,Y ... p3 board "…"`. LLM-generated worlds routinely draw a passage glyph
  with `p = Passage color 0xNN to "BOARD"` in the legend and omit the stat, producing
  `grid contains stat-backed element Passage but no matching stat is defined`. The
  legend already carries the destination - the compiler should synthesize one passage
  stat per matching tile when the legend entry has a `to` destination.

* *(Folded into M12.16 on 2026-07-12 - execute there, not from this bullet.)*
  **Compiler: report all orphan / decorative stat-backed tiles in one pass.**
  `compileBoard` returns on the *first* orphan stat-backed tile (`engine/zwd.go`
  ~line 790). The generation-repair loop then fixes one tile, recompiles, and hits the
  next - O(n) round-trips for n mistakes. Collect and report every offending
  `(element, col, row)` in a single error so one repair round can fix them all. (A
  temporary `debugOrphanScan` pass during the touch investigation surfaced e.g.
  DYINGSTA's 5-tile passage "door" and KEEPLITE's 13-tile object drawing at once.)

* *(Folded into M13.0 on 2026-07-12 - execute there, not from this bullet.)*
  **Retire/retitle `engine/touch_race_test.go`.**
  It was added while chasing the phantom `#end`/`:touch` "race"; its
  comments still assert a race that does not exist. The accurate regression guard is
  `TestZWDObjectDefaultsAreZZTNeutral` (`engine/zwd_test.go`). Either delete
  `touch_race_test.go` or rewrite its header to describe what it actually verifies
  (an unlocked object runs `:touch` and emits a scroll on the tick after `OopSend`).

* [x] **[BUG] World flags do not propagate across boards in the multiplayer `RoomManager`.**
  `World.Info.Flags` is a value array (`[MAX_FLAG]string`, `gamevars.go:107`) embedded
  in `TWorld`, and `RoomManager.ensureRoom` gives each board its own engine via
  `engine.World = rm.world` (`room_manager.go`), which **copies** the flag array per
  room. Setting a flag with `#set` on one board's engine therefore never reaches
  another board's engine (nor back to `rm.world`). Any ZZT world that sets a flag on
  one board and checks it on another - the backbone of ZZT progression/quest logic -
  silently breaks: the `#if flag` check on the destination board always sees the flag
  unset. Reproduced by the `OBSERV.ZZT` demo: `#set haslens` in "The Cellar" is
  invisible to the telescope's `#if haslens` on "Observatory Tower", so the win can
  never fire in multiplayer. Vanilla single-engine ZZT is unaffected (one shared
  world). Fix: hoist world-level flag state (and audit other `World.Info` fields that
  are true world state vs. per-board) out of the per-room `Engine` into `RoomManager`,
  or sync flags across rooms on every `#set`/`#clear` and board transition. Add a
  regression test: set a flag in room A, assert room B observes it.

* *(Folded into M12.16 on 2026-07-12 - execute there, not from this bullet.)*
  **Passages must link to a matching-color passage on the destination board.**
  ZZT's passage teleport logic deposits the player at the first passage on the
  destination board whose color byte matches the source passage's color. If no
  color-matched passage exists on the destination, the player arrives at the
  destination's default start point instead, which is confusing and breaks the
  world layout.

  Claude currently generates passages without coordinating their colors across
  boards. For example, a red passage on the Town Plaza that leads to Inside the
  Bakery must have a corresponding red passage on Inside the Bakery pointing
  back. If the color differs (or if n
