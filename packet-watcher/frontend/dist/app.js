"use strict";

// Global crash / unhandled error reporter -> logs to packet_watcher_crash.log + pops up Windows error box.
let lastReportedJsErrAt = 0;
function reportJsCrash(source, detail) {
  const now = Date.now();
  if (now - lastReportedJsErrAt < 8000) return;
  lastReportedJsErrAt = now;
  const text = String(detail || "Unknown frontend error");
  try {
    const api = window.go && window.go.main && window.go.main.App;
    if (api && api.ReportFrontendError) {
      api.ReportFrontendError(source, text);
      return;
    }
  } catch (_) { }
  try { alert(`Packet Watcher UI Error (${source}):\n\n${text}`); } catch (_) { }
}
window.addEventListener("error", ev => {
  const loc = ev.filename ? `${ev.filename}:${ev.lineno}:${ev.colno}` : "";
  const stack = ev.error && ev.error.stack ? `\n${ev.error.stack}` : "";
  reportJsCrash("window.error", `${ev.message || "Error"} ${loc}${stack}`);
});
window.addEventListener("unhandledrejection", ev => {
  const r = ev.reason;
  const msg = r && r.stack ? r.stack : String(r);
  reportJsCrash("unhandledrejection", msg);
});

const state = {
  view: "packets",
  packets: [],
  lastID: 0,
  status: {},
  selectedID: null,
  details: null,
  loading: false,
  generation: 0,
  room: { users: [], userCount: 0, chatFeed: [], trade: { status: "No active trade", offers: [] } },
  tour: { rooms: [], totalCount: 0, selectedCount: 0, running: false, statusText: "" },
  suite: {
    currencies: {},
    inventory: [],
    invTotal: 0,
    roomFurni: [],
    diceCount: 0,
    moderation: { bannedUsers: [], watchlist: [], alerts: [] },
    market: [],
    marketFlips: [],
    currentRoom: { id: 0, name: "", owner: "" },
    messenger: []
  },
  selectedUserChatID: null,
  selectedFlipKey: null,
  lastAutoRemovedSeq: 0,
  tradeQtyByKey: {},
  lastTradeHandSig: "",
  bobbaValues: [],
  bobbaValuesUpdated: "",
  bobbaValuesScanning: false,
  bobbaValuesBusyText: "",
  bobbaValuesError: "",
  stallFinder: { items: [], currentRoomCount: 0, totalCount: 0, currentRoomName: "", results: {}, lookupSeq: 0 },
  stallModalClass: null,
  stallModalItem: null,
  stallModalWaitingSeq: 0,
  stallModalStatusNote: ""
};

const el = id => document.getElementById(id);
const ui = {
  connection: el("connection"), badge: el("statusBadge"), toast: el("toast"),
  currCredits: el("currCredits"), currHabloons: el("currHabloons"), currStamps: el("currStamps"),
  currFish: el("currFish"), currFarm: el("currFarm"), refreshCurrBtn: el("refreshCurrBtn"),

  navPacketsCount: el("navPacketsCount"), navUsersCount: el("navUsersCount"),
  navTradeState: el("navTradeState"), navInvCount: el("navInvCount"),
  navFurniCount: el("navFurniCount"), navFeedCount: el("navFeedCount"),
  navModCount: el("navModCount"), navMarketCount: el("navMarketCount"), navBobbaCount: el("navBobbaCount"),
  navFlipsCount: el("navFlipsCount"), navTourCount: el("navTourCount"), navStallFinderCount: el("navStallFinderCount"), navMsgCount: el("navMsgCount"),
  quickRefreshUsers: el("quickRefreshUsers"), quickWave: el("quickWave"), quickCloseTrade: el("quickCloseTrade"),
  exportMarketBundleBtn: el("exportMarketBundleBtn"), importMarketBundleBtn: el("importMarketBundleBtn"),

  pause: el("pause"), clear: el("clear"), direction: el("direction"), filter: el("filter"),
  autoScroll: el("autoScroll"), total: el("total"), stored: el("stored"), shown: el("shown"),
  tableWrap: el("tableWrap"), packets: el("packets"), empty: el("empty"),
  copy: el("copy"), copyDecoded: el("copyDecoded"), detailMeta: el("detailMeta"),
  decodeMode: el("decodeMode"), decoded: el("decoded"), raw: el("raw"), hex: el("hex"),

  refreshUsersBtn: el("refreshUsersBtn"), userFilter: el("userFilter"), userKindFilter: el("userKindFilter"),
  roomChatMode: el("roomChatMode"), roomChatInput: el("roomChatInput"), roomChatSend: el("roomChatSend"),
  roomUsers: el("roomUsers"), roomUsersEmpty: el("roomUsersEmpty"),
  selectedUserKind: el("selectedUserKind"), selectedUserMeta: el("selectedUserMeta"),
  selectedUserDetails: el("selectedUserDetails"),
  btnTradeUser: el("btnTradeUser"), btnCopyUser: el("btnCopyUser"), btnCopyUserIDs: el("btnCopyUserIDs"),
  btnKickUser: el("btnKickUser"), btnBanUser: el("btnBanUser"), btnWatchUser: el("btnWatchUser"),
  whisperInput: el("whisperInput"), btnWhisperSend: el("btnWhisperSend"),

  tradeStatusText: el("tradeStatusText"), tradeLastEvent: el("tradeLastEvent"), tradeOffers: el("tradeOffers"),
  btnTradeAccept: el("btnTradeAccept"), btnTradeConfirm: el("btnTradeConfirm"),
  btnTradeUnaccept: el("btnTradeUnaccept"), btnTradeClose: el("btnTradeClose"),
  tradeHandSearch: el("tradeHandSearch"), tradeRefreshHandBtn: el("tradeRefreshHandBtn"),
  tradeHandRows: el("tradeHandRows"), tradeHandEmpty: el("tradeHandEmpty"),

  refreshInvBtn: el("refreshInvBtn"), invSearch: el("invSearch"), invRows: el("invRows"), invEmpty: el("invEmpty"),
  furniFilter: el("furniFilter"), furniSearch: el("furniSearch"), furniRows: el("furniRows"), furniEmpty: el("furniEmpty"),
  scanRoomFurniStallsBtn: el("scanRoomFurniStallsBtn"), scanBuyStandStallsBtn: el("scanBuyStandStallsBtn"), scanBobbaStallsBtn: el("scanBobbaStallsBtn"), stopRoomFurniStallsBtn: el("stopRoomFurniStallsBtn"),
  stallFinderRoomOnly: el("stallFinderRoomOnly"), stallFinderSearch: el("stallFinderSearch"),
  stallFinderStatus: el("stallFinderStatus"), stallFinderRows: el("stallFinderRows"), stallFinderEmpty: el("stallFinderEmpty"),
  stallModal: el("stallModal"), stallModalIcon: el("stallModalIcon"), stallModalTitle: el("stallModalTitle"), stallModalMeta: el("stallModalMeta"),
  stallModalBobba: el("stallModalBobba"), stallModalRefresh: el("stallModalRefresh"), stallModalClose: el("stallModalClose"),
  stallModalStatus: el("stallModalStatus"), stallModalRows: el("stallModalRows"), stallModalEmpty: el("stallModalEmpty"),

  feedKind: el("feedKind"), feedSearch: el("feedSearch"), clearFeedBtn: el("clearFeedBtn"),
  feedWrap: el("feedWrap"), feedRows: el("feedRows"), feedEmpty: el("feedEmpty"),

  refreshBansBtn: el("refreshBansBtn"), watchAddInput: el("watchAddInput"), watchAddBtn: el("watchAddBtn"),
  bannedList: el("bannedList"), watchlistChips: el("watchlistChips"), modAlerts: el("modAlerts"),

  marketSearch: el("marketSearch"), marketSort: el("marketSort"), marketCurrentRoom: el("marketCurrentRoom"),
  bobbaBadge: el("bobbaBadge"), scanStallsBtn: el("scanStallsBtn"), autoScanStalls: el("autoScanStalls"),
  belowBobbaOnly: el("belowBobbaOnly"),
  clearMarketBtn: el("clearMarketBtn"), marketRows: el("marketRows"), marketEmpty: el("marketEmpty"),
  saveSnapBtn: el("saveSnapBtn"), snapSelect: el("snapSelect"), compareSnapBtn: el("compareSnapBtn"),
  restoreSnapBtn: el("restoreSnapBtn"), exportSnapBtn: el("exportSnapBtn"), importSnapBtn: el("importSnapBtn"),
  closeCompareBtn: el("closeCompareBtn"),
  marketLivePanel: el("marketLivePanel"), marketComparePanel: el("marketComparePanel"),
  compareRows: el("compareRows"), compareEmpty: el("compareEmpty"),

  scanBobbaValuesBtn: el("scanBobbaValuesBtn"), exportBobbaValuesBtn: el("exportBobbaValuesBtn"),
  importBobbaValuesBtn: el("importBobbaValuesBtn"), clearBobbaValuesBtn: el("clearBobbaValuesBtn"),
  bobbaValuesStatus: el("bobbaValuesStatus"), bobbaValuesSearch: el("bobbaValuesSearch"),
  bobbaValuesRows: el("bobbaValuesRows"), bobbaValuesEmpty: el("bobbaValuesEmpty"),

  flipsKind: el("flipsKind"), flipsSort: el("flipsSort"), flipsLiquidOnly: el("flipsLiquidOnly"), flipsSectionBar: el("flipsSectionBar"), flipsSearch: el("flipsSearch"), flipsShowArchived: el("flipsShowArchived"), flipsArchivedLabel: el("flipsArchivedLabel"),
  flipsRows: el("flipsRows"), flipsEmpty: el("flipsEmpty"),
  refreshFlipsBtn: el("refreshFlipsBtn"), flipsStats: el("flipsStats"),
  flipDetailBadge: el("flipDetailBadge"), flipDetailTitle: el("flipDetailTitle"),
  flipDetailProfit: el("flipDetailProfit"), flipDetailHint: el("flipDetailHint"),
  flipDetailSteps: el("flipDetailSteps"),

  tourKeywords: el("tourKeywords"), tourSearchBtn: el("tourSearchBtn"), tourSkipMinutes: el("tourSkipMinutes"), tourStartBtn: el("tourStartBtn"),
  tourDeepSweepBtn: el("tourDeepSweepBtn"), tourCrawlOwnersBtn: el("tourCrawlOwnersBtn"),
  tourScanStartId: el("tourScanStartId"), tourScanEndId: el("tourScanEndId"), tourScanVisitNew: el("tourScanVisitNew"), tourScanIdsBtn: el("tourScanIdsBtn"),
  tourStopDiscoveryBtn: el("tourStopDiscoveryBtn"), tourDiscoveryStatus: el("tourDiscoveryStatus"),
  tourStatus: el("tourStatus"), tourFilter: el("tourFilter"), tourFilterText: el("tourFilterText"),
  tourSelectVisBtn: el("tourSelectVisBtn"), tourUnselectAllBtn: el("tourUnselectAllBtn"), tourResetScansBtn: el("tourResetScansBtn"),
  tourAddId: el("tourAddId"), tourAddBtn: el("tourAddBtn"), tourClearBtn: el("tourClearBtn"),
  tourRows: el("tourRows"), tourEmpty: el("tourEmpty"),

  msgSearch: el("msgSearch"), clearMsgBtn: el("clearMsgBtn"), msgRows: el("msgRows"), msgEmpty: el("msgEmpty")
};

const backend = () => window.go && window.go.main && window.go.main.App;

let toastTimer = null;
function showToast(msg) {
  ui.toast.textContent = msg;
  ui.toast.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { ui.toast.hidden = true; }, 2600);
}

function setView(viewName) {
  state.view = viewName;
  document.querySelectorAll(".nav-btn").forEach(btn => {
    btn.classList.toggle("active", btn.dataset.view === viewName);
  });
  document.querySelectorAll(".view").forEach(sec => {
    sec.classList.toggle("active", sec.id === `view-${viewName}`);
  });
  // Render cached state immediately and trigger a fresh poll for the newly opened tab.
  if (viewName === "tour") renderTour();
  else if (viewName === "stallfinder") renderStallFinder();
  else if (viewName === "market") renderMarket();
  else if (viewName === "flips") renderFlips();
  else if (viewName === "inventory") renderInventory();
  else if (viewName === "furni") renderFurni();
  else if (viewName === "moderation") renderModeration();
  else if (viewName === "messenger") renderMessenger();
  else if (viewName === "room") { renderRoomUsers(); renderFeed(); }
  else if (viewName === "trade") { renderTrade(); renderTradeHand(); }
  refresh(true);
}

document.querySelectorAll(".nav-btn").forEach(btn => {
  btn.addEventListener("click", () => setView(btn.dataset.view));
});

function addCell(row, value, className = "") {
  const cell = document.createElement("td");
  cell.textContent = value;
  cell.title = value;
  if (className) cell.className = className;
  row.appendChild(cell);
}

// Batched offline furni icon cache (zero payload bloat on 400ms polls).
const furniIconCache = new Map(); // lookupKey -> data URL or ""
const pendingIconKeys = new Set();
let iconFetchTimer = null;

function flushIconRequests() {
  iconFetchTimer = null;
  if (pendingIconKeys.size === 0) return;
  const api = backend();
  if (!api || !api.GetFurniIcons) return;
  const batch = Array.from(pendingIconKeys).slice(0, 120);
  for (const k of batch) pendingIconKeys.delete(k);
  if (pendingIconKeys.size > 0) {
    iconFetchTimer = setTimeout(flushIconRequests, 60);
  }
  api.GetFurniIcons(batch).then(res => {
    if (!res) return;
    let anyLoaded = false;
    for (const [k, url] of Object.entries(res)) {
      furniIconCache.set(k, url || "");
      if (url) anyLoaded = true;
    }
    if (anyLoaded) {
      document.querySelectorAll("img[data-icon-key]").forEach(img => {
        const k = img.dataset.iconKey;
        const url = furniIconCache.get(k);
        if (url) {
          img.src = url;
          img.hidden = false;
          delete img.dataset.iconKey;
          const dot = img.nextElementSibling;
          if (dot && dot.classList && dot.classList.contains("icon-fallback-dot")) {
            dot.hidden = true;
          }
        }
      });
    }
  }).catch(() => { });
}

function requestFurniIcon(key) {
  if (!key || furniIconCache.has(key)) return;
  pendingIconKeys.add(key);
  if (!iconFetchTimer) {
    iconFetchTimer = setTimeout(flushIconRequests, 40);
  }
}

