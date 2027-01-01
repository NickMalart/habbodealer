# G-Earth Packet Watcher

A read-only Wails extension for watching live incoming and outgoing packets through the same `xabbo.b7c.io/goearth` API used by the other tools in this workspace.

## Features

- Incoming (`in`) and outgoing (`out`) packets in one live view.
- G-Earth sequence number, numeric header, resolved packet name, size, time, and payload preview.
- Direction and text filters, pause/resume, clear, auto-scroll, and selectable raw/hex payload details.
- Bounded 2,000-packet history; payloads larger than 64 KiB are marked and truncated only in this viewer.
- Does not block, send, or modify game packets.
- Bobba Values tab that opens a dedicated Chrome/Edge window, reads the exact `#live-rares` dataset, imports current Habloons values into the existing market cache, and closes only that browser instance.
- Searchable Bobba value table, JSON-file import, and CSV export with current value, release value, category, subcategory, ID, and URL.
- Immediate detection of Bobba firewall/“Unauthorized Access” pages instead of waiting for the normal scan timeout.

## Bobba values scan

1. Open the **Bobba Values** sidebar tab and click **Scan Bobba Values**.
2. A dedicated Chrome, Edge, or Chromium window opens to `https://bobba.me/values?valued=1`. The scan reads `#live-rares` directly; it does not visit each pager page and does not use Tampermonkey.
3. When the data is found, the browser closes and the values appear in the tab. They are also written to `bobba_cache.local.json`, so **Market Watcher** and **Profit Flips** can use them immediately. **Export CSV** downloads the displayed dataset.

No Bobba API key is required for this full-values scan. The existing per-item API lookup remains available separately.

The browser uses a persistent dedicated profile at `build/bin/bobba_browser_profile` when running from the built executable. The first run may require you to complete Bobba login or human verification in that window; the scan waits up to 90 seconds and never bypasses it. Later runs reuse that profile. Only the browser process started by the scan is closed. Firewall/“Unauthorized Access” pages are detected immediately and stop the scan.

## If Bobba shows a firewall/IP block

Stop clicking **Scan Bobba Values**. This is a server-side network block and cannot be fixed by the app. Use a browser/session Bobba already permits or contact Bobba's administrator. To import values without Tampermonkey:

1. Open the working Bobba values page in that permitted browser and open its DevTools console.
2. Type this command yourself and press Enter: `copy(document.querySelector('#live-rares').textContent)`
3. Paste the copied JSON into Notepad and save it as `bobba-live-rares.json` with UTF-8 encoding.
4. In Packet Watcher, open **Bobba Values → Import JSON…** and select that file. The same market cache and CSV export will be updated.

This copies only `#live-rares`. Do not save or share full page HTML, `bb-user`, cookies, CSRF tokens, or other account/session data.

Optional environment overrides:

- `BOBBA_BROWSER`: full path to the Chrome/Edge/Chromium executable.
- `BOBBA_BROWSER_PROFILE`: alternate dedicated browser profile directory.
- `BOBBA_VALUES_URL`: alternate values URL, primarily for local integration testing.

Packet contents can include private messages and other sensitive data. Keep this tool local and only use it with clients/sessions you are authorized to inspect. Do not share Bobba's `bb-user` script, cookies, CSRF tokens, or full account HTML when requesting help.

## Build and test

```powershell
cd d:\Habbo-Sandbox\habbodealer\packet-watcher
go test ./...
wails build
```

The executable is written to `build\bin\packet-watcher.exe`.

An opt-in end-to-end test also launches a real browser against a local `#live-rares` page, verifies cache import, and closes the browser. It never contacts Bobba:

```powershell
$env:BOBBA_LIVE_TEST = '1'
$env:BOBBA_BROWSER = 'C:\Program Files\Google\Chrome\Application\chrome.exe'
go test -run '^TestScanBobbaValuesWithLocalBrowser$' -v
```

## Run

Start G-Earth first, then launch Packet Watcher from the app launcher and enter the G-Earth extension port. The default is `9092`; the second multi-client instance normally uses `9093`.

You can also run it directly:

```powershell
.\build\bin\packet-watcher.exe -p 9092
```

When G-Earth launches an installed extension itself, it supplies `-p`, `-c`, and `-f`; the Go Earth library accepts those arguments automatically. The window also opens when the extension's green activation arrow is clicked in G-Earth.

The viewer only sees traffic while it is running and connected. It keeps data in memory and does not write a packet log to disk.
