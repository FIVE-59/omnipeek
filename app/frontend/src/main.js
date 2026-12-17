import './style.css';
import './views.css';
import { Events } from '@wailsio/runtime';
import { ExtractArchiveEntry, GetPreview, HideWindow, LogClient, ReportLatency, SQLiteRows, ToggleFullscreen } from '../wailsjs/go/main/App';
import { SettingsService } from '../bindings/OmniPeek/internal/appcore/index.js';
import { TYPE, baseName, entryStyle, extOf, hintedKind, tabStyle, typeOf } from './formats';
import { afterPaint, clampInt, clampNum, el, fmtDate, fmtSize, hash32, nextFrame, wait } from './util';

/* ------------------------------------------------------------------ 元素 */

const shell = document.getElementById('shell');
const tabbar = document.getElementById('tabbar');
const tabsScroll = document.getElementById('tabs-scroll');
const tabCountNum = document.getElementById('tab-count-num');
const stage = document.getElementById('stage');
const nameEl = document.getElementById('name');
const nameBase = document.getElementById('name-base');
const nameExt = document.getElementById('name-ext');
const metaEl = document.getElementById('meta');
const sizeEl = document.getElementById('size');
const latencyEl = document.getElementById('latency');
const latencyValue = document.getElementById('latency-value');
const typeUse = document.getElementById('type-use');
const liveEl = document.getElementById('live');

const viewEmpty = document.getElementById('view-empty');
const viewImage = document.getElementById('view-image');
const viewText = document.getElementById('view-text');
const viewBlank = document.getElementById('view-blank');
const viewFolder = document.getElementById('view-folder');
const viewSQLite = document.getElementById('view-sqlite');
const viewFont = document.getElementById('view-font');
const viewEmbed = document.getElementById('view-embed');
const viewError = document.getElementById('view-error');
const skeleton = document.getElementById('skeleton');

const imgview = document.getElementById('imgview');
const photo = document.getElementById('photo');
const textcard = document.getElementById('textcard');
const gutter = document.getElementById('gutter');
const gutterInner = document.getElementById('gutter-inner');
const textscroll = document.getElementById('textscroll');
const code = document.getElementById('code');
const folderTitle = document.getElementById('folder-title');
const folderCount = document.getElementById('folder-count');
const folderList = document.getElementById('folder-list');
const folderEmpty = document.getElementById('folder-empty');
const embedHost = document.getElementById('embed-host');

const sqliteTablesEl = document.getElementById('sqlite-tables');
const sqliteMetaEl = document.getElementById('sqlite-meta');
const sqliteScroll = document.getElementById('sqlite-scroll');
const sqliteHead = document.getElementById('sqlite-head');
const sqliteBody = document.getElementById('sqlite-body');

const fontNameEl = document.getElementById('font-name');
const fontMetaEl = document.getElementById('font-meta');
const fontBody = document.getElementById('font-body');

const zoombar = document.getElementById('zoombar');
const zoomOut = document.getElementById('zoom-out');
const zoomPct = document.getElementById('zoom-pct');
const zoomIn = document.getElementById('zoom-in');
const zoomFit = document.getElementById('zoom-fit');

const themeBtn = document.getElementById('theme');
const themeUse = document.getElementById('theme-use');
const keysEl = document.getElementById('keys');

const fsBtn = document.getElementById('fs');

const errTitle = document.getElementById('err-title');
const errReason = document.getElementById('err-reason');
const errAdvice = document.getElementById('err-advice');

const views = [viewEmpty, viewImage, viewText, viewBlank, viewFolder, viewSQLite, viewFont, viewEmbed, viewError];

const blankHint = document.getElementById('blank-hint');

/* 标题栏右上角：关掉整个预览（所有标签一起收），Esc 才是关当前标签 */
document.getElementById('close').addEventListener('click', () => closeAll());

/* 全屏按钮只有标题栏这一颗：点一下铺满屏幕，再点一下回来 */
if (fsBtn) fsBtn.addEventListener('click', () => toggleFullscreen());

/* ------------------------------------------------------------------ 工具 */


/* 窗口只是藏起来，下次再按空格秒开 */
function hideWindow() {
  try {
    const r = HideWindow();
    if (r && typeof r.catch === 'function') r.catch(() => {});
  } catch (e) {
    /* 忽略：窗口可能已经隐藏 */
  }
}


/* ------------------------------------------------------------------ 外观 */

const THEME_KEY = 'omnipk-theme';

function preferredTheme() {
  let q = '';
  try {
    q = new URLSearchParams(window.location.search).get('theme') || '';
  } catch (e) {
    q = '';
  }
  if (q === 'dark' || q === 'light') return q;
  try {
    const saved = localStorage.getItem(THEME_KEY);
    if (saved === 'dark' || saved === 'light' || saved === 'system') return saved;
  } catch (e) {
    /* 隐私模式下拿不到存储，忽略 */
  }
  return 'light';
}

function resolveTheme(name) {
  if (name === 'dark' || name === 'light') return name;
  try {
    return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  } catch (e) {
    return 'light';
  }
}

function applyTheme(name, remember) {
  const dark = resolveTheme(name) === 'dark';
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';

  const meta = document.querySelector('meta[name="color-scheme"]');
  if (meta) meta.setAttribute('content', dark ? 'dark' : 'light');

  if (themeUse) themeUse.setAttribute('href', dark ? '#i-sun' : '#i-moon');
  if (themeBtn) {
    const label = dark ? '切换浅色外观' : '切换深色外观';
    themeBtn.title = label;
    themeBtn.setAttribute('aria-label', label);
  }

  if (remember) {
    try {
      localStorage.setItem(THEME_KEY, name === 'system' ? 'system' : (dark ? 'dark' : 'light'));
    } catch (e) {
      /* 忽略写入失败 */
    }
  }

  /* 内嵌的 docx/xlsx/EPUB/3D 页面跟着换色 */
  try {
    for (const f of embedHost.querySelectorAll('iframe')) {
      if (f.contentWindow) {
        f.contentWindow.postMessage({ type: 'omnipk-theme', theme: dark ? 'dark' : 'light' }, '*');
      }
    }
  } catch (e) {
    /* 忽略 */
  }
}

applyTheme(preferredTheme(), false);

if (themeBtn) {
  themeBtn.addEventListener('click', () => {
    const next = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark';
    applyTheme(next, true);
  });
}

/* ------------------------------------------------------------------ 全屏 */

/* 真状态以后端的 fullscreen 事件为准；按钮只负责发请求。
   全屏只把窗口铺满屏幕，界面一概不收起：标题栏、标签栏、工具条、缩放和延迟徽标都在，
   这个状态只用来换按钮图标和 aria，不参与布局。 */
let isFullscreen = false;

function readFullscreenFlag(v) {
  if (v && typeof v === 'object') {
    if ('fullscreen' in v) return readFullscreenFlag(v.fullscreen);
    if ('value' in v) return readFullscreenFlag(v.value);
    if ('data' in v) return readFullscreenFlag(v.data);
    return false;
  }
  return v === true || v === 1 || v === 'true' || v === '1';
}

function applyFullscreen(on) {
  const next = !!on;

  isFullscreen = next;

  shell.classList.toggle('is-fullscreen', next);
  document.body.classList.toggle('is-fullscreen', next);

  if (fsBtn) {
    const label = next ? '退出全屏（F11）' : '全屏预览（F11）';
    fsBtn.title = label;
    fsBtn.setAttribute('aria-label', label);
    fsBtn.setAttribute('aria-pressed', next ? 'true' : 'false');
  }
}

function toggleFullscreen() {
  try {
    const r = ToggleFullscreen();
    if (r && typeof r.then === 'function') {
      r.catch(() => {
        /* 后端没接住时至少别让按钮像坏了一样 */
        applyFullscreen(!isFullscreen);
      });
    }
    return r;
  } catch (e) {
    /* 纯浏览器调试时没有后端，本地先切一下 */
    applyFullscreen(!isFullscreen);
    return null;
  }
}

/* ------------------------------------------------------------------ 缩放 */

/* 百分比步进：按钮与滚轮都按 10% 走，百分比读数好认 */
const ZOOM_MIN_PCT = 10;
const ZOOM_MAX_PCT = 800;
const ZOOM_STEP_PCT = 10;

/* 文本缩放：13px 为 100%，限制在 11~24px */
const FS_BASE = 13;
const FS_MIN = 11;
const FS_MAX = 24;
const TEXT_PCT_MIN = Math.round((FS_MIN / FS_BASE) * 100);
const TEXT_PCT_MAX = Math.round((FS_MAX / FS_BASE) * 100);

let imgScale = 1; /* 1 = 原始像素（100%） */
let imgFit = 1; /* 适应窗口时的比例 */
let panX = 0;
let panY = 0;
let textPct = 100;

let pointerX = 0;
let pointerY = 0;
let pointerKnown = false;

let dragState = null;

function viewKind() {
  const v = stage.dataset.view;
  return v === 'image' || v === 'text' ? v : '';
}

/* --- 图片 --- */

function stageSize() {
  return { w: imgview.clientWidth || 0, h: imgview.clientHeight || 0 };
}

function canPan() {
  if (!photo.naturalWidth) return false;
  const { w, h } = stageSize();
  return photo.naturalWidth * imgScale > w + 1 || photo.naturalHeight * imgScale > h + 1;
}

