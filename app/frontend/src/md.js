import { marked } from "marked";
import DOMPurify from "dompurify";
import { ReportLatency } from "../wailsjs/go/main/App";
import { friendlyErr } from "./friendly.js";

const params = new URLSearchParams(location.search);
const url = params.get("url") || "";
const name = params.get("name") || "markdown";
const root = document.getElementById("root");
const msg = document.getElementById("msg");

const started = performance.now();
const LIMIT = 4 * 1024 * 1024;

window.addEventListener("message", (e) => {
    const d = e && e.data;
    if (d && d.type === "omnipk-theme" && (d.theme === "dark" || d.theme === "light")) {
        document.documentElement.setAttribute("data-theme", d.theme);
    }
});

async function boot() {
    if (!url) throw new Error("缺少文件地址");

    const res = await fetch(url);
    if (!res.ok) throw new Error("HTTP " + res.status);
    let text = await res.text();
    if (text.length > LIMIT) {
        text = text.slice(0, LIMIT) + "\n\n> （文件过大，只渲染前 4 MB）";
    }

    marked.setOptions({ gfm: true, breaks: false });
    const html = DOMPurify.sanitize(marked.parse(text), {
        USE_PROFILES: { html: true },
    });

    const article = document.createElement("article");
    article.innerHTML = html;
    root.replaceChildren(article);
    msg.hidden = true;

    // 预览里点链接别把当前页导航走
    article.addEventListener("click", (e) => {
        const a = e.target.closest("a");
        if (!a) return;
        const href = a.getAttribute("href") || "";
        e.preventDefault();
        if (/^https?:/i.test(href)) window.open(href, "_blank");
    });

    const ms = Math.round(performance.now() - started);
    try {
        ReportLatency(ms, "markdown:" + name);
    } catch (e) {
        /* 纯浏览器调试时没有绑定 */
    }
}

boot().catch((err) => {
    msg.hidden = false;
    msg.textContent = "无法渲染 Markdown：" + friendlyErr(err);
});