function makeItemCell(label, lookupKey, colorHex, titleText) {
  const td = document.createElement("td");
  if (titleText) td.title = titleText;
  const wrap = document.createElement("span");
  wrap.className = "item-with-icon";

  const key = String(lookupKey || "").trim();
  const cached = key ? furniIconCache.get(key) : "";

  const img = document.createElement("img");
  img.className = "furni-icon-sm";
  img.alt = "";
  if (cached) {
    img.src = cached;
  } else {
    img.hidden = true;
    if (key && !furniIconCache.has(key)) {
      img.dataset.iconKey = key;
      requestFurniIcon(key);
    }
  }
  wrap.appendChild(img);

  if (colorHex) {
    const dot = document.createElement("span");
    dot.className = "color-dot icon-fallback-dot";
    dot.style.backgroundColor = colorHex;
    if (cached) dot.hidden = true;
    wrap.appendChild(dot);
  }

  const txt = document.createElement("span");
  txt.textContent = label || "—";
  wrap.appendChild(txt);
  td.appendChild(wrap);
  return td;
}

function renderStatus() {
  const status = state.status || {};
  const connected = !!status.connected;
  ui.badge.textContent = status.paused ? "Paused" : (connected ? "Connected" : "Disconnected");
  ui.badge.className = "badge " + (status.paused ? "paused" : (connected ? "online" : "offline"));
  ui.pause.textContent = status.paused ? "Resume" : "Pause";
  ui.pause.classList.toggle("active", !!status.paused);
  ui.total.textContent = Number(status.totalCaptured || 0).toLocaleString();
  ui.stored.textContent = Number(status.stored || 0).toLocaleString();
  ui.navPacketsCount.textContent = String(status.stored || 0);
  if (connected) {
    const endpoint = status.host ? ` • ${status.host}:${status.port}` : "";
    ui.connection.textContent = `${status.client || "Game connection"}${endpoint}`;
  } else {
    ui.connection.textContent = status.lastError
      ? `Disconnected — ${status.lastError}`
      : "Disconnected — start G-Earth, then launch this tool with its extension port (default 9092).";
  }
}

function renderCurrencies() {
  const c = (state.suite && state.suite.currencies) || {};
  if (!c.hasData) return;
  ui.currCredits.textContent = Number(c.credits || 0).toLocaleString();
  ui.currHabloons.textContent = Number(c.habloons || 0).toLocaleString();
  ui.currStamps.textContent = Number(c.stamps || 0).toLocaleString();
  ui.currFish.textContent = Number(c.fishTokens || 0).toLocaleString();
  ui.currFarm.textContent = Number(c.farmingTokens || 0).toLocaleString();
}

// --- PACKETS VIEW ---

function visiblePackets() {
  const direction = ui.direction.value;
  const query = ui.filter.value.trim().toLowerCase();
  return state.packets.filter(packet => {
    if (direction !== "all" && packet.direction !== direction) return false;
    if (!query) return true;
    const haystack = `${packet.name} ${packet.header} 0x${Number(packet.header).toString(16)} ${packet.preview}`.toLowerCase();
    return haystack.includes(query);
  });
}

function renderPackets() {
  const visible = visiblePackets();
  ui.shown.textContent = visible.length.toLocaleString();
  const fragment = document.createDocumentFragment();
  for (const packet of visible) {
    const row = document.createElement("tr");
    if (packet.id === state.selectedID) row.className = "selected";
    addCell(row, packet.timestamp, "num");
    addCell(row, packet.direction, `direction ${packet.direction}`);
    addCell(row, String(packet.sequence), "num");
    addCell(row, `${packet.header} (0x${Number(packet.header).toString(16).padStart(4, "0")})`, "num");
    addCell(row, packet.name === "?" ? "Unknown" : packet.name);
    addCell(row, String(packet.size), "num");
    addCell(row, packet.preview || "—", "preview");
    row.addEventListener("click", () => selectPacket(packet.id));
    fragment.appendChild(row);
  }
  ui.packets.replaceChildren(fragment);
  ui.empty.hidden = visible.length !== 0;
  ui.empty.textContent = state.packets.length ? "No packets match the current filters." : "No packets captured yet. Connect to G-Earth and use the client.";
  if (ui.autoScroll.checked) ui.tableWrap.scrollTop = ui.tableWrap.scrollHeight;
}

function renderDetails() {
  const details = state.details;
  ui.copy.disabled = !details;
  ui.copyDecoded.disabled = !details;
  if (!details) {
    ui.detailMeta.textContent = "Select a packet to view its decoded fields, raw payload, and hex dump.";
    ui.decodeMode.hidden = true;
    ui.decoded.textContent = "";
    ui.raw.textContent = "";
    ui.hex.textContent = "";
    return;
  }
  const p = details.summary;
  const d = details.decoded || {};
  const truncation = p.truncated ? ` • showing first ${p.capturedSize} bytes` : "";
  ui.detailMeta.textContent = `${p.direction.toUpperCase()} • ${d.resolvedName || p.name} • header ${p.header} • ${p.size} bytes${truncation}`;
  ui.decodeMode.hidden = !d.mode;
  ui.decodeMode.textContent = d.mode || "";
  ui.decoded.textContent = d.text || "(no decoded output)";
  ui.raw.textContent = details.raw || "(empty payload)";
  ui.hex.textContent = details.hex || "(empty payload)";
}

async function selectPacket(id) {
  const api = backend();
  if (!api) return;
  state.selectedID = id;
  state.details = null;
  renderPackets();
  renderDetails();
  try {
    const details = await api.GetPacketDetails(id);
    if (state.selectedID !== id) return;
    state.details = details;
    renderDetails();
  } catch (error) {
    if (state.selectedID === id) ui.detailMeta.textContent = String(error);
  }
}

// --- ROOM & USERS VIEW ---

function getSelectedUser() {
  return (state.room.users || []).find(u => u.chatId === state.selectedUserChatID) || null;
}

function renderRoomUsers() {
  const users = state.room.users || [];
  ui.navUsersCount.textContent = String(state.room.userCount || 0);
  const kindFilter = ui.userKindFilter.value;
  const q = ui.userFilter.value.trim().toLowerCase();

  const filtered = users.filter(u => {
    if (kindFilter === "user" && u.kind !== "user") return false;
    if (!q) return true;
    return `${u.username} ${u.chatId} ${u.tradeId} ${u.motto} ${u.badge} ${u.title}`.toLowerCase().includes(q);
  });

  const frag = document.createDocumentFragment();
  for (const u of filtered) {
    const row = document.createElement("tr");
    if (u.chatId === state.selectedUserChatID) row.className = "selected";
    addCell(row, u.kind === "user" ? u.username : `${u.username} [${u.kind}]`);
    addCell(row, String(u.chatId), "num");
    addCell(row, String(u.tradeId), "num");
    addCell(row, `${u.x}, ${u.y}`, "num");
    addCell(row, [u.badge, u.title].filter(Boolean).join(" • ") || "—");
    addCell(row, u.motto || "—");

    const actCell = document.createElement("td");
    if (u.kind === "user") {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "small";
      btn.textContent = "Trade";
      btn.addEventListener("click", ev => { ev.stopPropagation(); triggerOpenTrade(u); });
      actCell.appendChild(btn);
    } else {
      actCell.textContent = "—";
    }
    row.appendChild(actCell);

    row.addEventListener("click", () => {
      state.selectedUserChatID = u.chatId;
      renderRoomUsers();
      renderSelectedUser();
    });
    frag.appendChild(row);
  }
  ui.roomUsers.replaceChildren(frag);
  ui.roomUsersEmpty.hidden = filtered.length !== 0;
  renderSelectedUser();
}

function renderSelectedUser() {
  const u = getSelectedUser();
  const hasUser = !!u;
  const isHuman = hasUser && u.kind === "user";
  ui.btnTradeUser.disabled = !isHuman;
  ui.btnCopyUser.disabled = !hasUser;
  ui.btnCopyUserIDs.disabled = !hasUser;
  ui.btnKickUser.disabled = !isHuman;
  ui.btnBanUser.disabled = !isHuman;
  ui.btnWatchUser.disabled = !isHuman;
  ui.whisperInput.disabled = !isHuman;
  ui.btnWhisperSend.disabled = !isHuman;

  if (!u) {
    ui.selectedUserKind.hidden = true;
    ui.selectedUserMeta.textContent = "Click any user in the room list to view details, trade, whisper, or moderate.";
    ui.selectedUserDetails.textContent = "";
    return;
  }
  ui.selectedUserKind.hidden = false;
  ui.selectedUserKind.textContent = u.kind;
  ui.selectedUserMeta.textContent = `${u.username} • ChatID ${u.chatId} • TradeID ${u.tradeId}`;
  ui.selectedUserDetails.textContent = [
    `Username:  ${u.username}`,
    `Kind:      ${u.kind}`,
    `ChatID:    ${u.chatId}  (used for TRADE_OPEN & chat)`,
    `TradeID:   ${u.tradeId}  (account ID)`,
    `Position:  (${u.x}, ${u.y}, z=${u.z || "0.0"})`,
    `Sex:       ${u.sex || "—"}`,
    `Badge:     ${u.badge || "—"}`,
    `Title:     ${u.title || "—"}`,
    `Motto:     ${u.motto || "—"}`,
    `Figure:    ${u.figure || "—"}`,
    `Last Seen: ${u.lastSeen || "—"}`
  ].join("\n");
}

async function triggerOpenTrade(u) {
  const api = backend();
  if (!api || !u) return;
  try {
    await api.OpenTrade(u.chatId);
    setView("trade");
    showToast(`Opened trade with ${u.username} (ChatID ${u.chatId})`);
  } catch (err) {
    showToast(`Trade failed: ${err}`);
  }
}

// --- TRADE MONITOR VIEW ---

function renderTrade() {
  const trade = (state.room && state.room.trade) || { status: "No active trade", offers: [] };
  ui.navTradeState.textContent = trade.active ? "LIVE" : "Idle";
  ui.tradeStatusText.textContent = trade.status || "No active trade";
  ui.tradeLastEvent.textContent = trade.lastEvent ? `• ${trade.lastEvent} (${trade.updatedAt || ""})` : "";

  const offers = trade.offers || [];
  if (!offers.length) {
    ui.tradeOffers.innerHTML = `<div class="trade-card"><div class="empty">No active trade offers yet. Open a trade from Room &amp; Users or in-game.</div></div>`;
    return;
  }

  const frag = document.createDocumentFragment();
  for (const offer of offers) {
    const card = document.createElement("div");
    card.className = "trade-card";
    const head = document.createElement("div");
    head.className = "trade-card-head";
    const titleWrap = document.createElement("div");
    titleWrap.className = "trade-title-wrap";
    const title = document.createElement("h2");
    title.textContent = offer.name || "Trader";
    const totalCount = Number(offer.totalItems || 0);
    const countBadge = document.createElement("span");
    countBadge.className = "trade-count";
    countBadge.textContent = `${totalCount} ${totalCount === 1 ? "item" : "items"}`;
    titleWrap.append(title, countBadge);

    const pill = document.createElement("span");
    pill.className = `badge ${offer.accepted ? "online" : "offline"}`;
    pill.textContent = offer.accepted ? "Accepted" : "Not Accepted";
    head.append(titleWrap, pill);
    card.appendChild(head);

    const list = document.createElement("ul");
    list.className = "trade-items";
    const items = offer.items || [];
    if (!items.length) {
      const li = document.createElement("li");
      li.className = "trade-item-empty";
      li.textContent = "(no items offered)";
      list.appendChild(li);
    } else {
      for (const item of items) {
        const li = document.createElement("li");
        li.className = "trade-item-row";
        const qty = document.createElement("span");
        qty.className = "trade-qty";
        qty.textContent = `${item.quantity || 1}x`;

        const main = document.createElement("div");
        main.className = "trade-item-main";
        const nameLine = document.createElement("div");
        nameLine.className = "trade-item-name";
        if (item.colorHex) {
          const dot = document.createElement("span");
          dot.className = "color-dot";
          dot.style.backgroundColor = item.colorHex;
          nameLine.appendChild(dot);
        }
        const nameText = document.createElement("span");
        nameText.textContent = item.name || item.className || "Item";
        nameLine.appendChild(nameText);
        if (item.restricted) {
          const rBadge = document.createElement("span");
          rBadge.className = "mode-pill";
          rBadge.textContent = "Restricted";
          nameLine.appendChild(rBadge);
        }
        const sub = document.createElement("div");
        sub.className = "trade-item-sub";
        sub.textContent = [item.kind, item.category, item.className].filter(Boolean).join(" • ");
        main.append(nameLine, sub);
        li.append(qty, main);

        if (Array.isArray(item.itemIds) && item.itemIds.length > 0 && trade.active) {
          const rmBtn = document.createElement("button");
          rmBtn.type = "button";
          rmBtn.className = "small secondary";
          rmBtn.textContent = "-1";
          rmBtn.title = "Remove 1 from trade";
          rmBtn.addEventListener("click", async () => {
            const api = backend();
            if (!api) return;
            const targetId = item.itemIds[item.itemIds.length - 1];
            try {
              await api.RemoveItemFromTrade(targetId);
              showToast(`Removed 1x ${item.name || item.className}`);
            } catch (err) {
              showToast(`Remove failed: ${err}`);
            }
          });
          li.appendChild(rmBtn);
        }
        list.appendChild(li);
      }
    }
    card.appendChild(list);
    frag.appendChild(card);
  }
  ui.tradeOffers.replaceChildren(frag);
  renderTradeHand();
}

function getOfferedItemIdSet() {
  const set = new Set();
  const offers = (state.room && state.room.trade && state.room.trade.offers) || [];
  for (const offer of offers) {
    for (const item of (offer.items || [])) {
      for (const id of (item.itemIds || [])) {
        set.add(id);
      }
    }
  }
  return set;
}