function clampPan() {
  if (!photo.naturalWidth) {
    panX = 0;
    panY = 0;
    return;
  }
  const { w, h } = stageSize();
  const mx = Math.max(0, (photo.naturalWidth * imgScale - w) / 2);
  const my = Math.max(0, (photo.naturalHeight * imgScale - h) / 2);
  panX = clampNum(panX, -mx, mx);
  panY = clampNum(panY, -my, my);
}

function paintImage(instant) {
  photo.style.setProperty('--zoom', String(imgScale));
  photo.style.setProperty('--pan-x', `${panX}px`);
  photo.style.setProperty('--pan-y', `${panY}px`);
  imgview.classList.toggle('is-pannable', canPan());

  if (!instant) return;
  imgview.classList.add('no-anim');
  void imgview.offsetWidth;
  imgview.classList.remove('no-anim');
}

function computeFit() {
  const { w, h } = stageSize();
  const nw = photo.naturalWidth;
  const nh = photo.naturalHeight;
  if (!w || !h || !nw || !nh) return 1;
  /* 小图不放大：适应窗口最多到 100% */
  return Math.min(1, w / nw, h / nh);
}

function fitImage(instant) {
  if (!photo.naturalWidth) return;
  imgFit = computeFit();
  imgScale = imgFit;
  panX = 0;
  panY = 0;
  paintImage(!!instant);
  syncZoomUi();
}

function actualImage() {
  if (!photo.naturalWidth) return;
  imgScale = 1;
  panX = 0;
  panY = 0;
  paintImage();
  syncZoomUi();
}

/* point 为 imgview 内坐标；缩放后光标下的那个点保持不动 */
function zoomImageTo(pct, point) {
  if (!photo.naturalWidth) return;
  const { w, h } = stageSize();
  const s1 = clampNum(pct / 100, Math.min(ZOOM_MIN_PCT / 100, imgScale), ZOOM_MAX_PCT / 100);
  const s0 = imgScale || s1;
  const k = s1 / s0;

  const cx = point ? point.x - w / 2 : 0;
  const cy = point ? point.y - h / 2 : 0;

  panX = cx - (cx - panX) * k;
  panY = cy - (cy - panY) * k;
  imgScale = s1;

  clampPan();
  paintImage();
  syncZoomUi();
}

function zoomImageStep(dir, point) {
  zoomImageTo(imgScale * 100 + dir * ZOOM_STEP_PCT, point);
}

function relayoutImage() {
  if (!photo.naturalWidth || !imgview.clientWidth) return;
  const wasFit = Math.abs(imgScale - imgFit) < 0.005;
  imgFit = computeFit();
  if (wasFit) {
    imgScale = imgFit;
    panX = 0;
    panY = 0;
  } else {
    clampPan();
  }
  paintImage(true);
  syncZoomUi();
}

/* --- 文本 --- */

function applyTextZoom() {
  const fs = clampNum((FS_BASE * textPct) / 100, FS_MIN, FS_MAX);
  textPct = Math.round((fs / FS_BASE) * 100);

  /* 行高按 20/13 等比走，行号槽同字号同高度 */
  lineH = Math.max(15, Math.round((fs * 20) / FS_BASE));
  textcard.style.setProperty('--code-fs', `${fs.toFixed(2)}px`);
  textcard.style.setProperty('--code-lh', `${lineH}px`);

  if (!gutter.hidden && textLines > 1) {
    const digits = String(textLines).length;
    gutter.style.width = `${Math.max(44, 22 + digits * Math.round(fs * 0.55))}px`;
  }

  syncZoomUi();
  scheduleGutter();
}

function textStep(dir) {
  textPct = clampInt(textPct + dir * ZOOM_STEP_PCT, TEXT_PCT_MIN, TEXT_PCT_MAX);
  applyTextZoom();
}

/* --- 统一入口 --- */

function zoomStep(dir) {
  const kind = viewKind();
  if (kind === 'image') zoomImageStep(dir, null);
  else if (kind === 'text') textStep(dir);
}

function zoomFitAction() {
  const kind = viewKind();
  if (kind === 'image') fitImage();
  else if (kind === 'text') {
    textPct = 100;
    applyTextZoom();
  }
}

function zoomActualAction() {
  const kind = viewKind();
  if (kind === 'image') actualImage();
  else if (kind === 'text') {
    textPct = 100;
    applyTextZoom();
  }
}

function syncZoomUi() {
  const kind = viewKind();
  const on = !!kind;
  zoombar.hidden = !on;
  if (!on) return;

  const pct = kind === 'image' ? imgScale * 100 : textPct;
  zoomPct.textContent = `${clampInt(pct, 1, 999)}%`;

  const atFit = kind === 'image'
    ? Math.abs(imgScale - imgFit) < 0.005
    : textPct === 100;
  zoomFit.classList.toggle('is-on', atFit);
}

function resetZoomState() {
  imgScale = 1;
  imgFit = 1;
  panX = 0;
  panY = 0;
  textPct = 100;
  lineH = 20;
  dragState = null;
  pointerKnown = false;

  imgview.classList.remove('is-pannable', 'is-dragging', 'no-anim');
  photo.style.setProperty('--zoom', '1');
  photo.style.setProperty('--pan-x', '0px');
  photo.style.setProperty('--pan-y', '0px');
  textcard.style.setProperty('--code-fs', `${FS_BASE}px`);
  textcard.style.setProperty('--code-lh', '20px');
}

/* ------------------------------------------------------------------ 标签 */

/* 内存里唯一一份 WebView2，靠这里切换内容；每个标签自己记着看过的位置 */
const tabs = [];
let activePath = '';
let flashTab = ''; /* 刚开出来的标签，播一次入场 */

/* path -> { kind, scale, fit, wasFit, panX, panY, textPct, scrollTop, scrollLeft, latency } */
const viewState = new Map();

function newViewState() {
  return {
    kind: '',
    scale: 1,
    fit: 1,
    wasFit: true,
    panX: 0,
    panY: 0,
    textPct: 100,
    scrollTop: 0,
    scrollLeft: 0,
    selIndex: -1,
    folderScroll: 0,
    latency: 0,
  };
}

function samePath(a, b) {
  return String(a || '').toLowerCase() === String(b || '').toLowerCase();
}

function findTab(path) {
  return tabs.find((t) => samePath(t.path, path)) || null;
}

/* 离开某个标签前，把它此刻的缩放/位移/滚动位置记下来 */
function snapshotView(path) {
  if (!path) return;
  const st = viewState.get(path);
  if (!st) return;

  const view = stage.dataset.view;
  if (view === 'image') {
    st.scale = imgScale;
    st.fit = imgFit;
    st.wasFit = Math.abs(imgScale - imgFit) < 0.005;
    st.panX = panX;
    st.panY = panY;
  } else if (view === 'text') {
    st.textPct = textPct;
    st.scrollTop = textscroll.scrollTop;
    st.scrollLeft = textscroll.scrollLeft;
  } else if (view === 'folder') {
    st.selIndex = folderSel;
    st.folderScroll = folderList.scrollTop;
  }
}

function restoreImageState(st) {
  imgFit = computeFit();
  if (!photo.naturalWidth) return;

  if (st && st.wasFit === false && st.scale > 0) {
    imgScale = clampNum(st.scale, ZOOM_MIN_PCT / 100, ZOOM_MAX_PCT / 100);
    panX = Number(st.panX) || 0;
    panY = Number(st.panY) || 0;
    clampPan();
  } else {
    imgScale = imgFit;
    panX = 0;
    panY = 0;
  }

  paintImage(true);
  syncZoomUi();
}

/* ------------------------------------------------------------------ 文件夹 */

let folderEntries = [];
let folderSel = -1;
let folderPrevSel = -1;
let folderArchive = ''; /* 非空表示当前列表来自压缩包，点条目要先解压 */
let folderBusy = false;

function buildRow(entry, index) {
  const style = entryStyle(entry);

  const row = el('div', 'row');
  row.dataset.path = entry.path || '';
  row.dataset.index = String(index);
  row.setAttribute('role', 'option');
  row.setAttribute('aria-selected', 'false');
  row.title = entry.path || entry.name || '';

  const icon = el('span', 'ficon');
  icon.style.setProperty('--c', style.color);
  icon.innerHTML = `<svg viewBox="0 0 16 16" aria-hidden="true" focusable="false"><use href="#${style.icon}"></use></svg>`;
  row.appendChild(icon);

  const name = el('span', 'fname');
  name.textContent = entry.name || baseName(entry.path);
  row.appendChild(name);

  /* 右侧：大小 + 修改日期；文件夹只留 chevron */
  const meta = el('span', 'fmeta');
  if (!entry.isDir) {
    const size = fmtSize(Number(entry.size));
    if (size) {
      const node = el('span', 'fsize');
      node.textContent = size;
      meta.appendChild(node);
    }
  }
  const date = fmtDate(entry.modTime);
  if (date) {
    const node = el('span', 'fdate');
    node.textContent = date;
    meta.appendChild(node);
  }
  if (meta.childNodes.length) row.appendChild(meta);

  /* 所有行都留出 chevron 的位置，文件夹和文件的大小/日期才能对齐 */
  const chev = el('span', entry.isDir ? 'fchev' : 'fchev is-none');
  if (entry.isDir) {
    chev.innerHTML = '<svg viewBox="0 0 8 12" aria-hidden="true" focusable="false"><path d="M2.2 1.4 6 6l-3.8 4.6"/></svg>';
  }
  row.appendChild(chev);

  return row;
}

