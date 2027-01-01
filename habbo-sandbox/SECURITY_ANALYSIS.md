# Security / Attack-Surface Assessment (`habbo_client.exe` + Habbo-GEarth)

Static security review of the **Habbo Hotel Origins: Keystone** client (`habbo_client.exe`, PE32+ x64, `ImageBase 0x140000000`) and its `clients\Studio\habbo_client_dev.exe` patched copy, performed against the Ghidra project `habbo_client.exe` (50,840 functions) and the already-unpacked artifacts in this workspace. This update also reviews `habbodealer\Habbo-GEarth\G-Earth-multi.jar` (relevant classes disassembled with `javap`), `mux_dynamic.py`, `control-panel.ps1`, `_admin.cmd`, and the local emulator. Gambling/bot components were excluded.

> **Scope & rules of engagement:** Offline / local research and private-server (emulator) engineering only. This assessment maps what the shipped binary and the local proxy trust, expose, and validate. It deliberately does **not** contain live-server exploitation steps, and nothing here should be pointed at Sulake/Steam infrastructure or other players. Historical notes describing a live-server MITM were treated as unverified context, not as instructions to repeat that setup.

> **Companion Docs:** [README.md](README.md) · [ARCHITECTURE.md](ARCHITECTURE.md) · [REVERSE_ENGINEERING.md](REVERSE_ENGINEERING.md) · [DISCOVERED_FEATURES.md](DISCOVERED_FEATURES.md) · [SCRIPTS_AND_PACKETS.md](SCRIPTS_AND_PACKETS.md)

---

## 1. Method

1. Enumerated imports (31 DLLs / 752 funcs), strings (`.rdata`), and functions in the Ghidra DB.
2. Traced the network path: transport factory → TLS setup → socket receive → frame/handler dispatch.
3. Traced the asset path: `runtime.pack` load → `HPAK`/`HSIG` parse → signature verify → decrypt/decompress, including the update-cache lookup and its signed-cast-index rejection.
4. Traced the input/dev-tool and automation surfaces (env vars + CLI flags).
5. Reviewed robustness of decoders that consume *untrusted* bytes (server → client, proxy → client/server, or file → process).
6. Disassembled the G-Earth Shockwave modifier, frame buffers, Bobba crypto, extension server/authenticator/codec, and compared them with the native Bobba implementation. No proxy, client, or live endpoint was started for this update.

---

## 2. Trust boundaries (what talks to what)

| Boundary | Untrusted party | Data crossing | Client-side guard |
| --- | --- | --- | --- |
| Game socket (`:40003`) | The **server** | Logical B64 cmd-id + VL64 body, optionally inside Bobba-encrypted frames | Native VL64/B64 decoders are bounds-checked; encrypted framing needs separate fuzzing (§6) |
| MUS socket (`:40002`) | The **server** | Length-prefixed frames | "Negative MUS frame length" check present |
| `operations-tls` | The server's cert chain | TLS 1.3 + client-identity loading | Embedded trust + chain/hostname/validity checks; PKCS#12 identity loader present. Server-enforced mTLS policy was not dynamically retested |
| `keystone-tls` | **Env/CWD-supplied CA** | TLS | Chain/hostname verify — but anchor is attacker-selectable (§4.1) |
| Bobba / Shockwave layer | Client or server peer | DH public keys, HKDF-derived keys, ChaCha frames | Native: 440-bit private exponent + peer range checks. G-Earth: 64-bit exponent + no equivalent peer validation (§4.9) |
| G-Earth mux front/back | Local process or network peer | TLS front, cleartext relay, TLS/mTLS upstream | Front requests no client cert; upstream chain/hostname verification is explicitly disabled (§4.7) |
| G-Earth extension (`:9092+`) | Extension client | Netty messages; packet observation, modification, and injection | UI/cookie permission gate, but `bind(port)` has no explicit loopback address and no TLS handler (§4.8) |
| `runtime.pack` | Local file / update cache | Scripts + JSON assets | Base `HSIG` gate plus signed-cast-index check for cached casts (§4.6, §5) |
| `scripts/main.lua` (UGC) | User Lua | Script | 2 MB / 150k-op sandbox, `fuse_experience_creator` gate |
| Env / CLI | Local user | Config | CLI allowlist (1 branch), `DEV_*`/`KEYSTONE_*` gates |

