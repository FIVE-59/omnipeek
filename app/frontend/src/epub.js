import ePub from "epubjs";
import { LogClient } from "../wailsjs/go/main/App";
import { friendlyErr } from "./friendly.js";

const params = new URLSearchParams(location.search);
const url = params.get("url") || "";
const viewer = document.getElementById("viewer");
const msg = document.getElementById("msg");
const loc = document.getElementById("loc");

function fail(text) {
    msg.hidden = false;
    msg.textContent = text || "无法打开这个 EPUB";
}

async function boot() {
    if (!url) {
        fail("缺少文件地址");
        return;
    }

    // /local/<token> 没有 .epub 后缀，epub.js 靠取后缀判断类型会失败；
    // 自己取成 ArrayBuffer 交给它当二进制书打开。
    const res = await fetch(url);
    if (!res.ok) throw new Error("HTTP " + res.status);
    const buf = await res.arrayBuffer();

    const book = ePub(buf);
    const rendition = book.renderTo(viewer, {
        width: "100%",
        height: "100%",
        flow: "paginated",
        spread: "none",
    });

    book.ready
        .then(() => rendition.display())
        .catch((err) => fail("EPUB 解析失败：" + friendlyErr(err)));

    rendition.on("relocated", (position) => {
        const pct = Math.round(((position && position.start && position.start.percentage) || 0) * 100);
        loc.textContent = pct > 0 ? `约 ${pct}%` : "";
    });

    document.getElementById("prev").addEventListener("click", () => rendition.prev());
    document.getElementById("next").addEventListener("click", () => rendition.next());
    document.addEventListener("keydown", (e) => {
        if (e.key === "ArrowLeft") rendition.prev();
        if (e.key === "ArrowRight") rendition.next();
    });
}

boot().catch((err) => {
    try {
        LogClient("warn", "epub load failed: " + String((err && err.message) || err));
    } catch (e) {
        /* 纯浏览器调试时没有绑定 */
    }
    fail("EPUB 打开失败：" + friendlyErr(err));
});

/* 父窗口切换深浅色时跟着变 */
window.addEventListener("message", (e) => {
    const d = e && e.data;
    if (d && d.type === "omnipk-theme" && (d.theme === "dark" || d.theme === "light")) {
        document.documentElement.setAttribute("data-theme", d.theme);
    }
});