/* 只改前后两行，长列表里按键也轻 */
function paintSelection(scroll) {
  const rows = folderList.children;

  const prev = rows[folderPrevSel];
  if (prev) {
    prev.classList.remove('is-sel');
    prev.setAttribute('aria-selected', 'false');
  }

  const cur = rows[folderSel];
  if (cur) {
    cur.classList.add('is-sel');
    cur.setAttribute('aria-selected', 'true');
  }
  folderPrevSel = folderSel;

  if (scroll && cur) ensureRowVisible(cur);
}

function ensureRowVisible(row) {
  const rr = row.getBoundingClientRect();
  const lr = folderList.getBoundingClientRect();
  if (rr.top < lr.top) folderList.scrollTop -= lr.top - rr.top;
  else if (rr.bottom > lr.bottom) folderList.scrollTop += rr.bottom - lr.bottom;
}

function moveFolderSel(dir) {
  if (!folderEntries.length) return;
  const from = folderSel < 0 ? (dir > 0 ? -1 : folderEntries.length) : folderSel;
  const next = clampInt(from + dir, 0, folderEntries.length - 1);
  if (next === folderSel) return;
  folderSel = next;
  paintSelection(true);
}

/* 点一行：开一个新标签，原来的文件夹标签留着 */
folderList.addEventListener('click', (e) => {
  const row = e.target.closest('.row');
  if (!row) return;
  openEntry(Number(row.dataset.index));
});

/* 开条目：已经开着就切过去，否则新起一个标签 */
async function openEntry(index) {
  const entry = folderEntries[index];
  if (!entry) return;

  if (index !== folderSel) {
    folderSel = index;
    paintSelection(false);
  }

  /* 压缩包：先解压到缓存目录，再用临时文件开标签 */
  if (folderArchive) {
    if (folderBusy) return;
    const name = entry.path || '';
    if (!name) return;
    const archivePath = folderArchive;
    const oldCount = folderCount.textContent;
    folderBusy = true;
    folderCount.textContent = '解压中…';
    try {
      const dest = await ExtractArchiveEntry(archivePath, name);
      folderCount.textContent = oldCount;
      if (dest) {
        if (findTab(dest)) activate(dest);
        else addTab(dest);
      }
    } catch (e) {
      folderCount.textContent = '解压失败（可能已加密）';
      setTimeout(() => {
        if (folderArchive === archivePath) folderCount.textContent = oldCount;
      }, 2200);
    } finally {
      folderBusy = false;
    }
    return;
  }

  const path = entry.path || '';
  if (!path) return;

  /* 已经开过就直接切过去，双击也不会把它关掉 */
  if (findTab(path)) activate(path);
  else addTab(path);
}

function renderFolder(p, my, st) {
  const entries = Array.isArray(p.entries) ? p.entries : [];
  const total = Number(p.meta && p.meta.total) || entries.length;

  const isArchive = p.kind === 'archive';
  folderArchive = isArchive ? p.path || '' : '';
  folderEntries = entries;
  updateChrome(p);

  folderTitle.textContent = p.name || baseName(p.path) || (isArchive ? '压缩包' : '文件夹');
  folderTitle.title = p.path || folderTitle.textContent;
  folderCount.textContent = total > 0 ? `${total} 项` : '';

  const emptyTitle = folderEmpty.querySelector('.fempty-title');
  if (emptyTitle) emptyTitle.textContent = isArchive ? '空压缩包' : '空文件夹';

  folderPrevSel = -1;
  folderList.replaceChildren();
  if (entries.length) {
    const frag = document.createDocumentFragment();
    entries.forEach((entry, i) => frag.appendChild(buildRow(entry, i)));

    /* 后端最多列 2000 项：列表被截断时说清楚，别让人以为数错了 */
    if (total > entries.length) {
      const more = el('div', 'foldermore');
      more.textContent = `只显示前 ${entries.length} 项，共 ${total} 项`;
      frag.appendChild(more);
    }

    folderList.appendChild(frag);
  }

  const isEmpty = entries.length === 0;
  folderEmpty.hidden = !isEmpty;
  folderList.hidden = isEmpty;
  folderList.scrollTop = 0;

  let sel = -1;
  const saved = st ? Number(st.selIndex) : -1;
  if (entries.length && saved >= 0 && saved < entries.length) sel = saved;
  folderSel = sel;
  paintSelection(false);

  reveal(viewFolder, 'folder');

  afterPaint().then(() => {
    if (my !== token) return;
    folderList.scrollTop = st && st.folderScroll > 0 ? st.folderScroll : 0;
    finishMeasure(my);
  });
}

/* ------------------------------------------------------------------ 数据库 */

let sqlitePath = '';
let sqliteTables = [];

function fmtCount(n) {
  const v = Number(n);
  if (!isFinite(v) || v < 0) return '?';
  return v.toLocaleString('zh-CN');
}

function renderSQLite(p, my, st) {
  updateChrome(p);

  sqlitePath = p.path || '';
  sqliteTables = [];
  let data = {};
  try {
    data = JSON.parse(p.text || '{}');
  } catch (e) {
    data = {};
  }
  if (Array.isArray(data.tables)) sqliteTables = data.tables;

  sqliteTablesEl.hidden = false;
  sqliteTablesEl.replaceChildren();
  for (const t of sqliteTables) {
    const btn = el('button', 'sheettab');
    btn.type = 'button';
    btn.dataset.table = t.name;
    btn.setAttribute('role', 'tab');
    btn.title = t.name;
    btn.appendChild(document.createTextNode(t.name));
    if (Number(t.rows) >= 0) {
      const n = el('span', 'sheettab-n');
      n.textContent = fmtCount(t.rows);
      btn.appendChild(n);
    }
    sqliteTablesEl.appendChild(btn);
  }

  sqliteHead.replaceChildren();
  sqliteBody.replaceChildren();
  sqliteMetaEl.textContent = sqliteTables.length ? '' : '这个数据库没有表';

  reveal(viewSQLite, 'sqlite');

  if (sqliteTables.length) {
    loadSQLiteTable(sqliteTables[0].name, my);
  } else {
    afterPaint().then(() => {
      if (my === token) finishMeasure(my);
    });
  }
}

async function loadSQLiteTable(name, my) {
  for (const b of sqliteTablesEl.children) {
    const on = b.dataset.table === name;
    b.classList.toggle('on', on);
    b.setAttribute('aria-selected', String(on));
    b.tabIndex = on ? 0 : -1;
  }
  sqliteMetaEl.textContent = '读取中…';

  let page = {};
  try {
    page = JSON.parse(await SQLiteRows(sqlitePath, name, 0));
  } catch (e) {
    page = { error: String(e) };
  }
  if (my !== token) return;

  if (page.error) {
    sqliteMetaEl.textContent = '读取失败：' + page.error;
    sqliteHead.replaceChildren();
    sqliteBody.replaceChildren();
    return;
  }

  const cols = Array.isArray(page.columns) ? page.columns : [];
  const rows = Array.isArray(page.rows) ? page.rows : [];

  paintGrid(cols, rows);

  const total = Number(page.total);
  sqliteMetaEl.textContent =
    total >= 0 ? `前 ${fmtCount(rows.length)} 行 · 共 ${fmtCount(total)} 行` : `前 ${fmtCount(rows.length)} 行`;

  afterPaint().then(() => {
    if (my === token) finishMeasure(my);
  });
}

/* SQLite / CSV 共用一张网格 */
function paintGrid(cols, rows) {
  const headRow = el('tr');
  for (const c of cols) {
    const th = el('th');
    th.textContent = c;
    headRow.appendChild(th);
  }
  sqliteHead.replaceChildren(headRow);

  const frag = document.createDocumentFragment();
  for (const r of rows) {
    const tr = el('tr');
    for (const v of r) {
      const td = el('td');
      const s = String(v);
      td.textContent = s;
      if (s === 'NULL') td.className = 'is-null';
      tr.appendChild(td);
    }
    frag.appendChild(tr);
  }
  sqliteBody.replaceChildren(frag);

  sqliteScroll.scrollTop = 0;
  sqliteScroll.scrollLeft = 0;
}

/* CSV：复用同一张网格，没有表切换 */
function renderCSV(p, my, st) {
  updateChrome(p);

  let data = {};
  try {
    data = JSON.parse(p.text || '{}');
  } catch (e) {
    data = {};
  }

  sqlitePath = '';
  sqliteTables = [];
  sqliteTablesEl.hidden = true;
  sqliteTablesEl.replaceChildren();

  const cols = Array.isArray(data.columns) ? data.columns : [];
  const rows = Array.isArray(data.rows) ? data.rows : [];
  paintGrid(cols, rows);

  const shown = rows.length;
  const total = Number(data.total);
  sqliteMetaEl.textContent =
    Number.isFinite(total) && total > shown ? `前 ${fmtCount(shown)} 行 · 共 ${fmtCount(total)} 行` : `${fmtCount(shown)} 行`;

  reveal(viewSQLite, 'sqlite');
  afterPaint().then(() => {
    if (my === token) finishMeasure(my);
  });
}

sqliteTablesEl.addEventListener('click', (e) => {
  const btn = e.target.closest('.sheettab');
  if (!btn) return;
  loadSQLiteTable(btn.dataset.table, token);
});

