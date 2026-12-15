'use strict';
// SM809 Control — Linux UI for the Holtek 04d9:a09f button-table protocol.
// The visual language and reusable assets come from SM809-Control (MIT).
// Device state is never invented: this firmware has no button-table read-back.

const TOKEN = new URLSearchParams(location.search).get('t') || '';
const $ = s => document.querySelector(s);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const clone = o => JSON.parse(JSON.stringify(o));

async function api(path, body) {
  const opt = { headers: { 'X-Token': TOKEN } };
  if (body !== undefined) {
    opt.method = 'POST';
    opt.headers['Content-Type'] = 'application/json';
    opt.body = JSON.stringify(body);
  }
  const r = await fetch('/api/' + path, opt);
  let j = null;
  try { j = await r.json(); } catch { /* empty */ }
  if (!r.ok) {
    const e = new Error((j && j.error) || ('Request failed (' + r.status + ')'));
    e.code = j && j.code;
    e.status = r.status;
    throw e;
  }
  return j;
}

let themeSettingValue = 'system';
try { themeSettingValue = localStorage.getItem('sm809.theme') || 'system'; } catch { /* ignore */ }
let reported = 0;
function reportError(msg, where) {
  if (++reported > 20) return;
  fetch('/api/client-error', {
    method: 'POST', headers: { 'X-Token': TOKEN, 'Content-Type': 'application/json' },
    body: JSON.stringify({ message: String(msg).slice(0, 4000), where: (where || '') }),
  }).catch(() => {});
}
window.addEventListener('error', e => reportError((e.error && e.error.stack) || e.message, 'ui'));
window.addEventListener('unhandledrejection', e => reportError((e.reason && e.reason.stack) || e.reason, 'promise'));

function toast(text, err) {
  const d = document.createElement('div');
  d.textContent = text;
  if (err) d.className = 'err';
  $('#toast').appendChild(d);
  setTimeout(() => d.remove(), err ? 7000 : 3800);
}
async function run(fn, okText) {
  try { const r = await fn(); if (okText) toast(okText); return r; }
  catch (e) { toast(e.message, true); return undefined; }
}

let modalOpen = false;
function modal(html, onMount) {
  $('#modalBox').innerHTML = html;
  $('#modal').classList.remove('hidden');
  modalOpen = true;
  if (onMount) onMount($('#modalBox'));
}
function closeModal() {
  $('#modal').classList.add('hidden');
  $('#modalBox').innerHTML = '';
  modalOpen = false;
}
$('#modal').addEventListener('mousedown', e => { if (e.target.id === 'modal') closeModal(); });

function confirmBox(title, text, okLabel, danger) {
  return new Promise(res => {
    modal(`<h2>${esc(title)}</h2><div>${text}</div><div class="foot"><button data-r="0">Cancel</button><button class="${danger ? 'danger' : 'primary'}" data-r="1">${esc(okLabel)}</button></div>`,
      box => box.querySelectorAll('[data-r]').forEach(b => b.onclick = () => { closeModal(); res(b.dataset.r === '1'); }));
  });
}
function promptBox(title, value, okLabel = 'OK') {
  return new Promise(res => {
    modal(`<h2>${esc(title)}</h2><input type="text" id="pb" style="width:100%" value="${esc(value)}"><div class="foot"><button data-r="0">Cancel</button><button class="primary" data-r="1">${esc(okLabel)}</button></div>`,
      box => {
        const inp = box.querySelector('#pb');
        inp.focus(); inp.select();
        const done = ok => { closeModal(); res(ok ? inp.value.trim() : null); };
        inp.onkeydown = e => { if (e.key === 'Enter') done(true); if (e.key === 'Escape') done(false); };
        box.querySelectorAll('[data-r]').forEach(b => b.onclick = () => done(b.dataset.r === '1'));
      });
  });
}

// ---------------------------------------------------------------------------
// theme

function themeSetting() { return themeSettingValue; }
function applyThemeSetting() {
  const setting = themeSetting();
  const light = setting === 'light' || (setting === 'system' && window.matchMedia &&
    window.matchMedia('(prefers-color-scheme: light)').matches);
  document.documentElement.dataset.theme = light ? 'light' : 'dark';
}
if (window.matchMedia) {
  const mq = window.matchMedia('(prefers-color-scheme: light)');
  const fn = () => { if (themeSetting() === 'system') applyThemeSetting(); };
  if (mq.addEventListener) mq.addEventListener('change', fn); else if (mq.addListener) mq.addListener(fn);
}

// ---------------------------------------------------------------------------
// application state

const TABS = [
  { id: 'buttons', label: 'Buttons' },
  { id: 'profiles', label: 'Profiles' },
  { id: 'device', label: 'Device' },
  { id: 'dpi', label: 'DPI', unsupported: 'DPI value configuration' },
  { id: 'lighting', label: 'Lighting', unsupported: 'Lighting configuration' },
  { id: 'performance', label: 'Performance', hint: 'Firmware limits and KDE Plasma OS pointer settings' },
  { id: 'macros', label: 'Macros', hint: 'Software Macro (Host-side) — uinput playback, evdev recording' },
  { id: 'settings', label: 'Settings' },
];
const tabFromStore = (() => { try { return localStorage.getItem('sm809.tab') || 'buttons'; } catch { return 'buttons'; } })();

let S = null;              // /api/all
let draft = null;          // editable copy of the active profile
let dirty = false;
let tab = TABS.some(t => t.id === tabFromStore) ? tabFromStore : 'buttons';
let selLayer = 1;          // 1 or 2
let selSlot = 0;           // 0..15
let selGroup = 'mouse';
let busy = false;
let polling = false;
let osSettings = null;          // last /api/os-settings response
let osSettingsLoading = false;
let osSettingsError = '';
let macroStatus = null;         // last /api/macro/status response
let macroStatusLoading = false;
let macroStatusError = '';
let selMacro = null;            // selected software macro id

function activeProfile() {
  if (!S) return null;
  return S.profiles.find(p => p.id === S.activeProfile) || null;
}
function profileById(id) { return (S && S.profiles.find(p => p.id === id)) || null; }
function layerEntries() { return draft ? draft.layers[selLayer - 1] : []; }
function currentEntry() { return layerEntries()[selSlot] || [0, 0, 0, 0]; }
function layerState() { return S && S.state.layers ? S.state.layers[selLayer - 1] : null; }
function device() { return S ? S.state.device : null; }
function gate() { return device() ? device().writeGate : 'loading'; }
function mockMode() { return !!(S && (S.state.mock || S.mock)); }

// Capture-derived physical button number (1..16) for a 0-based table slot.
function physicalForSlot(i) {
  const pb = (S && S.physicalButtons) ? S.physicalButtons[i] : null;
  return pb ? pb.number : null;
}

// ---------------------------------------------------------------------------
// software macros (host-side; nothing here is written to the mouse)

function macroList() { return (draft && Array.isArray(draft.macros)) ? draft.macros : []; }
function macroById(id) { return macroList().find(m => m.id === id) || null; }
function ensureMacroSelection() {
  if (!macroList().some(m => m.id === selMacro)) {
    selMacro = macroList().length ? macroList()[0].id : null;
  }
}
function newMacroId() {
  return 'm-' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2, 8);
}
function macroKindLabel(k) {
  return ({
    'key-down': 'Key down', 'key-up': 'Key up', 'mouse-down': 'Mouse down',
    'mouse-up': 'Mouse up', 'wheel': 'Wheel', 'delay': 'Delay',
  })[k] || k;
}
function macroKeyLabel(code) {
  for (const g of (S && S.macroKeys) || []) {
    const it = (g.items || []).find(x => x.code === code);
    if (it) return it.label;
  }
  if (code >= 0x110 && code <= 0x117) return 'Mouse button ' + (code - 0x110 + 1);
  return 'key/button ' + code;
}
function macroKeyOptions(selected, mouseOnly) {
  const want = Number(selected || 0);
  const groups = ((S && S.macroKeys) || []).filter(g => mouseOnly ? g.id === 'mouse' : g.id !== 'mouse');
  let found = false;
  let opts = groups.map(g => `<optgroup label="${esc(g.label)}">${g.items.map(it => {
    if (Number(it.code) === want) found = true;
    return `<option value="${it.code}" ${Number(it.code) === want ? 'selected' : ''}>${esc(it.label)}</option>`;
  }).join('')}</optgroup>`).join('');
  if (want && !found) {
    opts = `<option value="${want}" selected>${esc(macroKeyLabel(want))} (not in catalog)</option>` + opts;
  }
  return opts || '<option value="0">—</option>';
}
function macroDurationText(m) {
  let once = 0;
  for (const s of (m.steps || [])) {
    once += Number(s.delayMs || 0) + (s.kind === 'delay' ? Number(s.value || 0) : 0);
  }
  const count = m.repeat && m.repeat.count ? Number(m.repeat.count) : 1;
  const interval = m.repeat && m.repeat.intervalMs ? Number(m.repeat.intervalMs) : 0;
  const total = Number(m.startDelayMs || 0) + once * count + interval * Math.max(0, count - 1);
  if (total < 1000) return total + ' ms';
  const sec = total / 1000;
  return (sec >= 60 ? Math.floor(sec / 60) + 'm ' + Math.round(sec % 60) + 's' : sec.toFixed(sec < 10 ? 2 : 1) + ' s');
}

function adoptActive() {
  const p = activeProfile();
  if (!p) { draft = null; dirty = false; return; }
  draft = clone(p);
  if (!Array.isArray(draft.macros)) draft.macros = [];
  dirty = false;
  if (selSlot < 0 || selSlot > 15) selSlot = 0;
  ensureMacroSelection();
}

async function reloadAll(adopt) {
  const all = await api('all');
  S = all;
  indexActions();
  if (S.state && S.state.theme) {
    themeSettingValue = S.state.theme;
    try { localStorage.setItem('sm809.theme', themeSettingValue); } catch { /* ignore */ }
    applyThemeSetting();
  }
  if (!draft || adopt || !dirty) adoptActive();
  renderAll();
}

async function reloadPreservingDraft() {
  const all = await api('all');
  S = all;
  indexActions();
  if (!draft) adoptActive();
  if (!S.profiles.some(p => p.id === (draft && draft.id))) adoptActive();
  renderAll();
}

async function guardDirty() {
  if (!dirty) return true;
  return confirmBox('Unsaved changes', 'The edits in Buttons have not been saved. They will be discarded. Continue?', 'Discard changes', true);
}

// ---------------------------------------------------------------------------
// code and action helpers

const codeEq = (a, b) => a && b && a[0] === b[0] && a[1] === b[1] && a[2] === b[2] && a[3] === b[3];
const codeKey = c => (c || []).join(',');
const codeHex = c => (c || []).map(x => Number(x).toString(16).padStart(2, '0')).join(' ');

function isClick(e) { return e[0] === 0x01 && e[3] === 0x00 && e[2] >= 0xf0 && e[2] <= 0xf4; }
function isPrimaryClick(e) { return e[0] === 0x01 && e[3] === 0x00 && e[2] >= 0xf0 && e[2] <= 0xf2; }

function comboLabel(mods, key) {
  const p = [];
  if (mods & 1) p.push('Ctrl');
  if (mods & 2) p.push('Shift');
  if (mods & 4) p.push('Alt');
  if (mods & 8) p.push('Win');
  if (key) p.push(keyName(key));
  return p.join('+') || '—';
}

function indexActions() {
  S.fixedByCode = new Map();
  S.groupByCode = new Map();
  for (const g of (S.actions || [])) {
    for (const a of g.items) {
      if (a.kind === 'keyboard' || a.kind === 'rapidfire') continue;
      S.fixedByCode.set(codeKey(a.code), a);
      S.groupByCode.set(codeKey(a.code), g.id);
    }
  }
}

function labelForCode(c) {
  if (!c) return '—';
  const k = codeKey(c);
  if (S && S.fixedByCode && S.fixedByCode.has(k)) return S.fixedByCode.get(k).label;
  if (c[0] === 0x0a && c[1] === 0xf0) return `Rapid fire (${c[2]} ms, ${c[3]} clicks)`;
  if (c[0] === 0x00 && c[1] !== 0) return comboLabel(c[1], c[2]);
  if (c[0] === 0x00 && c[1] === 0 && c[2] !== 0 && c[3] === 0) return keyName(c[2]);
  if (c[0] === 0x0c && c[1] === 0 && c[2] === 0 && c[3] === 0) return 'Unknown function (0c 00 00 00)';
  return 'Unknown function (' + codeHex(c) + ')';
}

function groupForCode(c) {
  if (!c) return 'mouse';
  if (c[0] === 0x0a && c[1] === 0xf0) return 'rapidfire';
  if (c[0] === 0x00 && (c[1] !== 0 || c[2] !== 0)) return 'keyboard';
  if (S && S.groupByCode && S.groupByCode.has(codeKey(c))) return S.groupByCode.get(codeKey(c));
  if (c[0] === 0x0c) return 'mouse';
  return 'mouse';
}

function setEntry(entry) {
  if (!draft) return;
  const entries = clone(draft.layers[selLayer - 1]);
  entries[selSlot] = entry;
  if (!entries.some(isPrimaryClick)) {
    toast('At least one left, right or middle click must remain in the layer', true);
    return;
  }
  draft.layers[selLayer - 1] = entries;
  dirty = true;
  renderEditbar();
  renderView();
}

function referenceDefault(slot) {
  return (S.defaults && S.defaults[selLayer - 1] && S.defaults[selLayer - 1][slot]) || [0, 0, 0, 0];
}

function formatDate(s) {
  if (!s) return '—';
  try { return new Date(s).toLocaleString(); } catch { return String(s); }
}

function gateLabel(g) {
  return ({
    ready: 'Ready to write', mock: 'Mock', 'permission-denied': 'Permission denied',
    incompatible: 'Incompatible layout', 'device-disconnected': 'Disconnected',
    'no-selection': 'Select a device', 'not-verified': 'Not verified',
    'verification-failed': 'Verification failed', 'node-missing': 'Device node missing',
  })[g] || g || 'Unknown';
}
function gateClass(g) {
  if (g === 'ready') return 'unverified';
  if (g === 'mock') return 'mock';
  if (g === 'permission-denied' || g === 'incompatible' || g === 'verification-failed' || g === 'node-missing') return 'bad';
  if (g === 'device-disconnected' || g === 'no-selection' || g === 'not-verified') return 'off';
  return 'off';
}

// ---------------------------------------------------------------------------
// rendering

function renderAll() {
  if (!S) return;
  renderHeader();
  renderNav();
  renderBanner();
  renderEditbar();
  renderView();
}