function renderTradeHand(force = false) {
  const groups = (state.suite && state.suite.inventory) || [];
  const offeredIds = getOfferedItemIdSet();
  const q = (ui.tradeHandSearch && ui.tradeHandSearch.value || "").trim().toLowerCase();

  const available = [];
  for (const g of groups) {
    const availIds = (g.itemIds || []).filter(id => !offeredIds.has(id));
    if (availIds.length === 0) continue;
    if (q && !`${g.name} ${g.className} ${g.kind}`.toLowerCase().includes(q)) continue;
    available.push({ ...g, availIds, availQty: availIds.length });
  }

  const sig = `${q}|` + available.map(g => `${g.className}:${g.kind}:${g.colorHex}:${g.availQty}`).join(",");
  if (!force && sig === state.lastTradeHandSig) return;
  state.lastTradeHandSig = sig;

  const frag = document.createDocumentFragment();
  for (const g of available) {
    const rowKey = `${g.className}|${g.kind}|${g.colorHex}`;
    const row = document.createElement("tr");
    addCell(row, `${g.availQty}x`, "num");

    row.appendChild(makeItemCell(g.name, g.className || g.name, g.colorHex, g.className));

    addCell(row, g.className, "preview");

    const actCell = document.createElement("td");
    const btns = document.createElement("div");
    btns.className = "inline-btns";

    const qtyInput = document.createElement("input");
    qtyInput.type = "number";
    qtyInput.className = "qty-input";
    qtyInput.min = "1";
    qtyInput.max = String(g.availQty);
    const saved = Math.max(1, Math.min(g.availQty, Number(state.tradeQtyByKey[rowKey]) || 1));
    qtyInput.value = String(saved);
    qtyInput.addEventListener("click", ev => ev.stopPropagation());
    qtyInput.addEventListener("input", () => {
      state.tradeQtyByKey[rowKey] = parseInt(qtyInput.value, 10) || 1;
    });

    const addBtn = document.createElement("button");
    addBtn.type = "button";
    addBtn.className = "small";
    addBtn.textContent = "Add";
    addBtn.addEventListener("click", async () => {
      const api = backend();
      if (!api) return;
      const n = Math.max(1, Math.min(g.availQty, parseInt(qtyInput.value, 10) || 1));
      try {
        await api.AddItemsToTrade(g.availIds, n);
        showToast(`Added ${n}x ${g.name} to trade`);
      } catch (err) {
        showToast(`Add failed: ${err}`);
      }
    });

    const allBtn = document.createElement("button");
    allBtn.type = "button";
    allBtn.className = "small secondary";
    allBtn.textContent = "All";
    allBtn.addEventListener("click", async () => {
      const api = backend();
      if (!api) return;
      try {
        await api.AddItemsToTrade(g.availIds, g.availQty);
        showToast(`Added ${g.availQty}x ${g.name} to trade`);
      } catch (err) {
        showToast(`Add failed: ${err}`);
      }
    });

    btns.append(qtyInput, addBtn, allBtn);
    actCell.appendChild(btns);
    row.appendChild(actCell);
    frag.appendChild(row);
  }
  ui.tradeHandRows.replaceChildren(frag);
  ui.tradeHandEmpty.hidden = available.length !== 0;
}

// --- INVENTORY / HAND VIEW ---

function renderInventory() {
  const groups = (state.suite && state.suite.inventory) || [];
  ui.navInvCount.textContent = String((state.suite && state.suite.invTotal) || 0);
  const q = ui.invSearch.value.trim().toLowerCase();
  const visible = groups.filter(g => !q || `${g.name} ${g.className} ${g.kind}`.toLowerCase().includes(q));

  const frag = document.createDocumentFragment();
  for (const g of visible) {
    const row = document.createElement("tr");
    addCell(row, `${g.quantity}x`, "num");

    row.appendChild(makeItemCell(g.name, g.className || g.name, g.colorHex, g.className));

    addCell(row, g.className, "preview");
    addCell(row, g.kind);
    frag.appendChild(row);
  }
  ui.invRows.replaceChildren(frag);
  ui.invEmpty.hidden = visible.length !== 0;
}

// --- ROOM FURNI & DICE VIEW ---

function renderFurni() {
  const list = (state.suite && state.suite.roomFurni) || [];
  ui.navFurniCount.textContent = String(list.length);
  const f = ui.furniFilter.value;
  const q = ui.furniSearch.value.trim().toLowerCase();
  const visible = list.filter(it => {
    if (f === "dice" && !it.isDice) return false;
    if (f === "floor" && it.kind !== "Floor") return false;
    if (f === "wall" && it.kind !== "Wall") return false;
    if (!q) return true;
    return `${it.id} ${it.name} ${it.className} ${it.state}`.toLowerCase().includes(q);
  });

  const frag = document.createDocumentFragment();
  for (const it of visible) {
    const row = document.createElement("tr");
    addCell(row, it.id, "num");
    row.appendChild(makeItemCell(it.isDice ? `🎲 ${it.name}` : it.name, it.className || it.name, it.colorHex, it.className));
    addCell(row, it.className, "preview");
    addCell(row, it.kind === "Floor" ? `${it.x}, ${it.y}` : "Wall", "num");
    addCell(row, it.state || "—", "num");

    const actCell = document.createElement("td");
    const btns = document.createElement("div");
    btns.className = "inline-btns";
    if (it.isDice) {
      const rollBtn = document.createElement("button");
      rollBtn.type = "button";
      rollBtn.className = "small";
      rollBtn.textContent = "Roll";
      rollBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try { await api.RollDice(it.id); showToast(`Rolled dice #${it.id}`); } catch (e) { showToast(String(e)); }
      });
      const offBtn = document.createElement("button");
      offBtn.type = "button";
      offBtn.className = "small secondary";
      offBtn.textContent = "Off";
      offBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try { await api.CloseDice(it.id); showToast(`Closed dice #${it.id}`); } catch (e) { showToast(String(e)); }
      });
      btns.append(rollBtn, offBtn);
    } else if (it.kind === "Floor") {
      const togBtn = document.createElement("button");
      togBtn.type = "button";
      togBtn.className = "small secondary";
      togBtn.textContent = "Toggle";
      togBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try { await api.ToggleFurni(it.id); showToast(`Toggled #${it.id}`); } catch (e) { showToast(String(e)); }
      });
      btns.appendChild(togBtn);
    }
    actCell.appendChild(btns);
    row.appendChild(actCell);
    frag.appendChild(row);
  }
  ui.furniRows.replaceChildren(frag);
  ui.furniEmpty.hidden = visible.length !== 0;
}

// --- CHAT & DICE FEED ---

function renderFeed() {
  const feed = state.room.chatFeed || [];
  ui.navFeedCount.textContent = String(feed.length);
  const kind = ui.feedKind.value;
  const q = ui.feedSearch.value.trim().toLowerCase();

  const visible = feed.filter(entry => {
    if (kind === "chat" && !["chat", "shout", "whisper"].includes(entry.kind)) return false;
    if (kind === "dice" && entry.kind !== "dice") return false;
    if (kind === "system" && entry.kind !== "system") return false;
    if (!q) return true;
    return `${entry.speaker} ${entry.text} ${entry.kind}`.toLowerCase().includes(q);
  });

  const frag = document.createDocumentFragment();
  for (const entry of visible) {
    const row = document.createElement("tr");
    addCell(row, entry.timestamp, "num");
    const kindCell = document.createElement("td");
    const pill = document.createElement("span");
    pill.className = `kind-pill ${entry.kind}`;
    pill.textContent = entry.kind;
    kindCell.appendChild(pill);
    row.appendChild(kindCell);
    addCell(row, entry.speaker);
    addCell(row, entry.text);
    frag.appendChild(row);
  }
  ui.feedRows.replaceChildren(frag);
  ui.feedEmpty.hidden = visible.length !== 0;
  ui.feedWrap.scrollTop = ui.feedWrap.scrollHeight;
}

// --- MODERATION VIEW ---

function renderModeration() {
  const mod = (state.suite && state.suite.moderation) || { bannedUsers: [], watchlist: [], alerts: [] };
  const bans = mod.bannedUsers || [];
  const watch = mod.watchlist || [];
  const alerts = mod.alerts || [];
  ui.navModCount.textContent = String(bans.length + alerts.length);

  if (!bans.length) {
    ui.bannedList.innerHTML = `<li class="trade-item-empty">No banned users loaded. Click "Refresh Room Bans".</li>`;
  } else {
    const frag = document.createDocumentFragment();
    for (const b of bans) {
      const li = document.createElement("li");
      li.className = "trade-item-row";
      const main = document.createElement("div");
      main.className = "trade-item-main";
      main.textContent = `${b.username} (ID ${b.userId})`;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "small secondary";
      btn.textContent = "Unban";
      btn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try { await api.UnbanUser(b.userId); showToast(`Unbanned ${b.username}`); } catch (e) { showToast(String(e)); }
      });
      li.append(main, btn);
      frag.appendChild(li);
    }
    ui.bannedList.replaceChildren(frag);
  }

  const chipFrag = document.createDocumentFragment();
  if (!watch.length) {
    const sp = document.createElement("span");
    sp.className = "muted";
    sp.textContent = "No users on watchlist yet.";
    chipFrag.appendChild(sp);
  } else {
    for (const w of watch) {
      const chip = document.createElement("span");
      chip.className = "chip";
      chip.appendChild(document.createTextNode(w));
      const x = document.createElement("button");
      x.type = "button";
      x.textContent = "×";
      x.addEventListener("click", async () => {
        const api = backend();
        if (api) await api.RemoveWatchlistUser(w);
      });
      chip.appendChild(x);
      chipFrag.appendChild(chip);
    }
  }
  ui.watchlistChips.replaceChildren(chipFrag);
  ui.modAlerts.textContent = alerts.length ? alerts.join("\n") : "No alerts yet.";
}

// --- MARKET VIEW ---

function renderMarket() {
  const list = (state.suite && state.suite.market) || [];
  const cur = (state.suite && state.suite.currentRoom) || {};
  const stallCount = Number((state.suite && state.suite.roomStallCount) || 0);
  const scanning = !!(state.suite && state.suite.scanningStalls);
  const scanText = (state.suite && state.suite.scanStatusText) || "";

  ui.navMarketCount.textContent = String(list.length);
  if (ui.scanStallsBtn) {
    ui.scanStallsBtn.textContent = scanning
      ? `Stop (${scanText || "Scanning…"})`
      : `Scan Room Stands (${stallCount})`;
    ui.scanStallsBtn.classList.toggle("active", scanning);
    ui.scanStallsBtn.disabled = !scanning && stallCount === 0;
  }
  if (ui.autoScanStalls) {
    ui.autoScanStalls.checked = !!(state.suite && state.suite.autoScanStalls);
  }
  if (ui.bobbaBadge) {
    const cached = Number((state.suite && state.suite.bobbaCached) || 0);
    ui.bobbaBadge.textContent = cached > 0
      ? `Bobba: ${cached} values`
      : "Bobba: No CSV imported";
  }
  ui.marketCurrentRoom.textContent = cur.id
    ? `Room: ${cur.name || "#" + cur.id} (${cur.owner || "—"})`
    : "Room: —";

  const q = ui.marketSearch.value.trim().toLowerCase();
  const belowOnly = !!(ui.belowBobbaOnly && ui.belowBobbaOnly.checked);
  const sortMode = ui.marketSort ? ui.marketSort.value : "newest";
  let visible = list.filter(m => {
    if (belowOnly && !((m.bobbaValue > 0 && m.bobbaDiff > 0) || (m.marketMedian > 0 && m.marketDiff > 0))) return false;
    if (!q) return true;
    return `${m.name} ${m.className} ${m.priceText} ${m.stallName} ${m.roomName} ${m.roomOwner} ${m.roomId}`.toLowerCase().includes(q);
  });
  visible = [...visible];
  if (sortMode === "market-diff") {
    visible.sort((a, b) => (b.marketDiff || -999999) - (a.marketDiff || -999999));
  } else if (sortMode === "bobba-diff") {
    visible.sort((a, b) => (b.bobbaDiff || -999999) - (a.bobbaDiff || -999999));
  } else if (sortMode === "price-asc") {
    visible.sort((a, b) => (a.priceNum || 0) - (b.priceNum || 0));
  } else if (sortMode === "stock-desc") {
    visible.sort((a, b) => (b.stock || 0) - (a.stock || 0));
  } else {
    visible.reverse();
  }

  const frag = document.createDocumentFragment();
  for (const m of visible) {
    const row = document.createElement("tr");
    addCell(row, `${m.stock || 0}x`, "num");

    row.appendChild(makeItemCell(m.name || m.className, m.className || m.name, m.colorHex, `${m.name} (${m.className})`));

    const priceCell = document.createElement("td");
    const pill = document.createElement("span");
    pill.className = "price-pill";
    pill.textContent = m.priceText || "—";
    priceCell.appendChild(pill);
    row.appendChild(priceCell);

    const mktCell = document.createElement("td");
    if (m.marketMedian > 0) {
      const mktLine = document.createElement("div");
      mktLine.className = "bobba-cell-row";
      const mktTxt = document.createElement("span");
      mktTxt.textContent = `Avg ${m.marketMedian}c`;
      mktLine.appendChild(mktTxt);
      if (m.marketDiff > 0) {
        const dp = document.createElement("span");
        dp.className = "profit-pill";
        dp.textContent = `-${m.marketDiffPct}%`;
        dp.title = `${m.marketDiff}c below live market avg (${m.marketMedian}c)`;
        mktLine.appendChild(dp);
      } else if (m.marketDiff < 0) {
        const ov = document.createElement("span");
        ov.className = "bobba-over";
        ov.textContent = `+${Math.abs(m.marketDiff)}c`;
        mktLine.appendChild(ov);
      }
      mktCell.appendChild(mktLine);

      const basedEl = document.createElement("div");
      basedEl.className = "bobba-over";
      const cnt = Number(m.marketRoomCount) || 1;
      basedEl.textContent = cnt === 1 ? "Based on 1 room" : `Based on ${cnt} rooms`;
      mktCell.appendChild(basedEl);
    } else {
      mktCell.textContent = "—";
    }
    row.appendChild(mktCell);

    addCell(row, m.stallName || `Stand #${m.stallId || "?"}`);

    const roomLabel = m.roomName
      ? `${m.roomName} (${m.roomOwner || "—"} • #${m.roomId})`
      : (m.roomId ? `Room #${m.roomId}` : "Unknown room");
    addCell(row, roomLabel);

    const goCell = document.createElement("td");
    if (m.roomId > 0) {
      const btns = document.createElement("div");
      btns.className = "inline-btns";

      const goBtn = document.createElement("button");
      goBtn.type = "button";
      goBtn.className = "small";
      goBtn.textContent = "Go Room";
      goBtn.title = `Enter ${m.roomName || "Room #" + m.roomId}`;
      goBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try {
          await api.GoToRoom(m.roomId);
          showToast(`Going to ${m.roomName || "Room #" + m.roomId}…`);
        } catch (err) {
          showToast(`Go to room failed: ${err}`);
        }
      });
      btns.appendChild(goBtn);

      if (m.stallId > 0) {
        const openBtn = document.createElement("button");
        openBtn.type = "button";
        openBtn.className = "small secondary";
        openBtn.textContent = "Open Stand";
        openBtn.title = `Open Stand #${m.stallId} (click once you're in the room)`;
        openBtn.addEventListener("click", async () => {
          const api = backend();
          if (!api || !api.OpenMarketStall) return;
          try {
            await api.OpenMarketStall(m.stallId);
            showToast(`Opened Stand #${m.stallId}`);
          } catch (err) {
            showToast(`Open stand failed: ${err}`);
          }
        });
        btns.appendChild(openBtn);
      }

      const rmBtn = document.createElement("button");
      rmBtn.type = "button";
      rmBtn.className = "small secondary";
      rmBtn.textContent = "×";
      rmBtn.title = `Remove all offers from ${m.roomName || "Room #" + m.roomId}`;
      rmBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api || !api.RemoveRoomFromMarket) return;
        const rlabel = m.roomName ? `"${m.roomName}" (#${m.roomId})` : `Room #${m.roomId}`;
        if (!window.confirm(`Remove ${rlabel} and ALL its recorded offers from Market Watcher & Profit Flips?`)) return;
        try {
          const n = await api.RemoveRoomFromMarket(m.roomId);
          showToast(`Removed ${rlabel} (${n} offers removed)`);
        } catch (err) {
          showToast(`Remove failed: ${err}`);
        }
      });
      btns.appendChild(rmBtn);
      goCell.appendChild(btns);
    } else {
      goCell.textContent = "—";
    }
    row.appendChild(goCell);
    frag.appendChild(row);
  }
  ui.marketRows.replaceChildren(frag);
  ui.marketEmpty.hidden = visible.length !== 0;
}