/* ------------------------------------------------------------------ 字体 */

let fontSeq = 0;

function renderFont(p, my, st) {
  updateChrome(p);

  fontNameEl.textContent = p.name || baseName(p.path);
  fontNameEl.title = p.path || fontNameEl.textContent;

  const fmt = (p.meta && p.meta.format) || 'FONT';
  const size = fmtSize(Number(p.size));
  fontMetaEl.textContent = size ? `${fmt} · ${size}` : fmt;

  fontBody.style.fontFamily = 'inherit';
  reveal(viewFont, 'font');

  const family = `omnipk-font-${Date.now()}-${(fontSeq += 1)}`;
  const face = new FontFace(family, `url("${p.url}")`);

  face
    .load()
    .then((loaded) => {
      if (my !== token) return;
      document.fonts.add(loaded);
      fontBody.style.fontFamily = `"${family}", var(--op-ui)`;
      afterPaint().then(() => {
        if (my === token) finishMeasure(my);
      });
    })
    .catch(() => {
      if (my !== token) return;
      fontMetaEl.textContent = `${fmt} · 这个字体无法在预览里加载（可能是字体集合或文件损坏）`;
      afterPaint().then(() => {
        if (my === token) finishMeasure(my);
      });
    });
}

/* ------------------------------------------------------------------ 标签栏 */

function buildTab(tab, index) {
  const active = samePath(tab.path, activePath);
  const node = el('div', active ? 'tab is-active' : 'tab');
  node.dataset.path = tab.path;
  node.setAttribute('role', 'tab');
  node.setAttribute('aria-selected', active ? 'true' : 'false');
  node.tabIndex = active ? 0 : -1;
  node.title = tab.path;

  const idx = el('span', 'tab-idx');
  idx.textContent = String(index + 1);
  node.appendChild(idx);

  /* 左边一枚文件类型图标，让人扫一眼就知道哪条是哪类文件 */
  const icon = el('span', 'tab-icon');
  icon.setAttribute('aria-hidden', 'true');
  icon.innerHTML = '<svg viewBox="0 0 16 16" focusable="false"><use href="#i-file"></use></svg>';
  node.appendChild(icon);
  paintTabIcon(node, tab.kind);

  const name = el('span', 'tab-name');
  name.textContent = tab.name || baseName(tab.path);
  node.appendChild(name);

  const close = el('button', 'tab-x');
  close.type = 'button';
  close.dataset.close = tab.path;
  close.title = '关闭这个标签';
  close.setAttribute('aria-label', `关闭 ${name.textContent}`);
  close.innerHTML = '<svg viewBox="0 0 8 8" aria-hidden="true" focusable="false"><path d="M2 2 6 6M6 2 2 6"/></svg>';
  node.appendChild(close);

  if (flashTab && samePath(flashTab, tab.path)) node.classList.add('is-new');

  return node;
}

/* 只换图标和颜色，不动整条标签，避免预览回来时闪一下 */
function paintTabIcon(node, kind) {
  const meta = tabStyle(kind);
  node.style.setProperty('--tab-icon', meta.color);
  const use = node.querySelector('.tab-icon use');
  if (use) use.setAttribute('href', `#${meta.icon}`);
}

/* 预览读完后知道真实 kind 了，顺手把标签的图标补上 */
function setTabKind(path, kind) {
  const tab = findTab(path);
  const next = String(kind || '');
  if (!tab || !next || tab.kind === next) return;
  tab.kind = next;

  for (const node of tabsScroll.children) {
    if (!samePath(node.dataset.path, path)) continue;
    paintTabIcon(node, next);
    break;
  }
}

function renderTabs() {
  tabbar.hidden = tabs.length === 0;
  if (tabCountNum) tabCountNum.textContent = String(tabs.length);

  const keep = tabsScroll.scrollLeft;
  const frag = document.createDocumentFragment();
  tabs.forEach((tab, i) => frag.appendChild(buildTab(tab, i)));
  tabsScroll.replaceChildren(frag);
  tabsScroll.scrollLeft = keep;
  flashTab = '';

  if (activePath) ensureActiveVisible();
  syncTabsEdge();
}

/* 两侧还有没露出来的标签时，给滚动区加个渐隐边 */
function syncTabsEdge() {
  const max = tabsScroll.scrollWidth - tabsScroll.clientWidth;
  if (max <= 1) {
    tabsScroll.removeAttribute('data-edge');
    return;
  }
  const left = tabsScroll.scrollLeft > 1;
  const right = tabsScroll.scrollLeft < max - 1;
  if (left && right) tabsScroll.dataset.edge = 'both';
  else if (left) tabsScroll.dataset.edge = 'start';
  else if (right) tabsScroll.dataset.edge = 'end';
  else tabsScroll.removeAttribute('data-edge');
}

function ensureActiveVisible() {
  requestAnimationFrame(() => {
    const node = tabsScroll.querySelector('.tab.is-active');
    if (!node) return;
    const br = node.getBoundingClientRect();
    const sr = tabsScroll.getBoundingClientRect();
    if (br.left < sr.left + 2) {
      tabsScroll.scrollLeft -= sr.left + 2 - br.left;
    } else if (br.right > sr.right - 2) {
      tabsScroll.scrollLeft += br.right - sr.right + 2;
    }
  });
}

function activate(path) {
  const tab = findTab(path);
  if (!tab) return;
  if (samePath(activePath, tab.path)) {
    renderTabs();
    return;
  }

  if (activePath) snapshotView(activePath);
  activePath = tab.path;
  renderTabs();

  const st = viewState.get(tab.path) || newViewState();
  resetZoomState();
  load(tab.path, st, Date.now());
}

function addTab(path) {
  const p = String(path || '');
  if (!p) return;
  const st = viewState.get(p);
  tabs.push({ path: p, name: baseName(p), kind: (st && st.kind) || '' });
  if (!st) viewState.set(p, newViewState());
  flashTab = p;
  activate(p);
}

function closeTab(path) {
  const i = tabs.findIndex((t) => samePath(t.path, path));
  if (i < 0) return;

  const tab = tabs[i];
  const wasActive = samePath(tab.path, activePath);

  tabs.splice(i, 1);
  viewState.delete(tab.path);

  /* 最后一个标签：窗口藏起来，标签栏清空，WebView2 留着下次秒开 */
  if (!tabs.length) {
    clearTabs();
    hideWindow();
    return;
  }

  if (wasActive) {
    activePath = '';
    activate(tabs[Math.min(i, tabs.length - 1)].path);
  } else {
    renderTabs();
  }
}

function closeCurrentTab() {
  if (activePath) closeTab(activePath);
}

/* 右上角 ×：整窗收起，不留任何标签 */
function closeAll() {
  if (tabs.length) clearTabs();
  hideWindow();
}

function cycleTab(dir) {
  if (tabs.length < 2) return;
  const i = tabs.findIndex((t) => samePath(t.path, activePath));
  const next = tabs[(i + dir + tabs.length) % tabs.length];
  if (next) activate(next.path);
}

function clearTabs() {
  token += 1;
  clearTimeout(skelTimer);
  skelTimer = 0;
  skelShownAt = 0;
  nextKind = '';
  current = null;
  textLines = 0;
  folderEntries = [];
  folderSel = -1;
  folderPrevSel = -1;

  tabs.length = 0;
  viewState.clear();
  activePath = '';

  measure = { token, path: '', startedAt: 0, done: true };
  latencyEl.hidden = true;
  latencyEl.removeAttribute('data-state');
  latencyValue.textContent = '';

  resetViews();
  showEmpty();
  renderTabs();
}

/* 点标签切过去；点 × 只关这一条 */
tabsScroll.addEventListener('click', (e) => {
  const closeBtn = e.target.closest('.tab-x');
  if (closeBtn) {
    closeTab(closeBtn.dataset.close);
    return;
  }
  const tabNode = e.target.closest('.tab');
  if (tabNode) activate(tabNode.dataset.path);
});

/* 中键关标签，和浏览器习惯一致 */
tabsScroll.addEventListener('auxclick', (e) => {
  if (e.button !== 1) return;
  const tabNode = e.target.closest('.tab');
  if (!tabNode) return;
  e.preventDefault();
  closeTab(tabNode.dataset.path);
});

tabsScroll.addEventListener('keydown', (e) => {
  if (e.key !== 'Enter' && e.key !== ' ') return;
  const tabNode = e.target.closest('.tab');
  if (!tabNode || e.target.closest('.tab-x')) return;
  e.preventDefault();
  activate(tabNode.dataset.path);
});

/* 标签多了：竖向滚轮也用来横着翻 */
tabsScroll.addEventListener(
  'wheel',
  (e) => {
    if (tabsScroll.scrollWidth <= tabsScroll.clientWidth) return;
    if (Math.abs(e.deltaY) <= Math.abs(e.deltaX)) return;
    e.preventDefault();
    tabsScroll.scrollLeft += e.deltaY;
  },
  { passive: false },
);

tabsScroll.addEventListener('scroll', syncTabsEdge, { passive: true });
window.addEventListener('resize', syncTabsEdge);