function renderHeader() {
  if (!S) return;
  const dev = device();
  const chips = [];
  if (mockMode()) {
    chips.push('<span class="chip mock" title="No USB hardware is being addressed">MOCK</span>');
  }
  if (dev.present) {
    if (dev.selected) {
      chips.push(`<span class="chip on" title="${esc(dev.identityNote)}"><span class="dot ok"></span><b>${esc(dev.selected.product || '04d9:a09f')}</b><span class="muted">04d9:a09f</span></span>`);
    } else {
      chips.push(`<span class="chip warn"><span class="dot warn"></span><b>${dev.devices.length} target devices</b><span class="muted">select one</span></span>`);
    }
  } else {
    chips.push('<span class="chip off"><span class="dot"></span>No target connected</span>');
  }
  if (dev.selected && !mockMode()) {
    const st = dev.compatibility && dev.compatibility.state;
    if (dev.access && dev.access.writable && st === 'verified') {
      chips.push('<span class="chip on"><span class="dot ok"></span>USB ready</span>');
    } else if (st === 'verified') {
      chips.push('<span class="chip warn" title="The descriptor is verified, but this user cannot open the USB device node"><span class="dot warn"></span>USB permission</span>');
    } else if (st === 'permission-denied' || (dev.access && dev.access.exists && !dev.access.writable)) {
      chips.push('<span class="chip bad"><span class="dot bad"></span>USB permission</span>');
    } else if (st === 'incompatible') {
      chips.push('<span class="chip bad"><span class="dot bad"></span>Layout mismatch</span>');
    } else {
      chips.push('<span class="chip off"><span class="dot"></span>Not verified</span>');
    }
  }
  $('#device').innerHTML = chips.join('');
  const p = activeProfile();
  $('#current').innerHTML = p
    ? `Target profile<br><b>${esc(p.name)}</b>`
    : 'No active profile';
}

function renderNav() {
  const nav = $('#tabs');
  const current = TABS.find(t => t.id === tab);
  nav.innerHTML = TABS.map(t => `<button type="button" data-tab="${t.id}" class="${t.id === tab ? 'on' : ''}" title="${esc(t.unsupported ? t.label + ' — not available on this firmware' : (t.hint || t.label))}">${esc(t.label)}${t.unsupported ? '<span class="navna">n/a</span>' : ''}</button>`).join('')
    + `<div class="navfoot"><b>SM809 Control</b><br>Linux · Wayland safe<br>v${esc(S.version || '')}</div>`;
  nav.querySelectorAll('[data-tab]').forEach(b => b.onclick = () => {
    tab = b.dataset.tab;
    try { localStorage.setItem('sm809.tab', tab); } catch { /* ignore */ }
    renderAll();
  });
}

function bannerItem(kind, html, goto) {
  return `<div class="bn ${kind}"><span>${html}</span>${goto ? `<button class="small" data-goto="${goto}">Open ${goto === 'device' ? 'Device' : 'Buttons'}</button>` : ''}</div>`;
}
function renderBanner() {
  if (!S) return;
  const dev = device();
  const out = [];
  if (macroStatus && macroStatus.recording) {
    out.push(bannerItem('warn', '<b>Software macro recording is running (host-side).</b> Open Macros to stop it. No macro data is being sent to the mouse.'));
  }
  if (macroStatus && macroStatus.playing) {
    out.push(bannerItem('info', `<b>Software macro playing (host-side):</b> ${esc(macroStatus.playingMacro || 'macro')}. Input is injected through uinput; you can stop it in Macros.`));
  }
  if (mockMode()) {
    out.push(bannerItem('warn', '<b>MOCK DEVICE</b> — no USB hardware is being addressed. Writes are simulated and clearly marked.'));
  } else if (!dev.present) {
    out.push(bannerItem('info', 'No <b>04d9:a09f</b> target device is connected. Profiles can still be edited and saved.'));
  } else if (dev.multiple && !dev.selected) {
    out.push(bannerItem('warn', `${dev.devices.length} target devices are present. Choose one in Device; the application never guesses which mouse to write.`, 'device'));
  } else if (dev.selected) {
    if (dev.access && dev.access.exists && !dev.access.writable) {
      out.push(bannerItem('err', 'The mouse is detected, but this user cannot open its USB device node. Install the udev rule and reconnect the mouse; the GUI must not be run as root.', 'device'));
    } else if (dev.compatibility && dev.compatibility.state === 'incompatible') {
      out.push(bannerItem('err', 'The device carries 04d9:a09f, but its interface layout or HID report descriptor does not match the documented protocol. Writes are disabled.', 'device'));
    } else if (dev.compatibility && dev.compatibility.state === 'permission-denied') {
      out.push(bannerItem('err', 'The configuration interface could not be claimed. See Device for the permission and udev status.', 'device'));
    } else if (dev.compatibility && dev.compatibility.state === 'error') {
      out.push(bannerItem('warn', 'The read-only compatibility check could not complete. See Device for the exact error.', 'device'));
    }
  }
  $('#banner').innerHTML = out.join('');
  $('#banner').querySelectorAll('[data-goto]').forEach(b => b.onclick = () => {
    tab = b.dataset.goto; renderAll();
  });
}

function statusPill() {
  if (busy) return '<span class="pill info">Working…</span>';
  if (dirty) return '<span class="pill dirty">● Unsaved changes</span>';
  const ls = layerState();
  const g = gate();
  if (g !== 'ready' && g !== 'mock') {
    if (mockMode()) return '<span class="pill mock">Mock</span>';
    return '<span class="pill off">Device not ready</span>';
  }
  if (mockMode()) return '<span class="pill mock">Mock layer</span>';
  if (!ls || !ls.hasRecord) return '<span class="pill off">Not written by this app</span>';
  if (ls.matchesLastAppWrite) return '<span class="pill unverified" title="The last USB transfers completed, but this firmware cannot be read back">Last app write recorded (unverified)</span>';
  return '<span class="pill pending">Saved, pending device write</span>';
}

function renderEditbar() {
  const bar = $('#editbar');
  if (tab !== 'buttons' || !draft) {
    bar.style.display = 'none';
    bar.innerHTML = '';
    return;
  }
  bar.style.display = '';
  const p = activeProfile();
  const entry = currentEntry();
  const g = gate();
  const canWrite = !dirty && !busy && (g === 'ready' || g === 'mock');
  const writeTitle = dirty ? 'Save the profile first' :
    g === 'ready' || g === 'mock' ? 'Write this layer to the mouse' :
      'The write gate is not open: ' + (device().writeGateDetail || g);
  const h = `<button type="button" class="pbtn" id="ebProfile" title="Current profile"><span class="pn">${esc(p ? p.name : '—')}</span><svg viewBox="0 0 16 16" width="12" height="12" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6l4 4 4-4"/></svg></button>
    <div class="layerseg" role="group" aria-label="Hardware button-table layer">
      <button type="button" data-layer="1" class="${selLayer === 1 ? 'on' : ''}" title="Button-table block 0x12 index 1">Layer 1</button>
      <button type="button" data-layer="2" class="${selLayer === 2 ? 'on' : ''}" title="Button-table block 0x12 index 2 (the vendor driver also writes indices 3 and 4; this app does not touch them)">Layer 2</button>
    </div>
    <span class="layersep"></span>
    ${statusPill()}
    <span class="grow"></span>
    <button type="button" class="icon ebrev" id="ebRevert" ${dirty ? '' : 'disabled'} title="Discard unsaved edits"><svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M3 4v3.5h3.5"/><path d="M3.4 7.2A5 5 0 1 1 4.6 11.6"/></svg></button>
    <button type="button" id="ebSave" ${dirty && !busy ? '' : 'disabled'}>Save profile</button>
    <button type="button" class="primary" id="ebWrite" ${canWrite ? '' : 'disabled'} title="${esc(writeTitle)}">Write layer ${selLayer}</button>`;
  bar.dataset.h = h;
  bar.innerHTML = h;
  bar.querySelectorAll('[data-layer]').forEach(b => b.onclick = () => {
    selLayer = +b.dataset.layer;
    selGroup = groupForCode(currentEntry());
    renderEditbar();
    renderView();
  });
  bar.querySelector('#ebProfile').onclick = openProfilePicker;
  bar.querySelector('#ebRevert').onclick = async () => {
    if (!dirty || busy) return;
    if (!await guardDirty()) return;
    adoptActive();
    selGroup = groupForCode(currentEntry());
    renderAll();
  };
  bar.querySelector('#ebSave').onclick = saveProfile;
  bar.querySelector('#ebWrite').onclick = writeLayer;
}

// ---------------------------------------------------------------------------
// Buttons

function groupLabel(id) {
  const g = (S.actions || []).find(x => x.id === id);
  return g ? g.label : id;
}
function groupItems(id) {
  const g = (S.actions || []).find(x => x.id === id);
  return g ? g.items : [];
}
function currentGroupItems() {
  return groupItems(selGroup).filter(a => a.kind !== 'keyboard' && a.kind !== 'rapidfire');
}

function slotLabel(e) { return labelForCode(e); }

function slotTiles() {
  const entries = draft.layers[selLayer - 1];
  const saved = activeProfile() ? activeProfile().layers[selLayer - 1] : entries;
  return entries.map((e, i) => {
    const changed = !codeEq(e, saved[i]);
    const def = referenceDefault(i);
    const pb = physicalForSlot(i);
    const name = pb ? ('button ' + pb) : ('slot ' + (i + 1));
    return `<button type="button" data-slot="${i}" class="slot ${i === selSlot ? 'sel' : ''} ${changed ? 'changed' : ''}" title="${esc('Physical ' + name + ' (protocol slot ' + (i + 1) + '): ' + slotLabel(e) + ' [' + codeHex(e) + ']; reference default: ' + slotLabel(def))}">
      <span class="sn">${pb || (i + 1)}</span><span class="sl">${esc(slotLabel(e))}</span>${changed ? '<i class="sdot"></i>' : ''}
    </button>`;
  }).join('');
}

function writeInfoHTML() {
  const dev = device();
  const ls = layerState();
  let h = '<div class="wi-head"><b>Device and layer status</b></div>';
  h += '<p class="small muted">The mouse cannot be read back. “Current table” is unknown to this application; only its own last write is recorded.</p>';
  if (mockMode()) h += '<p class="small"><span class="pill mock">Mock</span> No hardware is being addressed.</p>';
  if (!dev.selected) {
    h += '<p class="small">No target device is selected.</p>';
  } else {
    h += `<p class="small"><b>${esc(dev.selected.product || 'Target device')}</b> · ${esc(dev.selected.node)} · <span class="muted">${esc(dev.selected.manufacturer || 'unknown manufacturer')}</span></p>`;
    h += `<p class="small">Write gate: <b>${esc(gateLabel(dev.writeGate))}</b> — ${esc(dev.writeGateDetail)}</p>`;
  }
  if (ls && ls.hasRecord) {
    const r = ls.record;
    h += `<p class="small">Last app write to layer ${selLayer}: <b>${esc(formatDate(r.recordedAt))}</b><br>${esc(r.outcome === 'mock-transfer-simulated' ? 'mock transfer simulated' : 'USB transfers completed — unverified')} · profile ${esc(r.profileName)}</p>`;
    h += `<p class="small">${ls.matchesLastAppWrite ? 'The saved active profile matches that last recorded table.' : 'The saved active profile differs from that last recorded table' + (ls.changedSlots && ls.changedSlots.length ? ' in slot' + (ls.changedSlots.length === 1 ? ' ' : 's ') + ls.changedSlots.join(', ') + '.' : '.')}</p>`;
  } else {
    h += `<p class="small">No table has been written by this app for layer ${selLayer} on this device. The mouse’s current table is unknown.</p>`;
  }
  h += '<p class="small muted">Before a write, local profiles and the app’s own previous write record are backed up. The firmware’s previous table cannot be read or backed up.</p>';
  return h;
}

function refreshWriteInfo() {
  const el = $('#writeInfo');
  if (el) el.innerHTML = writeInfoHTML();
}

function viewButtons(v) {
  if (!draft) {
    v.innerHTML = '<div class="card"><h2>No profile</h2><p>Create a profile in Profiles.</p></div>';
    return;
  }
  const entry = currentEntry();
  const layer = selLayer;
  const h = `<div class="btnlayout">
    <div>
      <div class="card">
        <div class="row"><h2 class="inl">Hardware button table</h2><span class="grow"></span><span class="pill ${mockMode() ? 'mock' : 'off'}">0x12 block ${layer}</span></div>
        <div class="mouse"><img src="icon.png" alt="SM809 mouse"><div class="mouse-tag">16 button assignments</div></div>
        <p class="muted small">The picture identifies the product family. Each tile is one physical button in the 64-byte Holtek button table. The physical-button numbers were recovered from the official Windows driver captures (2026-12-15); the protocol slot is still shown in the tooltip. “Reference default” values are the Argus reference table, not a read-back of this mouse.</p>
        <h3>Physical buttons</h3>
        <div class="slotgrid">${slotTiles()}</div>
        <div class="row" style="margin-top:12px">
          <button type="button" id="resetLayer" class="small">↺ Reset layer to reference defaults</button>
          <span class="grow"></span><span class="muted small">Not written until you Save and Write</span>
        </div>
      </div>
      <div class="card" id="writeInfo">${writeInfoHTML()}</div>
    </div>
    <div>
      <div class="card" id="bed"></div>
    </div>
  </div>`;
  v.innerHTML = h;
  v.querySelectorAll('[data-slot]').forEach(el => el.onclick = () => {
    selSlot = +el.dataset.slot;
    selGroup = groupForCode(currentEntry());
    renderEditbar();
    renderView();
  });
  v.querySelector('#resetLayer').onclick = async () => {
    if (!await confirmBox('Reset layer', `Replace the draft of layer ${layer} with the captured reference defaults? The device is not changed until you Save profile and Write layer.`, 'Reset draft', false)) return;
    draft.layers[layer - 1] = clone(S.defaults[layer - 1]);
    dirty = true;
    selGroup = groupForCode(currentEntry());
    renderEditbar();
    renderView();
  };
  renderSlotEditor(v.querySelector('#bed'));
}

function keyOptions() {
  return KEY_GROUPS().map(([g, ks]) => `<optgroup label="${esc(g)}">${ks.filter(k => !(k >= 224 && k <= 231)).map(k => `<option value="${k}">${esc(keyName(k))}</option>`).join('')}</optgroup>`).join('');
}

