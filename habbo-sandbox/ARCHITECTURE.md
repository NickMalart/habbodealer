# `habbo_client.exe` — Architecture & Subsystem Map

High-level structural map of the **Habbo Hotel Origins: Keystone** Windows x64 client (`habbo_client.exe`), produced using **REA (`7.2.0`)** static PE/import/certificate/hardening analysis, Itanium C++ RTTI recovery, `.text` address-band clustering, and Ghidra cross-referencing.

> **Companion Docs:** See [REVERSE_ENGINEERING.md](REVERSE_ENGINEERING.md) for applied byte patches, CLI config struct offsets, and `runtime.pack` cryptography. See `tests/RUNTIME_DATA_AUDIT.md` and `tests/protocol.json` for the validated runtime-data and AST-derived protocol inventories; `SCRIPTS_AND_PACKETS.md` is a legacy raw-byte heuristic.

---

## 1. Binary Identity & Build Provenance

| Property | Observed Value |
| --- | --- |
| **Target Path** | `D:\SteamLibrary\steamapps\common\Habbo Hotel Origins\habbo-origins-windows-x86_64\habbo_client.exe` |
| **File Size / SHA-256** | `44,225,616` bytes (~42.18 MiB) / `59a0fdd982aa92ecd2587d31b02b840b8e8c4010e3ac3e65ec6904ecdb9fe459` |
| **Format / Arch / Base** | PE32+ (64-bit `amd64`, little-endian), `ImageBase = 0x140000000`, `EntryPoint RVA = 0x1440` (`0x140001440`) |
| **Toolchain** | **MinGW-w64 GCC (GNU)** targeting Windows UCRT (`api-ms-win-crt-*-l1-1-0.dll`), cross-compiled on **macOS** (`/opt/Homebrew/opt/boost/...` header paths in `.rdata`) |
| **Function Count** | **51,142** `.pdata` `RUNTIME_FUNCTION` entries (`50,840` analyzed functions in Ghidra) |
| **Code Signing** | Authenticode PKCS#7 signed by **Sulake Oy** (Helsinki, FI) via `DigiCert Trusted G4 Code Signing RSA4096 SHA384 2021 CA1` (`2026-11-30` to `2027-12-03`) |
| **Hardening** | `DYNAMIC_BASE` (ASLR), `HIGH_ENTROPY_VA`, `NX_COMPAT` (DEP) enabled; `GUARD_CF`, `FORCE_INTEGRITY`, `NO_SEH`, and PE debug directory disabled/absent |
| **Imports** | **31 DLLs, 752 imports**, 0 delay-load imports (imphash `5a771b2f7477aeffcc455007bdf512ce`). D3D12, DXGI, Vulkan, and `steam_api64.dll` are loaded dynamically at runtime via `LoadLibrary`/`GetProcAddress`. |

### PE Section Layout

| Section | Virtual Address | Virtual Size | File Offset | Purpose |
| --- | --- | ---: | --- | --- |
| `.text` | `0x140001000` | `35.60 MB` (`0x0239ade0`) | `0x00000400` | Executable code (Keystone/Habbo C++ + statically linked libs) |
| `.data` | `0x14239c000` | `0.11 MB` (`0x0001b520`) | `0x0239b200` | Initialized mutable globals |
| `.rodata` | `0x1423b8000` | `0.18 MB` (`0x0002e2c0`) | `0x023b6800` | Read-only constants / jump tables |
| `.rdata` | `0x1423e7000` | `4.10 MB` (`0x00418668`) | `0x023e4c00` | Strings, C++ vtables, Itanium RTTI, embedded keyring blobs, server table |
| `.pdata` | `0x142800000` | `0.59 MB` (`0x00095d48`) | `0x027fd400` | x64 unwind table (`51,142` function bounds) |
| `.xdata` | `0x142896000` | `1.43 MB` (`0x0016e27c`) | `0x02893200` | x64 exception/unwind info |
| `.bss` | `0x142a05000` | `0.12 MB` (`0x0001d8f8`) | — | Zero-initialized globals |
| `.idata` | `0x142a23000` | `0.03 MB` (`0x00007290`) | `0x02a01600` | PE import directory |
| `.tls` | `0x142a2b000` | `16 B` (`0x00000010`) | `0x02a08a00` | Thread-local storage |
| `.rsrc` | `0x142a2c000` | `0.02 MB` (`0x00004738`) | `0x02a08c00` | Windows resources (1 icon group / 7 icons, manifest) |
| `.reloc` | `0x142a31000` | `0.11 MB` (`0x0001d6a8`) | `0x02a0d400` | Base relocations |

