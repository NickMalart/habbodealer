// ==UserScript==
// @name         Bobba.me Values Exporter
// @namespace    local.bobba.values.exporter
// @version      2.0.0
// @description  Extract rare names and prices from Bobba values pages and export CSV/JSON locally.
// @match        https://bobba.me/values*
// @match        https://www.bobba.me/values*
// @run-at       document-start
// @grant        none
// @noframes
// ==/UserScript==

(function () {
  'use strict';

  const NAME_KEYS = ['name', 'title', 'itemname', 'rarename', 'furniname', 'productname', 'label'];
  const PRICE_KEYS = ['price', 'formattedprice', 'value', 'cost', 'credits', 'pricecredits', 'costcredits', 'priceamount'];
  const PRICE_TEXT = /(?:[$€£]\s*-?\d[\d.,]*|-?\d[\d.,]*\s*(?:credits?|coins?|usd|eur|gbp|[$€£]))/i;

  function cleanText(value) {
    return value === null || value === undefined ? '' : String(value).replace(/\s+/g, ' ').trim();
  }

  function canonicalKey(value) {
    return cleanText(value).toLowerCase().replace(/[^a-z0-9]/g, '');
  }

  function field(object, names) {
    if (!object || typeof object !== 'object' || Array.isArray(object)) return undefined;
    const entries = Object.entries(object);
    for (const name of names) {
      const found = entries.find(([key, value]) => canonicalKey(key) === name && value !== null && value !== undefined && value !== '');
      if (found) return found[1];
    }
    return undefined;
  }

  function textValue(value) {
    return typeof value === 'string' || typeof value === 'number' ? cleanText(value) : '';
  }

  function normalizeCurrency(value) {
    const currency = cleanText(value);
    const lower = currency.toLowerCase();
    if (currency === '$' || lower === 'usd' || lower === 'dollar' || lower === 'dollars') return 'USD';
    if (currency === '€' || lower === 'eur' || lower === 'euro' || lower === 'euros') return 'EUR';
    if (currency === '£' || lower === 'gbp' || lower === 'pound' || lower === 'pounds') return 'GBP';
    if (/^credits?$/.test(lower)) return 'credits';
    if (/^coins?$/.test(lower)) return 'coins';
    return currency;
  }

  function normalizeNumeric(raw) {
    let value = cleanText(raw).replace(/\s/g, '');
    if (!value) return null;
    if (value.includes(',') && value.includes('.')) {
      value = value.lastIndexOf(',') > value.lastIndexOf('.')
        ? value.replace(/\./g, '').replace(',', '.')
        : value.replace(/,/g, '');
    } else if (value.includes(',')) {
      value = /^-?\d{1,3}(,\d{3})+$/.test(value) ? value.replace(/,/g, '') : value.replace(',', '.');
    } else if (/^-?\d{1,3}(\.\d{3})+$/.test(value)) {
      value = value.replace(/\./g, '');
    }
    const number = Number(value);
    return Number.isFinite(number) ? number : null;
  }

  function parsePrice(value) {
    if (typeof value === 'number') {
      return Number.isFinite(value) ? { raw: String(value), numeric: value, currency: '' } : null;
    }
    if (typeof value !== 'string') return null;
    const raw = cleanText(value);
    if (!raw) return null;

    let match = raw.match(/([$€£])\s*(-?\d[\d.,]*)/);
    let numberText;
    let currencyText;
    if (match) {
      currencyText = match[1];
      numberText = match[2];
    } else {
      match = raw.match(/(-?\d[\d.,]*)(?:\s*([a-zA-Z]{2,20}|[$€£]))?/);
      if (!match) return null;
      numberText = match[1];
      currencyText = match[2] || '';
    }
    const numeric = normalizeNumeric(numberText);
    return numeric === null ? null : { raw, numeric, currency: normalizeCurrency(currencyText) };
  }

  function parsePriceValue(value) {
    if (!value || typeof value !== 'object' || Array.isArray(value)) return parsePrice(value);
    const formatted = field(value, ['formatted', 'formattedprice', 'display', 'label']);
    const amount = field(value, ['amount', 'value', 'price', 'numeric', 'credits']);
    const currency = textValue(field(value, ['currency', 'currencycode', 'unit']));
    const parsed = parsePrice(formatted === undefined ? amount : formatted);
    if (parsed && currency) parsed.currency = normalizeCurrency(currency);
    return parsed;
  }

  function candidateFromObject(object) {
    const nested = field(object, ['item', 'rare', 'furni', 'product']);
    const name = textValue(field(object, NAME_KEYS)) || textValue(field(nested, NAME_KEYS));
    const rawPrice = field(object, PRICE_KEYS);
    const price = parsePriceValue(rawPrice === undefined ? field(nested, PRICE_KEYS) : rawPrice);
    if (!name || name.length > 200 || !price || /^(name|title|price|value)$/i.test(name)) return null;
    return {
      name,
      price: price.raw,
      numericValue: price.numeric,
      currency: price.currency,
      url: textValue(field(object, ['url', 'link', 'href', 'slug'])) || textValue(field(nested, ['url', 'link', 'href', 'slug']))
    };
  }

  function liveRareCandidate(rare) {
    if (!rare || typeof rare !== 'object') return null;
    const name = cleanText(rare.name);
    const rawAverage = rare.avg;
    if (!name || rawAverage === null || rawAverage === undefined || rawAverage === '') return null;
    if (typeof rawAverage !== 'number' && typeof rawAverage !== 'string') return null;
    const average = Number(rawAverage);
    if (!Number.isFinite(average)) return null;
    return {
      id: rare.id === undefined ? '' : rare.id,
      name,
      price: `${average} Habloons`,
      numericValue: average,
      currency: 'Habloons',
      url: textValue(rare.href),
      category: textValue(rare.catName) || textValue(rare.cat),
      subcategory: textValue(rare.subName) || textValue(rare.sub),
      releaseValue: textValue(rare.rel)
    };
  }

  function candidatesFromLiveRaresPayload(payload) {
    try {
      const data = typeof payload === 'string' ? JSON.parse(payload) : payload;
      const rares = Array.isArray(data) ? data : data && data.rares;
      if (!Array.isArray(rares)) return [];
      return rares.map(liveRareCandidate).filter(Boolean);
    } catch { return []; }
  }

  function createExtractor(baseUrl) {
    const items = new Map();

    function addItem(candidate, source) {
      if (!candidate) return false;
      const name = cleanText(candidate.name);
      const parsed = parsePriceValue(candidate.price);
      if (!name || name.length > 200 || !parsed) return false;
      let url = cleanText(candidate.url);
      if (url) {
        try {
          const parsedUrl = new URL(url, baseUrl);
          url = /^https?:$/.test(parsedUrl.protocol) ? parsedUrl.href : '';
        } catch { url = ''; }
      }
      const item = {
        name,
        price: parsed.raw,
        numericValue: candidate.numericValue === undefined ? parsed.numeric : candidate.numericValue,
        currency: normalizeCurrency(candidate.currency) || parsed.currency,
        url,
        source: cleanText(source) || 'dom'
      };
      if (candidate.id !== undefined) item.id = candidate.id;
      if (candidate.category) item.category = cleanText(candidate.category);
      if (candidate.subcategory) item.subcategory = cleanText(candidate.subcategory);
      if (candidate.releaseValue) item.releaseValue = cleanText(candidate.releaseValue);
      const key = [name.toLowerCase(), item.price.toLowerCase(), item.currency.toLowerCase(), url].join('|');
      if (items.has(key)) return false;
      items.set(key, item);
      return true;
    }

    function processPayload(payload, source) {
      if (typeof payload === 'string') {
        try { payload = JSON.parse(payload); } catch { return 0; }
      }
      if (!payload || typeof payload !== 'object') return 0;
      let added = 0;
      let visitedNodes = 0;
      const seen = new WeakSet();

      function walk(value) {
        if (!value || typeof value !== 'object' || seen.has(value) || visitedNodes >= 50000) return;
        seen.add(value);
        visitedNodes += 1;
        if (!Array.isArray(value) && addItem(candidateFromObject(value), source)) added += 1;
        for (const child of Object.values(value)) walk(child);
      }

      walk(payload);
      return added;
    }

    function getItems() {
      return Array.from(items.values()).sort((a, b) =>
        a.name.localeCompare(b.name) || (a.numericValue || 0) - (b.numericValue || 0));
    }

    return { addItem, processPayload, getItems, size: () => items.size, clear: () => items.clear() };
  }

  function csvCell(value) {
    let text = value === null || value === undefined ? '' : String(value);
    if (/^\s*[=+\-@]/.test(text)) text = `'${text}`;
    return `"${text.replace(/"/g, '""')}"`;
  }

  function toCsv(items) {
    const extended = items.some(item => item.id !== undefined || item.category || item.subcategory || item.releaseValue);
    const rows = [extended
      ? ['Name', 'Price', 'NumericValue', 'Currency', 'ReleaseValue', 'Category', 'Subcategory', 'ID', 'URL', 'Source']
      : ['Name', 'Price', 'NumericValue', 'Currency', 'URL', 'Source']];
    for (const item of items) {
      rows.push(extended
        ? [item.name, item.price, item.numericValue, item.currency, item.releaseValue, item.category, item.subcategory, item.id, item.url, item.source]
        : [item.name, item.price, item.numericValue, item.currency, item.url, item.source]);
    }
    return rows.map(row => row.map(csvCell).join(',')).join('\r\n');
  }

  function buildValuesPageUrl(baseUrl, page) {
    const url = new URL(baseUrl);
    const pageNumber = Math.max(1, Number.parseInt(page, 10) || 1);
    url.searchParams.set('valued', '1');
    if (pageNumber === 1) url.searchParams.delete('page');
    else url.searchParams.set('page', String(pageNumber));
    url.hash = '';
    return url.href;
  }

  function pageNumberFromUrl(value) {
    try {
      const page = Number.parseInt(new URL(value).searchParams.get('page'), 10);
      return Number.isFinite(page) && page > 0 ? page : 1;
    } catch { return 1; }
  }

  function paginationFromText(value) {
    const match = cleanText(value).match(/\bPage\s+(\d+)\s+of\s+(\d+)\b/i);
    if (!match) return null;
    return { currentPage: Number(match[1]), totalPages: Number(match[2]) };
  }

  const exportedForTests = {
    cleanText, normalizeNumeric, parsePrice, createExtractor, toCsv,
    liveRareCandidate, candidatesFromLiveRaresPayload,
    buildValuesPageUrl, pageNumberFromUrl, paginationFromText
  };
  if (typeof module !== 'undefined' && module.exports) module.exports = exportedForTests;
  if (typeof window === 'undefined' || typeof document === 'undefined') return;

  const GLOBAL_KEY = '__bobbaValuesExporterLoaded';
  if (window[GLOBAL_KEY]) return;
  window[GLOBAL_KEY] = true;

  const extractor = createExtractor(location.href);
  let statusElement;
  let capturedResponses = 0;
  let busy = false;

  function updateStatus(message) {
    if (!statusElement) return;
    statusElement.textContent = message || `${extractor.size()} items • ${capturedResponses} API responses`;
  }

  function sameOrigin(url) {
    try {
      const parsed = new URL(url, location.href);
      return parsed.origin === location.origin && /^https?:$/.test(parsed.protocol);
    } catch { return false; }
  }

  function shouldCapture(url, contentType) {
    return sameOrigin(url) && (/json|text/i.test(contentType) || /api|values?|rares?|prices?|items?|furni|catalog/i.test(url));
  }

  function captureText(text, url) {
    if (typeof text !== 'string' || text.length > 20000000) return;
    const trimmed = text.trim();
    if (!trimmed.startsWith('{') && !trimmed.startsWith('[')) return;
    try {
      const added = extractor.processPayload(JSON.parse(trimmed), `api: ${url}`);
      if (added) capturedResponses += 1;
      updateStatus();
    } catch { /* Ignore non-JSON and malformed responses. */ }
  }

  function hookNetwork() {
    if (window.fetch && !window.fetch.__bobbaValuesHooked) {
      const originalFetch = window.fetch;
      const hookedFetch = async function (...args) {
        const response = await originalFetch.apply(this, args);
        try {
          const request = args[0];
          const url = response.url || (typeof request === 'string' ? request : request && request.url) || location.href;
          const contentType = response.headers.get('content-type') || '';
          if (shouldCapture(url, contentType)) {
            response.clone().text().then(text => captureText(text, url)).catch(() => {});
          }
        } catch { /* Never interfere with the page's request. */ }
        return response;
      };
      hookedFetch.__bobbaValuesHooked = true;
      window.fetch = hookedFetch;
    }

    const originalOpen = XMLHttpRequest.prototype.open;
    if (!originalOpen.__bobbaValuesHooked) {
      const hookedOpen = function (method, url, ...rest) {
        this.addEventListener('load', function () {
          try {
            const requestUrl = this.responseURL || url || location.href;
            const contentType = this.getResponseHeader('content-type') || '';
            if (!shouldCapture(requestUrl, contentType)) return;
            if (this.responseType === 'json') {
              const added = extractor.processPayload(this.response, `api: ${requestUrl}`);
              if (added) capturedResponses += 1;
              updateStatus();
            } else if (!this.responseType || this.responseType === 'text') {
              captureText(this.responseText, requestUrl);
            }
          } catch { /* Ignore unreadable or non-JSON responses. */ }
        });
        return originalOpen.call(this, method, url, ...rest);
      };
      hookedOpen.__bobbaValuesHooked = true;
      XMLHttpRequest.prototype.open = hookedOpen;
    }
  }

  function elementText(element) {
    return element ? cleanText(element.getAttribute('content') || element.getAttribute('data-value') || element.textContent) : '';
  }

  function scanLiveRares(root, source) {
    const script = root.querySelector('script#live-rares[type="application/json"]');
    if (!script) return null;
    const candidates = candidatesFromLiveRaresPayload(script.textContent);
    for (const candidate of candidates) extractor.addItem(candidate, source);
    return candidates.length;
  }

  function scanDom(root = document, source = 'dom') {
    const liveCount = scanLiveRares(root, source);
    if (liveCount !== null) {
      if (root === document) updateStatus();
      return liveCount;
    }
    const selector = [
      'tr', 'li', 'article', '[data-name]', '[data-price]', '[itemtype*="Product" i]',
      '[class*="card" i]', '[class*="item" i]', '[class*="rare" i]', '[class*="value" i]'
    ].join(',');
    const nameSelector = '[data-name], [itemprop="name"], [class*="name" i], [class*="title" i], h2, h3, h4, h5, strong';
    const priceSelector = '[data-price], [itemprop="price"], [class*="price" i], [class*="cost" i], [class*="credits" i], [class*="value" i]';
    let found = 0;

    for (const element of root.querySelectorAll(selector)) {
      if (element.closest('script, style, noscript')) continue;
      const nameElement = element.querySelector(nameSelector);
      let name = element.getAttribute('data-name') || elementText(nameElement);
      if (!name) {
        const image = element.querySelector('img[alt]');
        name = image ? image.getAttribute('alt') : '';
      }
      if (!name && element.tagName === 'TR') {
        const firstCell = element.querySelector('th, td');
        name = elementText(firstCell);
      }

      const priceElement = element.querySelector(priceSelector);
      let price = element.getAttribute('data-price') || elementText(priceElement);
      if (!price && element.tagName === 'TR') {
        const cells = Array.from(element.querySelectorAll('td'));
        for (let index = cells.length - 1; index >= 0; index -= 1) {
          const cellPrice = parsePrice(elementText(cells[index]));
          if (cellPrice) { price = cellPrice.raw; break; }
        }
      }
      if (!price) {
        const match = cleanText(element.textContent).match(PRICE_TEXT);
        price = match ? match[0] : '';
      }
      if (!name || !price || name.length > 200) continue;

      const link = element.querySelector('a[href]') || element.closest('a[href]');
      extractor.addItem({ name, price, url: link ? link.getAttribute('href') : '' }, source);
      found += 1;
    }
    if (root === document) updateStatus();
    return found;
  }

  const sleep = milliseconds => new Promise(resolve => setTimeout(resolve, milliseconds));

  async function loadAll() {
    if (busy) return;
    busy = true;
    updateStatus('Loading all items…');
    let previousHeight = 0;
    let stablePasses = 0;
    try {
      for (let pass = 0; pass < 40; pass += 1) {
        const moreButton = Array.from(document.querySelectorAll('button, a, [role="button"]')).find(element =>
          /load more|show more|view more|see more/i.test(cleanText(element.textContent)) &&
          !element.disabled && element.getAttribute('aria-disabled') !== 'true' && element.offsetParent !== null);
        if (moreButton) moreButton.click();
        else window.scrollTo(0, document.documentElement.scrollHeight);
        await sleep(700);
        scanDom();
        const height = document.documentElement.scrollHeight;
        stablePasses = !moreButton && height === previousHeight ? stablePasses + 1 : 0;
        previousHeight = height;
        if (stablePasses >= 3) break;
      }
    } finally {
      window.scrollTo(0, 0);
      scanDom();
      busy = false;
      updateStatus();
    }
  }

  function findNextControl(root) {
    return Array.from(root.querySelectorAll('a, button, [role="button"]')).find(element => {
      const label = cleanText([
        element.getAttribute('aria-label'), element.getAttribute('rel'),
        element.getAttribute('title'), element.textContent
      ].filter(Boolean).join(' '));
      const className = typeof element.className === 'string' ? element.className : '';
      const disabled = element.disabled || element.getAttribute('aria-disabled') === 'true' || /(?:^|\s)disabled(?:\s|$)/i.test(className);
      return !disabled && (/\bnext\b/i.test(label) || /[»›]/.test(label));
    }) || null;
  }

  async function fetchValuesPage(page) {
    const url = buildValuesPageUrl(location.href, page);
    const response = await fetch(url, { credentials: 'same-origin' });
    if (!response.ok) throw new Error(`page ${page} returned HTTP ${response.status}`);
    const html = await response.text();
    const doc = new DOMParser().parseFromString(html, 'text/html');
    return { doc, url };
  }

  async function loadAllPages() {
    if (busy) {
      updateStatus('Another loading operation is already running.');
      return;
    }
    busy = true;
    extractor.clear();

    // Bobba embeds the complete dataset; its grid and pager are only client-side views.
    const embeddedCount = scanLiveRares(document, 'live-rares JSON');
    if (embeddedCount !== null) {
      busy = false;
      if (!embeddedCount) {
        updateStatus('No valued rares (numeric avg) were found in the embedded dataset.');
        return;
      }
      const items = extractor.getItems();
      download(`\ufeff${toCsv(items)}`, 'text/csv;charset=utf-8', 'csv');
      updateStatus(`Done: ${items.length} valued rares from the full embedded dataset (all pages). CSV downloaded.`);
      return;
    }

    let requestedPage = 1;
    let pagesRead = 0;
    let totalPages = null;
    let completed = false;
    let stopReason = '';
    const visitedPages = new Set();

    try {
      while (requestedPage <= 100) {
        updateStatus(`Reading page ${requestedPage}…`);
        const { doc, url } = await fetchValuesPage(requestedPage);
        const pageText = doc.body ? doc.body.textContent : doc.documentElement.textContent;
        const pageInfo = paginationFromText(pageText);
        const actualPage = pageInfo && pageInfo.currentPage > 0 ? pageInfo.currentPage : requestedPage;
        if (pageInfo && pageInfo.totalPages > 0) totalPages = pageInfo.totalPages;

        // Bobba can return the last page again when asked for a page past the end.
        if (visitedPages.has(actualPage)) {
          stopReason = 'last page repeated';
          break;
        }
        visitedPages.add(actualPage);

        const found = scanDom(doc, `dom: page ${actualPage}`);
        if (!found) throw new Error(`no priced items were recognized on page ${actualPage}; nothing was exported`);
        pagesRead += 1;
        updateStatus(`Page ${actualPage}${totalPages ? `/${totalPages}` : ''}: ${found} matches • ${extractor.size()} unique items`);

        if (totalPages && actualPage >= totalPages) {
          stopReason = 'reached last page';
          break;
        }

        const nextControl = findNextControl(doc);
        let linkedPage = null;
        if (nextControl) {
          const href = nextControl.getAttribute('href');
          if (href && !/^\s*javascript:/i.test(href)) {
            try {
              const nextUrl = new URL(href, url);
              if (nextUrl.origin === location.origin) linkedPage = pageNumberFromUrl(nextUrl.href);
            } catch { /* Use the sequential page number below. */ }
          }
        }

        if (linkedPage !== null && (linkedPage <= actualPage || visitedPages.has(linkedPage))) {
          stopReason = 'next page repeated';
          break;
        }
        if (!nextControl && !totalPages) {
          stopReason = 'no next page';
          break;
        }

        const nextPage = linkedPage || actualPage + 1;
        if (nextPage <= actualPage || visitedPages.has(nextPage)) {
          stopReason = 'no new next page';
          break;
        }
        requestedPage = nextPage;
        await sleep(200);
      }
      if (requestedPage > 100) throw new Error('100-page safety limit reached; nothing was exported');
      completed = true;
    } catch (error) {
      updateStatus(`Pagination stopped: ${error.message}`);
    } finally {
      busy = false;
    }

    if (!completed) return;
    const items = extractor.getItems();
    if (!items.length) {
      updateStatus(`Finished ${pagesRead} pages, but no priced items were found.`);
      return;
    }
    download(`\ufeff${toCsv(items)}`, 'text/csv;charset=utf-8', 'csv');
    updateStatus(`Done: ${items.length} items from ${pagesRead} pages (${stopReason}). CSV downloaded.`);
  }

  function download(content, type, extension) {
    const blob = new Blob([content], { type });
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement('a');
    anchor.href = url;
    anchor.download = `bobba-values-${new Date().toISOString().slice(0, 10)}.${extension}`;
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  function currentItems() {
    scanDom();
    return extractor.getItems();
  }

  function exportCsv() {
    const items = currentItems();
    if (!items.length) {
      updateStatus('No items found. Try Load all, then see README troubleshooting.');
      return;
    }
    download(`\ufeff${toCsv(items)}`, 'text/csv;charset=utf-8', 'csv');
    updateStatus(`Exported ${items.length} items to CSV.`);
  }

  function exportJson() {
    const items = currentItems();
    if (!items.length) {
      updateStatus('No items found. Try Load all, then see README troubleshooting.');
      return;
    }
    const payload = JSON.stringify({ exportedAt: new Date().toISOString(), itemCount: items.length, items }, null, 2);
    download(payload, 'application/json;charset=utf-8', 'json');
    updateStatus(`Exported ${items.length} items to JSON.`);
  }

  function makeButton(label, onClick) {
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = label;
    button.style.cssText = 'margin:2px;padding:6px 8px;cursor:pointer;border:0;border-radius:4px;background:#7c3aed;color:white;font:12px sans-serif;';
    button.addEventListener('click', onClick);
    return button;
  }

  function initializeInterface() {
    if (statusElement || !document.body) return;
    const panel = document.createElement('div');
    panel.style.cssText = 'position:fixed;right:12px;bottom:12px;z-index:2147483647;width:250px;padding:10px;background:#111827;color:white;border:1px solid #7c3aed;border-radius:8px;box-shadow:0 4px 20px #0008;font:12px sans-serif;';

    const title = document.createElement('strong');
    title.textContent = 'Bobba Values Exporter';
    title.style.cssText = 'display:block;margin-bottom:6px;font-size:14px;';
    statusElement = document.createElement('div');
    statusElement.style.cssText = 'margin:6px 0;line-height:1.4;';
    const note = document.createElement('div');
    note.textContent = 'Data stays in this browser.';
    note.style.cssText = 'margin-top:6px;color:#d1d5db;';

    panel.appendChild(title);
    panel.appendChild(makeButton('All pages → CSV', loadAllPages));
    panel.appendChild(makeButton('Load this page', loadAll));
    panel.appendChild(makeButton('Export CSV', exportCsv));
    panel.appendChild(makeButton('Export JSON', exportJson));
    panel.appendChild(statusElement);
    panel.appendChild(note);
    document.body.appendChild(panel);

    scanDom();
    updateStatus();
  }

  hookNetwork();
  window.bobbaValuesExporter = Object.freeze({
    loadAll,
    loadAllPages,
    scanDom,
    exportCsv,
    exportJson,
    getItems: () => extractor.getItems()
  });

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initializeInterface, { once: true });
  } else {
    initializeInterface();
  }
  document.addEventListener('keydown', event => {
    if (event.altKey && event.key.toLowerCase() === 'v') exportCsv();
  });
})();
