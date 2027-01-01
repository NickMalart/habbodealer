# Bobba.me Values Exporter

A standalone Tampermonkey script that reads Bobba's embedded `#live-rares` dataset on `https://bobba.me/values?valued=1` and downloads every rare with a numeric `avg` value as CSV or JSON. It uses the exact `name`, `avg`, `rel`, category, and URL fields; generic DOM/API extraction is only a fallback. No libraries or external services are required by the script.

## Install and run

1. Install the [Tampermonkey](https://www.tampermonkey.net/) browser extension for Chrome, Edge, or Firefox.
2. Open `bobba-values-exporter.user.js` in a text editor and copy its entire contents.
3. In Tampermonkey, choose **Create a new script**, delete the template, paste the copied code, and save with **Ctrl+S**.
4. Open **`https://bobba.me/values?valued=1`** in that browser so only entries with values are shown. If it was already open, reload it so the script can attach before the page loads. Complete any login or human verification yourself; the script does not bypass protection. The script's `values*` URL match includes this query string.
5. Use the **Bobba Values Exporter** panel at the bottom-right:
   - Click **All pages → CSV**. No page requests are needed: the HTML already contains the full dataset used by Bobba's client-side grid and pager. The script reads that dataset directly and downloads every valued rare.
   - Wait for the status to say **Done**. The combined CSV downloads automatically. Click **Export JSON** afterward if you also want JSON containing the same items.
   - **Load this page** is only for the generic infinite-scroll fallback and is not needed for Bobba's current numbered pager.
   - **Export CSV** exports the currently collected items without starting a new run. **Alt+V** does the same.

The primary parser reads `script#live-rares[type="application/json"]`. It includes only rares whose `avg` is numeric; entries with `avg: null` are excluded even when `rel` contains text. `avg` is exported as the current value in **Habloons**, while `rel` is preserved separately as `ReleaseValue` so the two are not confused.

If the embedded dataset is absent, a generic pagination fallback reads `Page X of Y` and Next controls, stops on the last/repeated page, and has a 100-page safety limit. It aborts on HTTP errors or unrecognized items rather than knowingly exporting an incomplete file.

For the exact Bobba dataset, CSV columns are `Name`, `Price`, `NumericValue`, `Currency`, `ReleaseValue`, `Category`, `Subcategory`, `ID`, `URL`, and `Source`. The generic fallback uses `Name`, `Price`, `NumericValue`, `Currency`, `URL`, and `Source`.

## Privacy and scope

- The script runs only on the Bobba values URLs listed in its metadata.
- It reads same-origin `fetch`/XHR responses and the rendered DOM on that page.
- It makes no external requests and sends no captured data anywhere. Downloads are generated locally.
- Do not share full page HTML, HAR files, cookies, authorization headers, or other credentials when asking for help. Bobba pages can contain a `bb-user` script with account and CSRF/session data. Share only the `#live-rares` JSON when requesting parser help.

## Troubleshooting

If the counter stays at zero:

1. Confirm the Tampermonkey script is enabled and reload the values page.
2. Open DevTools Console and run:
   ```js
   ({
     embeddedDatasetPresent: Boolean(document.querySelector('#live-rares')),
     collectedItems: bobbaValuesExporter.getItems().length,
     sample: bobbaValuesExporter.getItems().slice(0, 3)
   })
   ```
3. If it still finds nothing, copy only the contents of `#live-rares` for parser tuning. **Do not share the full HTML**, because it can contain `bb-user` account/CSRF session data.

## Limitation

Direct requests to Bobba returned HTTP 403 during development, but the supplied page HTML established the current `#live-rares` schema. The primary parser is exact for that schema; the generic DOM/API fallback remains heuristic. Verify exported rows against the page.

Number parsing treats separators such as `1,250` and `1.250` as thousands separators. The untouched price is always retained in the `Price` column.

## Local tests

Requires Node.js; no packages need to be installed.

```sh
npm test
```

Or run `node --test tests.js` directly.