// --- BOBBA VALUES VIEW ---

function renderBobbaValues() {
  const items = state.bobbaValues || [];
  const scanning = !!state.bobbaValuesScanning;
  ui.navBobbaCount.textContent = String(items.length);
  ui.scanBobbaValuesBtn.disabled = scanning;
  ui.scanBobbaValuesBtn.textContent = scanning ? "Scanning…" : "Scan Bobba Values";
  ui.exportBobbaValuesBtn.disabled = scanning || items.length === 0;
  ui.importBobbaValuesBtn.disabled = scanning;
  if (ui.clearBobbaValuesBtn) ui.clearBobbaValuesBtn.disabled = scanning || items.length === 0;

  if (scanning) {
    ui.bobbaValuesStatus.textContent = state.bobbaValuesBusyText || "Working…";
    ui.bobbaValuesStatus.title = state.bobbaValuesBusyText || "";
  } else if (state.bobbaValuesError) {
    ui.bobbaValuesStatus.textContent = "Scan/import failed";
    ui.bobbaValuesStatus.title = state.bobbaValuesError;
  } else if (items.length) {
    ui.bobbaValuesStatus.textContent = `${items.length} values${state.bobbaValuesUpdated ? ` • ${state.bobbaValuesUpdated}` : ""}`;
    ui.bobbaValuesStatus.title = "Imported into the Market Watcher Bobba cache";
  } else {
    ui.bobbaValuesStatus.textContent = "Not imported";
    ui.bobbaValuesStatus.title = "";
  }

  const query = ui.bobbaValuesSearch.value.trim().toLowerCase();
  const visible = items.filter(item => !query || `${item.name} ${item.category} ${item.subcategory} ${item.rel} ${item.id}`.toLowerCase().includes(query));
  const fragment = document.createDocumentFragment();
  for (const item of visible) {
    const row = document.createElement("tr");
    row.appendChild(makeItemCell(item.name || "—", item.name || "", "", ""));
    const average = Number(item.avg);
    addCell(row, Number.isFinite(average) ? `${average.toLocaleString()} Habloons` : "—", "num");
    addCell(row, item.rel || "—");
    addCell(row, [item.category, item.subcategory].filter(Boolean).join(" • ") || "—");
    addCell(row, item.id ? String(item.id) : "—", "num");
    fragment.appendChild(row);
  }
  ui.bobbaValuesRows.replaceChildren(fragment);
  ui.bobbaValuesEmpty.hidden = visible.length !== 0;
  ui.bobbaValuesEmpty.textContent = items.length
    ? "No Bobba values match the current search."
    : (state.bobbaValuesError || "Click \"Import CSV…\" or \"Scan Bobba Values\" to load rare Habloons values into Market Watcher.");
}

async function applyBobbaValuesResult(result) {
  state.bobbaValues = (result && result.items) || [];
  state.bobbaValuesUpdated = (result && result.updated) || "";
  state.bobbaValuesError = "";
  const added = Number((result && result.added) || 0);
  const updatedCount = Number((result && result.updatedCount) || 0);
  const unchanged = Number((result && result.unchanged) || 0);
  if (unchanged > 0 || updatedCount > 0) {
    showToast(`Bobba CSV: ${updatedCount} price change${updatedCount === 1 ? "" : "s"}, ${added} new, ${unchanged} unchanged`);
  } else {
    showToast(`Imported ${state.bobbaValues.length} Bobba values into Market Watcher & Profit Flips`);
  }
  renderBobbaValues();
  await refresh();
}

async function scanBobbaValues() {
  const api = backend();
  if (!api || state.bobbaValuesScanning) return;
  state.bobbaValuesScanning = true;
  state.bobbaValuesBusyText = "Opening dedicated browser…";
  state.bobbaValuesError = "";
  renderBobbaValues();
  try {
    const result = await api.ScanBobbaValues();
    await applyBobbaValuesResult(result);
  } catch (error) {
    state.bobbaValuesError = String(error);
    showToast(`Bobba scan failed: ${error}`);
  } finally {
    state.bobbaValuesScanning = false;
    state.bobbaValuesBusyText = "";
    renderBobbaValues();
  }
}

async function loadSavedBobbaValues() {
  const api = backend();
  if (!api || !api.GetBobbaValues) return;
  try {
    const result = await api.GetBobbaValues();
    if (result && Array.isArray(result.items) && result.items.length > 0) {
      state.bobbaValues = result.items;
      state.bobbaValuesUpdated = result.updated || "";
      state.bobbaValuesError = "";
      renderBobbaValues();
    }
  } catch (_) { }
}

async function clearBobbaValues() {
  const api = backend();
  if (!api || !api.ClearBobbaValues || state.bobbaValuesScanning) return;
  const count = (state.bobbaValues || []).length;
  if (!window.confirm(`Clear all ${count} saved Bobba values? You can upload a fresh CSV anytime.`)) return;
  try {
    await api.ClearBobbaValues();
    state.bobbaValues = [];
    state.bobbaValuesUpdated = "";
    state.bobbaValuesError = "";
    renderBobbaValues();
    await refresh();
    showToast("Cleared saved Bobba values");
  } catch (error) {
    showToast(`Clear failed: ${error}`);
  }
}

async function importBobbaValuesCsv() {
  const api = backend();
  if (!api || state.bobbaValuesScanning) return;
  state.bobbaValuesScanning = true;
  state.bobbaValuesBusyText = "Choose a Bobba values CSV file…";
  state.bobbaValuesError = "";
  renderBobbaValues();
  try {
    const result = await api.ImportBobbaValuesCSV();
    if (!result || !Array.isArray(result.items) || result.items.length === 0) return;
    await applyBobbaValuesResult(result);
  } catch (error) {
    state.bobbaValuesError = String(error);
    showToast(`Bobba import failed: ${error}`);
  } finally {
    state.bobbaValuesScanning = false;
    state.bobbaValuesBusyText = "";
    renderBobbaValues();
  }
}

function bobbaCsvCell(value) {
  let text = value === null || value === undefined ? "" : String(value);
  if (/^\s*[=+\-@]/.test(text)) text = `'${text}`;
  return `"${text.replace(/"/g, '""')}"`;
}

function exportBobbaValuesCsv() {
  const items = state.bobbaValues || [];
  if (!items.length) return;
  const rows = [["Name", "Price", "NumericValue", "Currency", "ReleaseValue", "Category", "Subcategory", "ID", "URL", "Source"]];
  for (const item of items) {
    const average = Number(item.avg);
    const href = item.href || "";
    const url = /^https?:\/\//i.test(href) ? href : (href ? `https://bobba.me/${href.replace(/^\//, "")}` : "");
    rows.push([
      item.name, `${average} Habloons`, average, "Habloons", item.rel || "",
      item.category || "", item.subcategory || "", item.id || "", url, "live-rares JSON"
    ]);
  }
  const csv = `\ufeff${rows.map(row => row.map(bobbaCsvCell).join(",")).join("\r\n")}`;
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = `bobba-values-${new Date().toISOString().slice(0, 10)}.csv`;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  showToast(`Exported ${items.length} Bobba values`);
}


// --- PROFIT FLIPS / ARBITRAGE VIEW ---

function flipKey(f) {
  return f.key || `${f.kind}|${f.itemName}|${f.buyRoomId}|${f.sellRoomId}|${f.profitCredits}`;
}

function renderFlipDetail(f) {
  if (!ui.flipDetailTitle || !ui.flipDetailSteps) return;
  if (!f) {
    ui.flipDetailBadge.hidden = true;
    ui.flipDetailProfit.hidden = true;
    ui.flipDetailHint.hidden = false;
    ui.flipDetailTitle.textContent = "Click any row above to see the step-by-step plan";
    ui.flipDetailSteps.replaceChildren();
    return;
  }
  ui.flipDetailHint.hidden = true;
  ui.flipDetailBadge.hidden = false;
  ui.flipDetailBadge.className = f.isGuaranteed ? "kind-pill dice" : (f.kind === "market_snipe" || f.kind === "bobba_under" ? "kind-pill shout" : "kind-pill chat");
  ui.flipDetailBadge.textContent = f.isGuaranteed ? "INSTANT COINS" : (f.kind === "market_snipe" ? "FLOOR SNIPE" : (f.kind === "shop_spread" ? "OWN SHOP IDEA" : (f.kind === "bobba_under" ? "BELOW BOBBA" : "RESELL SWAP")));
  ui.flipDetailTitle.textContent = `${f.itemName || f.className}  •  ${f.buyPrice}c → ${f.sellPrice}c`;
  ui.flipDetailProfit.hidden = false;
  ui.flipDetailProfit.className = f.isGuaranteed ? "profit-pill" : "bobba-good";
  const roiPart = f.roiPct > 0 ? ` • ${f.roiPct}% ROI` : "";
  const repPart = f.maxRepeats > 1 ? ` (×${f.maxRepeats} = +${f.totalProfit}c)` : "";
  ui.flipDetailProfit.textContent = f.isGuaranteed
    ? `+${f.profitCredits}c instant${repPart}${roiPart}`
    : (f.kind === "market_snipe" ? `+${f.profitCredits}c below floor${repPart}${roiPart}`
      : (f.kind === "shop_spread" ? `+${f.profitCredits}c/flip margin${roiPart}`
        : (f.kind === "bobba_under" ? `+${f.profitCredits}c below Bobba${repPart}${roiPart}` : `~+${f.profitCredits}c est${roiPart}`)));

  const frag = document.createDocumentFragment();
  const steps = f.steps || [];
  steps.forEach((st, idx) => {
    const card = document.createElement("div");
    card.className = "flip-step-card";

    const head = document.createElement("div");
    head.className = "flip-step-head";
    const badge = document.createElement("span");
    badge.className = st.action === "BUY" ? "kind-pill chat" : (st.action === "SWAP" ? "kind-pill shout" : (st.action === "SELL" ? "kind-pill dice" : "curr-pill"));
    badge.textContent = `Step ${idx + 1} • ${st.action}`;
    head.appendChild(badge);
    if (st.roomId > 0) {
      const stepBtns = document.createElement("div");
      stepBtns.className = "inline-btns";

      const goBtn = document.createElement("button");
      goBtn.type = "button";
      goBtn.className = "small";
      goBtn.textContent = "Go Room";
      goBtn.title = `Enter ${st.roomName || "Room #" + st.roomId}`;
      goBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try {
          await api.GoToRoom(st.roomId);
          showToast(`Going to ${st.roomName || "Room #" + st.roomId}…`);
        } catch (e) {
          showToast(String(e));
        }
      });
      stepBtns.appendChild(goBtn);

      if (st.stallId > 0) {
        const openBtn = document.createElement("button");
        openBtn.type = "button";
        openBtn.className = "small secondary";
        openBtn.textContent = "Open Stand";
        openBtn.title = `Open Stand #${st.stallId} once you're in the room`;
        openBtn.addEventListener("click", async () => {
          const api = backend();
          if (!api || !api.OpenMarketStall) return;
          try {
            await api.OpenMarketStall(st.stallId);
            showToast(`Opened Stand #${st.stallId}`);
          } catch (e) {
            showToast(String(e));
          }
        });
        stepBtns.appendChild(openBtn);
      }

      const rmBtn = document.createElement("button");
      rmBtn.type = "button";
      rmBtn.className = "small secondary";
      rmBtn.textContent = "×";
      rmBtn.title = `Room closed? Remove ${st.roomName || "Room #" + st.roomId} & all its offers`;
      rmBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api || !api.RemoveRoomFromMarket) return;
        const rlabel = st.roomName ? `"${st.roomName}" (#${st.roomId})` : `Room #${st.roomId}`;
        if (!window.confirm(`Remove ${rlabel} and ALL its offers from Market Watcher & Profit Flips?`)) return;
        try {
          const n = await api.RemoveRoomFromMarket(st.roomId);
          state.selectedFlipKey = null;
          showToast(`Removed ${rlabel} (${n} offers removed)`);
        } catch (e) {
          showToast(`Remove failed: ${e}`);
        }
      });
      stepBtns.appendChild(rmBtn);
      head.appendChild(stepBtns);
    }
    card.appendChild(head);

    const title = document.createElement("div");
    title.className = "flip-step-title";
    title.textContent = st.title || "";
    card.appendChild(title);

    if (st.detail) {
      const det = document.createElement("div");
      det.className = "flip-step-detail";
      det.textContent = st.detail;
      card.appendChild(det);
    }
    frag.appendChild(card);
  });
  ui.flipDetailSteps.replaceChildren(frag);
}

