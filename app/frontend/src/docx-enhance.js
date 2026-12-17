import JSZip from "jszip";

const W = "http://schemas.openxmlformats.org/wordprocessingml/2006/main";
const A = "http://schemas.openxmlformats.org/drawingml/2006/main";

/* ------------------------------------------------------------------ XML helpers */

function parseXml(text) {
    return new DOMParser().parseFromString(text, "application/xml");
}

function serializeXml(doc) {
    return new XMLSerializer().serializeToString(doc);
}

function attr(el, local) {
    if (!el) return null;
    for (const a of el.attributes) {
        if (a.localName === local) return a.value;
    }
    return null;
}

function setW(el, local, value) {
    el.setAttributeNS(W, el.lookupPrefix(W) ? `${el.lookupPrefix(W)}:${local}` : `w:${local}`, String(value));
}

function delAttr(el, local) {
    if (!el) return;
    for (const a of Array.from(el.attributes)) {
        if (a.localName === local) el.removeAttributeNode(a);
    }
}

function firstChild(el, local) {
    if (!el) return null;
    for (const c of el.children) {
        if (c.localName === local) return c;
    }
    return null;
}

function childVal(el, local, attrName = "val") {
    const c = firstChild(el, local);
    return c ? attr(c, attrName) : null;
}

function ensureChild(doc, parent, local) {
    let c = firstChild(parent, local);
    if (!c) {
        c = doc.createElementNS(W, `w:${local}`);
        parent.appendChild(c);
    }
    return c;
}

function childrenOf(el, local) {
    const out = [];
    if (!el) return out;
    for (const c of el.children) {
        if (!local || c.localName === local) out.push(c);
    }
    return out;
}

function boolAttr(el, name, def = true) {
    const v = attr(el, name);
    if (v == null) return def;
    return !(v === "0" || v === "false" || v === "off");
}

/* ------------------------------------------------------------------ theme fonts */

const THEME_ATTRS = {
    asciiTheme: ["ascii", "latin"],
    hAnsiTheme: ["hAnsi", "latin"],
    eastAsiaTheme: ["eastAsia", "ea"],
    cstheme: ["cs", "cs"],
};

function readTheme(text) {
    const out = {};
    if (!text) return out;
    const doc = parseXml(text);
    const scheme = doc.getElementsByTagNameNS(A, "fontScheme")[0];
    if (!scheme) return out;
    for (const role of ["majorFont", "minorFont"]) {
        const f = firstChild(scheme, role);
        if (!f) continue;
        const tf = (el) => {
            if (!el) return "";
            return attr(el, "typeface") || "";
        };
        const latin = tf(firstChild(f, "latin"));
        const ea = tf(firstChild(f, "ea"));
        const cs = tf(firstChild(f, "cs"));
        let hans = "";
        for (const s of childrenOf(f, "font")) {
            if (attr(s, "script") === "Hans") hans = attr(s, "typeface") || "";
        }
        out[role] = {
            latin: latin || "Calibri",
            ea: ea || hans || "宋体",
            cs: cs || "Times New Roman",
        };
    }
    return out;
}

function resolveThemeFonts(doc, theme) {
    const list = doc.getElementsByTagName("*");
    for (let i = 0; i < list.length; i++) {
        const el = list[i];
        if (el.localName !== "rFonts") continue;
        for (const [themeAttr, [targetAttr, kind]] of Object.entries(THEME_ATTRS)) {
            const val = attr(el, themeAttr);
            if (!val) continue;
            const role = val.startsWith("major") ? "majorFont" : "minorFont";
            const font = theme[role] && theme[role][kind];
            if (font) setW(el, targetAttr, font);
            delAttr(el, themeAttr);
        }
    }
}

/* ------------------------------------------------------------------ styles */

function resolvedFontAttrs(rFonts) {
    if (!rFonts) return { ascii: null, eastAsia: null, cs: null };
    return {
        ascii: attr(rFonts, "ascii") || attr(rFonts, "hAnsi") || null,
        eastAsia: attr(rFonts, "eastAsia") || null,
        cs: attr(rFonts, "cs") || null,
    };
}

