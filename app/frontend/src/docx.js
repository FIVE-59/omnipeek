import { renderAsync } from "docx-preview";
import { LogClient, ReportLatency } from "../wailsjs/go/main/App";
import { friendlyErr } from "./friendly.js";
import { setupDocxNav } from "./docx-nav.js";
import { prepareDocx, paginateDocx } from "./docx-enhance.js";

const params = new URLSearchParams(location.search);
let url = params.get("url") || "";
let name = params.get("name") || "document.docx";
const root = document.getElementById("root");
const msg = document.getElementById("msg");

let teardownNav = null;
/* 连续换文件时，先发起的渲染可能后完成：用序号保证只有最新那次能写进页面 */
let loadSeq = 0;

async function load(nextUrl, nextName) {
    if (nextName) name = nextName;
    if (!nextUrl) throw new Error("缺少文件地址");
    url = nextUrl;
    const seq = ++loadSeq;
    const started = performance.now();

    if (teardownNav) {
        teardownNav();
        teardownNav = null;
    }
    root.replaceChildren();
    msg.hidden = false;
    msg.textContent = "正在排版…";

    try {
        const res = await fetch(url);
        if (!res.ok) throw new Error("HTTP " + res.status);
        const buf = await res.arrayBuffer();
        if (seq !== loadSeq) return; // 已经换成别的文件了，别拿旧结果盖上去

        /* 预处理 docx XML：主题/中文字体解析、表格列宽与缩进、行距/缩进字符单位换算；
           失败就退回原始文件，保证至少能像以前一样渲染 */
        let prepared = buf;
        try {
            prepared = await prepareDocx(buf);
        } catch (e) {
            try {
                LogClient("warn", "docx enhance failed name=" + name + ": " + String((e && e.message) || e));
            } catch (_) {
                /* 纯浏览器调试时没有绑定 */
            }
        }
        if (seq !== loadSeq) return;

        /* 先排到游离节点里，成功后再整体换上去：
           这样中途换文件时，慢的那次不会把后一个文档覆盖掉 */
        const page = document.createElement("div");
        await renderAsync(prepared, page, null, {
            className: "docx",
            inWrapper: true,
            breakPages: true,
            ignoreLastRenderedPageBreak: false,
            renderHeaders: true,
            renderFooters: true,
            renderFootnotes: true,
            renderEndnotes: true,
            useBase64URL: true,
        });
        if (seq !== loadSeq) return;

        root.replaceChildren(...page.childNodes);
        /* 按页面高度重新分页（docx-preview 只在 Word 存了分页标记的地方断页，
           没有标记的长段落/跨页表格会溢出被裁掉） */
        try {
            paginateDocx(root);
        } catch (e) {
            try {
                LogClient("warn", "docx paginate failed name=" + name + ": " + String((e && e.message) || e));
            } catch (_) {
                /* 纯浏览器调试时没有绑定 */
            }
        }
        msg.hidden = true;

        teardownNav = setupDocxNav({
            root,
            nav: document.getElementById("nav"),
            list: document.getElementById("nav-list"),
            toggle: document.getElementById("nav-toggle"),
            title: document.getElementById("nav-title"),
            resizer: document.getElementById("nav-resizer"),
        });
        zoom = 0;
        if (zoomBar) zoomBar.hidden = false;
        applyZoom();

        const ms = Math.round(performance.now() - started);
        try {
            ReportLatency(ms, "docx-render:" + name);
        } catch (e) {
            /* 不在 Wails 里跑（纯浏览器调试）时没有绑定 */
        }
    } catch (err) {
        if (seq === loadSeq) showError(err);
    }
}

/* 页面比内容区宽时按比例缩到刚好放下（窗口变大也不会放大超过 100%） */
function fitToWidth() {
    const sec = root.querySelector("section.docx");
    if (!sec) return;
    root.style.setProperty("--docx-fit", "1");
    const pageW = sec.getBoundingClientRect().width;
    if (!pageW) return;
    const avail = root.clientWidth - 24;
    if (avail <= 0) return;
    root.style.setProperty("--docx-fit", String(Math.min(1, avail / pageW)));
}

