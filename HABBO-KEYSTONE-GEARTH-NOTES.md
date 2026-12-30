# Habbo Origins (Keystone client) + G-Earth — Reverse‑Engineering & Setup Notes

**Owner:** Howie
**Last updated:** 31 Dec 2026
**Purpose:** Full record of how the native Habbo Origins "Keystone" client talks to the
server, how its TLS/mTLS was defeated, and exactly how G‑Earth was made to work with it —
including the multi‑instance setup and the packet‑injection bug that was fixed. Written so
that a future session (this assistant or another LLM) can pick the project up cold.

> Security note: this document contains real credentials (the client‑certificate PKCS#12
> password, see §4 and §11). The private keys live unencrypted in `certs\*.pem` on this
> machine. **Keep this file and the `certs\` folder private — do not paste them into chat,
> upload them, or commit them to any repo.**

---

## 1. The short version (TL;DR)

- Habbo Origins ships a **native Windows client** called **Keystone** (`habbo_client.exe`),
  not the old Flash/Shockwave client. It connects straight to the game server over **TLS**,
  and the server demands **mutual TLS (mTLS)** — the client must present its own certificate.
- Because the traffic is wrapped in TLS with client‑cert auth, a normal packet sniffer or a
  stock G‑Earth proxy can't read or inject anything. **The only real crypto on the wire is the
  TLS layer.** Once TLS is stripped, the game packets are plain Habbo "Shockwave/Wedgie"
  text packets (VL64 / base64‑ish ASCII) — no RC4 or extra encryption.
- We beat it by running a **man‑in‑the‑middle (MITM)** that the client trusts:
  1. Made our own **Certificate Authority (CA)** and installed it in Windows Trusted Root.
  2. Issued a **server certificate for `game-ous.habbo.com`** (and sibling realm names) signed
     by our CA, so the client accepts our proxy as the real server.
  3. **Extracted the client's own certificate/identity** from inside `habbo_client.exe` so our
     proxy can complete the **mTLS handshake to the real server** on the client's behalf.
  4. Redirected the game hostname to our proxy via the **hosts file**.
- The proxy chain is: **Keystone client → our TLS front (trusted cert) → G‑Earth → our mux /
  upstream leg (real client cert, mTLS) → real Habbo server.** G‑Earth sits in the middle in
  cleartext and can read + inject packets.
- This was then extended to **multiple clients at once** (one G‑Earth per Habbo client), and
  packaged into **one portable folder** (`C:\Users\howie\Habbo-GEarth\`) with a single
  `RUN.cmd` and a small control‑panel GUI.
- **The injection bug** (sends did nothing after the multi‑client change) was caused by G‑Earth
  failing to download the packet‑name list, which is what turns a name like `WAVE` into a real
  packet id. Fixed by patching G‑Earth to fetch that list with Java's built‑in HTTP instead of a
  bundled library that needed a Java module missing from the trimmed runtime. See §9.

---

## 2. What the Keystone client is

- Habbo Origins on Steam (**Steam app id `3809900`**). Game files:
  `C:\Program Files (x86)\Steam\steamapps\common\Habbo Hotel Origins\habbo-origins-windows-x86_64\`
- The client executable is `habbo_client.exe` ("Keystone"). It is a **native** client (Unity‑style
  build), not browser Flash. This matters because G‑Earth historically targeted Flash/Unity/Air
  clients over a known proxy path; Keystone's native TLS+mTLS link is the new obstacle.
- Despite being native, the **application‑level protocol is the classic Habbo "Shockwave"
  (a.k.a. Wedgie) format**: short text packets, header + VL64‑encoded values, ASCII on the wire.
  G‑Earth refers to this client type internally as `SHOCKWAVE`.

---

## 3. Network topology (how it finds and reaches the server)

- The client resolves a **realm** and connects to a per‑realm game host. The realm we proved out:
  - Realm name: **Snouthill**
  - Game host: **`game-ous.habbo.com`**
  - Real server IP(s): **`35.71.185.64`** (also seen `15.197.201.180`)
  - Port: **`40003`**
- Sibling realm hostnames exist (`game-od`, `game-obr`, `game-oes`, …). The setup handles
  several of these so it works regardless of which realm you land on.
- **No SNI is required** for the upstream connection to work in our tests.
- Upstream server certificate is a real **Let's Encrypt `*.habbo.com`** cert. (Relevant later:
  Java trusts Let's Encrypt out of the box, so our HTTP fetch of packet names over HTTPS works.)
- Operations‑TLS mode observed: **mode 1**, **mTLS required**, using the extracted client cert.

---

## 4. The TLS / mTLS layer (the hard part, now solved)

The client opens a TLS connection to `game-ous.habbo.com:40003` and the server requires the
client to authenticate with a certificate (mutual TLS). Two problems to solve:

**A. Make the client trust our proxy (inbound side).**
- We created our own CA: **"GEarth Local Dev CA"** → `certs\localdev_ca.pem` (+ its key).
- We **installed the CA into the Windows Trusted Root store** (`certutil -addstore -f ROOT ...`).
  Confirmed trusted on this PC.
- We issued a **server cert** `certs\game_cert.pem` (+ `certs\game_key.pem`) with
  `CN=game-ous.habbo.com` plus Subject Alternative Names for the sibling `game-o*` hosts, signed
  by our CA. The client sees a valid cert chain and completes TLS to our proxy.

**B. Authenticate to the REAL server as the client (outbound side).**
- The real server demands the client's certificate. We **extracted the client identity from the
  embedded PKCS#12 inside `habbo_client.exe`**:
  - PKCS#12 blob offset in the exe: **`0x27a5fa0`**
  - PKCS#12 password: **`yai7thieZ9ea8ohCeera`**
  - Extracted into `certs\client_cert.pem` + `certs\client_key.pem`.
- Our proxy's upstream leg presents this client cert so the real server accepts the mTLS handshake.

**Key insight:** once both TLS legs are established, **the bytes between them are plaintext Habbo
packets**. There is no additional application‑layer encryption (no RC4). TLS was the only lock.

---

## 5. The packet format (after TLS is stripped)

- Classic Habbo **Shockwave / Wedgie** text protocol. Values are **VL64 / base64‑ish ASCII**;
  packets are human‑readable‑ish text, not binary structs.
- Each packet has a **header** (a numeric id) plus encoded fields. Tools reference packets by a
  **name** (e.g. `WAVE`, movement, chat, trade, etc.); the name→id mapping is **per hotel version**
  and is what lets an extension say "send WAVE" without hard‑coding the number. (This mapping is
  central to the injection bug in §9.)
- On‑wire chunks captured in the logs look base64‑ish; after the MITM strip they decode to the
  plaintext Shockwave packets.

---

## 6. Why stock G‑Earth couldn't do it, and the MITM chain

Stock G‑Earth expects to proxy a connection it can see. With Keystone's TLS+mTLS it can't read or
inject. Our chain inserts G‑Earth into a decrypted middle:

```
Keystone client
  │  TLS (trusts our CA; sees our game-ous cert)
  ▼
