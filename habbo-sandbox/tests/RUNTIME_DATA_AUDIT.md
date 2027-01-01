# Runtime data audit

## Bottom line

The five decrypted `runtime.pack` payloads are not hiding an unparsed script or cast-asset payload. The HLSI script image is now structurally and semantically decoded, and all 204 shipped `HABBOCB2` cast packages can be decrypted and inventoried. The important remaining gap is **external/logical furniture coverage and its provenance**, not a failure to decrypt the five pack entries.

Use these distinct states when discussing the data:

- **Decrypted:** bytes have been recovered from their container.
- **Indexed:** metadata names the data or gives counts/hashes.
- **Decoded:** the format and semantics have been parsed and validated.
- **External/unverified:** a logical reference needs a manifest, download, or build-time source that is not present locally.

## Validated runtime data

### HLSI scripts

`tests/unpacked-runtime/scripts.bin` is HLSI v1, 4,631,497 bytes. The native reader is `FUN_141b30b70` and its helpers, not the unrelated Lua chunk reader.

| Section | Decoded contents |
| --- | --- |
| STRINGS | 50,272 UTF-8 strings, 873,499 bytes |
| NUMBERS | 3,641 little-endian IEEE-754 doubles, 29,130 bytes; all finite |
| SCRIPTS | 1,293 scripts in 108 script casts, 22,879 handlers, 161,872 bytes |
| CODE | 3,566,924 bytes of statement/expression AST nodes |

The header declares 1,704,740 nodes. The decoder reaches exactly 1,704,740 nodes, every handler range is contiguous and covered, and the native word-based checksum is `0xd3f4b27c` (computed and stored values match). `tests/hlsi_roundtrip.py` re-encodes every handler and matches all 3,566,924 CODE bytes exactly.

The current image has flags `0`, so it has no DEBUG section. The new parser explicitly rejects DEBUG-bearing images rather than silently misreading them. AST decoding is not a reconstruction of original Lingo source text.

### HCB cast packages

`tests/unpack_cast_bundles.py` uses the already recovered key36 and each package's nonce. It validates the 32-byte envelope, decrypts the `HCH2` + zstd JSON header at offset 32, decrypts raw assets at the absolute payload offset, and requires asset ranges to tile the payload exactly.

- **204 / 204 packages decoded**, with zero failures.
- **110,884 assets**, totaling **147,714,444 payload bytes**.
- **83,348 PNG** and **27,536 raw** asset records.
- Member totals match `cast-index` exactly: **32,380 bitmaps, 2,022 fields, 1,293 scripts**.
- Every indexed sealed-file SHA-256 and byte length matches; every indexed bitmap/field/script count matches.
- Optional extraction was tested on `habbo.hcb`: all 63 assets were written with matching hashes and a valid PNG signature.

The full machine-readable result is `tests/cast-bundle-inventory.json`.

### Other decrypted JSON

The furniture alias, ink, palette, and cast-index JSON payloads were already readable. They should not be reported as absent merely because they are outside `tests/unpacked-runtime` or because related assets live under `client-data` or `resources`.

## Protocol inventory: replace the heuristic

`tests/export_scripts_and_packets.py` skips NUMBERS and searches raw CODE bytes for `0b 3f` and `02 03`. Its 662 names are therefore a heuristic baseline, not a complete or necessarily correct protocol inventory.

`tests/extract_protocol.py` instead decodes the AST, follows `registerCommands` maps (including inline `pairs`), reads `setaProp` name/ID entries, and reads literal or conservatively resolved local send arguments. Unregister maps are not counted as positive registrations.

Current result in `tests/protocol.json`:

- **686 registered names in 737 positive entries**, covering 669 numeric IDs; no dynamic IDs.
- **600 exact `send` names** and 794 names across all send-like wrapper forms.
- All **662 baseline names** are covered without wrapper heuristics: **650 are registered**, and the other **12 have direct decoded `send` sites**.
- **36 registered names are new** versus the baseline; **27 exact-send names are new**.
- **12 baseline names lack a command-map registration**, but every one has a direct decoded `send` site: `ADCLICK`, `BANUSER`, `CREATE_ROOMEVENT`, `EDIT_ROOMEVENT`, `GET_GROUP_DETAILS`, `GET_USER_TAGS`, `POLL_CANCEL`, `RATEFLAT`, `REPORT_UNLAWFUL`, `START_PERFORMANCE`, `USEFURNITURE`, and `VOTE_PERFORMANCE`.
- 207 send-like methods still have dynamic first arguments. Wrapper arguments also include game events and ordinary strings, so 794 is **not** a clean packet count.
- IDs are context-dependent: six names have multiple IDs and 23 IDs are shared by aliases. Do not merge them into one global ID map without connection/context information.