function renderFlips() {
  const list = (state.suite && state.suite.marketFlips) || [];
  const allOffers = (state.suite && state.suite.market) || [];
  const activeCount = list.filter(f => !f.archived).length;
  const archivedCount = list.filter(f => f.archived).length;
  const showArchived = !!(ui.flipsShowArchived && ui.flipsShowArchived.checked);

  ui.navFlipsCount.textContent = String(activeCount);
  if (ui.flipsArchivedLabel) {
    ui.flipsArchivedLabel.textContent = `Archived (${archivedCount})`;
  }
  if (ui.flipsStats) {
    const roomSet = new Set(allOffers.map(m => m.roomId).filter(Boolean));
    ui.flipsStats.textContent = `${allOffers.length} offers (${roomSet.size} rooms) • ${activeCount} flip${activeCount === 1 ? "" : "s"}`;
  }
  const kind = ui.flipsKind ? ui.flipsKind.value : "all";
  const sortMode = ui.flipsSort ? ui.flipsSort.value : "default";
  const liquidOnly = !!(ui.flipsLiquidOnly && ui.flipsLiquidOnly.checked);
  const q = (ui.flipsSearch ? ui.flipsSearch.value : "").trim().toLowerCase();

  if (ui.flipsSectionBar) {
    const pool = list.filter(f => (showArchived ? f.archived : !f.archived) && (!liquidOnly || f.hasLiquidExit || f.isGuaranteed));
    const counts = {
      all: pool.length,
      arbitrage: pool.filter(f => f.kind === "arbitrage").length,
      chain: pool.filter(f => f.kind === "chain").length,
      market_snipe: pool.filter(f => f.kind === "market_snipe").length,
      shop_spread: pool.filter(f => f.kind === "shop_spread").length,
      swap: pool.filter(f => f.kind === "swap").length,
      bobba_under: pool.filter(f => f.kind === "bobba_under").length,
    };
    const labels = {
      all: "All",
      arbitrage: "Instant Flips",
      chain: "Swap Chains",
      market_snipe: "Floor Snipes",
      shop_spread: "Own Shop Ideas",
      swap: "Swaps",
      bobba_under: "Bobba Under Value",
    };
    ui.flipsSectionBar.querySelectorAll("button[data-flip-section]").forEach(btn => {
      const sec = btn.dataset.flipSection;
      btn.textContent = `${labels[sec] || sec} (${counts[sec] || 0})`;
      btn.className = sec === kind ? "small" : "small secondary";
    });
  }

  const visible = list.filter(f => {
    if (showArchived ? !f.archived : f.archived) return false;
    if (liquidOnly && !f.hasLiquidExit && !f.isGuaranteed) return false;
    if (kind !== "all" && f.kind !== kind) return false;
    if (!q) return true;
    return `${f.itemName} ${f.className} ${f.summary || ""} ${f.buyRoomName} ${f.buyRoomOwner} ${f.sellRoomName} ${f.sellRoomOwner}`.toLowerCase().includes(q);
  });

  if (sortMode === "profit") {
    visible.sort((a, b) => (b.profitCredits || 0) - (a.profitCredits || 0));
  } else if (sortMode === "total") {
    visible.sort((a, b) => ((b.totalProfit || b.profitCredits || 0) - (a.totalProfit || a.profitCredits || 0)));
  } else if (sortMode === "roi") {
    visible.sort((a, b) => (b.roiPct || 0) - (a.roiPct || 0));
  }

  let selectedFlip = null;
  const frag = document.createDocumentFragment();
  for (const f of visible) {
    const k = flipKey(f);
    const row = document.createElement("tr");
    row.style.cursor = "pointer";
    if (state.selectedFlipKey === k) {
      row.className = "selected";
      selectedFlip = f;
    }
    row.addEventListener("click", () => {
      state.selectedFlipKey = k;
      renderFlips();
    });

    const typeCell = document.createElement("td");
    const typePill = document.createElement("span");
    typePill.className = (f.kind === "arbitrage" || f.kind === "chain")
      ? "kind-pill dice"
      : (f.kind === "market_snipe" || f.kind === "bobba_under" ? "kind-pill shout" : "kind-pill chat");
    typePill.textContent = f.kind === "arbitrage" ? "FLIP"
      : (f.kind === "chain" ? "CHAIN"
        : (f.kind === "market_snipe" ? "SNIPE"
          : (f.kind === "shop_spread" ? "SHOP"
            : (f.kind === "bobba_under" ? "BOBBA" : "SWAP"))));
    typeCell.appendChild(typePill);
    row.appendChild(typeCell);

    const profCell = document.createElement("td");
    const profPill = document.createElement("span");
    profPill.className = (f.kind === "arbitrage" || f.kind === "chain") ? "profit-pill" : "bobba-good";
    profPill.textContent = `+${f.profitCredits}c`;
    profCell.appendChild(profPill);
    const subBits = [];
    if (f.maxRepeats > 1 && f.totalProfit > f.profitCredits) {
      subBits.push(`×${f.maxRepeats} (+${f.totalProfit}c)`);
    }
    if (f.roiPct > 0) {
      subBits.push(`${f.roiPct}%`);
    }
    if (subBits.length > 0) {
      const sub = document.createElement("div");
      sub.className = "muted";
      sub.style.fontSize = "11px";
      sub.textContent = subBits.join(" • ");
      profCell.appendChild(sub);
    }
    row.appendChild(profCell);

    row.appendChild(makeItemCell(f.itemName || f.className, f.className || f.itemName, f.colorHex, f.summary || `${f.itemName} (${f.className})`));

    addCell(row, `${f.buyPriceText} • ${f.buyRoomName || "#" + f.buyRoomId}`);
    const sellLabel = (f.buyStandBest > 0 && !f.isGuaranteed && f.kind !== "shop_spread")
      ? `${f.sellPriceText || "—"} • Cash bid ${f.buyStandBest}c`
      : (f.sellPriceText || "—");
    addCell(row, sellLabel);

    const actCell = document.createElement("td");
    const btns = document.createElement("div");
    btns.className = "inline-btns";
    const buyBtn = document.createElement("button");
    buyBtn.type = "button";
    buyBtn.className = "small";
    buyBtn.textContent = (f.kind === "swap" && !f.sellRoomId) ? "Go Swap" : "Go Buy";
    buyBtn.addEventListener("click", async ev => {
      ev.stopPropagation();
      const api = backend();
      if (!api) return;
      try {
        if (f.buyStallId > 0 && api.GoToRoomAndOpenStall) {
          await api.GoToRoomAndOpenStall(f.buyRoomId, f.buyStallId);
          showToast(`Opening Stand #${f.buyStallId} in room #${f.buyRoomId}…`);
        } else {
          await api.GoToRoom(f.buyRoomId);
          showToast(`Going to room #${f.buyRoomId}…`);
        }
      } catch (e) { showToast(String(e)); }
    });
    btns.appendChild(buyBtn);
    if (f.sellRoomId > 0) {
      const sellBtn = document.createElement("button");
      sellBtn.type = "button";
      sellBtn.className = "small secondary";
      sellBtn.textContent = f.kind === "swap" ? "Go Swap" : "Go Sell";
      sellBtn.addEventListener("click", async ev => {
        ev.stopPropagation();
        const api = backend();
        if (!api) return;
        try {
          if (f.sellStallId > 0 && api.GoToRoomAndOpenStall) {
            await api.GoToRoomAndOpenStall(f.sellRoomId, f.sellStallId);
            showToast(`Opening Stand #${f.sellStallId} in room #${f.sellRoomId}…`);
          } else {
            await api.GoToRoom(f.sellRoomId);
            showToast(`Going to room #${f.sellRoomId}…`);
          }
        } catch (e) { showToast(String(e)); }
      });
      btns.appendChild(sellBtn);
    }
    const archBtn = document.createElement("button");
    archBtn.type = "button";
    archBtn.className = "small secondary";
    archBtn.textContent = f.archived ? "Restore" : "Archive";
    archBtn.title = f.archived ? "Move back to active Profit Flips" : "Hide from main list (can restore anytime)";
    archBtn.addEventListener("click", async ev => {
      ev.stopPropagation();
      const api = backend();
      if (!api) return;
      try {
        const fresh = f.archived ? await api.RestoreFlip(k) : await api.ArchiveFlip(k);
        if (fresh) {
          state.suite = fresh;
          if (state.selectedFlipKey === k) state.selectedFlipKey = null;
          renderFlips();
        }
        showToast(f.archived ? "Restored flip to main list" : "Archived flip (toggle Archived to restore)");
      } catch (e) { showToast(String(e)); }
    });
    btns.appendChild(archBtn);
    actCell.appendChild(btns);
    row.appendChild(actCell);

    frag.appendChild(row);
  }
  ui.flipsRows.replaceChildren(frag);
  ui.flipsEmpty.hidden = visible.length !== 0;
  if (!selectedFlip && visible.length > 0 && state.selectedFlipKey === null) {
    selectedFlip = visible[0];
    state.selectedFlipKey = flipKey(selectedFlip);
    if (ui.flipsRows.firstChild) ui.flipsRows.firstChild.className = "selected";
  }
  renderFlipDetail(selectedFlip);
}

function renderStallModal() {
  if (!ui.stallModal || !state.stallModalClass) return;
  const clsLow = state.stallModalClass;
  const item = state.stallModalItem || {};
  const results = (state.stallFinder && state.stallFinder.results) || {};
  const res = results[clsLow];

  ui.stallModalTitle.textContent = (res && res.name) || item.name || item.className || "Stall Finder";
  ui.stallModalMeta.textContent = `${item.className || (res && res.className) || ""} • ID #${item.objectId || (res && res.objectId) || "?"}`;
  const iconKey = item.className || (res && res.className) || "";
  const iconUrl = (res && res.iconUrl) || item.iconUrl || (iconKey && furniIconCache.get(iconKey)) || "";
  if (ui.stallModalIcon) {
    if (iconUrl) {
      ui.stallModalIcon.src = iconUrl;
      ui.stallModalIcon.hidden = false;
      delete ui.stallModalIcon.dataset.iconKey;
    } else if (iconKey) {
      ui.stallModalIcon.hidden = true;
      ui.stallModalIcon.dataset.iconKey = iconKey;
      requestFurniIcon(iconKey);
    } else {
      ui.stallModalIcon.hidden = true;
    }
  }

  const bobbaVal = (res && res.bobbaValue) || item.bobbaValue || 0;
  if (bobbaVal > 0) {
    ui.stallModalBobba.hidden = false;
    ui.stallModalBobba.textContent = `Bobba: ${bobbaVal}c`;
  } else {
    ui.stallModalBobba.hidden = true;
  }

  const waiting = state.stallModalWaitingSeq > 0 && (!res || Number(res.seq || 0) <= state.stallModalWaitingSeq);
  if (waiting) {
    ui.stallModalStatus.textContent = state.stallModalStatusNote
      || `Searching hotel stalls for ${ui.stallModalTitle.textContent} (OUT 1307)…`;
  } else if (res) {
    state.stallModalStatusNote = "";
    const moreTxt = res.hasMore ? " (more exist)" : "";
    const cachedTag = res.isCached ? " • Saved" : "";
    ui.stallModalStatus.textContent = `Found ${res.totalStalls} stall${res.totalStalls === 1 ? "" : "s"}${moreTxt}${cachedTag} • Updated ${res.updatedAt || "just now"}`;
  } else {
    ui.stallModalStatus.textContent = "Click Search Again to query hotel stalls.";
  }

  const offers = (res && res.offers) || [];
  const frag = document.createDocumentFragment();
  for (const off of offers) {
    const tr = document.createElement("tr");
    const priceTd = document.createElement("td");
    const pill = document.createElement("span");
    pill.className = "price-pill";
    pill.textContent = off.priceText || "—";
    priceTd.appendChild(pill);
    tr.appendChild(priceTd);

    const vsTd = document.createElement("td");
    if (bobbaVal > 0 && off.isCoin && off.priceNum > 0) {
      const diff = bobbaVal - off.priceNum;
      if (diff > 0) {
        const pct = Math.round((diff * 100) / bobbaVal);
        const sp = document.createElement("span");
        sp.className = "bobba-good";
        sp.textContent = `+${diff}c (-${pct}%)`;
        vsTd.appendChild(sp);
      } else if (diff < 0) {
        const sp = document.createElement("span");
        sp.className = "bobba-over";
        sp.textContent = `+${Math.abs(diff)}c over`;
        vsTd.appendChild(sp);
      } else {
        vsTd.textContent = "At Bobba";
      }
    } else {
      vsTd.textContent = "—";
    }
    tr.appendChild(vsTd);

    addCell(tr, off.roomName || (off.roomId ? `Room #${off.roomId}` : "—"));
    addCell(tr, off.owner || "—");

    const jumpTd = document.createElement("td");
    if (off.roomId > 0) {
      const goBtn = document.createElement("button");
      goBtn.type = "button";
      goBtn.className = "small";
      goBtn.textContent = "Go & Open";
      goBtn.title = "Enter this room and automatically open the stall selling this item";
      goBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try {
          if (api.GoToRoomAndFindItemStall) {
            const msg = await api.GoToRoomAndFindItemStall(off.roomId, clsLow);
            showToast(msg || `Going to ${off.roomName || "Room #" + off.roomId}…`);
          } else {
            await api.GoToRoom(off.roomId);
            showToast(`Going to ${off.roomName || "Room #" + off.roomId}…`);
          }
        } catch (e) {
          showToast(String(e));
        }
      });
      jumpTd.appendChild(goBtn);
    } else {
      jumpTd.textContent = "—";
    }
    tr.appendChild(jumpTd);
    frag.appendChild(tr);
  }
  ui.stallModalRows.replaceChildren(frag);
  ui.stallModalEmpty.hidden = offers.length !== 0;
  if (offers.length === 0) {
    ui.stallModalEmpty.textContent = waiting
      ? "Waiting for server response (IN 1307)…"
      : (res ? "No market stalls are currently selling this item." : "Click Search Again to query hotel stalls.");
  }
}

