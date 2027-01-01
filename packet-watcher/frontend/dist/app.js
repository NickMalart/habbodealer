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
  selectedUserChatID: null
};

const el = id => document.getElementById(id);
const ui = {
  connection: el("connection"), badge: el("statusBadge"), toast: el("toast"),
  navPacketsCount: el("navPacketsCount"), navUsersCount: el("navUsersCount"),
  navFeedCount: el("navFeedCount"), navTradeState: el("navTradeState"),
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
  whisperInput: el("whisperInput"), btnWhisperSend: el("btnWhisperSend"),

  feedKind: el("feedKind"), feedSearch: el("feedSearch"), clearFeedBtn: el("clearFeedBtn"),
  feedWrap: el("feedWrap"), feedRows: el("feedRows"), feedEmpty: el("feedEmpty"),

  tradeStatusText: el("tradeStatusText"), tradeLastEvent: el("tradeLastEvent"), tradeOffers: el("tradeOffers"),
  btnTradeAccept: el("btnTradeAccept"), btnTradeConfirm: el("btnTradeConfirm"),
  btnTradeUnaccept: el("btnTradeUnaccept"), btnTradeClose: el("btnTradeClose")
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

function addCell(row, value, className = "") {
  const cell = document.createElement("td");
  cell.textContent = value;
  cell.title = value;
  if (className) cell.className = className;
  row.appendChild(cell);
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
    ui.decodeMode.textContent = "";
    ui.decoded.textContent = "";
    ui.raw.textContent = "";
    ui.hex.textContent = "";
    return;
  }
  const p = details.summary;
  const d = details.decoded || {};
  const truncation = p.truncated ? ` • showing first ${p.capturedSize} bytes` : "";
  const displayName = d.resolvedName || p.name;
  ui.detailMeta.textContent = `${p.direction.toUpperCase()} • ${displayName} • header ${p.header} • ${p.size} bytes${truncation}`;
  if (d.mode) {
    ui.decodeMode.hidden = false;
    ui.decodeMode.textContent = d.mode;
  } else {
    ui.decodeMode.hidden = true;
    ui.decodeMode.textContent = "";
  }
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
  const users = state.room.users || [];
  return users.find(u => u.chatId === state.selectedUserChatID) || null;
}

function renderRoomUsers() {
  const users = state.room.users || [];
  ui.navUsersCount.textContent = String(state.room.userCount || 0);
  const kindFilter = ui.userKindFilter.value;
  const q = ui.userFilter.value.trim().toLowerCase();

  const filtered = users.filter(u => {
    if (kindFilter === "user" && u.kind !== "user") return false;
    if (!q) return true;
    const hay = `${u.username} ${u.chatId} ${u.tradeId} ${u.motto} ${u.badge} ${u.title}`.toLowerCase();
    return hay.includes(q);
  });

  const frag = document.createDocumentFragment();
  for (const u of filtered) {
    const row = document.createElement("tr");
    if (u.chatId === state.selectedUserChatID) row.className = "selected";
    const nameLabel = u.kind === "user" ? u.username : `${u.username} [${u.kind}]`;
    addCell(row, nameLabel);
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
      btn.addEventListener("click", ev => {
        ev.stopPropagation();
        triggerOpenTrade(u);
      });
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
  ui.whisperInput.disabled = !isHuman;
  ui.btnWhisperSend.disabled = !isHuman;

  if (!u) {
    ui.selectedUserKind.hidden = true;
    ui.selectedUserMeta.textContent = "Click any user in the room list to view their details, open a trade, or whisper them.";
    ui.selectedUserDetails.textContent = "";
    return;
  }

  ui.selectedUserKind.hidden = false;
  ui.selectedUserKind.textContent = u.kind;
  ui.selectedUserMeta.textContent = `${u.username} • ChatID ${u.chatId} • TradeID ${u.tradeId}`;
  const lines = [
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
  ];
  ui.selectedUserDetails.textContent = lines.join("\n");
}

async function triggerOpenTrade(u) {
  const api = backend();
  if (!api || !u) return;
  try {
    await api.OpenTrade(u.chatId);
    showToast(`Opened trade with ${u.username} (ChatID ${u.chatId})`);
  } catch (err) {
    showToast(`Trade failed: ${err}`);
  }
}

// --- CHAT & DICE FEED VIEW ---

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

// --- TRADE MONITOR VIEW ---

function renderTrade() {
  const trade = (state.room && state.room.trade) || { status: "No active trade", offers: [] };
  ui.navTradeState.textContent = trade.active ? "LIVE" : "Idle";
  ui.tradeStatusText.textContent = trade.status || "No active trade";
  ui.tradeLastEvent.textContent = trade.lastEvent ? `• ${trade.lastEvent} (${trade.updatedAt || ""})` : "";

  const offers = trade.offers || [];
  if (!offers.length) {
    ui.tradeOffers.innerHTML = `<div class="trade-card"><div class="empty">No active trade offers yet. Open a trade from the Room &amp; Users tab or in-game.</div></div>`;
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
          dot.title = item.colorHex;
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
        const metaParts = [item.kind, item.category, item.className].filter(Boolean);
        sub.textContent = metaParts.join(" • ");

        main.append(nameLine, sub);
        li.append(qty, main);
        list.appendChild(li);
      }
    }
    card.appendChild(list);
    frag.appendChild(card);
  }
  ui.tradeOffers.replaceChildren(frag);
}

