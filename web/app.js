'use strict';
// SM809 — user interface for the Solakaka SM809 mouse configuration protocol.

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
  setTimeout(() => d.remove(), err ? 6500 : 3200);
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
  // A state poll may have noticed an external profile change while the modal
  // covered the page. Apply it only after the dialog is gone.
  if (pendingActiveSync && !switchingProfile && !switchRequestPending) {
    pendingActiveSync = false;
    reloadPreservingDraft().catch(e => reportError((e && e.stack) || e, 'profile-sync'));
  }
}
$('#modal').addEventListener('mousedown', e => { if (e.target.id === 'modal') closeModal(); });
document.addEventListener('keydown', e => {
  if (e.key === 'Escape' && modalOpen) { closeModal(); return; }
  if (e.key === 'Escape') closeMenus();
});
window.addEventListener('resize', () => { if (openMenuEl) closeMenus(); });

function confirmBox(title, text, okLabel, danger) {
  return new Promise(res => {
    modal(`<h2>${esc(title)}</h2><div class="modal-text">${text}</div><div class="foot"><button type="button" data-r="0">Cancel</button><button type="button" class="${danger ? 'danger' : 'primary'}" data-r="1">${esc(okLabel)}</button></div>`,
      box => box.querySelectorAll('[data-r]').forEach(b => b.onclick = () => { closeModal(); res(b.dataset.r === '1'); }));
  });
}
function promptBox(title, value, okLabel = 'OK') {
  return new Promise(res => {
    modal(`<h2>${esc(title)}</h2><input type="text" id="pb" class="modal-input" value="${esc(value)}"><div class="foot"><button type="button" data-r="0">Cancel</button><button type="button" class="primary" data-r="1">${esc(okLabel)}</button></div>`,
      box => {
        const inp = box.querySelector('#pb');
        inp.focus(); inp.select();
        const done = ok => { const v = inp.value.trim(); closeModal(); res(ok ? v : null); };
        inp.onkeydown = e => { if (e.key === 'Enter') done(true); if (e.key === 'Escape') done(false); };
        box.querySelectorAll('[data-r]').forEach(b => b.onclick = () => done(b.dataset.r === '1'));
      });
  });
}

// ---------------------------------------------------------------------------
// icons and theme

const ICONS = {
  profiles: '<path d="M4 7.5 12 3l8 4.5-8 4.5-8-4.5Z"/><path d="m4 12 8 4.5 8-4.5"/><path d="m4 16.5 8 4.5 8-4.5"/>',
  keys: '<rect x="6" y="2.8" width="12" height="18.4" rx="6"/><path d="M12 3.4v6.1"/><path d="M9.5 9.5h5"/>',
  performance: '<path d="M4 18a8 8 0 1 1 16 0"/><path d="m12 18 4.2-6.2"/><path d="M5.5 18h13"/>',
  lighting: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2M12 19.5v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2.5 12h2M19.5 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
  settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z"/>',
  more: '<path d="M12 5h.01M12 12h.01M12 19h.01" stroke-width="3"/>',
  lock: '<rect x="5" y="10.5" width="14" height="10" rx="2"/><path d="M8 10.5V7a4 4 0 0 1 8 0v3.5"/>',
  chevron: '<path d="m6 9 6 6 6-6"/>',
  check: '<path d="m5 12 4.5 4.5L19 7"/>',
};
function icon(name, cls = '') {
  return `<svg class="ico ${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONS[name] || ''}</svg>`;
}

function themeSetting() { return themeSettingValue; }
// Both mouse photographs share the same framing; only the backdrop follows
// the theme. Keep using the single mouse component and swap its source when
// the theme changes, including when the system preference changes.
function mousePhotoForTheme() {
  return document.documentElement.dataset.theme === 'light' ? SM809_MOUSE_PHOTO : SM809_MOUSE_PHOTO_DARK;
}
function syncMousePhoto() {
  const src = mousePhotoForTheme();
  document.querySelectorAll('img.mouse-photo').forEach(img => {
    if (img.getAttribute('src') !== src) img.setAttribute('src', src);
  });
}
function preloadMousePhotos() {
  for (const src of [SM809_MOUSE_PHOTO, SM809_MOUSE_PHOTO_DARK]) {
    const img = new Image();
    img.src = src;
  }
}
function applyThemeSetting() {
  const setting = themeSetting();
  const light = setting === 'light' || (setting === 'system' && window.matchMedia &&
    window.matchMedia('(prefers-color-scheme: light)').matches);
  document.documentElement.dataset.theme = light ? 'light' : 'dark';
  syncMousePhoto();
}
if (window.matchMedia) {
  const mq = window.matchMedia('(prefers-color-scheme: light)');
  const fn = () => { if (themeSetting() === 'system') applyThemeSetting(); };
  if (mq.addEventListener) mq.addEventListener('change', fn); else if (mq.addListener) mq.addListener(fn);
}

// ---------------------------------------------------------------------------
// application state

const TABS = [
  { id: 'profiles', label: 'Profiles', icon: 'profiles' },
  { id: 'keys', label: 'Keys', icon: 'keys' },
  { id: 'performance', label: 'Performance', icon: 'performance' },
  { id: 'lighting', label: 'Lighting', icon: 'lighting' },
];
const TAB_ALIASES = { buttons: 'keys', dpi: 'performance', device: 'keys', settings: 'keys' };
let tab = (() => {
  try {
    let t = localStorage.getItem('sm809.tab') || 'keys';
    t = TAB_ALIASES[t] || t;
    return TABS.some(x => x.id === t) ? t : 'keys';
  } catch { return 'keys'; }
})();

let S = null;              // /api/all
let draft = null;          // editable copy of the active profile
let dirty = false;
let selSlot = -1;          // 0..15
let selGroup = 'mouse';
let busy = false;
let polling = false;
let lastPagebarSig = '';
let lastHeaderSig = '';
let openMenuEl = null;
let openMenuAnchor = null;
let switchingProfile = '';       // id of the profile currently being activated
let switchRequestPending = false; // a switch is waiting for the unsaved-changes prompt
let pendingActiveSync = false;   // active profile changed while a modal was open

let osSettings = null;          // last /api/os-settings response
let osSettingsLoading = false;
let osSettingsError = false;

function activeProfile() {
  if (!S) return null;
  return S.profiles.find(p => p.id === S.activeProfile) || null;
}
function profileById(id) { return (S && S.profiles.find(p => p.id === id)) || null; }
function buttonEntries() { return (draft && Array.isArray(draft.buttons)) ? draft.buttons : []; }
function currentEntry() { return buttonEntries()[selSlot] || [0, 0, 0, 0]; }
function device() { return S ? S.state.device : null; }
function gate() { return device() ? device().writeGate : 'loading'; }
function mockMode() { return !!(S && (S.state.mock || S.mock)); }
function gateUsable() { const g = gate(); return g === 'ready' || g === 'mock'; }
function busyNow() { return busy || !!switchingProfile; }

// Physical button record for a 0-based table slot. The capture-derived
// button number -> slot map comes from the server, never from list position.
function physicalButtonForSlot(i) {
  return (S && Array.isArray(S.physicalButtons)) ? (S.physicalButtons.find(pb => pb.slot === i + 1) || null) : null;
}
function physicalForSlot(i) {
  const pb = physicalButtonForSlot(i);
  return pb ? pb.number : null;
}
function lockedButtonForSlot(i) {
  const pb = physicalButtonForSlot(i);
  return !!(pb && pb.locked);
}
function defaultSelectableSlot() {
  const pbs = (S && Array.isArray(S.physicalButtons)) ? S.physicalButtons.slice() : [];
  const first = pbs.filter(pb => !pb.locked).sort((a, b) => a.number - b.number)[0];
  return first ? first.slot - 1 : 0;
}

function adoptActive() {
  const p = activeProfile();
  if (!p) { draft = null; dirty = false; return; }
  draft = clone(p);
  if (!draft.performance && S && S.performanceDefaults) draft.performance = clone(S.performanceDefaults);
  if (!draft.lighting && S && S.lightingDefaults) draft.lighting = clone(S.lightingDefaults);
  dirty = false;
  if (!Array.isArray(draft.buttons)) draft.buttons = Array.from({ length: 16 }, () => [0, 0, 0, 0]);
  if (selSlot < 0 || selSlot > 15) selSlot = defaultSelectableSlot();
  if (!S.actions || !S.actions.some(g => g.id === selGroup)) selGroup = 'mouse';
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
  lastPagebarSig = '';
  renderAll();
}

async function reloadPreservingDraft() {
  const all = await api('all');
  S = all;
  indexActions();
  if (!draft) adoptActive();
  else if (!S.profiles.some(p => p.id === draft.id)) adoptActive();
  else if (!dirty && draft.id !== S.activeProfile) adoptActive();
  renderAll();
}

async function guardDirty() {
  if (!dirty) return true;
  return confirmBox('Unsaved changes', 'The edits in the current profile have not been saved. They will be discarded. Continue?', 'Discard changes', true);
}

// ---------------------------------------------------------------------------
// code and action helpers

