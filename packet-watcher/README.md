# G-Earth Packet Watcher

A read-only Wails extension for watching live incoming and outgoing packets through the same `xabbo.b7c.io/goearth` API used by the other tools in this workspace.

## Features

- Incoming (`in`) and outgoing (`out`) packets in one live view.
- G-Earth sequence number, numeric header, resolved packet name, size, time, and payload preview.
- Direction and text filters, pause/resume, clear, auto-scroll, and selectable raw/hex payload details.
- Bounded 2,000-packet history; payloads larger than 64 KiB are marked and truncated only in this viewer.
- Does not block, send, or modify game packets.

Packet contents can include private messages and other sensitive data. Keep this tool local and only use it with clients/sessions you are authorized to inspect.

## Build and test

```powershell
cd d:\Habbo-Sandbox\habbodealer\packet-watcher
go test ./...
wails build
```

The executable is written to `build\bin\packet-watcher.exe`.

## Run

Start G-Earth first, then launch Packet Watcher from the app launcher and enter the G-Earth extension port. The default is `9092`; the second multi-client instance normally uses `9093`.

You can also run it directly:

```powershell
.\build\bin\packet-watcher.exe -p 9092
```

When G-Earth launches an installed extension itself, it supplies `-p`, `-c`, and `-f`; the Go Earth library accepts those arguments automatically. The window also opens when the extension's green activation arrow is clicked in G-Earth.

The viewer only sees traffic while it is running and connected. It keeps data in memory and does not write a packet log to disk.
