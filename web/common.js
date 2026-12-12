// Shared helpers for every Amber page.
'use strict';

const Q = new URLSearchParams(location.search);
const T = Q.get('t');
const WIN = Q.get('w') || '';
const BLUR = Q.get('blur') === '1';
const BUILD = +(Q.get('b') || 0);

function withT(path) { return path + (path.includes('?') ? '&' : '?') + 't=' + T; }
function apiURL(path) { return withT(path); }
async function api(path, body) {
  const opt = body === undefined ? {} : { method: 'POST', body: JSON.stringify(body), headers: { 'X-Amber': T } };
  const r = await fetch(withT(path), opt);
  if (!r.ok) throw new Error(r.status);
  const ct = r.headers.get('content-type') || '';
  return ct.includes('json') ? r.json() : r.text();
}
function send(cmd, extra) {
  try { window.chrome.webview.postMessage(JSON.stringify(Object.assign({ cmd }, extra || {}))); } catch (e) { }
}

// ---- server events ----
const handlers = {};
function on(type, fn) { (handlers[type] = handlers[type] || []).push(fn); }
(function connect() {
  const es = new EventSource(withT('/api/events'));
  es.onmessage = ev => {
    let m; try { m = JSON.parse(ev.data); } catch (e) { return; }
    (handlers[m.type] || []).forEach(f => { try { f(m.data); } catch (e) { console.error(e); } });
  };
  es.onerror = () => { es.close(); setTimeout(connect, 1500); };
})();

// ---- state & theme ----
let STATE = { config: {}, layout: {}, dark: false };
function applyTheme() {
  const c = STATE.config || {};
  document.documentElement.classList.toggle('dark', !!STATE.dark);
  document.documentElement.style.setProperty('--accent', c.accent || '#e8930c');
  document.documentElement.classList.toggle('blur', BLUR);
  if (BLUR) document.documentElement.classList.remove('opaque');
  document.documentElement.classList.toggle('notransp', c.transparency === false);
}
async function loadState() {
  STATE = await api('/api/state?w=' + encodeURIComponent(WIN));
  applyTheme();
  setLanguage(uiLanguage());
  return STATE;
}
on('theme', d => { STATE.dark = d.dark; applyTheme(); });
on('config', c => { STATE.config = c; applyTheme(); setLanguage(uiLanguage()); if (window.amberLanguageChanged) amberLanguageChanged(); });
on('layout', l => { STATE.layout = l; });

// ---- DOM helpers ----
function el(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  if (attrs) for (const k in attrs) {
    const v = attrs[k];
    if (v === undefined || v === null || v === false) continue;
    if (k === 'class') e.className = v;
    else if (k === 'style' && typeof v === 'object') Object.assign(e.style, v);
    else if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'html') e.innerHTML = v;
    else e.setAttribute(k, v === true ? '' : v);
  }
  for (const k of kids.flat()) {
    if (k === null || k === undefined || k === false) continue;
    e.append(k instanceof Node ? k : document.createTextNode(String(k)));
  }
  return e;
}
const $ = (s, r) => (r || document).querySelector(s);
const $$ = (s, r) => [...(r || document).querySelectorAll(s)];
function esc(s) { return String(s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]); }