const codeEq = (a, b) => a && b && a[0] === b[0] && a[1] === b[1] && a[2] === b[2] && a[3] === b[3];
const codeKey = c => (c || []).join(',');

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
  if (!c) return 'None';
  const k = codeKey(c);
  if (S && S.fixedByCode && S.fixedByCode.has(k)) return S.fixedByCode.get(k).label;
  if (c[0] === 0x0a && c[1] === 0xf0) {
    return c[3] === 0 ? `Rapid fire (${c[2]} ms, while held)` : `Rapid fire (${c[2]} ms, ${c[3]} clicks)`;
  }
  if (c[0] === 0x00 && c[1] !== 0) return comboLabel(c[1], c[2]);
  if (c[0] === 0x00 && c[1] === 0 && c[2] !== 0 && c[3] === 0) return keyName(c[2]);
  return 'Unsupported action';
}

function actionIsKnown(c) {
  if (!c) return true;
  if (S && S.fixedByCode && S.fixedByCode.has(codeKey(c))) return true;
  if (c[0] === 0x0a && c[1] === 0xf0) return true;
  if (c[0] === 0x00 && (c[1] !== 0 || (c[2] !== 0 && c[3] === 0))) return true;
  return false;
}

function groupForCode(c) {
  if (!c) return 'mouse';
  if (c[0] === 0x0a && c[1] === 0xf0) return 'rapidfire';
  if (c[0] === 0x00 && (c[1] !== 0 || c[2] !== 0)) return 'keyboard';
  if (S && S.groupByCode && S.groupByCode.has(codeKey(c))) return S.groupByCode.get(codeKey(c));
  return 'mouse';
}

function setEntry(entry) {
  if (!draft) return;
  if (lockedButtonForSlot(selSlot)) {
    const pb = physicalButtonForSlot(selSlot);
    toast(`Button ${pb ? pb.number : selSlot + 1} is locked to ${pb && pb.lockedTo ? pb.lockedTo : 'an essential click'} and cannot be reassigned.`, true);
    return;
  }
  const entries = clone(buttonEntries());
  entries[selSlot] = entry;
  if (!entries.some(isPrimaryClick)) {
    toast('Keep at least one left, right or middle click in the button table.', true);
    return;
  }
  draft.buttons = entries;
  markDirty(true);
}

// ---------------------------------------------------------------------------
// messages and persistence

function friendlyError(e) {
  const code = e && e.code;
  const msg = String((e && e.message) || '');
  switch (code) {
    case 'name-taken': return 'A profile with that name already exists.';
    case 'last-profile': return 'The only profile cannot be deleted.';
    case 'not-found': return 'That item no longer exists.';
    case 'permission-denied':
    case 'node-missing': return 'The mouse cannot be accessed. Install the SM809 udev rule and reconnect it.';
    case 'device-disconnected': return 'The mouse is disconnected.';
    case 'write-gate-closed': return 'The mouse is not ready. Check the connection and try again.';
    case 'not-acknowledged': return 'The change was cancelled.';
    case 'write-not-sent': return 'The settings could not be sent to the mouse.';
    case 'write-failed-device-state-unknown': return 'The transfer was interrupted. Reconnect the mouse, then apply the settings again.';
    case 'mock-mode': return 'This action is unavailable in demo mode.';
    case 'os-settings-unavailable': return 'KDE pointer settings are not available in this session.';
    case 'os-settings-failed': return 'The KDE pointer settings could not be changed.';
    case 'invalid-os-setting': return 'One of the pointer values is out of range.';
    case 'unsafe-table': return 'The button table is not valid. Buttons 12 (Left Click) and 13 (Right Click) are locked and cannot be changed.';
    case 'profile-not-found': return 'That profile no longer exists.';
    case 'no-selected-device': return 'Select a mouse first.';
    case 'device-not-present': return 'That mouse is no longer connected.';
    case 'scan-failed': return 'The device list could not be refreshed.';
    case 'not-active-profile': return 'Select that profile before applying it.';
    case 'interface-busy': return 'The mouse is busy in another application. Close it and try again.';
  }
  if (/DPI .*outside|must be .* multiple|lighting|performance:/i.test(msg)) return 'One of the settings is out of range.';
  if (/profile name/i.test(msg)) return 'Enter a valid profile name.';
  if (/import|profile file|config version|profile/i.test(msg)) return 'That file is not a valid SM809 profile.';
  return 'Something went wrong. Please try again.';
}

function markDirty(rerender) {
  dirty = true;
  renderPagebar();
  if (rerender !== false) renderView();
}

async function saveDraft(silent) {
  if (!draft) return false;
  if (!dirty) return true;
  if (busyNow()) return false;
  busy = true;
  renderPagebar();
  try {
    await api('profile/save', { profile: draft });
  } catch (e) {
    busy = false;
    renderPagebar();
    toast(friendlyError(e), true);
    return false;
  }
  busy = false;
  try {
    await reloadAll(true);
  } catch (e) {
    renderPagebar();
    toast('Saved, but the window could not be refreshed. Reopen the app if the display looks stale.', true);
    return true;
  }
  if (!silent) toast('Saved');
  return true;
}

function discardDraft() {
  if (!dirty || busyNow()) return;
  adoptActive();
  renderAll();
  toast('Changes discarded');
}

const APPLY_STEPS = {
  keys: () => [['Button mapping', 'profile/apply', { id: S.activeProfile, acknowledge: true }]],
  performance: () => [
    ['DPI', 'profile/apply-dpi', { id: S.activeProfile, acknowledge: true }],
    ['Polling rate', 'profile/apply-polling', { id: S.activeProfile, acknowledge: true }],
  ],
  lighting: () => [['Lighting', 'profile/apply-lighting', { id: S.activeProfile, acknowledge: true }]],
};

async function applyPage() {
  if (!draft || busyNow()) return;
  if (!gateUsable()) {
    openDeviceModal();
    return;
  }
  if (dirty) {
    const saved = await saveDraft(true);
    if (!saved) return;
  }
  const builder = APPLY_STEPS[tab];
  if (!builder) return;
  const appliedTab = tab;
  const steps = builder();
  busy = true;
  renderPagebar();
  const completed = [];
  let mock = false;
  try {
    for (const [label, endpoint, body] of steps) {
      try {
        const r = await api(endpoint, body);
        completed.push(label);
        mock = mock || !!(r && r.mock);
      } catch (e) {
        e.completed = completed.slice();
        e.failedLabel = label;
        throw e;
      }
    }
    busy = false;
    await reloadAll(true);
    if (mock) toast('Demo: change simulated');
    else if (appliedTab === 'keys') toast('Button mapping sent to mouse');
    else if (appliedTab === 'performance') toast('DPI and polling rate sent to mouse');
    else if (appliedTab === 'lighting') toast('Lighting sent to mouse');
  } catch (e) {
    busy = false;
    await reloadAll(false).catch(() => {});
    if (e.code === 'write-failed-device-state-unknown') {
      showWriteFailure(e);
    } else {
      const done = (e.completed || []).length ? e.completed.join(' and ') + ' sent, but ' : '';
      const which = e.failedLabel ? e.failedLabel.toLowerCase() + ' failed: ' : '';
      toast(done + which + friendlyError(e), true);
    }
  }
}

function showWriteFailure() {
  modal(`<h2>Settings not fully sent</h2>
    <p class="modal-text">The transfer was interrupted before every setting reached the mouse. The mouse may contain only part of the new configuration.</p>
    <p class="modal-text muted">Unplug the mouse, plug it back in, then apply the settings again.</p>
    <div class="foot"><button type="button" class="primary" data-r="close">Close</button></div>`,
    box => box.querySelector('[data-r=close]').onclick = closeModal);
}

// ---------------------------------------------------------------------------
// rendering: shell

function renderAll() {
  if (!S) return;
  renderHeader();
  renderNav();
  renderPagebar();
  renderView();
}

function deviceStatusInfo() {
  const dev = device();
  if (mockMode()) return { label: 'Demo', dot: 'demo', title: 'Demo mode — changes are simulated' };
  if (!dev.present) return { label: 'Disconnected', dot: 'off', title: 'No mouse connected' };
  if (gate() === 'ready') return { label: 'Connected', dot: 'ok', title: 'Mouse connected' };
  return { label: 'Connected', dot: 'warn', title: 'Mouse connected, but settings cannot be applied yet. Click for details.' };
}

function connectionNote() {
  switch (gate()) {
    case 'no-selection': return 'Select a mouse';
    case 'permission-denied':
    case 'node-missing': return 'Mouse access blocked';
    case 'incompatible': return 'Unsupported mouse';
    case 'verification-failed':
    case 'not-verified': return 'Mouse not ready';
    case 'device-disconnected': return 'Connect a mouse';
    default: return 'Mouse not ready';
  }
}