function buildStyleModel(stylesDoc, theme) {
    resolveThemeFonts(stylesDoc, theme);
    const root = stylesDoc.documentElement;
    const dd = firstChild(root, "docDefaults");
    const rPrDef = dd ? firstChild(firstChild(dd, "rPrDefault") || dd, "rPr") : null;
    const pPrDef = dd ? firstChild(firstChild(dd, "pPrDefault") || dd, "pPr") : null;

    const defRF = resolvedFontAttrs(rPrDef && firstChild(rPrDef, "rFonts"));
    const defaults = {
        sz: parseInt(childVal(rPrDef, "sz") || "", 10) || 20,
        ascii: defRF.ascii || (theme.minorFont && theme.minorFont.latin) || "Times New Roman",
        eastAsia: defRF.eastAsia || (theme.minorFont && theme.minorFont.ea) || "宋体",
        cs: defRF.cs || "Times New Roman",
        line: null,
        rule: null,
        snap: true,
    };
    const defSp = pPrDef ? firstChild(pPrDef, "spacing") : null;
    if (defSp && attr(defSp, "line")) {
        defaults.line = parseInt(attr(defSp, "line"), 10);
        defaults.rule = attr(defSp, "lineRule") || "auto";
    }
    const defSnap = pPrDef ? firstChild(pPrDef, "snapToGrid") : null;
    if (defSnap && !boolAttr(defSnap, "val", true)) defaults.snap = false;

    const styles = new Map();
    for (const st of childrenOf(root, "style")) {
        const id = attr(st, "styleId");
        if (!id) continue;
        styles.set(id, {
            el: st,
            id,
            type: attr(st, "type"),
            basedOn: childVal(st, "basedOn") || null,
            isDefault: attr(st, "default") === "1",
            pPr: firstChild(st, "pPr"),
            rPr: firstChild(st, "rPr"),
            tblPr: firstChild(st, "tblPr"),
        });
    }
    const defaultParaId = Array.from(styles.values()).find((s) => s.type === "paragraph" && s.isDefault)?.id || null;
    const defaultTableId = Array.from(styles.values()).find((s) => s.type === "table" && s.isDefault)?.id || null;

    const cache = new Map();
    function resolve(id, seen) {
        if (!id || !styles.has(id)) return { ...defaults };
        if (cache.has(id)) return cache.get(id);
        if (seen && seen.has(id)) return { ...defaults };
        seen = seen || new Set();
        seen.add(id);
        const s = styles.get(id);
        const base = s.basedOn ? resolve(s.basedOn, seen) : { ...defaults };
        const rf = resolvedFontAttrs(s.rPr && firstChild(s.rPr, "rFonts"));
        const res = {
            sz: parseInt(childVal(s.rPr, "sz") || "", 10) || base.sz,
            ascii: rf.ascii || base.ascii,
            eastAsia: rf.eastAsia || base.eastAsia,
            cs: rf.cs || base.cs,
            line: base.line,
            rule: base.rule,
            snap: base.snap,
        };
        const sp = s.pPr && firstChild(s.pPr, "spacing");
        if (sp && attr(sp, "line")) {
            res.line = parseInt(attr(sp, "line"), 10);
            res.rule = attr(sp, "lineRule") || "auto";
        }
        const snap = s.pPr && firstChild(s.pPr, "snapToGrid");
        if (snap) res.snap = boolAttr(snap, "val", true);
        cache.set(id, res);
        return res;
    }

    /* Fonts on default rPr + all paragraph/character styles. */
    if (rPrDef) {
        const rf = ensureChild(stylesDoc, rPrDef, "rFonts");
        if (!attr(rf, "ascii")) setW(rf, "ascii", defaults.ascii);
        if (!attr(rf, "hAnsi")) setW(rf, "hAnsi", defaults.ascii);
        if (!attr(rf, "eastAsia")) setW(rf, "eastAsia", defaults.eastAsia);
    }

    return { defaults, styles, defaultParaId, defaultTableId, resolve, doc: stylesDoc, stylesDoc, rPrDef, pPrDef };
}

