# Regenerates THIRD-PARTY-NOTICES.md and licenses/ from the actual dependencies.
#
# Run from anywhere:
#   powershell -ExecutionPolicy Bypass -File scripts\gen-licenses.ps1
#
# Why: OmniPeek is Apache-2.0 and statically links / bundles many third-party
# libraries. Apache-2.0 section 4 asks us to keep their notices when we
# redistribute; MIT/BSD ask the same. This script copies every dependency's
# LICENSE/NOTICE file verbatim and writes the summary table.

param([string]$Root = (Split-Path -Parent $PSScriptRoot))

$ErrorActionPreference = 'Stop'
$app = Join-Path $Root 'app'
$frontend = Join-Path $app 'frontend'
$out = Join-Path $Root 'licenses'

Remove-Item $out -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force $out | Out-Null

function Get-LicenseFiles([string]$dir) {
    if (-not (Test-Path $dir)) { return @() }
    return @(Get-ChildItem $dir -File -ErrorAction SilentlyContinue |
        Where-Object { $_.Name -match '^(LICEN[SC]E|COPYING|NOTICE|PATENTS|UNLICENSE)' })
}

function Detect-License([string]$dir) {
    $f = Get-LicenseFiles $dir | Where-Object { $_.Name -match '^(LICEN[SC]E|COPYING)' } | Select-Object -First 1
    if (-not $f) { return 'no license file in module' }
    $t = Get-Content $f.FullName -Raw -ErrorAction SilentlyContinue
    if ($t -match 'DO WHAT THE FUCK YOU WANT') { return 'WTFPL' }
    if ($t -match 'SPDX-License-Identifier: Unlicense OR BSD-3-Clause') { return 'Unlicense OR BSD-3-Clause' }
    if ($t -match 'SPDX-License-Identifier') {
        $m = [regex]::Match($t, 'SPDX-License-Identifier:\s*(.+)')
        if ($m.Success) { return $m.Groups[1].Value.Trim() }
    }
    # freetype-go / golang/freetype：FTL 或 GPL-2.0+ 二选一，我们选 FTL
    if ($t -match 'FreeType License' -and $t -match 'GNU General Public License') { return 'FTL OR GPL-2.0+ (chose FTL)' }
    if ($t -match 'GNU LESSER GENERAL PUBLIC LICENSE') {
        if ($t -match 'Version 3') { return 'LGPL-3.0' }
        return 'LGPL-2.1'
    }
    # MPL 的正文里会提到 GNU 二级许可，所以 MPL 必须先于 GPL 判断
    if ($t -match 'Mozilla Public License') { return 'MPL-2.0' }
    if ($t -match 'Apache License') { return 'Apache-2.0' }
    if ($t -match 'GNU (AFFERO )?GENERAL PUBLIC LICENSE') { return 'GPL' }
    if ($t -match 'Permission is hereby granted, free of charge') { return 'MIT' }
    if ($t -match 'Redistribution and use in source and binary forms') {
        if ($t -match 'Neither the name') { return 'BSD-3-Clause' }
        return 'BSD-2-Clause'
    }
    if ($t -match 'Permission to use, copy, modify, and(/or| or) distribute') { return 'ISC' }
    if ($t -match 'The Unlicense') { return 'Unlicense' }
    return 'see license files'
}

function Copy-Licenses([string]$srcDir, [string]$targetDir) {
    $files = Get-LicenseFiles $srcDir
    if ($files.Count -eq 0) { return $false }
    New-Item -ItemType Directory -Force $targetDir | Out-Null
    foreach ($f in $files) { Copy-Item $f.FullName (Join-Path $targetDir $f.Name) -Force }
    return $true
}

$rows = New-Object System.Collections.Generic.List[object]

# ---------------------------------------------------------------- Go modules
$env:PATH = "$env:USERPROFILE\go\bin;$env:PATH"
Push-Location $app
try {
    $mods = & go list -m -f '{{.Path}}|{{.Version}}|{{.Dir}}' all 2>$null
} finally {
    Pop-Location
}

foreach ($line in $mods) {
    $parts = $line -split '\|'
    if ($parts.Count -lt 3) { continue }
    $path, $version, $dir = $parts[0], $parts[1], $parts[2]
    if ($path -eq 'OmniPeek' -or -not $dir) { continue }
    $safe = $path -replace '[\\/:*?"<>|]', '_'
    $copied = Copy-Licenses $dir (Join-Path $out "go/$safe@$version")
    $rows.Add([pscustomobject]@{
        Ecosystem = 'Go'
        Name      = $path
        Version   = $version
        License   = (Detect-License $dir)
        Files     = $(if ($copied) { "licenses/go/$safe@$version/" } else { '' })
    })
}

# ------------------------------------------------------------ npm packages
$modules = Join-Path $frontend 'node_modules'
$pkgDirs = @()
if (Test-Path $modules) {
    $pkgDirs += Get-ChildItem $modules -Directory -ErrorAction SilentlyContinue | Where-Object { $_.Name -notlike '.*' }
    foreach ($scope in (Get-ChildItem $modules -Directory -ErrorAction SilentlyContinue | Where-Object { $_.Name -like '@*' })) {
        $pkgDirs += Get-ChildItem $scope.FullName -Directory -ErrorAction SilentlyContinue
    }
}