function renderHeader() {
  if (!S) return;
  const p = activeProfile();
  const pb = $('#profileBtn');
  const ds = deviceStatusInfo();
  const db = $('#deviceBtn');
  const sb = $('#settingsBtn');
  const switchingName = switchingProfile ? ((profileById(switchingProfile) || {}).name || '') : '';
  const sig = [p ? p.id : '', p ? p.name : '', S.profiles.length, switchingProfile, ds.label, ds.dot, ds.title].join('|');
  if (sig === lastHeaderSig) return;
  lastHeaderSig = sig;
  pb.className = 'header-btn profile-btn' + (switchingProfile ? ' is-busy' : '');
  pb.innerHTML = `<span class="profile-label">Profile</span><span class="profile-name">${esc(p ? p.name : 'None')}</span>${switchingProfile ? '<span class="profile-progress" aria-hidden="true"></span>' : icon('chevron')}`;
  pb.title = switchingProfile ? (switchingName ? `Switching to ${switchingName}…` : 'Switching profile…') : 'Switch profile';
  pb.disabled = !!switchingProfile || !S.profiles || !S.profiles.length;
  pb.setAttribute('aria-expanded', String(!!(openMenuEl && openMenuAnchor === pb)));
  pb.onclick = () => {
    if (openMenuEl && openMenuAnchor === pb) closeMenus();
    else openProfileMenu();
  };
  db.className = 'header-btn status-btn';
  db.innerHTML = `<span class="dot ${ds.dot}"></span><span>${esc(ds.label)}</span>`;
  db.title = ds.title;
  db.onclick = openDeviceModal;
  sb.innerHTML = icon('settings');
  sb.onclick = openSettingsModal;
}

function showTab(id) {
  if (!TABS.some(t => t.id === id) || id === tab) return;
  tab = id;
  try { localStorage.setItem('sm809.tab', tab); } catch { /* ignore */ }
  closeMenus();
  renderAll();
}

function renderNav() {
  const nav = $('#tabs');
  nav.innerHTML = TABS.map(t => `<button type="button" class="nav-item ${t.id === tab ? 'on' : ''}" data-tab="${t.id}" ${t.id === tab ? 'aria-current="page"' : ''}>${icon(t.icon)}<span>${esc(t.label)}</span></button>`).join('');
  nav.querySelectorAll('[data-tab]').forEach(b => b.onclick = () => showTab(b.dataset.tab));
}

function pageMeta() {
  switch (tab) {
    case 'profiles': return { title: 'Profiles', sub: 'Save and switch complete sets of mouse settings.' };
    case 'keys': return { title: 'Keys', sub: 'Select a mouse button, then choose what it does. Left and Right Click are protected.' };
    case 'performance': return { title: 'Performance', sub: 'DPI and polling rate are stored on the mouse. Pointer settings apply to KDE Plasma.' };
    case 'lighting': return { title: 'Lighting', sub: 'Choose an effect and adjust its color, brightness and speed.' };
    default: return { title: '', sub: '' };
  }
}

function pagebarSignature() {
  const p = activeProfile();
  return [tab, gate(), mockMode() ? 'm' : '', dirty ? 'd' : '', busy ? 'b' : '', switchingProfile ? 's' : '',
    p ? p.id : '', p ? p.name : '', S.profiles.length].join('|');
}

function renderPagebar() {
  if (!S) return;
  const sig = pagebarSignature();
  if (sig === lastPagebarSig) return;
  lastPagebarSig = sig;
  const bar = $('#pagebar');
  const meta = pageMeta();
  const working = busyNow();
  let actions = '';

  if (tab === 'profiles') {
    actions = `<button type="button" id="pbNewProfile" class="primary">New profile</button><button type="button" id="pbImport">Import</button>`;
  } else {
    if (!gateUsable() && !mockMode()) {
      actions += `<button type="button" id="pbDeviceNote" class="connection-link"><span class="dot warn"></span>${esc(connectionNote())}</button>`;
    }
    if (dirty) actions += `<button type="button" id="pbDiscard" class="ghost" ${working ? 'disabled' : ''}>Discard</button>`;
    actions += `<button type="button" id="pbSave" ${(dirty && !working) ? '' : 'disabled'}>Save</button>`;
    const scope = tab === 'keys' ? 'button mapping' : tab === 'performance' ? 'DPI and polling rate' : 'Lighting';
    const applyTitle = !gateUsable() ? 'Connect a mouse to apply settings' : (dirty ? `Save and send ${scope} to the mouse` : `Send ${scope} to the mouse`);
    const applyLabel = working ? 'Working…' : 'Apply to mouse';
    actions += `<button type="button" id="pbApply" class="primary" ${(!working && gateUsable()) ? '' : 'disabled'} title="${esc(applyTitle)}">${esc(applyLabel)}</button>`;
  }

  bar.innerHTML = `<div class="page-heading"><h1>${esc(meta.title)}</h1>${meta.sub ? `<p>${esc(meta.sub)}</p>` : ''}${dirty ? '<span class="unsaved-chip">Unsaved changes</span>' : ''}</div><div class="page-actions">${actions}</div>`;

  const bind = (id, fn) => { const el = bar.querySelector('#' + id); if (el) el.onclick = fn; };
  bind('pbNewProfile', createProfile);
  bind('pbImport', importProfile);
  bind('pbDeviceNote', openDeviceModal);
  bind('pbDiscard', discardDraft);
  bind('pbSave', () => saveDraft(false));
  bind('pbApply', applyPage);
}

function renderView() {
  const v = $('#view');
  if (!v || !S) return;
  if (tab === 'profiles') { viewProfiles(v); return; }
  if (tab === 'keys') { viewKeys(v); return; }
  if (tab === 'performance') { viewPerformance(v); return; }
  if (tab === 'lighting') { viewLighting(v); return; }
  v.innerHTML = '';
}

// ---------------------------------------------------------------------------
// menus, profiles and dialogs

function closeMenus() {
  if (!openMenuEl) return;
  openMenuEl.remove();
  openMenuEl = null;
  if (openMenuAnchor) {
    openMenuAnchor.setAttribute('aria-expanded', 'false');
    openMenuAnchor = null;
  }
  document.removeEventListener('mousedown', menuOutside, true);
  document.removeEventListener('keydown', menuEscape, true);
}
function menuOutside(e) {
  if (!openMenuEl || openMenuEl.contains(e.target)) return;
  if (openMenuAnchor && openMenuAnchor.contains(e.target)) return;
  closeMenus();
}
function menuEscape(e) { if (e.key === 'Escape') closeMenus(); }

// Position a fixed popup against its anchor, keeping it inside the window.
// Prefer opening below; open above when there is no room below.
function positionPopover(menu, anchor) {
  const pad = 8, gap = 6;
  const r = anchor.getBoundingClientRect();
  const mw = menu.offsetWidth;
  const mh = menu.offsetHeight;
  menu.style.left = Math.max(pad, Math.min(window.innerWidth - mw - pad, r.right - mw)) + 'px';
  let top = r.bottom + gap;
  if (top + mh > window.innerHeight - pad) {
    const above = r.top - mh - gap;
    top = above >= pad ? above : Math.max(pad, window.innerHeight - mh - pad);
  }
  menu.style.top = top + 'px';
}

function openMenu(anchor, items) {
  closeMenus();
  const menu = document.createElement('div');
  menu.className = 'popmenu';
  menu.innerHTML = items.map((it, i) => `<button type="button" data-mi="${i}" class="${it.danger ? 'danger' : ''}" ${it.disabled ? 'disabled' : ''}>${esc(it.label)}</button>`).join('');
  document.body.appendChild(menu);
  positionPopover(menu, anchor);
  menu.querySelectorAll('[data-mi]').forEach(b => b.onclick = () => {
    const it = items[+b.dataset.mi];
    closeMenus();
    if (it && it.action) it.action();
  });
  openMenuEl = menu;
  openMenuAnchor = anchor;
  anchor.setAttribute('aria-expanded', 'true');
  setTimeout(() => {
    if (!openMenuEl) return;
    document.addEventListener('mousedown', menuOutside, true);
    document.addEventListener('keydown', menuEscape, true);
  }, 0);
}

function profileRow(p) {
  const active = p.id === S.activeProfile;
  return `<div class="profile-row ${active ? 'is-active' : ''}">
    <div class="profile-main">
      <span class="profile-row-name">${esc(p.name)}</span>
      ${active ? '<span class="badge active">Active</span>' : ''}
    </div>
    <div class="profile-row-actions">
      ${active ? '' : `<button type="button" class="small" data-prof="${esc(p.id)}" data-pact="activate">Use</button>`}
      <button type="button" class="small ghost" data-prof="${esc(p.id)}" data-pact="rename">Rename</button>
      <button type="button" class="icon-btn small" data-prof-menu="${esc(p.id)}" title="More actions" aria-label="More actions for ${esc(p.name)}">${icon('more')}</button>
    </div>
  </div>`;
}

function viewProfiles(v) {
  if (!S.profiles.length) {
    v.innerHTML = `<div class="panel empty-state">No profiles yet. Create one to get started.</div>`;
    return;
  }
  v.innerHTML = `<div class="panel profile-panel">${S.profiles.map(profileRow).join('')}</div>`;
  v.querySelectorAll('[data-prof]').forEach(b => b.onclick = async () => {
    const p = profileById(b.dataset.prof);
    if (!p) return;
    if (b.dataset.pact === 'activate') await switchProfile(p.id);
    else if (b.dataset.pact === 'rename') await renameProfile(p);
  });
  v.querySelectorAll('[data-prof-menu]').forEach(b => b.onclick = e => {
    e.stopPropagation();
    const p = profileById(b.dataset.profMenu);
    if (!p) return;
    openMenu(b, [
      { label: 'Duplicate', action: () => duplicateProfile(p) },
      { label: 'Export', action: () => exportProfile(p) },
      { label: 'Reset to defaults', action: () => resetProfile(p) },
      { label: 'Delete', danger: true, disabled: S.profiles.length <= 1, action: () => deleteProfile(p) },
    ]);
  });
}

