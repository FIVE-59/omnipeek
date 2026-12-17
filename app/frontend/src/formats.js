/* 格式 → 类型/图标/颜色的唯一来源。
   主窗口和标签栏都从这里取，新增格式只需要在下面 reg(...) 里加后缀。 */

export const TYPE = {
  image: { color: '#FF9500', icon: 'i-image', label: '图片' },
  text: { color: '#34C759', icon: 'i-text', label: '文本' },
  doc: { color: '#007AFF', icon: 'i-doc', label: '文档' },
  sheet: { color: '#30B0C7', icon: 'i-grid', label: '表格' },
  media: { color: '#AF52DE', icon: 'i-media', label: '媒体' },
  archive: { color: '#A2845E', icon: 'i-box', label: '压缩包' },
  font: { color: '#FF2D55', icon: 'i-font', label: '字体' },
  folder: { color: '#32ADE6', icon: 'i-folder', label: '文件夹' },
  model: { color: '#5856D6', icon: 'i-box', label: '3D 模型' },
  other: { color: '#8E8E93', icon: 'i-file', label: '文件' },
};

export const EXT_TYPE = {};

function reg(type, exts) {
  for (const ext of exts) EXT_TYPE[ext] = type;
}

reg('image', ['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp', 'ico', 'svg', 'svgz', 'avif', 'heic', 'tif', 'tiff']);
reg('doc', ['pdf', 'ofd', 'doc', 'docx', 'rtf', 'epub', 'ppt', 'pptx']);
reg('sheet', ['csv', 'tsv', 'xls', 'xlsx', 'db', 'sqlite', 'sqlite3']);
reg('media', ['mp4', 'mkv', 'mov', 'avi', 'webm', 'mp3', 'flac', 'wav', 'm4a', 'ogg', 'opus']);
reg('archive', ['zip', '7z', 'rar', 'tar', 'gz', 'bz2', 'xz', 'zst', 'tgz', 'iso', 'cab', 'lzh', 'lha', 'cpio', 'xar', 'lz4', 'wim', 'apk', 'jar', 'war', 'ear', 'nupkg', 'snupkg', 'vsix', 'whl', 'egg', 'cbz', 'cbr', 'cb7', 'cbt', 'deb', 'xpi', 'lzma', 'gzip']);
reg('font', ['ttf', 'otf', 'woff', 'woff2', 'ttc']);
reg('text', [
  'txt', 'log', 'ini', 'cfg', 'md', 'markdown', 'json', 'xml', 'yaml', 'yml',
  'go', 'py', 'js', 'ts', 'java', 'c', 'h', 'cpp', 'hpp', 'cs', 'rs', 'php',
  'rb', 'kt', 'swift', 'sql', 'sh', 'ps1', 'bat', 'cmd', 'css', 'scss', 'less',
  'html', 'htm',
]);

export function extOf(name) {
  const s = String(name || '');
  const i = s.lastIndexOf('.');
  if (i <= 0 || i === s.length - 1) return '';
  return s.slice(i + 1).toLowerCase();
}

export function baseName(path) {
  const s = String(path || '');
  const parts = s.split(/[\\/]/);
  return parts[parts.length - 1] || s;
}

/* 后端 kind 枚举 -> 标题栏用的类型 */
const KIND_TYPE = {
  folder: 'folder',
  image: 'image',
  pdf: 'doc',
  media: 'media',
  html: 'doc',
  video: 'media',
  audio: 'media',
  doc: 'doc',
  archive: 'archive',
  sqlite: 'sheet',
  font: 'font',
  model: 'model',
  epub: 'doc',
  docx: 'doc',
  sheet: 'sheet',
  csv: 'sheet',
  markdown: 'text',
  diagram: 'doc',
  graphviz: 'doc',
  lottie: 'image',
  text: 'text',
  other: 'other',
};

export function typeOf(p) {
  if (p && KIND_TYPE[p.kind]) return KIND_TYPE[p.kind];
  const mapped = EXT_TYPE[extOf(p && p.name)];
  if (mapped) return mapped;
  if (p && p.kind === 'image') return 'image';
  if (p && p.kind === 'text') return 'text';
  return 'other';
}

/* 列表每行的小图标：kind 与颜色一一对应 */
const ENTRY_STYLE = {
  folder: { color: '#32ADE6', icon: 'i-folder' },
  image: { color: '#FF9500', icon: 'i-image' },
  video: { color: '#AF52DE', icon: 'i-video' },
  audio: { color: '#FF2D55', icon: 'i-audio' },
  doc: { color: '#007AFF', icon: 'i-doc' },
  archive: { color: '#A2845E', icon: 'i-box' },
  model: { color: '#5856D6', icon: 'i-box' },
  text: { color: '#34C759', icon: 'i-text' },
  other: { color: '#8E8E93', icon: 'i-file' },
};

export function entryStyle(entry) {
  const kind = String((entry && entry.kind) || '');
  if (ENTRY_STYLE[kind]) return ENTRY_STYLE[kind];

  /* 后端没给 kind 时按扩展名兜底 */
  const byExt = EXT_TYPE[extOf(entry && entry.name)];
  if (byExt === 'image') return ENTRY_STYLE.image;
  if (byExt === 'text') return ENTRY_STYLE.text;
  if (byExt === 'doc' || byExt === 'sheet') return ENTRY_STYLE.doc;
  if (byExt === 'media') return ENTRY_STYLE.video;
  if (byExt === 'archive') return ENTRY_STYLE.archive;
  return ENTRY_STYLE.other;
}

/* 标签上的小图标：后端 kind 直接对应标题栏那套符号，没有 kind 就画张纸 */
const TAB_KIND = {
  folder: { icon: 'i-folder', color: '#32ADE6' },
  image: { icon: 'i-image', color: '#FF9500' },
  video: { icon: 'i-video', color: '#AF52DE' },
  audio: { icon: 'i-audio', color: '#FF2D55' },
  doc: { icon: 'i-doc', color: '#007AFF' },
  archive: { icon: 'i-box', color: '#A2845E' },
  text: { icon: 'i-text', color: '#34C759' },
  other: { icon: 'i-file', color: '#8E8E93' },
};

export function tabStyle(kind) {
  return TAB_KIND[String(kind || '')] || TAB_KIND.other;
}

/* 依据扩展名猜个骨架形状，避免加载时界面空着 */
export function hintedKind(name) {
  const hinted = EXT_TYPE[extOf(name)] || '';
  if (hinted === 'text' || hinted === 'sheet') return 'text';
  if (hinted === 'image') return 'image';
  return 'other';
}