foreach ($dir in $pkgDirs) {
    $manifest = Join-Path $dir.FullName 'package.json'
    if (-not (Test-Path $manifest)) { continue }
    try { $pkg = Get-Content $manifest -Raw | ConvertFrom-Json } catch { continue }
    if (-not $pkg.name) { continue }
    $safe = $pkg.name -replace '[\\/:*?"<>|@]', '_'
    $copied = Copy-Licenses $dir.FullName (Join-Path $out "npm/$safe@$($pkg.version)")
    $declared = $pkg.license
    if ($declared -isnot [string]) { $declared = ($declared | ConvertTo-Json -Compress) }
    $rows.Add([pscustomobject]@{
        Ecosystem = 'npm'
        Name      = $pkg.name
        Version   = $pkg.version
        License   = $(if ($declared) { $declared } else { Detect-License $dir.FullName })
        Files     = $(if ($copied) { "licenses/npm/$safe@$($pkg.version)/" } else { '' })
    })
}

# ------------------------------------------------------------------- report
$sb = New-Object System.Text.StringBuilder
[void]$sb.AppendLine('# 第三方组件与许可 / Third-Party Notices')
[void]$sb.AppendLine()
[void]$sb.AppendLine('本项目（OmniPeek）以 **Apache-2.0** 发布。下面列出打包进产物的第三方组件、版本与许可；')
[void]$sb.AppendLine('每个组件的原始许可/版权文件在 `licenses/` 下按 `生态/包@版本/` 存放，可随发行包一起分发。')
[void]$sb.AppendLine()
[void]$sb.AppendLine('> 由 `scripts/gen-licenses.ps1` 生成（读取 `app/go.mod` 与 `app/frontend/node_modules`），依赖变化后请重跑。')
[void]$sb.AppendLine()

foreach ($eco in @('Go', 'npm')) {
    $group = $rows | Where-Object { $_.Ecosystem -eq $eco } | Sort-Object Name
    if (-not $group) { continue }
    [void]$sb.AppendLine("## $eco")
    [void]$sb.AppendLine()
    [void]$sb.AppendLine('| 组件 | 版本 | 许可 | 许可文件 |')
    [void]$sb.AppendLine('|---|---|---|---|')
    foreach ($r in $group) {
        [void]$sb.AppendLine("| ``$($r.Name)`` | $($r.Version) | $($r.License) | $($r.Files) |")
    }
    [void]$sb.AppendLine()
}

[void]$sb.AppendLine('## 系统组件（不随包分发）')
[void]$sb.AppendLine()
[void]$sb.AppendLine('| 组件 | 用途 | 说明 |')
[void]$sb.AppendLine('|---|---|---|')
[void]$sb.AppendLine('| Microsoft Edge WebView2 Runtime | 渲染界面 | Windows 10/11 预装；免费商用 |')
[void]$sb.AppendLine('| Microsoft Office（可选） | doc/xls/ppt/rtf 转换 | 仅调用本机已安装的 Office，不随包分发 |')
[void]$sb.AppendLine('| 7-Zip（可选） | cab/iso/lzh 等解包 | 仅调用本机已安装的 7z.exe/GPL 版本由用户自行安装 |')
[void]$sb.AppendLine('| Windows Shell / WIC | 缩略图、字体枚举 | 操作系统组件 |')
[void]$sb.AppendLine()

$attn = $rows | Where-Object { $_.License -match 'GPL|FTL|no license file|MPL' } | Sort-Object Name
if ($attn) {
    [void]$sb.AppendLine('## 需要留意的许可（copyleft / 双许可）')
    [void]$sb.AppendLine()
    [void]$sb.AppendLine('下列组件不是纯 MIT/BSD/Apache，分发二进制时请注意：')
    [void]$sb.AppendLine()
    foreach ($r in $attn) {
        [void]$sb.AppendLine("- ``$($r.Name)`` $($r.Version) — **$($r.License)**")
    }
    [void]$sb.AppendLine()
    [void]$sb.AppendLine('说明：')
    [void]$sb.AppendLine()
    if ($attn -match 'FTL') {
        [void]$sb.AppendLine('- **FTL OR GPL-2.0+**（`golang/freetype`、`BurntSushi/freetype-go`）：本项目选择 **FreeType License (FTL)** 分支，')
        [void]$sb.AppendLine('  与 Apache-2.0 兼容；FTL 要求在文档中致谢，本文件即承担该义务。')
    }
    if ($attn -match 'LGPL') {
        [void]$sb.AppendLine('- **LGPL**：LGPL 允许与不同许可的程序组合分发，但要求使用者能替换该库；本项目源码公开并提供构建脚本。')
    }
    if ($attn -match 'MPL-2.0|EPL') {
        [void]$sb.AppendLine('- **MPL-2.0 / EPL-2.0**（`golang-lru/v2`、`lightningcss`、`elkjs`）：文件级 copyleft，本项目未修改其源码；')
        [void]$sb.AppendLine('  `lightningcss` 只是构建期依赖，不进入产物。')
    }
    if ($attn -match 'OR') {
        [void]$sb.AppendLine('- **双许可**（`dompurify`、`jszip`、`elkjs`）：分别选用 Apache-2.0 / MIT / EPL-2.0 分支，均为允许商用的许可。')
    }    if ($attn -match 'no license file') {
        [void]$sb.AppendLine('- **缺许可文件**：模块仓库里没有 LICENSE 文件，等同未授权；如要严格合规，应移除对它的依赖。')
    }
}

$noticePath = Join-Path $Root 'THIRD-PARTY-NOTICES.md'
[System.IO.File]::WriteAllText($noticePath, $sb.ToString(), (New-Object System.Text.UTF8Encoding($false)))

$licFileCount = (Get-ChildItem $out -Recurse -File | Measure-Object).Count
Write-Output "wrote THIRD-PARTY-NOTICES.md ($($rows.Count) components) and $licFileCount license files under licenses/"
