/* 纯函数/小工具：不碰全局状态，主窗口和辅助页都可以用。 */

export const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
export const nextFrame = () => new Promise((resolve) => requestAnimationFrame(resolve));

/* 等两帧 = 等浏览器真的把这一帧画出来（首帧计时用） */
export const afterPaint = async () => {
  await nextFrame();
  await nextFrame();
};

export function el(tag, cls) {
  const node = document.createElement(tag);
  if (cls) node.className = cls;
  return node;
}

export function fmtSize(n) {
  if (typeof n !== 'number' || !isFinite(n) || n < 0) return '';
  if (n === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let i = 0;
  let v = n;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i += 1;
  }
  const text = i === 0 || v >= 100 ? String(Math.round(v)) : v.toFixed(1).replace(/\.0$/, '');
  return `${text} ${units[i]}`;
}

/* 列表里的修改时间：今天给时分，今年给月日，跨年给完整日期 */
export function fmtDate(stamp) {
  const raw = Number(stamp);
  if (!raw || raw <= 0 || !isFinite(raw)) return '';
  const d = new Date(raw > 1e12 ? raw : raw * 1000);
  if (isNaN(d.getTime())) return '';

  const now = new Date();
  const pad = (v) => String(v).padStart(2, '0');

  if (d.toDateString() === now.toDateString()) {
    return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }
  if (d.getFullYear() === now.getFullYear()) {
    return `${d.getMonth() + 1}月${d.getDate()}日`;
  }
  return `${d.getFullYear()}/${d.getMonth() + 1}/${d.getDate()}`;
}

/* 骨架条宽度之类只要一个稳定的伪随机数，不要求密码学强度 */
export function hash32(s) {
  let h = 2166136261;
  for (let i = 0; i < s.length; i += 1) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

export const clampNum = (v, lo, hi) => Math.min(hi, Math.max(lo, v));
export const clampInt = (v, lo, hi) => Math.round(clampNum(v, lo, hi));
