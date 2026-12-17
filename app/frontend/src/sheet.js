import * as XLSX from "xlsx";
import { LogClient, ReportLatency } from "../wailsjs/go/main/App";
import { friendlyErr } from "./friendly.js";

const params = new URLSearchParams(location.search);
let url = params.get("url") || "";
let name = params.get("name") || "sheet";

const tabsEl = document.getElementById("tabs");
const wrap = document.getElementById("wrap");
const msg = document.getElementById("msg");

let book = null;

const NUM_RE = /^[-+]?\d[\d,]*(\.[\d]+)?%?$/;

function showSheet(sheetName) {
    for (const b of tabsEl.children) {
        b.classList.toggle("on", b.dataset.sheet === sheetName);
    }
    const ws = book.Sheets[sheetName];
    if (!ws) {
        wrap.replaceChildren();
        return;
    }

    const rows = XLSX.utils.sheet_to_json(ws, {
        header: 1,
        raw: false,
        defval: "",
        blankrows: false,
    });

    const maxRows = 600;
    const maxCols = 120;
    const card = document.createElement("div");
    card.className = "sheet-card";
    const table = document.createElement("table");
    const thead = document.createElement("thead");
    const tbody = document.createElement("tbody");

    const head = rows[0] || [];
    if (head.length) {
        const tr = document.createElement("tr");
        head.slice(0, maxCols).forEach((cell, i) => {
            const th = document.createElement("th");
            th.textContent = cell === "" ? String.fromCharCode(65 + (i % 26)) : String(cell);
            tr.appendChild(th);
        });
        thead.appendChild(tr);
    }

    const bodyRows = rows.slice(1, maxRows + 1);
    for (const r of bodyRows) {
        const tr = document.createElement("tr");
        const n = Math.min(r.length, maxCols);
        for (let i = 0; i < n; i += 1) {
            const td = document.createElement("td");
            const s = String(r[i] ?? "");
            td.textContent = s;
            if (s && NUM_RE.test(s.trim())) td.className = "num";
            tr.appendChild(td);
        }
        tbody.appendChild(tr);
    }

    table.appendChild(thead);
    table.appendChild(tbody);
    card.replaceChildren(table);
    wrap.replaceChildren(card);
    wrap.scrollTop = 0;
    wrap.scrollLeft = 0;
}

/* 连续换文件时，先发起的读取可能后完成：用序号保证只有最新那次能写进页面 */
let loadSeq = 0;

async function load(nextUrl, nextName) {
    if (nextName) name = nextName;
    if (!nextUrl) throw new Error("缺少文件地址");
    url = nextUrl;
    const seq = ++loadSeq;
    const started = performance.now();
    // 先清掉上一篇的表格与工作表标签，加载中/失败时不会继续显示旧文件
    book = null;
    tabsEl.replaceChildren();
    wrap.replaceChildren();
    msg.hidden = false;
    msg.textContent = "正在读取表格…";

    try {
        const res = await fetch(url);
        if (!res.ok) throw new Error("HTTP " + res.status);
        const buf = await res.arrayBuffer();
        if (seq !== loadSeq) return;

        const next = XLSX.read(new Uint8Array(buf), { type: "array", cellDates: true });
        if (seq !== loadSeq) return;

        const names = next.SheetNames || [];
        if (!names.length) throw new Error("这个表格没有工作表");

        book = next;
        tabsEl.replaceChildren();
        for (const n of names) {
            const b = document.createElement("button");
            b.type = "button";
            b.className = "tab";
            b.dataset.sheet = n;
            b.textContent = n;
            b.addEventListener("click", () => showSheet(n));
            tabsEl.appendChild(b);
        }

        showSheet(names[0]);
        msg.hidden = true;

        const ms = Math.round(performance.now() - started);
        try {
            ReportLatency(ms, "sheet-render:" + name);
        } catch (e) {
            /* 纯浏览器调试时没有绑定 */
        }
    } catch (err) {
        if (seq === loadSeq) showError(err);
    }
}

function showError(err) {
    msg.hidden = false;
    msg.textContent = "无法读取这个表格：" + friendlyErr(err);
    try {
        LogClient("warn", "sheet render failed name=" + name + ": " + String((err && err.message) || err));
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

/* 告诉父窗口：监听已装好，可以发 omnipk-load 了 */
try {
    window.parent.postMessage({ type: "omnipk-ready" }, "*");
} catch (e) {
    /* 单独打开本页时没有父窗口 */
}

load(url, name);
