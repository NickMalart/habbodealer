# Client update picker

## Recommended: browse for the new client

Double-click **`D:\Habbo-Sandbox\client-versions\RUN UPDATE.cmd`**, or run `update-client.cmd` with no arguments from the workspace root.

1. Click **Browse...** and select the new client folder. You can navigate anywhere on the computer; no copying or numbered folder is needed.
2. The folder must contain `runtime.pack`, `habbo_client.exe` or `habbo_client_dev.exe`, and `client-data` with `cast-index.json`, `movie.json`, and `casts\*.hcb`. One nested client folder is also accepted.
3. Click **Run update**. Keep the window open while decryption and validation run.
4. When finished, click **Open report** or open `results\client-updates\<old>-to-<new>\UPDATE-REPORT.md`.

The first comparison uses the existing `clients\Studio` as `001`. After a **passing** run, the UI remembers the selected folder in `results\client-updates\ui-state.json` and automatically uses it as the previous client next time. Version labels (`002`, `003`, etc.) are assigned automatically. Failed runs do not advance the baseline.

If the remembered previous folder was moved or deleted, restore it before running again. To reset the picker to Studio `001`, close the UI and delete only `results\client-updates\ui-state.json`; this does not delete reports.

`PASS` means the known HLSI, round-trip, cast, and index checks passed. Dynamic sends and unexpected unindexed casts remain warnings. Packet IDs can be context-dependent, so review ID changes before changing G-Earth or extensions.

## Optional numbered command-line workflow

The older folder-based method remains available for scripting:

```bat
update-client.cmd 003
update-client.cmd 002 003
```

In that mode, `001` defaults to `clients\Studio`, and other versions are read from numbered folders under `client-versions`. Running `update-client.cmd` with no arguments now opens the UI instead.

## If a new EXE layout needs configuration

The current keyring offset is used by default. If decryption fails because Habbo moved the keyring or renamed the EXE, place `client.json` in the selected client folder (next to `runtime.pack`, or at the selected outer folder root for a nested client):

```json
{
  "executable": "habbo_client.exe",
  "key36Offset": "0x02690F20"
}
```

Replace the example offset with the recovered offset for that EXE. `client.json.example` is provided as a template. The updater cannot infer a genuinely new keyring offset or a new pack format; those cases still need the normal reverse-engineering step. Do not repeatedly try random offsets.