// ---- glyphs (24×24, stroked) ----
const G = {
  search: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5 20 20"/>',
  wifi: '<path d="M2.5 9a14 14 0 0 1 19 0" class="w3"/><path d="M5.5 12.5a9.5 9.5 0 0 1 13 0" class="w2"/><path d="M8.7 16a5 5 0 0 1 6.6 0" class="w1"/><circle cx="12" cy="19.2" r="1.3" fill="currentColor" stroke="none"/>',
  wifioff: '<path d="M2.5 9a14 14 0 0 1 19 0" opacity=".35"/><path d="M5.5 12.5a9.5 9.5 0 0 1 13 0" opacity=".35"/><path d="M8.7 16a5 5 0 0 1 6.6 0" opacity=".35"/><path d="M4 4l16 16"/>',
  ethernet: '<rect x="4" y="9" width="16" height="11" rx="2"/><path d="M9 9V5h6v4M8 14v2M12 14v2M16 14v2"/>',
  volume: '<path d="M4 9.5h3l4.5-4v13L7 14.5H4z"/><path d="M15 9a4 4 0 0 1 0 6"/><path d="M17.8 6.5a7.5 7.5 0 0 1 0 11"/>',
  volume1: '<path d="M4 9.5h3l4.5-4v13L7 14.5H4z"/><path d="M15 9a4 4 0 0 1 0 6"/>',
  mute: '<path d="M4 9.5h3l4.5-4v13L7 14.5H4z"/><path d="M15.5 9.5l5 5M20.5 9.5l-5 5"/>',
  cc: '<rect x="3" y="4.5" width="18" height="6.5" rx="3.25"/><circle cx="17.5" cy="7.75" r="1.6" fill="currentColor"/><rect x="3" y="13" width="18" height="6.5" rx="3.25"/><circle cx="6.5" cy="16.25" r="1.6" fill="currentColor"/>',
  bluetooth: '<path d="M7 7.5l10 9-5 4.5V3l5 4.5-10 9"/>',
  moon: '<path d="M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4"/>',
  display: '<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M9 20h6M12 16v4"/>',
  keyboard: '<rect x="2.5" y="6" width="19" height="12" rx="2"/><path d="M6 10h.01M9.5 10h.01M13 10h.01M16.5 10h.01M6 14h.01M18 14h.01M9 14h6"/>',
  lock: '<rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>',
  power: '<path d="M12 3v8"/><path d="M6.6 6.6a8 8 0 1 0 10.8 0"/>',
  restart: '<path d="M20 12a8 8 0 1 1-2.3-5.6"/><path d="M20 4v4.5h-4.5"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>',
  left: '<path d="M15 5l-7 7 7 7"/>',
  right: '<path d="M9 5l7 7-7 7"/>',
  down: '<path d="M6 9l6 6 6-6"/>',
  up: '<path d="M6 15l6-6 6 6"/>',
  grid: '<rect x="4" y="4" width="6.5" height="6.5" rx="1.5"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1.5"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1.5"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.5"/>',
  list: '<path d="M8 6h12M8 12h12M8 18h12"/><circle cx="4" cy="6" r=".6" fill="currentColor"/><circle cx="4" cy="12" r=".6" fill="currentColor"/><circle cx="4" cy="18" r=".6" fill="currentColor"/>',
  gallery: '<rect x="3" y="4" width="18" height="11" rx="2"/><rect x="3" y="17.5" width="4" height="3" rx="1"/><rect x="10" y="17.5" width="4" height="3" rx="1"/><rect x="17" y="17.5" width="4" height="3" rx="1"/>',
  folder: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
  newfolder: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M12 10.5v5M9.5 13h5"/>',
  desktop: '<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M9 20h6M12 16v4"/>',
  downloads: '<circle cx="12" cy="12" r="9"/><path d="M12 7.5v8M8.5 12.5 12 16l3.5-3.5"/>',
  docs: '<path d="M6 3h8l4 4v14H6z"/><path d="M14 3v4h4M9 12h6M9 16h6"/>',
  pictures: '<rect x="3" y="5" width="18" height="14" rx="2"/><circle cx="8.5" cy="10" r="1.6"/><path d="M21 16l-5-5-9 8"/>',
  music: '<path d="M9 18V6l11-2v12"/><circle cx="6.5" cy="18" r="2.5"/><circle cx="17.5" cy="16" r="2.5"/>',
  videos: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M10 9.5v5l4.5-2.5z" fill="currentColor"/>',
  home: '<path d="M4 11l8-7 8 7v9a1 1 0 0 1-1 1h-5v-6h-4v6H5a1 1 0 0 1-1-1z"/>',
  drive: '<rect x="3" y="13" width="18" height="7" rx="2"/><path d="M5 13l2.5-8h9L19 13"/><circle cx="17" cy="16.5" r=".9" fill="currentColor"/>',
  usb: '<rect x="7" y="9" width="10" height="12" rx="2"/><path d="M9 9V3h6v6M10.5 5.5h.01M13.5 5.5h.01"/>',
  cloud: '<path d="M7 18a4.5 4.5 0 0 1-.5-9 6 6 0 0 1 11.5 1.5A3.8 3.8 0 0 1 17.5 18z"/>',
  net: '<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/>',
  globe: '<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/>',
  trash: '<path d="M4 7h16M9 7V4h6v3"/><path d="M6 7l1 13a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1l1-13"/><path d="M10 11v6M14 11v6"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  computer: '<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M9 20h6M12 16v4"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  minus: '<path d="M5 12h14"/>',
  x: '<path d="M6 6l12 12M18 6 6 18"/>',
  check: '<path d="M5 12.5l4.5 4.5L19 7"/>',
  gear: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
  calc: '<rect x="5" y="3" width="14" height="18" rx="2.5"/><rect x="8" y="6" width="8" height="3.5" rx="1"/><path d="M8.5 13h.01M12 13h.01M15.5 13h.01M8.5 17h.01M12 17h.01M15.5 17h.01"/>',
  camera: '<rect x="3" y="7" width="18" height="13" rx="2.5"/><path d="M8 7l1.5-3h5L16 7"/><circle cx="12" cy="13.5" r="3.5"/>',
  appearance: '<circle cx="12" cy="12" r="9"/><path d="M12 3a9 9 0 0 0 0 18z" fill="currentColor"/>',
  dock: '<rect x="3" y="15" width="18" height="5.5" rx="2"/><path d="M6 10.5h3v3H6zM10.5 10.5h3v3h-3zM15 10.5h3v3h-3z"/>',
  wallpaper: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M3 16l5-5 4 4 3-3 6 6"/><circle cx="16" cy="8.5" r="1.5"/>',
  menubar: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M3 8.5h18"/>',
  sound: '<path d="M4 9.5h3l4.5-4v13L7 14.5H4z"/><path d="M15 9a4 4 0 0 1 0 6"/><path d="M17.8 6.5a7.5 7.5 0 0 1 0 11"/>',
  battery: '<rect x="2.5" y="7" width="17" height="10" rx="2.5"/><path d="M21.5 10.5v3"/><rect x="5" y="9.5" width="9" height="5" rx="1" fill="currentColor" stroke="none"/>',
  about: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5h.01"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5h.01"/>',
  update: '<path d="M20 12a8 8 0 1 1-2.3-5.6"/><path d="M20 4v4.5h-4.5"/>',
  apps: '<rect x="4" y="4" width="6.5" height="6.5" rx="1.5"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1.5"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1.5"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.5"/>',
  printer: '<path d="M7 9V3h10v6"/><rect x="3" y="9" width="18" height="8" rx="2"/><path d="M7 14h10v7H7z"/>',
  mouse: '<rect x="6" y="3" width="12" height="18" rx="6"/><path d="M12 7v3"/>',
  language: '<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/>',
  bell: '<path d="M6 16v-5a6 6 0 0 1 12 0v5l2 2H4z"/><path d="M10 20a2 2 0 0 0 4 0"/>',
  disk: '<rect x="3" y="13" width="18" height="7" rx="2"/><path d="M5 13l2.5-8h9L19 13"/><circle cx="17" cy="16.5" r=".9" fill="currentColor"/>',
  activity: '<path d="M3 12h4l3-8 4 16 3-8h4"/>',
  control: '<path d="M4 6h9M17 6h3M4 12h3M11 12h9M4 18h11M19 18h1"/><circle cx="15" cy="6" r="2"/><circle cx="9" cy="12" r="2"/><circle cx="17" cy="18" r="2"/>',
  taskbar: '<rect x="3" y="15.5" width="18" height="5" rx="1.5"/><path d="M8 10.5l4-4 4 4"/>',
  terminal: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 10l3 2-3 2M12.5 15H17"/>',
  eye: '<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>',
  sort: '<path d="M7 4v16M4 7l3-3 3 3M17 20V4M14 17l3 3 3-3"/>',
  dots: '<circle cx="5.5" cy="12" r="1.3" fill="currentColor"/><circle cx="12" cy="12" r="1.3" fill="currentColor"/><circle cx="18.5" cy="12" r="1.3" fill="currentColor"/>',
  project: '<rect x="3" y="5" width="13" height="9" rx="1.5"/><path d="M8 19h13V10"/>',
  scissors: '<circle cx="6" cy="7" r="2.5"/><circle cx="6" cy="17" r="2.5"/><path d="M8 8.5 20 17M8 15.5 20 7"/>',
  copy: '<rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V5a1 1 0 0 0-1-1H5a1 1 0 0 0-1 1v10a1 1 0 0 0 1 1h3"/>',
  open: '<path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/>',
  edit: '<path d="M4 20h4L19 9l-4-4L4 16z"/>',
  star: '<path d="M12 3.5l2.6 5.3 5.9.9-4.3 4.1 1 5.8L12 16.9l-5.2 2.7 1-5.8-4.3-4.1 5.9-.9z"/>',
  pin: '<path d="M9 4h6l-1 5 3 3v2H7v-2l3-3z"/><path d="M12 14v6"/>',
  focus: '<path d="M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z"/>',
  logo: '<path d="M12 2.6c3.9 3.7 6.6 7.4 6.6 11.1a6.6 6.6 0 0 1-13.2 0C5.4 10 8.1 6.3 12 2.6z" fill="currentColor" stroke="none"/><path d="M9.3 14.2c.2 1.5 1.2 2.6 2.7 2.9" stroke="var(--logo-hl, rgba(255,255,255,.55))" stroke-width="1.5"/>',
  sidebar: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M9 4v16"/>',
  share: '<path d="M12 15V3M8 7l4-4 4 4"/><path d="M5 12v7a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-7"/>',
  zoom: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5 20 20M10.5 8v5M8 10.5h5"/>',
};
function ico(name, cls) {
  return `<svg class="i ${cls || ''}" viewBox="0 0 24 24">${G[name] || G.info}</svg>`;
}
function icoEl(name, cls) { const s = document.createElement('span'); s.innerHTML = ico(name, cls); return s.firstChild; }