function tableStyleCellMar(model, styleId) {
    const out = {};
    let cur = styleId && model.styles.get(styleId);
    let guard = 0;
    while (cur && guard++ < 12) {
        const pr = cur.tblPr;
        const cm = pr && firstChild(pr, "tblCellMar");
        if (cm) {
            for (const c of cm.children) {
                let key = c.localName;
                if (key === "start") key = "left";
                if (key === "end") key = "right";
                if (["left", "right", "top", "bottom"].includes(key) && out[key] == null) {
                    const w = attr(c, "w");
                    if (w != null) out[key] = parseInt(w, 10) || 0;
                }
            }
        }
        cur = cur.basedOn && model.styles.get(cur.basedOn);
    }
    return out;
}

function styleDefaultTableCellMar(model) {
    const m = tableStyleCellMar(model, model.defaultTableId);
    return m;
}

/* ------------------------------------------------------------------ spacing + indents */

function gridMetrics(doc) {
    const body = doc.getElementsByTagNameNS(W, "body")[0];
    const sect = body && firstChild(body, "sectPr");
    const grid = sect && firstChild(sect, "docGrid");
    const linePitch = grid ? parseInt(attr(grid, "linePitch"), 10) || 0 : 0;
    const type = grid ? attr(grid, "type") : null;
    const hasGrid = linePitch > 0 && (!type || type === "lines" || type === "both" || type === "default" || type === "line");
    return { linePitch, hasGrid, gridPitchPt: linePitch / 20 };
}

/* Word snap-to-grid line height model: a line occupies ceil(fontSize / gridPitch)
   grid rows, and the auto line multiple scales that. */
function autoLineToExact(lineVal, szHalfPt, grid, snap) {
    if (!grid.hasGrid || snap === false) return null;
    const pitchPt = grid.gridPitchPt;
    const fontPt = (szHalfPt || 20) / 2;
    const rows = Math.max(1, Math.ceil(fontPt / pitchPt - 0.001));
    const pt = rows * pitchPt * (lineVal / 240);
    return Math.max(1, Math.round(pt * 20));
}

function convertSpacing(el, doc, szHalfPt, grid, snap, linesToTwips) {
    if (!el) return;
    const bl = attr(el, "beforeLines");
    const al = attr(el, "afterLines");
    if (bl != null) setW(el, "before", Math.round((parseInt(bl, 10) / 100) * linesToTwips));
    if (al != null) setW(el, "after", Math.round((parseInt(al, 10) / 100) * linesToTwips));
    const line = attr(el, "line");
    if (line != null) {
        const rule = attr(el, "lineRule") || "auto";
        if (rule === "auto") {
            const exact = autoLineToExact(parseInt(line, 10), szHalfPt, grid, snap);
            if (exact != null) {
                setW(el, "line", exact);
                setW(el, "lineRule", "exact");
            }
        }
    }
}

function convertInd(el, szHalfPt) {
    if (!el) return;
    const fontPt = (szHalfPt || 20) / 2;
    const pairs = [
        ["firstLineChars", "firstLine"],
        ["hangingChars", "hanging"],
        ["leftChars", "left"],
        ["rightChars", "right"],
    ];
    for (const [charsAttr, twipsAttr] of pairs) {
        const v = attr(el, charsAttr);
        if (v != null) {
            const twips = Math.round((parseInt(v, 10) / 100) * fontPt * 20);
            setW(el, twipsAttr, twips);
        }
    }
}

function linesUnit(linesToTwips, szHalfPt) {
    return linesToTwips || Math.round(((szHalfPt || 20) / 2) * 1.3 * 20);
}

function ensureSpacing(pPr) {
    if (!pPr) return null;
    return ensureChild(pPr.ownerDocument, pPr, "spacing");
}

