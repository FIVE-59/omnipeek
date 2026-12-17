// 托盘菜单窗：E 苹果风菜单的动作逻辑。
// 左键托盘由 Wails AttachWindow 定位显示；主题跟随在 traymenu.html 的内联脚本里。
// 这里只负责菜单项动作、失焦/Esc 收起。
import { PreviewService, SettingsService } from "../bindings/OmniPeek/internal/appcore/index.js";

const el = (id) => document.getElementById(id);

// 把「暂停/恢复」状态刷到文案和状态条
async function refreshPause() {
  let paused = false;
  try {
    paused = await PreviewService.IsPreviewPaused();
  } catch {
    return; // bindings 不可用（浏览器里直接打开时）保持默认文案
  }
  el("pause-text").textContent = paused ? "恢复空格预览" : "暂停空格预览";
  el("pause-icon").innerHTML = paused
    ? '<svg><use href="#i-play"/></svg>'
    : '<svg><use href="#i-pause"/></svg>';
  el("status-text").textContent = paused ? "已暂停 · 空格不响应" : "空格预览 · 运行中";
  el("dot").style.background = paused ? "#ff9f0a" : "#30d158";
}
refreshPause();

// 菜单头显示版本号：截图一眼可辨跑的是哪个包，排查「新包没生效」不用再猜
(async () => {
  try {
    el("ver").textContent = "v" + (await SettingsService.Version());
  } catch {
    /* bindings 不可用（浏览器里直接打开时）保持空 */
  }
})();

// 点完动作统一收起菜单窗
async function act(fn) {
  try {
    await fn();
  } catch (e) {
    console.error("traymenu action:", e);
  }
  try {
    await PreviewService.HideTrayMenu();
  } catch {
    /* 忽略 */
  }
}

el("m-settings").addEventListener("click", () =>
  act(() => PreviewService.TrayOpenSettings()),
);
el("m-formats").addEventListener("click", () =>
  act(() => PreviewService.TrayOpenFormats()),
);
el("m-pause").addEventListener("click", () =>
  act(() => PreviewService.TogglePreviewPaused()),
);
el("m-quit").addEventListener("click", () => act(() => PreviewService.TrayQuit()));

// 点到菜单外（窗口失焦）自动收起，行为对齐系统弹窗。
// 延迟复核：窗口刚弹出时可能收到一次瞬时 blur（焦点被托盘点击短暂抢走），
// 立即隐藏会造成「闪退」；180ms 后仍未夺回焦点才真正收起。
let blurTimer = null;
window.addEventListener("blur", () => {
  clearTimeout(blurTimer);
  blurTimer = setTimeout(() => {
    if (!document.hasFocus()) {
      PreviewService.HideTrayMenu().catch(() => {});
    }
  }, 180);
});
// Esc 收起
window.addEventListener("keydown", (e) => {
  if (e.key === "Escape") {
    PreviewService.HideTrayMenu().catch(() => {});
  }
});