async function switchProfile(id) {
  if (!S || id === S.activeProfile) return false;
  if (switchRequestPending || busyNow()) {
    toast('Wait for the current operation to finish', true);
    return false;
  }
  const target = profileById(id);
  if (!target) {
    toast(friendlyError({ code: 'profile-not-found' }), true);
    return false;
  }
  switchRequestPending = true;
  let activated = false;
  try {
    if (!await guardDirty()) return false;
    // The prompt is asynchronous; re-check before starting the request so two
    // quick selections can never activate different profiles at once.
    if (!S || id === S.activeProfile || busyNow()) return false;
    switchingProfile = id;
    closeMenus();
    renderHeader();
    renderPagebar();
    const st = await api('profile/activate', { id });
    activated = true;
    if (st && st.activeProfile) {
      S.state = st;
      S.activeProfile = st.activeProfile;
    }
    dirty = false;
    await reloadAll(true);
    const now = activeProfile();
    const ok = !!(now && now.id === id);
    if (ok) toast('Active profile: ' + now.name);
    else toast('Active profile: ' + (now ? now.name : 'None'), true);
    return ok;
  } catch (e) {
    if (activated) {
      // The server did switch; refresh locally from the state we already hold
      // rather than leaving the previous profile's draft on screen.
      dirty = false;
      adoptActive();
      lastPagebarSig = '';
      renderAll();
      toast('Profile switched, but the window could not be refreshed. Reopen the app if the display looks stale.', true);
      return true;
    }
    toast(friendlyError(e), true);
    return false;
  } finally {
    switchRequestPending = false;
    if (switchingProfile) {
      switchingProfile = '';
      renderHeader();
      renderPagebar();
    }
  }
}

async function createProfile() {
  if (busyNow()) return;
  if (!await guardDirty()) return;
  const name = await promptBox('New profile', 'New profile', 'Create');
  if (!name) return;
  try {
    const r = await api('profile/create', { name });
    await api('profile/activate', { id: r.profile.id });
    await reloadAll(true);
    toast('Profile created');
  } catch (e) { toast(friendlyError(e), true); }
}

async function importProfile() {
  if (busyNow()) return;
  if (!await guardDirty()) return;
  const text = await pickTextFile('Import profile');
  if (!text) return;
  try {
    const r = await api('profile/import', { text });
    await api('profile/activate', { id: r.profile.id });
    await reloadAll(true);
    toast('Profile imported');
  } catch (e) { toast(friendlyError(e), true); }
}

async function renameProfile(p) {
  const name = await promptBox('Rename profile', p.name, 'Rename');
  if (!name || name === p.name) return;
  try {
    await api('profile/rename', { id: p.id, name });
    if (draft && draft.id === p.id) draft.name = name;
    await reloadAll(false);
    toast('Profile renamed');
  } catch (e) { toast(friendlyError(e), true); }
}

async function duplicateProfile(p) {
  if (!await guardDirty()) return;
  try {
    const r = await api('profile/duplicate', { id: p.id, name: '' });
    await api('profile/activate', { id: r.profile.id });
    await reloadAll(true);
    toast('Profile duplicated');
  } catch (e) { toast(friendlyError(e), true); }
}

async function exportProfile(p) {
  try {
    const r = await api('profile/export', { id: p.id });
    await saveTextFile('Export SM809 profile', r.filename, r.content);
  } catch (e) { toast(friendlyError(e), true); }
}

async function resetProfile(p) {
  const active = p.id === S.activeProfile;
  const note = active && dirty ? ' Unsaved changes to this profile will be lost.' : '';
  if (!await confirmBox('Reset profile', `Reset “${esc(p.name)}” to the default settings?${note}`, 'Reset profile', true)) return;
  try {
    await api('profile/reset', { id: p.id });
    if (active) dirty = false;
    await reloadAll(active);
    toast('Profile reset to defaults');
  } catch (e) { toast(friendlyError(e), true); }
}

async function deleteProfile(p) {
  if (S.profiles.length <= 1) return;
  const note = p.id === S.activeProfile && dirty ? ' Unsaved changes to this profile will be lost.' : '';
  if (!await confirmBox('Delete profile', `Delete the profile “${esc(p.name)}”?${note}`, 'Delete profile', true)) return;
  try {
    await api('profile/delete', { id: p.id });
    await reloadAll(false);
    toast('Profile deleted');
  } catch (e) { toast(friendlyError(e), true); }
}

// Global profile selector. It lives in the shared header so switching a profile
// never depends on the currently visible page, and it reads the same
// S.activeProfile state as the Profiles page and the header label.
function openProfileMenu() {
  if (!S || busyNow()) return;
  const anchor = $('#profileBtn');
  if (!anchor) return;
  closeMenus();
  const rows = (S.profiles || []).map(p => {
    const active = p.id === S.activeProfile;
    return `<button type="button" role="menuitemradio" aria-checked="${active}" class="profile-option${active ? ' cur' : ''}" data-profile-option="${esc(p.id)}"${active ? ' data-active="1"' : ''}>
      <span class="profile-check" aria-hidden="true">${active ? icon('check') : ''}</span>
      <span class="profile-option-name">${esc(p.name)}</span>
      ${active ? '<span class="badge active">Active</span>' : ''}
    </button>`;
  }).join('');
  const menu = document.createElement('div');
  menu.id = 'profileMenu';
  menu.className = 'popmenu profile-menu';
  menu.setAttribute('role', 'menu');
  menu.setAttribute('aria-label', 'Switch profile');
  menu.innerHTML = `<div class="profile-menu-title">Switch profile</div>
    <div class="profile-menu-list">${rows || '<p class="profile-menu-empty">No profiles yet.</p>'}</div>
    <div class="profile-menu-foot"><button type="button" class="profile-manage" id="profileManage">Manage profiles…</button></div>`;
  document.body.appendChild(menu);
  positionPopover(menu, anchor);

  menu.querySelectorAll('[data-profile-option]').forEach(b => b.onclick = async () => {
    const id = b.dataset.profileOption;
    closeMenus();
    if (id !== S.activeProfile) await switchProfile(id);
  });
  menu.querySelector('#profileManage').onclick = () => {
    closeMenus();
    showTab('profiles');
  };
  menu.addEventListener('keydown', e => {
    const options = Array.from(menu.querySelectorAll('button:not(:disabled)'));
    if (!options.length) return;
    const i = options.indexOf(document.activeElement);
    if (e.key === 'ArrowDown') { e.preventDefault(); options[(i + 1 + options.length) % options.length].focus(); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); options[(i - 1 + options.length) % options.length].focus(); }
    else if (e.key === 'Home') { e.preventDefault(); options[0].focus(); }
    else if (e.key === 'End') { e.preventDefault(); options[options.length - 1].focus(); }
  });

  openMenuEl = menu;
  openMenuAnchor = anchor;
  anchor.setAttribute('aria-expanded', 'true');
  const current = menu.querySelector('[data-active]') || menu.querySelector('[data-profile-option]');
  if (current) current.focus({ preventScroll: true });
  setTimeout(() => {
    if (!openMenuEl) return;
    document.addEventListener('mousedown', menuOutside, true);
    document.addEventListener('keydown', menuEscape, true);
  }, 0);
}

function openSettingsModal() {
  if (!S) return;
  const t = themeSetting();
  modal(`<h2>Settings</h2>
    <div class="modal-section">
      <h3>Appearance</h3>
      <label class="field"><span>Theme</span><select id="themeSel">
        <option value="system" ${t === 'system' ? 'selected' : ''}>Match system</option>
        <option value="dark" ${t === 'dark' ? 'selected' : ''}>Dark</option>
        <option value="light" ${t === 'light' ? 'selected' : ''}>Light</option>
      </select></label>
      <p class="hint">Match system follows the KDE color scheme.</p>
    </div>
    <div class="modal-section">
      <h3>About</h3>
      <p><b>SM809</b> <span class="muted">version ${esc(S.version || '')}</span></p>
      <p class="hint">Configuration utility for the Solakaka SM809 mouse.</p>
    </div>
    <div class="foot"><button type="button" data-r="close" class="primary">Close</button></div>`,
    box => {
      const sel = box.querySelector('#themeSel');
      sel.onchange = async () => {
        const value = sel.value;
        try {
          const st = await api('settings/theme', { theme: value });
          S.state = st;
          themeSettingValue = value;
          try { localStorage.setItem('sm809.theme', value); } catch { /* ignore */ }
          applyThemeSetting();
          toast('Theme updated');
        } catch (e) {
          sel.value = themeSetting();
          toast(friendlyError(e), true);
        }
      };
      box.querySelector('[data-r=close]').onclick = closeModal;
    });
}

