<#
一条命令跑完所有检查。CI 里也可以直接调这个脚本。

  powershell -ExecutionPolicy Bypass -File scripts\check.ps1
  powershell -ExecutionPolicy Bypass -File scripts\check.ps1 -WithTestSet

-Optional:
  -WithTestSet   跑全格式测试集（需要先生成 testSet，见 app/cmd/gentestset）
#>

param(
    [switch]$WithTestSet
)

# 原生命令（go/npm/tar）会把 stderr 当错误抛出来，用 Stop 会误判；这里靠退出码判断
$ErrorActionPreference = 'Continue'
$root = Split-Path -Parent $PSScriptRoot
$app = Join-Path $root 'app'

# Go 和 Git 的 uname/tail 都进 PATH（Taskfile 依赖）
$userGoBin = Join-Path $env:USERPROFILE 'go\bin'
$goBin = $userGoBin
if (-not (Test-Path (Join-Path $goBin 'go.exe'))) { $goBin = 'C:\Program Files\Go\bin' }
$gitUsrBin = 'D:\software\Git\usr\bin'
if (-not (Test-Path (Join-Path $gitUsrBin 'uname.exe'))) { $gitUsrBin = 'C:\Program Files\Git\usr\bin' }
$extra = @($userGoBin, $goBin, $gitUsrBin) | Where-Object { Test-Path $_ } | Select-Object -Unique
$env:PATH = (($extra -join ';') + ';' + $env:PATH)

$script:failed = @()

function Step($name, [scriptblock]$body) {
    Write-Host ""
    Write-Host "== $name" -ForegroundColor Cyan
    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    try {
        & $body
        if ($LASTEXITCODE -ne 0) {
            $script:failed += "$name (exit $LASTEXITCODE)"
            Write-Host "FAIL $name" -ForegroundColor Red
        } else {
            Write-Host ("PASS {0} ({1:N1}s)" -f $name, $sw.Elapsed.TotalSeconds) -ForegroundColor Green
        }
    } catch {
        $script:failed += "$name ($_)"
        Write-Host "FAIL ${name}: $_" -ForegroundColor Red
    }
}

Push-Location $app
try {
    Step "gofmt" {
        $out = & gofmt -l . 2>&1
        if ($out) { Write-Host $out; $global:LASTEXITCODE = 1 } else { $global:LASTEXITCODE = 0 }
    }

    Step "go vet（已知 2 条 unsafe.Pointer 提示不算失败）" {
        $out = (& go vet ./... 2>&1 | Out-String)
        $lines = $out -split "`r?`n"
        $bad = $lines | Where-Object { $_ -match '\.go:\d+' -and $_ -notmatch 'unsafe\.Pointer' }
        if ($bad) { $bad | Write-Host; $global:LASTEXITCODE = 1 } else { $global:LASTEXITCODE = 0 }
    }

    Step "go build ./..." {
        & go build ./...
    }

    Step "go test ./..." {
        & go test ./... -count=1
    }

    if ($WithTestSet) {
        $set = Join-Path $root 'testSet'
        if (-not (Test-Path (Join-Path $set 'manifest.json'))) {
            Step "生成 testSet" { & go run ./cmd/gentestset }
        }
        $env:OMNIPEEK_TESTSET = $set
        Step "全格式测试集" { & go test . -run TestTestSet -count=1 }
        Remove-Item Env:OMNIPEEK_TESTSET -ErrorAction SilentlyContinue
    }

    Step "前端构建" {
        Push-Location (Join-Path $app 'frontend')
        try { & npm run build } finally { Pop-Location }
    }
} finally {
    Pop-Location
}

Write-Host ""
if ($script:failed.Count -gt 0) {
    Write-Host "检查未通过：" -ForegroundColor Red
    $script:failed | ForEach-Object { Write-Host "  - $_" -ForegroundColor Red }
    exit 1
}
Write-Host "全部通过。" -ForegroundColor Green
exit 0