---

## 2. High-Level System Architecture

`habbo_client.exe` is a **cleanroom C++ Macromedia Director / Shockwave runtime** ("Keystone") coupled with a modern **SDL3 (`SDL_gpu` D3D12/Vulkan)** renderer, an embedded **Lua 5.4.7** engine for **Habbo Experience Studio** (`--ugc-studio`), and an **OpenSSL 3.6.3** + **libcurl** networking layer.

```mermaid
flowchart TD
    Entry["Entry / Startup<br/>CLI & Env Parser, Build Profile, Steam Init"] --> AppShell

    subgraph AppShell["apps::client — Application Shell"]
        Loop["RealBootLoop / ClientLoopPort<br/>FramePresenterImpl / Input & Automation Ports"]
        Studio["UGC Experience Studio<br/>content_studio + Lua 5.4.7 (scripts/main.lua)"]
        UI["MobileShell / DialogDeck / Overlays<br/>Speech Bubbles / LightingController / Furniture Service"]
    end

    subgraph Director["game:: & cleanroom:: — Cleanroom Director Engine"]
        Movie["game::movie::Movie & StageHost<br/>FrameTickHost / Score / Sprites / Casts"]
        Rules["cleanroom::member_rules & sound_host<br/>Sprite & Member Method Dispatch"]
        Xtras["game::xtra<br/>BobbaHost / MultiuserHost / KeySession"]
        Audio["game::audio<br/>DirectorSoundSystem / VirtualAudioBackend"]
    end

    subgraph VM["lingo:: — Lingo Bytecode & AST Runtime"]
        LingoVM["DirectorHost / Variant / ast::LazyBody<br/>Executes 1,293 scripts from HLSI v1 scripts.bin"]
    end

    subgraph Assets["Asset & Container Layer"]
        Pack["HPAK v2 + HSIG Verifier<br/>HMAC-SHA256 Keyring + ChaCha20 + zstd"]
        JSON["simdjson + nlohmann/json<br/>furniture, palettes, cast-index, map.json"]
    end

    subgraph Platform["Platform, Rendering & Network Backends"]
        Render["engine::render + SDL3 SDL_gpu<br/>D3D12 / Vulkan + WASAPI Audio + IMM32"]
        Net["net::ByteChannel / TcpClient / TlsChannel / KeystoneChannel<br/>OpenSSL 3.6.3 + libcurl + WS2_32"]
    end

    Loop --> Movie
    Loop --> Studio
    Loop --> UI
    Movie --> Rules
    Movie --> Xtras
    Movie --> Audio
    Rules --> LingoVM
    Xtras --> Net
    Audio --> Render
    UI --> Render
    Movie --> Assets
    Studio --> Assets
```

---

## 3. `.text` Address-Band Map (`0x140001000`–`0x14239bde0`)

Because MinGW-w64 links object files in deterministic order, the `35.60 MB` `.text` section cleanly separates into **Habbo/Keystone code** (~22 MB) and **statically linked third-party libraries** (~13.6 MB):