Our TLS FRONT  ──►  G-Earth (cleartext packets; read + inject here)
                      │
                      ▼
                 Our MUX / upstream leg
                      │  TLS + mTLS (presents the extracted client cert)
                      ▼
                 Real Habbo server (35.71.185.64:40003)
```

- The **hosts file** redirects `game-ous.habbo.com` (and we accept the client's redirect IPs) to
  our local front so the client connects to us instead of the real server.
- G‑Earth is a **patched build** (see §8) so each instance binds its own local addresses/ports and
  does **not** try to edit the hosts file itself.
- The **mux** terminates the client‑facing side and re‑originates the real mTLS connection upstream,
  and multiplexes multiple clients (see §7).

---

## 7. Multi‑instance architecture (several Habbos at once)

Goal: run **multiple Habbo clients simultaneously, each with its own G‑Earth and its own
extensions**. Built for up to **8** instances (default scales).

**Addressing scheme (per instance `i`, 1‑based):**
- Instance base address: `127.0.0.(21 + 4*(i-1))`  → i1=`.21`, i2=`.25`? (see note), etc.
- G‑Earth's game listener for instance `i`: `base+1` = `127.0.0.(22 + 4*(i-1))` : `40001`
  → i1=`.22`, i2=`.26`, i3=`.30`, i4=`.34`, …
- Mux back‑leg / upstream for instance `i`: `127.0.2.i` : `40001`.
- G‑Earth extension server port: **`9092` for instance 1**, shifting up per instance (9093, …).
  Your tools connect to **`9092`** for the first client.

> Note on bases: the working scheme in the scripts uses `base = 127.0.0.(21 + 4*(i-1))` with the
> G‑Earth listener at `base+1`. Trust the actual values in `control-panel.ps1` / `mux_dynamic.py`
> if ever in doubt — those are the source of truth.

**The dynamic multiplexer (`mux_dynamic.py`, MAX=8):**
- **Front:** dual‑binds the client‑facing TLS listener on `("127.0.0.2",40003)` and
  `("127.0.0.10",40003)` so it accepts either redirect address the client uses.
- Completes the **client TLS handshake first**, THEN claims a free G‑Earth instance (so throwaway
  probe connections that immediately disconnect don't burn an instance).
- `claim()` probes G‑Earth listeners `127.0.0.22, .26, …` in order; first connectable + not‑busy wins.
- Pre‑binds back‑legs `127.0.2.1..8:40001`, each doing **mTLS to `35.71.185.64:40003`** with the
  extracted client cert.
- **TLS contexts:** server side uses `game_cert` with `CERT_NONE`; upstream uses `client_cert` mTLS.
- **Logging** to `packets_multi.log` with tags:
  - `>>C2G[instN]` client → G‑Earth
  - `<<G2C` G‑Earth → client
  - `>>G2S` G‑Earth → server
  - `<<S2G` server → G‑Earth
  - A **lone `>>G2S` with no matching client packet = an injected packet** (how we verify injection).

**Patched G‑Earth build:**
- Based on the G‑Realm / G‑Earth "moon" fork (commit `f501279`).
- Patch adds `OriginsMultiConfig.java` and edits `ConnectionInterceptor.java` to accept per‑instance
  **bind base / port / upstream / no‑hosts** command‑line args. It does **NOT** touch the packet
  relay or injection path.
- Launched per instance with args like:
  ```
  -Dgearth.data.dir=...\instances\instN
  -jar <jar> --connect origins
  --origins-bind-base 127.0.0.(21+4*(i-1))
  --origins-port 40001
  --origins-upstream 127.0.2.i:40001
  --origins-no-hosts
  ```

---

## 8. The portable bundle — `C:\Users\howie\Habbo-GEarth\`

Everything is **relative‑pathed** so the folder can be moved/copied to another PC.

| Item | What it is |
|---|---|
| `RUN.cmd` | The one file to run. Launches the control‑panel GUI hidden, minimal flash. |
| `control-panel.ps1` | WinForms GUI. On start: trusts CA + sets hosts (only if needed), starts the mux (only if not already up). Buttons: **Open a new G‑Earth**, **Refresh**, **Stop all**. Has a "G‑Earth to open" textbox + **Browse…** to pick any G‑Earth jar (saved to `config.txt`), so it works on machines where the jar lives elsewhere. Tracks instances by launched PID (not by listener, because a connected G‑Earth stops listening). |
| `_admin.cmd` | Self‑locating (uses `%~dp0`). Adds the CA to Trusted Root and writes the hosts entries. Needs the UAC/admin elevation (only triggered when CA/hosts aren't already set). |
| `mux_dynamic.py` | The dynamic multiplexer described in §7. |
| `G-Earth-multi.jar` | The patched G‑Earth (~37.5 MB fat jar, all deps inside). |
| `jre\` | Bundled Java runtime (OpenJDK 21 **with JavaFX**) so no system Java is required. |
| `certs\` | All PEMs: `localdev_ca.pem`(+key), `game_cert.pem`(+`game_key.pem`), `client_cert.pem`(+`client_key.pem`). |
| `messages.json` | A packet‑name map (note: this file is only used by G‑Earth for UNITY clients, not Shockwave — see §9). |
| `instances\inst1..N\` | Per‑instance data dirs. Each has its own `Extensions\` folder (created on demand). |
| `config.txt` | Saves the selected G‑Earth jar path. |
| `packets_multi.log` | Live traffic log from the mux. |
| `logs\app.log`, `logs\app.1.log` | G‑Earth's own logs (where the injection bug was found). |

**How to run (normal flow):**
1. Double‑click `RUN.cmd` (or run `control-panel.ps1`). Approve the one‑time UAC if it asks
   (only needed when the CA/hosts aren't set yet).
2. In the panel, click **Open a new G‑Earth** (repeat for each client you want).
3. Launch Habbo and log in. The client is redirected through the proxy → G‑Earth shows "Connected".
4. Connect your tools/extensions to G‑Earth's extension port (`9092` for the first instance).

**Superseded older folder:** `C:\Users\howie\gearth-setup\` holds the earlier single‑client era
scripts (`start-multi.cmd`, `mux_proxy.py`, `chain_proxy.py`, `proxy.py`, `PLAY-HABBO.cmd`, a stock
`G-Earth\`, etc.). Kept for reference; the `Habbo-GEarth\` bundle is the current one.

---

## 9. The injection bug and the fix (important)

**Symptom:** After moving to the multi‑client setup, normal traffic relayed fine and tools
connected to G‑Earth, but **sending/injecting packets did nothing** — e.g. the `wave-timer-app`
sent nothing. No lone `>>G2S` ever appeared in `packets_multi.log`.

**Root cause (confirmed from `logs\app.log`):**
- Tools built on the `goearth` library send packets **by name** (`ext.Send(out.WAVE)` where
  `out.WAVE = g.Out.Id("WAVE")`). The name is resolved **at runtime** against a name→id map that
  **G‑Earth hands to the extension on connect**. If that map is empty / missing `WAVE`, the send
  silently resolves to nothing.
- For **Shockwave** clients, G‑Earth does **not** use the local `messages.json` (that path is
  UNITY‑only). Instead it **downloads the packet‑name list from the Sulek online API**
  (`https://api.sulek.dev/releases/shockwave-windows/<version>/messages`). Latest version at time
  of writing is **377**, and that list **does contain `WAVE`**.