/* 记住窗口尺寸（设置里选「记住上次」时后端才采纳；全屏/最大化不记） */
let sizeSaveTimer = 0;
window.addEventListener('resize', () => {
  if (isFullscreen) return;
  clearTimeout(sizeSaveTimer);
  sizeSaveTimer = setTimeout(() => {
    try {
      const r = SettingsService.SaveWindowSize(window.outerWidth, window.outerHeight);
      if (r && typeof r.catch === 'function') r.catch(() => {});
    } catch (e) {
      /* 纯浏览器调试时没有绑定 */
    }
  }, 600);
});

/* ------------------------------------------------------------------ 延迟 */

let measure = { token: 0, path: '', startedAt: 0, done: true };

function showLatency(ms) {
  if (!(ms > 0)) return;
  const state = ms <= 120 ? 'fast' : ms <= 260 ? 'mid' : 'slow';
  latencyValue.textContent = `${Math.round(ms)} ms`;
  latencyEl.dataset.state = state;
  latencyEl.title = '从切换标签到首帧显示';
  latencyEl.hidden = false;
}

function beginMeasure(startedAt, my, path, st) {
  measure = {
    token: my,
    path,
    startedAt: Number(startedAt) || 0,
    done: false,
  };
  latencyEl.hidden = true;
  latencyEl.removeAttribute('data-state');
  latencyValue.textContent = '';

  /* 回到看过的标签，先把上次的读数摆上，等新的一次盖掉 */
  if (st && st.latency > 0) showLatency(st.latency);
}

function finishMeasure(my) {
  if (measure.done || measure.token !== my || !measure.startedAt) return;
  measure.done = true;

  const ms = Math.max(0, Date.now() - measure.startedAt);
  showLatency(ms);

  const st = viewState.get(measure.path);
  if (st) st.latency = ms;

  try {
    const r = ReportLatency(ms, measure.path);
    if (r && typeof r.catch === 'function') r.catch(() => {});
  } catch (e) {
    /* 忽略上报失败 */
  }
}

/* ------------------------------------------------------------------ 加载 */

let token = 0;
let skelTimer = 0;
let skelShownAt = 0;
let skelShape = '';
let current = null;
let textLines = 0;
let nextKind = '';

/* 文本行高随字号变化，行号槽的换算也跟着走 */
let lineH = 20;

const imgCache = new Map();

function preload(url) {
  const hit = imgCache.get(url);
  if (hit) {
    imgCache.delete(url);
    imgCache.set(url, hit);
    return hit;
  }
  const im = new Image();
  const ready = new Promise((resolve, reject) => {
    im.onload = () => {
      const done = im.decode ? im.decode() : Promise.resolve();
      done.then(resolve).catch(() => resolve());
    };
    im.onerror = () => reject(new Error('图片解码失败'));
  });
  im.src = url;
  imgCache.set(url, ready);
  if (imgCache.size > 3) imgCache.delete(imgCache.keys().next().value);
  return ready;
}

function resetViews() {
  for (const view of views) view.hidden = true;
  stage.dataset.view = 'blank';
  skeleton.hidden = true;
  skeleton.classList.remove('is-on');
  hideFind();
  textscroll.scrollTop = 0;
  textscroll.scrollLeft = 0;
  gutterInner.style.transform = 'translateY(0)';
  /* 换文件一律回到“适应窗口” */
  resetZoomState();
  syncZoomUi();
}

async function load(path, st, startedAt) {
  const my = token + 1;
  token = my;

  clearTimeout(skelTimer);
  skelTimer = 0;
  skelShownAt = 0;
  nextKind = '';
  current = null;

  beginMeasure(startedAt, my, path, st);
  resetViews();

  const tab = findTab(path);
  const hintName = (tab && tab.name) || baseName(path);
  updateChrome({ name: hintName, path, size: null, kind: (st && st.kind) || (tab && tab.kind) || '' });

  nextKind = hintedKind(hintName);
  setSkeletonShape(nextKind);
  stage.dataset.view = nextKind === 'text' ? 'text' : 'blank';

  skelTimer = setTimeout(() => {
    if (my !== token) return;
    setSkeletonShape(current && current.kind ? current.kind : nextKind || 'image');
    skeleton.hidden = false;
    requestAnimationFrame(() => {
      if (my === token) skeleton.classList.add('is-on');
    });
    skelShownAt = performance.now();
  }, 150);

  let preview = null;
  let failure = '';
  const tBackend = performance.now();
  try {
    preview = await GetPreview(path);
  } catch (e) {
    failure = String((e && e.message) || e || '读取预览失败');
  }
  if (my !== token) return;
  const trip = Math.round(performance.now() - tBackend);
  /* 只在明显慢的时候往日志里记一笔，正常路径不再多打一次 RPC */
  if (trip > 120) clientLog('debug', `backend slow ${trip}ms kind=${(preview && preview.kind) || 'none'} file=${path}`);

  if (!preview) preview = { error: failure || '读取预览失败' };
  current = preview;
  nextKind = preview.kind || nextKind;
  if (st) st.kind = preview.kind || st.kind;
  if (preview.kind) setTabKind(path, preview.kind);

  if (preview.kind === 'text') setSkeletonShape('text');
  else if (preview.kind === 'image') setSkeletonShape('image');

  if (!preview.error && preview.kind === 'image' && (preview.url || preview.dataUrl)) {
    try {
      await preload(preview.url || preview.dataUrl);
    } catch (e) {
      /* 真正渲染时会显示错误卡 */
    }
    if (my !== token) return;
  }

  if (skelShownAt) {
    /* 骨架已经出现就别急着撤：最多再补 40ms，避免闪一下；
       原来补到 100ms，在 150–250ms 的档位上纯属白等。 */
    const rest = 40 - (performance.now() - skelShownAt);
    if (rest > 0) await wait(rest);
    if (my !== token) return;
  }

  clearTimeout(skelTimer);
  skelTimer = 0;
  skeleton.classList.remove('is-on');
  skeleton.hidden = true;

  render(preview, my, st);
}

/* ------------------------------------------------------------------ 骨架 */

function setSkeletonShape(kind) {
  const shape = kind === 'text' ? 'text' : kind === 'image' ? 'image' : 'plain';
  if (shape === skelShape) return;
  skelShape = shape;
  skeleton.replaceChildren();

  if (shape === 'text') {
    const box = el('div', 'skel-text');
    let seed = hash32((current && current.name) || 'omn');
    const total = 13;
    for (let i = 0; i < total; i += 1) {
      seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
      const bar = el('div', i === 0 ? 'sk sk-head' : 'sk');
      const width = 34 + (seed % (i === total - 1 ? 40 : 58));
      if (i > 0) bar.style.width = `${width}%`;
      box.appendChild(bar);
    }
    skeleton.appendChild(box);
    return;
  }

  if (shape === 'image') {
    const box = el('div', 'skel-image');
    box.appendChild(el('div', 'sk'));
    skeleton.appendChild(box);
    return;
  }

  const box = el('div', 'skel-plain');
  box.appendChild(el('div', 'sk'));
  skeleton.appendChild(box);
}

/* ------------------------------------------------------------------ 标题栏 */

function applyName(fullName) {
  const dot = fullName.lastIndexOf('.');
  const hasExt = dot > 0 && dot < fullName.length - 1 && fullName.length - dot <= 12;
  nameBase.textContent = hasExt ? fullName.slice(0, dot) : fullName;
  nameExt.textContent = hasExt ? fullName.slice(dot) : '';
}

function updateChrome(p) {
  const has = !!p && !!(p.name || p.path);
  const type = has ? typeOf(p) : 'other';
  const t = TYPE[type] || TYPE.other;

  shell.style.setProperty('--op-type', t.color);
  typeUse.setAttribute('href', `#${t.icon}`);

  const title = has ? p.name || '未命名文件' : 'OmniPeek';
  applyName(title);
  nameEl.title = has && p.path ? p.path : title;
  document.title = has ? `${title} · OmniPeek` : 'OmniPeek';

  if (!has) {
    sizeEl.textContent = '';
  } else if (p.kind === 'folder') {
    const total = Number(p.meta && p.meta.total) || (Array.isArray(p.entries) ? p.entries.length : 0);
    sizeEl.textContent = total ? `${total} 项` : '';
  } else {
    sizeEl.textContent = fmtSize(p.size);
  }

  updateMeta(has ? p : null, has ? t : TYPE.other);
}

function updateMeta(p, t) {
  if (!p) {
    metaEl.textContent = '等待预览';
    liveEl.textContent = '按空格预览';
    return;
  }

  const parts = [t.label];
  const isFolder = p.kind === 'folder';
  const ext = isFolder ? '' : extOf(p.name).toUpperCase();
  if (ext) parts.push(ext);
  if (isFolder) {
    const total = Number(p.meta && p.meta.total) || (Array.isArray(p.entries) ? p.entries.length : 0);
    parts.push(`${total} 项`);
  } else if (p.kind === 'image' && p._w && p._h) parts.push(`${p._w} × ${p._h}`);
  else if (p.kind === 'text' && p._lines) parts.push(`${p._lines} 行`);

  const size = fmtSize(p.size);
  if (size && !isFolder) parts.push(size);

  metaEl.textContent = parts.join(' · ');
  liveEl.textContent = `${p.name || '文件'}，${parts.join('，')}`;
}

function reveal(view, name) {
  for (const v of views) v.hidden = v !== view;
  stage.dataset.view = name;
  view.classList.remove('is-in');
  void view.offsetWidth;
  view.classList.add('is-in');
  setKeys(name === 'folder' ? 'folder' : name === 'empty' ? 'none' : 'file');
  syncZoomUi();
}