// ---- formatting (lt) ----
const MONTHS = ['sausio', 'vasario', 'kovo', 'balandžio', 'gegužės', 'birželio', 'liepos', 'rugpjūčio', 'rugsėjo', 'spalio', 'lapkričio', 'gruodžio'];
const MONTHS_SHORT = ['saus.', 'vas.', 'kov.', 'bal.', 'geg.', 'birž.', 'liep.', 'rugp.', 'rugs.', 'spal.', 'lapkr.', 'gruod.'];
const MONTHS_NOM = ['Sausis', 'Vasaris', 'Kovas', 'Balandis', 'Gegužė', 'Birželis', 'Liepa', 'Rugpjūtis', 'Rugsėjis', 'Spalis', 'Lapkritis', 'Gruodis'];
const DAYS = ['Sekmadienis', 'Pirmadienis', 'Antradienis', 'Trečiadienis', 'Ketvirtadienis', 'Penktadienis', 'Šeštadienis'];
const DAYS_SHORT = ['Sk', 'Pr', 'An', 'Tr', 'Kt', 'Pn', 'Št'];
const pad2 = n => String(n).padStart(2, '0');

function fmtSize(b) {
  if (b === undefined || b === null) return '';
  if (b < 1000) return b + ' B';
  const u = ['KB', 'MB', 'GB', 'TB'];
  let i = -1;
  do { b /= 1000; i++; } while (b >= 1000 && i < u.length - 1);
  return (b < 10 ? b.toFixed(1) : Math.round(b)).toString().replace('.', ',') + ' ' + u[i];
}
function fmtDate(ms) {
  if (!ms) return '';
  const d = new Date(ms), now = new Date();
  const t = pad2(d.getHours()) + ':' + pad2(d.getMinutes());
  const day = new Date(d.getFullYear(), d.getMonth(), d.getDate());
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const diff = Math.round((today - day) / 864e5);
  if (diff === 0) return 'Šiandien, ' + t;
  if (diff === 1) return 'Vakar, ' + t;
  return d.getFullYear() + '-' + pad2(d.getMonth() + 1) + '-' + pad2(d.getDate()) + ' ' + t;
}
// English dates and counts when Amber is in English (see i18n.js)
const DATE_LT = { MONTHS: MONTHS.slice(), MONTHS_SHORT: MONTHS_SHORT.slice(), MONTHS_NOM: MONTHS_NOM.slice(), DAYS: DAYS.slice(), DAYS_SHORT: DAYS_SHORT.slice() };
const DATE_EN = {
  MONTHS: ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'],
  MONTHS_SHORT: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
  MONTHS_NOM: ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'],
  DAYS: ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'],
  DAYS_SHORT: ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa'],
};
function setDateLanguage(l) {
  const src = l === 'en' ? DATE_EN : DATE_LT;
  MONTHS.splice(0, 12, ...src.MONTHS); MONTHS_SHORT.splice(0, 12, ...src.MONTHS_SHORT); MONTHS_NOM.splice(0, 12, ...src.MONTHS_NOM);
  DAYS.splice(0, 7, ...src.DAYS); DAYS_SHORT.splice(0, 7, ...src.DAYS_SHORT);
}
/** The language Amber shows: the setting, or Windows' own language when it is "auto". */
function uiLanguage() {
  const l = (STATE.config && STATE.config.language) || 'auto';
  if (l === 'en' || l === 'lt') return l;
  return (navigator.language || '').toLowerCase().startsWith('lt') ? 'lt' : 'en';
}