async function openStallFinderModal(item, triggerQuery) {
  if (!item || !ui.stallModal) return;
  const clsLow = String(item.className || "").toLowerCase();
  state.stallModalClass = clsLow;
  state.stallModalItem = item;
  state.stallModalStatusNote = "";
  ui.stallModal.hidden = false;
  if (triggerQuery) {
    state.stallModalWaitingSeq = Number((state.stallFinder && state.stallFinder.lookupSeq) || 0) || 1;
    const existing = ((state.stallFinder && state.stallFinder.results) || {})[clsLow];
    if (existing && existing.seq) {
      state.stallModalWaitingSeq = existing.seq;
    }
    renderStallModal();
    const api = backend();
    if (api && (api.FindItemStallsSmart || api.QueryFurniStalls)) {
      try {
        if (api.FindItemStallsSmart) {
          const msg = await api.FindItemStallsSmart(item.className, item.kind, item.objectId);
          if (msg) {
            state.stallModalStatusNote = msg;
            showToast(msg);
          }
        } else {
          await api.QueryFurniStalls(item.kind, item.objectId);
        }
      } catch (e) {
        state.stallModalWaitingSeq = 0;
        state.stallModalStatusNote = "";
        showToast(String(e));
      }
    }
  }
  renderStallModal();
}

function closeStallFinderModal() {
  state.stallModalClass = null;
  state.stallModalItem = null;
  state.stallModalWaitingSeq = 0;
  state.stallModalStatusNote = "";
  if (ui.stallModal) ui.stallModal.hidden = true;
}

function getVisibleStallFinderItems() {
  const items = (state.stallFinder && state.stallFinder.items) || [];
  const roomOnly = !!(ui.stallFinderRoomOnly && ui.stallFinderRoomOnly.checked);
  const q = (ui.stallFinderSearch ? ui.stallFinderSearch.value : "").trim().toLowerCase();
  return items.filter(it => {
    if (roomOnly && !it.inCurrentRoom) return false;
    if (!q) return true;
    return `${it.name} ${it.className} ${it.objectId} ${it.lastRoomName || ""}`.toLowerCase().includes(q);
  });
}

function renderStallFinder() {
  const sf = state.stallFinder || { items: [], currentRoomCount: 0, totalCount: 0 };
  const items = sf.items || [];
  const visible = getVisibleStallFinderItems();
  const bobbaItems = items.filter(it => it.bobbaValue > 0);
  const buyStandItems = items.filter(it => it.buyStandBest > 0);

  if (ui.navStallFinderCount) {
    ui.navStallFinderCount.textContent = String(sf.totalCount || sf.currentRoomCount || 0);
  }
  if (ui.stallFinderStatus) {
    ui.stallFinderStatus.textContent = sf.scanning
      ? `Scanning ${sf.scanDone || 0}/${sf.scanTotal || 0}…`
      : `${sf.currentRoomCount || 0} in room • ${sf.totalCount || 0} saved`;
  }
  if (ui.scanRoomFurniStallsBtn) {
    ui.scanRoomFurniStallsBtn.textContent = `Scan List (${visible.length})`;
    ui.scanRoomFurniStallsBtn.disabled = !!sf.scanning || visible.length === 0;
  }
  if (ui.scanBuyStandStallsBtn) {
    ui.scanBuyStandStallsBtn.textContent = `Scan Buy-Stand Items (${buyStandItems.length})`;
    ui.scanBuyStandStallsBtn.disabled = !!sf.scanning || buyStandItems.length === 0;
  }
  if (ui.scanBobbaStallsBtn) {
    ui.scanBobbaStallsBtn.textContent = `Scan Bobba Rares (${bobbaItems.length})`;
    ui.scanBobbaStallsBtn.disabled = !!sf.scanning || bobbaItems.length === 0;
  }
  if (ui.stopRoomFurniStallsBtn) {
    ui.stopRoomFurniStallsBtn.hidden = !sf.scanning;
  }

  const frag = document.createDocumentFragment();
  const MAX_SF_ROWS = 300;
  const shown = visible.length > MAX_SF_ROWS ? visible.slice(0, MAX_SF_ROWS) : visible;
  for (const it of shown) {
    const tr = document.createElement("tr");
    tr.style.cursor = "pointer";
    tr.addEventListener("click", () => openStallFinderModal(it, true));

    const nameTd = document.createElement("td");
    const wrap = document.createElement("div");
    wrap.className = "sf-item-cell";
    const cachedUrl = it.iconUrl || (it.className && furniIconCache.get(it.className)) || "";
    if (cachedUrl) {
      const img = document.createElement("img");
      img.className = "furni-icon";
      img.src = cachedUrl;
      img.alt = it.name || it.className || "";
      wrap.appendChild(img);
    } else if (it.className) {
      const img = document.createElement("img");
      img.className = "furni-icon";
      img.hidden = true;
      img.dataset.iconKey = it.className;
      img.alt = it.name || it.className || "";
      wrap.appendChild(img);
      requestFurniIcon(it.className);
      if (it.colorHex) {
        const dot = document.createElement("span");
        dot.className = "color-dot icon-fallback-dot";
        dot.style.backgroundColor = it.colorHex;
        wrap.appendChild(dot);
      }
    } else if (it.colorHex) {
      const dot = document.createElement("span");
      dot.className = "color-dot";
      dot.style.backgroundColor = it.colorHex;
      wrap.appendChild(dot);
    }
    const nameSpan = document.createElement("span");
    nameSpan.textContent = it.name || it.className;
    wrap.appendChild(nameSpan);
    nameTd.appendChild(wrap);
    tr.appendChild(nameTd);

    addCell(tr, it.className || "—", "preview");
    addCell(tr, `#${it.objectId}`, "num");

    const srcTd = document.createElement("td");
    const srcPill = document.createElement("span");
    srcPill.className = it.inCurrentRoom ? "profit-pill" : "bobba-over";
    srcPill.textContent = it.inCurrentRoom ? "In Room" : (it.lastRoomName ? `Saved (${it.lastRoomName})` : "Saved");
    srcTd.appendChild(srcPill);
    tr.appendChild(srcTd);

    addCell(tr, it.bobbaValue > 0 ? `${it.bobbaValue}c` : "—", "num");

    const lastTd = document.createElement("td");
    if (it.lastQueriedAt) {
      const suffix = it.stallCached ? " (saved)" : "";
      lastTd.textContent = it.stallCount > 0
        ? (it.lowestPrice > 0 ? `${it.stallCount} stalls • from ${it.lowestPrice}c${suffix}` : `${it.stallCount} stalls${suffix}`)
        : `0 stalls${suffix}`;
    } else {
      lastTd.textContent = "—";
    }
    tr.appendChild(lastTd);

    const actTd = document.createElement("td");
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "small";
    const willJump = !it.inCurrentRoom && it.lastRoomId > 0;
    btn.textContent = willJump ? "Go & Search" : "Find Stalls";
    if (willJump) {
      btn.title = `Jump to ${it.lastRoomName || "Room #" + it.lastRoomId} and search live stalls`;
    }
    btn.addEventListener("click", ev => {
      ev.stopPropagation();
      openStallFinderModal(it, true);
    });
    actTd.appendChild(btn);
    tr.appendChild(actTd);

    frag.appendChild(tr);
  }
  if (visible.length > MAX_SF_ROWS) {
    const moreTr = document.createElement("tr");
    const moreTd = document.createElement("td");
    moreTd.colSpan = 7;
    moreTd.style.textAlign = "center";
    moreTd.style.opacity = "0.75";
    moreTd.textContent = `Showing first ${MAX_SF_ROWS} of ${visible.length} items — type in Search to filter`;
    moreTr.appendChild(moreTd);
    frag.appendChild(moreTr);
  }
  if (ui.stallFinderRows) ui.stallFinderRows.replaceChildren(frag);
  if (ui.stallFinderEmpty) ui.stallFinderEmpty.hidden = visible.length !== 0;
  if (state.stallModalClass) renderStallModal();
}

// --- ROOM FINDER & AUTO-TOUR VIEW ---

function getVisibleTourRooms() {
  const rooms = (state.tour && state.tour.rooms) || [];
  const mode = ui.tourFilter ? ui.tourFilter.value : "all";
  const q = (ui.tourFilterText ? ui.tourFilterText.value : "").trim().toLowerCase();
  return rooms.filter(r => {
    if (mode === "open" && r.door && r.door !== "open") return false;
    if (mode === "has-stands" && !(r.standsFound > 0)) return false;
    if (mode === "empty" && r.userCount !== 0) return false;
    if (mode === "unscanned" && (r.lastScanned || (r.door && r.door !== "open"))) return false;
    if (mode === "selected" && !r.selected) return false;
    if (!q) return true;
    return `${r.name} ${r.owner} ${r.roomId} ${r.description}`.toLowerCase().includes(q);
  });
}

function renderTour() {
  const t = state.tour || { rooms: [], totalCount: 0, selectedCount: 0, dueCount: 0, skipMinutes: 30, running: false, statusText: "" };
  ui.navTourCount.textContent = t.running ? "LIVE" : String(t.totalCount || 0);
  const due = Number(t.dueCount != null ? t.dueCount : t.selectedCount || 0);
  if (ui.tourStartBtn) {
    ui.tourStartBtn.textContent = t.running ? "Stop Auto-Tour" : `Start Auto-Tour (${due})`;
    ui.tourStartBtn.classList.toggle("active", !!t.running);
    ui.tourStartBtn.disabled = !t.running && !(due > 0);
  }
  if (ui.tourSkipMinutes && document.activeElement !== ui.tourSkipMinutes && t.skipMinutes != null) {
    ui.tourSkipMinutes.value = String(t.skipMinutes);
  }
  if (ui.tourStatus) {
    ui.tourStatus.textContent = t.statusText || (t.running ? "Running…" : "Idle");
  }
  const discRunning = !!t.discoveryRunning;
  if (ui.tourDeepSweepBtn) ui.tourDeepSweepBtn.disabled = discRunning;
  if (ui.tourCrawlOwnersBtn) ui.tourCrawlOwnersBtn.disabled = discRunning;
  if (ui.tourScanIdsBtn) ui.tourScanIdsBtn.disabled = discRunning;
  if (ui.tourStopDiscoveryBtn) ui.tourStopDiscoveryBtn.hidden = !discRunning;
  if (ui.tourDiscoveryStatus) {
    if (discRunning) {
      ui.tourDiscoveryStatus.hidden = false;
      const rangeNote = t.idScanStart > 0 && t.idScanCursor > 0
        ? ` • #${t.idScanStart} → #${t.idScanCursor}`
        : (t.idScanCursor > 0 ? ` • at #${t.idScanCursor}` : "");
      const prog = t.discoveryTotal > 0 ? `${t.discoveryDone || 0}/${t.discoveryTotal}` : `${t.discoveryDone || 0} checked`;
      ui.tourDiscoveryStatus.textContent = `${t.discoveryLabel || "Scanning"}: ${prog}${rangeNote} (+${t.discoveryFound || 0} new)`;
    } else if (t.idScanCursor > 0) {
      ui.tourDiscoveryStatus.hidden = false;
      const startedAt = t.idScanStart > 0 ? `#${t.idScanStart}` : "#1";
      const foundTxt = t.discoveryDone > 0 ? ` (+${t.discoveryFound || 0} new)` : "";
      ui.tourDiscoveryStatus.textContent = `Last ID scan: started ${startedAt} → stopped at #${t.idScanCursor} (next: #${t.idScanCursor + 1})${foundTxt}`;
    } else if (t.discoveryDone > 0) {
      ui.tourDiscoveryStatus.hidden = false;
      const prog = t.discoveryTotal > 0 ? `${t.discoveryDone}/${t.discoveryTotal}` : `${t.discoveryDone} checked`;
      ui.tourDiscoveryStatus.textContent = `${t.discoveryLabel || "Done"}: ${prog} (+${t.discoveryFound || 0} new)`;
    } else {
      ui.tourDiscoveryStatus.hidden = true;
    }
  }
  // Auto-populate Start ID with saved resume cursor when user isn't editing it
  if (ui.tourScanStartId && !discRunning && t.idScanCursor > 0 && document.activeElement !== ui.tourScanStartId && !state.tourStartIdManuallyEdited) {
    ui.tourScanStartId.value = String(t.idScanCursor + 1);
  }

  const visible = getVisibleTourRooms();
  const MAX_TOUR_ROWS = 300;
  const shown = visible.length > MAX_TOUR_ROWS ? visible.slice(0, MAX_TOUR_ROWS) : visible;
  const frag = document.createDocumentFragment();
  for (const r of shown) {
    const row = document.createElement("tr");

    const chkCell = document.createElement("td");
    chkCell.style.textAlign = "center";
    const isLocked = r.door === "closed" || r.door === "password";
    const chk = document.createElement("input");
    chk.type = "checkbox";
    chk.checked = !isLocked && !!r.selected;
    chk.disabled = isLocked;
    if (isLocked) chk.title = `Cannot enter (${r.door})`;
    chk.addEventListener("change", async () => {
      const api = backend();
      if (api) await api.SetTourRoomSelected(r.roomId, !!chk.checked);
    });
    chkCell.appendChild(chk);
    row.appendChild(chkCell);

    addCell(row, `${r.name || "Room #" + r.roomId} (#${r.roomId})`);
    addCell(row, r.owner || "—");
    const doorTag = r.door && r.door !== "open" ? ` • ${r.door}` : "";
    const capText = r.maxUsers > 0 ? `${r.userCount}/${r.maxUsers}` : `${r.userCount}`;
    addCell(row, `${capText}${doorTag}`, "num");
    addCell(row, r.lastScanned ? `${r.status || "Done"} • ${r.lastScanned}` : (r.status || "Pending"));

    const actCell = document.createElement("td");
    const btns = document.createElement("div");
    btns.className = "inline-btns";
    const goBtn = document.createElement("button");
    goBtn.type = "button";
    goBtn.className = "small";
    goBtn.textContent = "Go";
    goBtn.addEventListener("click", async () => {
      const api = backend();
      if (!api) return;
      try { await api.GoToRoom(r.roomId); showToast(`Going to ${r.name || "#" + r.roomId}…`); } catch (e) { showToast(String(e)); }
    });
    const rmBtn = document.createElement("button");
    rmBtn.type = "button";
    rmBtn.className = "small secondary";
    rmBtn.textContent = "×";
    rmBtn.title = "Remove from list";
    rmBtn.addEventListener("click", async () => {
      const api = backend();
      if (api) await api.RemoveTourRoom(r.roomId);
    });
    btns.append(goBtn, rmBtn);
    actCell.appendChild(btns);
    row.appendChild(actCell);

    frag.appendChild(row);
  }
  if (visible.length > MAX_TOUR_ROWS) {
    const moreTr = document.createElement("tr");
    const moreTd = document.createElement("td");
    moreTd.colSpan = 6;
    moreTd.style.textAlign = "center";
    moreTd.style.opacity = "0.75";
    moreTd.textContent = `Showing first ${MAX_TOUR_ROWS} of ${visible.length} rooms (Select Visible still selects all ${visible.length} matching open rooms) — use filter to narrow down`;
    moreTr.appendChild(moreTd);
    frag.appendChild(moreTr);
  }
  ui.tourRows.replaceChildren(frag);
  ui.tourEmpty.hidden = visible.length !== 0;
}

