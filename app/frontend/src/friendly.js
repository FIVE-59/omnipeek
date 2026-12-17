/* 把底层库的原始报错翻译成能看懂的一句话。
   前端页面（docx/sheet/epub/md/…）都走这里，别再往界面上抛
   “End of data reached (data length = 0, asked index = 4); Corrupted zip ?” 这种。 */

const RULES = [
    // zip / docx / xlsx / epub / odf / xmind
    [/corrupt|central directory|end of data|invalid zip|not a zip|zip:|unexpected end/i,
        "文件内容不完整或已损坏（解压失败），可能没下载/保存完整"],
    // 文本类
    [/unexpected token|json\.parse|invalid json/i, "文件内容不是有效的 JSON"],
    [/xml|parse error/i, "文件内容不是有效的 XML"],
    // 网络 / 生命周期
    [/http 404|not found/i, "文件读不到了（可能已被移动、重命名或删除）"],
    [/http 403|forbidden/i, "没有权限读取这个文件"],
    [/failed to fetch|networkerror/i, "读取文件失败（文件可能已被占用或删除）"],
    // 资源
    [/out of memory|allocation failed/i, "文件太大，内存不够"],
];

export function friendlyErr(err, fallback = "未知错误") {
    const raw = String((err && err.message) || err || "").trim();
    if (!raw) return fallback;
    for (const [re, msg] of RULES) {
        if (re.test(raw)) return msg;
    }
    // 没命中规则就原样返回，但截断，别让一行英文占满卡片
    return raw.length > 160 ? raw.slice(0, 157) + "…" : raw;
}
