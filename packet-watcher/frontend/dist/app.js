"use strict";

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
  tradeQtyByKey: {},
  lastTradeHandSig: ""
};

const el = id => document.getElementById(id);
const ui = {
  connection: el("connection"), badge: el("statusBadge"), toast: el("toast"),
  currCredits: el("currCredits"), currHabloons: el("currHabloons"), currStamps: el("currStamps"),
  currFish: el("currFish"), currFarm: el("currFarm"), refreshCurrBtn: el("refreshCurrBtn"),

  navPacketsCount: el("navPacketsCount"), navUsersCount: el("navUsersCount"),
  navTradeState: el("navTradeState"), navInvCount: el("navInvCount"),
  navFurniCount: el("navFurniCount"), navFeedCount: el("navFeedCount"),
  navModCount: el("navModCount"), navMarketCount: el("navMarketCount"), navFlipsCount: el("navFlipsCount"), navTourCount: el("navTourCount"), navMsgCount: el("navMsgCount"),
  quickRefreshUsers: el("quickRefreshUsers"), quickWave: el("quickWave"), quickCloseTrade: el("quickCloseTrade"),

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

  feedKind: el("feedKind"), feedSearch: el("feedSearch"), clearFeedBtn: el("clearFeedBtn"),
  feedWrap: el("feedWrap"), feedRows: el("feedRows"), feedEmpty: el("feedEmpty"),

  refreshBansBtn: el("refreshBansBtn"), watchAddInput: el("watchAddInput"), watchAddBtn: el("watchAddBtn"),
  bannedList: el("bannedList"), watchlistChips: el("watchlistChips"), modAlerts: el("modAlerts"),

  marketSearch: el("marketSearch"), marketSort: el("marketSort"), marketCurrentRoom: el("marketCurrentRoom"),
  bobbaBadge: el("bobbaBadge"), scanStallsBtn: el("scanStallsBtn"), autoScanStalls: el("autoScanStalls"),
  autoBobbaLookup: el("autoBobbaLookup"), belowBobbaOnly: el("belowBobbaOnly"),
  clearMarketBtn: el("clearMarketBtn"), marketRows: el("marketRows"), marketEmpty: el("marketEmpty"),
  saveSnapBtn: el("saveSnapBtn"), snapSelect: el("snapSelect"), compareSnapBtn: el("compareSnapBtn"),
  restoreSnapBtn: el("restoreSnapBtn"), closeCompareBtn: el("closeCompareBtn"),
  marketLivePanel: el("marketLivePanel"), marketComparePanel: el("marketComparePanel"),
  compareRows: el("compareRows"), compareEmpty: el("compareEmpty"),

  flipsKind: el("flipsKind"), flipsSearch: el("flipsSearch"), flipsRows: el("flipsRows"), flipsEmpty: el("flipsEmpty"),

  tourKeywords: el("tourKeywords"), tourSearchBtn: el("tourSearchBtn"), tourStartBtn: el("tourStartBtn"),
  tourStatus: el("tourStatus"), tourFilter: el("tourFilter"), tourFilterText: el("tourFilterText"),
  tourSelectVisBtn: el("tourSelectVisBtn"), tourUnselectAllBtn: el("tourUnselectAllBtn"),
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

    const nameCell = document.createElement("td");
    if (g.colorHex) {
      const dot = document.createElement("span");
      dot.className = "color-dot";
      dot.style.backgroundColor = g.colorHex;
      dot.style.marginRight = "6px";
      nameCell.appendChild(dot);
    }
    nameCell.appendChild(document.createTextNode(g.name));
    row.appendChild(nameCell);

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

    const nameCell = document.createElement("td");
    if (g.colorHex) {
      const dot = document.createElement("span");
      dot.className = "color-dot";
      dot.style.backgroundColor = g.colorHex;
      dot.style.marginRight = "6px";
      nameCell.appendChild(dot);
    }
    nameCell.appendChild(document.createTextNode(g.name));
    row.appendChild(nameCell);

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
    addCell(row, it.isDice ? `🎲 ${it.name}` : it.name);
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
  if (ui.autoBobbaLookup) {
    ui.autoBobbaLookup.checked = !!(state.suite && state.suite.bobbaAutoLookup);
  }
  if (ui.bobbaBadge) {
    const ok = !!(state.suite && state.suite.bobbaConfigured);
    const limited = !!(state.suite && state.suite.bobbaRateLimited);
    const cached = Number((state.suite && state.suite.bobbaCached) || 0);
    const pending = Number((state.suite && state.suite.bobbaPending) || 0);
    if (!ok) {
      ui.bobbaBadge.textContent = "Bobba: No API key";
    } else if (limited) {
      ui.bobbaBadge.textContent = `Bobba: Daily limit (50/50) • ${cached} cached`;
    } else {
      ui.bobbaBadge.textContent = `Bobba: ${cached} cached${pending ? ` (${pending} checking…)` : ""}`;
    }
  }
  ui.marketCurrentRoom.textContent = cur.id
    ? `Room: ${cur.name || "#" + cur.id} (${cur.owner || "—"})`
    : "Room: —";

  const q = ui.marketSearch.value.trim().toLowerCase();
  const belowOnly = !!(ui.belowBobbaOnly && ui.belowBobbaOnly.checked);
  const sortMode = ui.marketSort ? ui.marketSort.value : "newest";
  let visible = list.filter(m => {
    if (belowOnly && !(m.bobbaValue > 0 && m.bobbaDiff > 0)) return false;
    if (!q) return true;
    return `${m.name} ${m.className} ${m.priceText} ${m.stallName} ${m.roomName} ${m.roomOwner} ${m.roomId}`.toLowerCase().includes(q);
  });
  visible = [...visible];
  if (sortMode === "bobba-diff") {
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

    const itemCell = document.createElement("td");
    if (m.colorHex) {
      const dot = document.createElement("span");
      dot.className = "color-dot";
      dot.style.backgroundColor = m.colorHex;
      dot.style.marginRight = "6px";
      itemCell.appendChild(dot);
    }
    itemCell.appendChild(document.createTextNode(m.name || m.className));
    itemCell.title = `${m.name} (${m.className})`;
    row.appendChild(itemCell);

    const priceCell = document.createElement("td");
    const pill = document.createElement("span");
    pill.className = "price-pill";
    pill.textContent = m.priceText || "—";
    priceCell.appendChild(pill);
    row.appendChild(priceCell);

    const bobbaCell = document.createElement("td");
    if (m.bobbaValue > 0) {
      const valEl = document.createElement("div");
      valEl.textContent = `${m.bobbaValue}c`;
      bobbaCell.appendChild(valEl);
      if (m.bobbaDiff > 0) {
        const diffEl = document.createElement("span");
        diffEl.className = "bobba-good";
        diffEl.textContent = `+${m.bobbaDiff}c (${m.bobbaDiffPct}% below)`;
        bobbaCell.appendChild(diffEl);
      } else if (m.bobbaDiff < 0) {
        const diffEl = document.createElement("div");
        diffEl.className = "bobba-over";
        diffEl.textContent = `${m.bobbaDiff}c over`;
        bobbaCell.appendChild(diffEl);
      }
    } else if (!m.isCoinOffer && m.name) {
      const checkBtn = document.createElement("button");
      checkBtn.type = "button";
      checkBtn.className = "small secondary";
      checkBtn.textContent = "Check";
      checkBtn.title = "Look up on Bobba.me";
      checkBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try {
          await api.LookupBobbaItem(m.name);
          showToast(`Checking ${m.name} on Bobba.me…`);
        } catch (e) {
          showToast(String(e));
        }
      });
      bobbaCell.appendChild(checkBtn);
    } else {
      bobbaCell.textContent = "—";
    }
    row.appendChild(bobbaCell);

    addCell(row, m.stallName || `Stand #${m.stallId || "?"}`);

    const roomLabel = m.roomName
      ? `${m.roomName} (${m.roomOwner || "—"} • #${m.roomId})`
      : (m.roomId ? `Room #${m.roomId}` : "Unknown room");
    addCell(row, roomLabel);

    const goCell = document.createElement("td");
    if (m.roomId > 0) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "small";
      btn.textContent = "Go to Room";
      btn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try {
          await api.GoToRoom(m.roomId);
          showToast(`Going to ${m.roomName || "Room #" + m.roomId}…`);
        } catch (err) {
          showToast(`Go to room failed: ${err}`);
        }
      });
      goCell.appendChild(btn);
    } else {
      goCell.textContent = "—";
    }
    row.appendChild(goCell);
    frag.appendChild(row);
  }
  ui.marketRows.replaceChildren(frag);
  ui.marketEmpty.hidden = visible.length !== 0;
}

