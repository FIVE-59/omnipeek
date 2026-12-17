<#
造真实的老式 Office 样本（.doc / .xls），用于本地测试集。
这些是 OLE 二进制，无法凭空生成，只能借本机 Office。

安全前提：**只要有可见的 Word/Excel 在运行就直接跳过**，绝不碰你正在编辑的文档。
PowerPoint 不做（它的 COM 不能隐藏，容易留窗口/卡住）。

  powershell -ExecutionPolicy Bypass -File scripts\make-office-samples.ps1 -OutDir <目录>
#>

param(
    [Parameter(Mandatory = $true)][string]$OutDir
)

$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force $OutDir | Out-Null

$busy = Get-Process -Name WINWORD, EXCEL -ErrorAction SilentlyContinue |
    Where-Object { $_.MainWindowTitle -ne '' }
if ($busy) {
    Write-Host "skip: 本机 Word/Excel 正在使用（$($busy[0].MainWindowTitle)）"
    exit 0
}

function Release-Com($obj) {
    if ($null -ne $obj) {
        try { [System.Runtime.InteropServices.Marshal]::ReleaseComObject($obj) | Out-Null } catch { }
    }
}

# ---------------------------------------------------------------- Word .doc
$docPath = Join-Path $OutDir 'sample.doc'
$word = $null
try {
    $word = New-Object -ComObject Word.Application
    $word.Visible = $false
    $word.DisplayAlerts = 0
    $word.AutomationSecurity = 3
    $doc = $word.Documents.Add()
    $doc.Content.Text = "OmniPeek 老式 Word 样本`r`n这是 97-2003 二进制格式，走 Office COM 转 PDF。"
    $doc.SaveAs2($docPath, 0)  # wdFormatDocument = 0
    $doc.Close($false)
    Release-Com $doc
    Write-Host "doc: $docPath"
} catch {
    Write-Warning "Word 样本生成失败：$_"
} finally {
    if ($word) { try { $word.Quit() } catch { } ; Release-Com $word }
}

# ---------------------------------------------------------------- Excel .xls
$xlsPath = Join-Path $OutDir 'sample.xls'
$excel = $null
try {
    $excel = New-Object -ComObject Excel.Application
    $excel.Visible = $false
    $excel.DisplayAlerts = $false
    $wb = $excel.Workbooks.Add()
    $ws = $wb.Worksheets.Item(1)
    $ws.Name = '数据'
    $ws.Cells.Item(1, 1) = '姓名'
    $ws.Cells.Item(1, 2) = '部门'
    $ws.Cells.Item(1, 3) = '工时'
    $ws.Cells.Item(2, 1) = '陈嘉禾'
    $ws.Cells.Item(2, 2) = '前端组'
    $ws.Cells.Item(2, 3) = 176.5
    $ws.Cells.Item(3, 1) = '林知远'
    $ws.Cells.Item(3, 2) = '后端组'
    $ws.Cells.Item(3, 3) = 184
    $wb.SaveAs($xlsPath, 56)  # xlExcel8 = 56
    $wb.Close($false)
    Release-Com $ws
    Release-Com $wb
    Write-Host "xls: $xlsPath"
} catch {
    Write-Warning "Excel 样本生成失败：$_"
} finally {
    if ($excel) { try { $excel.Quit() } catch { } ; Release-Com $excel }
}

Get-ChildItem $OutDir -File |
    Where-Object { $_.Extension -in '.doc', '.xls' } |
    Select-Object Name, @{ n = 'KB'; e = { [math]::Round($_.Length / 1KB, 1) } } |
    Format-Table -AutoSize
