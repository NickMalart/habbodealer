# Reverse-Engineering Reference (`habbo_client.exe`)

Living technical reference documenting how the **Habbo Hotel Origins** executables, startup flags, UI gates, local networking, and `runtime.pack` cryptography work together.

---

## Overview & Runtime Specs

| Component | Details |
| --- | --- |
| **Target Binary** | `habbo_client.exe` — x64 Windows PE (`~43 MB`, `44,217,432` bytes), Habbo Hotel Origins: Keystone, Engine `42`, sequence `1798634947`. |
| **Launcher** | `Habbo Origins.exe` — 52 KB pure MinGW C/C++ wrapper. Sets `HABBO_REMOTE_TLS=1`, spawns `habbo_client.exe --real-boot --window`, logs diagnostics to `%LOCALAPPDATA%\Habbo\Origins\logs\client.log`, and manages exit/crash dialogs. Contains **no** game logic, asset parsing, networking, or hidden launch flags. |
| **Runtime Pack** | `runtime.pack` (`1,962,722` bytes) — HPAK v2 container with 5 encrypted + zstd-compressed blobs: **1,293** interpreted scripts, **32,380** bitmap members, **2,022** fields across **203** casts (`habbo` = cast #1 with 4 scripts / 2 score behaviors; `fuse_client` = cast #2 with 79 scripts / 1 score behavior; 1,210 UI-cast classes). |
| **Assets & DLLs** | `client-data\` (`1,182` files), `resources\` (`651` files), `steam_api64.dll` (bypassed via `--no-steam`), and `embedded_tls_*_manifest.json` (build-time records only). |
| **Default Live Endpoints** | `game-ous.habbo.com:40003` (game) and `game-ous.habbo.com:40004` (MUS), both `operations-tls`. |
| **Graphics & Frame Pacing** | Direct3D 12 hardware backend; uncapped presentation by default (`HABBO_UNCAP_FPS=0` restores the 60 Hz present pad). |

---

## 1. Function & Address Map

| Address / Symbol | Role | Key Findings |
| --- | --- | --- |
| `FUN_142332f60` | Real Startup Caller | Active entry-point caller to `FUN_1400126b0` (`CALL 0x1400126b0` at `0x142333012`). Hardcodes `param_5 = 1` on the stack (`[RSP + 0x20]`). |
| `FUN_140029150` | Secondary Caller | Also calls `FUN_1400126b0` with `param_5 = 1`, but is **not** the active startup entry point (patching it alone had no effect). |
| `FUN_140011ff0` | CLI Allowlist Filter | Blocks non-release launch arguments with `"this build ignores these launch arguments"` based on `param_2` (`EDX`) and `param_4` (`R8D`). |
| `FUN_1400126b0` | CLI & Env Parser | Parses all `--` launch flags and environment variables into the startup config struct (`param_1`). Skips `KEYSTONE_LOCAL_ENABLED` unless `param_5 == 0`. |
| `FUN_1401646c0` | Boot / Build Profile Printer | References `"build profile: "` (`0x1424025d9`) and prints `"production"` when `bVar16 != 0`. |
| `0x1423e6428` | String Reference | `"--ugc-studio"` string referenced inside `FUN_1400126b0`. |
| `0x1427abd60` | Server Table (Data) | Static 5-entry server list: `#1 Snouthill`, `#2 Bramblewick`, `#3 Bellwater`, `#4 The Den`, `#5 Traverse Town` (`127.0.0.1`). |
| `FUN_140697400` | Server Selection UI State Ctor | Initializes `[RCX + 0x0C]` (`DEV_SERVER_ENABLED`) and `[RCX + 0x0D]` (`KEYSTONE_LOCAL_ENABLED`) for dialog height (`0x12E`), mouse hit-testing, and Up/Down cycling. |
| `FUN_140697440` | Server Count Getter | Returns `5` when `*(byte*)(param_1 + 0x0D) != 0`, otherwise falls back to `*(byte*)(param_1 + 0x0C) + 3`. |
| `FUN_1406baa10` | Server Table Xref #1 | Directly references `0x1427abd60`. |
| `FUN_140698180` | Server Table Xref #2 | Directly references `0x1427abd60`. |
| `FUN_1406e3d10` | Keyring Wiring Caller | Calls `FUN_141b6b450()` and passes the keyring into `FUN_141b50fa0`. |
| `FUN_141b50fa0` | Pack File Wrapper | Reads raw `runtime.pack` via `FUN_141b50a90` and forwards to `FUN_141b50030`. |
| `FUN_141b50030` | `HSIG` Verifier & Policy Check | Calls `FUN_141b4ed80`, checks 84-byte `HSIG` trailer, engine version, minimum sequence, and signature via `FUN_141b6a6b0`. |
| `FUN_141b4ed80` | HPAK v2 Parser | Parses HPAK v2 header/TOC, reads 1-byte key ID (`0x24` / `36`) + 12-byte nonce, looks up key via `FUN_141b6b050`. |
| `FUN_141b50780` | HPAK Entry Reader | Locates TOC entry, decrypts via `FUN_141b6ae10` (when sealed), and decompresses via `FUN_141b4fd50` (zstd). |
| `FUN_141b4fd50` | Zstd Decompressor | Decompresses entry payload and verifies uncompressed size (`"runtime.pack: zstd decompress failed: "`, `"runtime.pack: zstd size mismatch"`). |
| `FUN_141b6b450` | Asset Keyring Singleton Init | Initializes `&DAT_142a1d320` using `FUN_141b6b120` for `"habbo-asset-keyring:0"` and `"habbo-asset-keyring:36"`. |
| `FUN_141b6b050` | Key Table Lookup | Linear scan over 40-byte (`0x28`) keyring entries (`+0x00` key ID, `+0x01` key bytes). |
| `FUN_141b6b120` | Counter-Mode KDF + XOR | Derives keystream in 32-byte blocks via `FUN_141b6f180` (HMAC-SHA256) with 1-byte counter suffix and XORs against masked `.rdata` blob. |
| `FUN_141b6f180` | Standard HMAC-SHA256 | Canonical HMAC-SHA256 (`ipad = 0x36`, `opad = 0x5c`, 64-byte block, 32-byte digest, standard SHA-256 IV via `FUN_141c53ca0`). |
| `FUN_141b6ae10` | Stream Cipher Decryptor | RFC 8439 ChaCha20 XOR cipher seeked to entry file offset (`block = offset >> 6`, `intra = offset & 0x3F`) via `FUN_141b6a980`. |

---

## 2. Applied Binary Patches (`clients\Studio\habbo_client_dev.exe`)

`clients\Studio\habbo_client_dev.exe` is an exact copy of Steam's `habbo_client.exe` (`ImageBase = 0x140000000`, `.text` VA/Raw delta `= 0xC00`, `.rdata` VA/Raw delta `= 0x3000`) with six minimal patches:

### Patch #1 — Global CLI Allowlist Bypass (`FUN_140011ff0`)

| Field | Value |
| --- | --- |
| **Virtual Address (VA)** | `0x140012003` (`RVA = 0x12003`) |
| **File Offset** | `0x11403` (`70,659` decimal) |
| **Original Bytes** | `85 d2` (`TEST EDX, EDX`) |
| **Patched Bytes** | `31 d2` (`XOR EDX, EDX`) |
| **Unique Pattern (Original, `0x113FC`)** | `48 83 ec 78 48 89 cd 85 d2 0f 84 e8 01 00 00 45 85 c0 7f 11 48 83 c4 78` |
| **How It Works** | At `0x140012003`, `FUN_140011ff0` tests `param_2` (`EDX`) and branches via `JZ 0x1400121f3`. Zeroing `EDX` forces the bypass path so all CLI flags pass through without triggering the release-build allowlist rejection. |

### Patch #2 — Enable `param_5 == 0` Path at Startup (`FUN_142332f60`)

| Field | Value |
| --- | --- |
| **Virtual Address (VA)** | `0x142332ff5` (changed byte at `0x142332ff9`) |
| **File Offset** | `0x23323F5` (`36,905,973` decimal; changed byte at `0x23323F9`) |
| **Original Bytes** | `c7 44 24 20 01 00 00 00` (`MOV dword ptr [RSP + 0x20], 0x1`) |
| **Patched Bytes** | `c7 44 24 20 00 00 00 00` (`MOV dword ptr [RSP + 0x20], 0x0`) |
| **Unique Pattern (Original, into `CALL 0x1400126b0`)** | `c7 44 24 20 01 00 00 00 4c 8d 8c 24 d0 07 00 00 49 89 f8 89 f2 48 8d 8c 24 90 00 00 00 e8 99 f6 cd fd` |
| **How It Works** | In x64 Windows fastcall, `param_5` is passed on the stack at `[RSP + 0x20]`. Flipping `1` to `0` passes `param_5 = 0` into `FUN_1400126b0`, enabling the `if (param_5 == 0)` branch that reads `KEYSTONE_LOCAL_ENABLED`. |

### Patch #3 — Always Return 5 Servers (`FUN_140697440`)

| Field | Value |
| --- | --- |
| **Virtual Address (VA)** | `0x140697440` (changed byte at `0x140697449`) |
| **File Offset** | `0x696840` (changed byte at `0x696849` / `6,907,977` decimal) |
| **Original Bytes (`0x696849`)** | `75 07` (`JNZ 0x140697452`) |
| **Patched Bytes (`0x696849`)** | `EB 07` (`JMP 0x140697452`) |
| **Patched Sequence (`0x696840`, 19B)** | `B8 05 00 00 00 80 79 0D 00 EB 07 0F B6 41 0C 83 C0 03 C3` |
| **How It Works** | Forces `FUN_140697440` to unconditionally return `5` instead of falling back to `*(byte*)(param_1 + 0x0C) + 3` when `*(byte*)(param_1 + 0x0D) == 0`. |

### Patch #4 — Enable Full 5-Row Server Selection State (`FUN_140697400`)

| Field | Value |
| --- | --- |
| **Virtual Address (VA)** | `0x14069741c` (`RVA = 0x69741C`) |
| **File Offset** | `0x69681C` (`6,907,932` decimal; function start `0x696800`) |
| **Original Bytes (`0x69681C`, 7B)** | `88 51 0C 44 88 41 0D` (`MOV [RCX+0xC], DL`; `MOV [RCX+0xD], R8B`) |
| **Patched Bytes (`0x69681C`, 7B)** | `66 C7 41 0C 01 01 90` (`MOV word ptr [RCX+0xC], 0x0101`; `NOP`) |
| **How It Works** | Forces both `[RCX + 0x0C] = 1` (`DEV_SERVER_ENABLED`) and `[RCX + 0x0D] = 1` (`KEYSTONE_LOCAL_ENABLED`), expanding the pre-login Server Selection dialog to full 5-row height (`0x12E`), enabling click hit-testing for rows 3 (`The Den`) and 4 (`Traverse Town` / `127.0.0.1`), and enabling Up/Down arrow cycling across all 5 servers. |

### Patch #5 — Unlock `keystone-tls` & `plain` Transports (`FUN_14159f120`)

| Field | Value |
| --- | --- |
| **Virtual Address (VA)** | `0x14159f139` (`RVA = 0x159F139`) |
| **File Offset** | `0x159E539` (`22,668,601` decimal) |
| **Original Bytes (`0x159E539`, 6B)** | `0F 84 49 01 00 00` (`JE 0x14159f288` after `CMP R8D, 1`) |
| **Patched Bytes (`0x159E539`, 6B)** | `90 90 90 90 90 90` (`6x NOP`) |
| **Unique Pattern (Original, `0x159E535`)** | `41 83 F8 01 0F 84 49 01 00 00 83 F8 01` |
| **How It Works** | Both callers of `FUN_14159f120` (`FUN_1414e8e30` and `FUN_1420a6ec0`) hardcode `param_3 = 1` (`R8D = 1`), which branches to the retail-only guard (`"this build opens Operations TLS connections only"`). NOPing the `JE` lets `FUN_14159f120` fall through to `transport == 2` (`keystone-tls` with `HABBO_KEYSTONE_CA`) and `transport == 0` (`plain` TCP for local MUS/game). |

### Patch #6 — Switch Local `Traverse Town` Game Transport to Plain TCP (`FUN_140696d40`)

| Field | Value |
| --- | --- |
| **Virtual Address (VA)** | `0x140696dcb` (changed byte at `0x140696dce`) |
| **File Offset** | `0x6961CB` (changed byte at `0x6961CE` / `6,906,318` decimal) |
| **Original Bytes (`0x6961CB`, 7B)** | `C7 43 24 02 00 00 00` (`MOV dword ptr [RBX + 0x24], 0x2` → `keystone-tls`) |
| **Patched Bytes (`0x6961CB`, 7B)** | `C7 43 24 00 00 00 00` (`MOV dword ptr [RBX + 0x24], 0x0` → `plain`) |
| **How It Works** | Only affects the local `Traverse Town` (`*(byte*)(server + 0x28) != 0`) branch in `FUN_140696d40`, switching `127.0.0.1:40003` from `keystone-tls` (`2`) to `plain` TCP (`0`) while leaving all remote servers on `operations-tls` (`1`). |

---

## 3. Startup Config Struct (`param_1` in `FUN_1400126b0`)

### Mode Selector (`*(param_1 + 8)`)

| Value | Mode / Trigger | Notes |
| --- | --- | --- |
| `1` | Default Normal Client | Initial value at function start. Also forced by `--auto-login` if `param_1[0x52] == 0` (overrides `--ugc-studio`). |
| `0` | `--room` | Offline scene loader; looks for `baselines/scene/welcome_lounge.scene.json` (not shipped in retail build). |
| `2` | `--ugc-studio` / `--ugc-play` | Boots Habbo Experience Studio. `--ugc-play` only sets Mode `2` when an experience is loaded (`param_1[0x56] != 0`). |

### Parsed CLI Flags & Environment Variables

| Flag / Env Var | Value? | Target Offset / Effect |
| --- | --- | --- |
| `--room` | No | `param_1[8] = 0` |
| `--scene <path>` | Yes | Select/override startup scene path for room mode |
| `--ugc-studio` | No | `param_1[8] = 2` (string at `0x1423e6428`) |
| `--ugc-experience <id>` | Yes | Value at `param_1[0x51]`, length at `param_1[0x52]` |
| `--ugc-play` | No | Sets `param_1[0x59]`; sets `param_1[8] = 2` if `param_1[0x56] != 0` |
| `--expedition-shell <id>[:easy\|middle\|hard]` | Yes | Stores at `param_1[0x51]`, validates format; triggers server auto-login |
| `--window` / `--interactive` | No | Byte `param_1 + 0x311` (omitting both runs headless `960x540`) |
| `--auto-login` | No | Byte `param_1 + 0x312` (forces Mode `1` if `param_1[0x52] == 0`; requires `--login-email`/`--login-password` or `HABBO_LOGIN_*`) |
| `--auto-enter-room` | No | Byte `param_1 + 0x313` |
| `--auto-open-navigator` / `--auto-navigator` | No | Byte `param_1 + 0x314` |
| `--trace-frames` | No | Byte `param_1 + 0x315` (ORed into `--verbose`) |
| `--quiet` | No | Byte `param_1 + 0x316` |
| `--verbose` | No | Byte `param_1 + 0x317` |
| `DEV_SERVER_ENABLED` | Env | Byte `param_1 + 0x319` (exposes `The Den`) |
| `KEYSTONE_LOCAL_ENABLED` | Env | Byte `param_1 + 0x31a` (only read when `param_5 == 0`, unlocked by Patch #2) |
| `--steam` / `--no-steam` / `HABBO_STEAM` | Flag / Env | Word `param_1 + 0x31c` (`0x101` = Steam on, `0x100` = Steam off) |
| `--preload-cast-bundle-metadata` / `--lazy-cast-bundle-metadata` | Flag / Env | Byte `param_1 + 0x31e` (`HABBO_*` env fallbacks) |
| `--strict-cast-bundle-metadata` | Flag / Env | `param_1[100]` (`HABBO_STRICT_CAST_BUNDLE_METADATA` fallback) |
| `--no-prelogin` | No | Byte `param_1 + 0x399` |
| `--mobile` / `--no-mobile` / `HABBO_MOBILE` | Flag / Env | Byte `param_1 + 0x39a` (`mobile_` window layouts preferred) |
| `--no-hotel-soundtrack` | No | Byte `param_1 + 0x39b` (`value ^ 1`) |
| `--hotel-soundtrack-on-return` | No | Byte `param_1 + 0x39c` |
| `--client-root <path>` | Yes | Stores at `param_1[9]`, sets `param_1[0xe] = 1` |
| `--assets-root <path>` / `--client-data-root <path>` | Yes | Override assets / `client-data` directory paths |
| `--capture` | No | Sets `param_1[0x62]` |
| `--moodlight-delta` | No | Sets `param_1[0x73]` |
| `--perf` / `--perf-stats` | No | Sets `param_1[99]` (paired with `--perf-interval <n>` and `--frames <n>`) |
| `--dump-stage <path>` | Yes | Dumps occupied sprite channels to file |
| `HABBO_CONSTRUCTION_CREW` / `HABBO_UNCAP_FPS=0` | Env | Checked via `getenv()` (furniture-building debug hooks / 60 Hz frame pad) |

---

## 4. Build Profile Logic (`FUN_1401646c0`)

Decompiled condition controlling the `"build profile: production"` log line (`0x1424025d9`):

```c
bVar16 = *(byte *)((longlong)param_1 + 0x312) | *(byte *)(param_1 + 0x62) |
         *(byte *)((longlong)param_1 + 0x317) | bVar32 ^ 1;
```

---

## 5. Server Table (`0x1427abd60`)

| # | Name / Host | Notes |
| --- | --- | --- |
| 1 | `Snouthill` | Live/standard server entry |
| 2 | `Bramblewick` | Live/standard server entry |
| 3 | `Bellwater` | Live/standard server entry |
| 4 | `The Den` | Gated by `DEV_SERVER_ENABLED` (`0x319`); unlocked by Patches #3 & #4 |
| 5 | `Traverse Town` (`127.0.0.1`) | Localhost entry (game `127.0.0.1:40003` originally `keystone-tls`, switched to `plain` TCP by Patch #6; MUS `127.0.0.1:40002` `plain`); gated by `KEYSTONE_LOCAL_ENABLED` (`0x31a`), unlocked by Patches #2–#6 |

---

## 6. Local Networking & `keystone-tls`

- **Manifest is build-time only:** `clients\Studio\embedded_tls_trust_manifest.json` (and `clients\Studio\resources\embedded_tls_trust_manifest.json`) is strictly a build/packaging record. Searching `habbo_client_dev.exe` returned **0 matches** (ASCII and UTF-16LE) for both `localDevelopment` and `embedded_tls_trust_manifest`.
- **Channel factory & transport routing (`FUN_14159f120`, `FUN_14195cfa0`, `FUN_140696d40`):**
  - Both callers of `FUN_14159f120` (`FUN_1414e8e30` and `FUN_1420a6ec0`) hardcode `param_3 = 1` (`"this build opens Operations TLS connections only"`), which blocked `keystone-tls` and `plain` until **Patch #5** NOPed the `JE` at `0x14159f139`.
  - **Patch #6** (`0x140696dce`: `02` → `00`) switches local **Traverse Town** (`127.0.0.1:40003`) to `plain` TCP so a local emulator does not need TLS/CA setup, while leaving remote servers on `operations-tls`.
  - **Transport selection (`FUN_14159f120`):**
    - `0` (`plain`) → `net::TcpClient`
    - `1` (`operations-tls`) → `net::TlsChannel` with the embedded 3,261-byte PEM bundle at `0x1427a82a0`
    - `2` (`keystone-tls`) → calls `FUN_14195cfa0()` to locate a local CA PEM file and constructs `net::KeystoneChannel` (`FUN_14195e1e0` → `net::TlsChannel` `FUN_141951f80`). If no file is found, it returns an `UnavailableByteChannel` with `"keystone trust certificate not found (HABBO_KEYSTONE_CA or habbo-server/local-tls/127.0.0.1.crt; HHO-132 reloadable store later)"`.
  - **CA file lookup order (`FUN_14195cfa0`):**
    1. `HABBO_KEYSTONE_CA` environment variable (direct path to PEM CA file, e.g., `d:\Habbo-Sandbox\tests\local-tls\ca.crt`)
    2. `%HABBO_SERVER_ROOT%\habbo-server\local-tls\127.0.0.1.crt`
    3. `habbo-server/local-tls/127.0.0.1.crt` (relative to CWD)
    4. `../server/habbo-server/local-tls/127.0.0.1.crt`
    5. `../habbo-server/local-tls/127.0.0.1.crt`
  - **Port selection (`FUN_140696d40`):** For local `Traverse Town`, reads `HABBO_KEYSTONE_PORT` (default `40003` / `0x9c43`) for game and uses `port - 1` (`40002`) for MUS (`plain`).
- **Local Origins Server (`clients\Traverse\local-origins-server.py`):**
  - Habbo Shockwave/Origins is server-speaks-first (`@@\x01` HELLO). Also note that the pre-login screen performs a quick 0-byte TCP reachability probe on startup before the real connection.
  - **Stage 1 (Verified):** Completes `HELLO` → `INIT_CRYPTO` → `SESSION_PARAMETERS` → `TRY_LOGIN` → `LOGIN_OK` + `#5` (`USER_OBJECT`) + `CREDIT_BALANCE` + `AVAILABLE_BADGES` and enters Hotel View cleanly.
  - **Stage 2 (In Progress):** Populates Hotel Navigator with **Local Sandbox Lounge** and wires `#2` (`ROOM_DIRECTORY`) → `#19` (`OPC_OK`) for room entry, avatar spawn, walking, and chat.
- **`keystone-tls` string offsets in `habbo_client_dev.exe` (3 ASCII matches):**
  - `0x023F53B6` — `plain.operations-tls.keystone-tls.keystone..cast-index.json`
  - `0x023FF5A0` — `plain.operations-tls.keystone-tls.unknown.habbo_client: real boot`
  - `0x025B603E` — `plain.operations-tls.keystone-tls.connecttonetserver selected=`

---

## 7. `runtime.pack` (HPAK v2 Container) & Crypto Pipeline

### Container Structure
- **Header (`0x00–0x1F`):**
  - Magic: `HPAK`, Version: `2`, Flags: `0x3` (sealed/encrypted + zstd-compressed), Entries: `5`
  - Field at `0x10`: `0x24` (`36`, Key ID)
  - 12-byte nonce (`0x14–0x1F`): `3ccbe54abcd49f17550b507b`
- **Directory Table (`0x20–0x101`, 5 entries):**
  - Layout: `[u16 name_len][ASCII name][u64 offset][u64 stored_size][u64 uncompressed_size][u64 codec_flags]`

| Entry | Offset | Stored | Uncompressed | Codec | Decrypted Format |
| --- | --- | ---: | ---: | :---: | --- |
| `scripts` | `0x000102` | `1,518,911` | `4,631,497` | `2` | `HLSI` v1 binary (Lingo symbol table + bytecode) |
| `furniture-inks` | `0x172E41` | `4,370` | `30,573` | `1` | Plain JSON |
| `furniture-aliases` | `0x173F53` | `53,652` | `1,018,244` | `1` | Plain JSON |
| `palettes` | `0x1810E7` | `310,853` | `3,868,477` | `1` | Plain JSON |
| `cast-index` | `0x1CCF2C` | `74,594` | `1,553,227` | `1` | Plain JSON (`habbo-cast-bundle-index`) |

- **Trailer (`0x1DF28E`, 84 / `0x54` bytes):**
  - Magic: `HSIG` (`0x47495348`), Version: `1`, Algorithm: `1`, Engine: `42`, Sequence: `1798634947`, followed by a 64-byte signature.

### Complete Call Chain (Traced in Ghidra)

```text
FUN_1406e3d10 (and FUN_1406ef100)
  ├── calls FUN_141b6b450()              → Asset keyring singleton init (&DAT_142a1d320)
  │     └── calls FUN_141b6b120()        → Counter-mode HMAC-SHA256 KDF + XOR (32-byte blocks)
  │           └── calls FUN_141b6f180()  → Standard HMAC-SHA256 (ipad=0x36, opad=0x5c)
  └── calls FUN_141b50fa0()              → File read wrapper (via FUN_141b50a90)
        └── calls FUN_141b50030()        → HSIG trailer, engine, sequence, sig verifier
              ├── calls FUN_141b4ed80()  → HPAK v2 header & sealed-key parser
              │     └── calls FUN_141b6b050() → Linear key table lookup (40-byte stride)
              └── calls FUN_141b6a6b0()  → RSA/ECDSA signature verification

FUN_141b50780 (entry read)
  ├── calls FUN_141b6ae10()              → RFC 8439 ChaCha20 XOR seeked to entry file offset
  │     └── calls FUN_141b6a980()        → ChaCha20 64-byte block function
  └── calls FUN_141b4fd50()              → Zstd decompression + uncompressed size check
```

### Embedded Key Material in `.rdata` & Verified Derived Keys

Pointer table at VA `0x14278c9c0..0x14278c9f0` maps into `.rdata` (file offset = `RVA - 0x3000`):

| Item | File Offset | Size | Notes |
| --- | --- | ---: | --- |
| `"habbo-asset-keyring:0"` | `0x02690EC0` | 22 B | Keyring label #0 |
| `"habbo-asset-keyring:36"` | `0x02690ED6` | 23 B | Keyring label #36 (`0x24`, matches `runtime.pack`) |
| `key36` HMAC key (`PTR_DAT_14278c9e0`) | `0x02690F20` | 32 B | Starts `cd 65 de 3e c2 28 70 66 ...` |
| `key0` HMAC key (`PTR_DAT_14278c9c0`) | `0x02690F40` | 32 B | HMAC key for `keyring:0` |
| `key36` masked payload (`PTR_DAT_14278c9f0`) | `0x02690F60` | 32 B | XORed with `HMAC-SHA256(key36_hmac, "habbo-asset-keyring:36\x00")` |
| `key0` masked payload (`PTR_DAT_14278c9d0`) | `0x02690F80` | 38 B | XORed with `HMAC-SHA256(key0_hmac, "habbo-asset-keyring:0\x00" / "\x01")` |

**Verified outputs (via `tests\decrypt_runtime_pack.py`):**
- **`keyring:0` (38 B):** `habbo-origins-local-packed-cast-key-v1`
- **`keyring:36` (32 B):** `d8c2d9f7781806c6346d7e721515df8226dc8fd4800ca2a10fcf594d66415f99`
- **Entry decryption:** RFC 8439 ChaCha20 with `key36` and 12-byte nonce `3ccbe54abcd49f17550b507b`, seeked to each entry's file offset (`block_counter = file_offset >> 6`, `intra_offset = file_offset & 0x3F`), followed by `zstd` decompression. All 5 entries unpack cleanly to their exact TOC uncompressed sizes.

---

## 8. Built-In Developer Tools

Five developer/debugging tools ship inside `habbo_client_dev.exe`:

| Tool | Trigger / Env Var | Notes |
| --- | --- | --- |
| **Native Debug Overlay** | `Ctrl+D` in-game or `HABBO_DEBUG_OVERLAY=1` | Built-in Keystone overlay (`Ctrl+D` is hardcoded as `"Reserved for the debug overlay."` in `FUN_1406a7b20`). |
| **Room Lighting Editor** | `HABBO_ROOM_LIGHTING_EDITOR=1` (optional: `HABBO_ROOM_LIGHTING_AUTOSAVE=1`) | Live room lighting editor paired with `LightingController`. |
| **Construction Crew Mode** | `HABBO_CONSTRUCTION_CREW=1` (optional: `HABBO_FURNI_WATCH=1`) | Internal furniture/room authoring & hot-reload hooks. |
| **Experience Studio + Lua Dev Console** | `--ugc-studio --window --no-steam`, then `F12` (`toggle_dev_console`) | Full UGC Experience Studio with embedded Lua 5.4.7 (`scripts/main.lua`) and `"Lua Dev Console"` (`0x14026af30`). |
| **Legacy `hh_dev` Lingo Cast** | Inside `scripts.bin` (14 internal Sulake dev scripts) | Includes `HahmoEdit` (`openHahmoEdit` avatar editor), `AUTHORING`, `CPetCtrl`, `CPeeloView`, and `Snabb kommands`. |

---

## 9. Open Leads & Next Steps

- **`HLSI` v1 (`scripts.bin`) Parser:** Parse the `HLSI` v1 header, Lingo symbol table, and bytecode sections in `tests\unpacked-runtime\scripts.bin` to inspect client packet handlers and script logic.
- **Stage 2 Local Room Finish:** Complete room-entry verification in `clients\Traverse\local-origins-server.py` (room heightmap/floor, avatar spawn, walking, and chat).
- **Dev Console (`toggle_dev_console`):** Gated by an internal `0x79` flag in the native C++ client (not present as a literal string in `scripts.bin`) — locate where `0x79` is initialized/checked.
- **Offline Room / Scene / Expedition Testing:** Map valid `.scene.json` schema for `--room` / `--scene` and valid expedition IDs for `--expedition-shell`.