// --- PROFIT FLIPS / ARBITRAGE VIEW ---

function renderFlips() {
  const list = (state.suite && state.suite.marketFlips) || [];
  ui.navFlipsCount.textContent = String(list.length);
  const kind = ui.flipsKind ? ui.flipsKind.value : "all";
  const q = (ui.flipsSearch ? ui.flipsSearch.value : "").trim().toLowerCase();

  const visible = list.filter(f => {
    if (kind !== "all" && f.kind !== kind) return false;
    if (!q) return true;
    return `${f.itemName} ${f.className} ${f.buyRoomName} ${f.buyRoomOwner} ${f.sellRoomName} ${f.sellRoomOwner}`.toLowerCase().includes(q);
  });

  const frag = document.createDocumentFragment();
  for (const f of visible) {
    const row = document.createElement("tr");

    const typeCell = document.createElement("td");
    const typePill = document.createElement("span");
    typePill.className = f.kind === "arbitrage" ? "kind-pill dice" : "kind-pill chat";
    typePill.textContent = f.kind === "arbitrage" ? "FLIP" : "BOBBA";
    typeCell.appendChild(typePill);
    row.appendChild(typeCell);

    const profCell = document.createElement("td");
    const profPill = document.createElement("span");
    profPill.className = f.kind === "arbitrage" ? "profit-pill" : "bobba-good";
    profPill.textContent = `+${f.profitCredits}c`;
    profCell.appendChild(profPill);
    row.appendChild(profCell);

    const itemCell = document.createElement("td");
    if (f.colorHex) {
      const dot = document.createElement("span");
      dot.className = "color-dot";
      dot.style.backgroundColor = f.colorHex;
      dot.style.marginRight = "6px";
      itemCell.appendChild(dot);
    }
    itemCell.appendChild(document.createTextNode(f.itemName || f.className));
    itemCell.title = `${f.itemName} (${f.className})`;
    row.appendChild(itemCell);

    addCell(row, `${f.buyPriceText} (${f.buyStock}x) • ${f.buyRoomName || "#" + f.buyRoomId}`);
    const sellLabel = f.kind === "arbitrage"
      ? `Pays ${f.sellPriceText} • ${f.sellRoomName || "#" + f.sellRoomId}`
      : `${f.sellPriceText}`;
    addCell(row, sellLabel);

    const actCell = document.createElement("td");
    const btns = document.createElement("div");
    btns.className = "inline-btns";
    const buyBtn = document.createElement("button");
    buyBtn.type = "button";
    buyBtn.className = "small";
    buyBtn.textContent = "Go Buy";
    buyBtn.addEventListener("click", async () => {
      const api = backend();
      if (!api) return;
      try { await api.GoToRoom(f.buyRoomId); showToast(`Going to buy room #${f.buyRoomId}…`); } catch (e) { showToast(String(e)); }
    });
    btns.appendChild(buyBtn);
    if (f.kind === "arbitrage" && f.sellRoomId > 0) {
      const sellBtn = document.createElement("button");
      sellBtn.type = "button";
      sellBtn.className = "small secondary";
      sellBtn.textContent = "Go Sell";
      sellBtn.addEventListener("click", async () => {
        const api = backend();
        if (!api) return;
        try { await api.GoToRoom(f.sellRoomId); showToast(`Going to sell room #${f.sellRoomId}…`); } catch (e) { showToast(String(e)); }
      });
      btns.appendChild(sellBtn);
    }
    actCell.appendChild(btns);
    row.appendChild(actCell);

    frag.appendChild(row);
  }
  ui.flipsRows.replaceChildren(frag);
  ui.flipsEmpty.hidden = visible.length !== 0;
}

