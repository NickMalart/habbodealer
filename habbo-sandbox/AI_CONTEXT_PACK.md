# Habbo Hotel Origins (`habbo_client.exe`) — Compact AI Context Pack

> **Purpose:** Self-contained technical handoff for an AI with a 32k-token context window. Summarizes all reverse-engineering findings, binary patches, unpacked assets, networking, and built-in features in `d:\Habbo-Sandbox`.
> **Constraint:** Strictly offline / local research & modding only. Never connect patched binaries to live Habbo servers.

---

## 1. Workspace & Key Files (`d:\Habbo-Sandbox`)
- `clients\Studio\habbo_client_dev.exe` — Patched copy of Steam `habbo_client.exe` (6 patches; keep `clients\Studio\` read-only during scripts).
- `clients\Studio\LAUNCH STUDIO.cmd` — Launches Experience Studio (`habbo_client_dev.exe --ugc-studio --window --no-steam`).
- `clients\Studio\runtime.pack` (`1,962,722` B) — Encrypted+compressed HPAK v2 asset container.
- `clients\Studio\client-data\` (`1,182` files), `clients\Studio\resources\` (`651` files), `clients\Studio\steam_api64.dll` (bypassed via `--no-steam`).
- `tests\unpack_runtime_pack.py` & `tests\decrypt_runtime_pack.py` — Read-only HPAK v2 extractor + ChaCha20/zstd decryptor → writes `tests\unpacked-runtime\*.bin`.
- `clients\Traverse\local-origins-server.py` — Minimal local plain-TCP Habbo Origins server (`127.0.0.1:40003` game / `40002` MUS).
- `tests\local-mock-listener.py` — Raw TCP/TLS probe listener.
- `tests\01-help.cmd`..`17-no-prelogin-window.cmd` & `tests\run-all-tests.cmd` — CLI/env test suite.
- Full docs in workspace: `README.md`, `ARCHITECTURE.md`, `REVERSE_ENGINEERING.md`, `DISCOVERED_FEATURES.md`, `SCRIPTS_AND_PACKETS.md` (662 packets + 1,293 Lingo scripts).

---

## 2. Binary Identity & Architecture
- **Target:** `habbo_client.exe` — PE32+ x64, `44,217,432` B (~42.2 MiB), `ImageBase = 0x140000000`, `EntryPoint = 0x140001440`, Engine `42`, seq `1798634947`.
- **Launcher:** `Habbo Origins.exe` (52 KB) — thin wrapper that sets `HABBO_REMOTE_TLS=1`, spawns `habbo_client.exe --real-boot --window`, logs to `%LOCALAPPDATA%\Habbo\Origins\logs\client.log`.
- **Build:** MinGW-w64 GCC (UCRT) cross-compiled on macOS; Authenticode-signed by Sulake Oy; **unpacked** (`file_entropy = 6.4315`), **0 exports**, **0 delay-load imports**, **no hidden overlay** (only `10,328` B certificate table after `.reloc`), minimal `.rsrc` (`7` icons, `1` icon group, `1` manifest).
- **VA ↔ File Offset Deltas:** `.text` (`VA - 0xC00`), `.rdata` (`VA - 0x3000`). **51,142** `.pdata` functions.
- **Core Stack (~22 MB custom C++ + ~13.6 MB static libs):**
  - **Renderer/Audio/Windowing:** SDL3 (`SDL_gpu` D3D12 + Vulkan + WASAPI), `d3d12.dll`/`dxgi.dll`/`steam_api64.dll` loaded dynamically. **38 DXBC shaders** (`0x025d1ab0+`) & **22 SPIR-V shaders** (`0x0260dd40+`) + **6 UI/atlas PNGs** (`0x025222a0` `1024x1040`, `0x02531020` `589x35`, etc.) are embedded directly in `.rdata`.
  - **Static Libs:** OpenSSL `3.6.3`, Lua `5.4.7`, libcurl, simdjson, nlohmann/json `3.11.3`, Boost Multiprecision, zstd, zlib, stb_image, dr_wav, ogg.
  - **OS Imports (31 DLLs, 752 funcs):** UCRT, `WS2_32`/`IPHLPAPI`/`WLDAP32`, `CRYPT32`/`bcrypt`/`Secur32`, `MFPlat`/`MFReadWrite` (Rewind MP4 video encoding), `IMM32`, `SETUPAPI`, `USER32`/`GDI32`/`WINMM`/`ole32`/`SHELL32`.

### `.text` Address-Band Map
| Range | Subsystem |
| --- | --- |
| `0x140001000`–`0x1401fffff` | Entry, CLI allowlist (`FUN_140011ff0`), CLI/env parser (`FUN_1400126b0`), build profile (`FUN_1401646c0`), `RealBootLoop` |
| `0x140200000`–`0x1403fffff` | UGC Experience Studio (`--ugc-studio`), `content_studio`, embedded Lua 5.4.7 VM & bindings |
| `0x140400000`–`0x1405fffff` | Dream/Sandbox rooms, furniture profiles/audio, room saves |
| `0x140600000`–`0x140dfffff` | Server selection UI (`FUN_140697400`/`440`), `runtime.pack` wiring (`FUN_1406e3d10`), MobileShell, lighting, dialogs |
| `0x140e00000`–`0x1415fffff` | Cleanroom Director (`game::movie`, `game::cast`, `game::xtra`, `cleanroom::`), Lingo VM (`lingo::`), net/Xtra dispatch |
| `0x141600000`–`0x1419fffff` | SDL3 (`SDL_gpu_d3d12.c`, Vulkan, WASAPI), `engine::render`, `net::TlsChannel` (`0x141956590`) / `KeystoneChannel` |
| `0x141a00000`–`0x141bfffff` | libcurl, OpenSSL QUIC/SSL, `runtime.pack` HPAK v2 / `HSIG` / HMAC-SHA256 / ChaCha20 / zstd (`0x141b4ed80`–`0x141b6cf10`) |
| `0x141c00000`–`0x141f5ffff` | OpenSSL `libcrypto` & providers |
| `0x141f60000`–`0x14239bde0` | `connecttonetserver` (`0x1420a8940`), room/expedition glue, active startup caller (`FUN_142332f60`) |

### Recovered C++ Namespaces (Itanium RTTI)
- `apps::client::*`: `app` (`RealBootLoop`, `RewindPresentation`, `RewindExporter`), `assets`, `audio`, `automation` (`LingoClientAutomationPort`), `construction_practice`, `content_studio` (`ContentStudio`, `CreationMembers`, `RecordingMembers`), `diagnostics` (`SnapshotWriter`), `furniture`, `lighting` (`LightingController`), `lingo_art`, `mobile` (`MobileShell`, `DialogDeck`), `native_ui` (`RewindOverlay`, `RewindStory`, `RewindSnowPlayer`), `prelogin`, `sandbox`, `shockwave_compat` (`RoomBufferState`), `speech_bubbles` (`ModernSpeechBubbles`), `ugc`.
- `game::*`: `movie::Movie`, `stage::StageHost`, `xtra::{BobbaHost, MultiuserHost, ByteStream, KeySession}`, `cast`, `audio`.
- `cleanroom::*`: `member_rules`, `sound_host`.
- `lingo::*`: `DirectorHost`, `Variant`, `ast::LazyBody`, `ScriptError` (runs `scripts.bin`).
- `engine::render::*` & `net::*`: `ByteChannel`, `TcpClient`, `TlsChannel`, `KeystoneChannel`.

---

## 3. Applied Binary Patches (`clients\Studio\habbo_client_dev.exe`)
| # | Function | VA | File Offset | Original → Patched | Effect |
| --- | --- | --- | --- | --- | --- |
| 1 | `FUN_140011ff0` | `0x140012003` | `0x11403` | `85 d2` → `31 d2` | Bypass CLI allowlist (`XOR EDX, EDX`) |
| 2 | `FUN_142332f60` | `0x142332ff9` | `0x23323F9` | `01` → `00` | Pass `param_5 = 0` to `FUN_1400126b0` (enables `KEYSTONE_LOCAL_ENABLED`) |
| 3 | `FUN_140697440` | `0x140697449` | `0x696849` | `75 07` → `EB 07` | Always return 5 servers |
| 4 | `FUN_140697400` | `0x14069741c` | `0x69681C` | `88 51 0C 44 88 41 0D` → `66 C7 41 0C 01 01 90` | Force 5-row server dialog (`The Den` + `Traverse Town`) |
| 5 | `FUN_14159f120` | `0x14159f139` | `0x159E539` | `0F 84 49 01 00 00` → `90*6` | Bypass hardcoded `param_3 == 1` (`operations-tls` only) in channel factory |
| 6 | `FUN_140696d40` | `0x140696dce` | `0x6961CE` | `02` → `00` | Switch local `Traverse Town` (`127.0.0.1:40003`) from `keystone-tls` to `plain` TCP |

---

## 4. `runtime.pack` (HPAK v2) Crypto & Unpacked Contents
- **Header (`0x00–0x1F`):** Magic `HPAK`, v2, flags `0x3` (sealed+zstd), `5` entries, Key ID `0x24` (`36`), 12-byte nonce `3ccbe54abcd49f17550b507b`.
- **Trailer (`0x1DF28E`, 84 B):** Magic `HSIG`, v1, alg `1`, engine `42`, seq `1798634947`, 64 B signature.
- **Key Derivation (`FUN_141b6b450` → `FUN_141b6b120` → `FUN_141b6f180` HMAC-SHA256):**
  - `.rdata` pointer table at `0x14278c9c0..f0` holds HMAC keys & masked payloads for `"habbo-asset-keyring:0"` and `"habbo-asset-keyring:36"`.
  - Derived `keyring:0` (38 B): `habbo-origins-local-packed-cast-key-v1`
  - Derived `keyring:36` (32 B): `d8c2d9f7781806c6346d7e721515df8226dc8fd4800ca2a10fcf594d66415f99`
- **Entry Decryption (`FUN_141b6ae10`):** RFC 8439 ChaCha20 with `key36` + nonce, **seeked to entry file offset** (`block = offset >> 6`, `intra = offset & 0x3F`), then `zstd` decompress (`FUN_141b4fd50`).
- **5 Unpacked Files (`tests\unpacked-runtime\*.bin`):**
  1. `scripts.bin` (`4,631,497` B) — `HLSI` v1 binary: **1,293** Lingo scripts in **108** script casts, **22,879** handlers, **3,641** numeric constants, and **1,704,740** decoded AST nodes. The old **662-packet** list is a raw-byte heuristic; the validated AST inventory is in `tests/protocol.json` and `tests/RUNTIME_DATA_AUDIT.md`.
  2. `furniture-inks.bin` (`30,573` B) — JSON.
  3. `furniture-aliases.bin` (`1,018,244` B) — JSON.
  4. `palettes.bin` (`3,868,477` B) — JSON.
  5. `cast-index.bin` (`1,553,227` B) — JSON (`habbo-cast-bundle-index`).

- **Validation update:** all **204** shipped `HABBOCB2` packages now decode successfully (**110,884 assets**, **147,714,444 payload bytes**), with index hash/length/member-count matches. `startup.hcb` is movie-referenced but unindexed and is confirmed metadata-only/empty. See `tests/RUNTIME_DATA_AUDIT.md` for the remaining external furniture/provenance gaps and reproduction commands.

---

## 5. Networking, Servers & Local Emulator
- **Server Table (`0x1427abd60`):** `1 Snouthill`, `2 Bramblewick`, `3 Bellwater`, `4 The Den` (`DEV_SERVER_ENABLED`), `5 Traverse Town` (`127.0.0.1`, game `40003` / MUS `40002`, `KEYSTONE_LOCAL_ENABLED`).
- **Channel Factory (`FUN_14159f120`):** `0` = `plain` (`net::TcpClient`), `1` = `operations-tls` (embedded 3,261 B PEM at `0x1427a82a0`), `2` = `keystone-tls` (loads CA via `HABBO_KEYSTONE_CA` or `habbo-server/local-tls/127.0.0.1.crt` in `FUN_14195cfa0`). Port override: `HABBO_KEYSTONE_PORT` (MUS = `port - 1`).
- **Local Emulator (`clients\Traverse\local-origins-server.py`):**
  - Protocol is Shockwave/Origins **server-speaks-first** (`@@\x01` HELLO). Pre-login screen sends a 0-byte TCP reachability probe on startup before the real connection.
  - **Stage 1 (Verified):** `HELLO` → `INIT_CRYPTO` → `SESSION_PARAMETERS` → `TRY_LOGIN` → `LOGIN_OK` + `#5` (`USER_OBJECT`) + `CREDIT_BALANCE` + `AVAILABLE_BADGES` → enters Hotel View cleanly.
  - **Stage 2 (In Progress):** Navigator lists **Local Sandbox Lounge**; `#2` (`ROOM_DIRECTORY`) → `#19` (`OPC_OK`) wired; room floor/avatar spawn/walk/chat remaining.

---

## 6. CLI Flags, Env Vars & Built-In Features
- **Key CLI Flags (`FUN_1400126b0`):** `--ugc-studio`, `--ugc-play`, `--ugc-experience <id>`, `--room`, `--scene <path>` (default `baselines/scene/welcome_lounge.scene.json`), `--expedition-shell <id>[:easy|middle|hard]`, `--window`/`--interactive` (omit for headless `960x540` + `--frames N`), `--no-steam`, `--no-prelogin`, `--mobile`, `--verbose`, `--quiet`, `--perf-stats`, `--dump-stage <path>`, `--auto-login`, `--client-root`/`--assets-root`/`--client-data-root`.
- **5 Built-In Dev Tools:**
  1. **Debug Overlay:** `Ctrl+D` (`FUN_1406a7b20`) or `HABBO_DEBUG_OVERLAY=1`.
  2. **Room Lighting Editor:** `HABBO_ROOM_LIGHTING_EDITOR=1` (+ `HABBO_ROOM_LIGHTING_AUTOSAVE=1`).
  3. **Construction Crew:** `HABBO_CONSTRUCTION_CREW=1` (+ `HABBO_FURNI_WATCH=1`).
  4. **Experience Studio + Lua Dev Console:** `--ugc-studio --window --no-steam`, `F12` (`toggle_dev_console`, `0x14026af30`).
  5. **`hh_dev` Lingo Cast:** 14 internal dev scripts in `scripts.bin` (`HahmoEdit`, `AUTHORING`, `CPetCtrl`, `CPeeloView`, `Snabb kommands`).
- **Experience Studio Lua 5.4.7 API (`scripts/main.lua`, sandboxed 2 MB / 150k ops cap, gated by `fuse_experience_creator`):**
  - `game`: `onStart`, `onTick`, `onPlayerStep(p,x,y)`, `onPlayerAction(p)`, `onPropInteract(p,prop)`, `after(s,fn)`, `every(s,fn)`, `endMatch({reason})`
  - `map`: `setTile(x,y,'floor'/'hole')`, `setHeight(x,y,h)`, `randomWalkableTile()`
  - `world`: `spawnProp({asset,x,y,tag})`, `setTileHighlight(x,y,'#HEX')`, `playEffect('sparkle'/'burst',x,y)`
  - `players` / `p`: `all()`, `spawnBot(name)`, `p:moveTo(x,y)`, `p:addScore(n)`, `p:say(txt)`
  - `hud`: `setTitle`, `setTimer`, `setBanner` · Asset refs: `asset:<name>`, `furni:<name>` · Exports `approval-submission.json` (SHA-256).
  - Saved experiences path: `%APPDATA%\Habbo\Origins\ugc-experiences\<experience-id>\`.
- **Other Native Features:** **Habbo Rewind** (year-in-review story + MP4 video/card exporter), **Content Studio** (custom furni → importable into Experience Studio), **Dream Rooms** (`dream-rooms`, `dream.currency.stamps`, `dream.browse.all_furniture`, `dream.import`), **Expeditions** (`hh_ig_game_expedition`), **Automation Port** (`HABBO_CLICK`, `HABBO_SAY`, `HABBO_TYPE`, `HABBO_UI_INBOX`, `HABBO_ENTER_PRIVATE`, `HABBO_DETERMINISTIC_CLOCK`), **Diagnostics** (`HABBO_NET_TRACE`, `HABBO_CONNECT_DEBUG`, `HABBO_LINGO_STACK`, `HABBO_HANDLER_PERF`, `HABBO_SPRITE_DUMP*`, `HABBO_LIGHTING_DUMP*`, `HABBO_UNCAP_FPS=0`).

---

## 7. Open Research Leads
1. **`HLSI` v1 Bytecode (`scripts.bin`):** Parse header/symbol table/opcode dispatch to disassemble the 1,293 Lingo scripts.
2. **Stage 2 Local Emulator (`clients\Traverse\local-origins-server.py`):** Complete room heightmap/floor, avatar spawn, walking, and chat.
3. **Offline `.scene.json` & `--expedition-shell`:** Map valid scene JSON schema and expedition IDs.
4. **Dev Console `0x79` Gate:** Locate native initialization/check of the `0x79` flag behind `toggle_dev_console`.
