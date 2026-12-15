# ZZTMMO

[![CI](https://github.com/shotintoeternity/zztmmo/actions/workflows/ci.yml/badge.svg)](https://github.com/shotintoeternity/zztmmo/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**Welcome back to the Town of ZZT. This time, play with your friends.**

ZZTMMO turns Tim Sweeney's 1991 shareware classic **ZZT** into a shared browser world: the same blue text windows, the same char 2 smiley in white on blue (but you can pick your own color this time), and the same ruffians with bad AI. But now multiple people can explore the boards together. And it's first-person 3D if you want!

Explore classic ZZT worlds with other people, chat while you play, get into PvP fights, get hurt, respawn, cross passages, and save shared snapshots. Plus a bunch more stuff.

## Play Together Today

*   **Explore classic ZZT worlds together:** Load local `.ZZT` files, or search Museum of ZZT titles from the world picker. Each world you join runs as its own live instance.
*   **Share rooms without sharing a keyboard:** Several people can stand on the same board and move independently. Everyone triggers scrolls, buys and uses items, takes damage, dies, and respawns on their own.
*   **Chat like it's 1999 but with better sockets:** Browser clients get global chat. Turn saves on and it persists to JSONL.
*   **Save the shared mess:** You can write room snapshots to disk and restore them later, so a party keeps its puzzle progress instead of starting from a pristine world every session.
*   **Friendly fire is on:** Player bullets hurt other players, in every world. Whoever runs the server decides that, not the world file, so a world you downloaded can't make your party hostile and can't protect you from each other either. Run a co-op server with `-friendly-fire=false`.

## The ZZT Feel

The browser draws the original 60x25 board and 20x25 sidebar in DOS colors, using pixel-perfect PNG font sheets from Adrian Siekierka's [Zeta](https://github.com/asiekierka/zeta). Scrolls, files, prompts, help, saves, world search, and the generated-world progress and failure messages all come up as text-mode modal windows.

The simulation is server-authoritative. Clients send keyboard state and command bytes; the Go server owns gameplay and streams back snapshots, dirty-cell diffs, HUD updates, sounds, modal events, and board changes. Classic behavior is part of the spec, and so are the classic bugs, unless multiplayer requires us to change something.

## Why This Exists

I found ZZT as a kid, and what amazed me was how quickly I could make a game with it, even a DOS game with outmoded graphics. My friends weren't too interested, so I went looking for people who were, and I found a whole community trading worlds on file libraries and message boards. I can't really imagine my life without it.

I made a few worlds of my own, some of them for the 24 Hours of ZZT contests. The one most people remember is **Freedom**, a ZZT rock opera for the PC speaker, if you can consider PC speaker music to be music. Later came **Apparitions of the City**, a poetry and art collection, because I had wanted for years to release something almost completely textual in ZZT. I also wrote music for other people's games, including Burger Joint, Gem Hunter: Special Edition, and Teen Priest 2.

The games I think of first are other people's. Rhygar comes to mind before anything else. Then the Teen Priest series, Edible Vomit, Burger Joint, City of the Stupid, Kudzu, Sivion, Winter, Gem Hunter: SE, and War-Torn. Every one of those is on the ZZTMMO shelf right now, along with Freedom and Apparitions, a few keystrokes from the title screen.

Those worlds were built to be played alone, and I only ever got to talk about them afterwards. ZZTMMO is the version where the people are in the room with you. The thrill of making a really fun game still motivates me, and that is why I built this.

## Beta Notes

*   Worlds run live on the server, so a restart returns everyone to the title screen. Save with **S** and come back with **R**. A planned restart warns connected players a minute ahead; an unplanned one doesn't.
*   **D**, "Dream a world", asks a language model for a brand-new world. It's rate limited per player, and the server has a daily ceiling. If it refuses, you've hit the limit; nothing has crashed. Generation takes a couple of minutes and can fail on a board or two; the failed rooms come back as empty stubs rather than sinking the world.
*   Multiplayer changes some of ZZT's assumptions. Boards tick for everyone standing on them, so another player can spring a trap, take the item you were walking toward, or wander off the edge mid-scroll.
*   You arrive on the board's start square, or one step beside it. If a group is standing on all five, the next arrival is told "Start crowded" and should try again once somebody has walked off. Step away from the start when you arrive.
*   The community wrote the Museum of ZZT worlds, and wrote them for one player. Some are wonderful; some will do something strange with several.

**Reporting problems.** Press **F** on the title screen for the in-game pointer, or go straight to [GitHub issues](https://github.com/shotintoeternity/zztmmo/issues). Useful reports say which world you were in, what you did, and what happened. A screenshot of the board helps a lot.

## Running It Yourself

See **[CONTRIBUTING.md](CONTRIBUTING.md)** for prerequisites, a local quick start, the server flags, and the repository layout. World generation has its own page in **[docs/generation.md](docs/generation.md)**.

## Credits & Special Appreciation

ZZTMMO wouldn't exist without the ZZT preservation community, or the creators who came before us:

*   **Tim Sweeney** (Creator of ZZT / Epic Games): His game, and the community that grew around it, changed my life.
*   **Adrian Siekierka** ([@asiekierka](https://github.com/asiekierka)): Immense thanks for reconstructing the original Turbo Pascal code of ZZT in [reconstruction-of-zzt](https://github.com/asiekierka/reconstruction-of-zzt), and for [Zeta](https://github.com/asiekierka/zeta), whose pixel-perfect font sheets power ZZTMMO's canvas renderer.
*   **Ben Hoyt** ([@benhoyt](https://github.com/benhoyt)): The author of [zztgo](https://github.com/benhoyt/zztgo), which made it possible to build ZZTMMO on top of a modern Go codebase.

This project's own source is licensed under the **MIT License** (see [LICENSE](LICENSE)). It also redistributes original Epic MegaGames content, namely the ZZT help files and the shareware world "Town of ZZT", which the MIT license doesn't cover. [NOTICE.md](NOTICE.md) records where every third-party piece came from, including the reconstruction the engine descends from and the Zeta font sheets the renderer draws with.

## Greetz

atom, blazer, bluemagus, bongo, capnkev, chronos, cly5m, crankgod, darkmage, dex, dive, dr. dos, drac0, dragonlord, evilmario, fishfood, flatcoat_lab, flicker, funk, hercules, hm, hydra, jujubee, kkairos, knightt, lemmer, lord_igsel, madtom, masamune, mono, mooseka, myth, nadir, roastbeef, smiley, tseng, tucan, viovis, wil, xabbott, xf, yenrab, zamros, zed