function plural(n, one, few, many) {
  const n10 = n % 10, n100 = n % 100;
  if (n10 === 1 && n100 !== 11) return one;
  if (n10 >= 2 && n10 <= 9 && (n100 < 11 || n100 > 19)) return few;
  return many;
}
function nItems(n) { return n + ' ' + plural(n, 'elementas', 'elementai', 'elementų'); }

// ---- context menus ----
let openMenu = null;
function closeMenu() {
  if (openMenu) { const m = openMenu; openMenu = null; m.el.remove(); m.onClose && m.onClose(); }
}
// items: [{label, key, icon, action, off, check, danger}] | '-' | {header}
function showMenu(items, x, y, opts) {
  closeMenu();
  opts = opts || {};
  const m = el('div', { class: 'menu' });
  let sel = -1;
  const rows = [];
  for (const it of items) {
    if (!it) continue;
    if (it === '-') { m.append(el('div', { class: 'sep' })); continue; }
    if (it.header) { m.append(el('div', { class: 'hdr' }, it.header)); continue; }
    const row = el('div', { class: 'mi' + (it.off ? ' off' : '') + (it.danger ? ' danger' : '') });
    if (it.check !== undefined) row.append(el('span', { class: 'chk' }, it.check ? '✓' : ''));
    if (it.icon) row.append(el('span', { class: 'ico', html: it.icon.startsWith('<') ? it.icon : ico(it.icon) }));
    row.append(el('span', { class: 'lbl' }, it.label));
    if (it.key) row.append(el('span', { class: 'key' }, it.key));
    if (!it.off) {
      row.addEventListener('mouseup', e => { e.stopPropagation(); closeMenu(); it.action && it.action(); });
      rows.push({ row, it });
    }
    m.append(row);
  }
  document.body.append(m);
  const r = m.getBoundingClientRect();
  const W = innerWidth, H = innerHeight;
  if (opts.above) y = y - r.height;
  if (opts.center) x = x - r.width / 2;
  x = Math.max(4, Math.min(x, W - r.width - 4));
  y = Math.max(4, Math.min(y, H - r.height - 4));
  m.style.left = x + 'px'; m.style.top = y + 'px';
  openMenu = { el: m, onClose: opts.onClose, rows, key(e) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      if (rows[sel]) rows[sel].row.classList.remove('hl');
      sel = (sel + (e.key === 'ArrowDown' ? 1 : -1) + rows.length) % rows.length;
      rows[sel].row.classList.add('hl'); e.preventDefault(); return true;
    }
    if (e.key === 'Enter' && rows[sel]) { const it = rows[sel].it; closeMenu(); it.action && it.action(); e.preventDefault(); return true; }
    if (e.key === 'Escape') { closeMenu(); e.preventDefault(); return true; }
    return false;
  } };
  return m;
}
document.addEventListener('mousedown', e => { if (openMenu && !openMenu.el.contains(e.target)) closeMenu(); }, true);
document.addEventListener('keydown', e => { if (openMenu && openMenu.key(e)) e.stopPropagation(); }, true);
window.addEventListener('blur', () => { if (!document.body.classList.contains('keepmenu')) closeMenu(); });

