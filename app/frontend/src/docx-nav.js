/* docx 预览的左侧导航，两种形态自动切换：
   - 文档用了标题样式（Heading1-9 / 中文版 Word 的 1-9 / Title）→ Word 导航窗格
     那样的大纲树：按层级缩进、点击跳标题、滚动跟随高亮、右侧标页码；
   - 没有标题样式 → 退回按页列表（页码 + 按字号猜的页首小标题）。
   窄窗口可收起。 */

const COLLAPSE_KEY = "omnipk-docx-nav-collapsed";
const WIDTH_KEY = "omnipk-docx-nav-w";

// 侧栏右缘拖拽调宽：宽度存 localStorage，双击手柄恢复默认。
// 拖完广播 resize，让「适应宽度」的缩放系数重算。
function setupResizer(nav, resizer) {
    if (!nav || !resizer) return;
    // 换文档会重跑 setupDocxNav，但 resizer 是同一个元素，监听器只挂一次
    if (resizer.dataset.bound) {
        return;
    }
    resizer.dataset.bound = "1";
    let saved = NaN;
    try {
        saved = parseInt(localStorage.getItem(WIDTH_KEY), 10);
    } catch (e) {
        /* 忽略 */
    }
    if (saved >= 120 && saved <= 480) nav.style.width = saved + "px";

    let startX = 0;
    let startW = 0;
    resizer.addEventListener("pointerdown", (e) => {
        e.preventDefault();
        resizer.setPointerCapture(e.pointerId);
        startX = e.clientX;
        startW = nav.getBoundingClientRect().width;
        nav.classList.add("is-dragging");
    });
    resizer.addEventListener("pointermove", (e) => {
        if (!nav.classList.contains("is-dragging")) return;
        const max = Math.max(160, Math.min(480, window.innerWidth * 0.6));
        const w = Math.round(Math.min(max, Math.max(120, startW + (e.clientX - startX))));
        nav.style.width = w + "px";
    });
    const finish = () => {
        if (!nav.classList.contains("is-dragging")) return;
        nav.classList.remove("is-dragging");
        try {
            localStorage.setItem(WIDTH_KEY, String(Math.round(nav.getBoundingClientRect().width)));
        } catch (e) {
            /* 忽略 */
        }
        window.dispatchEvent(new Event("resize"));
    };
    resizer.addEventListener("pointerup", finish);
    resizer.addEventListener("pointercancel", finish);
    resizer.addEventListener("dblclick", () => {
        nav.style.width = "";
        try {
            localStorage.removeItem(WIDTH_KEY);
        } catch (e) {
            /* 忽略 */
        }
        window.dispatchEvent(new Event("resize"));
    });
}

// 从段落类名认标题级别。docx-preview 把段落样式 id 拼进 class（docx_<styleId>），
// 所以直接读 class 比猜字号可靠；猜字号只留给没有标题样式的文档。
function headingLevelOf(el) {
    for (const c of el.classList) {
        let m = /^docx_Heading([1-9])$/i.exec(c);
        if (m) return Number(m[1]);
        m = /^docx_([1-9])$/.exec(c); // 中文版 Word 内置「标题 1~9」样式的 id 是 1~9
        if (m) return Number(m[1]);
        if (/^docx_Title$/i.test(c)) return 1; // 「标题」样式当一级
    }
    return 0;
}

// 没有标题样式的文档：按字号/加粗猜每页第一段当页首小标题（老行为）
function headingOf(section) {
    const ps = section.querySelectorAll("p, h1, h2, h3, h4");
    for (const p of ps) {
        const text = (p.textContent || "").trim();
        if (!text || text.length > 60) continue;
        const cs = getComputedStyle(p);
        const size = parseFloat(cs.fontSize) || 0;
        const weight = parseInt(cs.fontWeight, 10) || 400;
        if (size >= 15 || (weight >= 600 && size >= 13.5)) return text;
    }
    return "";
}