// Searchable key field, adapted from SM809-Control. It wraps a hidden select
// and keeps its change event, so the surrounding editor stays simple.
function keyCombo(sel) {
  if (!sel) return;
  sel.hidden = true;
  const wrap = document.createElement('span');
  wrap.className = 'kcombo';
  const inp = document.createElement('input');
  inp.type = 'text';
  inp.className = 'kfind';
  inp.setAttribute('role', 'combobox');
  inp.setAttribute('aria-autocomplete', 'list');
  inp.setAttribute('aria-expanded', 'false');
  inp.setAttribute('aria-label', 'Key');
  inp.placeholder = 'key — start typing';
  const list = document.createElement('div');
  list.className = 'klist';
  list.setAttribute('role', 'listbox');
  list.hidden = true;
  wrap.append(inp, list);
  sel.before(wrap);
  const items = [];
  for (const n of sel.children) {
    if (n.tagName === 'OPTGROUP') {
      for (const o of n.children) items.push({ v: o.value, t: o.textContent, g: n.label });
    } else if (n.value !== '' && n.value !== '0') items.push({ v: n.value, t: n.textContent, g: '' });
  }
  const curText = () => { const o = sel.selectedOptions[0]; return o && o.value !== '' && o.value !== '0' ? o.textContent : ''; };
  const hl = (t, q) => { const i = q ? t.toLowerCase().indexOf(q) : -1; return i < 0 ? esc(t) : esc(t.slice(0, i)) + '<b>' + esc(t.slice(i, i + q.length)) + '</b>' + esc(t.slice(i + q.length)); };
  let shown = [], act = -1, open = false;
  const mark = () => {
    list.querySelectorAll('.ki').forEach(el => el.classList.toggle('on', +el.dataset.i === act));
    const el = list.querySelector('.ki.on');
    if (el) el.scrollIntoView({ block: 'nearest' });
  };
  const draw = raw => {
    const q = raw.trim().toLowerCase();
    shown = items.filter(it => !q || it.t.toLowerCase().includes(q));
    const exact = shown.findIndex(it => it.t.toLowerCase() === q);
    const cur = shown.findIndex(it => it.v === sel.value);
    act = shown.length ? (exact >= 0 ? exact : q ? 0 : Math.max(cur, 0)) : -1;
    let html = '', g = null;
    shown.forEach((it, i) => {
      if (it.g !== g) { g = it.g; if (g) html += `<div class="kg">${esc(g)}</div>`; }
      html += `<div class="ki ${it.v === sel.value ? 'cur' : ''}" role="option" data-i="${i}">${hl(it.t, q)}</div>`;
    });
    list.innerHTML = html || '<div class="kg">nothing found</div>';
    inp.classList.toggle('bad', !!q && !shown.length);
    mark();
  };
  const openList = () => {
    if (open) return;
    open = true; list.hidden = false; inp.setAttribute('aria-expanded', 'true');
    draw(inp.value === curText() ? '' : inp.value);
  };
  const close = restore => {
    open = false; list.hidden = true; inp.setAttribute('aria-expanded', 'false');
    if (restore) inp.value = curText();
    inp.classList.remove('bad');
  };
  const pick = i => {
    const it = shown[i];
    if (!it) return;
    sel.value = it.v; inp.value = it.t; close(false);
    sel.dispatchEvent(new Event('change'));
  };
  inp.value = curText();
  sel._sync = () => { inp.value = curText(); };
  inp.onfocus = () => { inp.select(); openList(); };
  inp.onclick = openList;
  inp.oninput = () => { if (open) draw(inp.value); else openList(); };
  inp.onkeydown = e => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      if (!open) { openList(); return; }
      if (shown.length) { act = (act + (e.key === 'ArrowDown' ? 1 : -1) + shown.length) % shown.length; mark(); }
    } else if (e.key === 'Enter') {
      e.preventDefault();
      if (open) pick(act);
    } else if (e.key === 'Escape') {
      if (open) { e.stopPropagation(); close(true); inp.select(); }
    } else if (e.key === 'Tab') close(true);
  };
  inp.onblur = () => setTimeout(() => { if (document.activeElement !== inp) close(true); }, 100);
  list.onmousedown = e => { e.preventDefault(); const d = e.target.closest('[data-i]'); if (d) pick(+d.dataset.i); };
}

function renderSlotEditor(box) {
  if (!draft) return;
  const e = currentEntry();
  const def = referenceDefault(selSlot);
  const known = labelForCode(e);
  const unknown = known.startsWith('Unknown function');
  let h = `<div class="row"><h2 class="inl">Button ${physicalForSlot(selSlot) || (selSlot + 1)} <span class="muted" style="font-size:14px">(protocol slot ${selSlot + 1})</span></h2><span class="grow"></span><span class="pill off">${esc(known)}</span></div>
    <p class="code">${esc(codeHex(e))}</p>`;
  if (unknown) h += `<div class="callout warn"><b>Unknown function code.</b> This value is preserved from the profile or reference table. Selecting a function below replaces it. The application does not guess its meaning.</div>`;
  h += `<div class="cats">${(S.actions || []).map(g => `<button type="button" data-g="${esc(g.id)}" class="${g.id === selGroup ? 'on' : ''}">${esc(g.label)}</button>`).join('')}</div><div id="catBody"></div>
    <div class="row" style="margin-top:14px"><button type="button" class="small" id="slotDefault">↺ Reference default: ${esc(slotLabel(def))}</button></div>
    <p class="muted small evidence">Action encodings were recovered from the official Windows driver's function table, and many were confirmed by official-driver captures of this SM809 Wired (2026-12-15). The full protocol evidence and confidence levels are in docs/PROTOCOL_CAPTURES.md. The action is written into the hardware button table; the mouse cannot be read back to verify it.</p>`;
  box.innerHTML = h;
  box.querySelectorAll('[data-g]').forEach(b => b.onclick = () => { selGroup = b.dataset.g; renderView(); });
  box.querySelector('#slotDefault').onclick = () => setEntry(clone(def));
  const body = box.querySelector('#catBody');

  if (selGroup === 'keyboard') {
    const isKey = e[0] === 0x00 && (e[1] !== 0 || (e[2] !== 0 && e[3] === 0));
    let mods = isKey ? e[1] : 0;
    let key = isKey ? e[2] : 0;
    body.innerHTML = `<div class="callout info small">A keyboard action is one key plus optional Ctrl, Shift, Alt or Win. Sequences and macros are not supported by this protocol reference.</div>
      <div class="row" style="margin-top:10px">${['Ctrl', 'Shift', 'Alt', 'Win'].map((m, k) => `<label class="check"><input type="checkbox" data-m="${1 << k}" ${mods & (1 << k) ? 'checked' : ''}>${m}</label>`).join('')}</div>
      <div class="row"><select id="ksel" aria-label="Key"><option value="0">— choose a key —</option>${keyOptions()}</select><span class="muted">${esc(comboLabel(mods, key))}</span></div>
      <div class="row"><span class="grow"></span><button type="button" class="primary" id="kassign">Assign key action</button></div>
      <div class="row" style="margin-top:12px"><span class="muted small">Known presets:</span>${currentGroupItems().map(a => `<button type="button" class="small" data-fixed="${esc(codeKey(a.code))}" title="${esc(a.evidence || '')}">${esc(a.label)}</button>`).join('')}</div>`;
    const sel = body.querySelector('#ksel');
    if (key) sel.value = String(key);
    keyCombo(sel);
    if (sel._sync) sel._sync();
    const preview = body.querySelector('.row .muted');
    const upd = () => { preview.textContent = comboLabel(mods, key); };
    body.querySelectorAll('[data-m]').forEach(cb => cb.onchange = () => { mods = cb.checked ? mods | +cb.dataset.m : mods & ~+cb.dataset.m; upd(); });
    sel.onchange = () => { key = +sel.value; upd(); };
    body.querySelector('#kassign').onclick = () => {
      if (!key) { toast('Choose a key first', true); return; }
      setEntry([0x00, mods, key, 0x00]);
    };
    body.querySelectorAll('[data-fixed]').forEach(b => b.onclick = () => {
      const a = currentGroupItems().find(x => codeKey(x.code) === b.dataset.fixed);
      if (a) setEntry(clone(a.code));
    });
    return;
  }
  if (selGroup === 'rapidfire') {
    const isRF = e[0] === 0x0a && e[1] === 0xf0;
    const interval = isRF ? e[2] : 5;
    const count = isRF ? e[3] : 0;
    body.innerHTML = `<div class="callout info small">Rapid fire repeats a click. Interval and count are written as one 4-byte function; count 0 means while held (the reference captures this form).</div>
      <div class="row" style="margin-top:10px"><label class="field"><span>Interval (ms)</span><input type="number" id="rfiv" min="1" max="255" value="${interval}"></label><label class="field"><span>Click count (0 = while held)</span><input type="number" id="rfcnt" min="0" max="255" value="${count}"></label></div>
      <div class="row"><span class="muted">${esc(labelForCode([0x0a, 0xf0, interval, count]))}</span><span class="grow"></span><button type="button" class="primary" id="rfassign">Assign rapid fire</button></div>
      <div class="row"><span class="muted small">Presets:</span>${currentGroupItems().map(a => `<button type="button" class="small" data-fixed="${esc(codeKey(a.code))}" title="${esc(a.evidence || '')}">${esc(a.label)}</button>`).join('')}</div>`;
    body.querySelector('#rfassign').onclick = () => {
      const iv = Math.max(1, Math.min(255, +body.querySelector('#rfiv').value || 0));
      const ct = Math.max(0, Math.min(255, +body.querySelector('#rfcnt').value || 0));
      setEntry([0x0a, 0xf0, iv, ct]);
    };
    body.querySelectorAll('[data-fixed]').forEach(b => b.onclick = () => {
      const a = currentGroupItems().find(x => codeKey(x.code) === b.dataset.fixed);
      if (a) setEntry(clone(a.code));
    });
    return;
  }

  const items = currentGroupItems();
  body.innerHTML = `<div class="catalog">${items.map(a => `<button type="button" data-fixed="${esc(codeKey(a.code))}" class="${codeEq(e, a.code) ? 'cur' : ''}" title="${esc(a.evidence || '')}">${esc(a.label)}</button>`).join('')}</div>`;
  body.querySelectorAll('[data-fixed]').forEach(b => b.onclick = () => {
    const a = items.find(x => codeKey(x.code) === b.dataset.fixed);
    if (a) setEntry(clone(a.code));
  });
}

async function saveProfile() {
  if (!draft || busy || !dirty) return;
  busy = true;
  renderEditbar();
  try {
    await api('profile/save', { profile: draft });
    busy = false;
    await reloadAll(true);
    toast('Profile saved locally');
  } catch (e) {
    busy = false;
    toast(e.message, true);
    renderEditbar();
  }
}

async function leaveDraftForProfile(id) {
  if (id === S.activeProfile && !dirty) return;
  if (!await guardDirty()) return;
  try {
    await api('profile/activate', { id });
    selGroup = groupForCode(currentEntry());
    await reloadAll(true);
  } catch (e) { toast(e.message, true); }
}

function openProfilePicker() {
  const ps = S.profiles || [];
  modal(`<h2>Profile</h2><p class="muted small">Switching the software profile does not write the mouse.</p><div class="plist">${ps.map(p => `<button type="button" class="pickrow ${p.id === S.activeProfile ? 'cur' : ''}" data-id="${esc(p.id)}"><b>${esc(p.name)}</b>${p.id === S.activeProfile ? ' <span class="pill off">active</span>' : ''}</button>`).join('')}</div><div class="foot"><button type="button" id="pcancel">Close</button></div>`, box => {
    box.querySelectorAll('[data-id]').forEach(b => b.onclick = async () => { const id = b.dataset.id; closeModal(); await leaveDraftForProfile(id); });
    box.querySelector('#pcancel').onclick = closeModal;
  });
}

function writeConfirm() {
  const dev = device();
  if (dirty) { toast('Save the profile before writing', true); return; }
  if (!dev.selected) { toast('No target device is selected', true); return; }
  if (gate() !== 'ready' && gate() !== 'mock') { toast('The write gate is closed: ' + dev.writeGateDetail, true); return; }
  if (!layerEntries().some(isPrimaryClick)) { toast('This layer has no primary click and cannot be written', true); return; }
  const ls = layerState();
  const same = ls && ls.hasRecord && ls.matchesLastAppWrite;
  const mock = mockMode();
  modal(`<h2>${mock ? 'Simulate writing layer' : 'Write layer'} ${selLayer}?</h2>
    <div class="callout ${mock ? 'mock' : 'warn'}">
      ${mock ? '<b>Mock device.</b> No USB hardware will be addressed; the transfer is simulated.' :
        '<b>The mouse cannot be read back.</b> This sends the complete 64-byte button table for the selected layer and replaces the table currently in the mouse. The firmware’s current table cannot be read or backed up.'}
    </div>
    <p>The table has 16 slots. The app keeps a local backup of profiles and of its previous write record before sending. If a transfer fails, the mouse state may be unknown.</p>
    ${same ? '<p class="small muted">This layer already matches the last table the app recorded for this device. Writing it again is normally unnecessary unless the mouse was reset.</p>' : (ls && ls.hasRecord && ls.changedSlots && ls.changedSlots.length ? `<p class="small muted">Relative to the last table this app sent, ${ls.changedSlots.length} of 16 slots differ: ${esc(ls.changedSlots.join(', '))}. The protocol still requires sending the complete 64-byte layer.</p>` : '')}
    <label class="check" style="margin-top:12px"><input type="checkbox" id="wack">${mock ? 'I understand this is a simulated mock operation.' : 'I understand the write result cannot be verified by read-back.'}</label>
    <div class="foot"><button type="button" data-r="0">Cancel</button><button type="button" class="primary" data-r="1" id="wgo" disabled>${mock ? 'Simulate write' : 'Write layer'}</button></div>`, box => {
    box.querySelector('#wack').onchange = e => { box.querySelector('#wgo').disabled = !e.target.checked; };
    box.querySelectorAll('[data-r]').forEach(b => b.onclick = async () => {
      if (b.dataset.r === '0') { closeModal(); return; }
      closeModal();
      await doWrite();
    });
  });
}

async function writeLayer() {
  if (dirty) { toast('Save the profile first', true); return; }
  if (busy) return;
  writeConfirm();
}

async function doWrite() {
  busy = true;
  renderEditbar();
  try {
    const r = await api('profile/apply', { id: S.activeProfile, layer: selLayer, acknowledge: true });
    busy = false;
    await reloadAll(true);
    const mock = r.mock;
    modal(`<h2>${mock ? 'Mock transfer simulated' : 'USB transfer completed — not verified'}</h2>
      <div class="callout ${mock ? 'mock' : 'unverified'}"><b>${mock ? 'No hardware was addressed.' : 'The device was not read back.'}</b><br>${esc(r.message)}</div>
      <p class="muted small">Layer ${r.layer} · profile ${esc(r.profileName)} · ${esc(formatDate(r.completedAt))}</p>
      <p class="small">${r.recordSaved ? 'The application recorded the table it sent in its last-written journal.' : 'The application could not save its own write record; do not rely on the displayed last-written state.'}</p>
      <div class="foot"><button type="button" class="primary" data-r="close">Close</button></div>`, box => {
      box.querySelector('[data-r=close]').onclick = closeModal;
    });
  } catch (e) {
    busy = false;
    await reloadAll(false).catch(() => {});
    const midTransfer = e.code === 'write-failed-device-state-unknown';
    modal(`<h2>Write did not complete</h2>
      <div class="callout err"><b>The operation was not confirmed.</b><br>${esc(e.message)}</div>
      <p class="small">${midTransfer ? 'The failure happened during the USB transfer sequence. The mouse may contain a partially written table; its state is unknown. Reconnect it and write a known-good table. The application never retries automatically because that would cause additional flash writes.' : 'No configuration packet was reported as transferred. The mouse table should be unchanged. Resolve the reported condition and try again if needed.'}</p>
      <div class="foot"><button type="button" class="primary" data-r="close">Close</button></div>`, box => {
      box.querySelector('[data-r=close]').onclick = closeModal;
    });
  }
}