| Address Range | Size | Primary Subsystem / Contents |
| --- | :---: | --- |
| `0x140001000`–`0x1401fffff` | ~2 MB | **Startup, Boot & Core Shell:** PE entry (`0x140001440`), CLI allowlist & parser (`FUN_140011ff0`, `FUN_1400126b0`), build profile (`FUN_1401646c0`), `RealBootLoop`, client automation & lifecycle. |
| `0x140200000`–`0x1403fffff` | ~2 MB | **UGC Experience Studio & Lua 5.4.7:** `--ugc-studio`, `content_studio`, `scripts/main.lua` loader, `map.json`, custom furni creation, and the embedded **Lua 5.4.7** VM & C bindings. |
| `0x140400000`–`0x1405fffff` | ~2 MB | **Rooms, Dream/Sandbox & Furniture:** Sandbox room classes, Dream previews, furniture profiles (`furniture/profiles.generated.json`, `furniture/furniture-audio.json`), audio preferences, and room saves. |
| `0x140600000`–`0x140dfffff` | ~8 MB | **Client UI, Server Selection & Game Logic:** Server table UI (`FUN_140697400`, `FUN_140697440`), `runtime.pack` wiring (`FUN_1406e3d10`), MobileShell/dialogs, backpack/catalog/infostand UI, room lighting & shockwave compatibility. |
| `0x140e00000`–`0x1415fffff` | ~8 MB | **Cleanroom Director Engine & Lingo VM:** `game::movie`, `game::cast`, `game::xtra`, `cleanroom::member_rules`, `lingo::` bytecode/AST interpreter (`HABBO_HANDLER_PERF`, `HABBO_LINGO_STACK`), and network/Xtra dispatch (`0x1415a1790`). |
| `0x141600000`–`0x1419fffff` | ~4 MB | **SDL3 & `engine::render` + `net::TlsChannel`:** SDL3 core, `SDL_gpu` Direct3D 12 (`SDL_gpu_d3d12.c`) and Vulkan backends, WASAPI audio, windowing/IME, and `tls_channel.cpp` (`0x141956590`). |
| `0x141a00000`–`0x141bfffff` | ~2 MB | **libcurl, OpenSSL QUIC/SSL & HPAK v2 Crypto:** `libcurl`, OpenSSL `ssl/quic/*`, and the `runtime.pack` HPAK v2 / `HSIG` / HMAC-SHA256 / ChaCha20 / zstd pipeline (`0x141b4ed80`–`0x141b6cf10`). |
| `0x141c00000`–`0x141f5ffff` | ~3.4 MB | **OpenSSL 3.6.3 `libcrypto` & Providers:** `crypto/evp`, `crypto/x509`, `crypto/modes`, `providers/implementations/*` (AES, ChaCha20, Argon2, BLAKE2, RSA, EC, ML-KEM, DRBG). |
| `0x141f60000`–`0x14239bde0` | ~4.2 MB | **Client Glue, Room/Net Dispatch & Runtime Init:** `connecttonetserver` (`0x1420a8940`), room/expedition glue, C++ stdlib/GCC runtime, and the active startup caller (`FUN_142332f60`). |

---

## 4. Custom C++ Subsystems (Recovered from Itanium RTTI)

MinGW-w64 preserves Itanium C++ ABI typeinfo names in `.rdata`, exposing the exact internal module boundaries:

### `apps::client::*` — Application Shell & Features
Complete sub-namespaces recovered from `.rdata` RTTI: `app`, `assets`, `audio`, `automation`, `construction_practice`, `content_studio`, `diagnostics`, `furniture`, `lighting`, `lingo_art`, `mobile`, `native_ui`, `prelogin`, `sandbox`, `shockwave_compat`, `speech_bubbles`, and `ugc`.
- **Loop & Presentation (`app`):** `RealBootLoop`, `ClientLoopPort`, `ClientLoopCallbacks`, `ClientInputPort`, `FrameRenderPort`, `detail::RendererFrameRenderPort`, `detail::FramePresenterImpl`.
- **Habbo Rewind & Video Export (`app` + `native_ui`):** `RewindPresentation`, `RewindArt`, `RewindArtSource`, `LiveRewindArtSource`, `RewindExporter` (`encodeVideo`, `saveCard`), `RewindOverlay`, `RewindStory`, `RewindSnowPlayer`, `RewindFigureArt`, `RewindArtImages`. Renders personalized year-in-review slides (fishing, furni, SnowStorm, pets, crowds, moves, pools, dishes, expedition floors) and encodes shareable video/card files using Windows Media Foundation (`MFPlat.DLL`, `MFReadWrite.dll`).
- **Automation & Diagnostics (`automation` + `diagnostics`):** `ClientAutomationPort`, `LingoClientAutomationPort` (drives scripted input via `HABBO_CLICK`, `HABBO_SAY`, `HABBO_TYPE`, `HABBO_UI_INBOX`, `HABBO_ENTER_PRIVATE`, `HABBO_LIST_PUBLIC_ROOMS`), `SnapshotWriter`, and `installRoomdimmerTrace`.
- **Content Studio & UGC Experience Studio (`content_studio` + `ugc`):** `ContentStudio`, `CreationMembers`, `RecordingMembers` (custom furniture/recordings under `Game Menu -> Content Studio`, importable into Experience Studio), plus the sandboxed **Lua 5.4.7** Experience Studio (`IG% Creator PoC`, gated in live multiplayer by `fuse_experience_creator`).
- **Dream Rooms & Sandbox (`sandbox` + `construction_practice`):** Native room-builder/sandbox preview system (`dream-rooms`, `dream.currency.stamps`, `dream.collections.*`, `dream.browse.all_furniture`, `dream.import`, `dream.edit.licence_required`) and `construction_practice`.
- **Expedition Minigame Shell:** `--expedition-shell` (`hh_ig_game_expedition`, `hh_ig_game_expedition_room`, `expedition.gamesystem.id`, `expedition_complete`).
- **Furniture & Lighting (`furniture` + `lighting`):** `FurnitureAssetLoader`, `FurnitureAssetService`, `FurnitureMountPlan`, `ClientFurnitureMountPlan`, `LightingController`, `LightProfileProvider`.
- **UI & Mobile Shell (`mobile` + `speech_bubbles`):** `MobileShell`, `DialogDeck`, `BandFeature`, `CoachOverlay`, `ToolbarOverlay`, `Overlay`, `Surface`, `MemberSource`, `ModernSpeechBubbles`, `GlyphMetrics`, `VolterMetrics`.
- **Audio & Compat (`audio` + `lingo_art` + `shockwave_compat`):** `SdlAudioBackend`, `LingoMembers`, `RoomBufferState` (native furniture placeholder streaming and deferred visualizers).