// --- POLLING ---

async function refresh() {
  const api = backend();
  if (!api || state.loading) return;
  const generation = state.generation;
  state.loading = true;
  try {
    const [status, incoming, room] = await Promise.all([
      api.GetStatus(),
      api.GetPackets(state.lastID),
      api.GetRoomState()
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
    renderStatus();
  } catch (error) {
    ui.connection.textContent = `Backend error: ${error}`;
  } finally {
    state.loading = false;
  }
}

// --- EVENT LISTENERS ---

ui.pause.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  state.status = await api.TogglePaused();
  renderStatus();
});
ui.clear.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  state.generation++;
  state.status = await api.ClearPackets();
  state.packets = [];
  state.selectedID = null;
  state.details = null;
  renderStatus();
  renderPackets();
  renderDetails();
});
ui.direction.addEventListener("change", renderPackets);
ui.filter.addEventListener("input", renderPackets);

ui.copyDecoded.addEventListener("click", async () => {
  if (!state.details || !state.details.decoded) return;
  try {
    await navigator.clipboard.writeText(state.details.decoded.text || "");
    ui.copyDecoded.textContent = "Copied";
  } catch (_) {
    ui.copyDecoded.textContent = "Copy failed";
  }
  setTimeout(() => { ui.copyDecoded.textContent = "Copy decoded"; }, 1200);
});
ui.copy.addEventListener("click", async () => {
  if (!state.details) return;
  try {
    await navigator.clipboard.writeText(state.details.hex);
    ui.copy.textContent = "Copied";
  } catch (_) {
    ui.copy.textContent = "Copy failed";
  }
  setTimeout(() => { ui.copy.textContent = "Copy hex"; }, 1200);
});

async function doRefreshUsers() {
  const api = backend();
  if (!api) return;
  try {
    await api.RefreshRoomUsers();
    showToast("Requested room user list");
  } catch (err) {
    showToast(`Refresh failed: ${err}`);
  }
}
ui.refreshUsersBtn.addEventListener("click", doRefreshUsers);
ui.quickRefreshUsers.addEventListener("click", doRefreshUsers);

ui.quickWave.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  try {
    await api.SendWave();
    showToast("Waved!");
  } catch (err) {
    showToast(`Wave failed: ${err}`);
  }
});

async function doTradeAction(action, label) {
  const api = backend();
  if (!api) return;
  try {
    await api.TradeAction(action);
    showToast(label);
  } catch (err) {
    showToast(`Trade action failed: ${err}`);
  }
}
ui.quickCloseTrade.addEventListener("click", () => doTradeAction("close", "Sent Close Trade"));
ui.btnTradeAccept.addEventListener("click", () => doTradeAction("accept", "Sent Trade Accept"));
ui.btnTradeConfirm.addEventListener("click", () => doTradeAction("confirm", "Sent Trade Confirm"));
ui.btnTradeUnaccept.addEventListener("click", () => doTradeAction("unaccept", "Sent Trade Unaccept"));
ui.btnTradeClose.addEventListener("click", () => doTradeAction("close", "Sent Close Trade"));

ui.userFilter.addEventListener("input", renderRoomUsers);
ui.userKindFilter.addEventListener("change", renderRoomUsers);
ui.btnTradeUser.addEventListener("click", () => triggerOpenTrade(getSelectedUser()));
ui.btnCopyUser.addEventListener("click", async () => {
  const u = getSelectedUser();
  if (!u) return;
  try { await navigator.clipboard.writeText(u.username); showToast(`Copied ${u.username}`); } catch (_) {}
});
ui.btnCopyUserIDs.addEventListener("click", async () => {
  const u = getSelectedUser();
  if (!u) return;
  try { await navigator.clipboard.writeText(`${u.username} chatID=${u.chatId} tradeID=${u.tradeId}`); showToast("Copied user IDs"); } catch (_) {}
});

async function sendWhisper() {
  const api = backend();
  const u = getSelectedUser();
  const msg = ui.whisperInput.value.trim();
  if (!api || !u || !msg) return;
  try {
    await api.SendRoomChat("whisper", u.username, msg);
    ui.whisperInput.value = "";
    showToast(`Whispered ${u.username}`);
  } catch (err) {
    showToast(`Whisper failed: ${err}`);
  }
}
ui.btnWhisperSend.addEventListener("click", sendWhisper);
ui.whisperInput.addEventListener("keydown", e => { if (e.key === "Enter") sendWhisper(); });

async function sendRoomChat() {
  const api = backend();
  const msg = ui.roomChatInput.value.trim();
  if (!api || !msg) return;
  try {
    await api.SendRoomChat(ui.roomChatMode.value, "", msg);
    ui.roomChatInput.value = "";
  } catch (err) {
    showToast(`Send failed: ${err}`);
  }
}
ui.roomChatSend.addEventListener("click", sendRoomChat);
ui.roomChatInput.addEventListener("keydown", e => { if (e.key === "Enter") sendRoomChat(); });

ui.feedKind.addEventListener("change", renderFeed);
ui.feedSearch.addEventListener("input", renderFeed);
ui.clearFeedBtn.addEventListener("click", async () => {
  const api = backend();
  if (!api) return;
  await api.ClearChatFeed();
  state.room.chatFeed = [];
  renderFeed();
});

renderStatus();
renderPackets();
renderDetails();
renderRoomUsers();
renderFeed();
renderTrade();
refresh();
setInterval(refresh, 400);