// ---- dialogs ----
function confirmBox({ title, text, ok, cancel, danger, icon }) {
  return new Promise(res => {
    const back = el('div', { class: 'modal-back' });
    const done = v => { back.remove(); res(v); };
    const okB = el('button', { class: 'btn primary' + (danger ? ' danger' : ''), onclick: () => done(true) }, ok || 'Gerai');
    back.append(el('div', { class: 'modal' },
      icon ? el('div', { class: 'mi-ico', html: icon }) : null,
      el('h3', null, title), text ? el('p', null, text) : null,
      el('div', { class: 'row' }, el('button', { class: 'btn', onclick: () => done(false) }, cancel || 'Atšaukti'), okB)));
    back.addEventListener('mousedown', e => { if (e.target === back) done(false); });
    back.addEventListener('keydown', e => { if (e.key === 'Escape') done(false); if (e.key === 'Enter') done(true); });
    document.body.append(back);
    okB.focus();
  });
}
function toast(text, ms) {
  const t = el('div', { class: 'toast' }, text);
  document.body.append(t);
  setTimeout(() => t.remove(), ms || 2200);
}

// ---- app windows: title bar, traffic lights, resize edges ----
function setupAppWindow() {
  for (const e of ['l', 'r', 't', 'b', 'tl', 'tr', 'bl', 'br']) {
    document.body.append(el('div', { class: 'edge ' + e, onmousedown: ev => { if (ev.button === 0) { ev.preventDefault(); send('resize', { edge: e }); } } }));
  }
  window.amberMax = m => document.documentElement.classList.toggle('maxed', m);
  window.amberActive = a => document.documentElement.classList.toggle('inactive', !a);
  document.addEventListener('keydown', e => {
    if (e.ctrlKey && e.key.toLowerCase() === 'w') { e.preventDefault(); send('close'); }
    if (e.key === 'F4' && e.altKey) { e.preventDefault(); send('close'); }
  });
}
function lights() {
  const x = '<svg viewBox="0 0 10 10"><path d="M2.5 2.5l5 5M7.5 2.5l-5 5"/></svg>';
  const m = '<svg viewBox="0 0 10 10"><path d="M2 5h6"/></svg>';
  const z = '<svg viewBox="0 0 10 10"><path d="M2.6 6.8V2.6h4.2M7.4 3.2v4.2H3.2"/></svg>';
  return el('div', { class: 'lights', onmousedown: e => e.stopPropagation(), ondblclick: e => e.stopPropagation() },
    el('b', { class: 'c', title: 'Uždaryti', html: x, onclick: () => send('close') }),
    el('b', { class: 'm', title: 'Sumažinti', html: m, onclick: () => send('min') }),
    el('b', { class: 'x', title: 'Padidinti', html: z, onclick: () => send('max') }));
}
// makeDrag turns an element into a title bar (drag to move, double-click to zoom).
function makeDrag(node) {
  node.addEventListener('mousedown', e => {
    if (e.button !== 0 || e.target.closest('button,input,.nodrag,.lights')) return;
    if (e.detail === 2) { send('max'); return; }
    send('drag');
  });
}