### `game::*` — Director Movie, Stage, Casts & Xtras
- **Movie & Stage:** `game::movie::Movie`, `game::movie::Movie::FrameTickHost`, `game::movie::frame_tick::TickHost`, `game::stage::StageHost`.
- **Xtras (Networking / Protocol Bridges):** `game::xtra::BobbaHost`, `game::xtra::MultiuserHost`, `game::xtra::ByteStream`, `game::xtra::ByteTransport`, `game::xtra::KeySession`, `game::movie::BobbaXtraState::Host`, `game::movie::MultiuserXtraState::Host`, `game::movie::UnavailableByteChannel`.
- **Casts & Audio:** `game::cast::FurnitureLightingStore`, `game::cast::FurnitureLightingMetadataSource`, `game::cast::bundle_detail::MemberAliasMountConflict`, `game::audio::{DirectorSoundSystem, DirectorSoundBackend, DirectorSoundEntryResolver, DirectorAudioClock, SystemDirectorAudioClock, VirtualAudioBackend}`.

### `cleanroom::*` — Shockwave Compatibility Rules
- `cleanroom::member_rules::{MemberMethodHost, MemberStyleStore, SpriteMemberHost, SpriteMethodHost}`
- `cleanroom::sound_host::{SoundSystemAccess, SoundChannelAccess}`

### `lingo::*` — Lingo Script VM
- `lingo::DirectorHost`, `lingo::Variant`, `lingo::ast::LazyBody`, `lingo::EventPassed`, `lingo::ScriptError`.
- Executes the **1,293** compiled scripts (`22,879` handlers) stored in `runtime.pack`'s `scripts` entry (`HLSI` v1 format).

### `engine::render::*` — Render Timing & Submission
- `engine::render::LitTimingClock`, `engine::render::renderer_detail::RendererSteadyLitTimingClock`, `engine::render::LightingFailure`, `engine::render::renderer_detail::SubmitFailure`.

### `net::*` — Network Transport Layer
- `net::ByteChannel`, `net::TcpClient`, `net::TlsChannel` (`windows/source/src/net/net/tls_channel.cpp` → anchor `0x141956590`), `net::KeystoneChannel`.
- Server selection & transport routing (`plain` / `operations-tls` / `keystone-tls`): anchors at `0x1400efac0`, `0x1401646c0`, `0x1415a1790`, and `0x1420a8940` (`connecttonetserver selected=`).

---

## 5. Third-Party Libraries & External DLLs

### Statically Linked Inside `habbo_client.exe`
| Library | Observed Version / Markers | Role |
| --- | --- | --- |
| **SDL3 (`SDL_gpu`)** | `SDL_` (789 refs), `src/gpu/d3d12/SDL_gpu_d3d12.c`, Vulkan, WASAPI | Windowing, input/IME, D3D12 & Vulkan GPU rendering, audio |
| **OpenSSL** | `OpenSSL 3.6.3 9 Jun 2026` (`ssl/`, `crypto/`, `providers/`, `ssl/quic/`) | TLS 1.3, X.509 verification (`keystone-tls` / `operations-tls`), crypto primitives |
| **Lua** | `Lua 5.4.7` (`scripts/main.lua`) | Scripting runtime for Habbo Experience Studio (`--ugc-studio`) |
| **libcurl** | `libcurl` + `WLDAP32.dll` / `WS2_32.dll` | HTTP(S) asset/API requests |
| **simdjson** | `simdjson` (`icelake` / `haswell` / `westmere` dispatch) | High-speed JSON parsing |
| **nlohmann/json** | `nlohmann::json_abi_v3_11_3` | General JSON serialization/deserialization |
| **Boost** | `boost/multiprecision/cpp_int` | Arbitrary-precision integer arithmetic |
| **zstd & zlib** | `zstd`, `zlib` | `runtime.pack` and asset decompression |
| **Media Decoders** | `stb_image`, `dr_wav`, `ogg`, Windows Media Foundation (`MFPlat.DLL`, `MFReadWrite.dll`) | Image, WAV/OGG, and system media decoding |

