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

    const items = [];
    if (outlineMode) {
        entries.forEach((e, i) => {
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
            list.appendChild(btn);
            items.push(btn);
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
            list.appendChild(btn);
            items.push(btn);
        });
        if (title) title.textContent = `页面 ${sections.length}`;
        if (sections.length <= 1) nav.classList.add("is-single");
    }

    function setActive(index) {
        items.forEach((btn, i) => {
            const on = i === index;
            btn.classList.toggle("on", on);
            if (on) btn.setAttribute("aria-current", "true");
            else btn.removeAttribute("aria-current");
        });
        const active = items[index];
        if (active && list.scrollHeight > list.clientHeight) {
            const top = active.offsetTop;
            const bottom = top + active.offsetHeight;
            if (top < list.scrollTop || bottom > list.scrollTop + list.clientHeight) {
                list.scrollTop = top - list.clientHeight / 2 + active.offsetHeight / 2;
            }
        }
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