The client is a thin presentation layer: all authoritative game state (credits, badges, furni, room) arrives **from the server**. Client-side "cheating" is therefore mostly cosmetic; the interesting exploit surface is the **transport/trust layer**, the **server→client parser**, and the **G-Earth proxy/extension control plane**. Logical Shockwave packets are not necessarily plaintext on the wire: both native and G-Earth code contain a Bobba DH/HKDF/ChaCha layer. The current local emulator explicitly disables that layer, so its successful login/room tests do not cover the production-like crypto path.

## 3. Attack-surface map

| # | Surface | Key addresses / strings | Verdict |
| --- | --- | --- | --- |
| A | Transport selection | `FUN_14159f120`; `"this build opens Operations TLS connections only"` (`0x1425b8f20`) | Weak control (1 branch) |
| B | Keystone CA loading | `FUN_14195cfa0`; `HABBO_KEYSTONE_CA`; `"habbo-server/local-tls/127.0.0.1.crt"` (`0x1426559b0`) | **Insecure anchor selection** |
| C | `runtime.pack` integrity | `FUN_141b50030`; `"runtime.pack: signature invalid"` / `"signed with an untrusted key"` | Hardened (signed) |
| D | `runtime.pack` update cache | `FUN_1406ea7e0`; `": it does not match the signed cast index"` (`0x1424811d0`) | Signed-index guard present; full path coverage needs a local test (§4.6) |
| E | Incoming packet router | `FUN_1420a4c20`; `"[net] incoming cmd="` (`0x1425bc52d`) | OK; fuzz-worthy downstream |
| F | VL64 / B64 decoders | `FUN_141b6bff0`, `FUN_141b6be30` | **Bounds-checked (good)** |
| G | MUS decoder | `FUN_1415d4d30`; `"Negative MUS frame length"` (`0x1425bf5e4`) | Guards present |
| H | Path-traversal guard | `".path is unsafe"` (`0x14259c598`), `"bundle record path is unsafe"` (`0x14259ca7b`), `"unsafe WAV path: "` | Guard exists |
| I | Automation port | `HABBO_CLICK/SAY/TYPE/…`; `HABBO_DETERMINISTIC_CLOCK` (`0x1425b1305`) | Built-in botting API |
| J | Auto-login | `--auto-login`; `HABBO_LOGIN_PASSWORD` (`0x1423e6802`) | Credentials via env/CLI |
| K | Version spoof | `"[net] VERSIONCHECK rewritten to build "` (`0x1425bc418`) | Client rewrites its build id |
| L | Dev tools (always present) | `Ctrl+D`, `HABBO_ROOM_LIGHTING_EDITOR`, `HABBO_CONSTRUCTION_CREW`, `F12` dev console | Debug surface |
| M | G-Earth mux TLS | `mux_dynamic.py:24-29`, `:77-87` | **Upstream server authentication disabled** |
| N | G-Earth extension control plane | `NetworkExtensionServer.startProducing`, `NetworkExtensionServer$Handler.channelRead` | Packet injection/interception; network bind and cleartext need lab confirmation (§4.8) |
| O | Bobba crypto parity | Native `FUN_1420a47c0`, `FUN_141b76670`; Java `BobbaCrypto`, `ShockwavePacketModifier` | **G-Earth downgrades native crypto checks** (§4.9) |
| P | Portable bundle trust | `_admin.cmd`, `RUN.cmd`, `config.txt`, `certs\` | Root CA/hosts changes, private keys, selectable jar (§4.10) |
| Q | G-Earth frame parser | `ShockwaveProperBuffer.receive`, `PayloadBuffer.push`, `ShockwaveBuffer.receive` | Negative-length check exists; state/size differentials remain fuzz targets (§4.11) |

---

## 4. Findings (ranked by practical value)

### 4.1 — `keystone-tls` trust anchor is env/CWD controlled (transport MITM)
- **Where:** `FUN_14195cfa0` (CA file resolver) → `net::KeystoneChannel` (`FUN_14195e1e0` → `net::TlsChannel` `FUN_141951f80`).
- **What it does:** reads `HABBO_KEYSTONE_CA` (`getenv`), else searches a list of **relative-to-CWD** paths and loads the first PEM found: `HABBO_KEYSTONE_CA` → `%HABBO_SERVER_ROOT%\habbo-server\local-tls\127.0.0.1.crt` → `habbo-server/local-tls/127.0.0.1.crt` → `../server/habbo-server/local-tls/127.0.0.1.crt` → `../habbo-server/local-tls/127.0.0.1.crt`.
- **Why it matters:** the *trust anchor* (not the verification routine) is attacker-selectable. Anyone who can set that env var or drop a file at one of those relative paths (the game's launch directory, a shared/synced folder, a writable parent) can present a server certificate the client will accept → **MITM / server impersonation on the `keystone-tls` transport**. The channel *does* still verify chain/validity/hostname (strings `"TLS peer name verification failed"`, `"TLS certificate chain verification failed"`, `"TLS certificate validity verification failed"`), so only the anchor **selection** is weak, not the checks.
- **Reachability:** gated behind the `keystone-tls` transport (hardcoded off for remote servers in retail; §4.2 shows the one-branch bypass). Highest relevance for **local/emulator** deployments and any build with Patch #5/#6 applied.
- **Fix direction (build/emulator side):** pin one CA (embedded or fixed absolute path), reject CWD-relative anchors, and sanity-check the anchor file's ownership/mode.

### 4.2 — "operations-tls only" is a single-branch control
- **Where:** `FUN_14159f120`; strings `"this build opens Operations TLS connections only"` (`0x1425b8f20`), `"unsupported connection transport"`, `"plain"`/`"keystone-tls"`/`"operations-tls"`.
- **What it does:** both callers pass `param_3 = 1`; the function branches to the "Operations TLS only" error unless `transport == 1`. In the same function, `transport == 0` builds a **plain `net::TcpClient`** (no TLS) and `transport == 2` builds `keystone-tls`.
- **Why it matters:** a security policy ("TLS only") is enforced by one comparison — already neutralised by a **6-byte NOP** in this workspace (Patch #5). The client can therefore be made to use **plain TCP**, removing TLS confidentiality/integrity for login and gameplay. Any separate Bobba application-layer protection must be assessed independently; it must not be assumed to replace TLS. Treat any "transport is locked" assumption in server code as client-enforced-only, i.e. not trustworthy.

### 4.3 — Client rewrites its own `VERSIONCHECK` build id
- **Where:** trace string `"[net] VERSIONCHECK rewritten to build "` (`0x1425bc418`) beside `"VERSIONCHECK"` (`0x1425bc3c4`).
- **What it does:** the outgoing version-check packet's build identifier is substituted by the client before send.
- **Why it matters:** if a server (or emulator plugin gate) treats the client-reported build id as meaningful (feature/expansion gating, "supported build" checks), it can be spoofed client-side. Server code must not trust the client's self-reported build.

### 4.4 — Built-in automation port = ready-made botting/scripting API
- **Where:** `apps::client::automation::LingoClientAutomationPort` (RTTI); env vars `HABBO_CLICK`, `HABBO_SAY`, `HABBO_TYPE`, `HABBO_OPEN_WINDOW`, `HABBO_OPEN_DIALOG`, `HABBO_CLOSE_WINDOW`, `HABBO_UI_INBOX`, `HABBO_ENTER_PRIVATE`, `HABBO_LIST_PUBLIC_ROOMS`, and `HABBO_DETERMINISTIC_CLOCK` (`0x1425b1305`).
- **What it does:** ships a native port that drives synthetic input (clicks, typing, opening windows/dialogs, entering rooms) and can **pin the client clock** to a deterministic value.
- **Why it matters:** (a) it is a first-class **gameplay-automation / botting** surface baked into the binary (no external tooling needed); (b) `HABBO_DETERMINISTIC_CLOCK` lets a client run with a fixed/controlled clock — relevant for any server logic that (incorrectly) trusts client wall-clock for timers, daily rewards, or event windows. Env-gated, but "the client can be driven programmatically" is by design.

### 4.5 — Credentials via environment / CLI + full auto-login
- **Where:** `--login-email`/`--login-password` (`0x1423e63c0`), `HABBO_LOGIN_EMAIL`, `HABBO_LOGIN_PASSWORD` (`0x1423e6802`), `--auto-login`; message `"auto-login: --login-email/--login-password or HABBO_LOGIN_* required"` (`0x1424055f0`).
- **Why it matters:** for automated/emulator runs the client accepts account credentials from env vars or the command line. Env and argv are observable to other local processes and frequently land in logs/CI artifacts — a credential-handling smell beyond a throwaway local account. `--auto-enter-room` / `--auto-open-navigator` complete a zero-click login→room path.

### 4.6 — `runtime.pack` update cache: signed-index guard found, full coverage still unproven
- **Where:** base loader `FUN_141b50fa0` → `FUN_141b50030`; cache lookup `FUN_1406ea7e0`; strings `" from the update cache "` (`0x1424811b1`) and `": it does not match the signed cast index"` (`0x1424811d0`).
- **What is now confirmed:** the base pack still goes through the `HSIG` verifier. The reviewed cache lookup is cast-level, not simply an arbitrary whole-pack replacement. `FUN_1406ea7e0` compares a cached entry with the signed cast index and throws `runtime.pack: refused cast ...: it does not match the signed cast index` on mismatch (error construction at `0x1406ebcd1`); the accepted-entry flag is set at `0x1406eb7c4`.
- **Remaining limitation:** this rules out the simplest unsigned cached-cast substitution, but does not prove that every cache metadata field, parser, or overlay path is covered by the same integrity check. A local mismatch/malformed-cache test is still required before calling the whole cache hardened. This is no longer the highest-value unknown.

### 4.7 — G-Earth mux disables upstream TLS server authentication
- **Where:** `habbodealer\Habbo-GEarth\mux_dynamic.py:24-29` and `:77-87`.
- **What it does:** the client-facing context uses `srv.verify_mode = ssl.CERT_NONE`. More importantly, the upstream context sets `up.check_hostname = False` and `up.verify_mode = ssl.CERT_NONE` before loading the shared client identity and connecting to the hardcoded upstream.
- **Why it matters:** presenting a client certificate proves the proxy's identity **to** the upstream; it does not prove the upstream's identity **to** the proxy. The mux therefore accepts an unauthenticated upstream TLS peer, allowing server impersonation/MITM on that leg whenever network positioning permits. The front and back listeners are loopback-bound, which limits direct exposure but does not repair upstream verification. Any local process able to reach a back-leg listener may also be able to use the shared upstream identity because there is no per-connection authorization in `back()`.
- **Confidence / fix direction:** confirmed statically; no live connection was attempted. Use a default verifying TLS context with a pinned local CA and expected hostname, remove the hardcoded remote upstream from the research bundle, and add per-instance authentication/authorization. Treat the bundled private keys as sensitive and rotate them if the folder was shared.

### 4.8 — G-Earth extension server is a packet-control plane with a permission gate, not a read-only API
- **Where:** `NetworkExtensionServer.startProducing`, `NetworkExtensionServer$Initializer.initChannel`, `NetworkExtensionServer$Handler.channelRead`, `NetworkExtensionAuthenticator.evaluate`, and `NetworkExtensionCodec` in `G-Earth-multi.jar`.
- **What it does:** the server selects port `9092` (incrementing when busy) and calls Netty `ServerBootstrap.bind(port)` without an explicit address. The pipeline installs decoder, encoder, and handler only—no TLS handler. The handler requires an `ExtensionInfo` message first and calls `NetworkExtensionAuthenticator.evaluate`; persistent cookies, installed-extension session claims, or a UI permission dialog can authorize the client. The codec registers `ManipulatedPacket` and `SendMessage`, so an approved extension can observe, alter, and inject traffic in both directions.
- **Why it matters:** this is **not accurately described as unauthenticated by default**: there is a cookie/UI gate. The risk is that the gate protects a powerful, cleartext, potentially non-loopback control channel. Depending on host firewall/bind behavior, a remote client may reach it; an approved or compromised extension becomes a confused deputy with full packet privileges. UI approval also needs to make the peer and requested privileges unmistakable.
- **Confidence / fix direction:** wildcard bind and cleartext are confirmed from bytecode; actual remote reachability was not tested. In an isolated lab, record the local/foreign addresses with `Get-NetTCPConnection`, then bind explicitly to `127.0.0.1`, require strong per-instance authentication (preferably TLS), apply least-privilege packet permissions, and add message size/rate limits.

### 4.9 — G-Earth's Bobba implementation is weaker than the native implementation
- **Native evidence:** `FUN_1420a47c0` calls `FUN_141f91f80` with `0x1b8` (**440 bits**) to create the private key, then initializes the four directional keys. `FUN_141b75fd0` checks that the private key is positive. `FUN_141b76670` validates the peer public key and throws `"Peer public key is outside the protocol range"` (`0x1426948e0`); an associated `"Peer public key is not valid integer text"` string exists at `0x1426949d0`, but its complete call path was not traced in this pass. Native strings also include `bobba-c2s-data`, `bobba-c2s-header`, `bobba-s2c-data`, `bobba-s2c-header` (`0x14269490e`–`0x14269493d`) and `"ChaCha20 requires a 32-byte key and a 12-byte nonce"` (`0x142694378`).
- **G-Earth evidence:** Java `BobbaCrypto.generatePrivateKey()` uses `new BigInteger(64, new SecureRandom())`—only **64 bits**. `setServerPublicKey(String)` constructs a `BigInteger` directly from peer text and performs modular exponentiation without the native range/subgroup validation. `ShockwavePacketModifier` handles command `202` (`GENERATEKEY`) and command `1` (`SECRETKEY`), maintains independent client/server crypto state, derives directional keys with HKDF, and applies ChaCha7539 to headers and payloads.
- **Why it matters:** the 64-bit exponent and missing peer validation are **G-Earth proxy findings, not findings against `habbo_client.exe`**. They weaken the proxy's application-layer key establishment and make malformed-peer behavior a priority test. They also disprove the historical blanket statement that there is no encryption above TLS. TLS still protects each outer leg, but G-Earth terminates and re-originates those legs, so its own crypto and validation are part of the trusted computing base.
- **Next action:** port the native exponent size and peer-key checks to the Java implementation, then run local interoperability tests for valid handshakes and invalid peer values (non-numeric, zero, one, negative, modulus-adjacent, and out-of-range values). Do not test these against a live service.

### 4.10 — The portable G-Earth bundle creates local trust and supply-chain risk
- **Where:** `_admin.cmd`, `RUN.cmd`, `control-panel.ps1`, `config.txt`, and `certs\`.
- **What it does:** `_admin.cmd` installs the bundle CA into the Local Machine Root store and uses `Set-Content` to replace the hosts file rather than safely editing selected entries. `RUN.cmd` launches PowerShell hidden with `-ExecutionPolicy Bypass`. The panel reads an arbitrary jar path from `config.txt` and launches it, while the portable folder contains CA, server, and client private keys.
- **Why it matters:** anyone who can modify the bundle or its configuration can potentially execute a chosen jar, alter name resolution, or abuse the installed trust anchor. This is a local deployment/supply-chain issue, not a remote vulnerability in the native client. Private keys must be considered compromised if the folder was copied or shared. If this setup was used, audit and remove the test CA and hosts redirection, restore the original hosts content, and rotate exposed identities.
- **Fix direction:** avoid elevated setup, use a non-destructive hosts backup/restore, restrict folder ACLs, pin and verify the jar hash, and keep private keys outside the portable bundle.

### 4.11 — G-Earth re-frames and re-encrypts traffic; parser differentials are the target, not a proven memory bug
- **Where:** `ShockwavePacketModifier`, `ShockwaveProperBuffer.receive`, `ShockwaveBuffer.receive`, and `PayloadBuffer.push`.
- **What it does:** G-Earth decrypts, parses, modifies, and re-encodes packets independently on each leg. Consequently, byte and length differences between `S2G`/`G2C` or `C2G`/`G2S` log entries are expected and are not evidence of a passive relay. `ShockwaveProperBuffer` rejects negative decoded lengths and short decrypted headers, but `PayloadBuffer.push` appends data without an explicit application-level buffer cap; the plain buffer splits on `0x01` and retains incomplete data.
- **Why it matters / confidence:** no memory-corruption exploit is claimed from this review. The useful target is **differential behavior** between native and G-Earth parsing: zero-length frames, fragmented/coalesced frames, encrypted-header transitions, invalid Base64, oversized declarations, handshake packets arriving in the wrong state, and nonce/counter synchronization. These can cause crashes, hangs, connection desynchronization, or packet confusion even when the native VL64/B64 helpers themselves are bounds-checked.

---

## 5. Hardened areas (don't waste time here)

- **`runtime.pack` base integrity is real.** `FUN_141b50030` validates the 84-byte `HSIG` trailer (magic `0x47495348`, engine `== 42`, sequence `>=` client minimum) and calls `FUN_141b6a6b0` to check the signature over the file against an **embedded trusted key**; any failure throws and aborts (`"signature missing"`, `"signature invalid"`, `"signed with an untrusted key"`). Swapping in a hand-edited base pack **does not** work. The update cache additionally has a signed-cast-index mismatch rejection (§4.6), although complete cache-path coverage remains to be tested.
- **But confidentiality is broken by design.** `HPAK v2` entries are ChaCha20+zstd; the key derives from an embedded HMAC keyring and is **fully recoverable** (this workspace already extracts all 5 entries — see `tests\decrypt_runtime_pack.py`). Treat `runtime.pack` as *obfuscated, not secret*.
- **Native Bobba peer checks exist.** The native constructor uses a 440-bit private exponent and the peer-validation path rejects out-of-range public keys (§4.9). Do not spend time reporting the Java proxy's 64-bit exponent or missing peer validation as though they were native-client defects.
- **The basic packet decoders are bounds-checked.** `FUN_141b6bff0` (VL64) validates the declared byte count (`0x81 >> n` mask) **and** that `byte_count <= remaining_size` before reading, else throws `"Variable-width integer is truncated"` / `"Invalid variable-width byte count"` / `"Missing variable-width integer at offset"`. `FUN_141b6be30` (2-byte B64 cmd id) shifts only over bytes present. No naive unbounded copy over server-controlled lengths was found on this path; this does not clear the separate encrypted-framing and G-Earth parser paths (§4.11).
- **Path-traversal guards exist** for bundle/asset records (`".path is unsafe"`, `"bundle record path is unsafe"`) and WAV paths (`"unsafe WAV path: "`).

## 6. Where an exploit could still live (fuzzing targets)

The basic VL64/B64 helpers are clean, but that does not clear the encrypted transport, proxy re-framing, extension protocol, or interpreted layer. Prioritize these local-only targets:

1. **Bobba handshake and encrypted framing (highest priority).** `clients\Traverse\local-origins-server.py` currently answers `INIT_CRYPTO` with `pkt_crypto_parameters(False)` (`:503-505`), so existing tests bypass the most important new surface. Build a local variant that completes the native/G-Earth DH exchange and exercises valid/invalid peer keys, header/data key transitions, fragmented and coalesced encrypted frames, wrong-state `GENERATEKEY`/`SECRETKEY`, and nonce/counter reuse. Compare native `FUN_1420a47c0`/`FUN_141b76670` behavior with Java `BobbaCrypto`/`ShockwavePacketModifier`.
2. **G-Earth parser differentials.** Fuzz `ShockwaveProperBuffer.receive`, `ShockwaveBuffer.receive`, and `PayloadBuffer.push` with zero lengths, negative declarations, invalid Base64, maximum declarations, partial headers, multiple frames per read, and handshake packets in invalid states. Watch for exceptions, hangs, unbounded buffering, and native-versus-proxy packet confusion (§4.11).
3. **Extension control plane.** In an isolated lab, verify the actual bind addresses and test unauthenticated, cookie-bearing, and UI-approved clients against `NetworkExtensionServer$Handler` and `NetworkExtensionCodec`. Fuzz message lengths/counts and `ManipulatedPacket`/`SendMessage` handling; confirm that only explicitly approved clients receive packet privileges (§4.8).
4. **Server→Lingo dispatch.** `game::movie::BobbaXtraState::Host::inspectIncomingPayload` (RTTI `0x1427e08a0`) remains the entry into script land; router `FUN_1420a4c20` slices the 2-byte cmd id off and hands the body onward. After crypto is enabled, feed large/malformed bodies for high-traffic commands (`#28 USERS`, `#34 STATUS`, `#220 NAVNODEINFO`, `#54 FLATINFO`, chat) and watch the Lingo VM (`HABBO_LINGO_PUT_TRACE=1`, `HABBO_DISPATCH_TRACE=1`, `HABBO_HANDLER_PERF=1`).
5. **Lingo VM and `HLSI` consumers.** `HABBO_LINGO_STACK`, `HABBO_LINGO_DEPTH_LIMIT`, and `HABBO_LINGO_PUT_TRACE_UNSAFE` suggest depth/stack controls exist; probe recursion/`put` handling and handlers that parse lengths/counts from the body. Treat the 662 packet handlers and native member calls as the concrete corpus boundary.
6. **Update-cache mismatch tests.** Alter a cached cast so it no longer matches the signed cast index and verify rejection; then malformed cache metadata and overlay ordering. Do not assume the guard covers every path until these tests pass (§4.6).