// --- MESSENGER VIEW ---

function renderMessenger() {
  const list = (state.suite && state.suite.messenger) || [];
  ui.navMsgCount.textContent = String(list.length);
  const q = ui.msgSearch.value.trim().toLowerCase();
  const visible = list.filter(m => !q || `${m.sender} ${m.text} ${m.kind}`.toLowerCase().includes(q));
  const frag = document.createDocumentFragment();
  for (const m of visible) {
    const row = document.createElement("tr");
    addCell(row, m.timestamp, "num");
    const kc = document.createElement("td");
    const pill = document.createElement("span");
    pill.className = `kind-pill ${m.kind}`;
    pill.textContent = m.kind;
    kc.appendChild(pill);
    row.appendChild(kc);
    addCell(row, m.sender);
    addCell(row, m.text);
    frag.appendChild(row);
  }
  ui.msgRows.replaceChildren(frag);
  ui.msgEmpty.hidden = visible.length !== 0;
}

// --- POLLING ---

let pollTick = 0;

async function refresh(forceAll = false) {
  const api = backend();
  if (!api || state.loading) return;
  const generation = state.generation;
  state.loading = true;
  pollTick++;
  const view = state.view || "packets";
  const slowTick = forceAll || pollTick === 1 || (pollTick % 6 === 0);
  const suiteViews = new Set(["inventory", "trade", "furni", "moderation", "market", "bobba", "flips", "messenger"]);
  const needSuite = forceAll || slowTick || suiteViews.has(view);
  const needTour = forceAll || slowTick || view === "tour" || !!(state.tour && (state.tour.running || state.tour.discoveryRunning));
  const needStallFinder = forceAll || pollTick === 1 || view === "stallfinder" || !!(state.stallModalClass);
  const needRoom = forceAll || slowTick || view === "room" || view === "trade" || view === "packets";
  try {
    const [status, incoming, room, suite, tour, stallFinder] = await Promise.all([
      api.GetStatus(),
      api.GetPackets(state.lastID),
      needRoom ? api.GetRoomState() : Promise.resolve(null),
      needSuite ? api.GetSuiteState() : Promise.resolve(null),
      needTour ? api.GetTourState() : Promise.resolve(null),
      (needStallFinder && api.GetStallFinderState) ? api.GetStallFinderState() : Promise.resolve(null)
    ]);
    if (generation !== state.generation) return;
    state.status = status || {};
    if (Array.isArray(incoming) && incoming.length) {
      state.packets.push(...incoming);
      if (state.packets.length > 2000) state.packets.splice(0, state.packets.length - 2000);
      for (const packet of incoming) state.lastID = Math.max(state.lastID, Number(packet.id) || 0);
      if (view === "packets") renderPackets();
    }
    if (room) {
      state.room = room;
      if (view === "room") {
        renderRoomUsers();
        renderFeed();
      }
      if (view === "trade") renderTrade();
    }
    if (suite) {
      state.suite = suite;
      if (suite.lastAutoRemovedSeq && suite.lastAutoRemovedSeq > state.lastAutoRemovedSeq) {
        state.lastAutoRemovedSeq = suite.lastAutoRemovedSeq;
        if (suite.lastAutoRemovedMsg) showToast(suite.lastAutoRemovedMsg);
      }
      renderCurrencies();
      if (view === "inventory") renderInventory();
      if (view === "trade") renderTradeHand();
      if (view === "furni") renderFurni();
      if (view === "moderation") renderModeration();
      if (view === "market") renderMarket();
      if (view === "flips") renderFlips();
      if (view === "messenger") renderMessenger();
      // Keep sidebar counts fresh even when on another tab
      if (ui.navMarketCount) ui.navMarketCount.textContent = String((suite.market || []).length);
      if (ui.navFlipsCount) ui.navFlipsCount.textContent = String((suite.marketFlips || []).length);
    }
    if (stallFinder) {
      state.stallFinder = stallFinder;
      if (ui.navStallFinderCount) ui.navStallFinderCount.textContent = String(stallFinder.totalCount || stallFinder.currentRoomCount || 0);
      if (view === "stallfinder") renderStallFinder();
      else if (state.stallModalClass) renderStallModal();
    }
    if (tour) {
      state.tour = tour;
      if (ui.navTourCount) ui.navTourCount.textContent = tour.running ? "LIVE" : String(tour.totalCount || 0);
      if (view === "tour") renderTour();
    }
    renderStatus();
  } catch (error) {
    ui.connection.textContent = `Backend error: ${error}`;
  } finally {
    state.loading = false;
  }
}

// --- EVENT LISTENERS ---

ui.pause.addEventListener("click", async () => { const api = backend(); if (!api) return; state.status = await api.TogglePaused(); renderStatus(); });
ui.clear.addEventListener("click", async () => {
  const api = backend(); if (!api) return;
  state.generation++; state.status = await api.ClearPackets();
  state.packets = []; state.selectedID = null; state.details = null;
  renderStatus(); renderPackets(); renderDetails();
});
ui.direction.addEventListener("change", renderPackets);
ui.filter.addEventListener("input", renderPackets);

ui.copyDecoded.addEventListener("click", async () => {
  if (!state.details || !state.details.decoded) return;
  try { await navigator.clipboard.writeText(state.details.decoded.text || ""); ui.copyDecoded.textContent = "Copied"; } catch (_) { }
  setTimeout(() => { ui.copyDecoded.textContent = "Copy decoded"; }, 1200);
});
ui.copy.addEventListener("click", async () => {
  if (!state.details) return;
  try { await navigator.clipboard.writeText(state.details.hex); ui.copy.textContent = "Copied"; } catch (_) { }
  setTimeout(() => { ui.copy.textContent = "Copy hex"; }, 1200);
});

ui.refreshCurrBtn.addEventListener("click", async () => { const api = backend(); if (api) { try { await api.RefreshCurrencies(); showToast("Requested balances"); } catch (e) { showToast(String(e)); } } });
async function doRefreshUsers() { const api = backend(); if (api) { try { await api.RefreshRoomUsers(); showToast("Requested room users"); } catch (e) { showToast(String(e)); } } }
ui.refreshUsersBtn.addEventListener("click", doRefreshUsers);
ui.quickRefreshUsers.addEventListener("click", doRefreshUsers);
ui.quickWave.addEventListener("click", async () => { const api = backend(); if (api) { try { await api.SendWave(); showToast("Waved!"); } catch (e) { showToast(String(e)); } } });

if (ui.exportMarketBundleBtn) {
  ui.exportMarketBundleBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.ExportMarketBundle) return;
    try {
      const res = await api.ExportMarketBundle();
      if (res && res.path) {
        showToast(`Exported bundle (${res.marketCount} offers, ${res.bobbaCount} Bobba, ${res.tourRoomCount} rooms, ${res.furniCount || 0} Stall Finder IDs)`);
      }
    } catch (e) {
      showToast(`Export bundle failed: ${e}`);
    }
  });
}

if (ui.importMarketBundleBtn) {
  ui.importMarketBundleBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.ImportMarketBundle) return;
    if (!window.confirm("Import a shared Market Bundle? This will replace your current Market Watcher offers, Bobba Values, Profit Flips archives, Room Tour list, and Stall Finder IDs.")) return;
    try {
      const res = await api.ImportMarketBundle();
      if (res && res.path) {
        state.selectedFlipKey = null;
        await loadSavedBobbaValues();
        await refresh();
        showToast(`Loaded bundle: ${res.marketCount} offers, ${res.bobbaCount} Bobba, ${res.tourRoomCount} rooms, ${res.furniCount || 0} Stall Finder IDs`);
      }
    } catch (e) {
      showToast(`Import bundle failed: ${e}`);
    }
  });
}

async function doTradeAction(action, label) { const api = backend(); if (api) { try { await api.TradeAction(action); showToast(label); } catch (e) { showToast(String(e)); } } }
ui.quickCloseTrade.addEventListener("click", () => doTradeAction("close", "Sent Close Trade"));
ui.btnTradeAccept.addEventListener("click", () => doTradeAction("accept", "Sent Trade Accept"));
ui.btnTradeConfirm.addEventListener("click", () => doTradeAction("confirm", "Sent Trade Confirm"));
ui.btnTradeUnaccept.addEventListener("click", () => doTradeAction("unaccept", "Sent Trade Unaccept"));
ui.btnTradeClose.addEventListener("click", () => doTradeAction("close", "Sent Close Trade"));

ui.userFilter.addEventListener("input", renderRoomUsers);
ui.userKindFilter.addEventListener("change", renderRoomUsers);
ui.btnTradeUser.addEventListener("click", () => triggerOpenTrade(getSelectedUser()));
ui.btnCopyUser.addEventListener("click", async () => { const u = getSelectedUser(); if (u) { try { await navigator.clipboard.writeText(u.username); showToast(`Copied ${u.username}`); } catch (_) { } } });
ui.btnCopyUserIDs.addEventListener("click", async () => { const u = getSelectedUser(); if (u) { try { await navigator.clipboard.writeText(`${u.username} chatID=${u.chatId} tradeID=${u.tradeId}`); showToast("Copied IDs"); } catch (_) { } } });
ui.btnKickUser.addEventListener("click", async () => { const api = backend(); const u = getSelectedUser(); if (api && u) { try { await api.KickUser(u.username); showToast(`Kicked ${u.username}`); } catch (e) { showToast(String(e)); } } });
ui.btnBanUser.addEventListener("click", async () => { const api = backend(); const u = getSelectedUser(); if (api && u) { try { await api.BanUser(u.username); showToast(`Room-banned ${u.username}`); } catch (e) { showToast(String(e)); } } });
ui.btnWatchUser.addEventListener("click", async () => { const api = backend(); const u = getSelectedUser(); if (api && u) { await api.AddWatchlistUser(u.username); showToast(`Added ${u.username} to watchlist`); } });

async function sendWhisper() {
  const api = backend(); const u = getSelectedUser(); const msg = ui.whisperInput.value.trim();
  if (!api || !u || !msg) return;
  try { await api.SendRoomChat("whisper", u.username, msg); ui.whisperInput.value = ""; showToast(`Whispered ${u.username}`); } catch (e) { showToast(String(e)); }
}
ui.btnWhisperSend.addEventListener("click", sendWhisper);
ui.whisperInput.addEventListener("keydown", e => { if (e.key === "Enter") sendWhisper(); });

async function sendRoomChat() {
  const api = backend(); const msg = ui.roomChatInput.value.trim();
  if (!api || !msg) return;
  try { await api.SendRoomChat(ui.roomChatMode.value, "", msg); ui.roomChatInput.value = ""; } catch (e) { showToast(String(e)); }
}
ui.roomChatSend.addEventListener("click", sendRoomChat);
ui.roomChatInput.addEventListener("keydown", e => { if (e.key === "Enter") sendRoomChat(); });

ui.refreshInvBtn.addEventListener("click", async () => { const api = backend(); if (api) { try { await api.RefreshInventory(); showToast("Requested hand inventory"); } catch (e) { showToast(String(e)); } } });
ui.tradeRefreshHandBtn.addEventListener("click", async () => { const api = backend(); if (api) { try { await api.RefreshInventory(); showToast("Requested hand inventory"); } catch (e) { showToast(String(e)); } } });
ui.tradeHandSearch.addEventListener("input", renderTradeHand);
ui.invSearch.addEventListener("input", renderInventory);
ui.furniFilter.addEventListener("change", renderFurni);
ui.furniSearch.addEventListener("input", renderFurni);
if (ui.stallFinderRoomOnly) ui.stallFinderRoomOnly.addEventListener("change", renderStallFinder);
if (ui.stallFinderSearch) ui.stallFinderSearch.addEventListener("input", renderStallFinder);
if (ui.stallModalClose) ui.stallModalClose.addEventListener("click", closeStallFinderModal);
if (ui.stallModal) {
  ui.stallModal.addEventListener("click", ev => {
    if (ev.target === ui.stallModal) closeStallFinderModal();
  });
}
if (ui.stallModalRefresh) {
  ui.stallModalRefresh.addEventListener("click", () => {
    if (state.stallModalItem) openStallFinderModal(state.stallModalItem, true);
  });
}
document.addEventListener("keydown", ev => {
  if (ev.key === "Escape" && state.stallModalClass) closeStallFinderModal();
});
if (ui.scanRoomFurniStallsBtn) {
  ui.scanRoomFurniStallsBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.QueryFurniStallsList) return;
    const targets = getVisibleStallFinderItems().map(it => ({ kind: it.kind, objectId: it.objectId }));
    if (!targets.length) return;
    try {
      const n = await api.QueryFurniStallsList(targets);
      if (ui.stopRoomFurniStallsBtn) ui.stopRoomFurniStallsBtn.hidden = false;
      showToast(`Scanning hotel stalls for ${n} item${n === 1 ? "" : "s"} (~1/sec)…`);
    } catch (e) {
      showToast(String(e));
    }
  });
}
if (ui.scanBuyStandStallsBtn) {
  ui.scanBuyStandStallsBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.QueryFurniStallsList) return;
    const items = (state.stallFinder && state.stallFinder.items) || [];
    const targets = items.filter(it => it.buyStandBest > 0).map(it => ({ kind: it.kind, objectId: it.objectId }));
    if (!targets.length) {
      showToast("No saved items with active cash buy-stands yet");
      return;
    }
    try {
      const n = await api.QueryFurniStallsList(targets);
      if (ui.stopRoomFurniStallsBtn) ui.stopRoomFurniStallsBtn.hidden = false;
      showToast(`Sniping hotel stalls for ${n} liquid buy-stand item${n === 1 ? "" : "s"} (~1/sec)…`);
    } catch (e) {
      showToast(String(e));
    }
  });
}
if (ui.scanBobbaStallsBtn) {
  ui.scanBobbaStallsBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.QueryFurniStallsList) return;
    const items = (state.stallFinder && state.stallFinder.items) || [];
    const targets = items.filter(it => it.bobbaValue > 0).map(it => ({ kind: it.kind, objectId: it.objectId }));
    if (!targets.length) {
      showToast("No saved items with Bobba values yet");
      return;
    }
    try {
      const n = await api.QueryFurniStallsList(targets);
      if (ui.stopRoomFurniStallsBtn) ui.stopRoomFurniStallsBtn.hidden = false;
      showToast(`Scanning hotel stalls for ${n} Bobba rare${n === 1 ? "" : "s"} (~1/sec)…`);
    } catch (e) {
      showToast(String(e));
    }
  });
}
if (ui.stopRoomFurniStallsBtn) {
  ui.stopRoomFurniStallsBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.StopFurniStallScan) return;
    await api.StopFurniStallScan();
    ui.stopRoomFurniStallsBtn.hidden = true;
    showToast("Stopped room furni stall lookup");
  });
}
ui.feedKind.addEventListener("change", renderFeed);
ui.feedSearch.addEventListener("input", renderFeed);
ui.clearFeedBtn.addEventListener("click", async () => { const api = backend(); if (api) { await api.ClearChatFeed(); state.room.chatFeed = []; renderFeed(); } });

