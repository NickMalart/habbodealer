# Habbo Experience Studio — Standalone Offline Launcher

Portable, self-contained offline launcher for the hidden **Habbo Experience Studio** (`--ugc-studio`, IG% Creator PoC) unlocked from `habbo_client.exe`.

> **Strictly Offline / Local Only:** This workspace is intended solely for local, offline use. Do not connect to or log into live Habbo servers with `habbo_client_dev.exe`.

## Usage

- **Recommended:** Double-click `LAUNCH STUDIO.cmd` (from this folder or after moving the folder anywhere).
  - **Do not double-click `habbo_client_dev.exe` directly** — without the launch flags, it will not open Habbo Experience Studio.
  - `LAUNCH STUDIO.cmd` switches to `%~dp0`, runs `habbo_client_dev.exe --ugc-studio --window --no-steam --verbose`, and pauses only if the client exits with a non-zero error code.
- **Command line:**
  ```bat
  LAUNCH STUDIO.cmd
  ```
  or directly:
  ```bat
  habbo_client_dev.exe --ugc-studio --window --no-steam --verbose
  ```

## Patch Details

`habbo_client_dev.exe` is an exact copy of Steam's `habbo_client.exe` with a single-byte patch:

- **Function:** `FUN_140011ff0` (blocks non-release CLI flags when `param_2 != 0`, hardcoded to `1` by `FUN_140029150` and `FUN_142332f60`; `FUN_1400126b0` parses `--ugc-studio` at `0x1423e6428`, `--verbose`, and `DEV_SERVER_ENABLED`)
- **Virtual Address (VA):** `0x140012003` (RVA `0x12003`, `.text` section)
- **File Offset:** `0x11403` (`70659` decimal)
- **Instruction Change:** `85 d2` (`TEST EDX, EDX`) -> `31 d2` (`XOR EDX, EDX`)
- **Patched Bytes (at file offset `0x113FC`):**
  `48 83 ec 78 48 89 cd 31 d2 0f 84 e8 01 00 00 45 85 c0 7f 11 48 83 c4 78`

## Other Findings

- **Unlocked flags:** `--ugc-experience`, `--ugc-play`, `--dump-stage`, `--scene`, `--client-root`, `--assets-root`, `--perf-interval`, `--frames`
- **Server table (`0x1427abd60`):** Snouthill, Bramblewick, Bellwater, The Den (`DEV_SERVER_ENABLED`), `127.0.0.1`
- **Lua Dev Console:** `toggle_dev_console` gated by `0x79` flag | **Env vars:** `HABBO_CONSTRUCTION_CREW`, `HABBO_UNCAP_FPS=0`
