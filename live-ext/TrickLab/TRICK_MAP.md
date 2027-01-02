# Trick Map — live header ids → TrickLab commands

Fill this file from a real live session (see `LIVE_EXPLOIT_PLAYBOOK.md` §2). Once the
`hdr` column is filled, every experiment recipe below becomes a 2-command operation in
the TrickLab console (`habbodealer\live-ext\TrickLab\RUN.cmd`).

## 0. Harvest ids (first live session) — now automatic
1. Start G-Earth → connect the Origins client (traffic flowing = G-Earth log moving).
2. Run `RUN.cmd` → pick G-Earth port if asked → the **SESSION DRIVER** starts.
3. For each phase it prints one instruction — do it in-game — come back and press **Y**.
   Recording is silent & automatic; per-packet spam is off during the wizard.
4. At the end it writes into `d:\Habbo-Sandbox\LIVE_TRACES\`:
   - `<stamp>_SUMMARY.txt` — packets per phase
   - `<stamp>_HEADERS.md` — deduped hdr-id table with counts + sample bytes (paste into §1)
   - `<stamp>_L*_*.log` — full raw per-phase traces (for replay/mutation later)
5. Raw trick console anytime: `RUN.cmd --nodriver`.

## 1. Header-id fill-in table

| Packet | Dir | hdr (fork decimals) | Confidence / evidence (session 20270102_155944) | Status |
| --- | --- | --- | --- | --- |
| CREDIT_BALANCE | S>C | **50** | sample contains credit digits `179886…` | confirmed |
| USERS (room list) | S>C | **28** | sample `cizMDubbo\x02hd…` (avatar names) | confirmed |
| FLATINFO / room data | S>C | **54** | sample `HHa|aMDubbo\x02mo…` + frequent in-room | confirmed |
| ENTER/get-flat | C>S | **69** (len3 `AE`)/ **196** (len26) | 69 S>C sample `model_i 221681` | high |
| login/hello-family | C>S | **2** | sample `fuse_login` | confirmed |
| heightmap/status | S>C | **34** | `76×`, long bodies, everywhere | confirmed |
| hand-item carry | C>S | **88** | literal `AXCarryItem` | confirmed |
| movement/dance trio | C>S | **60/61/62** | consecutive 2-byte sends post-move | probable |
| furni-state poll pair | C>S→S>C | **3685→3667** | 30/30 mirrored counts, `221681` in both | probable |
| heartbeat/ping pair | C>S→S>C | **3950 / 3972** | len-2 pings, echoed w/ data | probable |
| TRADE_OPEN | S>C | **104** | AUTHORITATIVE — smart-trade-manager `Headers()` | confirmed |
| TRADE_ITEMS | S>C | **108** | item-list body; STM parses it (`parseTradeItemsPacket`) | confirmed |
| TRADE_ACCEPT | S>C | **109** | STM; seen len7 ×2 in L3 trace | confirmed |
| TRADE_CLOSE | S>C | **110** | STM; seen len6 | confirmed |
| TRADE_CONFIRM phase-start | S>C | **111** | STM ("both accepted → stage 2"); seen len2 | confirmed |
| TRADE_COMPLETED | S>C | **112** | STM; seen len2 at completion in L3 | confirmed |
| TRADE_UNACCEPT | C>S | **68** | STM | confirmed |
| TRADE_ACCEPT | C>S | **69** | STM; seen len3 `AE` | confirmed |
| TRADE_CLOSE | C>S | **70** | STM | confirmed |
| TRADE_ADDITEM | C>S | **72** | STM; confirm-helper reuses it w/ payload `6f 5c 5f 50 49` | confirmed |
| TRADE_CONFIRM_ACCEPT | C>S | **402** | STM; seen len3 right before completion | confirmed |
| TRADE_CONFIRM_DECLINE | C>S | **403** | STM | confirmed |
| **TRADE_REMOVE_ITEM** | C>S | **405** | STM; **body ≡ ADD(72) body** (STM byte-compares them) | confirmed |
| (superseded) | — | 101/102/126/127/3651/3503 | were my capture guesses; NOT trade — ignore | retracted |
| THROW_DICE / DICE_OFF | C>S | TBD | L4 phase captured ~0 packets (closed too fast) | needs rerun |
| PURCHASE / catalog | C>S | TBD | same — L4 empty | needs rerun |
| WIRED / furni place | C>S | TBD | same — L7 empty | needs rerun |

Method tip: while in a trade, immediately `arm delay <suspected hdr> C>S 2000` as an
identification probe — a visibly frozen trade state confirms the guessed id.

## 2. Experiment recipes (PLAYBOOK T-cards → TrickLab commands)

### T1v2 — BROKE-MODE accept/remove race (no dice, no credits needed)
Premise: the UI *greys out* item removal after you tick accept — the **relay does not**.
That gap is the whole trick. Needs: 2 alts, 1 junk item each, private room.

Setup (raw mode): `RUN.cmd --nodriver`, alts A(master, TrickLab here)+B trading.

**Step 1 — ID the 4 trade actions** (do once, watch driver log or `log on`):
| UI action | expected C>S id | hint |
| --- | --- | --- |
| tick ACCEPT checkbox | X₁ | probably **3503**(len6) or 3645(len2) |
| press final CONFIRM | X₂ | fires after both boxes ticked |
| remove item from offer | X₃ | near **102** cluster when un-added |
| close/cancel trade | X₄ | possibly 21/57/59 (len8) |

**Step 2 — trick ladder (one variant per session, slow):**
```
V1 accept-double:      arm dup X1 C>S 2              (double-accept click race)
V2 remove-after-my-accept:                              see Step 3 inject
V3 remove-after-THEIR-accept:  wait B ticks accept, THEN inject X3 on A
V4 confirm-then-remove: arm delay X2 C>S 300  → manually pull item before it fires
V5 double-confirm:     arm dup X2 C>S 2
```

**Step 3 — the V2/V3 inject how-to (UI-defeating remove):**
1. In a live trade, click item OUT of your offer once; grab that full hex from the
   log line `C>S hdr=X3 len=N body=xx xx ...` (full packet incl. header bytes).
2. Tick your ACCEPT checkbox (UI now blocks removing — ignore it).
3. `inject C>S <that exact hex>` — replays the remove packet at the protocol layer.
   ⚠️ Item/session ids inside are only valid for the CURRENT trade session — always
   re-capture within the same trade, never reuse across trades/logins.

### T1v3 — RESET-WINDOW ATTACKS (observed: 405-remove after partner confirm → server RESETS trade)
Your Smart Trade Manager proved the server accepts the remove as a *legal* transition and
resets. Legal-but-resettable means: **the attack surface is the transitions themselves.**
Needs: 2 alts, 1 junk item. One variant per session. Raw console unless noted.

**P1 — double-confirm execution race** (try FIRST; 1 command)
```
arm dup 402 C>S 2
```
Trade normally to confirm phase; tick your confirm ONCE (STM's ConfirmTrade button works too).
Dup copies land +50 ms/+100 ms. Oracle: TWO completions? Same offers moved twice?
Compare both inventories byte-carefully. A second silent 112 = double-execution class.

> **TURNKEY (rebuilt 2027-01-02):** STM now runs P1 natively — "P1 double-confirm"
> checkbox in the confirm bar (default ON). One Confirm click = #402 + 2 replicas
> (+50/+100 ms), journaled in-app as `P1 ARMED` / `P1 DUP 1/2` / `P1 DUP 2/2`.
> No TrickLab console required for this variant; `arm dup 402 C>S 2` stays the fallback.
> Fresh build: `smart-trade-manager\build\bin\smart-trade-manager.exe`.
>
> **P3 turnkey + live corrections (2027-01-02 runs):** STM clones our #72 add payloads
> and can auto-fire #405 ("Arm P3 Auto-Strip", triggers on partner-109-during-confirm
> OR a 6 s tripwire after S>C 111). Corrections learned live: #405 sent during the
> CONFIRM phase does **NOT** reset the trade (offer mutates silently, `108` echo,
> confirm states persisted) — the historical "405→reset" was accept-stage behavior.
> Also: no S>C 109 was ever observed AFTER 111 in a quiet confirm phase → the partner's
> final confirm may be packet-silent (server settles via 112 when both confirmed).
> STM now hex-logs raw 109/111/112/405 payloads to settle that question next run.
>
> **Tripwire VERIFIED + 109 forensics (run 16:30):** arm-before-trade → fired at 111+6s,
> strip clean (`You: 14→0`), confirms persisted, NO reset, no completion (we never clicked).
> The silent-109 theory is overturned: S>C 109 carries `VL64 revision counter + 4-char
> nonce` — observed pair `62 40 42 4e 49` (=34,"@BNI") then `63 69 7a 4d 49` (=35,"izMI"),
> back-to-back just before 111. Partner actions DO broadcast; sequenced near the boundary.
> Counter increments per partner action = candidate ordering/state handle (Ghidra follow-up).
>
> **NONCE-STABILITY BREAKTHROUGH (runs 16:30 + 16:33):** the 4-char tails are NOT random —
> `62 40 42 4e 49` (VL64 34 + "@BNI") and `63 69 7a 4d 49` (VL64 35 + "izMI") RECUR across
> separate trades minutes apart, with order flipping per run. Stable identifiers keyed to
> per-side/per-item trade state — a server-side state handle visible client-side.
> Discriminator experiments queued: add a SECOND item (does token set grow?); partner
> adds their item (new token?); new partner/relogin (do tokens rotate?); correlate with
> 108 TRADE_ITEMS payload bytes.
>
> **RUN MATRIX (2027-01-02 evening, all alt-B = "User #229890"):**
> | run | sequence | server response | verdict |
> |---|---|---|---|
> | 16:21 | P1 triple-402, BOTH humans confirmed | single 112 same-second, inventories clean | INVARIANT (LIVE-F-001) |
> | 16:30 | tripwire strip mid-confirm, no commit | silent 108 echo `You:14→0`, consents persist, no 112 | confirm-phase 405 = silent offer mutation |
> | 16:33 | strip, no commit | identical; user reports window LOOKS emptied | client visual ≠ proof of state reset |
> | 16:34 | strip, no commit | identical | (observations converge) |
> | 16:37 | tripwire strip → auto bare-402 (ours) | ...awaiting partner-alt final #402 | settlement needs BOTH 402s — halftime |
> 109 payload map: `63697a4d49`=VL64 35+"izMI", `6240424e49`=VL64 34+"@BNI" (stable pair,
> order varies). Tokens recur across trades; discriminated meaning TBD.
>
> **FLIP RESULTS (16:41–16:42, three executions):** commit-402-leads / 405-trails-60ms
> reached COMPLETION in all three runs — Run1: strip mid-confirm, completion +6s (partner
> confirmed after strip); Runs 3&4: same-second completion after the trailing 405.
> ***NO DEMOTE OCCURRED ANYWHERE*** — contradicts the 16:37 interactive "modification =
> reset" report ⇒ that reset was likely CLIENT-VISUAL ONLY (window wipes on 108) while
> server-side consents/table survive modifications through settlement. Revision-guard
> theory DOWNGRADED; "cosmetic wipe" theory UPGRADED. Deciding data = inventory custody
> after settlement (transferred/returned/doubled) — pending user diff.
>
> **★ LIVE-F-003 — THE SWALLOW WINDOW (16:41–16:42, decider: "item moved to partner"):**
> Post-#402 COMMIT, our offer is FROZEN for settlement: accepted #405 mutations are
> swallowed (custody reserve + silent ignore at distribution). Window ≥ 6 SECONDS
> (Run1: strip sat 6s before partner confirm; still ignored). No demote post-commit —
> the confirm-stage demote rule applies ONLY pre-commit. Client table ≠ settled table
> once own 402 lands. NEXT PROBES: (SWALLOW) post-commit 72-ADD via TrickLab inject —
> is the added item counted INTO settlement while custody ALSO decrements? (WIDTH)
> strip at +300/+1500ms to map swallow duration. (CUSTODY) relogin-count check after
> FLIP completions — reservation truly consumed, or lingering?
>
> **SWALLOW RESULT + FROZEN-BOUNDARY LAW (16:49):** post-commit #72 re-add produced
> ZERO 108 echo and a same-second 112 → adds are ignored post-commit. Combined with
> F-003: the #402 boundary FREEZES the trade against BOTH mutation polarities while
> the client keeps mutating blindly. ALSO: C>S #72 carries a per-add 4-char tag
> ('nOrOI' this run vs 'lncHI' at 16:42) — replaying a SPENT tag is the prime suspect
> for the silent drop; forging a FRESH tag via TrickLab raw inject tests tag-uniqueness
> vs ownership validation (Variant D2, merges with the 109-token Ghidra thread).
>
> **NEXT HEADLINER — ORPHAN-COMPLETION (pure form, highest remaining dupe-shape):**
> add 1 item → both accept → confirm → Strip Now (demote; item into custody) →
> WITHOUT re-adding anything: both re-accept (plain in-game ticks; skip STM's confirm
> button to dodge any stale ourConfirmed flag) → both confirm → COMPLETE with EMPTY
> tables + a live orphan reservation. Then count the junk item: home (clean release) /
> gone forever (destruction anomaly) / on partner (adopted = transfer anomaly) /
> BOTH sides (DUPE → LIVE-F-005).
>
> **RUN-1 RESULTS + ★SYNTHETIC-69 BREAKTHROUGH (16:55, dual-STM session):**
> Client REFUSES physical accept on empty table (gate found) — but PUSHED #69 was
> HONORED: 109 echo + 111 promotion on an empty post-demote trade. First injected
> STATE ADVANCEMENT. Final confirm pair → server sent 110 CLOSE (abort+release,
> not 112): reservations release FAITHFULLY at trade death; census = item HOME.
> Tag-recycle discovered: 6e4f724f49 reused across 16:49/16:55 — not per-add unique.
> **RUN 2 = RE-ADD FORM:** demote via Strip Now → PARTNER adds THEIR item (tables
> non-empty again; physical accepts work) → both re-accept → both confirm → 112 →
> census-focus: does OUR orphaned reservation DISTRIBUTE with the settlement
> (rides to partner or doubles home) — two-for-one = the dupe shape.
>
> **RUN-2 RESULT + VERTICAL CLOSE (user census):** orphan released HOME through a full
> 112 settlement too — F-005 INVARIANT both paths. Then pivot to user-proposed
> **DISCONNECT LADDER (F-006)**: quit/socket-death cleanup vs graceful close —
> R1 clean-logout-in-custody, R2 hard-kill-in-custody, R3 dual-kill. Seams: quit-handler
> reservation iteration, timeout-GC double-release, settlement-notification loss
> (dual-STM journals = the packet-loss detector). All manual, Strip Now only.
>
> **CORRECTION (user-observed, 16:37):** ANY offer modification (405 remove / 72 add)
> once in the confirm stage DEMOTES the trade back to accept-stage and voids BOTH
> confirmations ("even if one has confirmed"). Matches packet record: only a silent
> 108 echo, no dedicated demote packet. ⇒ Variant C (strip-then-confirm) is DEAD by
> design. Replacement: **FLIP** — commit #402 LEADS, trailing #405 strip 60ms behind
> (settle before revision-propagation catches it). Forensics pending: item custody
> after a stripped/demoted trade (returns cleanly? stuck reserved? double-exists?).
>
> **CUSTODY LAW (user-verified 16:38):** a #405-accepted item VANISHES from owner
> inventory immediately but returns ONLY at trade close — reservation persists
> server-side for the life of the trade, through demotions. ⇒ ORPHAN SETTLEMENT
> QUESTION: complete a demoted, post-strip trade — does settlement distribute
> lingering reservations (item rides to partner AND/OR returns to owner = dupe)?
>
> **DRILL — FLIP (STM button "Flip: Commit→Strip", build ≥16:38):** reach confirm
> stage (tripwire may fire freely beforehand or use Strip Now manually) → press
> FLIP: bare #402 leads, #405 trails 60ms. Read: immediate 112 = settle-beat-revoke;
> demote-churn = revision guard won the 60ms window (retune p3FlipGap, sweep up).
>
> **DRILL — ORPHAN PROBE (manual choreography, THE dupe-candidate test):**
> 1. Trade alt-B, offer junk, both accept → confirm stage.
> 2. Strip Now (item enters custody: gone from inventory, table empties, demote).
> 3. ALT-B adds THEIR item (legal accept-stage mod) → both re-accept → confirm → BOTH confirm.
> 4. On completion, diff THREE places: alt-B's haul (THEIR item + surprise ours?),
>    alt-A inventory (did our stripped junk ALSO come home?), post-close recheck.
> Orphan adopted + returned = dupe-class LIVE-F-003. Adopted-only = transfer-without-
> table anomaly. Nothing = reservations dropped cleanly at demote (design is sound).
>
> **T1v3.1 variant ladder (one per session):**
> - **C — Modified-offer settlement (tonight, zero new code):** strip during confirm phase
>   (STM Strip Now), THEN our Confirm Trade ~1–2 s later. Stale-consent desync probe.
> - **A — Lag-gated commit:** TrickLab `arm delay 402 C>S 400` (hold-release our confirm),
>   strip inside the blackout. Sweeps 200/400/800 ms across sessions.
> - **B — Synchronized dual-commit:** both alts TrickLab `delay 402 C>S 1000`, shared
>   countdown, near-simultaneous commits vs sequential settlement check.
> - **D — Revision-counter study:** 109 VL64 counter/nonce semantics via Ghidra on
>   habbo_client.exe trade state handling.

**P2 — unaccept DURING confirm phase** (state-order abuse; protocol-native bytes)
After S>C 111 fires (stage 2 started), your side is "in confirm" — but packet 68 exists:
`inject C>S <68 unaccept hex>` (capture it fresh: untick accept in an early trade once),
optionally then 405-remove, then confirm again.
Oracle: does the ALREADY-402-confirmed partner still complete? What commits for you —
their items with your now-empty offer? (STM ignores 68-after-111; does the SERVER?)

**P3 — reservation leak after reset** (classic dupe shape, broke-friendly)
Sequence, fast: add item (72) → partner accepts (109 in) → you send 405-remove →
reset happens → INSTANTLY re-open trade & re-add the SAME item → both confirm.
Oracle: count that item's existence across both inventories after completion.
It existing in BOTH = reservation never freed on reset = dupe-class finding.

**P4 — offer inflation**: `arm dup 72 C>S 2` while adding the item (one inventory instance
offered twice?). Oracle: partner receives quantity 2, you lose 1?

**P5 — empty-offer confirm**: with ZERO items in your offer, press STM ConfirmTrade
(sends 72-o_PI + 402). Oracle: does the server commit the partner's items to you anyway?

Rails: unchanged (alts, private room, one variant/session, log everything, stop on kick).

### T4 dice reroll window
```
arm delay <THROW_DICE hdr> C>S 150
arm dup   <THROW_DICE hdr> C>S 2
```
Roll → observe delayed+duplicated second/third roll inside result-broadcast window.

### T5 purchase double-submit
```
arm dup <PURCHASE hdr> C>S 2
```
Buy cheapest item once → TrickLab sends copy 50 ms later. `CREDIT_BALANCE` pushes show
whether one or two debits occurred (≤3 attempts/day).

## 3. Standing rails
- Own alts only · private room only · one-shot rules (factory default) · `safe` before
  standing up from desk · stop on kick/error-burst · log everything to LIVE_TRACES.