/* 底部快捷键提示跟着当前视图走 */
const KEY_HINTS = {
  folder:
    '<kbd>↑</kbd><kbd>↓</kbd><span class="key-label">选择</span>' +
    '<span class="key-div" aria-hidden="true"></span>' +
    '<kbd>Enter</kbd><span class="key-label">打开</span>' +
    '<span class="key-div" aria-hidden="true"></span>' +
    '<kbd>Esc</kbd><span class="key-label">关闭</span>',
  file:
    '<kbd>Esc</kbd><span class="key-label">关闭标签</span>' +
    '<span class="key-div" aria-hidden="true"></span>' +
    '<kbd>Ctrl</kbd><kbd>Tab</kbd><span class="key-label">切换</span>',
  none: '<kbd>空格</kbd><span class="key-label">预览</span>',
};

let keysMode = '';

function setKeys(mode) {
  if (mode === keysMode) return;
  keysMode = mode;
  keysEl.innerHTML = KEY_HINTS[mode] || KEY_HINTS.file;
}

/* ------------------------------------------------------------------ 渲染 */

function render(p, my, st) {
  if (p.error) {
    if (/没有选中/.test(p.error) && !tabs.length) {
      showEmpty();
    } else {
      showError(p, my);
    }
    return;
  }

  if (p.kind === 'folder' || p.kind === 'archive') {
    renderFolder(p, my, st);
    return;
  }

  if (p.kind === 'pdf' || p.kind === 'html' || p.kind === 'media' || p.kind === 'model' || p.kind === 'epub' || p.kind === 'docx' || p.kind === 'sheet' || p.kind === 'markdown' || p.kind === 'diagram' || p.kind === 'graphviz' || p.kind === 'lottie') {
    renderEmbed(p, my, st);
    return;
  }

  if (p.kind === 'sqlite') {
    renderSQLite(p, my, st);
    return;
  }

  if (p.kind === 'csv') {
    renderCSV(p, my, st);
    return;
  }

  if (p.kind === 'font') {
    renderFont(p, my, st);
    return;
  }

  if (p.kind === 'image' && (p.dataUrl || p.url)) {
    renderImage(p, my, st);
    return;
  }

  if (p.kind === 'text') {
    /* 0 字节或没有正文的文本文件单独给一个空态，别把提示句伪装成内容 */
    if (blankText(p) || !p.text) {
      showBlankText(p, my);
      return;
    }
    renderText(p, my, st);
    return;
  }

  /* 未知格式：后端给了一段十六进制，用文本视图显示 */
  if (p.kind === 'other' && p.text) {
    renderText(p, my, st);
    return;
  }

  showError({ ...p, error: p.error || '暂不支持预览这种格式' }, my);
}

function showEmpty() {
  updateChrome(null);
  reveal(viewEmpty, 'empty');
}

function showError(p, my) {
  updateChrome(p);

  const reason = String(p.error || '未知原因');
  let title = '这个文件暂时没能预览';
  let advice = '按 Ctrl+O 用默认程序打开，或换一个文件再试。';

  if (/不支持|暂不预览|M0/.test(reason)) {
    title = '暂时还不支持这种格式';
    advice = '先换成图片或文本文件试试，之后会支持更多格式。';
  } else if (/文件夹/.test(reason)) {
    title = '文件夹预览还没做好';
    advice = '先选中文件再按空格，文件夹统计稍后会补上。';
  } else if (/64 MB|超过/.test(reason)) {
    title = '这个文件有点大';
    advice = '按 Ctrl+O 用默认程序打开，预览会快一些。';
  } else if (/解码/.test(reason)) {
    title = '图片没能解码';
    advice = '文件可能已损坏，试试重新导出或换一张图。';
  } else if (/损坏|不完整|不是有效/.test(reason)) {
    title = '文件可能已损坏或不完整';
    advice = '重新下载一份，或用原程序另存一次再试。';
  }

  errTitle.textContent = title;
  errReason.textContent = reason;
  /* 后端原因和标题说的是一件事时，别重复两行 */
  errReason.hidden = /不支持/.test(reason) && /不支持/.test(title);
  errAdvice.textContent = advice;

  clientLog('warn', `preview failed kind=${(p && p.kind) || ''} file=${(p && p.name) || ''} reason=${reason}`);

  reveal(viewError, 'error');
  afterPaint().then(() => finishMeasure(my));
}

/* docx / sheet 页要下载并初始化较大的解析库（docx-preview ~172KB、SheetJS ~328KB），
   第二次打开同类文件时复用同一个 iframe，只发消息让它换文件，省掉重新加载页面和库。

   坑：iframe 只要被移出 DOM 就会重建浏览上下文并重新加载 src——哪怕只是在同一个
   父节点上 appendChild 挪一下位置。之前每次渲染都 append，于是 src 永远停在第一个
   文件上，「先开 A 再开 B」看到的还是 A。复用时只切换 hidden，绝不再 append。 */
const REUSE_KINDS = new Set(['docx', 'sheet']);
const embedReuse = new Map(); // kind -> iframe
const embedReady = new Set(); // kind -> 页面的 message 监听已装好
const embedPending = new Map(); // kind -> 等页面就绪后补发的 omnipk-load
const embedFallback = new Map(); // kind -> 页面迟迟不就绪时整页重载的兜底定时器

/* 窗口收起后过一会儿再放掉复用帧：它们各自常驻一份文档（docx/sheet 各带解析库），
   但短时间连续预览还指望它们秒开，所以先留 30 秒。 */
let embedIdleTimer = 0;

function releaseEmbeds() {
  clearTimeout(embedIdleTimer);
  embedIdleTimer = 0;
  for (const frame of embedReuse.values()) frame.remove();
  embedReuse.clear();
  embedReady.clear();
  embedPending.clear();
  for (const t of embedFallback.values()) clearTimeout(t);
  embedFallback.clear();
  for (const child of Array.from(embedHost.children)) child.remove();
}

function scheduleReleaseEmbeds() {
  clearTimeout(embedIdleTimer);
  embedIdleTimer = setTimeout(releaseEmbeds, 30000);
}

function cancelReleaseEmbeds() {
  clearTimeout(embedIdleTimer);
  embedIdleTimer = 0;
}

/* 保留要复用的 iframe，其余临时节点清掉 */
function pruneEmbed() {
  const keep = new Set(embedReuse.values());
  for (const child of Array.from(embedHost.children)) {
    if (keep.has(child)) {
      child.hidden = true;
      continue;
    }
    child.remove();
  }
}

/* iframe 类预览的页面地址 */
function embedSrc(p) {
  const u = encodeURIComponent(p.url || '');
  const n = encodeURIComponent(p.name || '');
  switch (p.kind) {
    case 'model':
      return `/model.html?url=${u}&name=${n}`;
    case 'docx':
      return `/docx.html?url=${u}&name=${n}`;
    case 'sheet':
      return `/sheet.html?url=${u}&name=${n}`;
    case 'markdown':
      return `/md.html?url=${u}&name=${n}`;
    case 'diagram':
      return `/mermaid.html?url=${u}&name=${n}`;
    case 'graphviz':
      return `/graphviz.html?url=${u}&name=${n}`;
    case 'lottie':
      return `/lottie.html?url=${u}&name=${n}`;
    case 'epub':
      return `/epub.html?url=${u}`;
    case 'pdf':
      return (p.url || '') + '#zoom=page-fit';
    default:
      return p.url || '';
  }
}

/* 内嵌页装好监听后会发 omnipk-ready；先到的加载请求先存着，等它就绪再补发 */
window.addEventListener('message', (e) => {
  const d = e && e.data;
  if (!d || d.type !== 'omnipk-ready') return;
  for (const [kind, frame] of embedReuse) {
    if (frame.contentWindow !== e.source) continue;
    embedReady.add(kind);
    const t = embedFallback.get(kind);
    if (t) {
      clearTimeout(t);
      embedFallback.delete(kind);
    }
    const pend = embedPending.get(kind);
    if (pend && frame.contentWindow) {
      embedPending.delete(kind);
      frame.contentWindow.postMessage(pend, '*');
    }
    return;
  }
});

function requestEmbedLoad(kind, frame, p) {
  const msg = { type: 'omnipk-load', url: p.url || '', name: p.name || '' };
  if (embedReady.has(kind) && frame.contentWindow) {
    frame.contentWindow.postMessage(msg, '*');
    return;
  }
  embedPending.set(kind, msg);
  /* 页面一直不就绪（脚本报错/渲染进程卡住）时退回整页重载，
     宁可多花一次加载时间，也不能一直显示上一个文件 */
  const old = embedFallback.get(kind);
  if (old) clearTimeout(old);
  embedFallback.set(
    kind,
    setTimeout(() => {
      embedFallback.delete(kind);
      if (embedReady.has(kind)) return;
      const f = embedReuse.get(kind);
      const pend = embedPending.get(kind);
      if (!f || !pend) return;
      embedPending.delete(kind);
      f.src = embedSrc({ kind, url: pend.url, name: pend.name });
    }, 3000),
  );
}

