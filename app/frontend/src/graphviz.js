import { instance } from "@viz-js/viz";
import { ReportLatency } from "../wailsjs/go/main/App";
import { friendlyErr } from "./friendly.js";

const params = new URLSearchParams(location.search);
const url = params.get("url") || "";
const name = params.get("name") || "graph";
const host = document.getElementById("graph");
const msg = document.getElementById("msg");
const started = performance.now();

const vizPromise = instance();
let code = "";

async function render(source) {
    const viz = await vizPromise;
    const svg = viz.renderSVGElement(source);
    host.replaceChildren(svg);
    msg.hidden = true;
}

async function boot() {
    if (!url) throw new Error("缺少文件地址");
    const res = await fetch(url);
    if (!res.ok) throw new Error("HTTP " + res.status);
    code = await res.text();
    await render(code);

    const ms = Math.round(performance.now() - started);
    try {
        ReportLatency(ms, "graphviz:" + name);
    } catch (e) {
        /* 纯浏览器调试时没有绑定 */
    }
}

window.addEventListener("message", (e) => {
    const d = e && e.data;
    if (d && d.type === "omnipk-theme" && (d.theme === "dark" || d.theme === "light")) {
        document.documentElement.setAttribute("data-theme", d.theme);
    }
});

boot().catch((err) => {
    msg.hidden = false;
    msg.textContent = "Graphviz 渲染失败：" + friendlyErr(err);
});