function openDeviceModal() {
  if (!S) return;
  const dev = device();
  const parts = [];
  if (mockMode()) {
    parts.push('<p class="modal-text">Demo mode is active. No physical mouse is connected and changes are simulated.</p>');
  } else if (!dev.present) {
    parts.push('<p class="modal-text">No mouse is connected. Connect the SM809 with a USB cable; it will be detected automatically.</p>');
  } else {
    if (dev.devices.length > 1 || !dev.selected) {
      parts.push(`<div class="device-list">${dev.devices.map(d => `<button type="button" class="device-option ${dev.selected && dev.selected.id === d.id ? 'cur' : ''}" data-device="${esc(d.id)}">
        <span><b>${esc(d.product || 'SM809')}</b><small>USB port ${esc(d.id)}</small></span>
        ${dev.selected && dev.selected.id === d.id ? '<span class="badge active">Selected</span>' : '<span class="link">Use</span>'}
      </button>`).join('')}</div>`);
    }
    if (dev.selected) {
      const g = gate();
      let message = '';
      if (g === 'ready') message = 'The mouse is connected and ready.';
      else if (g === 'no-selection') message = 'More than one mouse is connected. Choose the one to configure.';
      else if (g === 'permission-denied' || g === 'node-missing') message = 'The mouse is connected, but the app cannot access it. Install the SM809 udev rule and reconnect the mouse.';
      else if (g === 'incompatible') message = 'The mouse is connected, but it does not match the supported SM809 configuration interface.';
      else if (g === 'verification-failed' || g === 'not-verified') message = 'The mouse is connected, but it could not be checked. Reconnect it or try again.';
      else if (g === 'device-disconnected') message = 'The mouse is disconnected.';
      parts.push(`<p class="modal-text">${esc(message)}</p>`);
    }
  }
  const buttons = [];
  if (!mockMode()) buttons.push('<button type="button" id="devRefresh">Refresh</button>');
  const canRetry = gate() === 'verification-failed' || gate() === 'not-verified';
  if (canRetry) buttons.push('<button type="button" id="devRetry" class="primary">Try again</button>');
  buttons.push(`<button type="button" data-r="close" class="${canRetry ? '' : 'primary'}">Close</button>`);
  modal(`<h2>Device</h2>${parts.join('')}<div class="foot">${buttons.join('')}</div>`, box => {
    const bind = (id, fn) => { const el = box.querySelector('#' + id); if (el) el.onclick = fn; };
    bind('devRefresh', refreshDevices);
    bind('devRetry', retryDeviceCheck);
    box.querySelector('[data-r=close]').onclick = closeModal;
    box.querySelectorAll('[data-device]').forEach(b => b.onclick = async () => {
      try {
        await api('device/select', { id: b.dataset.device });
        await reloadAll(false);
        closeModal();
        toast('Mouse selected');
      } catch (e) { toast(friendlyError(e), true); }
    });
  });
}

async function refreshDevices() {
  try {
    await api('device/rescan', {});
    await reloadAll(false);
    closeModal();
    openDeviceModal();
  } catch (e) { toast(friendlyError(e), true); }
}
async function retryDeviceCheck() {
  try {
    await api('device/verify', {});
    await reloadAll(false);
    closeModal();
    openDeviceModal();
  } catch (e) { toast(friendlyError(e), true); }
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
      toast('The save dialog failed.', true);
    }
  }
  try {
    const blob = new Blob([content], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url; a.download = suggestedName;
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 5000);
    toast('Saved ' + suggestedName);
    return true;
  } catch (e) {
    toast('Could not save the file.', true);
    return false;
  }
}

async function pickTextFile(title) {
  if (typeof window.smOpenText === 'function') {
    try {
      const text = await window.smOpenText(title);
      return text || null;
    } catch (e) {
      toast('The open dialog failed.', true);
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
      try { resolve(await f.text()); } catch (e) { toast('Could not read the file.', true); resolve(null); }
    };
    if ('oncancel' in input) input.oncancel = () => { input.remove(); resolve(null); };
    document.body.appendChild(input);
    input.click();
  });
}

// ---------------------------------------------------------------------------
// Keys

function physicalOrder() {
  const pbs = (S && Array.isArray(S.physicalButtons)) ? S.physicalButtons.slice() : [];
  if (!pbs.length) return Array.from({ length: 16 }, (_, i) => i);
  const out = pbs.sort((a, b) => a.number - b.number).map(pb => pb.slot - 1).filter(i => i >= 0 && i < 16);
  return out.length ? out : Array.from({ length: 16 }, (_, i) => i);
}

function slotTiles() {
  const entries = buttonEntries();
  const saved = activeProfile() ? activeProfile().buttons : entries;
  return physicalOrder().map(i => {
    const e = entries[i] || [0, 0, 0, 0];
    const changed = saved && !codeEq(e, saved[i]);
    const pb = physicalForSlot(i);
    const locked = lockedButtonForSlot(i);
    const label = labelForCode(e);
    const title = locked ? `Button ${pb || (i + 1)} — locked to ${label}` : label;
    return `<button type="button" data-slot="${i}" class="button-tile ${i === selSlot ? 'sel' : ''} ${changed ? 'changed' : ''} ${locked ? 'locked' : ''} ${actionIsKnown(e) ? '' : 'unknown'}" title="${esc(title)}">
      <span class="button-num">${pb || (i + 1)}</span>
      ${locked ? `<span class="lock-badge" aria-label="Locked">${icon('lock')}</span>` : ''}
      <span class="button-label">${esc(label)}</span>
      ${changed ? '<span class="changed-dot"></span>' : ''}
    </button>`;
  }).join('');
}

// The Keys page shows the real SM809 photograph with a transparent selection
// hotspot over each physical button. The single red marker is positioned by
// the selected button's physical number through SM809_MOUSE_BUTTONS; the
// server-supplied physicalButtons list resolves that number to a table slot.
function mouseButtonPosition(number) {
  return (typeof SM809_MOUSE_BUTTONS === 'object' && SM809_MOUSE_BUTTONS[number]) || null;
}
function slotMousePosition(slot) {
  const pb = physicalButtonForSlot(slot);
  const pos = pb ? mouseButtonPosition(pb.number) : null;
  return (pb && pos) ? { number: pb.number, x: pos.x, y: pos.y } : null;
}

function mouseHotspotsHTML() {
  const pbs = (S && Array.isArray(S.physicalButtons)) ? S.physicalButtons : [];
  return pbs.map(pb => {
    const pos = mouseButtonPosition(pb.number);
    if (!pos) return '';
    const slot = pb.slot - 1;
    const selected = slot === selSlot;
    const current = buttonEntries()[slot] || [0, 0, 0, 0];
    const label = labelForCode(current);
    const title = `Button ${pb.number}: ${label}${pb.locked ? ` (locked to ${pb.lockedTo || label})` : ''}`;
    const cls = 'mouse-hotspot' + (selected ? ' sel' : '') + (pb.locked ? ' locked' : '');
    return `<button type="button" class="${cls}" data-slot="${slot}" style="left:${pos.x}%;top:${pos.y}%" title="${esc(title)}" aria-label="${esc(title)}" aria-pressed="${selected}"></button>`;
  }).join('');
}

function mouseMarkerHTML() {
  const pos = slotMousePosition(selSlot);
  const style = pos ? ` style="left:${pos.x}%;top:${pos.y}%"` : '';
  const hidden = pos ? '' : ' hidden';
  const number = pos ? pos.number : '';
  return `<div class="mouse-marker" id="mouseMarker" aria-hidden="true"${style}${hidden}><span class="mouse-marker-num">${number}</span></div>`;
}

function mouseVisualHTML() {
  return `<div class="mouse-stage">
    <img class="mouse-photo" src="${SM809_MOUSE_PHOTO}" width="1600" height="1600" alt="Solakaka SM809 mouse with its thumb buttons, left and right click, scroll wheel and DPI buttons visible" draggable="false">
    <div class="mouse-overlay">
      ${mouseHotspotsHTML()}
      ${mouseMarkerHTML()}
    </div>
  </div>`;
}

function selectedButtonSummary() {
  const pb = physicalButtonForSlot(selSlot);
  if (!pb) return '';
  const locked = lockedButtonForSlot(selSlot);
  return `<div class="mouse-selection" id="mouseSelection" aria-live="polite">
    <span class="sel-button">Selected: Button ${pb.number}</span>
    <span class="sel-function">${esc(labelForCode(currentEntry()))}</span>
    ${locked ? `<span class="lock-chip">${icon('lock')}Locked</span>` : ''}
  </div>`;
}

// Change the selected button without rebuilding the page. Keeping the marker
// element in place lets its CSS transition move the red dot between buttons
// while the list, hotspot, summary and editor all update immediately.
function selectSlot(slot) {
  if (!Number.isInteger(slot) || slot < 0 || slot > 15) return;
  selSlot = slot;
  selGroup = groupForCode(currentEntry());
  const v = $('#view');
  if (!v) return;
  const marker = v.querySelector('#mouseMarker');
  const pos = slotMousePosition(slot);
  if (marker) {
    if (pos) {
      marker.hidden = false;
      marker.style.left = pos.x + '%';
      marker.style.top = pos.y + '%';
      const number = marker.querySelector('.mouse-marker-num');
      if (number) number.textContent = String(pos.number);
    } else {
      marker.hidden = true;
    }
  }
  v.querySelectorAll('[data-slot]').forEach(el => {
    const on = +el.dataset.slot === slot;
    el.classList.toggle('sel', on);
    if (el.hasAttribute('aria-pressed')) el.setAttribute('aria-pressed', String(on));
  });
  const summary = v.querySelector('#mouseSelectionWrap');
  if (summary) summary.innerHTML = selectedButtonSummary();
  renderSlotEditor(v.querySelector('#assignPanel'));
}