/* ------------------------------------------------------------------ preprocessing entry */

export async function prepareDocx(input) {
    const zip = await JSZip.loadAsync(input);
    const read = async (p) => {
        const f = zip.file(p);
        return f ? f.async("string") : null;
    };

    const docText = await read("word/document.xml");
    if (!docText) return input;
    const stylesText = await read("word/styles.xml");
    const themeFiles = Object.keys(zip.files).filter((n) => /^word\/theme\/theme\d+\.xml$/.test(n)).sort();
    let themeText = null;
    for (const p of themeFiles) {
        themeText = await read(p);
        if (themeText) break;
    }
    const theme = readTheme(themeText);

    const doc = parseXml(docText);
    resolveThemeFonts(doc, theme);
    const grid = gridMetrics(doc);
    const lineTwipsForLines = grid.hasGrid ? grid.linePitch : 312;

    let model = null;
    const stylesXml = stylesText ? parseXml(stylesText) : null;
    if (stylesXml) {
        model = buildStyleModel(stylesXml, theme);
    } else {
        model = {
            defaults: { sz: 20, ascii: (theme.minorFont && theme.minorFont.latin) || "Times New Roman", eastAsia: (theme.minorFont && theme.minorFont.ea) || "宋体", cs: "Times New Roman", line: null, rule: null, snap: true },
            styles: new Map(),
            defaultParaId: null,
            defaultTableId: null,
            resolve: () => ({ sz: 20, ascii: "Times New Roman", eastAsia: "宋体", cs: "Times New Roman", line: null, rule: null, snap: true }),
            stylesDoc: null,
        };
    }

    /* docDefaults pPr: give an explicit grid-aware line height. */
    if (model.stylesDoc) {
        const d = model.stylesDoc;
        const root = d.documentElement;
        const dd = firstChild(root, "docDefaults") || (() => {
            const e = d.createElementNS(W, "w:docDefaults");
            root.insertBefore(e, root.firstChild);
            return e;
        })();
        const pPrDef = ensureChild(d, ensureChild(d, dd, "pPrDefault"), "pPr");
        const defSp = ensureSpacing(pPrDef);
        const baseLine = model.defaults.line || 240;
        const exact = autoLineToExact(baseLine, model.defaults.sz, grid, model.defaults.snap);
        if (exact != null && attr(defSp, "line") == null) {
            setW(defSp, "line", exact);
            setW(defSp, "lineRule", "exact");
        }
        convertSpacing(defSp, d, model.defaults.sz, grid, model.defaults.snap, linesUnit(lineTwipsForLines, model.defaults.sz));
    }

    /* Paragraph styles: complete font stacks and grid-aware line heights. */
    if (model.stylesDoc) {
        const d = model.stylesDoc;
        for (const s of model.styles.values()) {
            if (s.type !== "paragraph") continue;
            const res = model.resolve(s.id);
            // Ensure rPr/rFonts carries resolved latin + east-asian font.
            if (s.rPr || s.pPr) {
                if (!s.rPr) {
                    s.rPr = d.createElementNS(W, "w:rPr");
                    s.el.appendChild(s.rPr);
                }
                const rf = ensureChild(d, s.rPr, "rFonts");
                setW(rf, "ascii", res.ascii);
                setW(rf, "hAnsi", res.ascii);
                setW(rf, "eastAsia", res.eastAsia);
                if (res.cs) setW(rf, "cs", res.cs);
            }
            if (!s.pPr) {
                s.pPr = d.createElementNS(W, "w:pPr");
                s.el.insertBefore(s.pPr, s.el.firstChild);
            }
            const sp = ensureSpacing(s.pPr);
            const lineVal = res.line || 240;
            const rule = res.rule || "auto";
            if ((rule === "auto" || rule == null) && res.line != null) {
                const exact = autoLineToExact(lineVal, res.sz, grid, res.snap);
                if (exact != null) {
                    setW(sp, "line", exact);
                    setW(sp, "lineRule", "exact");
                }
            } else if (rule === "auto" && attr(sp, "line") == null) {
                const exact = autoLineToExact(240, res.sz, grid, res.snap);
                if (exact != null) {
                    setW(sp, "line", exact);
                    setW(sp, "lineRule", "exact");
                }
            }
            convertSpacing(sp, d, res.sz, grid, res.snap, linesUnit(lineTwipsForLines, res.sz));
            const ind = firstChild(s.pPr, "ind");
            if (ind) convertInd(ind, res.sz);
        }
    }

    /* Document paragraphs + runs. */
    const body = doc.getElementsByTagNameNS(W, "body")[0];
    const defaultRes = model.defaultParaId ? model.resolve(model.defaultParaId) : null;

    function collectRuns(p) {
        const out = [];
        const walk = (el) => {
            for (const c of el.children) {
                if (c.localName === "p") continue;
                if (c.localName === "r") out.push(c);
                else walk(c);
            }
        };
        walk(p);
        return out;
    }

    const paragraphs = Array.from(doc.getElementsByTagNameNS(W, "p"));
    for (const p of paragraphs) {
        const pPr = firstChild(p, "pPr");
        const styleId = (pPr && childVal(pPr, "pStyle")) || model.defaultParaId;
        const res = styleId ? model.resolve(styleId) : defaultRes || model.defaults;
        const pRPr = pPr && firstChild(pPr, "rPr");
        const ownSz = pRPr && childVal(pRPr, "sz");
        const sz = ownSz ? parseInt(ownSz, 10) : res.sz;
        const ownRF = pRPr && firstChild(pRPr, "rFonts");
        const ownFonts = resolvedFontAttrs(ownRF);
        const ascii = ownFonts.ascii || res.ascii;
        const eastAsia = ownFonts.eastAsia || res.eastAsia;

        let snap = res.snap;
        const snapEl = pPr && firstChild(pPr, "snapToGrid");
        if (snapEl) snap = boolAttr(snapEl, "val", true);

        if (pPr) {
            const sp = firstChild(pPr, "spacing");
            if (sp) convertSpacing(sp, doc, sz, grid, snap, linesUnit(lineTwipsForLines, sz));
            const ind = firstChild(pPr, "ind");
            if (ind) convertInd(ind, sz);
        }

        for (const run of collectRuns(p)) {
            const rPr = firstChild(run, "rPr");
            const rf = rPr && firstChild(rPr, "rFonts");
            if (!rf) continue;
            const hasName = attr(rf, "ascii") != null || attr(rf, "hAnsi") != null || attr(rf, "eastAsia") != null || attr(rf, "cs") != null;
            if (!hasName) continue;
            if (!attr(rf, "ascii") && !attr(rf, "hAnsi")) setW(rf, "ascii", ascii);
            if (!attr(rf, "hAnsi")) setW(rf, "hAnsi", attr(rf, "ascii") || ascii);
            if (!attr(rf, "eastAsia")) setW(rf, "eastAsia", eastAsia);
        }
    }

    /* Tables: cell margins + tblInd including the Word cell-margin offset. */
    const defaultCellMar = { top: 0, left: 108, bottom: 0, right: 108, ...styleDefaultTableCellMar(model) };
    for (const tbl of Array.from(doc.getElementsByTagNameNS(W, "tbl"))) {
        const tblPr = firstChild(tbl, "tblPr");
        if (!tblPr) continue;
        const tblStyle = childVal(tblPr, "tblStyle");
        const styleMar = tableStyleCellMar(model, tblStyle);
        let explicitMar = {};
        const cm = firstChild(tblPr, "tblCellMar");
        if (cm) {
            for (const c of cm.children) {
                let key = c.localName;
                if (key === "start") key = "left";
                if (key === "end") key = "right";
                const w = attr(c, "w");
                if (["top", "left", "bottom", "right"].includes(key) && w != null) explicitMar[key] = parseInt(w, 10) || 0;
            }
        }
        const cellMar = {
            top: explicitMar.top ?? styleMar.top ?? defaultCellMar.top,
            left: explicitMar.left ?? styleMar.left ?? defaultCellMar.left,
            bottom: explicitMar.bottom ?? styleMar.bottom ?? defaultCellMar.bottom,
            right: explicitMar.right ?? styleMar.right ?? defaultCellMar.right,
        };
        if (!cm) {
            const el = doc.createElementNS(W, "w:tblCellMar");
            for (const key of ["top", "left", "bottom", "right"]) {
                const e = doc.createElementNS(W, `w:${key}`);
                setW(e, "w", cellMar[key]);
                setW(e, "type", "dxa");
                el.appendChild(e);
            }
            tblPr.appendChild(el);
        }
        const ti = firstChild(tblPr, "tblInd");
        let indW = 0;
        let indType = "dxa";
        if (ti) {
            indType = attr(ti, "type") || "dxa";
            const w = attr(ti, "w") ?? attr(ti, "left") ?? attr(ti, "start");
            if (w != null) indW = parseInt(w, 10) || 0;
        }
        if (indType === "dxa") {
            let target = ti;
            if (!target) {
                target = doc.createElementNS(W, "w:tblInd");
                setW(target, "w", indW);
                setW(target, "type", "dxa");
                tblPr.appendChild(target);
            }
            // Word positions the table border at margin + tblInd - leftCellMargin.
            setW(target, "left", indW - cellMar.left);
        }
    }

    /* Write modified parts back. */
    zip.file("word/document.xml", serializeXml(doc));
    if (model.stylesDoc) zip.file("word/styles.xml", serializeXml(model.stylesDoc));
    return zip.generateAsync({ type: "arraybuffer", compression: "STORE" });
}