// ---------------------------------------------------------------------------
// status updates

async function pollState() {
  if (!S || polling) return;
  polling = true;
  try {
    const st = await api('state');
    const oldActive = S.activeProfile;
    S.state = st;
    S.activeProfile = st.activeProfile || S.activeProfile;
    if (S.activeProfile !== oldActive && !modalOpen) {
      // Another client changed the active profile. Reload rather than showing
      // a draft against the wrong active profile; preserve edits if possible.
      await reloadPreservingDraft();
      return;
    }
    renderHeader();
    renderBanner();
    if (!modalOpen) {
      renderEditbar();
      if (tab === 'device') renderView();
      if (tab === 'buttons') refreshWriteInfo();
      if (macroStatus && (macroStatus.playing || macroStatus.recording)) loadMacroStatus();
    }
  } catch (e) {
    // A stopped local API is exceptional. Keep the last good state and let
    // the user retry; do not replace it with invented status.
  } finally {
    polling = false;
  }
}

// ---------------------------------------------------------------------------
// file helpers

async function saveTextFile(title, suggestedName, content) {
  if (typeof window.smSaveText === 'function') {
    try {
      const ok = await window.smSaveText(title, suggestedName, content);
      if (ok) { toast('Saved'); return true; }
      return false;
    } catch (e) {
      toast('Native save dialog failed: ' + e.message, true);
    }
  }
  try {
    const blob = new Blob([content], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url; a.download = suggestedName;
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 5000);
    toast('Download requested: ' + suggestedName);
    return true;
  } catch (e) {
    toast('Could not save the file: ' + e.message, true);
    return false;
  }
}

async function pickTextFile(title) {
  if (typeof window.smOpenText === 'function') {
    try {
      const text = await window.smOpenText(title);
      return text || null;
    } catch (e) {
      toast('Native open dialog failed: ' + e.message, true);
    }
  }
  return await new Promise(resolve => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.json,application/json';
    input.style.display = 'none';
    input.onchange = async () => {
      const f = input.files && input.files[0];
      input.remove();
      if (!f) { resolve(null); return; }
      if (f.size > 8 << 20) { toast('File is larger than 8 MB', true); resolve(null); return; }
      try { resolve(await f.text()); } catch (e) { toast(e.message, true); resolve(null); }
    };
    if ('oncancel' in input) input.oncancel = () => { input.remove(); resolve(null); };
    document.body.appendChild(input);
    input.click();
  });
}

// ---------------------------------------------------------------------------
// Profiles

function capByFeature(name) {
  return (S.state.capabilities || []).find(c => c.feature === name) || null;
}
function mark(ok) {
  return ok ? '<span class="mark yes">✓</span>' : '<span class="mark no">—</span>';
}
function capabilityTable() {
  const rows = (S.state.capabilities || []).map(c => `<tr>
    <td><b>${esc(c.feature)}</b></td><td>${c.gui ? mark(true) : mark(false)}</td>
    <td>${mark(c.implemented)}</td><td>${mark(c.protocolIdentified)}</td>
    <td>${mark(c.hardwareVerified)}</td><td class="small">${esc(c.status || '')}</td>
    <td class="small muted">${esc(c.note)}</td></tr>`).join('');
  return `<table class="cap-table"><thead><tr><th>Feature</th><th>GUI</th><th>Backend</th><th>Protocol</th><th>Hardware verified</th><th>Status</th><th>Evidence / limitation</th></tr></thead><tbody>${rows}</tbody></table>`;
}

function profileCard(p) {
  const active = p.id === S.activeProfile;
  const only = S.profiles.length === 1;
  return `<div class="card profcard ${active ? 'active' : ''}">
    <div class="row"><h2 class="inl">${esc(p.name)}</h2>${active ? '<span class="pill active">Active</span>' : ''}<span class="grow"></span>
      <span class="muted small">Layer 1 · Layer 2 · 16 slots each</span></div>
    <p class="muted small">Saved locally ${esc(formatDate(p.updatedAt))}. A software profile, not an onboard mouse profile.</p>
    <div class="row pfactions">
      <button type="button" data-prof="${esc(p.id)}" data-pact="activate" ${active ? 'disabled' : ''}>Use profile</button>
      <button type="button" data-prof="${esc(p.id)}" data-pact="rename">Rename</button>
      <button type="button" data-prof="${esc(p.id)}" data-pact="duplicate">Duplicate</button>
      <button type="button" data-prof="${esc(p.id)}" data-pact="export">Export</button>
      <button type="button" data-prof="${esc(p.id)}" data-pact="reset">Reset to defaults</button>
      <span class="grow"></span>
      <button type="button" class="danger" data-prof="${esc(p.id)}" data-pact="delete" ${only ? 'disabled' : ''} title="${only ? 'The last profile cannot be deleted' : 'Delete this local profile'}">Delete</button>
    </div>
  </div>`;
}

function viewProfiles(v) {
  const backups = (S.backups || []).map(b => `<div class="frow backuprow">
      <div class="pmain"><b>${esc(b.name)}</b><br><span class="muted small">${esc(b.reason || 'backup')} · ${esc(formatDate(b.modified))} · ${Math.max(1, Math.round(b.size / 1024))} KiB</span></div>
      <button type="button" class="small" data-backup="${esc(b.name)}">Restore</button>
    </div>`).join('');
  v.innerHTML = `<div class="card">
      <div class="row"><h2 class="inl">Profiles</h2><span class="grow"></span>
        <button type="button" id="pfNew" class="primary">+ New profile</button>
        <button type="button" id="pfImport">Import…</button></div>
      <p>Profiles are stored locally under the application config directory. Each profile contains both 64-byte hardware button layers.</p>
      <div class="callout info"><b>Local profiles only.</b> Two button-table layers can be written, but the firmware’s hardware profile-selection command is not identified. The application does not claim onboard profiles.</div>
      ${dirty ? '<div class="callout warn">There are unsaved edits in Buttons. Save or discard them before switching to another profile.</div>' : ''}
    </div>
    <div class="plistcards">${S.profiles.map(profileCard).join('')}</div>
    <div class="card">
      <div class="row"><h2 class="inl">Local backups</h2><span class="grow"></span><span class="muted small">${(S.backups || []).length} files</span></div>
      <p class="muted small">Snapshots of the profile store taken before device writes, resets, deletes and restores. They are not backups of the mouse’s unknown internal table.</p>
      ${backups || '<p class="muted">No backups yet.</p>'}
      <div class="row" style="margin-top:10px"><span class="muted small">Backups are kept in the data directory shown in Settings.</span><span class="grow"></span><button type="button" id="pfRefresh" class="small">Refresh list</button></div>
    </div>`;
  v.querySelector('#pfNew').onclick = async () => {
    if (dirty && !await guardDirty()) return;
    const name = await promptBox('New profile', 'New profile', 'Create');
    if (!name) return;
    try {
      const r = await api('profile/create', { name });
      await api('profile/activate', { id: r.profile.id });
      await reloadAll(true);
      toast('Profile created');
    } catch (e) { toast(e.message, true); }
  };
  v.querySelector('#pfImport').onclick = async () => {
    if (dirty && !await guardDirty()) return;
    const text = await pickTextFile('Import profile');
    if (!text) return;
    try {
      const r = await api('profile/import', { text });
      await api('profile/activate', { id: r.profile.id });
      await reloadAll(true);
      toast('Profile imported as “' + r.profile.name + '”');
    } catch (e) { toast(e.message, true); }
  };
  v.querySelector('#pfRefresh').onclick = async () => {
    try { await reloadAll(false); toast('Profile list refreshed'); } catch (e) { toast(e.message, true); }
  };
  v.querySelectorAll('[data-prof]').forEach(b => b.onclick = async () => {
    const p = profileById(b.dataset.prof);
    if (!p) return;
    const act = b.dataset.pact;
    if (act === 'export') {
      try {
        const r = await api('profile/export', { id: p.id });
        await saveTextFile('Export SM809 profile', r.filename, r.content);
      } catch (e) { toast(e.message, true); }
      return;
    }
    if (dirty && !await guardDirty()) return;
    try {
      if (act === 'activate') {
        await api('profile/activate', { id: p.id });
        await reloadAll(true);
        toast('Active profile: ' + p.name);
      } else if (act === 'rename') {
        const name = await promptBox('Rename profile', p.name, 'Rename');
        if (!name) return;
        await api('profile/rename', { id: p.id, name });
        await reloadAll(true);
        toast('Profile renamed');
      } else if (act === 'duplicate') {
        const r = await api('profile/duplicate', { id: p.id, name: '' });
        await api('profile/activate', { id: r.profile.id });
        await reloadAll(true);
        toast('Profile duplicated as “' + r.profile.name + '”');
      } else if (act === 'reset') {
        if (!await confirmBox('Reset profile', `Replace both button layers of “${esc(p.name)}” with the Argus reference defaults? This is a local profile operation and does not write the mouse. Host-side software macros in the profile are kept.`, 'Reset profile', false)) return;
        await api('profile/reset', { id: p.id });
        await reloadAll(true);
        toast('Profile reset to reference defaults');
      } else if (act === 'delete') {
        if (!await confirmBox('Delete profile', `Delete the local profile “${esc(p.name)}”? Mouse settings are not changed.`, 'Delete profile', true)) return;
        await api('profile/delete', { id: p.id });
        await reloadAll(true);
        toast('Profile deleted');
      }
    } catch (e) { toast(e.message, true); }
  });
  v.querySelectorAll('[data-backup]').forEach(b => b.onclick = async () => {
    if (dirty && !await guardDirty()) return;
    if (!await confirmBox('Restore local backup', `Replace all local profiles with backup “${esc(b.dataset.backup)}”? The mouse is not changed. The current profile store is backed up first.`, 'Restore backup', true)) return;
    try {
      await api('backups/restore', { name: b.dataset.backup });
      await reloadAll(true);
      toast('Local profiles restored from backup');
    } catch (e) { toast(e.message, true); }
  });
}

// ---------------------------------------------------------------------------
// Device

function endpointList(iface) {
  return (iface.endpoints || []).map(e => `${esc(e.address)} ${esc(e.direction)} ${esc(e.type)} ${e.maxPacket} B`).join('<br>') || '<span class="muted">none</span>';
}

function interfaceTable(selected) {
  if (!selected) return '<p class="muted">No device selected.</p>';
  const rows = (selected.interfaces || []).map(i => `<tr>
    <td>${i.number} / alt ${i.alternate}</td><td>${i.class === 3 ? 'HID' : i.class}</td>
    <td>${i.subClass} / ${i.protocol}</td><td>${esc(i.driver || 'none')}</td>
    <td>${i.hidReportLength || '—'}</td><td class="small">${endpointList(i)}</td></tr>`).join('');
  return `<div class="tablewrap"><table><thead><tr><th>Interface</th><th>Class</th><th>Subclass / protocol</th><th>Kernel driver</th><th>HID report</th><th>Endpoints</th></tr></thead><tbody>${rows}</tbody></table></div>`;
}

function reportDescriptorCard(selected) {
  if (!selected) return '';
  const rows = (selected.interfaces || []).map(i => {
    if (i.hidReportDescriptorHex) {
      return `<details class="more"><summary>Interface ${i.number}: ${i.hidReportDescriptorBytes} bytes read from sysfs</summary><pre>${esc(i.hidReportDescriptorHex)}</pre></details>`;
    }
    const why = i.number === 2
      ? 'no kernel HID driver is bound, so the kernel has no HID device and no sysfs report descriptor for it; the content is read only by claiming interface 2 through USBFS during the compatibility check'
      : 'the kernel did not cache a report descriptor for this interface';
    return `<p class="muted small">Interface ${i.number}: declared length ${i.hidReportLength || '—'} bytes; ${why}.</p>`;
  }).join('');
  return `<div class="card"><h2>HID report descriptors (read-only evidence)</h2>
    ${rows}
    <p class="muted small">Interfaces 0 and 1 are bound to usbhid, so Linux caches their report descriptors in sysfs and they can be read without opening the USB device node. Interface 2 is the configuration channel and has no input endpoint, hence no hidraw node.</p></div>`;
}

function pollingDescriptorText(selected) {
  if (!selected) return 'No target device selected.';
  const iface = (selected.interfaces || []).find(i => i.number === 0);
  const ep = iface && (iface.endpoints || []).find(e => e.direction === 'IN');
  if (!ep) return 'The interface 0 interrupt-IN endpoint was not found in the descriptors.';
  const fullSpeed = selected.speed === '12';
  if (fullSpeed) {
    return `Interface 0 interrupt-IN endpoint: bInterval ${ep.interval} ms at Full Speed (nominal maximum ${Math.round(1000 / Math.max(1, ep.interval))} Hz). This is a descriptor maximum, not proof of the current rate.`;
  }
  return `Interface 0 interrupt-IN endpoint: bInterval ${ep.interval} (the unit depends on the bus speed; this is not proof of the current rate).`;
}

function featureProbeModal() {
  modal(`<h2>Read feature report (diagnostic, read-only)</h2>
    <p>This sends exactly one HID <b>GET_REPORT</b> to the configuration interface
      (<code>0xA1 / 0x01, wValue 0x0300, wIndex 2, wLength 8</code>) after verifying the
      28-byte interface-2 report descriptor. It does <b>not</b> send SET_REPORT or an
      interrupt OUT transfer.</p>
    <div class="callout warn">The official driver's captured handshake starts with a 0x83
      read request; a GET_REPORT without it returns zeros on the target. This legacy
      diagnostic is kept for comparison and is never interpreted as configuration.</div>
    <div class="foot"><button type="button" data-r="0">Cancel</button>
      <button type="button" class="primary" data-r="1">Read feature report</button></div>`,
    box => box.querySelectorAll('[data-r]').forEach(b => b.onclick = async () => {
      const go = b.dataset.r === '1';
      closeModal();
      if (!go) return;
      try {
        const p = await api('device/read-feature', {});
        showFeatureProbe(p);
      } catch (e) { toast(e.message, true); }
    }));
}