### Dynamically Loaded at Runtime
- **`d3d12.dll` / `dxgi.dll` / Vulkan loader** — loaded by SDL3 `SDL_gpu`.
- **`steam_api64.dll`** — Steamworks integration (bypassed with `--no-steam` or `HABBO_STEAM=0`).

### Embedded Binary Assets & Structural Checks (via REA)
- **No Hidden Overlay or Exports:** `inspect_pe_overlay` confirms the only bytes after `.reloc` (`0x2A29000`) are the `10,328`-byte Authenticode certificate table; `inspect_native_exports` confirms `0` exports; `inspect_pe_resources` confirms only `9` resources (`7` icons, `1` icon group, `1` manifest).
- **Unpacked Binary (`file_entropy = 6.4315`):** `inspect_byte_entropy` confirms the binary is not packed; high-entropy runs correspond to embedded shaders, PNGs, crypto tables, and icons.
- **Pre-Compiled GPU Shaders in `.rdata`:** **38 DXBC shaders** (Direct3D 12, starting `0x025d1ab0`) and **22 SPIR-V shaders** (Vulkan, starting `0x0260dd40`) are compiled directly into `.rdata`, so the renderer needs zero external shader files on disk.
- **Embedded PNGs in `.rdata`:** **6 PNGs** compiled into `.rdata` (including a `1024×1040` atlas at `0x025222a0`, a `589×35` banner at `0x02531020`, and `78×80`, `59×60`, `39×40`, `20×20` icons), alongside the 7 app icons (`16×16`–`256×256`) in `.rsrc`.

---

## 6. Discovered Runtime Environment Variables (132 Total)

Scanning `.rdata` revealed **132** `HABBO_*`, `KEYSTONE_*`, `DEV_*`, and `UGC_*` environment variables built into the client. The highest-value ones for reverse engineering and local testing are grouped below:

| Category | Key Environment Variables |
| --- | --- |
| **Networking & Local TLS** | **`HABBO_KEYSTONE_CA`**, **`HABBO_KEYSTONE_PORT`**, `KEYSTONE_LOCAL_ENABLED`, `DEV_SERVER_ENABLED`, `HABBO_SERVER_ROOT`, `HABBO_NET_TRACE`, `HABBO_CONNECT_DEBUG`, `HABBO_DISABLE_ENGINE_NET_PUMP`, `KEYSTONE_GET_TRADE_HISTORY` |
| **Assets & Bundles** | **`HABBO_RUNTIME_PACK`**, **`HABBO_SCRIPT_BUNDLE`**, **`HABBO_ASSET_BUNDLE_KEY`**, `HABBO_DATA_ROOT`, `HABBO_USER_DATA`, `HABBO_FURNITURE_CONTENT_BASE`, `HABBO_FURNI_WATCH`, `HABBO_PRELOAD_CAST_BUNDLE_METADATA`, `HABBO_LAZY_CAST_BUNDLE_METADATA`, `HABBO_STRICT_CAST_BUNDLE_METADATA` |
| **Lingo VM & Diagnostics** | `HABBO_LINGO_STACK`, `HABBO_LINGO_DEPTH_LIMIT`, `HABBO_LINGO_PUT_TRACE`, `HABBO_LINGO_PUT_TRACE_UNSAFE`, `HABBO_DISPATCH_TRACE`, `HABBO_HANDLER_PERF`, `HABBO_HANDLER_PERF_SLOW_MS`, `HABBO_BOOT_TRACE`, `HABBO_MEMBER_MISS_TRACE`, `HABBO_OBJTRACE`, `HABBO_THREAD_PERF` |
| **UI, Lighting & Dumps** | **`HABBO_DEBUG_OVERLAY`**, **`HABBO_ROOM_LIGHTING_EDITOR`**, `HABBO_ROOM_LIGHTING_FORCE`, `HABBO_ROOM_LIGHTING_FORCE_FILE`, `HABBO_ROOM_LIGHTING_AUTOSAVE`, `HABBO_SPRITE_DUMP`, `HABBO_SPRITE_DUMP_ALL`, `HABBO_SPRITE_DUMP_PNG`, `HABBO_OVERLAY_CAPTURE`, `HABBO_LIGHTING_DUMP_DIR`, `HABBO_WINDOW_SIZE`, `HABBO_UNCAP_FPS`, `HABBO_MOBILE`, `HABBO_STAGE_SKIN` |
| **Automation & Input** | `HABBO_CLICK`, `HABBO_SAY`, `HABBO_TYPE`, `HABBO_OPEN_WINDOW`, `HABBO_OPEN_DIALOG`, `HABBO_CLOSE_WINDOW`, `HABBO_UI_INBOX`, `HABBO_ENTER_PRIVATE`, `HABBO_LIST_PUBLIC_ROOMS`, `HABBO_DETERMINISTIC_CLOCK` |
| **Studio, Steam & Misc** | `UGC_EXPERIENCE`, `HABBO_CONSTRUCTION_CREW`, `HABBO_STEAM`, `HABBO_STEAM_LOGIN`, `HABBO_STEAM_OVERLAY`, `HABBO_LOGIN_EMAIL`, `HABBO_LOGIN_PASSWORD`, `HABBO_PHOTO_DIR`, `HABBO_NO_STORE` |

