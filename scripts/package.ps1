# 打包：版本号以 app/build/windows/info.json 的 product_version 为准。
# 同一个版本不允许重复打包，防止出现两个同名但内容不同的包。
#
# 用法：
#   powershell -ExecutionPolicy Bypass -File scripts\package.ps1
#   powershell -ExecutionPolicy Bypass -File scripts\package.ps1 -SkipBuild
#
# 升版本时要一起改：
#   app/build/windows/info.json (file_version / product_version)
#   app/internal/appcore/settings.go (AppVersion)
#   app/frontend/package.json  (version)
#   README.md + CHANGELOG.md             (版本说明)

param(
    [switch]$SkipBuild,
    [string]$Notes = "体验与稳定性改进", # update.json 里的更新说明，发版前可改
    [string]$GitHubRepo = "https://github.com/FIVE-59/omnipeek" # 备用下载源（GitHub 仓库地址）
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$app = Join-Path $root 'app'

$info = Get-Content (Join-Path $app 'build\windows\info.json') -Raw -Encoding UTF8 | ConvertFrom-Json
$ver = $info.fixed.product_version
if (-not $ver) { throw 'info.json 里没有 product_version' }

$zip = Join-Path $root "release\OmniPeek-$ver-win-x64.zip"
if (Test-Path $zip) {
    throw "OmniPeek $ver 已经打过包了；先升版本再打（info.json / settings.go / package.json / README.md）"
}

if (-not $SkipBuild) {
    # 不写死本机路径：go.exe 与 wails3 可能不在同一个 bin 里，两个都要进 PATH
    $userGoBin = Join-Path $env:USERPROFILE 'go\bin'
    $goBin = $userGoBin
    if (-not (Test-Path (Join-Path $goBin 'go.exe'))) { $goBin = 'C:\Program Files\Go\bin' }
    $gitUsrBin = 'D:\software\Git\usr\bin'
    if (-not (Test-Path (Join-Path $gitUsrBin 'uname.exe'))) { $gitUsrBin = 'C:\Program Files\Git\usr\bin' }
    $extra = @($userGoBin, $goBin, $gitUsrBin) | Where-Object { Test-Path $_ } | Select-Object -Unique
    $env:PATH = (($extra -join ';') + ';' + $env:PATH)
    if (-not (Get-Command wails3 -ErrorAction SilentlyContinue)) { throw 'wails3 不在 PATH 里：请先 go install github.com/wailsapp/wails/v3/cmd/wails3@latest' }
    Push-Location $app
    try {
        wails3 build
        if ($LASTEXITCODE -ne 0) { throw 'wails3 build failed' }
    } finally {
        Pop-Location
    }
}

$dir = Join-Path $root "release\OmniPeek-$ver"
if (Test-Path $dir) { Remove-Item $dir -Recurse -Force }
New-Item -ItemType Directory -Force $dir | Out-Null
Copy-Item (Join-Path $app 'bin\omnipeek.exe') (Join-Path $dir 'OmniPeek.exe') -Force

$readme = Get-Content (Join-Path $PSScriptRoot 'release-readme.txt') -Raw -Encoding UTF8
Set-Content -Encoding UTF8 (Join-Path $dir 'README.txt') ($readme -replace '\{\{VERSION\}\}', $ver)
Copy-Item (Join-Path $PSScriptRoot 'launcher.bat') (Join-Path $dir '启动（不写自启）.bat') -Force

# Apache-2.0 第 4 条：分发时必须带上许可证与第三方声明
foreach ($name in 'LICENSE', 'NOTICE', 'THIRD-PARTY-NOTICES.md') {
    $src = Join-Path $root $name
    if (Test-Path $src) { Copy-Item $src (Join-Path $dir $name) -Force }
}
$licDir = Join-Path $root 'licenses'
if (Test-Path $licDir) { Copy-Item $licDir (Join-Path $dir 'licenses') -Recurse -Force }

Compress-Archive -Path "$dir\*" -DestinationPath $zip -Force

$hash = (Get-FileHash $zip -Algorithm SHA256).Hash
$mb = [math]::Round((Get-Item $zip).Length / 1MB, 2)
Write-Host "packaged: $zip ($mb MB)"
Write-Host "sha256:   $hash"

# ---- 安装包（Inno Setup）+ 应用内更新清单 update.json ----
# Inno Setup 不在时只跳过 setup.exe，zip 照常产出。
$iscc = @(
    (Join-Path $env:LOCALAPPDATA 'Programs\Inno Setup 6\ISCC.exe')
    'C:\Program Files (x86)\Inno Setup 6\ISCC.exe'
    'C:\Program Files\Inno Setup 6\ISCC.exe'
) | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $iscc) {
    Write-Host 'skip setup.exe: 未找到 Inno Setup 6（winget install JRSoftware.InnoSetup 后重跑）'
    exit 0
}
$setup = Join-Path $root "release\OmniPeek-$ver-setup.exe"
if (Test-Path $setup) { throw "OmniPeek $ver 的 setup.exe 已经存在；先升版本再打" }
& $iscc "/DMyAppVersion=$ver" (Join-Path $PSScriptRoot 'setup.iss')
if ($LASTEXITCODE -ne 0) { throw 'ISCC 编译 setup.iss 失败' }
$setupHash = (Get-FileHash $setup -Algorithm SHA256).Hash
$setupMb = [math]::Round((Get-Item $setup).Length / 1MB, 2)
Write-Host "packaged: $setup ($setupMb MB)"
Write-Host "sha256:   $setupHash"

# update.json：发版时把它提交到仓库根，setup.exe 同时传 Gitee / GitHub Releases（tag v<版本>）
# url 给旧版客户端兼容（Gitee 主地址）；urls 是新版多源列表，按顺序回退。
$giteeURL  = "https://gitee.com/FIVE59/omnipeek/releases/download/v$ver/OmniPeek-$ver-setup.exe"
$githubURL = "$($GitHubRepo.TrimEnd('/'))/releases/download/v$ver/OmniPeek-$ver-setup.exe"
$updateJson = [ordered]@{
    version = $ver
    notes   = $Notes
    url     = $giteeURL
    urls    = @($giteeURL, $githubURL)
    sha256  = $setupHash.ToLower()
} | ConvertTo-Json
# 无 BOM 写出（PS5 的 -Encoding UTF8 会带 BOM，Go 的 json 解码不认）
[System.IO.File]::WriteAllText((Join-Path $dir 'update.json'), $updateJson, (New-Object System.Text.UTF8Encoding($false)))
Write-Host "update.json -> $dir（提交到 Gitee/GitHub 仓库根 + setup 传两处 Release 即启用应用内更新）"
exit 0
