import "./settings.css";
import { PreviewService, SettingsService } from "../bindings/OmniPeek/internal/appcore/index.js";
import { Events, Window } from "@wailsio/runtime";

const THEME_KEY = "omnipk-theme";

const autostartEl = document.getElementById("autostart");
const themeEl = document.getElementById("theme");
const quitEl = document.getElementById("quit");
const closeEl = document.getElementById("close");
const doneEl = document.getElementById("done");
const hintEl = document.getElementById("hint");

const officePwEl = document.getElementById("office-pw");
const officePwSaveEl = document.getElementById("office-pw-save");
const officePwClearEl = document.getElementById("office-pw-clear");
const officePwStateEl = document.getElementById("office-pw-state");

const logPathEl = document.getElementById("log-path");
const logOpenEl = document.getElementById("log-open");
const logCopyEl = document.getElementById("log-copy");
let logPathValue = "";

/* 新增：行为 / 隐私与日志 / 缓存 / 关于 */
const triggerEl = document.getElementById("trigger");
const winsizeEl = document.getElementById("winsize");
const topmostEl = document.getElementById("topmost");
const keepOutsideEl = document.getElementById("keep-outside");
const warmupEl = document.getElementById("warmup");
const logLevelEl = document.getElementById("loglevel");
const logFullPathsEl = document.getElementById("log-fullpaths");
const cacheSizeEl = document.getElementById("cache-size");
const cacheClearEl = document.getElementById("cache-clear");
const cacheDaysEl = document.getElementById("cache-days");
const aboutVersionEl = document.getElementById("about-version");
const aboutRepoEl = document.getElementById("about-repo");
const aboutLicenseEl = document.getElementById("about-license");
const resetEl = document.getElementById("reset");
const updateBtnEl = document.getElementById("update-btn");
const updateSubEl = document.getElementById("update-sub");

/* 检查更新状态机：idle → found → downloading → ready；error 回 idle */
let updateState = "idle";

function setUpdateIdle(sub) {
    updateState = "idle";
    if (updateBtnEl) {
        updateBtnEl.disabled = false;
        updateBtnEl.classList.remove("primary");
        updateBtnEl.textContent = "检查更新";
    }
    if (updateSubEl) updateSubEl.textContent = sub;
}

function bindUpdate() {
    if (!updateBtnEl) return;
    updateBtnEl.addEventListener("click", async () => {
        if (updateState === "checking" || updateState === "downloading") return;
        // 已下载就绪：点按钮 = 拉起安装器（退出并覆盖升级）
        if (updateState === "ready") {
            updateBtnEl.disabled = true;
            try {
                await SettingsService.RunUpdateInstaller();
            } catch (e) {
                updateBtnEl.disabled = false;
                hint("启动安装失败");
            }
            return;
        }
        if (updateState === "found") {
            updateState = "downloading";
            updateBtnEl.disabled = true;
            updateBtnEl.textContent = "下载中…";
            try {
                await SettingsService.InstallUpdate();
            } catch (e) {
                setUpdateIdle("下载失败，请稍后再试");
            }
            return;
        }
        // idle：检查更新
        updateState = "checking";
        updateBtnEl.disabled = true;
        updateBtnEl.textContent = "检查中…";
        try {
            const r = await SettingsService.CheckUpdate();
            if (r && r.error) {
                setUpdateIdle("检查失败：" + r.error);
                return;
            }
            if (r && r.hasUpdate) {
                updateState = "found";
                updateBtnEl.disabled = false;
                updateBtnEl.textContent = "下载并升级";
                updateSubEl.textContent =
                    `发现新版本 v${r.version}` + (r.notes ? `：${r.notes}` : "，下载后直接覆盖安装");
            } else {
                setUpdateIdle(`已是最新版本${r && r.version ? `（线上 v${r.version}）` : ""}`);
            }
        } catch (e) {
            setUpdateIdle("检查失败，请稍后再试");
        }
    });
}

/* 后端下载过程事件：进度 / 就绪 / 失败 */
function listenUpdateEvents() {
    if (!updateBtnEl) return;
    Events.On("update:progress", (event) => {
        if (updateState !== "downloading") return;
        const pct = (event && event.data) || 0;
        updateBtnEl.textContent = `下载中 ${pct}%`;
    });
    Events.On("update:ready", () => {
        updateState = "ready";
        updateBtnEl.disabled = false;
        updateBtnEl.classList.add("primary");
        updateBtnEl.textContent = "立即安装";
        if (updateSubEl) updateSubEl.textContent = "下载完成，点击立即安装（会退出当前实例并自动升级）";
    });
    Events.On("update:error", (event) => {
        setUpdateIdle("下载失败：" + ((event && event.data) || "请稍后再试"));
    });
}