---

## 7. Prioritised next steps

1. **Build a local Bobba-enabled differential harness first.** Extend the loopback emulator rather than using any live endpoint. Complete a valid native ↔ emulator and G-Earth ↔ emulator handshake, record the negotiated state, then compare native and Java behavior for invalid peer keys and encrypted-frame edge cases. This is the best next target because the current emulator disables Bobba and therefore cannot validate §4.9 or the encrypted parser path.
2. **Make the proxy fail closed before further packet work.** Replace the mux's `CERT_NONE`/disabled-hostname upstream context with verified TLS against a local CA and expected name; remove the hardcoded remote upstream from the research configuration. In the same lab, confirm and restrict the extension server to loopback, retain the UI/cookie gate, and add explicit authorization for packet modification/injection (§4.7–§4.8).
3. **Bring G-Earth's Bobba code up to native parity.** Use the native 440-bit exponent and confirmed peer range validation as the reference, then test malformed handshakes and key-state transitions locally. Do not report the Java 64-bit exponent as a native-client vulnerability (§4.9).
4. **Run parser differential fuzzing with crypto enabled.** Cover the G-Earth buffers/modifier first, then the native server→Lingo boundary. Use crash/hang/buffer-growth and packet-equivalence as the success criteria; no exploit is assumed (§6).
5. **Audit the portable bundle as a local trust boundary.** Remove test root-CA/hosts changes when finished, restore hosts safely, rotate any shared keys, restrict ACLs, and pin the jar. Separately enumerate `HABBO_KEYSTONE_CA` reads and eliminate CWD-relative trust anchors (§4.1, §4.10).
6. **Finish the lower-priority integrity checks.** Test signed-cast-index mismatch and malformed update-cache metadata (§4.6), and continue treating client-reported build id, clock, and automation as untrusted in emulator/server logic (§4.3–§4.4). Keep the signed base `runtime.pack` guarantee, but assume its contents are public (§5).

## 8. Recommended local acceptance tests

| Target | Local setup | Pass condition |
| --- | --- | --- |
| Native/G-Earth Bobba parity | Loopback emulator with crypto enabled; valid and malformed DH peers | Valid sessions interoperate; invalid peers are rejected without crash, hang, or weak-key acceptance |
| Mux TLS verification | Local CA-signed emulator certificate and a wrong-name/untrusted variant | Only the expected certificate/hostname is accepted; `CERT_NONE` is not used upstream |
| Extension exposure | Isolated G-Earth instance and test clients | Listener is loopback-only; unapproved clients cannot observe or inject packets; approved clients have explicit least privilege |
| Frame robustness | Fragmented/coalesced, zero/negative/maximum-length, bad Base64, wrong-state handshake frames | No crash, hang, unbounded memory growth, nonce reuse, or native/proxy packet confusion |
| Update cache | Modified cached cast and malformed metadata | Signed-index mismatch is rejected; no unsigned overlay is executed |

---

*Generated as a static, read-only assessment of the local binary and G-Earth artifacts. No live endpoints were contacted; dynamic reachability and exploitability remain lab-confirmation items.*

