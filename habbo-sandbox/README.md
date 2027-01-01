# Habbo Sandbox — Research & Testing Workspace

Portable, self-contained research, modding, and testing workspace for the **Habbo Hotel Origins** Keystone client (`habbo_client.exe`), its unlocked **Habbo Experience Studio** (`--ugc-studio`), and its `runtime.pack` asset container. The patched dev runtime remains offline; a separate optional launcher starts the unmodified retail client directly for **The Den**.

> **Patched Dev Runtime — Strictly Offline / Local Only:** Do not connect to or log into live Habbo servers with `habbo_client_dev.exe` or the `Habbo-GEarth` interception proxy. `clients\The Den\LAUNCH THE DEN.cmd` is separate: it uses the unmodified retail installation directly, with no proxy, packet injection, binary patches, certificate changes, or hosts changes.

**Start here:** open `clients\START HERE.txt` for the three client folders and exactly which file to click for **Studio**, **Traverse**, or **The Den**.

For the full technical breakdown of how the executables, patches, networking, and `runtime.pack` cryptography work, see **[REVERSE_ENGINEERING.md](REVERSE_ENGINEERING.md)**.

---

## Key Takeaways

- **Native C++ shell, Lingo game logic:** `Habbo Origins.exe` is just a 52 KB launcher, and `habbo_client.exe` is a Direct3D 12 Keystone C++ runtime executing **1,293** compiled Lingo scripts (across **108** casts and **22,879** handlers). The validated AST-derived protocol inventory is in `tests/protocol.json`; the older 662-packet list is a heuristic (see `tests/RUNTIME_DATA_AUDIT.md`).
- **Hidden modes & servers ship in retail:** Six minimal byte patches in `clients\Studio\habbo_client_dev.exe` bypass the CLI allowlist, unlock **Habbo Experience Studio** (`--ugc-studio`), headless/debug flags, all 5 server entries including **The Den** and localhost **Traverse Town** (`127.0.0.1:40003`), and plain-TCP local connections.
- **`runtime.pack` crypto is fully mapped:** The HPAK v2 container uses an `HSIG`-signed payload encrypted with offset-seeked RFC 8439 ChaCha20 + zstd, keyed by `habbo-asset-keyring:36` (derived via HMAC-SHA256 from `.rdata`). All 5 entries (`scripts.bin` `HLSI` v1 + 4 JSON asset tables) unpack cleanly read-only.
- **Local `Traverse Town` emulator works end-to-end:** `embedded_tls_trust_manifest.json` is a build-time artifact only. With Patches #5 & #6, `clients\Studio\habbo_client_dev.exe` speaks plain TCP to `127.0.0.1:40003` (game) and `127.0.0.1:40002` (MUS), and `clients\Traverse\local-origins-server.py` completes the Shockwave login handshake into Hotel View and populates the Navigator with **Local Sandbox Lounge**.

---

## Workspace Layout