function currentGroupItems() {
  return groupItems(selGroup).filter(a => a.kind !== 'keyboard' && a.kind !== 'rapidfire');
}

function groupItems(id) {
  const g = (S.actions || []).find(x => x.id === id);
  return g ? g.items : [];
}

function viewKeys(v) {
  if (!draft) {
    v.innerHTML = `<div class="panel empty-state">Create a profile in Profiles first.</div>`;
    return;
  }
  v.innerHTML = `<div class="keys-layout">
    <section class="panel mouse-panel">
      <div class="panel-head">
        <div><h2>Button layout</h2><p class="hint">Choose a button on the mouse or in the list below. The red marker shows the button you are editing.</p></div>
        <button type="button" id="resetButtons" class="ghost small" title="Reset all button assignments to the SM809 defaults">Reset buttons</button>
      </div>
      <div class="mouse-visual">${mouseVisualHTML()}</div>
      <div id="mouseSelectionWrap">${selectedButtonSummary()}</div>
      <div class="button-grid">${slotTiles()}</div>
    </section>
    <section class="panel assign-panel" id="assignPanel"></section>
  </div>`;

  syncMousePhoto();
  v.querySelectorAll('[data-slot]').forEach(el => {
    el.onclick = () => selectSlot(+el.dataset.slot);
  });
  v.querySelector('#resetButtons').onclick = async () => {
    if (!await confirmBox('Reset buttons', 'Reset all button assignments to the SM809 defaults? The profile will still need to be saved and applied.', 'Reset buttons', true)) return;
    draft.buttons = clone(S.defaultButtons);
    selGroup = groupForCode(currentEntry());
    markDirty(true);
  };
  renderSlotEditor(v.querySelector('#assignPanel'));
}

function keyOptions() {
  return KEY_GROUPS().map(([g, ks]) => `<optgroup label="${esc(g)}">${ks.filter(k => !(k >= 224 && k <= 231)).map(k => `<option value="${k}">${esc(keyName(k))}</option>`).join('')}</optgroup>`).join('');
}

// Searchable key field. It wraps a hidden select and keeps its change event,
// so the surrounding editor stays simple.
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
  inp.placeholder = 'Search keys';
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
    list.innerHTML = html || '<div class="kg">Nothing found</div>';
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
  if (!draft || !box) return;
  const e = currentEntry();
  const pb = physicalForSlot(selSlot);
  const title = pb ? `Button ${pb}` : `Button ${selSlot + 1}`;
  const current = labelForCode(e);
  let h = `<div class="assign-head">
      <div><div class="eyebrow">Assignment</div><h2>${esc(title)}</h2></div>
      <div class="current-action"><span class="muted">Current</span><b>${esc(current)}</b></div>
    </div>`;
  if (lockedButtonForSlot(selSlot)) {
    const info = physicalButtonForSlot(selSlot);
    const lockedTo = info && info.lockedTo ? info.lockedTo : current;
    h += `<div class="locked-callout">${icon('lock')}<div><b>This button is locked</b><p>Button ${pb || selSlot + 1} is permanently assigned to ${esc(lockedTo)}. Essential click functions cannot be changed, imported, or reset to another action.</p></div></div>`;
    box.innerHTML = h;
    return;
  }
  if (!actionIsKnown(e)) {
    h += `<div class="inline-warning">This button has an action this app does not recognize. Choose an action below to replace it.</div>`;
  }
  h += `<div class="category-tabs">${(S.actions || []).map(g => `<button type="button" data-group="${esc(g.id)}" class="${g.id === selGroup ? 'on' : ''}">${esc(g.label)}</button>`).join('')}</div><div id="catBody"></div>`;
  box.innerHTML = h;
  box.querySelectorAll('[data-group]').forEach(b => b.onclick = () => { selGroup = b.dataset.group; renderView(); });
  const body = box.querySelector('#catBody');

  if (selGroup === 'keyboard') {
    const isKey = e[0] === 0x00 && (e[1] !== 0 || (e[2] !== 0 && e[3] === 0));
    let mods = isKey ? e[1] : 0;
    let key = isKey ? e[2] : 0;
    body.innerHTML = `<p class="hint">Choose a key and any modifiers you want held with it.</p>
      <div class="mod-row">${['Ctrl', 'Shift', 'Alt', 'Win'].map((m, k) => `<label class="check"><input type="checkbox" data-mod="${1 << k}" ${mods & (1 << k) ? 'checked' : ''}><span>${m}</span></label>`).join('')}</div>
      <div class="keyboard-row">
        <select id="keySelect" aria-label="Key"><option value="0">Choose a key</option>${keyOptions()}</select>
        <button type="button" class="primary" id="keyAssign">Assign</button>
      </div>
      <div class="assign-preview" id="keyPreview"></div>
      <div class="preset-row"><span class="muted">Presets</span>${currentGroupItems().map(a => `<button type="button" class="small ghost" data-fixed="${esc(codeKey(a.code))}">${esc(a.label)}</button>`).join('')}</div>`;
    const sel = body.querySelector('#keySelect');
    if (key) sel.value = String(key);
    keyCombo(sel);
    if (sel._sync) sel._sync();
    const preview = body.querySelector('#keyPreview');
    const upd = () => {
      preview.textContent = key ? 'Assigns ' + comboLabel(mods, key) : 'Choose a key first.';
    };
    body.querySelectorAll('[data-mod]').forEach(cb => cb.onchange = () => { mods = cb.checked ? mods | +cb.dataset.mod : mods & ~+cb.dataset.mod; upd(); });
    sel.onchange = () => { key = +sel.value; upd(); };
    upd();
    body.querySelector('#keyAssign').onclick = () => {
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
    body.innerHTML = `<p class="hint">Repeats the click while the button is held. Set clicks to 0 to repeat until release.</p>
      <div class="form-row rapidfire-row">
        <label class="field"><span>Interval</span><span class="input-row"><input type="number" id="rfInterval" min="1" max="255" value="${interval}"><span class="unit">ms</span></span></label>
        <label class="field"><span>Clicks</span><input type="number" id="rfCount" min="0" max="255" value="${count}"></label>
      </div>
      <div class="row-actions"><button type="button" class="primary" id="rfAssign">Assign</button></div>
      <div class="preset-row"><span class="muted">Presets</span>${currentGroupItems().map(a => `<button type="button" class="small ghost" data-fixed="${esc(codeKey(a.code))}">${esc(a.label)}</button>`).join('')}</div>`;
    body.querySelector('#rfAssign').onclick = () => {
      const iv = Math.max(1, Math.min(255, +body.querySelector('#rfInterval').value || 0));
      const ct = Math.max(0, Math.min(255, +body.querySelector('#rfCount').value || 0));
      setEntry([0x0a, 0xf0, iv, ct]);
    };
    body.querySelectorAll('[data-fixed]').forEach(b => b.onclick = () => {
      const a = currentGroupItems().find(x => codeKey(x.code) === b.dataset.fixed);
      if (a) setEntry(clone(a.code));
    });
    return;
  }

  const items = currentGroupItems();
  body.innerHTML = `<div class="catalog">${items.map(a => `<button type="button" data-fixed="${esc(codeKey(a.code))}" class="${codeEq(e, a.code) ? 'cur' : ''}">${esc(a.label)}</button>`).join('')}</div>`;
  body.querySelectorAll('[data-fixed]').forEach(b => b.onclick = () => {
    const a = items.find(x => codeKey(x.code) === b.dataset.fixed);
    if (a) setEntry(clone(a.code));
  });
}

// ---------------------------------------------------------------------------
// Performance

const DPI_MIN = 100, DPI_MAX = 24000, DPI_STEP = 100;

function rgbHex(rgb) {
  return '#' + rgb.map(v => Math.max(0, Math.min(255, Number(v) || 0)).toString(16).padStart(2, '0')).join('');
}
function parseRGB(value) {
  const m = /^#?([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(String(value || ''));
  if (!m) return null;
  return [parseInt(m[1], 16), parseInt(m[2], 16), parseInt(m[3], 16)];
}
function dpiConfig() { return draft && draft.performance && draft.performance.dpi ? draft.performance.dpi : null; }
function lightingConfig() { return draft ? draft.lighting : null; }
function lightingModeInfo(id) {
  return (S && S.lightingModes ? S.lightingModes : []).find(m => m.id === Number(id)) || null;
}

function sliderField(id, label, min, max, step, value, output, ends) {
  return `<div class="setting">
    <div class="setting-head"><span>${esc(label)}</span><output id="${id}Value">${esc(output)}</output></div>
    <input type="range" id="${id}" min="${min}" max="${max}" step="${step}" value="${value}" aria-label="${esc(label)}">
    ${ends ? `<div class="range-ends"><span>${esc(ends[0])}</span><span>${esc(ends[1])}</span></div>` : ''}
  </div>`;
}