This is a validated static inventory, not a claim that every dynamic protocol path has been resolved.

## Cast index, startup, and furniture provenance

### `startup.hcb`

`movie.json` references cast `bin` as `casts/startup.hcb`, but `cast-index.json` omits it. Decryption shows why this does not lose assets:

```json
{
  "assets": [],
  "bundle": {
    "cast": { "key": "startup" },
    "initialCasts": { "bin": { "members": [] } },
    "members": {
      "palettes": [], "bitmaps": [], "fields": [],
      "scripts": [], "sounds": [], "shapes": []
    }
  }
}
```

Thus the omission is consistent with an intentional empty-cast exclusion. The generator's intent cannot be proven without its source, but there is no missing startup asset to recover. Document the exclusion rather than inventing member counts.

### Logical furniture references and missing source reports

All 4,306 `furniCasts` class records use logical `furniture/...` identities; none is a literal file under `client-data`, and none has a same-named file under `casts`. Only 4 of the 29 parent family names have physical HCBs locally. Native code also contains `--cast-download-base`, on-demand download handling, and unresolved-cast failure paths. Treat these as **logical/on-demand references requiring manifest or download context**, not as 4,306 proven unpack losses.

The following referenced inputs were not found in either the sandbox or the retail tree:

- `independent-diagnostics.json`
- `tools/furni-bundles/furniture-lighting-v1.json`
- `tools/furni-bundles/legacy-cast-order.json`
- `resources/client`
- `all_scripts.bundle.json` and `tools/lingo-script-image.mjs`
- `lingo-src`

These are consistent with build-time/provenance inputs, not inputs needed for the HCB/HLSI decoders above. Their absence does limit independent furniture verification:

- The index embeds all **37** `resolvedLegacyMembers` winners and shadowed fingerprints, but every winner belongs to a non-local logical family, so those winners cannot be fingerprint-checked locally.
- `discardedAliasCount` is **1,266**, but no detailed discarded-alias report is present. Incorrect shadowing or lost mappings therefore remain **unverified**, not confirmed defects.
- `skippedClassCount` is zero and `errorCounts` is empty; those summary values alone do not prove alias correctness.

## Reproduction and tests

Run from `D:\Habbo-Sandbox`:

```bat
python tests\audit_hlsi.py
python tests\hlsi_roundtrip.py
python tests\unpack_cast_bundles.py --output tests\cast-bundle-inventory.json
python tests\extract_protocol.py --baseline SCRIPTS_AND_PACKETS.md --output tests\protocol.json
python -m unittest discover -s tests -p "test_*.py" -v
```

To extract decrypted assets as well as inventory them:

```bat
python tests\unpack_cast_bundles.py --output tests\cast-bundle-inventory.json --extract-dir tests\extracted-casts --include-assets
```

The test suite currently contains 25 tests covering HLSI structure, varint and handler boundaries, checksum failures, unknown tags, full AST round trip, all 204 HCB packages, safe extraction, the AST protocol inventory, numbered client-update selection/diff reports, and desktop-picker history/execution guards.

## Remaining high-value work

1. Obtain the furniture manifest/download context or the build-time `resources/client` and `tools/furni-bundles` inputs, then validate the 4,306 logical records, 37 legacy winners, and 1,266 discarded aliases. Do not repeat the completed HCB/HLSI decryption work.
2. Replace the old raw-pattern packet exporter with the AST-based extractor and classify dynamic sends and connection-specific IDs before calling the protocol inventory complete.
3. If source-level Lingo recovery is required, build a Lingo renderer on top of the validated AST; the binary format itself is no longer the blocker.
4. Add DEBUG-section support only if a flags-1 HLSI image is encountered; the audited image does not need it.


## Audit completed

The decrypted runtime data is substantially more complete than the earlier assessment indicated. I added validated decoders, inventories, round-trip tests, and an audit report.

### HLSI scripts — fully decoded

`tests/unpacked-runtime/scripts.bin` now parses completely:

- 50,272 UTF-8 strings.
- __3,641 numeric constants__, confirmed as little-endian IEEE-754 doubles—not an opaque constant blob.
- 1,293 scripts across 108 script casts.
- 22,879 handlers.
- __1,704,740 AST nodes__, exactly matching the header.
- All 3,566,924 CODE bytes covered by valid handler ranges.
- Checksum matches: `0xd3f4b27c`.
- Every handler re-encodes byte-for-byte to its original CODE slice.

The old packet exporter was skipping the NUMBERS section and searching raw bytes for packet patterns. The new decoder implements the actual statement/expression grammar.

### HCB cast packages — all decrypted and inventoried

All __204 `HABBOCB2` packages__ now decode successfully:

- __110,884 assets__

- __147,714,444 payload bytes__

- 83,348 PNG assets and 27,536 raw assets

- Zero decoding, asset-range, hash, length, or member-count failures

- Member totals match the index exactly:

  - 32,380 bitmaps
  - 2,022 fields
  - 1,293 scripts

The decoder handles the per-bundle nonce, `HCH2` + zstd JSON header, and ChaCha20-encrypted raw payload at its absolute offset. Optional safe extraction is implemented and was verified on all 63 `habbo.hcb` assets, including hashes and PNG signatures. Full extraction was not written to disk during the audit.

### `startup.hcb` discrepancy resolved

`startup.hcb` is referenced by `movie.json` but omitted from `cast-index.json`. Decryption shows it is metadata-only:

- `assets: []`
- Empty `bin.members`
- Zero bitmaps, fields, scripts, sounds, shapes, and palettes
- Zero payload bytes

Therefore, its omission causes __no asset loss__ and is consistent with an intentional empty-cast exclusion. The generator’s exact intent remains unproven without its source.

### Protocol inventory corrected

The old 662-packet list is explicitly marked as a __legacy raw-byte heuristic__.

The AST-derived inventory in `tests/protocol.json` now contains:

- __686 registered names in 737 positive registration entries__
- 669 numeric IDs, with no dynamic IDs
- __600 exact `send` names__
- 794 names across broader send-like wrapper forms, which include non-packet strings and therefore are not a clean packet count

Baseline coverage is strong and does not depend on wrapper heuristics:

- __650 of the 662 baseline names are registered__
- The other __12 all have direct decoded `send` sites__
- 36 registered names and 27 exact-send names are new versus the old baseline

There are still 207 send-like methods with dynamic arguments, and IDs are context-dependent: six names have multiple IDs and 23 IDs are shared by aliases.

### Remaining external/provenance gaps

These are __not proven unpack losses__:

- All 4,306 `furniCasts` records use logical `furniture/...` identities rather than literal local files.
- Only 4 of 29 parent furniture families have physical HCBs locally.
- Native code contains on-demand cast-download and unresolved-cast paths, so these references need manifest/download context.
- All 37 legacy-member winners belong to non-local families, so their fingerprints remain unverified.
- The 1,266 discarded aliases have no detailed report; incorrect shadowing is __unverified__, not a confirmed defect.

The following were absent from both the sandbox and retail tree:

- `independent-diagnostics.json`
- `tools/furni-bundles/*`
- `resources/client`
- `all_scripts.bundle.json`
- `tools/lingo-script-image.mjs`
- `lingo-src`

These appear to be build-time/provenance inputs rather than requirements for the completed HLSI/HCB decoders.

## Files added

- `tests/audit_hlsi.py`
- `tests/hlsi_roundtrip.py`
- `tests/unpack_cast_bundles.py`
- `tests/extract_protocol.py`
- `tests/inspect_ast.py`
- `tests/extract_ast_packets.py`
- `tests/test_audit_hlsi.py`
- `tests/test_cast_bundles.py`
- `tests/test_protocol.py`
- `tests/update_client.py`
- `tests/test_update_client.py`
- `tests/update_client_ui.py`
- `tests/test_update_client_ui.py`
- `tests/hlsi-summary.json`
- `tests/cast-bundle-inventory.json`
- `tests/protocol.json`
- `tests/RUNTIME_DATA_AUDIT.md`

Documentation was also corrected in `AI_CONTEXT_PACK.md`, `README.md`, `ARCHITECTURE.md`, `SCRIPTS_AND_PACKETS.md`, and the legacy exporter.

## Validation

Final clean test run:

```text
Ran 25 tests in 16.574s

OK
```

This includes full HLSI round trip, all 204 HCB packages, safe extraction, boundary/error cases, and the AST protocol inventory.