- Our bundled `jre\` is a **trimmed jlink runtime (24 modules)** that was **missing the `jdk.net`
  module**. The HTTP library G‑Earth used for that download (Apache HttpClient 5) references
  `jdk.net.Sockets` in a static initializer. With `jdk.net` absent, the fetch threw
  `java.lang.NoClassDefFoundError: jdk/net/Sockets` **every time**, so the packet‑name map was
  never populated → `WAVE` never resolved → injection silently failed.
  (Interesting: ALL of Howie's G‑Earth copies share that same trimmed runtime, so the online fetch
  was always fragile; the earlier "working" sessions had cached name lists in a `Cache\` folder.)

**The fix applied:**
- Patched two source files in the G‑Earth build to fetch the packet‑name list with **Java's
  built‑in `java.net.HttpURLConnection` (in `java.base`)** instead of Apache HttpClient 5, so **no
  `jdk.net` module is needed**:
  - `RemotePacketInfoProvider.java` — added a `httpGet()` helper using `HttpURLConnection`; the
    cache/fetch path now calls it.
  - `SulekPacketInfoProvider.java` — `fetchLatestHotelVersion()` rewritten to use `httpGet()`;
    removed the Apache imports.
- Recompiled just those two classes against the existing fat jar and swapped them in, producing the
  new `G-Earth-multi.jar` (old one kept as `G-Earth-multi.jar.bak`).
- This keeps the existing Windows `jre\` as‑is (no 300 MB runtime swap needed).

**How to verify injection works:**
1. Start the bundle, open a G‑Earth, log into Habbo, enter a room.
2. Confirm `logs\app.log` shows the packet info fetch **without** the `jdk.net.Sockets` error
   (you should see a "Fetching packet info from https://api.sulek.dev/..." style line and no stack
   trace from `PacketInfoManagerRemote`).
3. Run `wave-timer-app`, trigger a wave, and watch `packets_multi.log` for a **lone `>>G2S`** with
   no matching client packet — that's the injected `WAVE` going to the server.

**If the online fetch ever fails again (no internet / API change):** the proper long‑term fix is to
either (a) ship a complete Windows JRE that includes `jdk.net` (rebuild with jlink using **Windows**
jmods — note the earlier attempt produced Linux binaries because it was jlinked on the Linux box;
you must use Windows jmods for a Windows runtime), or (b) further patch G‑Earth to load the
Shockwave name list from a local bundled JSON when the fetch fails.

---

## 10. Howie's tools / extensions

- Located in `C:\Users\howie\dealer\habbodealer\`. They are **Go / Wails** apps (standalone GUIs),
  not files dropped into G‑Earth's `Extensions\` folder — they **connect over the network to
  G‑Earth's extension port (`9092` for instance 1)**.
- Examples: `app-launcher`, `auto-payout`, `casino-statistics`, `exit-building`, `free-raffle-bot`,
  `multipurpose-app`, `pickup-drop`, `trade-tracker`, `wave-timer-app`, `winner-picker`, …
- They use the **`xabbo.b7c.io/goearth`** library. Both **v0.2.6 and v0.5.0** are in the Go module
  cache (`C:\Users\howie\go\pkg\mod\xabbo.b7c.io\`). `wave-timer-app` uses **v0.2.6** and calls
  `ext.Send(out.WAVE)` where `out.WAVE = g.Out.Id("WAVE")` (a named header resolved at runtime —
  which is exactly why the name→id map in §9 matters).

---

## 11. Key facts, paths & identifiers (quick reference)

- **PC LAN IP:** `192.168.4.70`. Shell runs as Howie's **non‑elevated** user (can't write hosts or
  kill elevated processes without a UAC step).
- **PC shell is PowerShell:** `&&` not supported; write statements with `;`. Avoid nested
  `powershell -Command "..."` quoting.
- **Python on PC:** `C:\Users\howie\AppData\Local\Microsoft\WindowsApps\python.exe` (and
  `pythonw.exe`). Has the `cryptography` package.
- **Current bundle:** `C:\Users\howie\Habbo-GEarth\` (see §8).
- **Game server:** `game-ous.habbo.com` → `35.71.185.64` (also `15.197.201.180`), port `40003`,
  mode 1, mTLS.
- **Steam app id:** `3809900`. Client: `habbo_client.exe` under the Origins Steam folder.
- **Client PKCS#12 in exe:** offset `0x27a5fa0`, password **`yai7thieZ9ea8ohCeera`**.
- **Credentials summary:**
  - Client‑cert PKCS#12 extraction password: **`yai7thieZ9ea8ohCeera`**
  - PEM private keys in `certs\` (`client_key.pem`, `game_key.pem`, `localdev_ca_key.pem`,
    `localhost_key.pem`): **unencrypted RSA keys, no passphrase**.
- **Certs:** in `Habbo-GEarth\certs\` — `localdev_ca.pem`, `game_cert.pem`, `client_cert.pem`
  (+ matching keys). CA installed in Windows Trusted Root.
- **G‑Earth extension port:** `9092` (instance 1), increments per instance.
- **Logs:** `packets_multi.log` (mux), `logs\app.log` (G‑Earth).
- **Patched G‑Earth source on the build box:** `/workspace/gearth-multi/` — `G-Earth-src/`,
  `gearth-multi-instance.patch`, built `G-Earth-multi.jar`, plus a full JDK 21 (+JavaFX jmods) at
  `/workspace/gearth-multi/jdk/jdk-21.0.5-full/`. The two injection‑fix files are:
  `.../packet_info/providers/RemotePacketInfoProvider.java` and
  `.../packet_info/providers/implementations/SulekPacketInfoProvider.java` (originals saved as
  `.bak`).
- **Unrelated process to ignore:** GhidraMCP at `http://127.0.0.1:8080` (javaw, used for RE of the
  exe) — it is NOT a G‑Earth; ignore it in process scans.