/* 分段控件（主题/触发方式/窗口尺寸/日志级别/缓存天数共用一套） */
function paintSeg(el, value) {
    if (!el) return;
    for (const b of el.querySelectorAll("button[data-v]")) {
        const on = b.dataset.v === value;
        b.classList.toggle("on", on);
        b.setAttribute("aria-pressed", String(on));
    }
}

function bindSeg(el, fn) {
    if (!el) return;
    el.addEventListener("click", (e) => {
        const btn = e.target.closest("button[data-v]");
        if (!btn) return;
        paintSeg(el, btn.dataset.v);
        Promise.resolve(fn(btn.dataset.v)).catch(() => hint("保存失败"));
    });
}

function fmtBytes(n) {
    if (!n) return "0 B";
    const units = ["B", "KB", "MB", "GB"];
    let v = n;
    let i = 0;
    while (v >= 1024 && i < units.length - 1) {
        v /= 1024;
        i += 1;
    }
    return (i === 0 || v >= 100 ? Math.round(v) : v.toFixed(1)) + " " + units[i];
}

function paintCacheInfo(info) {
    if (!cacheSizeEl) return;
    const files = (info && info.files) || 0;
    const total = (info && info.total) || 0;
    cacheSizeEl.textContent = files > 0 ? `${fmtBytes(total)} · ${files} 个文件` : "暂无缓存";
    if (cacheClearEl) cacheClearEl.disabled = files === 0;
}

async function loadCacheStats() {
    try {
        paintCacheInfo(await SettingsService.CacheStats());
    } catch (e) {
        /* 旧绑定里没有 CacheStats 时忽略 */
    }
}

/* 行为 / 隐私与日志 / 关于 的当前值回填 */
function paintOptions(s) {
    paintSeg(triggerEl, s.trigger || "hover");
    paintSeg(winsizeEl, s.windowSize || "remember");
    paintSeg(logLevelEl, s.logLevel || "info");
    if (topmostEl) topmostEl.checked = s.topmost !== false;
    if (keepOutsideEl) keepOutsideEl.checked = !s.keepOpenOutside;
    if (warmupEl) warmupEl.checked = s.warmup !== false;
    if (logFullPathsEl) logFullPathsEl.checked = !!s.logFullPaths;
    paintSeg(cacheDaysEl, s.cacheNever ? "never" : String(s.cacheDays || 30));
    if (aboutVersionEl) aboutVersionEl.textContent = `OmniPeek ${s.version || ""}`.trim();
}

function bindOptions() {
    bindSeg(triggerEl, (v) => SettingsService.SetTrigger(v));
    bindSeg(winsizeEl, (v) => SettingsService.SetWindowSize(v));
    bindSeg(logLevelEl, (v) => SettingsService.SetLogLevel(v));
    bindSeg(cacheDaysEl, (v) =>
        SettingsService.SetCachePolicy(v === "never" ? 30 : Number(v), v === "never"),
    );

    if (topmostEl) {
        topmostEl.addEventListener("change", () => {
            SettingsService.SetTopmost(topmostEl.checked).catch(() => hint("保存失败"));
        });
    }
    if (keepOutsideEl) {
        keepOutsideEl.addEventListener("change", () => {
            // 开关「点击窗口外收起」= 后端 KeepOpenOutside 取反
            SettingsService.SetKeepOpenOutside(!keepOutsideEl.checked).catch(() => hint("保存失败"));
        });
    }
    if (warmupEl) {
        warmupEl.addEventListener("change", () => {
            SettingsService.SetWarmup(warmupEl.checked)
                .then(() => hint(warmupEl.checked ? "已开启预热（下次启动生效）" : "已关闭预热（下次启动生效）"))
                .catch(() => hint("保存失败"));
        });
    }
    if (logFullPathsEl) {
        logFullPathsEl.addEventListener("change", () => {
            SettingsService.SetLogFullPaths(logFullPathsEl.checked).catch(() => hint("保存失败"));
        });
    }
    if (cacheClearEl) {
        cacheClearEl.addEventListener("click", () => {
            SettingsService.ClearCaches()
                .then((info) => {
                    paintCacheInfo(info);
                    hint("缓存已清理");
                })
                .catch(() => hint("清理失败"));
        });
    }
    if (aboutRepoEl) {
        aboutRepoEl.addEventListener("click", () => SettingsService.OpenProjectPage().catch(() => {}));
    }
    if (aboutLicenseEl) {
        aboutLicenseEl.addEventListener("click", () => SettingsService.OpenLicensePage().catch(() => {}));
    }
    if (resetEl) {
        resetEl.addEventListener("click", () => {
            if (!window.confirm("恢复默认设置？Office 密码会保留。")) return;
            SettingsService.Reset()
                .then(async () => {
                    hint("已恢复默认设置");
                    init();
                })
                .catch(() => hint("恢复失败"));
        });
    }
}

