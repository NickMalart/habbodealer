# Habbo Sandbox - Test Run Summary

- **Timestamp:** 2026-12-31 15:25:18
- **Binary:** `..\studio\habbo_client_dev.exe`
- **Results:** 16 passed, 1 failed (17 total)

## Overview

| Test | Status | Exit | Allowlist Blocked | Key Output | Log |
| --- | --- | --- | --- | --- | --- |
| `01-help.cmd` | PASS | 0 | No | boot: reached frame 10 with 0 guarded wall(s), 0 unique | [01-help.log](01-help.log) |
| `02-headless-frames.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [02-headless-frames.log](02-headless-frames.log) |
| `03-room-mode.cmd` | FAIL | 1 | No | habbo_client: cannot open scene: D:\Habbo-Sandbox\studio\baselines/scene/welcome_lounge.scene.json | [03-room-mode.log](03-room-mode.log) |
| `04-dump-stage.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [04-dump-stage.log](04-dump-stage.log) |
| `05-perf-stats.cmd` | PASS | 0 | No | boot: reached frame 7 with 0 guarded wall(s), 0 unique | [05-perf-stats.log](05-perf-stats.log) |
| `06-dev-server-env.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [06-dev-server-env.log](06-dev-server-env.log) |
| `07-construction-crew-env.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [07-construction-crew-env.log](07-construction-crew-env.log) |
| `08-ugc-studio-window.cmd` | PASS | 0 | No | [studio-check] MainWindowTitle=Habbo Experience Studio | [08-ugc-studio-window.log](08-ugc-studio-window.log) |
| `09-ugc-play.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [09-ugc-play.log](09-ugc-play.log) |
| `10-expedition-shell.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [10-expedition-shell.log](10-expedition-shell.log) |
| `11-mobile-window.cmd` | PASS | 0 | No | [studio-check] MainWindowTitle=Habbo Origins: Keystone | [11-mobile-window.log](11-mobile-window.log) |
| `12-no-prelogin.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [12-no-prelogin.log](12-no-prelogin.log) |
| `13-moodlight-delta.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [13-moodlight-delta.log](13-moodlight-delta.log) |
| `14-ugc-experience-play.cmd` | PASS | 0 | No | [studio-check] MainWindowTitle=Habbo Experience Studio | [14-ugc-experience-play.log](14-ugc-experience-play.log) |
| `15-keystone-local-env.cmd` | PASS | 0 | No | boot: reached frame 6 with 0 guarded wall(s), 0 unique | [15-keystone-local-env.log](15-keystone-local-env.log) |
| `16-keystone-local-window.cmd` | PASS | 0 | No | [studio-check] MainWindowTitle=Habbo Origins: Keystone | [16-keystone-local-window.log](16-keystone-local-window.log) |
| `17-no-prelogin-window.cmd` | PASS | 0 | No | [studio-check] MainWindowTitle=Habbo Origins: Keystone | [17-no-prelogin-window.log](17-no-prelogin-window.log) |

## Per-Test Highlights