> **Resolved:** Decompiling `FUN_14159f120`, `FUN_14195cfa0`, and `FUN_140696d40` confirmed `HABBO_KEYSTONE_CA` / `HABBO_KEYSTONE_PORT` are natively supported, though callers hardcoded `param_3 = 1` (`operations-tls` only). Patches #5 & #6 in [REVERSE_ENGINEERING.md](REVERSE_ENGINEERING.md) unlock `keystone-tls`/`plain` and route local **Traverse Town** (`127.0.0.1:40003`) over plain TCP to `clients\Traverse\local-origins-server.py`.

---

## 7. Habbo Experience Studio (`--ugc-studio`) Lua 5.4 API

Extracted from `.rdata` around `scripts/main.lua` (`Habbo Experience Studio (IG% Creator PoC)`). Scripts execute inside a **sandboxed Lua 5.4.7** VM with a **2 MB memory cap** and **150k ops cap**, and support local asset staging (`approval-submission.json` with SHA-256 hashes for moderation review) plus importing custom furniture from **Content Studio**.

| Namespace | Built-in Functions / Methods |
| --- | --- |
| **`game.*`** | `game.onStart(fn)`, `game.onTick(fn)`, `game.onPlayerStep(fn(p, x, y))`, `game.onPlayerAction(fn(p))` (`[Space]`), `game.onPropInteract(fn(p, prop))`, `game.after(s, fn)`, `game.every(s, fn)`, `game.endMatch({ reason = '...' })` |
| **`map.*`** | `map.setTile(x, y, 'floor' / 'hole')`, `map.setHeight(x, y, h)`, `map.randomWalkableTile()` |
| **`world.*`** | `world.spawnProp({ asset, x, y, tag })`, `world.setTileHighlight(x, y, '#HEX')`, `world.playEffect('sparkle' / 'burst', x, y)` |
| **`players.*` & Player `p`** | `players.all()`, `players.spawnBot(name)`, `p:moveTo(x, y)`, `p:addScore(n)`, `p:say(txt)` |
| **`hud.*`** | `hud.setTitle(...)`, `hud.setTimer(...)`, `hud.setBanner(...)` |
| **Asset Refs & Editor** | `asset:<name>` (local staged props), `furni:<name>` (client furni), bundled template props (`order_base`, `chaos_base`, `hopper_`, `bulkhead_locked`/`open`, `powerup_`, `trade_table`, `relic`, `switch`, `crate`), live syntax check & hot-reload (`reload_script`) |

---

## 8. Recommended Next Deep Dives

1. **`HLSI` v1 Bytecode VM (`lingo::`):** Map the `scripts.bin` binary format and opcode dispatch table so the 1,293 Lingo scripts can be disassembled.
2. **Local Emulator Stage 2 (`clients\Traverse\local-origins-server.py`):** Finish room loading, avatar spawn, walking, and chat over plain TCP (`127.0.0.1:40003`).
3. **Offline Room / Scene & Expedition Schemas:** Map valid `.scene.json` schemas (`baselines/scene/welcome_lounge.scene.json`) and `--expedition-shell` game IDs.