/* 日志路径来自后端；「打开目录」不依赖路径文本，先放开，路径拿到后再启用复制 */
async function loadLogPath() {
    if (!logPathEl || !logOpenEl || !logCopyEl) return;
    logOpenEl.disabled = false;
    try {
        const p = await PreviewService.LogPath();
        if (!p) return;
        logPathValue = p;
        logPathEl.textContent = p;
        logPathEl.title = p;
        logCopyEl.disabled = false;
    } catch (e) {
        /* 旧绑定里没有 LogPath 时，按钮保持可用状态由后端兜底 */
    }
}

if (logOpenEl) {
    logOpenEl.addEventListener("click", () => {
        try {
            PreviewService.OpenLogFolder()
                .then(() => hint("已打开日志目录"))
                .catch((e) => hint("打开日志目录失败：" + String((e && e.message) || e)));
        } catch (e) {
            hint("打开日志目录失败");
        }
    });
}

if (logCopyEl) {
    logCopyEl.addEventListener("click", async () => {
        if (!logPathValue) return;
        try {
            await navigator.clipboard.writeText(logPathValue);
            hint("已复制日志路径");
        } catch (e) {
            hint("复制失败，可以手动选中路径");
        }
    });
}

function paintPassword(set) {
    officePwEl.placeholder = set ? "已设置（输入新密码可替换）" : "未设置";
    officePwStateEl.textContent = set ? "已设置" : "";
}

function hint(text) {
    hintEl.textContent = text || "";
    if (text) {
        clearTimeout(hint.timer);
        hint.timer = setTimeout(() => (hintEl.textContent = ""), 1800);
    }
}

function resolved(theme) {
    if (theme === "dark" || theme === "light") return theme;
    return matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function applyTheme(theme) {
    document.documentElement.dataset.theme = resolved(theme);
    localStorage.setItem(THEME_KEY, theme);
}

function paintTheme(theme) {
    for (const b of themeEl.querySelectorAll("button")) {
        const on = b.dataset.v === theme;
        b.classList.toggle("on", on);
        b.setAttribute("aria-pressed", String(on));
    }
}

async function init() {
    let s = { autostart: false, theme: "system" };
    try {
        s = await SettingsService.Get();
    } catch (e) {
        hint("读取设置失败");
    }
    autostartEl.checked = !!s.autostart;
    const theme = s.theme || "system";
    paintTheme(theme);
    applyTheme(theme);

    paintPassword(!!s.officePasswordSet);
    paintOptions(s);
    loadLogPath();
    loadCacheStats();

    try {
        const v = await SettingsService.Version();
        const sub = document.getElementById("app-sub");
        if (v && sub) sub.textContent = `空格快速预览 · v${v}`;
    } catch (e) {
        /* 旧绑定里没有 Version 时忽略 */
    }
}

async function saveOfficePassword() {
    const pw = officePwEl.value;
    if (!pw) {
        hint("请输入密码");
        return;
    }
    try {
        await SettingsService.SetOfficePassword(pw);
        officePwEl.value = "";
        paintPassword(true);
        hint("Office 密码已保存");
    } catch (e) {
        hint("保存失败：" + String(e));
    }
}

officePwSaveEl.addEventListener("click", saveOfficePassword);
officePwEl.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
        e.preventDefault();
        saveOfficePassword();
    }
});

officePwClearEl.addEventListener("click", async () => {
    try {
        await SettingsService.SetOfficePassword("");
        officePwEl.value = "";
        paintPassword(false);
        hint("Office 密码已清除");
    } catch (e) {
        hint("清除失败：" + String(e));
    }
});

autostartEl.addEventListener("change", async () => {
    try {
        await SettingsService.SetAutostart(autostartEl.checked);
        hint(autostartEl.checked ? "已开启开机自启" : "已关闭开机自启");
    } catch (e) {
        autostartEl.checked = !autostartEl.checked;
        hint("修改失败：" + String(e));
    }
});

themeEl.addEventListener("click", (e) => {
    const btn = e.target.closest("button[data-v]");
    if (!btn) return;
    const theme = btn.dataset.v;
    paintTheme(theme);
    applyTheme(theme);
    SettingsService.SetTheme(theme).catch(() => hint("应用主题失败"));
});

quitEl.addEventListener("click", () => {
    SettingsService.Quit();
});

const winCloseEl = document.getElementById("win-close");
if (winCloseEl) {
    winCloseEl.addEventListener("click", () => Window.Close());
}

closeEl.addEventListener("click", () => Window.Close());
doneEl.addEventListener("click", () => Window.Close());

bindOptions();
bindUpdate();
listenUpdateEvents();
init();
