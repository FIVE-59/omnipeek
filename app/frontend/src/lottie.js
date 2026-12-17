import lottie from "lottie-web";
import { ReportLatency } from "../wailsjs/go/main/App";
import { friendlyErr } from "./friendly.js";

const params = new URLSearchParams(location.search);
const url = params.get("url") || "";
const name = params.get("name") || "animation";
const stage = document.getElementById("stage");
const msg = document.getElementById("msg");
const started = performance.now();

async function boot() {
    if (!url) throw new Error("缺少动画数据");
    const res = await fetch(url);
    if (!res.ok) throw new Error("HTTP " + res.status);
    const animationData = await res.json();

    lottie.setQuality?.("high");
    const anim = lottie.loadAnimation({
        container: stage,
        renderer: "svg",
        loop: true,
        autoplay: true,
        animationData,
    });

    await new Promise((resolve) => {
        const done = () => resolve();
        anim.addEventListener("DOMLoaded", done);
        setTimeout(done, 1500);
    });

    msg.hidden = true;
    const ms = Math.round(performance.now() - started);
    try {
        ReportLatency(ms, "lottie:" + name);
    } catch (e) {
        /* 纯浏览器调试时没有绑定 */
    }
}

boot().catch((err) => {
    msg.hidden = false;
    msg.textContent = "动画加载失败：" + friendlyErr(err);
});

/* 主窗切深浅色时跟着切（四个内嵌页统一协议） */
window.addEventListener("message", (e) => {
    const d = e && e.data;
    if (d && d.type === "omnipk-theme" && (d.theme === "dark" || d.theme === "light")) {
        document.documentElement.setAttribute("data-theme", d.theme);
    }
});
