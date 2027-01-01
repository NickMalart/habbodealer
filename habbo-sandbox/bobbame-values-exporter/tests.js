'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const {
  normalizeNumeric,
  parsePrice,
  createExtractor,
  toCsv,
  buildValuesPageUrl,
  pageNumberFromUrl,
  paginationFromText,
  candidatesFromLiveRaresPayload
} = require('./bobba-values-exporter.user.js');

test('normalizes common price number formats', () => {
  assert.equal(normalizeNumeric('1,250'), 1250);
  assert.equal(normalizeNumeric('1.250'), 1250);
  assert.equal(normalizeNumeric('1,250.50'), 1250.5);
  assert.equal(normalizeNumeric('1.250,50'), 1250.5);
  assert.equal(normalizeNumeric('19.99'), 19.99);
  assert.equal(normalizeNumeric('not-a-number'), null);
});

test('parses raw prices and currencies', () => {
  assert.deepEqual(parsePrice('1,250 credits'), {
    raw: '1,250 credits', numeric: 1250, currency: 'credits'
  });
  assert.deepEqual(parsePrice('$19.99'), {
    raw: '$19.99', numeric: 19.99, currency: 'USD'
  });
  assert.deepEqual(parsePrice('20 EUR'), {
    raw: '20 EUR', numeric: 20, currency: 'EUR'
  });
  assert.deepEqual(parsePrice(75), {
    raw: '75', numeric: 75, currency: ''
  });
  assert.equal(parsePrice('No price'), null);
});

test('extracts nested API items and deduplicates repeated responses', () => {
  const extractor = createExtractor('https://bobba.me/values');
  const payload = {
    data: [
      {
        item: { name: 'Rare Chair', url: '/rares/chair' },
        price: { amount: 1250, currency: 'credits' }
      },
      {
        title: 'Rare "Lamp", Large',
        formatted_price: '$19.99',
        link: 'https://bobba.me/rares/lamp'
      },
      { name: 'Missing price' },
      { price: 100 }
    ]
  };

  assert.equal(extractor.processPayload(payload, 'api: test'), 2);
  assert.equal(extractor.processPayload(JSON.stringify(payload), 'api: repeat'), 0);
  assert.equal(extractor.size(), 2);

  const items = extractor.getItems();
  const chair = items.find(item => item.name === 'Rare Chair');
  const lamp = items.find(item => item.name === 'Rare "Lamp", Large');
  assert.equal(chair.numericValue, 1250);
  assert.equal(chair.currency, 'credits');
  assert.equal(chair.url, 'https://bobba.me/rares/chair');
  assert.equal(lamp.numericValue, 19.99);
  assert.equal(lamp.currency, 'USD');
});

test('supports direct DOM-style candidates', () => {
  const extractor = createExtractor('https://bobba.me/values');
  assert.equal(extractor.addItem({
    name: '  Rare   Throne  ', price: '2500', currency: 'credits', url: '/rares/throne'
  }, 'dom'), true);
  assert.equal(extractor.addItem({ name: 'No price' }, 'dom'), false);
  assert.deepEqual(extractor.getItems()[0], {
    name: 'Rare Throne',
    price: '2500',
    numericValue: 2500,
    currency: 'credits',
    url: 'https://bobba.me/rares/throne',
    source: 'dom'
  });
});

test('creates Excel-compatible CSV and neutralizes formula injection', () => {
  const csv = toCsv([
    {
      name: '=HYPERLINK("bad")', price: '1,200 credits', numericValue: 1200,
      currency: 'credits', url: '', source: 'dom'
    },
    {
      name: 'Rare, "Lamp"', price: '$20', numericValue: 20,
      currency: 'USD', url: 'https://bobba.me/rares/lamp', source: 'api: test'
    }
  ]);
  const lines = csv.split('\r\n');
  assert.equal(lines[0], '"Name","Price","NumericValue","Currency","URL","Source"');
  assert.ok(lines[1].startsWith("\"'=HYPERLINK"));
  assert.ok(csv.includes('"Rare, ""Lamp"""'));
  assert.ok(csv.includes('"1,200 credits"'));
});