function handshakeProbeModal() {
  modal(`<h2>Probe firmware cipher handshake (read-only)</h2>
    <p>This sends the exact sequence observed at the start of every official-driver
      configuration action: <b>SET_REPORT 0x83 00 00 00 00 00 00</b> followed by
      <b>GET_REPORT</b> (<code>0xA1 / 0x01, wValue 0x0300, wIndex 2, wLength 8</code>).</p>
    <p>It does <b>not</b> send the 0x03 token echo, any 0x12/0x08 button-table write, or
      any other configuration command. The read request is what makes the firmware return
      its cipher token; it is also the handshake used before a write.</p>
    <div class="callout info">The reply is expected to have an invalid protocol checksum
      (the vendor capture's reply is <code>83 02 0f f2 40 00 00 00</code> plaintext). A
      successful probe proves which six-byte key this firmware accepts.</div>
    <div class="foot"><button type="button" data-r="0">Cancel</button>
      <button type="button" class="primary" data-r="1">Probe handshake</button></div>`,
    box => box.querySelectorAll('[data-r]').forEach(b => b.onclick = async () => {
      const go = b.dataset.r === '1';
      closeModal();
      if (!go) return;
      try {
        const p = await api('device/probe-handshake', {});
        showFeatureProbe(p);
      } catch (e) { toast(e.message, true); }
    }));
}

function showFeatureProbe(p) {
  const handshake = p.probeMode === 'handshake';
  const notes = [];
  if (p.mock) notes.push('<div class="callout mock"><b>Mock backend.</b> No USB request was made.</div>');
  if (p.state === 'invalid-response') notes.push('<div class="callout warn">The response length was not the expected 8 bytes. The partial bytes are retained as evidence.</div>');
  if (handshake) {
    if (p.keyConfirmed) notes.push(`<div class="callout info"><b>Cipher key confirmed: ${esc(p.cipherKey || '—')}</b><br>The 0x83/GET_REPORT reply decrypted to the expected 0x83 command. No configuration was written.</div>`);
    else notes.push('<div class="callout warn">The handshake did not match a known key. No configuration was written.</div>');
  } else if (p.checksumValid === false && p.length === 8) {
    notes.push('<div class="callout warn">The decrypted reply does not carry a valid protocol checksum. This is reported as an invalid response, not treated as success.</div>');
  }
  const title = handshake ? 'Cipher handshake response' : 'Feature report response';
  const lead = handshake
    ? 'Read-only handshake. It identifies the cipher key and token; no configuration packet was sent.'
    : 'Read-only diagnostic. No configuration was written. The reply is not interpreted.';
  modal(`<h2>${title}</h2>
    <div class="callout info">${lead}</div>
    ${notes.join('')}
    <div class="kv">
      <div><span>Device</span><b>${esc(p.sysfsName || '—')}</b></div>
      <div><span>Interface</span><b>${esc(p.interface)}</b></div>
      <div><span>Report ID</span><b>${esc(p.reportId)}</b></div>
      <div><span>Response length</span><b>${esc(p.length || 0)} bytes</b></div>
      <div><span>Protocol checksum</span><b>${p.checksumValid ? 'valid' : 'not valid'}</b></div>
      ${handshake ? `<div><span>Cipher key</span><b>${esc(p.cipherKey || 'not confirmed')}</b></div><div><span>Token (would be echoed with 0x03)</span><b><code>${esc(p.tokenHex || '—')}</code></b></div>` : ''}
      <div><span>Configuration written</span><b>no</b></div>
    </div>
    <p class="muted small">${esc(p.request || '')}</p>
    <h3>Raw response</h3><pre>${esc(p.wireHex || '(no bytes)')}</pre>
    ${p.plainHex ? `<h3>Decrypted bytes</h3><pre>${esc(p.plainHex)}</pre>` : ''}
    <p class="muted small">${esc(p.note || '')}</p>
    <p class="muted small">This is not a “read from mouse” button-table feature. The button table still has no documented read-back.</p>
    <div class="foot"><button type="button" class="primary" data-r="0">Close</button></div>`,
    box => box.querySelectorAll('[data-r]').forEach(b => b.onclick = closeModal));
}

function deviceListCard(dev) {
  if (!dev.devices || !dev.devices.length) return '';
  if (!(dev.multiple || !dev.selected)) return '';
  const rows = dev.devices.map(d => `<div class="frow ${dev.selected && dev.selected.id === d.id ? 'on' : ''}">
    <div class="pmain"><b>${esc(d.id)}</b> <span class="muted small">${esc(d.product || 'Unknown product')} · ${esc(d.manufacturer || 'unknown manufacturer')} · ${d.bus}:${d.dev}</span><br>
      <span class="muted small">${esc(d.node)} · v${esc(d.usbVersion)} · bcdDevice ${esc(d.bcdDeviceText)} · ${d.interfaces.length} interfaces</span></div>
    <button type="button" class="small" data-device="${esc(d.id)}" ${dev.selected && dev.selected.id === d.id ? 'disabled' : ''}>${dev.selected && dev.selected.id === d.id ? 'Selected' : 'Use this device'}</button>
  </div>`).join('');
  return `<div class="card"><div class="row"><h2 class="inl">Detected target devices</h2><span class="grow"></span><span class="pill ${dev.multiple ? 'pending' : 'off'}">${dev.devices.length} present</span></div>
    <p class="muted small">Every matching 04d9:a09f device is listed. The application never chooses between multiple mice when no selection is stored.</p>${rows}</div>`;
}

function accessCard(dev) {
  const u = S.state.udev;
  if (!dev.selected) {
    return `<div class="card"><h2>USB access</h2><p class="muted">No target device is selected.</p>
      ${deviceListCard(dev)}
      <p class="small">Check the USB cable and port, then refresh. The application also needs a udev rule for the configuration interface.</p></div>`;
  }
  if (mockMode()) {
    return `<div class="card"><h2>USB access</h2><div class="callout mock"><b>Mock mode.</b> No USB device is opened and no hardware result is real.</div></div>`;
  }
  const a = dev.access || {};
  const sources = (u.sources || []).length ? `<p class="small">Compatible rule found in:<br>${u.sources.map(s => `<code>${esc(s)}</code>`).join('<br>')}</p>` : '<p class="small muted">No compatible uaccess rule was found in the standard rule directories.</p>';
  let advice = '';
  if (!a.writable) {
    advice = `<div class="callout warn"><b>This user cannot open the USB device node.</b>
      <p>Install the rule once, then reload udev and reconnect the mouse. From a source checkout:</p>
      <pre>sudo packaging/install-udev.sh
sudo udevadm control --reload-rules
sudo udevadm trigger --subsystem-match=usb --attr-match=idVendor=04d9 --attr-match=idProduct=a09f</pre>
      <p>A package installation places <code>70-solakaka-sm809.rules</code> in <code>/usr/lib/udev/rules.d/</code>. Never run the GUI with <code>sudo</code>; the GUI itself does not elevate privileges.</p></div>`;
  } else if (!u.installed) {
    advice = `<div class="callout info">Access currently works, but no compatible udev rule was found in the usual directories. This can happen with an existing rule elsewhere or a manual ACL. The application does not rely on root.</div>`;
  }
  return `<div class="card"><div class="row"><h2 class="inl">USB access</h2><span class="grow"></span><span class="pill ${a.writable ? 'ok' : 'bad'}">${a.writable ? 'Read/write' : 'Denied'}</span></div>
    <div class="kv"><div><span>Device node</span><b><code>${esc(a.deviceNode || '—')}</code></b></div><div><span>Exists</span><b>${a.exists ? 'yes' : 'no'}</b></div>
      <div><span>Readable</span><b>${a.readable ? 'yes' : 'no'}</b></div><div><span>Writable</span><b>${a.writable ? 'yes' : 'no'}</b></div></div>
    ${a.error ? `<p class="small warn-text">${esc(a.error)}</p>` : ''}
    <h3>udev permission</h3><p class="small">${u.installed ? 'Installed' : 'Not found'}${u.advice ? ' · ' + esc(u.advice) : ''}</p>${sources}${advice}</div>`;
}

function compatibilityCard(dev) {
  if (!dev.selected) return '';
  const c = dev.compatibility || {};
  const stateClass = c.state === 'verified' ? 'unverified' : c.state === 'permission-denied' || c.state === 'incompatible' ? 'bad' : c.state === 'mock' ? 'mock' : 'off';
  const stateLabel = c.state === 'verified' ? 'Protocol layout verified' : c.state === 'permission-denied' ? 'Permission denied' :
    c.state === 'incompatible' ? 'Layout mismatch' : c.state === 'mock' ? 'Mock' : c.state === 'error' ? 'Check failed' : 'Not verified';
  const checks = (c.checks || []).map(x => `<tr><td>${x.ok ? '<span class="mark yes">✓</span>' : '<span class="mark no">—</span>'}</td><td>${esc(x.name)}</td><td class="small muted">${esc(x.detail)}</td></tr>`).join('');
  return `<div class="card"><div class="row"><h2 class="inl">Protocol compatibility</h2><span class="grow"></span><span class="pill ${stateClass}">${esc(stateLabel)}</span></div>
    <p class="small">${esc(c.detail || 'Not checked')}</p>
    ${checks ? `<div class="tablewrap"><table><thead><tr><th></th><th>Check</th><th>Detail</th></tr></thead><tbody>${checks}</tbody></table></div>` : ''}
    <p class="muted small">This is a read-only interface and 28-byte HID report descriptor check. It is not a read-back of the mouse’s button table and not verification of any write.</p>
    ${c.reportDescriptorHex ? `<details class="more"><summary>Interface 2 HID report descriptor actually read through USBFS</summary><pre>${esc(c.reportDescriptorHex)}</pre></details>` : ''}
    <div class="row"><button type="button" id="devVerify">Verify communication</button>
      <button type="button" id="devReadFeature" ${c.state === 'verified' ? '' : 'disabled'} title="${c.state === 'verified' ? 'Sends one read-only HID GET_REPORT after the descriptor check' : 'Available only after the interface and descriptor are verified'}">Read feature report (diagnostic, read-only)</button>
      <button type="button" id="devProbeHandshake" ${c.state === 'verified' ? '' : 'disabled'} title="${c.state === 'verified' ? 'Sends the observed 0x83 read request and GET_REPORT; no 0x03 echo, configuration block or commit' : 'Available only after the interface and descriptor are verified'}">Probe cipher handshake (read-only)</button></div></div>`;
}

function deviceSafetyNotes() {
  return `<div class="card"><h2>Safety contract</h2><ul class="small safety">
    <li>The application never writes a configuration packet at startup, on reconnect, or on profile selection.</li>
    <li>Every write requires an explicit confirmation in the UI after the profile has been saved locally.</li>
    <li>Only the captured 64-byte table sequence is sent (0x83/GET_REPORT, 0x03 token echo, 0x12 header, two 32-byte output reports, 0x08 commit); no raw command console is exposed.</li>
    <li>The button table has no documented read-back command. A result is reported as “transfer completed — unverified”.</li>
    <li>The 0x83/GET_REPORT handshake probe is a read-only request for the firmware's cipher token. It is not a button-table or settings read-back.</li>
    <li>If a transfer fails after it has started, the application says the mouse state is unknown and does not silently retry.</li>
    <li>DPI, lighting, polling-rate, debounce and factory-reset value writes are not implemented: the captures show partial evidence, but not enough to safely address and preserve the related configuration.</li>
    <li>Software macros are host-side only. They are never written to the mouse and are not onboard macro storage.</li>
    <li>Mouse speed, scroll speed and double-click time on the Performance page are KDE Plasma OS settings, not mouse firmware.</li>
  </ul></div>`;
}