---

## 12. What we learned (reverse‑engineering takeaways)

1. **Keystone's only real protection is TLS + mTLS.** Strip TLS and it's the classic Shockwave text
   protocol in cleartext. No RC4 / no extra app‑layer crypto.
2. **The client's identity cert is embedded in the exe** (PKCS#12 at a fixed offset) and can be
   extracted to satisfy the server's mTLS requirement from a proxy.
3. **A trusted local CA + a `game-ous.habbo.com` cert + a hosts redirect** is enough to insert a MITM
   the client accepts.
4. **G‑Earth needs the per‑version packet‑name list to inject by name**, and for Shockwave it fetches
   that online (Sulek API), not from the local `messages.json`. A broken fetch breaks injection
   silently — check `logs\app.log` first when sends "do nothing".
5. **Trimmed jlink runtimes can omit modules** (here `jdk.net`) that bundled libraries depend on at
   runtime; symptoms are `NoClassDefFoundError` deep in a library. Prefer the JDK's built‑in HTTP
   for simple fetches to avoid that class of problem.
6. **jlink is cross‑platform only if you feed it the target OS's jmods** — building on Linux with
   Linux jmods produces a Linux runtime, useless on Windows.
7. **Track instances by launched PID, not by listening socket** — a connected G‑Earth stops
   listening, which breaks listener‑based bookkeeping.

---

## 13. If you're a future LLM picking this up

- The whole thing lives in `C:\Users\howie\Habbo-GEarth\`. Read `control-panel.ps1` and
  `mux_dynamic.py` first — they are the source of truth for addresses/ports/flow.
- To change client count, scaling is in those two files (MAX=8 in the mux; the panel opens
  instances on demand).
- To rebuild G‑Earth: source + JDK are on the build box under `/workspace/gearth-multi/`. The
  patch is `gearth-multi-instance.patch`; the injection fix is the two provider files in §11.
- This doc holds the PKCS#12 password and the `certs\` keys are unencrypted — keep both private; never paste them into chat or commit them to a repo.
- Verify injection via a **lone `>>G2S`** in `packets_multi.log` after firing a tool like
  `wave-timer-app`.
