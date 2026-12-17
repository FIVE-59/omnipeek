import { PreviewService } from "../../../bindings/OmniPeek/internal/appcore/index.js";

/* 兼容层：一个窗口装多个标签，path 由页面传进来，不再从 URL 里猜。
   方法都在生成的绑定里，直接转发，别再用 Call.ByName 猜名字。 */

export function GetPreview(path) {
    return PreviewService.GetPreview(path);
}

export function ReportLatency(ms, path) {
    return PreviewService.ReportLatency(ms, path);
}

export function HideWindow() {
    return PreviewService.HideWindow();
}

export function ToggleFullscreen() {
    return PreviewService.ToggleFullscreen();
}

export function ExtractArchiveEntry(archivePath, entry) {
    return PreviewService.ExtractArchiveEntry(archivePath, entry);
}

export function SQLiteRows(path, table, offset) {
    return PreviewService.SQLiteRows(path, table, offset);
}

/* 前端异常/关键事件写进同一份日志，方便出问题时只看一个文件 */
export function LogClient(level, msg) {
    try {
        return PreviewService.LogClient(level, msg);
    } catch (e) {
        return Promise.resolve();
    }
}

export function LogPath() {
    return PreviewService.LogPath();
}

export function OpenLogFolder() {
    return PreviewService.OpenLogFolder();
}