function viewDevice(v) {
  const dev = device();
  const selected = dev.selected;
  let summary;
  if (mockMode()) {
    summary = `<div class="card"><div class="row"><h2 class="inl">Target device</h2><span class="grow"></span><span class="pill mock">MOCK</span></div>
      <div class="callout mock"><b>Development mock backend.</b> No USB hardware is being addressed. This mode was enabled explicitly with <code>--mock</code> or <code>SM809_MOCK=1</code>.</div>
      <p>Use the mock backend only to exercise the UI and API. Its writes, records and compatibility checks are not hardware results.</p>
      <div class="row"><button type="button" id="devRefresh" class="primary">Refresh mock device</button><button type="button" id="devReconnect">Reconnect help</button><button type="button" id="devDiag">Export diagnostic report</button></div></div>`;
  } else if (!selected) {
    summary = `<div class="card"><div class="row"><h2 class="inl">Target device</h2><span class="grow"></span><span class="pill off">Not selected</span></div>
      <p>No SOLAKAKA SM809 Wired-class device (<code>04d9:a09f</code>) is selected. If the mouse is connected, check the cable and port, then refresh. Multiple matching devices require an explicit choice.</p>
      <div class="row"><button type="button" id="devRefresh" class="primary">Refresh device</button><button type="button" id="devReconnect">Reconnect help</button><button type="button" id="devDiag">Export diagnostic report</button></div></div>`;
  } else {
    summary = `<div class="card"><div class="row"><h2 class="inl">Target device</h2><span class="grow"></span><span class="pill ${gateClass(dev.writeGate)}">${esc(gateLabel(dev.writeGate))}</span></div>
      <p class="muted small">Holtek 04d9:a09f configuration protocol · the product string is shared by several OEM mice</p>
      <div class="kv">
        <div><span>USB product</span><b>${esc(selected.product || '—')}</b></div><div><span>Manufacturer string</span><b>${esc(selected.manufacturer || '—')}</b></div>
        <div><span>USB VID:PID</span><b>04d9:a09f</b></div><div><span>Device release (bcdDevice)</span><b>${esc(selected.bcdDeviceText)}</b></div>
        <div><span>USB version</span><b>${esc(selected.usbVersion)}</b></div><div><span>Speed</span><b>${esc(selected.speed || '—')}${selected.speed === '12' ? ' Mbps (Full Speed)' : ''}</b></div>
        <div><span>Serial string</span><b>${selected.serial ? esc(selected.serial) : 'none'}</b></div><div><span>Device node</span><b><code>${esc(selected.node)}</code></b></div>
        <div><span>Firmware version</span><b>not exposed</b></div><div><span>Max power</span><b>${selected.maxPowerMA} mA</b></div>
      </div>
      <div class="row" style="margin-top:12px"><button type="button" id="devRefresh" class="primary">Refresh device</button><button type="button" id="devReconnect">Reconnect help</button><button type="button" id="devDiag">Export diagnostic report</button></div>
      <p class="muted small">${esc(dev.identityNote || '')}</p></div>`;
  }
  const layers = (S.state.layers || []).map(ls => {
    const r = ls.record;
    return `<div class="frow"><div class="pmain"><b>Layer ${ls.layer}</b><br><span class="muted small">${r ? `${esc(r.outcome === 'mock-transfer-simulated' ? 'mock transfer simulated' : 'transfer completed — unverified')} · ${esc(formatDate(r.recordedAt))} · ${esc(r.profileName)} · ${esc(r.digest.slice(0, 12))}…` : 'No app-side write record'}</span></div><span class="pill ${r ? (r.outcome === 'mock-transfer-simulated' ? 'mock' : 'unverified') : 'off'}">${r ? (r.outcome === 'mock-transfer-simulated' ? 'mock' : 'unverified') : 'no record'}</span></div>
      <p class="muted small">${esc(ls.note)}</p>`;
  }).join('');
  v.innerHTML = `${summary}
    ${deviceListCard(dev)}
    ${selected ? `<div class="grid2">
      ${accessCard(dev)}
      ${compatibilityCard(dev)}
    </div>
    <div class="card"><div class="row"><h2 class="inl">Capability matrix</h2><span class="grow"></span><span class="muted small">protocol / implementation / hardware verification</span></div>
      <div class="tablewrap">${capabilityTable()}</div>
      <p class="muted small">“Hardware verified” for detection means the attached device was enumerated and its descriptors read. It does not mean a write, DPI value, lighting effect or macro was tested.</p></div>
    <div class="card"><h2>USB interfaces and communication capabilities</h2>
      <div class="tablewrap">${interfaceTable(selected)}</div>
      <p class="muted small">Interface 2 is the configuration channel: no input endpoint, so Linux does not create a hidraw node for it. The application claims it through USBFS. Interfaces 0 and 1 remain with usbhid.</p></div>
    ${reportDescriptorCard(selected)}
    <div class="card"><h2>Last app-side write records</h2>
      <p class="muted small">These are the tables this application says it sent. They are not a read-back from the mouse. The current device table remains unknown.</p>${layers}</div>
    ${deviceSafetyNotes()}
    <div class="card"><h2>Read-back limitation</h2><div class="callout warn"><b>The mouse cannot be asked for its current button table or settings.</b><br>The official-driver captures show a 0x83/GET_REPORT handshake that returns a six-byte cipher token, then the driver echoes it with 0x03 and writes configuration blocks. No capture contains a command that returns the table or any setting value. No “Read from mouse”, “current device table” or “verified applied” state is shown anywhere in this application.</div></div>` : ''}`;

  const bind = (id, fn) => { const el = v.querySelector('#' + id); if (el) el.onclick = fn; };
  bind('devRefresh', async () => {
    try { await api('device/rescan', {}); await reloadAll(false); toast('USB scan refreshed'); }
    catch (e) { toast(e.message, true); }
  });
  bind('devVerify', async () => {
    try {
      const st = await api('device/verify', {});
      S.state = st;
      await reloadAll(false);
      toast(st.device.compatibility.state === 'verified' ? 'Protocol layout verified (read-only)' : 'Verification: ' + st.device.compatibility.state, st.device.compatibility.state !== 'verified');
    } catch (e) { toast(e.message, true); }
  });
  bind('devReadFeature', featureProbeModal);
  bind('devProbeHandshake', handshakeProbeModal);
  bind('devReconnect', () => {
    modal(`<h2>Reconnect the mouse</h2>
      <p>The application cannot physically replug the mouse or reset the USB device. To reconnect safely:</p>
      <ol><li>Unplug the mouse’s USB cable, wait a few seconds, and plug it back in.</li>
      <li>Return here; the device list is rescanned every two seconds and automatically selects the only present target.</li>
      <li>If you just installed or changed a udev rule, run <code>sudo udevadm control --reload-rules</code> and <code>sudo udevadm trigger --subsystem-match=usb --attr-match=idVendor=04d9 --attr-match=idProduct=a09f</code>, then reconnect.</li>
      <li>Never run the GUI as root. Check <b>USB access</b> on this page for the exact permission error.</li></ol>
      <p class="muted small">Profiles are preserved across reconnects. The mouse’s stored button table, if it retained one, cannot be read by this application.</p>
      <div class="foot"><button type="button" class="primary" data-r="close">Close</button></div>`, box => box.querySelector('[data-r=close]').onclick = closeModal);
  });
  bind('devDiag', async () => {
    try {
      const d = await api('diagnostics');
      await saveTextFile('Export SM809 diagnostic report', 'solakaka-sm809-diagnostics.json', JSON.stringify(d, null, 2) + '\n');
    } catch (e) { toast(e.message, true); }
  });
  v.querySelectorAll('[data-device]').forEach(b => b.onclick = async () => {
    try {
      await api('device/select', { id: b.dataset.device });
      await reloadAll(false);
      toast('Selected ' + b.dataset.device);
    } catch (e) { toast(e.message, true); }
  });
}

// ---------------------------------------------------------------------------
// Software Macros (Host-side)

async function loadMacroStatus() {
  if (macroStatusLoading) return;
  macroStatusLoading = true;
  try { macroStatus = await api('macro/status'); macroStatusError = ''; }
  catch (e) { macroStatusError = e.message; }
  finally { macroStatusLoading = false; }
  if (tab === 'macros') renderView();
  else renderBanner();
}

const MACRO_KINDS = [
  ['key-down', 'Key down'], ['key-up', 'Key up'],
  ['mouse-down', 'Mouse down'], ['mouse-up', 'Mouse up'],
  ['wheel', 'Wheel'], ['delay', 'Delay'],
];

function macroKindOptions(selected) {
  return MACRO_KINDS.map(([k, l]) => `<option value="${k}" ${k === selected ? 'selected' : ''}>${esc(l)}</option>`).join('');
}
function macroIsMouseKind(k) { return k === 'mouse-down' || k === 'mouse-up'; }
function macroIsKeyKind(k) { return k === 'key-down' || k === 'key-up'; }

function macroStepValueHTML(step, i) {
  if (macroIsKeyKind(step.kind)) {
    return `<select data-step-code="${i}" aria-label="Step ${i + 1} key">${macroKeyOptions(step.code, false)}</select>`;
  }
  if (macroIsMouseKind(step.kind)) {
    return `<select data-step-code="${i}" aria-label="Step ${i + 1} mouse button">${macroKeyOptions(step.code, true)}</select>`;
  }
  return `<label class="field"><span>${step.kind === 'wheel' ? 'Wheel delta' : 'Delay (ms)'}</span><input type="number" data-step-value="${i}" min="${step.kind === 'wheel' ? -100 : 1}" max="${step.kind === 'wheel' ? 100 : 60000}" value="${Number(step.value || 0)}"></label>`;
}

function macroStepRow(step, i, n) {
  return `<div class="frow macrostep">
    <span class="muted small">${i + 1}</span>
    <select data-step-kind="${i}" aria-label="Step ${i + 1} kind">${macroKindOptions(step.kind)}</select>
    ${macroStepValueHTML(step, i)}
    <label class="field"><span>Delay before (ms)</span><input type="number" data-step-delay="${i}" min="0" max="60000" value="${Number(step.delayMs || 0)}"></label>
    <button type="button" class="small" data-step-up="${i}" title="Move up" ${i === 0 ? 'disabled' : ''}>↑</button>
    <button type="button" class="small" data-step-down="${i}" title="Move down" ${i === n - 1 ? 'disabled' : ''}>↓</button>
    <button type="button" class="small" data-step-del="${i}" title="Delete step">✕</button>
  </div>`;
}

function macroAddValueHTML(kind) {
  if (macroIsKeyKind(kind)) return `<select id="macroAddCode" aria-label="New step key">${macroKeyOptions(30, false)}</select>`;
  if (macroIsMouseKind(kind)) return `<select id="macroAddCode" aria-label="New step mouse button">${macroKeyOptions(0x110, true)}</select>`;
  return `<label class="field"><span>${kind === 'wheel' ? 'Wheel delta' : 'Delay (ms)'}</span><input type="number" id="macroAddValueInput" min="${kind === 'wheel' ? -100 : 1}" max="${kind === 'wheel' ? 100 : 60000}" value="${kind === 'wheel' ? 1 : 100}"></label>`;
}

function uniqueMacroName(base) {
  const names = new Set(macroList().map(m => String(m.name || '').toLowerCase()));
  if (!names.has(base.toLowerCase())) return base;
  for (let i = 2; i < 1000; i++) {
    const n = base + ' ' + i;
    if (!names.has(n.toLowerCase())) return n;
  }
  return base + ' ' + Date.now();
}

function macroPermissionHTML() {
  if (macroStatusError) return `<div class="callout err">${esc(macroStatusError)}</div>`;
  if (!macroStatus) return '<p class="muted">Checking host input permissions…</p>';
  const st = macroStatus;
  let h = `<div class="kv">
    <div><span>Playback /dev/uinput</span><b>${st.uinputAvailable ? 'available' : 'unavailable'}</b></div>
    <div><span>Recording /dev/input</span><b>${st.inputAvailable ? 'available' : 'unavailable'}</b></div>
    <div><span>Physical event devices</span><b>${(st.inputDevices || []).filter(d => !d.virtual).length}</b></div>
  </div>`;
  if (!st.uinputAvailable) {
    h += `<div class="callout warn"><b>Playback needs /dev/uinput write access.</b><br>${esc(st.uinputError || 'The device is not accessible.')}
      <p class="small">An example for a normal desktop user (do not run the GUI as root):</p>
      <pre>sudo groupadd -f uinput
sudo usermod -aG uinput "$USER"
echo 'KERNEL=="uinput", SUBSYSTEM=="misc", MODE="0660", GROUP="uinput", OPTIONS+="static_node=uinput"' | sudo tee /etc/udev/rules.d/70-sm809-uinput.rules
sudo udevadm control --reload-rules
sudo udevadm trigger --name-match=uinput</pre>
      <p class="small">Then log out and back in. Membership of the uinput group allows input injection; grant it only on a trusted single-user desktop. Some distributions already grant an ACL for the active session.</p></div>`;
  }
  if (!st.inputAvailable) {
    const inputErrs = st.inputErrors || [];
    const firstErr = inputErrs.length ? inputErrs[0] : 'No readable physical input device was found.';
    const more = inputErrs.length > 1 ? ' (+' + (inputErrs.length - 1) + ' more device errors)' : '';
    h += `<div class="callout warn"><b>Recording needs read access to /dev/input/event*.</b><br>${esc(firstErr + more)}
      <p class="small">This is a privacy-sensitive permission: it allows reading all keyboard and mouse input. On a trusted desktop, add the user to the input group (log out and back in):</p>
      <pre>sudo usermod -aG input "$USER"</pre>
      <p class="small">Alternatively, grant an ACL to the specific event nodes you need. The application never requests root and never installs this permission itself.</p></div>`;
  }
  const errs = [st.uinputError].concat(st.inputErrors || []).filter(Boolean);
  if (errs.length) h += `<details class="more"><summary>Host input errors</summary><pre>${esc(errs.join('\n'))}</pre></details>`;
  return h;
}