ui.refreshBansBtn.addEventListener("click", async () => { const api = backend(); if (api) { try { await api.RefreshBannedUsers(); showToast("Requested room ban list"); } catch (e) { showToast(String(e)); } } });
ui.watchAddBtn.addEventListener("click", async () => { const api = backend(); const name = ui.watchAddInput.value.trim(); if (api && name) { await api.AddWatchlistUser(name); ui.watchAddInput.value = ""; showToast(`Watching ${name}`); } });
ui.marketSearch.addEventListener("input", renderMarket);
ui.marketSort.addEventListener("change", renderMarket);
if (ui.belowBobbaOnly) ui.belowBobbaOnly.addEventListener("change", renderMarket);
ui.scanStallsBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  if (state.suite && state.suite.scanningStalls) {
    await api.StopStallScan();
    showToast("Stopped stand scan");
    return;
  }
  try {
    await api.ScanRoomStalls();
    showToast("Scanning all market stands in room…");
  } catch (e) {
    showToast(String(e));
  }
});
ui.autoScanStalls.addEventListener("change", async () => {
  const api = backend();
  if (!api) return;
  const enabled = !!ui.autoScanStalls.checked;
  await api.SetAutoScanStalls(enabled);
  showToast(enabled ? "Auto-scan stands enabled" : "Auto-scan stands disabled");
});
ui.scanBobbaValuesBtn.addEventListener("click", scanBobbaValues);
ui.importBobbaValuesBtn.addEventListener("click", importBobbaValuesCsv);
ui.exportBobbaValuesBtn.addEventListener("click", exportBobbaValuesCsv);
if (ui.clearBobbaValuesBtn) ui.clearBobbaValuesBtn.addEventListener("click", clearBobbaValues);
ui.bobbaValuesSearch.addEventListener("input", renderBobbaValues);
ui.clearMarketBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  const count = ((state.suite && state.suite.market) || []).length;
  const ok = window.confirm(
    count > 0
      ? `Archive your ${count} recorded market items into a saved snapshot and start a fresh list?\n\nYou can restore or compare this snapshot anytime from the Snapshots dropdown.`
      : "Clear the recorded market list?"
  );
  if (!ok) return;
  try {
    const meta = await api.ArchiveAndClearMarket();
    state.suite.market = [];
    state.suite.marketFlips = [];
    renderMarket();
    renderFlips();
    await refreshSnapshots();
    showToast(meta && meta.id ? `Archived to snapshot "${meta.label}" and cleared` : "Cleared recorded market");
  } catch (e) {
    showToast(`Archive failed: ${e}`);
  }
});

async function refreshSnapshots() {
  const api = backend();
  if (!api || !ui.snapSelect) return;
  try {
    const list = (await api.ListMarketSnapshots()) || [];
    const prev = ui.snapSelect.value;
    ui.snapSelect.innerHTML = "";
    if (!list.length) {
      const opt = document.createElement("option");
      opt.value = "";
      opt.textContent = "Saved snapshots (none yet)";
      ui.snapSelect.appendChild(opt);
      ui.compareSnapBtn.disabled = true;
      ui.restoreSnapBtn.disabled = true;
      return;
    }
    for (const s of list) {
      const opt = document.createElement("option");
      opt.value = s.id;
      opt.textContent = `${s.label} • ${s.itemCount} items (${s.roomCount} rooms)`;
      ui.snapSelect.appendChild(opt);
    }
    if (prev && list.some(s => s.id === prev)) {
      ui.snapSelect.value = prev;
    }
    ui.compareSnapBtn.disabled = !ui.snapSelect.value;
    ui.restoreSnapBtn.disabled = !ui.snapSelect.value;
  } catch (_) { }
}

ui.saveSnapBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  try {
    const meta = await api.SaveMarketSnapshot("");
    await refreshSnapshots();
    showToast(`Saved snapshot "${meta.label}" (${meta.itemCount} items)`);
  } catch (e) {
    showToast(`Save failed: ${e}`);
  }
});

ui.compareSnapBtn.addEventListener("click", async () => {
  const api = backend();
  const id = ui.snapSelect && ui.snapSelect.value;
  if (!api || !id) return;
  try {
    const rows = (await api.CompareMarketSnapshot(id)) || [];
    const frag = document.createDocumentFragment();
    for (const r of rows) {
      const tr = document.createElement("tr");
      const stCell = document.createElement("td");
      const pill = document.createElement("span");
      pill.className = r.status === "dropped" ? "kind-pill dice" : (r.status === "increased" ? "kind-pill shout" : "kind-pill chat");
      pill.textContent = r.status.toUpperCase();
      stCell.appendChild(pill);
      tr.appendChild(stCell);

      const diffCell = document.createElement("td");
      if (r.diff !== 0) {
        const dp = document.createElement("span");
        dp.className = r.diff < 0 ? "profit-pill" : "spread-pill";
        dp.textContent = r.diff < 0 ? `${r.diff}c` : `+${r.diff}c`;
        diffCell.appendChild(dp);
      } else {
        diffCell.textContent = "—";
      }
      tr.appendChild(diffCell);

      tr.appendChild(makeItemCell(r.itemName || r.className, r.className || r.itemName, r.colorHex, r.className));

      addCell(tr, r.oldPrice || "—");
      addCell(tr, r.newPrice || "—");
      addCell(tr, r.roomName || (r.roomId ? `Room #${r.roomId}` : "—"));
      frag.appendChild(tr);
    }
    ui.compareRows.replaceChildren(frag);
    ui.compareEmpty.hidden = rows.length !== 0;
    ui.marketLivePanel.hidden = true;
    ui.marketComparePanel.hidden = false;
    ui.closeCompareBtn.hidden = false;
  } catch (e) {
    showToast(`Compare failed: ${e}`);
  }
});

ui.closeCompareBtn.addEventListener("click", () => {
  ui.marketComparePanel.hidden = true;
  ui.marketLivePanel.hidden = false;
  ui.closeCompareBtn.hidden = true;
});

ui.restoreSnapBtn.addEventListener("click", async () => {
  const api = backend();
  const id = ui.snapSelect && ui.snapSelect.value;
  if (!api || !id) return;
  if (!window.confirm("Restore this snapshot into your live Market Watcher list? (Current unsaved live items will be replaced.)")) return;
  try {
    const n = await api.RestoreMarketSnapshot(id);
    ui.marketComparePanel.hidden = true;
    ui.marketLivePanel.hidden = false;
    ui.closeCompareBtn.hidden = true;
    showToast(`Restored ${n} items from snapshot`);
  } catch (e) {
    showToast(`Restore failed: ${e}`);
  }
});

ui.exportSnapBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  const id = (ui.snapSelect && ui.snapSelect.value) || "";
  try {
    const savedPath = await api.ExportMarketSnapshot(id);
    if (savedPath) {
      showToast(`Exported snapshot to ${savedPath}`);
    }
  } catch (e) {
    showToast(`Export failed: ${e}`);
  }
});

ui.importSnapBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  try {
    const meta = await api.ImportMarketSnapshot();
    if (meta && meta.id) {
      await refreshSnapshots();
      ui.snapSelect.value = meta.id;
      ui.compareSnapBtn.disabled = false;
      ui.restoreSnapBtn.disabled = false;
      showToast(`Imported "${meta.label}" (${meta.itemCount} items) — click Restore or Compare`);
    }
  } catch (e) {
    showToast(`Import failed: ${e}`);
  }
});
if (ui.flipsKind) ui.flipsKind.addEventListener("change", () => { state.selectedFlipKey = null; renderFlips(); });
if (ui.flipsSort) ui.flipsSort.addEventListener("change", () => { state.selectedFlipKey = null; renderFlips(); });
if (ui.flipsLiquidOnly) ui.flipsLiquidOnly.addEventListener("change", () => { state.selectedFlipKey = null; renderFlips(); });
if (ui.flipsSectionBar) {
  ui.flipsSectionBar.querySelectorAll("button[data-flip-section]").forEach(btn => {
    btn.addEventListener("click", () => {
      if (ui.flipsKind) ui.flipsKind.value = btn.dataset.flipSection;
      state.selectedFlipKey = null;
      renderFlips();
    });
  });
}
if (ui.flipsShowArchived) ui.flipsShowArchived.addEventListener("change", () => { state.selectedFlipKey = null; renderFlips(); });
ui.flipsSearch.addEventListener("input", renderFlips);
ui.refreshFlipsBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  try {
    const fresh = await api.RefreshProfitFlips();
    if (fresh) {
      state.suite = fresh;
      renderMarket();
      renderFlips();
      const offers = (fresh.market || []).length;
      const flips = (fresh.marketFlips || []).length;
      showToast(`Rescanned ${offers} offers — ${flips} profit flip${flips === 1 ? "" : "s"} found`);
    }
  } catch (e) {
    showToast(`Refresh failed: ${e}`);
  }
});
ui.tourSearchBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  try {
    await api.SearchMarketRooms(ui.tourKeywords.value);
    showToast("Searching Navigator for matching rooms…");
  } catch (e) { showToast(String(e)); }
});
if (ui.tourDeepSweepBtn) {
  ui.tourDeepSweepBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.DeepSearchRooms) return;
    try {
      const n = await api.DeepSearchRooms();
      showToast(`Deep Sweep started (${n} queries across keywords, A–Z & 0–9)…`);
    } catch (e) { showToast(String(e)); }
  });
}
if (ui.tourCrawlOwnersBtn) {
  ui.tourCrawlOwnersBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.CrawlKnownOwners) return;
    try {
      const n = await api.CrawlKnownOwners();
      showToast(`Crawling ${n} known room owners for all their other rooms…`);
    } catch (e) { showToast(String(e)); }
  });
}
if (ui.tourScanStartId) {
  ui.tourScanStartId.addEventListener("input", () => { state.tourStartIdManuallyEdited = true; });
}
if (ui.tourScanIdsBtn) {
  ui.tourScanIdsBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.ScanRoomIDRange) return;
    const startId = parseInt(ui.tourScanStartId && ui.tourScanStartId.value, 10) || 0;
    const endId = parseInt(ui.tourScanEndId && ui.tourScanEndId.value, 10) || 0;
    const visitNew = !!(ui.tourScanVisitNew && ui.tourScanVisitNew.checked);
    state.tourStartIdManuallyEdited = false;
    try {
      await api.ScanRoomIDRange(startId, endId, visitNew);
      const fromLabel = startId <= 0 ? 1 : startId;
      const toLabel = endId <= 0 ? "∞" : endId;
      showToast(visitNew
        ? `Hunt & Visit started (#${fromLabel}–${toLabel}): entering each new open room as found…`
        : `Continuous ID scan started (#${fromLabel}–${toLabel}) via GETFLATINFO…`);
    } catch (e) { showToast(String(e)); }
  });
}
if (ui.tourStopDiscoveryBtn) {
  ui.tourStopDiscoveryBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.StopRoomDiscovery) return;
    await api.StopRoomDiscovery();
    showToast("Room discovery stopped");
  });
}
ui.tourStartBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  if (state.tour && state.tour.running) {
    await api.StopAutoTour();
    showToast("Stopped Auto-Tour");
    return;
  }
  try {
    await api.StartAutoTour();
    showToast("Auto-Tour started!");
  } catch (e) { showToast(String(e)); }
});
if (ui.tourSkipMinutes) {
  ui.tourSkipMinutes.addEventListener("change", async () => {
    const api = backend();
    if (!api || !api.SetTourSkipMinutes) return;
    const mins = parseInt(ui.tourSkipMinutes.value, 10) || 0;
    await api.SetTourSkipMinutes(mins);
    showToast(mins > 0 ? `Auto-Tour will skip rooms scanned in the last ${mins} min` : "Auto-Tour will rescan all selected rooms");
  });
}
if (ui.tourResetScansBtn) {
  ui.tourResetScansBtn.addEventListener("click", async () => {
    const api = backend();
    if (!api || !api.ResetTourScans) return;
    await api.ResetTourScans();
    showToast("Reset scan timestamps — all selected rooms ready to scan");
  });
}
ui.tourFilter.addEventListener("change", renderTour);
ui.tourFilterText.addEventListener("input", renderTour);
ui.tourSelectVisBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  const ids = getVisibleTourRooms()
    .filter(r => !r.door || r.door === "open")
    .map(r => r.roomId);
  await api.SelectTourRoomsBulk(ids, true);
  showToast(`Selected ${ids.length} open room${ids.length === 1 ? "" : "s"}`);
});
ui.tourUnselectAllBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  const ids = ((state.tour && state.tour.rooms) || []).map(r => r.roomId);
  await api.SelectTourRoomsBulk(ids, false);
  showToast("Unselected all rooms");
});
ui.tourAddBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  const id = parseInt(ui.tourAddId.value, 10) || 0;
  try {
    await api.AddTourRoomManual(id, "");
    ui.tourAddId.value = "";
    showToast(`Added Room #${id}`);
  } catch (e) { showToast(String(e)); }
});
ui.tourClearBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  if (!window.confirm("Clear all rooms from the Room Tour list?")) return;
  await api.ClearTourRooms();
  showToast("Cleared room tour list");
});
ui.msgSearch.addEventListener("input", renderMessenger);
ui.clearMsgBtn.addEventListener("click", async () => { const api = backend(); if (api) { await api.ClearMessengerLog(); state.suite.messenger = []; renderMessenger(); } });

renderStatus(); renderPackets(); renderDetails(); renderRoomUsers(); renderFeed(); renderTrade(); renderBobbaValues();
loadSavedBobbaValues();
refresh();
refreshSnapshots();
setInterval(refresh, 400);