// ---- wallpaper-backed glass ----
let wallURL = '';
function wallpaperURL(v) { return apiURL('/api/wallblur?v=' + (v || 0)); }
on('wallpaper', d => { STATE.wallV = d.v; document.dispatchEvent(new CustomEvent('wallpaper')); });

// average brightness of a region of the blurred wallpaper (0..1)
function wallBrightness(img, fx, fy, fw, fh) {
  try {
    const c = document.createElement('canvas');
    c.width = 32; c.height = 32;
    const g = c.getContext('2d');
    g.drawImage(img, fx * img.naturalWidth, fy * img.naturalHeight, Math.max(1, fw * img.naturalWidth), Math.max(1, fh * img.naturalHeight), 0, 0, 32, 32);
    const d = g.getImageData(0, 0, 32, 32).data;
    let s = 0;
    for (let i = 0; i < d.length; i += 4) s += 0.299 * d[i] + 0.587 * d[i + 1] + 0.114 * d[i + 2];
    return s / (d.length / 4) / 255;
  } catch (e) { return 0.5; }
}

// stop the browser from doing browser things
document.addEventListener('dragstart', e => { if (!e.target.closest || !e.target.closest('[draggable=true]')) e.preventDefault(); });
document.addEventListener('keydown', e => {
  if ((e.ctrlKey && ['r', 'p', 'u', 's', 'g', 'j'].includes(e.key.toLowerCase()) && !e.shiftKey) || e.key === 'F5' || e.key === 'F3' || e.key === 'F7') {
    if (!e.defaultPrevented) e.preventDefault();
  }
  if (e.key === 'Backspace' && !/INPUT|TEXTAREA/.test(document.activeElement.tagName)) e.preventDefault();
});
document.addEventListener('wheel', e => { if (e.ctrlKey) e.preventDefault(); }, { passive: false });