function viewMacros(v) {
  if (!draft) {
    v.innerHTML = '<div class="card"><h2>No profile</h2><p>Create a profile first; software macros are stored in the active application profile.</p></div>';
    return;
  }
  if (!macroStatus && !macroStatusLoading) loadMacroStatus();
  ensureMacroSelection();
  const macros = macroList();
  const m = macroById(selMacro);
  const saved = activeProfile();
  const savedMacro = saved && Array.isArray(saved.macros) ? saved.macros.find(x => x.id === selMacro) : null;
  const st = macroStatus;
  const recording = !!(st && st.recording);
  const playing = !!(st && st.playing);
  const uinputBlocked = !!(st && !st.uinputAvailable);
  const inputBlocked = !!(st && !st.inputAvailable);
  const mockBlocked = mockMode();
  const canPlay = !!(m && savedMacro && !dirty && !busy && !recording && !playing && !uinputBlocked && !mockBlocked);
  const playTitle = !m ? 'Select a macro' :
    !savedMacro ? 'Save the profile first; playback reads the saved macro' :
    dirty ? 'Save the profile first' :
    recording ? 'Stop recording first' :
    playing ? 'A macro is already playing' :
    mockBlocked ? 'Software macro playback is disabled in mock mode' :
    uinputBlocked ? 'Playback permission is not available' : 'Play this host-side macro';
  const listHTML = macros.length ? macros.map(x => `<div class="frow ${x.id === selMacro ? 'on' : ''}">
      <div class="pmain"><b>${esc(x.name)}</b><br><span class="muted small">${(x.steps || []).length} steps · ${esc(macroDurationText(x))} · repeat ×${Number(x.repeat && x.repeat.count ? x.repeat.count : 1)}</span></div>
      <button type="button" class="small" data-macro="${esc(x.id)}">${x.id === selMacro ? 'Selected' : 'Edit'}</button>
      <button type="button" class="small" data-macro-del="${esc(x.id)}" title="Delete this host-side macro">Delete</button>
    </div>`).join('') : '<p class="muted small">No software macros in this profile yet.</p>';
  let editor = '<p class="muted">Select or create a macro.</p>';
  if (m) {
    const steps = m.steps || [];
    editor = `<div class="row"><h2 class="inl">Macro editor</h2><span class="grow"></span><span class="pill info">Software Macro (Host-side)</span></div>
      <div class="row">
        <label class="field"><span>Name</span><input type="text" id="macroName" maxlength="80" value="${esc(m.name || '')}"></label>
        <label class="field"><span>Start delay (ms)</span><input type="number" id="macroStartDelay" min="0" max="60000" value="${Number(m.startDelayMs || 0)}"></label>
        <label class="field"><span>Repeat count</span><input type="number" id="macroRepeat" min="1" max="100" value="${Number(m.repeat && m.repeat.count ? m.repeat.count : 1)}"></label>
        <label class="field"><span>Interval between repeats (ms)</span><input type="number" id="macroRepeatInterval" min="0" max="60000" value="${Number(m.repeat && m.repeat.intervalMs || 0)}"></label>
      </div>
      <p class="muted small">Duration: <b>${esc(macroDurationText(m))}</b>. Start delay gives you time to move focus to the target window; injected input goes to whatever window is focused. Nothing here is stored on the mouse.</p>
      <h3>Steps (${steps.length})</h3>
      <div class="macrosteps">${steps.map((s, i) => macroStepRow(s, i, steps.length)).join('') || '<p class="muted small">No steps. Add one below.</p>'}</div>
      <div class="row" style="margin-top:12px">
        <label class="field"><span>Add step</span><select id="macroAddKind">${macroKindOptions('key-down')}</select></label>
        <span id="macroAddValue"></span>
        <label class="field"><span>Delay before (ms)</span><input type="number" id="macroAddDelay" min="0" max="60000" value="0"></label>
        <button type="button" id="macroAddStep">Add step</button>
      </div>
      <div class="row" style="margin-top:12px">
        <button type="button" class="primary" id="macroSave" ${dirty && !busy ? '' : 'disabled'}>Save profile</button>
        <button type="button" id="macroPlay" ${canPlay ? '' : 'disabled'} title="${esc(playTitle)}">Play</button>
        <button type="button" id="macroStop" ${playing ? '' : 'disabled'}>Stop playback</button>
        <span class="muted small">${playing ? 'Playing: ' + esc(st.playingMacro || '') : 'Playback uses Linux uinput.'}</span>
      </div>`;
  }
  v.innerHTML = `<div class="card">
      <div class="row"><h2 class="inl">Software Macro (Host-side)</h2><span class="grow"></span><span class="pill info">not onboard storage</span></div>
      <div class="callout info"><b>These macros run on the host, not in the mouse.</b> Definitions are stored in this application profile. Playback is injected through Linux uinput, which works under KDE Plasma Wayland without X11 tools. No macro bytes are sent to the mouse; onboard macro support is not established for this firmware.</div>
      ${mockBlocked ? '<div class="callout mock"><b>Mock mode.</b> Software macro playback and recording are disabled here because they would act on your real desktop, not on the mock mouse. Editing and saving are still available.</div>' : ''}
      <p class="muted small">The application window must not be the focused window when the first step runs. Use a start delay of about 2000 ms and switch to the target window after pressing Play.</p>
    </div>
    <div class="card"><div class="row"><h2 class="inl">Host input permissions</h2><span class="grow"></span><span class="pill ${st && st.uinputAvailable && st.inputAvailable ? 'ok' : 'off'}">${st && st.uinputAvailable && st.inputAvailable ? 'ready' : 'check'}</span></div>${macroPermissionHTML()}</div>
    <div class="card"><div class="row"><h2 class="inl">Recording</h2><span class="grow"></span><span class="pill ${recording ? 'pending' : 'off'}">${recording ? 'recording' : 'idle'}</span></div>
      <p class="muted small">Recording reads physical keyboards and mice through Linux evdev. It never reads the mouse's onboard table. The click or key used to stop recording may be captured as the last step; remove it in the editor before saving. A recording is not saved automatically.</p>
      <div class="row">
        <button type="button" id="macroRecStart" ${(!recording && !playing && !busy && !inputBlocked && !mockBlocked) ? '' : 'disabled'} title="${mockBlocked ? 'Recording is disabled in mock mode' : inputBlocked ? 'Recording permission is not available' : 'Record physical keyboard/mouse events through evdev'}">Start recording</button>
        <button type="button" id="macroRecStop" ${recording ? '' : 'disabled'}>Stop recording</button>
        <span class="muted small">${recording ? 'Recording… ' + (st.recordingSteps || 0) + ' steps' : 'Physical input devices visible: ' + ((st && st.inputDevices || []).filter(d => !d.virtual).length)}</span>
      </div>
    </div>
    <div class="card"><div class="row"><h2 class="inl">Macros in this profile</h2><span class="grow"></span><button type="button" id="macroNew" ${playing ? 'disabled' : ''}>New macro</button></div>${listHTML}</div>
    <div class="card" id="macroEditor">${editor}</div>`;

  const bind = (id, fn) => { const el = v.querySelector('#' + id); if (el) el.onclick = fn; };
  v.querySelectorAll('[data-macro]').forEach(b => b.onclick = () => { selMacro = b.dataset.macro; renderView(); });
  v.querySelectorAll('[data-macro-del]').forEach(b => b.onclick = async () => {
    const x = macroById(b.dataset.macroDel);
    if (!x) return;
    if (!await confirmBox('Delete software macro', `Delete the host-side macro “${esc(x.name)}”? The mouse is not changed.`, 'Delete', true)) return;
    draft.macros = macroList().filter(y => y.id !== b.dataset.macroDel);
    dirty = true;
    ensureMacroSelection();
    renderView();
  });
  bind('macroNew', () => {
    const macro = { id: newMacroId(), name: uniqueMacroName('New macro'), steps: [{ kind: 'delay', value: 100, delayMs: 0 }], repeat: { count: 1, intervalMs: 0 }, startDelayMs: 0 };
    draft.macros.push(macro);
    selMacro = macro.id;
    dirty = true;
    renderView();
  });
  bind('macroRecStart', async () => {
    try {
      macroStatus = await api('macro/record/start', {});
      macroStatusError = '';
      renderView();
      toast('Recording started in the background');
    } catch (e) { toast(e.message, true); }
  });
  bind('macroRecStop', async () => {
    try {
      const r = await api('macro/record/stop', {});
      macroStatus = r.status;
      const cap = r.capture || {};
      const steps = cap.steps || [];
      if (!steps.length) {
        toast('No input events were recorded', true);
      } else {
        const macro = {
          id: newMacroId(), name: uniqueMacroName('Recorded macro'),
          steps: steps.map(s => ({ kind: s.kind, code: s.code || 0, value: s.value || 0, delayMs: s.delayMs || 0 })),
          repeat: { count: 1, intervalMs: 0 }, startDelayMs: 0,
        };
        draft.macros.push(macro);
        selMacro = macro.id;
        dirty = true;
        if (cap.truncated) toast('Recording reached the step limit; later events were dropped', true);
        else if (cap.errors && cap.errors.length) toast('Recorded ' + steps.length + ' steps with warnings; see host permissions', true);
        else toast('Recorded ' + steps.length + ' steps');
      }
      renderView();
    } catch (e) { toast(e.message, true); }
  });
  bind('macroSave', saveProfile);
  bind('macroPlay', async () => {
    try {
      macroStatus = await api('macro/play', { profileId: S.activeProfile, macroId: selMacro });
      renderView();
      toast('Playing ' + (macroStatus.playingMacro || 'software macro'));
    } catch (e) { toast(e.message, true); }
  });
  bind('macroStop', async () => {
    try { macroStatus = await api('macro/stop', {}); renderView(); }
    catch (e) { toast(e.message, true); }
  });
  if (m) {
    const nameEl = v.querySelector('#macroName');
    if (nameEl) nameEl.onchange = () => { m.name = nameEl.value.trim(); dirty = true; renderView(); };
    const sd = v.querySelector('#macroStartDelay');
    if (sd) sd.onchange = () => { m.startDelayMs = Math.max(0, Math.min(60000, +sd.value || 0)); dirty = true; renderView(); };
    const rc = v.querySelector('#macroRepeat');
    if (rc) rc.onchange = () => { m.repeat = m.repeat || {}; m.repeat.count = Math.max(1, Math.min(100, +rc.value || 1)); dirty = true; renderView(); };
    const ri = v.querySelector('#macroRepeatInterval');
    if (ri) ri.onchange = () => { m.repeat = m.repeat || {}; m.repeat.intervalMs = Math.max(0, Math.min(60000, +ri.value || 0)); dirty = true; renderView(); };
    v.querySelectorAll('[data-step-kind]').forEach(el => el.onchange = () => {
      const i = +el.dataset.stepKind;
      const s = m.steps[i];
      if (!s) return;
      const nk = el.value;
      s.kind = nk;
      if (macroIsKeyKind(nk)) {
        if (!(s.code >= 1 && s.code <= 0x2ff) || (s.code >= 0x110 && s.code <= 0x117)) s.code = 30;
        s.value = 0;
      } else if (macroIsMouseKind(nk)) {
        if (!(s.code >= 0x110 && s.code <= 0x117)) s.code = 0x110;
        s.value = 0;
      } else if (nk === 'wheel') {
        s.code = 0;
        if (!s.value) s.value = 1;
      } else if (nk === 'delay') {
        s.code = 0;
        if (!s.value) s.value = 100;
      }
      dirty = true;
      renderView();
    });
    v.querySelectorAll('[data-step-code]').forEach(el => el.onchange = () => {
      const i = +el.dataset.stepCode;
      if (m.steps[i]) { m.steps[i].code = +el.value || 0; dirty = true; renderView(); }
    });
    v.querySelectorAll('[data-step-value]').forEach(el => el.onchange = () => {
      const i = +el.dataset.stepValue;
      if (m.steps[i]) { m.steps[i].value = +el.value || 0; dirty = true; renderView(); }
    });
    v.querySelectorAll('[data-step-delay]').forEach(el => el.onchange = () => {
      const i = +el.dataset.stepDelay;
      if (m.steps[i]) { m.steps[i].delayMs = Math.max(0, Math.min(60000, +el.value || 0)); dirty = true; renderView(); }
    });
    v.querySelectorAll('[data-step-up]').forEach(el => el.onclick = () => {
      const i = +el.dataset.stepUp;
      if (i > 0 && m.steps[i]) { [m.steps[i - 1], m.steps[i]] = [m.steps[i], m.steps[i - 1]]; dirty = true; renderView(); }
    });
    v.querySelectorAll('[data-step-down]').forEach(el => el.onclick = () => {
      const i = +el.dataset.stepDown;
      if (i < m.steps.length - 1 && m.steps[i]) { [m.steps[i + 1], m.steps[i]] = [m.steps[i], m.steps[i + 1]]; dirty = true; renderView(); }
    });
    v.querySelectorAll('[data-step-del]').forEach(el => el.onclick = () => {
      m.steps.splice(+el.dataset.stepDel, 1);
      dirty = true;
      renderView();
    });
    const addKind = v.querySelector('#macroAddKind');
    const addValue = v.querySelector('#macroAddValue');
    if (addKind && addValue) {
      const sync = () => { addValue.innerHTML = macroAddValueHTML(addKind.value); };
      sync();
      addKind.onchange = sync;
    }
    bind('macroAddStep', () => {
      if (!addKind) return;
      const kind = addKind.value;
      const delay = Math.max(0, Math.min(60000, +(v.querySelector('#macroAddDelay')?.value || 0)));
      let code = 0, value = 0;
      if (macroIsKeyKind(kind) || macroIsMouseKind(kind)) {
        code = +(v.querySelector('#macroAddCode')?.value || 0);
        if (!code) { toast('Choose a key or button first', true); return; }
      } else {
        value = +(v.querySelector('#macroAddValueInput')?.value || 0);
        if (kind === 'wheel' && !value) { toast('Wheel delta must not be zero', true); return; }
        if (kind === 'delay' && value <= 0) { toast('Delay must be positive', true); return; }
      }
      m.steps.push({ kind, code, value, delayMs: delay });
      dirty = true;
      renderView();
    });
  }
}

// ---------------------------------------------------------------------------
// Settings, unavailable features and the view router

function viewSettings(v) {
  const t = themeSetting();
  const sys = S.state.platform;
  v.innerHTML = `<div class="card"><h2>Appearance</h2>
      <div class="row"><label class="field"><span>Theme</span><select id="themeSel">
        <option value="system" ${t === 'system' ? 'selected' : ''}>Follow system (KDE / WebKit color scheme)</option>
        <option value="dark" ${t === 'dark' ? 'selected' : ''}>Dark</option>
        <option value="light" ${t === 'light' ? 'selected' : ''}>Light</option></select></label>
        <span class="muted small">The window frame follows KDE Plasma. The page follows the system color scheme when “Follow system” is selected.</span></div>
      <p class="muted small">The original SM809-Control visual language is preserved: compact dark surfaces, green accent, cards and profile tabs. A light palette is provided for light Plasma color schemes.</p></div>
    <div class="card"><h2>Desktop integration</h2>
      <ul class="small safety"><li>Native WebKitGTK window, no WebView2 and no Windows runtime.</li>
        <li>No X11 global hooks and no xdotool. Hardware button actions live in the mouse firmware. Software Macros (Host-side) use Linux uinput and are explicitly labelled as host-side, with separate permissions.</li>
        <li>KDE notifications use <code>notify-send</code> when available.</li>
        <li>Open/save dialogs use <code>kdialog</code> when available; the browser file input/download path is a fallback.</li>
        <li>The GUI never elevates privileges and never runs vendor Windows software or Wine.</li></ul>
      <p class="small">Session: <b>${esc(sys.sessionType || 'unknown')}</b> · Desktop: <b>${esc(sys.desktop || 'unknown')}</b> · Plasma: <b>${esc(sys.plasmaVersion || 'not detected')}</b> · KWin: <b>${esc(sys.kwinVersion || 'not detected')}</b></p></div>
    <div class="card"><h2>Storage</h2>
      <div class="kv"><div><span>Profiles / settings</span><b><code>${esc(sys.configDir)}</code></b></div><div><span>Logs / last-written journal</span><b><code>${esc(sys.stateDir)}</code></b></div>
        <div><span>Backups</span><b><code>${esc(sys.backupDir)}</code></b></div><div><span>Log file</span><b><code>${esc(sys.logFile)}</code></b></div>
        <div><span>Error log</span><b><code>${esc(sys.errorLogFile)}</code></b></div><div><span>Running as</span><b>uid ${sys.uid} · ${esc((sys.groups || []).join(', '))}</b></div></div></div>
    <div class="card"><h2>About</h2>
      <p><b>SM809 Control — Wired (Linux)</b> version ${esc(S.version)}</p>
      <p class="small">A Linux-native control application for the Holtek <code>04d9:a09f</code> protocol used by SOLAKAKA SM809 Wired and related OEM mice. The GUI visual language and reusable assets are adapted from <b>SM809-Control</b> (MIT). The Holtek protocol implementation is based on the <b>pcyes-argus-mouse-linux</b> reference (MIT), with the target cipher key, handshake and per-button encodings recovered from official-driver USBPcap captures. See <code>docs/PROTOCOL_CAPTURES.md</code>, <code>docs/HARDWARE_SUPPORT.md</code> and <code>docs/PROTOCOL_HOLTEK.md</code>. Software Macro (Host-side) uses Linux uinput/evdev and is never stored on the mouse.</p>
      <p class="small muted">This is independent software, not affiliated with SOLAKAKA, Holtek, E-Signal, PCYes or the authors of the reference projects.</p></div>`;
  const sel = v.querySelector('#themeSel');
  sel.onchange = async () => {
    const value = sel.value;
    try {
      const st = await api('settings/theme', { theme: value });
      S.state = st;
      themeSettingValue = value;
      try { localStorage.setItem('sm809.theme', value); } catch { /* ignore */ }
      applyThemeSetting();
      toast('Theme updated');
    } catch (e) { toast(e.message, true); }
  };
}

async function loadOSSettings() {
  if (osSettingsLoading) return;
  osSettingsLoading = true;
  osSettingsError = '';
  try { osSettings = await api('os-settings'); }
  catch (e) { osSettingsError = e.message; osSettings = null; }
  finally { osSettingsLoading = false; }
  if (tab === 'performance') renderView();
}

