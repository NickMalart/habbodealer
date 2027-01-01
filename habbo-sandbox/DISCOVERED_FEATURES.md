# Discovered Features & Follow-Up Leads (`habbo_client_dev.exe`)

Catalog of additional built-in features, native subsystems, and follow-up research leads found in `clients\Studio\habbo_client_dev.exe`, saved here for future deep dives.

> **Companion Docs:** [README.md](README.md) · [ARCHITECTURE.md](ARCHITECTURE.md) · [REVERSE_ENGINEERING.md](REVERSE_ENGINEERING.md) · [SCRIPTS_AND_PACKETS.md](SCRIPTS_AND_PACKETS.md)

---

## 1. Habbo Rewind & Native Video/Card Exporter
- **Namespaces / Classes:** `apps::client::app::RewindPresentation`, `RewindArt`, `RewindArtSource`, `LiveRewindArtSource`, `RewindExporter` (`encodeVideo`, `saveCard`), and `apps::client::native_ui::{RewindOverlay, RewindStory, RewindSnowPlayer, RewindFigureArt, RewindArtImages}`.
- **What It Does:** Builds personalized year-in-review slides (fishing, furni, SnowStorm, pets, crowds, moves, pools, dishes, expedition floors) and encodes shareable video/card outputs locally using Windows Media Foundation (`MFPlat.DLL`, `MFReadWrite.dll`).
- **Follow-Up:** Check how `RewindStory` data is fed from the server/Lingo bridge (`installRewindBridge`) and whether a local test story can be triggered offline.

---

## 2. Habbo Experience Studio (`--ugc-studio`, `IG% Creator PoC`) & Lua 5.4 API
- **Runtime:** Sandboxed **Lua 5.4.7** VM executing `scripts/main.lua` with a **2 MB memory cap** and **150k ops cap**. Gated in live multiplayer by `fuse_experience_creator` (unlocked locally via `clients\Studio\LAUNCH STUDIO.cmd` / `--ugc-studio --window --no-steam`).
- **Built-In Lua API:**
  - **`game.*`:** `game.onStart(fn)`, `game.onTick(fn)`, `game.onPlayerStep(fn(p, x, y))`, `game.onPlayerAction(fn(p))` (`[Space]`), `game.onPropInteract(fn(p, prop))`, `game.after(s, fn)`, `game.every(s, fn)`, `game.endMatch({ reason = '...' })`
  - **`map.*`:** `map.setTile(x, y, 'floor' / 'hole')`, `map.setHeight(x, y, h)`, `map.randomWalkableTile()`
  - **`world.*`:** `world.spawnProp({ asset, x, y, tag })`, `world.setTileHighlight(x, y, '#HEX')`, `world.playEffect('sparkle' / 'burst', x, y)`
  - **`players.*` & Player `p`:** `players.all()`, `players.spawnBot(name)`, `p:moveTo(x, y)`, `p:addScore(n)`, `p:say(txt)`
  - **`hud.*`:** `hud.setTitle(...)`, `hud.setTimer(...)`, `hud.setBanner(...)`
- **Assets, Templates & Workflow:**
  - Supports `asset:<name>` (local staged props) and `furni:<name>` (client furni).
  - Includes bundled templates/props (`order_base`, `chaos_base`, `hopper_`, `bulkhead_locked`, `bulkhead_open`, `powerup_`, `trade_table`, `relic`, `switch`, `crate`).
  - Live syntax check (`check_syntax`), hot-reload (`reload_script`), and moderation export (`approval-submission.json` with SHA-256 content hashes).
- **Follow-Up:** Dump any remaining undocumented Lua bindings registered in `0x140200000`–`0x1403fffff` and inspect bundled templates (`play_bundled` / `open_bundled`).

---

## 3. Content Studio (`apps::client::content_studio`)
- **Classes:** `ContentStudio`, `CreationMembers`, `RecordingMembers`.
- **What It Does:** Separate from Experience Studio — accessed via `Game Menu -> Content Studio` to create custom furniture/recordings (`movie.json`) that can be imported directly into Experience Studio (`import_studio_creation`).
- **Follow-Up:** Trace how Content Studio is opened in-game and how custom creations are serialized on disk.

---

## 4. Dream Rooms & Construction Practice (`apps::client::sandbox` + `construction_practice`)
- **Strings / Keys:** `dream-rooms`, `dream.currency.stamps`, `dream.collections.*`, `dream.browse.all_furniture`, `dream.import`, `dream.edit.licence_required`, `dream.club_only`.
- **What It Does:** Native room-builder / catalog sandbox preview system with collections, furniture browsing, licence checks, and room importing, alongside a separate `apps::client::construction_practice` namespace.
- **Follow-Up:** Check feature flags / server packets that enable Dream Rooms in local emulation.

---

## 5. Expedition Minigame Shell (`--expedition-shell`)
- **Strings / Keys:** `--expedition-shell <id>[:easy|middle|hard]`, `hh_ig_game_expedition`, `hh_ig_game_expedition_room`, `expedition.gamesystem.id`, `expedition_complete`, `expedition_fail_open`.
- **Follow-Up:** Extract valid expedition IDs accepted by `--expedition-shell` and check what local/server packets it expects.

---

## 6. Modern Speech Bubbles, Automation Port & Diagnostics
- **Speech Bubbles (`apps::client::speech_bubbles`):** `ModernSpeechBubbles`, `GlyphMetrics`, `VolterMetrics`.
- **Automation (`apps::client::automation`):** `ClientAutomationPort` / `LingoClientAutomationPort` driven by `HABBO_CLICK`, `HABBO_SAY`, `HABBO_TYPE`, `HABBO_UI_INBOX`, `HABBO_OPEN_WINDOW`, `HABBO_OPEN_DIALOG`, `HABBO_CLOSE_WINDOW`, `HABBO_ENTER_PRIVATE`, `HABBO_LIST_PUBLIC_ROOMS`, and `HABBO_DETERMINISTIC_CLOCK`.
- **Diagnostics (`apps::client::diagnostics`):** `SnapshotWriter`, `installRoomdimmerTrace`, `HABBO_SPRITE_DUMP*`, `HABBO_LIGHTING_DUMP*`, `HABBO_OVERLAY_CAPTURE`.
- **Follow-Up:** Document the `HABBO_UI_INBOX` command format for automated local testing.

---

## 7. Other Queued Deep Dives
- **`HLSI` v1 Lingo Bytecode (`tests\unpacked-runtime\scripts.bin`):** Map the binary header, symbol table, and VM opcode dispatch table so all 1,293 Lingo scripts can be disassembled.
- **Local Emulator Stage 2 (`clients\Traverse\local-origins-server.py`):** Finish room entry, heightmap/floor, avatar spawn, walking, and chat in **Local Sandbox Lounge**.
- **Offline `.scene.json` Schema (`--room` / `--scene`):** Document the JSON schema expected by `baselines/scene/welcome_lounge.scene.json`.
- **Dev Console `0x79` Gate:** Locate where the internal `0x79` flag for `toggle_dev_console` is initialized/checked.