### 01-help
- **Command:** `habbo_client_dev.exe --help --no-steam %*`
- **Status:** PASS (exit code `0`, 20 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 10 with 0 guarded wall(s), 0 unique`

### 02-headless-frames
- **Command:** `habbo_client_dev.exe --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 25 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 03-room-mode
- **Command:** `habbo_client_dev.exe --room --no-steam --verbose --frames 5 %*`
- **Status:** FAIL (exit code `1`, 1 log lines)
- **Highlights:**
  - `habbo_client: cannot open scene: D:\Habbo-Sandbox\studio\baselines/scene/welcome_lounge.scene.json`

### 04-dump-stage
- **Command:** `habbo_client_dev.exe --dump-stage "%DUMP_PATH%" --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 26 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage-dump: wrote D:\Habbo-Sandbox\tests\results\stage-dump.txt (3 occupied channels of 1000 active, cap 25000)`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 05-perf-stats
- **Command:** `habbo_client_dev.exe --perf-stats --perf-interval 2 --no-steam --verbose --frames 6 %*`
- **Status:** PASS (exit code `0`, 29 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `perf: frames=2 interval=2 tempo=15 avgEventMs=1.017 avgPreTickMs=0.0005 avgTickMs=1.081 avgPostTickMs=0.2955 avgRenderMs=0 avgSubmitWaitMs=0 avgAcquireWaitMs=0 avgPresentMs=0 acquireNulls=0 avgSleepMs=0 avgPostSleepMs=0 avgFrameMs=2.394 maxFrameMs=4.026 avgGapMs=3.3295 throwsPerFrame=5 totalAvgTickMs=1.081 totalWalls=0 uniqueWalls=0 maxRssMB=170.574`
  - `perf: frames=4 interval=2 tempo=15 avgEventMs=0.488 avgPreTickMs=0.0005 avgTickMs=0.0195 avgPostTickMs=0.2465 avgRenderMs=0 avgSubmitWaitMs=0 avgAcquireWaitMs=0 avgPresentMs=0 acquireNulls=0 avgSleepMs=0 avgPostSleepMs=0 avgFrameMs=0.7545 maxFrameMs=0.817 avgGapMs=6.465 throwsPerFrame=5 totalAvgTickMs=0.55025 totalWalls=0 uniqueWalls=0 maxRssMB=170.574`
  - `perf: frames=6 interval=2 tempo=24 avgEventMs=0.418 avgPreTickMs=0 avgTickMs=50.265 avgPostTickMs=0.299 avgRenderMs=0 avgSubmitWaitMs=0 avgAcquireWaitMs=0 avgPresentMs=0 acquireNulls=0 avgSleepMs=0 avgPostSleepMs=0.0005 avgFrameMs=50.9825 maxFrameMs=56.698 avgGapMs=6.892 throwsPerFrame=1.5 totalAvgTickMs=17.1218 totalWalls=0 uniqueWalls=0 maxRssMB=170.574`
  - `boot: reached frame 7 with 0 guarded wall(s), 0 unique`

### 06-dev-server-env
- **Command:** `habbo_client_dev.exe --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 25 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 07-construction-crew-env
- **Command:** `habbo_client_dev.exe --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 25 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 08-ugc-studio-window
- **Command:** `habbo_client_dev.exe --ugc-studio --window --no-steam --verbose %*`
- **Status:** PASS (exit code `0`, 2 log lines)
- **Highlights:**
  - `[studio-check] MainWindowTitle=Habbo Experience Studio`
  - `ugc-studio: opened standalone studio (userData=C:\Users\Dubbo\AppData\Roaming\Habbo\Origins\)`

### 09-ugc-play
- **Command:** `habbo_client_dev.exe --ugc-play --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 25 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 10-expedition-shell
- **Command:** `habbo_client_dev.exe --expedition-shell test:easy --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 26 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 11-mobile-window
- **Command:** `habbo_client_dev.exe --mobile --window --no-steam --verbose %*`
- **Status:** PASS (exit code `0`, 37 log lines)
- **Highlights:**
  - `[studio-check] MainWindowTitle=Habbo Origins: Keystone`
  - `[studio-check] MainWindowSize=976x578`
  - `habbo_client: real boot window (960x540, 10 frames)`
  - `engine:   interp 窶・1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `mobile: mobile_ window layouts preferred`
  - `habbo_client: uncapped presents (default) 窶・skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `login: first frame before the boot`

### 12-no-prelogin
- **Command:** `habbo_client_dev.exe --no-prelogin --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 25 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 13-moodlight-delta
- **Command:** `habbo_client_dev.exe --moodlight-delta --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 25 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 14-ugc-experience-play
- **Command:** `habbo_client_dev.exe --ugc-experience exp-1798690684716-dc82 --ugc-play --window --no-steam --verbose %*`
- **Status:** PASS (exit code `0`, 3 log lines)
- **Highlights:**
  - `[studio-check] MainWindowTitle=Habbo Experience Studio`
  - `[studio-check] MainWindowSize=1296x778`
  - `ugc-studio: opened standalone studio (userData=C:\Users\Dubbo\AppData\Roaming\Habbo\Origins\)`

### 15-keystone-local-env
- **Command:** `habbo_client_dev.exe --no-steam --verbose --frames 5 %*`
- **Status:** PASS (exit code `0`, 25 log lines)
- **Highlights:**
  - `habbo_client: real boot headless (960x540, 10 frames)`
  - `engine:   interp — 1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) — skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 6 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 1 visible, 3 with-bitmap sprite channels`

### 16-keystone-local-window
- **Command:** `habbo_client_dev.exe --window --no-steam --verbose %*`
- **Status:** PASS (exit code `0`, 23 log lines)
- **Highlights:**
  - `[studio-check] MainWindowTitle=Habbo Origins: Keystone`
  - `[studio-check] MainWindowSize=976x578`
  - `habbo_client: real boot window (960x540, 10 frames)`
  - `engine:   interp 窶・1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) 窶・skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`

### 17-no-prelogin-window
- **Command:** `habbo_client_dev.exe --no-prelogin --window --no-steam --verbose %*`
- **Status:** PASS (exit code `0`, 31 log lines)
- **Highlights:**
  - `[studio-check] MainWindowTitle=Habbo Origins: Keystone`
  - `[studio-check] MainWindowSize=976x578`
  - `habbo_client: real boot window (960x540, 10 frames)`
  - `engine:   interp 窶・1293 interpreted scripts from D:\Habbo-Sandbox\studio\runtime.pack`
  - `network endpoints: game=game-ous.habbo.com:40003 transport=operations-tls mus=game-ous.habbo.com:40004 transport=operations-tls`
  - `habbo_client: uncapped presents (default) 窶・skipping 60 Hz present pad (Lingo ticks + furniture pumps follow movie tempo; HABBO_UNCAP_FPS=0 to restore pad)`
  - `boot: reached frame 10 with 0 guarded wall(s), 0 unique`
  - `stage: 1000 puppet, 2 visible, 4 with-bitmap sprite channels`