function perfFirmwareCard(selected) {
  const polling = pollingDescriptorText(selected);
  return `<div class="card">
    <div class="row"><h2 class="inl">Firmware settings</h2><span class="grow"></span><span class="pill off">Capture evidence only</span></div>
    <div class="callout warn"><b>This page does not send DPI, polling, sensor, debounce or lighting values to the mouse.</b>
      The official-driver captures provide partial evidence for polling (0x01), DPI (0x11/0x10) and lighting (0x0d), but not a complete safe transaction. No value command is guessed here.</div>
    <div class="tablewrap"><table><thead><tr><th>Setting</th><th>Status</th><th>Evidence</th></tr></thead><tbody>
      <tr><td>Polling rate</td><td><span class="pill off">Partial evidence</span></td><td class="small">${esc(polling)} Capture 02 changed the 0x01 argument from 01 to 02 for 1000→500 Hz; other rates and the write transaction are unknown. Polling-rate +/−/cycle exist as firmware button actions.</td></tr>
      <tr><td>Debounce / key response</td><td><span class="pill off">Unknown</span></td><td class="small">No debounce command is identified. Per-button rapid-fire interval/count exists in the button table; it is not a global debounce setting.</td></tr>
      <tr><td>Sensor / LOD / sleep / motion</td><td><span class="pill off">Unknown</span></td><td class="small">No sensor, lift-off, sleep or motion-value command is identified in the captures.</td></tr>
    </tbody></table></div>
    <div class="row" style="margin-top:12px"><button type="button" id="perfToButtons" class="primary">Assign firmware button actions</button>
      <span class="muted small">DPI +/−/cycle, polling-rate cycle and lighting-mode cycle are button-table action codes. They execute in the mouse firmware, not through this page.</span></div>
  </div>`;
}

function perfCapabilityCard() {
  const names = ['Polling Rate', 'Mouse Speed', 'Scroll Speed', 'Double Click Speed', 'Debounce / Key Response'];
  const rows = names.map(n => capByFeature(n)).filter(Boolean).map(c => `<tr>
    <td><b>${esc(c.feature)}</b></td><td>${mark(c.implemented)}</td><td>${mark(c.hardwareVerified)}</td>
    <td class="small">${esc(c.status || '')}</td><td class="small muted">${esc(c.note)}</td></tr>`).join('');
  return `<div class="card"><h2>Capability record</h2>
    <div class="tablewrap"><table class="cap-table"><thead><tr><th>Feature</th><th>Backend</th><th>Hardware verified</th><th>Status</th><th>Evidence / limitation</th></tr></thead><tbody>${rows}</tbody></table></div></div>`;
}

function perfOSCard(os) {
  if (!os) return '';
  if (!os.available) {
    const dc = os.doubleClick || {};
    return `<div class="card"><div class="row"><h2 class="inl">KDE Plasma OS pointer settings</h2><span class="grow"></span><span class="pill off">Unavailable</span></div>
      <div class="callout warn">${esc(os.reason || 'KDE/KWin pointer settings are not available.')}</div>
      <p class="small">These are host-level settings. Use KDE System Settings → Mouse &amp; Touchpad. The application neither simulates them nor presents them as mouse firmware.</p>
      ${dc.available ? `<p class="muted small">Global KDE double-click interval (read-only here): ${esc(dc.intervalMs)} ms.</p>` : ''}
    </div>`;
  }
  const d = os.device || {};
  const dc = os.doubleClick || {};
  const scrollOpts = (os.scrollFactors || []).map(v => `<option value="${v}" ${Math.abs(v - (d.scrollFactor || 1)) < 1e-9 ? 'selected' : ''}>${v}×</option>`).join('');
  const canAccel = !!d.supportsPointerAcceleration;
  const canProfile = !!(d.supportsPointerAccelerationProfileAdaptive || d.supportsPointerAccelerationProfileFlat);
  const dcDisabled = dc.available ? '' : 'disabled';
  return `<div class="card">
    <div class="row"><h2 class="inl">KDE Plasma OS pointer settings</h2><span class="grow"></span><span class="pill info">KDE/KWin · host level</span></div>
    <div class="callout info"><b>These are not mouse firmware settings.</b> KWin owns libinput on Wayland; this uses the same
      <code>org.kde.KWin.InputDevice</code> D-Bus properties as Plasma’s Mouse &amp; Touchpad KCM. Values persist in KDE
      configuration and are not stored on the mouse.</div>
    <div class="kv">
      <div><span>KWin pointer</span><b>${esc(d.name || '—')}</b></div>
      <div><span>Evdev sysname</span><b><code>${esc(d.sysName || '—')}</code></b></div>
      <div><span>USB identity</span><b>${d.vendor ? '0x' + d.vendor.toString(16).padStart(4, '0') + ':0x' + d.product.toString(16).padStart(4, '0') : '—'}</b></div>
      <div><span>Supports pointer acceleration</span><b>${canAccel ? 'yes' : 'no'}</b></div>
    </div>
    <h3>Pointer speed (OS pointer acceleration)</h3>
    <div class="row">
      <label class="field"><span>Acceleration value (${esc(os.pointerAccelerationMin)} … ${esc(os.pointerAccelerationMax)})</span>
        <input type="number" id="osAccel" min="${os.pointerAccelerationMin}" max="${os.pointerAccelerationMax}" step="0.01" value="${Number(d.pointerAcceleration || 0).toFixed(2)}" ${canAccel ? '' : 'disabled'}></label>
      <label class="check"><input type="checkbox" id="osAccelOn" ${d.pointerAccelerationProfileAdaptive ? 'checked' : ''} ${canProfile ? '' : 'disabled'}>Enable pointer acceleration (adaptive)</label>
    </div>
    <p class="muted small">OS pointer acceleration, not sensor DPI. It affects pointer movement for this mouse in every application.</p>
    <h3>Scroll speed</h3>
    <div class="row"><label class="field"><span>Scroll factor</span><select id="osScroll" ${d.supportsScrollFactor ? '' : 'disabled'}>${scrollOpts}</select></label></div>
    <div class="row"><label class="check"><input type="checkbox" id="osNatural" ${d.naturalScroll ? 'checked' : ''} ${d.supportsNaturalScroll ? '' : 'disabled'}>Natural scrolling (invert wheel direction)</label></div>
    <h3>Double-click interval (global KDE setting)</h3>
    <div class="row"><label class="field"><span>Double-click interval (ms, ${esc(dc.minMs || 100)}–${esc(dc.maxMs || 2000)})</span>
      <input type="number" id="osDoubleClick" min="${dc.minMs || 100}" max="${dc.maxMs || 2000}" step="10" value="${dc.intervalMs || 400}" ${dcDisabled}></label></div>
    <p class="muted small">Desktop-wide KDE setting (kdeglobals [KDE] DoubleClickInterval), not a mouse debounce setting. ${dc.available ? '' : esc(dc.reason || '')}</p>
    <div class="row"><button type="button" id="osApply" class="primary">Apply OS settings</button>
      <button type="button" id="osReload">Reload</button>
      <span class="muted small">Every changed property is read back before success is reported.</span></div>
    <p class="muted small">${esc(os.note || '')}</p>
  </div>`;
}

function viewPerformance(v) {
  const selected = device() && device().selected;
  const head = `<div class="card"><div class="row"><h2 class="inl">Performance</h2><span class="grow"></span><span class="pill info">Firmware + OS separation</span></div>
    <p class="muted small">The official-driver captures give partial evidence for polling, DPI and lighting, but no complete performance value command set is implemented. KDE Plasma pointer settings are handled separately below and are never presented as mouse firmware.</p></div>`;
  const bind = (id, fn) => { const el = v.querySelector('#' + id); if (el) el.onclick = fn; };
  if (osSettingsError) {
    v.innerHTML = `${head}${perfFirmwareCard(selected)}<div class="card"><h2>KDE Plasma OS pointer settings</h2>
      <div class="callout err">${esc(osSettingsError)}</div><button type="button" id="osReload">Retry</button></div>`;
    bind('osReload', () => { osSettings = null; osSettingsError = ''; renderView(); });
    bind('perfToButtons', () => { tab = 'buttons'; selGroup = 'performance'; try { localStorage.setItem('sm809.tab', tab); } catch { /* ignore */ } renderAll(); });
    return;
  }
  if (!osSettings) {
    v.innerHTML = `${head}${perfFirmwareCard(selected)}<div class="card"><h2>KDE Plasma OS pointer settings</h2>
      <p class="muted">${osSettingsLoading ? 'Reading KDE/KWin pointer settings…' : 'Reading KDE/KWin pointer settings…'}</p></div>`;
    if (!osSettingsLoading) loadOSSettings();
    bind('perfToButtons', () => { tab = 'buttons'; selGroup = 'performance'; try { localStorage.setItem('sm809.tab', tab); } catch { /* ignore */ } renderAll(); });
    return;
  }
  v.innerHTML = `${head}${perfFirmwareCard(selected)}${perfOSCard(osSettings)}${perfCapabilityCard()}`;
  bind('perfToButtons', () => { tab = 'buttons'; selGroup = 'performance'; try { localStorage.setItem('sm809.tab', tab); } catch { /* ignore */ } renderAll(); });
  bind('osReload', () => { osSettings = null; osSettingsError = ''; renderView(); });
  bind('osApply', async () => {
    const d = osSettings.device || {};
    const dc = osSettings.doubleClick || {};
    const body = {};
    const accel = Number(v.querySelector('#osAccel').value);
    if (Number.isFinite(accel) && Math.abs(accel - (d.pointerAcceleration || 0)) > 1e-6) body.pointerAcceleration = accel;
    const accelOn = v.querySelector('#osAccelOn').checked;
    if (accelOn !== !!d.pointerAccelerationProfileAdaptive) body.accelerationEnabled = accelOn;
    const scroll = Number(v.querySelector('#osScroll').value);
    if (Number.isFinite(scroll) && Math.abs(scroll - (d.scrollFactor || 1)) > 1e-9) body.scrollFactor = scroll;
    const natural = v.querySelector('#osNatural').checked;
    if (natural !== !!d.naturalScroll) body.naturalScroll = natural;
    const doubleClick = Number(v.querySelector('#osDoubleClick').value);
    if (Number.isFinite(doubleClick) && doubleClick !== (dc.intervalMs || 400)) body.doubleClickIntervalMs = doubleClick;
    if (!Object.keys(body).length) { toast('No OS setting changed'); return; }
    try {
      const res = await api('os-settings', body);
      if (res && res.settings) osSettings = res.settings;
      renderView();
      toast(res.message || 'OS settings applied');
    } catch (e) { toast(e.message, true); }
  });
}

function unsupportedContent(id) {
  if (id === 'dpi') return {
    title: 'DPI value configuration', feature: 'DPI',
    lead: 'The captures show partial DPI traffic, but not enough to set DPI values safely.',
    body: 'The official driver writes a 0x11 index/08 block of eight one-byte values, a 0x10 index/18 table of RGB colours, and a 0x0d lighting command. One captured DPI change (3200 to 3300) changed a single 0x11 byte from 0x26 to 0x27, so the value scale is likely one step per 100 DPI, but the complete encoding, stage count, active-stage selection and required transaction are not established. Writing a guessed DPI table could overwrite the mouse’s current values. The DPI +, DPI − and DPI-cycle actions can still be assigned to a button; those execute in the firmware.',
    action: 'Assign firmware DPI controls to a button',
  };
  if (id === 'lighting') return {
    title: 'Lighting configuration', feature: 'Lighting',
    lead: 'The captures show a likely lighting command, but brightness, speed, colour and zones are not established.',
    body: 'The official driver sends a 0x0d command with three data bytes. Its first byte changed with the observed lighting mode (00 off, 01 standard, 04 wave, 02 breath) and the vendor driver also writes 8×RGB colour tables with 0x10 index/18. The remaining 0x0d bytes and the transaction were not isolated by labelled captures, so this application does not expose mode, colour, brightness or speed controls. The firmware’s lighting-mode cycle action can still be assigned to a button.',
    action: 'Assign a lighting-mode cycle button',
  };
  return {
    title: 'Onboard macro configuration', feature: 'Hardware Macros',
    lead: 'No onboard macro storage, upload or playback command is identified for this Holtek protocol.',
    body: 'No capture contains macro storage, upload or playback traffic for this device, so onboard navigation macros are not offered. Software Macro (Host-side) is implemented separately on the Macros page using Linux uinput/evdev; it is never written to the mouse and is not onboard storage.',
    action: null,
  };
}

function viewUnsupported(v, id) {
  const c = unsupportedContent(id);
  const cap = capByFeature(c.feature);
  v.innerHTML = `<div class="card unsupported">
      <div class="row"><h2 class="inl">${esc(c.title)}</h2><span class="grow"></span><span class="pill off">Not available</span></div>
      <div class="callout warn" style="margin-top:12px"><b>${esc(c.lead)}</b></div>
      <p>${esc(c.body)}</p>
      ${c.action ? `<div class="row"><button type="button" id="toButtons" class="primary">${esc(c.action)}</button><span class="muted small">Opens Buttons; nothing is written until you Save and Write.</span></div>` : ''}
      <h3>Capability record</h3>
      <div class="tablewrap"><table class="cap-table"><thead><tr><th>Feature</th><th>GUI</th><th>Protocol</th><th>Backend</th><th>Hardware verified</th><th>Status</th></tr></thead>
        <tbody><tr><td><b>${esc(c.feature)}</b></td><td>${cap ? mark(cap.gui) : '—'}</td><td>${cap ? mark(cap.protocolIdentified) : '—'}</td><td>${cap ? mark(cap.implemented) : '—'}</td><td>${cap ? mark(cap.hardwareVerified) : '—'}</td><td class="small">${cap ? esc(cap.status || '') : '—'}</td></tr></tbody></table></div>
      ${cap ? `<p class="muted small">${esc(cap.note)}</p>` : ''}
      <p class="muted small">The product category advertises DPI, lighting and/or macros for some OEM mice sharing 04d9:a09f. Marketing specifications are not evidence of a command set for this firmware, so they are not turned into controls.</p>
    </div>`;
  const btn = v.querySelector('#toButtons');
  if (btn) btn.onclick = () => {
    tab = 'buttons';
    selGroup = 'performance';
    try { localStorage.setItem('sm809.tab', tab); } catch { /* ignore */ }
    renderAll();
  };
}

function renderView() {
  const v = $('#view');
  if (!v || !S) return;
  if (tab === 'buttons') { viewButtons(v); return; }
  if (tab === 'profiles') { viewProfiles(v); return; }
  if (tab === 'device') { viewDevice(v); return; }
  if (tab === 'settings') { viewSettings(v); return; }
  if (tab === 'performance') { viewPerformance(v); return; }
  if (tab === 'macros') { viewMacros(v); return; }
  viewUnsupported(v, tab);
}

// ---------------------------------------------------------------------------
// boot

(async function boot() {
  applyThemeSetting();
  try {
    await reloadAll(true);
    pollState();
    setInterval(pollState, 2000);
  } catch (e) {
    reportError((e && e.stack) || String(e), 'boot');
    $('#view').innerHTML = `<div class="card"><h2>SM809 Control could not start</h2><div class="callout err">${esc(e.message)}</div><p class="small">The local API is not reachable or the interface failed to initialize. Check the application log.</p></div>`;
    toast(e.message, true);
  }
})();

window.addEventListener('beforeunload', e => {
  if (dirty) { e.preventDefault(); e.returnValue = ''; }
});