function renderEmbed(p, my, st) {
  updateChrome(p);
  pruneEmbed();

  const settle = () => afterPaint().then(() => {
    if (my === token) finishMeasure(my);
  });

  let node;
  const isAudio = p.kind === 'media' && p.meta && p.meta.media === 'audio';

  if (p.kind === 'media') {
    node = document.createElement(isAudio ? 'audio' : 'video');
    node.className = isAudio ? 'embed-audio' : 'embed-video';
    node.controls = true;
    node.autoplay = true;
    node.muted = !isAudio;
    /* 之前漏了 src：视频/音频预览是空白的 */
    node.src = p.url || '';
    node.addEventListener('loadeddata', settle);
  } else if (REUSE_KINDS.has(p.kind)) {
    node = embedReuse.get(p.kind);
    if (!node) {
      node = document.createElement('iframe');
      node.className = 'embed-frame';
      node.src = embedSrc(p);
      node.addEventListener('load', settle);
      embedReuse.set(p.kind, node);
      embedReady.delete(p.kind);
      embedPending.delete(p.kind);
    } else {
      /* 复用：让页面自己换文件，不重载 iframe */
      requestEmbedLoad(p.kind, node, p);
    }
    node.title = p.name || '';
    node.hidden = false;
  } else {
    node = document.createElement('iframe');
    node.className = 'embed-frame';
    /* iframe 的可访问名就是 title，读屏和 Tab 焦点都靠它 */
    node.title = p.name || '';
    node.src = embedSrc(p);
    if (p.kind === 'html') {
      /* 不给 allow-same-origin：预览不可信的本地网页时，它拿不到本应用的 origin 与绑定 */
      node.setAttribute('sandbox', 'allow-scripts allow-forms allow-popups');
    }
    node.addEventListener('load', settle);
  }

  /* 复用的 iframe 已经在 embed-host 里：这里再 append 等于把它挪一次，
     浏览器会重建浏览上下文（重载回旧 src），所以只有新节点才挂 */
  if (node.parentNode !== embedHost) embedHost.appendChild(node);
  reveal(viewEmbed, 'embed');
  setKeys('file');
  settle();
}
function renderImage(p, my, st) {
  updateChrome(p);

  photo.alt = p.name || '图片预览';

  let settled = false;
  const settle = (ok) => {
    if (settled) return;
    settled = true;
    if (my !== token) return;
    if (!ok) {
      showError({ ...p, error: '图片解码失败' }, my);
      return;
    }
    if (photo.naturalWidth) {
      p._w = photo.naturalWidth;
      p._h = photo.naturalHeight;
      /* 视图此刻已可见，立即贴合；看过的标签回到上次的缩放与位置 */
      restoreImageState(st);
      updateMeta(p, TYPE[typeOf(p)] || TYPE.other);
    }
    afterPaint().then(() => {
      if (my !== token) return;
      finishMeasure(my);
    });
  };

  photo.onload = () => settle(true);
  photo.onerror = () => settle(false);
  photo.src = p.url || p.dataUrl;

  reveal(viewImage, 'image');

  if (photo.complete && photo.naturalWidth) settle(true);
}

/* 后端说 0 字节（meta.empty === "1" 或 size 为 0）就是空文件 */
function blankText(p) {
  if (!p || p.kind !== 'text') return false;
  const flag = p.meta && p.meta.empty;
  if (flag === '1' || flag === 1 || flag === true) return true;
  return p.size === 0 || p.size === '0';
}

/* 空文件不是错误：给一个中性的空态，不渲染正文卡片 */
function showBlankText(p, my) {
  updateChrome(p);

  const zero =
    (p.meta && (p.meta.empty === '1' || p.meta.empty === 1)) || p.size === 0 || p.size === '0';
  blankHint.textContent = zero
    ? '这个文件本身是 0 字节，没有内容可显示。'
    : '这个文件没有可显示的文本内容。';

  p._lines = 0;
  textLines = 0;
  gutterInner.textContent = '';

  reveal(viewBlank, 'blank');

  afterPaint().then(() => {
    if (my !== token) return;
    updateMeta(p, TYPE[typeOf(p)] || TYPE.other);
    finishMeasure(my);
  });
}

function renderText(p, my, st) {
  const text = p.text || '';

  if (p.html) code.innerHTML = p.html;
  else code.textContent = text;

  const lines = text ? text.split('\n').length : 0;
  p._lines = lines;
  textLines = lines;

  gutter.hidden = lines < 2;
  if (lines < 2) gutterInner.textContent = '';

  textscroll.scrollTop = 0;
  textscroll.scrollLeft = 0;
  gutterInner.style.transform = 'translateY(0)';

  textPct = st ? clampNum(Number(st.textPct) || 100, TEXT_PCT_MIN, TEXT_PCT_MAX) : 100;
  applyTextZoom();

  updateChrome(p);
  reveal(viewText, 'text');

  afterPaint().then(() => {
    if (my !== token) return;
    if (st && (st.scrollTop > 0 || st.scrollLeft > 0)) {
      textscroll.scrollTop = st.scrollTop;
      textscroll.scrollLeft = st.scrollLeft;
    }
    updateGutter();
    updateMeta(p, TYPE[typeOf(p)] || TYPE.other);
    finishMeasure(my);
  });
}

/* 行号只渲染可视段，避免超长文件产生巨大的合成层 */
function updateGutter() {
  if (gutter.hidden || textLines < 2) {
    gutterInner.textContent = '';
    return;
  }
  const box = gutter.clientHeight || 0;
  const visible = Math.ceil(box / lineH) + 6;
  const first = Math.max(0, Math.floor(textscroll.scrollTop / lineH) - 2);
  const last = Math.min(textLines, first + visible);
  const nums = new Array(last - first);
  for (let i = first; i < last; i += 1) nums[i - first] = i + 1;
  gutterInner.textContent = nums.join('\n');
  gutterInner.style.transform = `translateY(${first * lineH - textscroll.scrollTop}px)`;
}

let gutterRaf = 0;
function scheduleGutter() {
  if (gutterRaf) return;
  gutterRaf = requestAnimationFrame(() => {
    gutterRaf = 0;
    updateGutter();
  });
}

/* ------------------------------------------------------------------ 交互 */

textscroll.addEventListener('scroll', scheduleGutter, { passive: true });

if (typeof ResizeObserver === 'function') {
  new ResizeObserver(scheduleGutter).observe(textscroll);

  /* 窗口尺寸变了：适应模式重新贴合，手动模式只收一下平移 */
  new ResizeObserver(() => {
    if (viewKind() !== 'image') return;
    relayoutImage();
  }).observe(imgview);
}

/* --- 键盘 --- */

/* ------------------------------------------------------------------ 查找 */

const findbar = document.getElementById('findbar');
const findInput = document.getElementById('find-input');
const findCount = document.getElementById('find-count');
const findPrevBtn = document.getElementById('find-prev');
const findNextBtn = document.getElementById('find-next');
const findCloseBtn = document.getElementById('find-close');

let findRanges = [];
let findIndex = -1;

/* 文本高亮用 CSS Custom Highlight API（WebView2 支持）；没有就只做计数和跳转 */
function findHighlightSupported() {
  return typeof CSS !== 'undefined' && !!CSS.highlights && typeof Highlight === 'function';
}

function clearFindHighlights() {
  if (findHighlightSupported()) {
    CSS.highlights.delete('omnipk-find');
    CSS.highlights.delete('omnipk-find-current');
  }
}

function hideFind() {
  if (!findbar) return;
  findbar.hidden = true;
  findRanges = [];
  findIndex = -1;
  clearFindHighlights();
}

function collectFindRanges(q) {
  const ranges = [];
  const needle = String(q || '').toLowerCase();
  if (!needle) return ranges;

  const walker = document.createTreeWalker(code, NodeFilter.SHOW_TEXT);
  let node;
  while ((node = walker.nextNode())) {
    const text = node.nodeValue || '';
    const lower = text.toLowerCase();
    let from = 0;
    for (;;) {
      const at = lower.indexOf(needle, from);
      if (at < 0) break;
      const r = document.createRange();
      r.setStart(node, at);
      r.setEnd(node, at + needle.length);
      ranges.push(r);
      from = at + needle.length;
      /* 上限：几十万字符的日志也不至于把界面卡死 */
      if (ranges.length >= 5000) return ranges;
    }
  }
  return ranges;
}

function paintFind() {
  clearFindHighlights();
  if (findbar) findbar.classList.toggle('is-none', findRanges.length === 0);
  if (!findRanges.length) {
    if (findCount) findCount.textContent = '0/0';
    return;
  }
  if (findHighlightSupported()) {
    const all = new Highlight();
    findRanges.forEach((r) => all.add(r));
    CSS.highlights.set('omnipk-find', all);
    const cur = new Highlight();
    cur.add(findRanges[findIndex]);
    CSS.highlights.set('omnipk-find-current', cur);
  }
  if (findCount) findCount.textContent = `${findIndex + 1}/${findRanges.length}`;

  /* 让当前匹配保持在视野中间附近 */
  const rect = findRanges[findIndex].getBoundingClientRect();
  const box = textscroll.getBoundingClientRect();
  if (rect.top < box.top + 12 || rect.bottom > box.bottom - 12) {
    textscroll.scrollTop += rect.top - box.top - box.height / 3;
  }
}

function runFind(q) {
  findRanges = collectFindRanges(q);
  findIndex = findRanges.length ? 0 : -1;
  paintFind();
}