function osAccelerationText(v) {
  const n = Number(v) || 0;
  return (n > 0 ? '+' : '') + n.toFixed(2);
}

function performanceOSHTML() {
  if (osSettingsError) {
    return `<section class="panel pointer-panel"><div class="panel-head"><div><h2>Pointer</h2></div></div>
      <p class="hint">Pointer settings could not be read from KDE Plasma.</p>
      <div class="row-actions"><button type="button" id="osRetry" class="small">Retry</button></div></section>`;
  }
  if (!osSettings) {
    return `<section class="panel pointer-panel"><div class="panel-head"><div><h2>Pointer</h2></div></div>
      <p class="hint">Reading KDE Plasma pointer settings…</p></section>`;
  }
  const os = osSettings;
  if (!os.available) {
    return `<section class="panel pointer-panel"><div class="panel-head"><div><h2>Pointer</h2><p class="hint">Applied in KDE Plasma, not stored on the mouse.</p></div></div>
      <p class="hint">Pointer settings are not available in this session. You can change them in KDE System Settings → Mouse &amp; Touchpad.</p>
      <div class="row-actions"><button type="button" id="osRetry" class="small">Retry</button></div></section>`;
  }
  const d = os.device || {};
  const dc = os.doubleClick || {};
  const scrollOpts = (os.scrollFactors || []).map(v => `<option value="${v}" ${Math.abs(v - (d.scrollFactor || 1)) < 1e-9 ? 'selected' : ''}>${v}×</option>`).join('');
  const accelDisabled = d.supportsPointerAcceleration ? '' : 'disabled';
  const profileDisabled = (d.supportsPointerAccelerationProfileAdaptive || d.supportsPointerAccelerationProfileFlat) ? '' : 'disabled';
  const scrollDisabled = d.supportsScrollFactor ? '' : 'disabled';
  const naturalDisabled = d.supportsNaturalScroll ? '' : 'disabled';
  const dcDisabled = dc.available ? '' : 'disabled';
  let html = `<section class="panel pointer-panel">
    <div class="panel-head"><div><h2>Pointer</h2><p class="hint">Applied in KDE Plasma, not stored on the mouse. Captures 76–89 show the vendor Mouse-page settings produce no USB configuration change.</p></div></div>
    <div class="setting">
      <div class="setting-head"><span>Mouse move speed</span><output id="osAccelValue">${esc(osAccelerationText(d.pointerAcceleration))}</output></div>
      <input type="range" id="osAccel" min="${esc(os.pointerAccelerationMin)}" max="${esc(os.pointerAccelerationMax)}" step="0.01" value="${Number(d.pointerAcceleration || 0).toFixed(2)}" ${accelDisabled} aria-label="Mouse move speed">
      <label class="toggle"><input type="checkbox" id="osAccelOn" ${d.pointerAccelerationProfileAdaptive ? 'checked' : ''} ${profileDisabled}><span class="track"></span><span>Pointer acceleration (enhance precision)</span></label>
    </div>
    <div class="setting">
      <label class="field"><span>Mouse scroll speed</span><select id="osScroll" ${scrollDisabled}>${scrollOpts}</select></label>
      <label class="toggle"><input type="checkbox" id="osNatural" ${d.naturalScroll ? 'checked' : ''} ${naturalDisabled}><span class="track"></span><span>Natural scrolling</span></label>
    </div>
    <div class="setting">
      <div class="setting-head"><span>Double click speed</span><output id="osDoubleClickValue">${esc(dc.intervalMs || 400)} ms</output></div>
      <input type="range" id="osDoubleClick" min="${esc(dc.minMs || 100)}" max="${esc(dc.maxMs || 2000)}" step="10" value="${dc.intervalMs || 400}" ${dcDisabled} aria-label="Double click speed">
      <p class="hint">Applies to all apps.</p>
    </div>
    <p class="hint">Scroll one page has no per-device KDE/KWin equivalent and is not offered. It is a host setting in the vendor utility, not a mouse firmware value.</p>
    <div class="row-actions"><button type="button" id="osApply" class="primary">Apply pointer settings</button></div>
  </section>`;
  return html;
}

function dpiRowsHTML() {
  const d = dpiConfig();
  if (!d) return '';
  const count = Math.max(1, Math.min(8, Number(d.stageCount) || 1));
  const rows = d.stages.slice(0, count).map((v, i) => {
    const min = DPI_MIN;
    const max = DPI_MAX;
    const active = Number(d.activeStage) === i + 1;
    return `<div class="dpi-row ${active ? 'active' : ''}">
      <span class="dpi-badge">${i + 1}</span>
      <span class="dpi-label">Stage ${i + 1}${active ? '<em>Active</em>' : ''}</span>
      <span class="dpi-values">
        <input type="range" data-dpi-range="${i}" min="${min}" max="${max}" step="${DPI_STEP}" value="${v}" aria-label="Stage ${i + 1} DPI">
        <input type="number" class="dpi-number" data-dpi-stage="${i}" min="${min}" max="${max}" step="${DPI_STEP}" value="${v}" aria-label="Stage ${i + 1} DPI">
        <span class="unit">DPI</span>
      </span>
      <input type="color" class="color-input" data-dpi-color="${i}" value="${rgbHex(d.colors[i])}" title="Indicator color for stage ${i + 1}" aria-label="Indicator color for stage ${i + 1}">
    </div>`;
  }).join('');
  const countOpts = Array.from({ length: 8 }, (_, i) => `<option value="${i + 1}" ${count === i + 1 ? 'selected' : ''}>${i + 1}</option>`).join('');
  const activeOpts = Array.from({ length: count }, (_, i) => `<option value="${i + 1}" ${Number(d.activeStage) === i + 1 ? 'selected' : ''}>${i + 1}</option>`).join('');
  return `<div class="form-row">
      <label class="field"><span>Number of stages</span><select id="dpiCount">${countOpts}</select></label>
      <label class="field"><span>Active stage</span><select id="dpiActive">${activeOpts}</select></label>
    </div>
    <div class="dpi-list">
      <div class="dpi-header"><span></span><span>Stage</span><span>DPI</span><span>Indicator</span></div>
      ${rows}
    </div>
    <p class="hint">The indicator color is shown on the mouse for the active stage.</p>`;
}

function pollingHTML() {
  const p = draft && draft.performance ? draft.performance : null;
  if (!p) return '';
  const rates = (S.pollingRates && S.pollingRates.length ? S.pollingRates : [125, 250, 500, 1000]);
  const opts = rates.map(hz => `<option value="${hz}" ${Number(p.pollingRate) === Number(hz) ? 'selected' : ''}>${hz} Hz</option>`).join('');
  return `<section class="panel">
    <div class="panel-head"><div><h2>Polling rate</h2><p class="hint">How often the mouse reports its position.</p></div></div>
    <label class="field"><span>Report rate</span><select id="pollingRate">${opts}</select></label>
  </section>`;
}

function viewPerformance(v) {
  if (!draft) {
    v.innerHTML = `<div class="panel empty-state">Create a profile in Profiles first.</div>`;
    return;
  }
  v.innerHTML = `<div class="perf-grid">
      <section class="panel dpi-panel">
        <div class="panel-head"><div><h2>DPI</h2><p class="hint">Stages, active stage and indicator colors.</p></div></div>
        ${dpiRowsHTML()}
      </section>
      <div class="side-stack">${pollingHTML()}${performanceOSHTML()}</div>
    </div>
    <p class="page-note">Key response and lift-off/distance are not available: no USB command for either was captured. Captures 90–92 show the vendor Key Response setting with no configuration change. The vendor encoder's DPI table covers at most 24,000 DPI; 32,000 is not implemented.</p>`;
  bindPerformance(v);
  if (!osSettings && !osSettingsLoading && !osSettingsError) loadOSSettings();
}