/* ------------------------------------------------------------------ pagination */

function outerHeight(el) {
    const rect = el.getBoundingClientRect();
    const cs = getComputedStyle(el);
    return rect.height + (parseFloat(cs.marginTop) || 0) + (parseFloat(cs.marginBottom) || 0);
}

function paginateSection(sec) {
    const cs = getComputedStyle(sec);
    const minH = parseFloat(cs.minHeight);
    if (!minH || !isFinite(minH) || cs.minHeight === "none") return;
    const padT = parseFloat(cs.paddingTop) || 0;
    const padB = parseFloat(cs.paddingBottom) || 0;
    const article = childrenOf(sec).find((c) => c.localName === "article");
    if (!article) return;
    const articles = childrenOf(sec, "article");
    if (articles.length !== 1) return; // handled page groups are single-article
    const header = childrenOf(sec).find((c) => c.localName === "header");
    const footer = childrenOf(sec).find((c) => c.localName === "footer");
    const extras = childrenOf(sec).filter((c) => c.localName !== "article" && c.localName !== "header" && c.localName !== "footer");

    const headerOuter = header ? outerHeight(header) : 0;
    const footerOuter = footer ? outerHeight(footer) : 0;
    const avail = minH - padT - padB - headerOuter - footerOuter;
    if (!(avail > 20)) return;

    const stream = Array.from(article.childNodes);
    const secShell = sec.cloneNode(false);
    const artShell = article.cloneNode(false);
    const wrapper = sec.parentNode;

    const pages = [];
    let cur = null;

    function newPage() {
        const page = secShell.cloneNode(true);
        while (page.firstChild) page.removeChild(page.firstChild);
        if (header) page.appendChild(header.cloneNode(true));
        const art = artShell.cloneNode(false);
        page.appendChild(art);
        if (footer) page.appendChild(footer.cloneNode(true));
        wrapper.insertBefore(page, sec);
        cur = { page, art, hasContent: false };
        pages.push(cur);
        return cur;
    }

    function usedHeight(art) {
        const r = art.getBoundingClientRect();
        return r.height;
    }

    /* ---- table splitting helpers ---- */
    function cellColumnMap(row) {
        const map = [];
        let col = 0;
        for (const c of Array.from(row.children)) {
            if (c.localName !== "td" && c.localName !== "th") continue;
            map.push({ cell: c, col, span: c.colSpan || 1 });
            col += c.colSpan || 1;
        }
        return { map, total: col };
    }

    function hiddenCellAt(row, col) {
        for (const { cell, col: c } of cellColumnMap(row).map) {
            if (c === col && cell.style.display === "none") return cell;
        }
        return null;
    }

    function makeTableShell(table) {
        const shell = table.cloneNode(false);
        const colgroup = childrenOf(table).find((c) => c.localName === "colgroup");
        if (colgroup) shell.appendChild(colgroup.cloneNode(true));
        return shell;
    }

    function rowCells(row) {
        return Array.from(row.children).filter((c) => c.localName === "td" || c.localName === "th");
    }

    function restoreRow(row, cont) {
        const cells = rowCells(row);
        const contCells = rowCells(cont);
        for (let i = 0; i < cells.length; i++) {
            while (contCells[i].firstChild) cells[i].appendChild(contCells[i].firstChild);
        }
    }

    /* 把一行按段落拆成「本页前半 + 下一页续行」：Word 允许表格行跨页，
       只处理无纵向合并、单元格里全是段落的行；拆不动返回 null。 */
    function trySplitRow(row, maxHeight) {
        const cells = rowCells(row);
        if (!cells.length) return null;
        for (const c of cells) {
            if (c.rowSpan > 1 || c.style.display === "none") return null;
            for (const ch of c.children) {
                if (ch.localName !== "p") return null;
            }
        }
        let total = 0;
        for (const c of cells) total += c.children.length;
        if (total <= 1) return null;
        if (row.getBoundingClientRect().height <= maxHeight) return null;

        const cont = row.cloneNode(false);
        for (const c of cells) cont.appendChild(c.cloneNode(false));
        const contCells = rowCells(cont);

        let moved = false;
        let guard = 0;
        while (row.getBoundingClientRect().height > maxHeight && guard++ < 500) {
            let best = null;
            for (let i = 0; i < cells.length; i++) {
                const kids = cells[i].children;
                if (kids.length <= 1) continue;
                const last = kids[kids.length - 1];
                const h = last.getBoundingClientRect().height;
                if (!best || h > best.h) best = { i, h };
            }
            if (!best) break;
            // 从后往前挪并插到续行最前，保持段落原顺序
            contCells[best.i].insertBefore(cells[best.i].lastElementChild, contCells[best.i].firstChild);
            moved = true;
        }
        if (!moved || row.getBoundingClientRect().height > maxHeight + 0.6) {
            restoreRow(row, cont);
            return null;
        }
        let hasContent = false;
        for (const c of contCells) {
            if (c.children.length) hasContent = true;
        }
        if (!hasContent) return null;
        return cont;
    }

    function fixRowSpanBoundary(tbl, nextRow, kept) {
        const merges = [];
        const trs = childrenOf(tbl, "tr");
        for (let ri = 0; ri < trs.length; ri++) {
            const { map } = cellColumnMap(trs[ri]);
            for (const { cell, col } of map) {
                const rs = cell.rowSpan || 1;
                if (rs > 1 && ri + rs > kept) {
                    const clone = cell.cloneNode(true);
                    const remaining = ri + rs - kept;
                    cell.rowSpan = kept - ri;
                    merges.push({ col, clone, remaining });
                }
            }
        }
        for (const m of merges) {
            const hidden = hiddenCellAt(nextRow, m.col);
            if (hidden) {
                m.clone.rowSpan = m.remaining;
                nextRow.replaceChild(m.clone, hidden);
            }
        }
    }

    function paginateTable(table) {
        const rows = childrenOf(table, "tr").slice();
        if (!rows.length) {
            const p0 = ensurePage();
            p0.art.appendChild(table);
            p0.hasContent = true;
            return;
        }
        let p = ensurePage();
        let tbl = makeTableShell(table);
        p.art.appendChild(tbl);
        let rowsHere = 0;

        let idx = 0;
        while (idx < rows.length) {
            const row = rows[idx];
            const usedBefore = usedHeight(p.art);
            tbl.appendChild(row);
            rowsHere++;
            const used = usedHeight(p.art);
            if (used <= avail + 0.6) {
                p.hasContent = true;
                idx++;
                continue;
            }

            // 先尝试把当前行拆到本页剩余空间里（接近 Word 的跨页行效果）
            const remaining = avail - usedBefore;
            if (remaining >= 24) {
                const cont = trySplitRow(row, remaining - 0.4);
                if (cont) {
                    if (usedHeight(p.art) <= avail + 0.6) {
                        p.hasContent = true;
                        rows.splice(idx + 1, 0, cont);
                        p = newPage();
                        tbl = makeTableShell(table);
                        p.art.appendChild(tbl);
                        rowsHere = 0;
                        idx++;
                        continue;
                    }
                    restoreRow(row, cont);
                }
            }

            // 拆不动：整行移到下一页
            tbl.removeChild(row);
            rowsHere--;
            if (rowsHere === 0) {
                if (p.art.children.length === 1) {
                    // 新页第一行自身就比整页高：硬塞，避免死循环
                    tbl.appendChild(row);
                    rowsHere = 1;
                    p.hasContent = true;
                    idx++;
                    continue;
                }
                p.art.removeChild(tbl);
                p.hasContent = p.art.children.length > 0;
                p = newPage();
                tbl = makeTableShell(table);
                p.art.appendChild(tbl);
                continue;
            }

            fixRowSpanBoundary(tbl, row, rowsHere);
            p.hasContent = true;
            p = newPage();
            tbl = makeTableShell(table);
            p.art.appendChild(tbl);
            rowsHere = 0;
        }
        p.hasContent = true;
    }

    function ensurePage() {
        return cur || newPage();
    }

    try {
        for (const node of stream) {
            if (node.nodeType === Node.TEXT_NODE) {
                if (!node.textContent || !node.textContent.trim()) continue;
            }
            if (node.nodeType === Node.ELEMENT_NODE && node.localName === "table") {
                paginateTable(node);
                continue;
            }
            let p = ensurePage();
            p.art.appendChild(node);
            const used = usedHeight(p.art);
            if (used > avail + 0.6 && p.art.children.length > 1) {
                p.art.removeChild(node);
                p = newPage();
                p.art.appendChild(node);
            }
            p.hasContent = true;
        }

        if (!pages.length) newPage();

        // attach footnotes/extras to the last page
        if (extras.length) {
            const last = pages[pages.length - 1].page;
            for (const ex of extras) last.appendChild(ex);
        }
        wrapper.removeChild(sec);
    } catch (e) {
        // 分页出错：撤掉已经插入的页面，保留 docx-preview 原始渲染
        for (const pg of pages) {
            if (pg.page.parentNode) pg.page.parentNode.removeChild(pg.page);
        }
        throw e;
    }
}

function isBlankSection(sec) {
    const art = childrenOf(sec, "article")[0];
    if (!art) return true;
    if (art.querySelector("img, table, svg, canvas, object, video, iframe")) return false;
    return !art.textContent.replace(/[\s\u00a0\u200b]/g, "");
}

export function paginateDocx(container) {
    const wrapper = container.querySelector(".docx-wrapper");
    if (!wrapper) return 0;
    const sections = childrenOf(wrapper).filter((el) => el.classList && el.classList.contains("docx"));
    for (const sec of sections) paginateSection(sec);
    // 末尾空段落常被挤成一张空白页（Word 里不显示）
    const pages = childrenOf(wrapper).filter((el) => el.classList && el.classList.contains("docx"));
    while (pages.length > 1 && isBlankSection(pages[pages.length - 1])) {
        const blank = pages.pop();
        if (blank.parentNode) blank.parentNode.removeChild(blank);
    }
    return pages.length;
}