| Path | Purpose |
| --- | --- |
| `README.md` | Practical guide to what is in this workspace and how to run each tool and script. |
| `clients\START HERE.txt` | Plain-text control center for **Studio**, **Traverse**, and **The Den**, with the exact launcher to click for each. |
| `clients\The Den\LAUNCH THE DEN.cmd` / `clients\The Den\launch-the-den.ps1` | Direct launcher for **The Den** using the unmodified retail client and `game-od.habbo.com`; includes a no-network preflight. |
| `tests\test-the-den-direct.ps1` | Offline tests for the retail-launcher and hosts-redirect preflight checks. |
| `ARCHITECTURE.md` | Full subsystem & `.text` address-band map of `habbo_client.exe`, recovered C++ namespaces, third-party libraries, and 132 built-in environment variables. |
| `DISCOVERED_FEATURES.md` | Saved catalog of built-in features (Habbo Rewind, Experience Studio Lua 5.4 API, Content Studio, Dream Rooms, Expeditions, Automation) and queued follow-up leads. |
| `REVERSE_ENGINEERING.md` | Living technical reference documenting `habbo_client.exe`, `Habbo Origins.exe`, function maps, binary patches (#1–#6), CLI/env structs, `keystone-tls`, built-in dev tools, and the `runtime.pack` crypto pipeline. |
| `SCRIPTS_AND_PACKETS.md` | Legacy raw-byte heuristic catalog of 662 packet candidates and 1,293 Lingo scripts. Use `tests/protocol.json` and `tests/RUNTIME_DATA_AUDIT.md` for the validated AST-derived inventory and its limitations. |
| `clients\Studio\` | Clean, self-contained copy of the patched runtime (`habbo_client_dev.exe`, `LAUNCH STUDIO.cmd`, `runtime.pack`, `steam_api64.dll`, `client-data\`, `resources\`, and TLS packaging manifests). Moveable anywhere. **Keep read-only during script runs.** |
| `client-versions\RUN UPDATE.cmd` | Opens the desktop client picker. Browse to a new client and run the comparison without creating numbered folders. |
| `client-versions\` | Optional numbered snapshots for the explicit command-line workflow; see `client-versions\README.md`. |
| `update-client.cmd` | With no argument, opens the desktop picker. With explicit version arguments, runs the optional numbered CLI updater. |
| `tests\` | Numbered `.cmd` test launchers (`01-`..`17-`), `run-all-tests.cmd`, and Python helper scripts for unpacking `runtime.pack` and testing local networking. |
| `clients\Traverse\local-origins-server.py` | Minimal local Habbo Origins plain-TCP server (`127.0.0.1:40003` game / `40002` MUS) implementing Stage 1 (login + Hotel View) and Stage 2 (Navigator + **Local Sandbox Lounge** room entry). |
| `tests\local-mock-listener.py` | Localhost mock TCP/TLS probe listener used to inspect raw connections on `127.0.0.1:40003` and `127.0.0.1:40002`. |
| `tests\unpack_runtime_pack.py` | Read-only HPAK v2 header/TOC/trailer inspector that slices the raw encrypted entries from `clients\Studio\runtime.pack` into `tests\unpacked-runtime\*.raw`. |
| `tests\decrypt_runtime_pack.py` | Read-only decryptor/decompressor that derives the `habbo-asset-keyring:36` key from `clients\Studio\habbo_client_dev.exe`, decrypts all 5 HPAK v2 entries via offset-seeked ChaCha20, and zstd-decompresses them to `tests\unpacked-runtime\*.bin`. |
| `tests\unpacked-runtime\` | Extracted raw (`*.raw`) and decrypted/decompressed (`*.bin`) payloads from `runtime.pack` (`scripts.bin`, `furniture-inks.bin`, `furniture-aliases.bin`, `palettes.bin`, `cast-index.bin`). |
| `tests\local-tls\` | Local test certificates/keys used during TLS handshake experiments. |
| `tests\results\` | Auto-generated per-test stdout/stderr logs (`.log`), `stage-dump.txt`, and aggregated `SUMMARY.md` produced by `tests\run-all-tests.cmd`. |

---

## Quick Start & Usage

### 1. Open Habbo Experience Studio
Double-click `clients\Studio\LAUNCH STUDIO.cmd` (or run it from a terminal):
```bat
clients\Studio\LAUNCH STUDIO.cmd
```
> Do **not** double-click `clients\Studio\habbo_client_dev.exe` directly — without `--ugc-studio --window --no-steam`, it boots the normal client instead of the Experience Studio.

### 2. Run the CLI Flag & Environment Test Suite
Run all 17 test launchers and generate `tests\results\SUMMARY.md`:
```bat
tests\run-all-tests.cmd
```
Individual tests (`tests\01-help.cmd` through `tests\17-no-prelogin-window.cmd`) can also be run standalone to test headless booting, `--room`, `--dump-stage`, `--perf-stats`, `--mobile`, `--no-prelogin`, `DEV_SERVER_ENABLED`, `KEYSTONE_LOCAL_ENABLED`, and `HABBO_CONSTRUCTION_CREW`.

### 3. Unpack & Decrypt `runtime.pack`
Requires Python 3.14+ (uses stdlib `compression.zstd`, `hmac`, `hashlib`) and `cryptography`:
```bat
python tests\unpack_runtime_pack.py
python tests\decrypt_runtime_pack.py
```
This reads `clients\Studio\habbo_client_dev.exe` and `clients\Studio\runtime.pack` read-only and writes the decrypted, decompressed outputs to `tests\unpacked-runtime\`:
- `scripts.bin` (`4,631,497` bytes) — compiled `HLSI` v1 Lingo bytecode & symbol table
- `furniture-inks.bin`, `furniture-aliases.bin`, `palettes.bin`, `cast-index.bin` — plain JSON assets

### 3b. Compare a New Client Version

Double-click `client-versions\RUN UPDATE.cmd`, or run `update-client.cmd` with no arguments. Click **Browse...**, select the new client folder wherever it is on your computer, then click **Run update**. No copying or numbered folder is needed.

The first comparison uses Studio as `001`. After a passing run, the UI remembers that folder in `results\client-updates\ui-state.json` and uses it as the previous client next time; failed runs do not advance the baseline. Reports are written to `results\client-updates\<old>-to-<new>\UPDATE-REPORT.md` with packet, ID, script, and cast-package differences. The optional numbered CLI remains available with explicit arguments such as `update-client.cmd 002 003`.

### 4. Log Into Local `Traverse Town`
1. Double-click `clients\Traverse\1 START TRAVERSE SERVER.cmd` and leave its window open.
2. Double-click `clients\Traverse\2 LAUNCH TRAVERSE CLIENT.cmd`.

The second launcher opens `clients\Studio\habbo_client_dev.exe` with `KEYSTONE_LOCAL_ENABLED=1` and selects realm `tt` (**Traverse Town**) automatically. Log in with any local username/email and password to enter Hotel View and browse **Local Sandbox Lounge** in the Navigator. When finished, close the client and press `Ctrl+C` in the server window. (For raw TCP/TLS packet probing instead, use `python tests\local-mock-listener.py`.)

### 5. Launch `The Den` Directly (Unmodified Retail Client)

Double-click `clients\The Den\LAUNCH THE DEN.cmd`, or run it from a terminal. By default it uses:
`D:\SteamLibrary\steamapps\common\Habbo Hotel Origins\habbo-origins-windows-x86_64`.
Set `HABBO_OFFICIAL_ROOT` first if the retail installation is elsewhere.

The launcher calls the retail `Habbo Origins.cmd --realm od` with `DEV_SERVER_ENABLED=1`.
The retail server table maps realm `od` (**The Den**) to `game-od.habbo.com`. It does **not**
use `habbo_client_dev.exe`, G-Earth, the mux, packet injection, or any certificate/hosts changes.
It refuses to start if the active Windows hosts file contains a `game-od.habbo.com` override,
and clears local/dev transport and asset overrides only in the child process.

Validate the installation and run the offline tests without connecting to Habbo:
```bat
clients\The Den\CHECK THE DEN CONNECTION.cmd
tests\run-the-den-direct-tests.cmd
```
The existing `game-ous.habbo.com` hosts entry is for Snouthill and is not used by The Den.

### 6. Built-In Client Developer Tools
- **Native Debug Overlay:** Press `Ctrl+D` in-game, or set `HABBO_DEBUG_OVERLAY=1`.
- **Room Lighting Editor:** Set `HABBO_ROOM_LIGHTING_EDITOR=1` (optional: `HABBO_ROOM_LIGHTING_AUTOSAVE=1`).
- **Construction Crew Mode:** Set `HABBO_CONSTRUCTION_CREW=1` (optional: `HABBO_FURNI_WATCH=1`).
- **Experience Studio + Lua Dev Console:** Run `clients\Studio\LAUNCH STUDIO.cmd`, then press `F12` (`toggle_dev_console`).
- **Legacy `hh_dev` Lingo Cast:** 14 internal dev scripts inside `scripts.bin` (`HahmoEdit`, `AUTHORING`, `CPetCtrl`, `CPeeloView`, `Snabb kommands`).

---

## Key Runtime Paths & Practical Notes

- **Headless vs. Windowed boot:** Omitting `--window` / `--interactive` runs a fast headless boot (`960x540`, frame count controlled by `--frames N`, default 10). `--help` is not a parsed flag and falls through into a normal headless boot.
- **Client diagnostic log:** `%LOCALAPPDATA%\Habbo\Origins\logs\client.log` (written by the retail launcher `Habbo Origins.exe`).
- **Studio `userData` & saved experiences:** `C:\Users\Dubbo\AppData\Roaming\Habbo\Origins\ugc-experiences\<experience-id>\` (e.g., `exp-1798690684716-dc82`), containing `experience.json`, `map.json`, `scripts\main.lua`, `assets\manifest.json`, and `assets\<asset-name>\sprite.png`.
- **`--room` default scene lookup:** Resolves relative to the current working directory as `baselines/scene/welcome_lounge.scene.json` (not shipped in the retail build).
- **`--dump-stage <path>`:** Writes occupied sprite channels to the specified path. In Windows `.cmd` scripts invoked by relative path, capture `%~dp0` before `pushd` changes the working directory.
- **Frame pacing:** Direct3D 12 hardware backend; uncapped presentation by default (`HABBO_UNCAP_FPS=0` restores the 60 Hz present pad).

---

## Summary of Patches in `clients\Studio\habbo_client_dev.exe`

`clients\Studio\habbo_client_dev.exe` is Steam's `habbo_client.exe` with 6 minimal patches (full addresses, byte patterns, and disassembly notes are in **[REVERSE_ENGINEERING.md](REVERSE_ENGINEERING.md)**):

1. **Global CLI Allowlist Bypass (`FUN_140011ff0`)** — Allows all non-release `--` launch flags to pass through.
2. **Startup `param_5 = 0` Flip (`FUN_142332f60`)** — Unlocks `KEYSTONE_LOCAL_ENABLED` and other `param_5 == 0` startup paths.
3. **Always Return 5 Servers (`FUN_140697440`)** — Exposes all 5 entries in the server table (including `The Den` and `Traverse Town` / `127.0.0.1`).
4. **Full 5-Row Server Selection UI (`FUN_140697400`)** — Expands the pre-login server dialog height, hit-testing, and keyboard navigation to all 5 rows.
5. **Unlock `keystone-tls` & `plain` Transports (`FUN_14159f120`)** — Bypasses the hardcoded `param_3 == 1` (`operations-tls` only) guard in the channel factory.
6. **Switch Local `Traverse Town` Game Transport to Plain TCP (`FUN_140696d40`)** — Routes `127.0.0.1:40003` over plain TCP (`0`) while leaving all remote servers on `operations-tls` (`1`).