function bindPerformance(v) {
  const d = dpiConfig();
  if (!d) return;
  const bind = (id, fn) => { const el = v.querySelector('#' + id); if (el) el.onclick = fn; };
  const count = v.querySelector('#dpiCount');
  if (count) count.onchange = e => {
    const n = Number(e.target.value);
    if (!Number.isInteger(n) || n < 1 || n > 8) { renderView(); return; }
    d.stageCount = n;
    if (Number(d.activeStage) > n) d.activeStage = n;
    markDirty(true);
  };
  const active = v.querySelector('#dpiActive');
  if (active) active.onchange = e => {
    const n = Number(e.target.value);
    if (!Number.isInteger(n) || n < 1 || n > Number(d.stageCount)) { renderView(); return; }
    d.activeStage = n;
    markDirty(true);
  };
  v.querySelectorAll('[data-dpi-range]').forEach(el => {
    el.oninput = () => {
      const row = el.closest('.dpi-row');
      const num = row && row.querySelector('.dpi-number');
      if (num) num.value = el.value;
    };
    el.onchange = () => applyDPIValue(+el.dataset.dpiRange, el.value);
  });
  v.querySelectorAll('[data-dpi-stage]').forEach(el => {
    el.onchange = () => applyDPIValue(+el.dataset.dpiStage, el.value);
  });
  v.querySelectorAll('[data-dpi-color]').forEach(el => {
    el.onchange = () => {
      const i = Number(el.dataset.dpiColor);
      const rgb = parseRGB(el.value);
      if (!rgb) { renderView(); return; }
      d.colors[i] = rgb;
      markDirty(true);
    };
  });
  const polling = v.querySelector('#pollingRate');
  if (polling) polling.onchange = e => {
    if (!draft.performance) return;
    draft.performance.pollingRate = Number(e.target.value);
    markDirty(true);
  };

  const osPanel = v.querySelector('.pointer-panel');
  if (osPanel) {
    const accel = osPanel.querySelector('#osAccel');
    const accelValue = osPanel.querySelector('#osAccelValue');
    if (accel && accelValue) accel.oninput = () => { accelValue.textContent = osAccelerationText(accel.value); };
    const dc = osPanel.querySelector('#osDoubleClick');
    const dcValue = osPanel.querySelector('#osDoubleClickValue');
    if (dc && dcValue) dc.oninput = () => { dcValue.textContent = dc.value + ' ms'; };
    const retry = osPanel.querySelector('#osRetry');
    if (retry) retry.onclick = () => { osSettings = null; osSettingsError = false; osSettingsLoading = false; renderView(); };
    const apply = osPanel.querySelector('#osApply');
    if (apply) apply.onclick = applyOSSettings;
  }
}

function applyDPIValue(index, raw) {
  const d = dpiConfig();
  if (!d) return;
  const val = Math.round(Number(raw));
  if (!Number.isFinite(val) || val % DPI_STEP !== 0 || val < DPI_MIN || val > DPI_MAX) {
    toast('DPI must be a 100-step value from 100 to 24,000.', true);
    renderView();
    return;
  }
  d.stages[index] = val;
  markDirty(true);
}

async function loadOSSettings() {
  if (osSettingsLoading) return;
  osSettingsLoading = true;
  osSettingsError = false;
  try { osSettings = await api('os-settings'); }
  catch (e) { osSettingsError = true; osSettings = null; }
  finally { osSettingsLoading = false; }
  if (tab === 'performance') renderView();
}

async function applyOSSettings() {
  if (!osSettings || !osSettings.available || !osSettings.device) return;
  const v = $('#view');
  const d = osSettings.device;
  const dc = osSettings.doubleClick || {};
  const body = {};
  const accelEl = v.querySelector('#osAccel');
  const accelOnEl = v.querySelector('#osAccelOn');
  const scrollEl = v.querySelector('#osScroll');
  const naturalEl = v.querySelector('#osNatural');
  const doubleEl = v.querySelector('#osDoubleClick');
  if (accelEl) {
    const accel = Number(accelEl.value);
    if (Number.isFinite(accel) && Math.abs(accel - (d.pointerAcceleration || 0)) > 1e-6) body.pointerAcceleration = accel;
  }
  if (accelOnEl && accelOnEl.checked !== !!d.pointerAccelerationProfileAdaptive) body.accelerationEnabled = accelOnEl.checked;
  if (scrollEl) {
    const scroll = Number(scrollEl.value);
    if (Number.isFinite(scroll) && Math.abs(scroll - (d.scrollFactor || 1)) > 1e-9) body.scrollFactor = scroll;
  }
  if (naturalEl && naturalEl.checked !== !!d.naturalScroll) body.naturalScroll = naturalEl.checked;
  if (doubleEl) {
    const doubleClick = Number(doubleEl.value);
    if (Number.isFinite(doubleClick) && doubleClick !== (dc.intervalMs || 400)) body.doubleClickIntervalMs = doubleClick;
  }
  if (!Object.keys(body).length) { toast('No pointer settings changed'); return; }
  try {
    const res = await api('os-settings', body);
    if (res && res.settings) osSettings = res.settings;
    renderView();
    toast(res && res.applied && res.applied.length ? 'Pointer settings applied' : 'No pointer settings changed');
  } catch (e) { toast(friendlyError(e), true); }
}

// ---------------------------------------------------------------------------
// Lighting

function viewLighting(v) {
  if (!draft) {
    v.innerHTML = `<div class="panel empty-state">Create a profile in Profiles first.</div>`;
    return;
  }
  const l = lightingConfig();
  if (!l) { v.innerHTML = `<div class="panel empty-state">Lighting settings are not available.</div>`; return; }
  const modes = (S && S.lightingModes) ? S.lightingModes : [];
  const info = lightingModeInfo(l.mode) || { id: Number(l.mode), name: 'Mode ' + l.mode, usesBrightness: false, usesFrequency: false, usesLength: false, usesColorMode: false };
  const modeOpts = modes.map(m => `<option value="${m.id}" ${Number(l.mode) === m.id ? 'selected' : ''}>${esc(m.name)}</option>`).join('');
  const controls = [];
  if (info.usesColorMode) {
    controls.push(`<label class="toggle"><input type="checkbox" id="lightLoop" ${l.loopColor ? 'checked' : ''}><span class="track"></span><span>Cycle colors</span></label>`);
    if (!l.loopColor) {
      controls.push(`<label class="field color-field"><span>Color</span><input type="color" id="lightColor" value="${rgbHex(l.fixedColor)}"></label>`);
    }
  }
  if (info.usesBrightness) {
    const pct = Math.round(Number(l.brightness || 0) * 100 / 255);
    controls.push(sliderField('lightBrightness', 'Brightness', 0, 100, 1, pct, pct + '%'));
  }
  if (info.usesFrequency) {
    controls.push(sliderField('lightFrequency', 'Speed', 0, 4, 1, l.frequency, String(l.frequency), ['Slow', 'Fast']));
  }
  if (info.usesLength) {
    controls.push(sliderField('lightLength', 'Length', 0, 4, 1, l.length, String(l.length), ['Short', 'Long']));
  }
  v.innerHTML = `<section class="panel lighting-panel">
    <div class="panel-head"><div><h2>Effect</h2><p class="hint">Only settings used by the selected effect are shown.</p></div></div>
    <label class="field"><span>Effect</span><select id="lightMode">${modeOpts}</select></label>
    <div class="lighting-controls">${controls.join('') || '<p class="hint">Lighting is off.</p>'}</div>
  </section>`;
  bindLighting(v);
}

function bindLighting(v) {
  const l = lightingConfig();
  if (!l) return;
  const mode = v.querySelector('#lightMode');
  if (mode) mode.onchange = e => { l.mode = Number(e.target.value); markDirty(true); };
  const loop = v.querySelector('#lightLoop');
  if (loop) loop.onchange = e => { l.loopColor = e.target.checked; markDirty(true); };
  const color = v.querySelector('#lightColor');
  if (color) color.onchange = e => {
    const rgb = parseRGB(e.target.value);
    if (!rgb) { renderView(); return; }
    l.fixedColor = rgb;
    markDirty(true);
  };
  const brightness = v.querySelector('#lightBrightness');
  if (brightness) {
    const out = v.querySelector('#lightBrightnessValue');
    if (out) brightness.oninput = () => { out.textContent = brightness.value + '%'; };
    brightness.onchange = () => {
      const pct = Math.max(0, Math.min(100, Math.round(Number(brightness.value) || 0)));
      l.brightness = Math.round(pct * 255 / 100);
      markDirty(true);
    };
  }
  const bindRange = (id, key, min, max) => {
    const el = v.querySelector('#' + id);
    if (!el) return;
    const out = v.querySelector('#' + id + 'Value');
    if (out) el.oninput = () => { out.textContent = el.value; };
    el.onchange = () => {
      const n = Math.round(Number(el.value));
      if (!Number.isFinite(n) || n < min || n > max) { renderView(); return; }
      l[key] = n;
      markDirty(true);
    };
  };
  bindRange('lightFrequency', 'frequency', 0, 4);
  bindRange('lightLength', 'length', 0, 4);
}

// ---------------------------------------------------------------------------
// status updates

async function pollState() {
  if (!S || polling || switchRequestPending || switchingProfile) return;
  polling = true;
  try {
    const st = await api('state');
    if (switchingProfile || switchRequestPending) return;
    const activeChanged = !!(st.activeProfile && st.activeProfile !== S.activeProfile);
    S.state = st;
    if (activeChanged) {
      if (modalOpen) {
        pendingActiveSync = true;
        return;
      }
      await reloadPreservingDraft();
      return;
    }
    renderHeader();
    renderPagebar();
  } catch (e) {
    // The local service is stopped or restarting. Keep the last known state.
  } finally {
    polling = false;
  }
}

// ---------------------------------------------------------------------------
// boot

(async function boot() {
  applyThemeSetting();
  preloadMousePhotos();
  try {
    await reloadAll(true);
    pollState();
    setInterval(pollState, 2000);
  } catch (e) {
    reportError((e && e.stack) || String(e), 'boot');
    $('#pagebar').innerHTML = '';
    $('#view').innerHTML = `<div class="panel empty-state"><h2>SM809 could not start</h2><p>The application's local service is not responding. Restart the application.</p></div>`;
    toast('The application could not start', true);
  }
})();

window.addEventListener('beforeunload', e => {
  if (dirty) { e.preventDefault(); e.returnValue = ''; }
});