export function setupDocxNav({ root, nav, list, toggle, title, resizer }) {
    if (!root || !nav || !list) return () => {};

    // 复用同一个 iframe 换文档时，清掉上一篇的导航条目与状态
    list.replaceChildren();
    list.scrollTop = 0;
    nav.classList.remove("is-empty", "is-single");
    if (title) title.textContent = "页面";

    const sections = Array.from(root.querySelectorAll("section.docx"));
    if (sections.length === 0) {
        nav.classList.add("is-empty");
        return () => {};
    }

    // 先收集大纲：每个标题带所属页码；点击跳的是段落本身，不用按页翻
    const entries = [];
    sections.forEach((section, pageIdx) => {
        for (const el of section.querySelectorAll("p, h1, h2, h3, h4, h5, h6")) {
            const lvl = headingLevelOf(el);
            if (!lvl) continue;
            const text = (el.textContent || "").trim();
            if (!text) continue;
            entries.push({ el, lvl: Math.min(lvl, 3), text, page: pageIdx + 1 });
        }
    });
    const outlineMode = entries.length > 0;

    // 折叠状态只在本篇文档的这次 setup 里有效；换文档重建列表时自然重置
    const collapsed = new Set();
    const parents = new Array(entries.length).fill(-1);
    const hasChildren = new Array(entries.length).fill(false);
    const hiddenFlags = new Array(entries.length).fill(false);
    let activeIndex = 0;

    if (outlineMode) {
        // 父标题：栈里只留缩进更浅的祖先，遇到同级或更浅的标题就弹出。
        // 跳级（如 1→3）和连续同级标题都按这个规则归位；层级沿用封顶后的 lvl
        const stack = [];
        entries.forEach((e, i) => {
            while (stack.length && entries[stack[stack.length - 1]].lvl >= e.lvl) stack.pop();
            if (stack.length) {
                const p = stack[stack.length - 1];
                parents[i] = p;
                hasChildren[p] = true;
            }
            stack.push(i);
        });
    }

    const items = [];
    const rows = [];
    const carets = [];
    if (outlineMode) {
        entries.forEach((e, i) => {
            const row = document.createElement("div");
            row.className = `docx-nav-row lvl-${e.lvl}`;

            const btn = document.createElement("button");
            btn.type = "button";
            btn.className = `docx-nav-item lvl-${e.lvl}`;
            const t = document.createElement("span");
            t.className = "t";
            t.textContent = e.text;
            t.title = e.text;
            const pg = document.createElement("span");
            pg.className = "pg";
            pg.textContent = e.page;
            btn.append(t, pg);
            btn.addEventListener("click", () => {
                // 直接跳，不平滑滚动：长文档逐页滚既慢又卡
                e.el.scrollIntoView({ block: "start" });
                setActive(i);
                if (window.matchMedia("(max-width: 620px)").matches) setCollapsed(true);
            });
            row.appendChild(btn);

            // 折叠按钮与条目按钮是兄弟节点，不把 button 嵌进 button
            let caret = null;
            if (hasChildren[i]) {
                caret = document.createElement("button");
                caret.type = "button";
                caret.className = "docx-nav-caret";
                caret.setAttribute("aria-expanded", "true");
                caret.setAttribute("aria-label", `折叠「${e.text}」的子标题`);
                caret.title = "折叠子标题";
                const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
                svg.setAttribute("viewBox", "0 0 12 12");
                svg.setAttribute("aria-hidden", "true");
                svg.setAttribute("focusable", "false");
                const icon = document.createElementNS("http://www.w3.org/2000/svg", "path");
                icon.setAttribute("d", "M2.6 4.2 6 7.6l3.4-3.4");
                svg.appendChild(icon);
                caret.appendChild(svg);
                caret.addEventListener("click", () => toggleCollapse(i));
                row.appendChild(caret);
            }

            carets[i] = caret;
            rows.push(row);
            items.push(btn);
            list.appendChild(row);
        });
        if (title) title.textContent = "大纲";
    } else {
        sections.forEach((section, i) => {
            const head = headingOf(section);
            const btn = document.createElement("button");
            btn.type = "button";
            btn.className = "docx-nav-item";
            const t = document.createElement("span");
            t.className = "t";
            t.textContent = head ? `${i + 1} · ${head}` : String(i + 1);
            btn.title = head ? `第 ${i + 1} 页 · ${head}` : `第 ${i + 1} 页`;
            btn.append(t);
            btn.addEventListener("click", () => {
                section.scrollIntoView({ block: "start" });
                setActive(i);
                if (window.matchMedia("(max-width: 620px)").matches) setCollapsed(true);
            });
            rows.push(btn);
            items.push(btn);
            list.appendChild(btn);
        });
        if (title) title.textContent = `页面 ${sections.length}`;
        if (sections.length <= 1) nav.classList.add("is-single");
    }

    // 被折叠隐藏的条目不参与高亮与列表内居中；高亮落在折叠里时挂到最近的可见祖先
    function visibleIndex(i) {
        let cur = i;
        while (cur !== -1 && hiddenFlags[cur]) cur = parents[cur];
        return cur === -1 ? 0 : cur;
    }

    function applyActive() {
        const shown = visibleIndex(activeIndex);
        items.forEach((btn, i) => {
            const on = i === shown;
            btn.classList.toggle("on", on);
            if (rows[i] !== btn) rows[i].classList.toggle("on", on);
            if (on) btn.setAttribute("aria-current", "true");
            else btn.removeAttribute("aria-current");
        });
        const active = rows[shown];
        if (!active || active.hidden) return;
        if (list.scrollHeight <= list.clientHeight) return;
        const listRect = list.getBoundingClientRect();
        const activeRect = active.getBoundingClientRect();
        const top = activeRect.top - listRect.top + list.scrollTop;
        const bottom = top + activeRect.height;
        if (top < list.scrollTop || bottom > list.scrollTop + list.clientHeight) {
            list.scrollTop = Math.max(0, Math.round(top - list.clientHeight / 2 + activeRect.height / 2));
        }
    }

    function setActive(index) {
        activeIndex = index;
        applyActive();
    }

    function updateCaret(i) {
        const caret = carets[i];
        if (!caret) return;
        const isCollapsed = collapsed.has(i);
        caret.setAttribute("aria-expanded", String(!isCollapsed));
        caret.setAttribute("aria-label", `${isCollapsed ? "展开" : "折叠"}「${entries[i].text}」的子标题`);
        caret.title = isCollapsed ? "展开子标题" : "折叠子标题";
    }

    function refreshOutline() {
        if (!outlineMode) return;
        for (let i = 0; i < rows.length; i++) {
            const p = parents[i];
            const hide = p !== -1 && (hiddenFlags[p] || collapsed.has(p));
            hiddenFlags[i] = hide;
            rows[i].hidden = hide;
        }
        applyActive();
    }

    function toggleCollapse(i) {
        if (collapsed.has(i)) collapsed.delete(i);
        else collapsed.add(i);
        updateCaret(i);
        refreshOutline();
    }

    // 滚动跟随：找视口顶部上方最近的那个标题（Word 导航窗格的行为）
    let ticking = false;
    function onScroll() {
        if (ticking) return;
        ticking = true;
        requestAnimationFrame(() => {
            ticking = false;
            const rootTop = root.getBoundingClientRect().top;
            if (outlineMode) {
                let best = 0;
                for (let i = 0; i < entries.length; i++) {
                    if (entries[i].el.getBoundingClientRect().top - rootTop <= 12) best = i;
                    else break;
                }
                setActive(best);
            } else {
                let best = 0;
                let bestDist = Infinity;
                sections.forEach((section, i) => {
                    const dist = Math.abs(section.getBoundingClientRect().top - rootTop - 8);
                    if (dist < bestDist) {
                        bestDist = dist;
                        best = i;
                    }
                });
                setActive(best);
            }
        });
    }
    root.addEventListener("scroll", onScroll, { passive: true });

    function setCollapsed(on) {
        nav.classList.toggle("is-collapsed", on);
        // 收起时暂时摘掉内联宽度，不然它会盖过类的 40px 竖条；展开时再挂回去
        if (on) {
            if (nav.style.width) nav.dataset.w = nav.style.width;
            nav.style.width = "";
        } else if (nav.dataset.w) {
            nav.style.width = nav.dataset.w;
        }
        try {
            localStorage.setItem(COLLAPSE_KEY, on ? "1" : "0");
        } catch (e) {
            /* 忽略 */
        }
        if (toggle) toggle.setAttribute("aria-expanded", String(!on));
    }

    let onToggle = null;
    if (toggle) {
        onToggle = () => {
            setCollapsed(!nav.classList.contains("is-collapsed"));
        };
        toggle.addEventListener("click", onToggle);
        let saved = null;
        try {
            saved = localStorage.getItem(COLLAPSE_KEY);
        } catch (e) {
            saved = null;
        }
        const narrow = window.matchMedia("(max-width: 620px)").matches;
        setCollapsed(saved === "1" || (saved === null && narrow));
    }

    setActive(0);
    setupResizer(nav, resizer);

    return () => {
        root.removeEventListener("scroll", onScroll);
        if (toggle && onToggle) toggle.removeEventListener("click", onToggle);
        // 换文档或下一篇渲染失败时，别把上一篇的大纲留在侧栏里
        list.replaceChildren();
        list.scrollTop = 0;
        nav.classList.remove("is-empty", "is-single");
        if (title) title.textContent = "页面";
    };
}