test('builds page-one and numbered filtered values URLs', () => {
  const current = 'https://bobba.me/values?valued=1&page=10';
  assert.equal(buildValuesPageUrl(current, 1), 'https://bobba.me/values?valued=1');
  assert.equal(buildValuesPageUrl(current, 2), 'https://bobba.me/values?valued=1&page=2');
  assert.equal(buildValuesPageUrl(current, 10), 'https://bobba.me/values?valued=1&page=10');
});

test('reads page numbers with missing or invalid page parameters defaulting to one', () => {
  assert.equal(pageNumberFromUrl('https://bobba.me/values?valued=1'), 1);
  assert.equal(pageNumberFromUrl('https://bobba.me/values?valued=1&page=10'), 10);
  assert.equal(pageNumberFromUrl('https://bobba.me/values?page=0'), 1);
  assert.equal(pageNumberFromUrl('not a URL'), 1);
});

test('reads Page X of Y pagination text', () => {
  assert.deepEqual(paginationFromText('Prev 1 2 3 Next Page 1 of 10'), {
    currentPage: 1, totalPages: 10
  });
  assert.deepEqual(paginationFromText('Page 10 of 10'), {
    currentPage: 10, totalPages: 10
  });
  assert.equal(paginationFromText('No pagination here'), null);
});

test('extracts exact Bobba live-rares names and Habloons values', () => {
  const payload = {
    rares: [
      { id: 1079, name: 'Frostfire Dragon', href: 'rare?id=1079', catName: 'Catalogue Rares', avg: 120, rel: '75c' },
      { id: 1078, name: 'Gold Christmas Tree', avg: null, rel: 'N/A' },
      {
        id: 1066, name: 'Frozen Hammock', href: 'rare?id=1066', catName: 'NPC',
        subName: 'Chill Bill', avg: 185, rel: '50c + 75 Pristine Snowflake'
      },
      { id: 1072, name: 'Doomsmere Gnome', avg: null, rel: '40c' }
    ]
  };
  const candidates = candidatesFromLiveRaresPayload(JSON.stringify(payload));
  assert.equal(candidates.length, 2);
  assert.deepEqual(candidates[0], {
    id: 1079,
    name: 'Frostfire Dragon',
    price: '120 Habloons',
    numericValue: 120,
    currency: 'Habloons',
    url: 'rare?id=1079',
    category: 'Catalogue Rares',
    subcategory: '',
    releaseValue: '75c'
  });
  assert.equal(candidates[1].releaseValue, '50c + 75 Pristine Snowflake');

  const extractor = createExtractor('https://bobba.me/values?valued=1');
  for (const candidate of candidates) extractor.addItem(candidate, 'live-rares JSON');
  const items = extractor.getItems();
  assert.equal(items.length, 2);
  const frostfire = items.find(item => item.name === 'Frostfire Dragon');
  assert.equal(frostfire.url, 'https://bobba.me/rare?id=1079');
  assert.equal(frostfire.category, 'Catalogue Rares');
  assert.equal(frostfire.numericValue, 120);
  assert.equal(items.some(item => item.name === 'Gold Christmas Tree'), false);
  assert.equal(items.some(item => item.name === 'Doomsmere Gnome'), false);
  extractor.clear();
  assert.equal(extractor.size(), 0);
});

test('live-rares CSV keeps current values and release data separate', () => {
  const extractor = createExtractor('https://bobba.me/values?valued=1');
  const candidates = candidatesFromLiveRaresPayload({
    rares: [
      { id: 1079, name: 'Frostfire Dragon', href: 'rare?id=1079', catName: 'Catalogue Rares', avg: 120, rel: '75c' },
      { id: 1078, name: 'Gold Christmas Tree', avg: null, rel: 'N/A' }
    ]
  });
  for (const candidate of candidates) extractor.addItem(candidate, 'live-rares JSON');
  const csv = toCsv(extractor.getItems());
  const lines = csv.split('\r\n');
  assert.equal(lines[0], '"Name","Price","NumericValue","Currency","ReleaseValue","Category","Subcategory","ID","URL","Source"');
  assert.ok(csv.includes('"Frostfire Dragon","120 Habloons","120","Habloons","75c","Catalogue Rares"'));
  assert.equal(csv.includes('Gold Christmas Tree'), false);
});

test('invalid live-rares payloads produce no candidates', () => {
  assert.deepEqual(candidatesFromLiveRaresPayload('{bad json'), []);
  assert.deepEqual(candidatesFromLiveRaresPayload({ rares: null }), []);
});