// --- ROOM FINDER & AUTO-TOUR VIEW ---

function getVisibleTourRooms() {
  const rooms = (state.tour && state.tour.rooms) || [];
  const mode = ui.tourFilter ? ui.tourFilter.value : "all";
  const q = (ui.tourFilterText ? ui.tourFilterText.value : "").trim().toLowerCase();
  return rooms.filter(r => {
    if (mode === "open" && r.door && r.door !== "open") return false;
    if (mode === "empty" && r.userCount !== 0) return false;
    if (mode === "unscanned" && r.lastScanned) return false;
    if (mode === "selected" && !r.selected) return false;
    if (!q) return true;
    return `${r.name} ${r.owner} ${r.roomId} ${r.description}`.toLowerCase().includes(q);
  });
}

function renderTour() {
  const t = state.tour || { rooms: [], totalCount: 0, selectedCount: 0, running: false, statusText: "" };
  ui.navTourCount.textContent = t.running ? "LIVE" : String(t.totalCount || 0);
  if (ui.tourStartBtn) {
    ui.tourStartBtn.textContent = t.running ? "Stop Auto-Tour" : `Start Auto-Tour (${t.selectedCount || 0})`;
    ui.tourStartBtn.classList.toggle("active", !!t.running);
    ui.tourStartBtn.disabled = !t.running && !(t.selectedCount > 0);
  }
  if (ui.tourStatus) {
    ui.tourStatus.textContent = t.statusText || (t.running ? "Running…" : "Idle");
  }

  const visible = getVisibleTourRooms();
  const frag = document.createDocumentFragment();
  for (const r of visible) {
    const row = document.createElement("tr");

    const chkCell = document.createElement("td");
    chkCell.style.textAlign = "center";
    const chk = document.createElement("input");
    chk.type = "checkbox";
    chk.checked = !!r.selected;
    chk.addEventListener("change", async () => {
      const api = backend();
      if (api) await api.SetTourRoomSelected(r.roomId, !!chk.checked);
    });
    chkCell.appendChild(chk);
    row.appendChild(chkCell);

    addCell(row, `${r.name || "Room #" + r.roomId} (#${r.roomId})`);
    addCell(row, r.owner || "—");
    const doorTag = r.door && r.door !== "open" ? ` • ${r.door}` : "";
    addCell(row, `${r.userCount}/${r.maxUsers || "?"}${doorTag}`, "num");
    addCell(row, r.status || "Pending");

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

async function refresh() {
  const api = backend();
  if (!api || state.loading) return;
  const generation = state.generation;
  state.loading = true;
  try {
    const [status, incoming, room, suite, tour] = await Promise.all([
      api.GetStatus(),
      api.GetPackets(state.lastID),
      api.GetRoomState(),
      api.GetSuiteState(),
      api.GetTourState()
    ]);
    if (generation !== state.generation) return;
    state.status = status || {};
    if (Array.isArray(incoming) && incoming.length) {
      state.packets.push(...incoming);
      if (state.packets.length > 2000) state.packets.splice(0, state.packets.length - 2000);
      for (const packet of incoming) state.lastID = Math.max(state.lastID, Number(packet.id) || 0);
      renderPackets();
    }
    if (room) {
      state.room = room;
      renderRoomUsers();
      renderFeed();
      renderTrade();
    }
    if (suite) {
      state.suite = suite;
      renderCurrencies();
      renderInventory();
      renderTradeHand();
      renderFurni();
      renderModeration();
      renderMarket();
      renderFlips();
      renderMessenger();
    }
    if (tour) {
      state.tour = tour;
      renderTour();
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
  try { await navigator.clipboard.writeText(state.details.decoded.text || ""); ui.copyDecoded.textContent = "Copied"; } catch (_) {}
  setTimeout(() => { ui.copyDecoded.textContent = "Copy decoded"; }, 1200);
});
ui.copy.addEventListener("click", async () => {
  if (!state.details) return;
  try { await navigator.clipboard.writeText(state.details.hex); ui.copy.textContent = "Copied"; } catch (_) {}
  setTimeout(() => { ui.copy.textContent = "Copy hex"; }, 1200);
});

ui.refreshCurrBtn.addEventListener("click", async () => { const api = backend(); if (api) { try { await api.RefreshCurrencies(); showToast("Requested balances"); } catch (e) { showToast(String(e)); } } });
async function doRefreshUsers() { const api = backend(); if (api) { try { await api.RefreshRoomUsers(); showToast("Requested room users"); } catch (e) { showToast(String(e)); } } }
ui.refreshUsersBtn.addEventListener("click", doRefreshUsers);
ui.quickRefreshUsers.addEventListener("click", doRefreshUsers);
ui.quickWave.addEventListener("click", async () => { const api = backend(); if (api) { try { await api.SendWave(); showToast("Waved!"); } catch (e) { showToast(String(e)); } } });

async function doTradeAction(action, label) { const api = backend(); if (api) { try { await api.TradeAction(action); showToast(label); } catch (e) { showToast(String(e)); } } }
ui.quickCloseTrade.addEventListener("click", () => doTradeAction("close", "Sent Close Trade"));
ui.btnTradeAccept.addEventListener("click", () => doTradeAction("accept", "Sent Trade Accept"));
ui.btnTradeConfirm.addEventListener("click", () => doTradeAction("confirm", "Sent Trade Confirm"));
ui.btnTradeUnaccept.addEventListener("click", () => doTradeAction("unaccept", "Sent Trade Unaccept"));
ui.btnTradeClose.addEventListener("click", () => doTradeAction("close", "Sent Close Trade"));

ui.userFilter.addEventListener("input", renderRoomUsers);
ui.userKindFilter.addEventListener("change", renderRoomUsers);
ui.btnTradeUser.addEventListener("click", () => triggerOpenTrade(getSelectedUser()));
ui.btnCopyUser.addEventListener("click", async () => { const u = getSelectedUser(); if (u) { try { await navigator.clipboard.writeText(u.username); showToast(`Copied ${u.username}`); } catch (_) {} } });
ui.btnCopyUserIDs.addEventListener("click", async () => { const u = getSelectedUser(); if (u) { try { await navigator.clipboard.writeText(`${u.username} chatID=${u.chatId} tradeID=${u.tradeId}`); showToast("Copied IDs"); } catch (_) {} } });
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
ui.autoBobbaLookup.addEventListener("change", async () => {
  const api = backend();
  if (!api) return;
  const enabled = !!ui.autoBobbaLookup.checked;
  await api.SetBobbaAutoLookup(enabled);
  showToast(enabled ? "Auto Bobba lookup enabled" : "Auto Bobba lookup paused (manual Check only)");
});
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
  } catch (_) {}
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

      const itemCell = document.createElement("td");
      if (r.colorHex) {
        const dot = document.createElement("span");
        dot.className = "color-dot";
        dot.style.backgroundColor = r.colorHex;
        dot.style.marginRight = "6px";
        itemCell.appendChild(dot);
      }
      itemCell.appendChild(document.createTextNode(r.itemName || r.className));
      tr.appendChild(itemCell);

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
if (ui.flipsKind) ui.flipsKind.addEventListener("change", renderFlips);
ui.flipsSearch.addEventListener("input", renderFlips);
ui.tourSearchBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  try {
    await api.SearchMarketRooms(ui.tourKeywords.value);
    showToast("Searching Navigator for matching rooms…");
  } catch (e) { showToast(String(e)); }
});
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
ui.tourFilter.addEventListener("change", renderTour);
ui.tourFilterText.addEventListener("input", renderTour);
ui.tourSelectVisBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  const ids = getVisibleTourRooms().map(r => r.roomId);
  await api.SelectTourRoomsBulk(ids, true);
  showToast(`Selected ${ids.length} rooms`);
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

renderStatus(); renderPackets(); renderDetails(); renderRoomUsers(); renderFeed(); renderTrade();
refresh();
refreshSnapshots();
setInterval(refresh, 400);