function stepFind(delta) {
  if (!findRanges.length) return;
  findIndex = (findIndex + delta + findRanges.length) % findRanges.length;
  paintFind();
}

function openFind() {
  if (!findbar || viewKind() !== 'text') return;
  findbar.hidden = false;
  findInput.focus();
  findInput.select();
  if (findInput.value) runFind(findInput.value);
}

if (findInput) {
  findInput.addEventListener('input', () => runFind(findInput.value));
  findInput.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') {
      e.preventDefault();
      stepFind(e.shiftKey ? -1 : 1);
    } else if (e.key === 'Escape') {
      e.preventDefault();
      hideFind();
    }
  });
}
if (findPrevBtn) findPrevBtn.addEventListener('click', () => stepFind(-1));
if (findNextBtn) findNextBtn.addEventListener('click', () => stepFind(1));
if (findCloseBtn) findCloseBtn.addEventListener('click', () => hideFind());

window.addEventListener('keydown', (e) => {
  const ctrl = e.ctrlKey || e.metaKey;

  /* 查找条里的输入框标了 data-nokeys：不触发全局快捷键（F11 仍可用） */
  const inFind = e.target && e.target.closest && e.target.closest('[data-nokeys]');
  if (inFind && e.key !== 'F11') {
    if (e.key === 'Escape') {
      e.preventDefault();
      hideFind();
    }
    return;
  }

  /* 窗口聚焦时 F11 也当全屏开关（全局钩子被占用时还有这一层） */
  if (e.key === 'F11') {
    e.preventDefault();
    toggleFullscreen();
    return;
  }

  /* 文件夹列表：↑↓ 选行，回车打开 */
  if (stage.dataset.view === 'folder' && !ctrl && !e.altKey) {
    const target = e.target;
    const busy = target && target.closest && (target.closest('.tabbar') || target.closest('button'));
    if (!busy && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
      e.preventDefault();
      moveFolderSel(e.key === 'ArrowDown' ? 1 : -1);
      return;
    }
    if (!busy && e.key === 'Enter') {
      e.preventDefault();
      openEntry(folderSel);
      return;
    }
  }

  if (e.key === 'Escape') {
    e.preventDefault();
    /* 查找条开着时，Esc 先关它 */
    if (findbar && !findbar.hidden) {
      hideFind();
      return;
    }
    /* 全屏时 Esc 先退全屏，再按一次才关标签 */
    if (isFullscreen) {
      toggleFullscreen();
      return;
    }
    closeCurrentTab();
    return;
  }

  /* Ctrl+F：文本视图里查找 */
  if (ctrl && !e.altKey && (e.key === 'f' || e.key === 'F')) {
    if (viewKind() === 'text') {
      e.preventDefault();
      openFind();
    }
    return;
  }

  /* Ctrl+W 与标题栏的 × 一致：只关当前标签 */
  if (ctrl && !e.altKey && (e.key === 'w' || e.key === 'W')) {
    e.preventDefault();
    closeCurrentTab();
    return;
  }

  if (ctrl && e.key === 'Tab') {
    e.preventDefault();
    cycleTab(e.shiftKey ? -1 : 1);
  }
});

/* --- 缩放控件 --- */

zoomOut.addEventListener('click', () => zoomStep(-1));
zoomIn.addEventListener('click', () => zoomStep(1));
zoomPct.addEventListener('click', zoomActualAction);
zoomFit.addEventListener('click', zoomFitAction);

/* --- 图片：拖拽平移 + 双击 --- */

imgview.addEventListener('pointerdown', (e) => {
  if (e.button !== 0 || viewKind() !== 'image' || !canPan()) return;
  dragState = { id: e.pointerId, x: e.clientX, y: e.clientY, px: panX, py: panY };
  imgview.classList.add('is-dragging');
  try {
    imgview.setPointerCapture(e.pointerId);
  } catch (err) {
    /* 忽略 */
  }
  e.preventDefault();
});

imgview.addEventListener('pointermove', (e) => {
  const r = imgview.getBoundingClientRect();
  pointerX = e.clientX - r.left;
  pointerY = e.clientY - r.top;
  pointerKnown = true;

  if (!dragState || e.pointerId !== dragState.id) return;
  panX = dragState.px + (e.clientX - dragState.x);
  panY = dragState.py + (e.clientY - dragState.y);
  clampPan();
  /* .is-dragging 已关掉过渡，这里不再强制重排 */
  paintImage(false);
});

function endPan(e) {
  if (!dragState) return;
  dragState = null;
  imgview.classList.remove('is-dragging');
  if (e && e.pointerId != null) {
    try {
      imgview.releasePointerCapture(e.pointerId);
    } catch (err) {
      /* 忽略 */
    }
  }
}

imgview.addEventListener('pointerup', endPan);
imgview.addEventListener('pointercancel', endPan);

/* 双击：适应窗口 ↔ 100% */
imgview.addEventListener('dblclick', (e) => {
  if (viewKind() !== 'image' || !photo.naturalWidth) return;
  e.preventDefault();
  if (Math.abs(imgScale - imgFit) < 0.005) actualImage();
  else fitImage();
});

/* 滚轮缩放图片，光标下的点不动 */
imgview.addEventListener(
  'wheel',
  (e) => {
    if (viewKind() !== 'image') return;
    e.preventDefault();
    const r = imgview.getBoundingClientRect();
    const dir = e.deltaY < 0 ? 1 : -1;
    zoomImageStep(dir, { x: e.clientX - r.left, y: e.clientY - r.top });
  },
  { passive: false },
);

/* 文本：Ctrl+滚轮调字号，普通滚轮还是滚动 */
textscroll.addEventListener(
  'wheel',
  (e) => {
    if (!e.ctrlKey || viewKind() !== 'text') return;
    e.preventDefault();
    textStep(e.deltaY < 0 ? 1 : -1);
  },
  { passive: false },
);

/* ------------------------------------------------------------------ 事件 */

function onToggle(payload) {
  const path = typeof payload === 'string' ? payload : payload && payload.path ? String(payload.path) : '';
  if (!path) return;
  /* 窗口本来就开着：同一个 path 再来一次 = 收起这个标签，否则开新标签 */
  if (findTab(path)) closeTab(path);
  else addTab(path);
}

/* 窗口从隐藏态打开：后端用 open 事件，保证同名文件不会被误判成「再按一次收起」 */
function onOpen(payload) {
  const path = typeof payload === 'string' ? payload : payload && payload.path ? String(payload.path) : '';
  if (!path) return;
  if (findTab(path)) activate(path);
  else addTab(path);
}

try {
  Events.On('toggle', (event) => onToggle(event && event.data));
  Events.On('open', (event) => onOpen(event && event.data));
  Events.On('escape', () => closeCurrentTab());
  Events.On('theme', (event) => applyTheme(event && event.data, true));
  /* 全局钩子拦下的 Ctrl+滚轮：窗口没焦点也能缩放图片 / 文本 */
  Events.On('zoom', (event) => {
    const d = Number(event && event.data);
    if (!d) return;
    zoomStep(d > 0 ? 1 : -1);
  });
  /* 真正的全屏状态以这里为准：全局钩子、按钮、F11 最后都汇到这一个事件 */
  Events.On('fullscreen', (event) => applyFullscreen(readFullscreenFlag(event && event.data)));
} catch (e) {
  /* 不在 Wails 里跑（纯浏览器调试）时没有事件 */
}

try {
  /* 窗口被藏起来（空格、Esc 或关掉最后一个标签）时清空标签，
     下次按空格重新开，不会出现“同文件一来就关掉”的别扭情况 */
  let windowShown = false;

  Events.On('windows:WindowShow', () => {
    windowShown = true;
    cancelReleaseEmbeds();
  });

  Events.On('windows:WindowHide', () => {
    /* 首次创建时窗口就是隐藏的，那种通知不算“用户收起” */
    const wasShown = windowShown;
    windowShown = false;
    if (wasShown && tabs.length) clearTabs();
    /* 复用帧不立刻扔（连续预览还要秒开），空闲一会儿再放内存 */
    scheduleReleaseEmbeds();
  });
} catch (e) {
  /* 忽略 */
}

/* ------------------------------------------------------------------ 日志 */

/* 前端异常以前只停在 UI 上看不到：统一写进后端日志文件（OmniPeek/logs/omnipeek.log） */
function clientLog(level, msg) {
  try {
    const r = LogClient(level, msg);
    if (r && typeof r.catch === 'function') r.catch(() => {});
  } catch (e) {
    /* 不在 Wails 里跑时忽略 */
  }
}

window.addEventListener('error', (e) => {
  const where = e && e.filename ? ` @${e.filename}:${e.lineno}` : '';
  clientLog('error', `window.onerror: ${(e && e.message) || 'unknown'}${where}`);
});

window.addEventListener('unhandledrejection', (e) => {
  const r = e && e.reason;
  clientLog('error', `unhandledrejection: ${(r && (r.stack || r.message)) || String(r)}`);
});

/* 调试：?path= 直接开一个标签 */
function bootstrap() {
  let debugPath = '';
  try {
    debugPath = new URLSearchParams(window.location.search).get('path') || '';
  } catch (e) {
    debugPath = '';
  }

  clientLog('info', `ui ready kind=${viewKind()} dpr=${window.devicePixelRatio}`);

  if (debugPath) {
    addTab(debugPath);
    return;
  }

  showEmpty();
  renderTabs();
}

bootstrap();