/* ------------------------------------------------------------------ 缩放 */

const zoomBar = document.getElementById("docx-zoom");
const zoomPctBtn = document.getElementById("docx-zoom-pct");
const zoomOutBtn = document.getElementById("docx-zoom-out");
const zoomInBtn = document.getElementById("docx-zoom-in");
const zoomFitBtn = document.getElementById("docx-zoom-fit");

let zoom = 0; // 0 = 适应宽度；其余是手动比例

function autoFitFactor() {
    const sec = root.querySelector("section.docx");
    if (!sec) return 1;
    root.style.setProperty("--docx-fit", "1");
    const pageW = sec.getBoundingClientRect().width;
    const avail = root.clientWidth - 24;
    if (!pageW || avail <= 0) return 1;
    return Math.min(1, avail / pageW);
}

function applyZoom() {
    const sec = root.querySelector("section.docx");
    if (!sec) return;
    const factor = zoom > 0 ? zoom : autoFitFactor();
    root.style.setProperty("--docx-fit", String(factor));
    if (zoomPctBtn) {
        zoomPctBtn.textContent = zoom > 0 ? `${Math.round(factor * 100)}%` : "适合";
        zoomPctBtn.title = zoom > 0 ? "点击恢复适应宽度" : "点击切到 100%";
    }
    if (zoomFitBtn) zoomFitBtn.setAttribute("aria-pressed", zoom === 0 ? "true" : "false");
    if (zoomBar) zoomBar.classList.toggle("is-fit", zoom === 0);
}

function stepZoom(delta) {
    const base = zoom > 0 ? zoom : autoFitFactor();
    zoom = Math.min(3, Math.max(0.4, Math.round((base + delta) * 10) / 10));
    applyZoom();
}

const zoomHost = document.querySelector(".docx-main") || root;
if (zoomHost) {
    zoomHost.addEventListener(
        "wheel",
        (e) => {
            if (!e.ctrlKey) return;
            e.preventDefault();
            stepZoom(e.deltaY < 0 ? 0.1 : -0.1);
        },
        { passive: false },
    );
}
if (zoomOutBtn) zoomOutBtn.addEventListener("click", () => stepZoom(-0.1));
if (zoomInBtn) zoomInBtn.addEventListener("click", () => stepZoom(0.1));
if (zoomFitBtn) {
    zoomFitBtn.addEventListener("click", () => {
        zoom = 0;
        applyZoom();
    });
}
if (zoomPctBtn) {
    zoomPctBtn.addEventListener("click", () => {
        zoom = zoom > 0 ? 0 : 1;
        applyZoom();
    });
}

let fitTimer = 0;
window.addEventListener("resize", () => {
    clearTimeout(fitTimer);
    fitTimer = setTimeout(() => {
        if (zoom > 0) return; // 手动缩放过就保持用户的选择
        applyZoom();
    }, 120);
});

function showError(err) {
    msg.hidden = false;
    msg.textContent = "无法渲染这个文档：" + friendlyErr(err);
    try {
        LogClient("warn", "docx render failed name=" + name + ": " + String((err && err.message) || err));
    } catch (e) {
        /* 纯浏览器调试时没有绑定 */
    }
}

/* 父窗口复用同一个 iframe：换文件时只发消息，不重新加载页面和库 */
window.addEventListener("message", (e) => {
    const d = e && e.data;
    if (!d) return;
    if (d.type === "omnipk-load") {
        load(d.url, d.name);
    }
    if (d.type === "omnipk-theme" && (d.theme === "dark" || d.theme === "light")) {
        document.documentElement.setAttribute("data-theme", d.theme);
    }
});

/* 告诉父窗口：监听已装好，可以发 omnipk-load 了。
   父窗口在页面就绪前发的消息会丢，所以它先存着，收到这个再补发。 */
try {
    window.parent.postMessage({ type: "omnipk-ready" }, "*");
} catch (e) {
    /* 单独打开本页时没有父窗口 */
}

load(url, name);
