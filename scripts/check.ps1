[CmdletBinding()]
param(
    [switch]$Race
)

$ErrorActionPreference = 'Stop'
$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot '..')
Push-Location $RepoRoot

function Invoke-Checked {
    param(
        [string]$Label,
        [scriptblock]$Action
    )
    Write-Host "==> $Label" -ForegroundColor Cyan
    & $Action
    if ($LASTEXITCODE -ne 0) {
        throw "$Label failed with exit code $LASTEXITCODE"
    }
}

$tmpBuildDir = Join-Path ([System.IO.Path]::GetTempPath()) ("splice-check-" + [guid]::NewGuid().ToString('N'))

try {
    Invoke-Checked 'go vet ./...' {
        go vet ./...
    }

    if ($Race) {
        Invoke-Checked 'go test -race -count=1 -cover ./...' {
            go test -race -count=1 -cover ./...
        }
    } else {
        Invoke-Checked 'go test -count=1 -cover ./...' {
            go test -count=1 -cover ./...
        }
    }

    Write-Host '==> Cross-build 5 release targets' -ForegroundColor Cyan
    New-Item -ItemType Directory -Path $tmpBuildDir -Force | Out-Null
    $targets = @(
        @{ OS = 'linux';   Arch = 'amd64'; Bin = 'splice-linux-amd64' },
        @{ OS = 'linux';   Arch = 'arm64'; Bin = 'splice-linux-arm64' },
        @{ OS = 'darwin';  Arch = 'amd64'; Bin = 'splice-darwin-amd64' },
        @{ OS = 'darwin';  Arch = 'arm64'; Bin = 'splice-darwin-arm64' },
        @{ OS = 'windows'; Arch = 'amd64'; Bin = 'splice-windows-amd64.exe' }
    )

    $origCgo = $env:CGO_ENABLED
    $origOs  = $env:GOOS
    $origArch = $env:GOARCH
    try {
        $env:CGO_ENABLED = '0'
        foreach ($t in $targets) {
            $env:GOOS = $t.OS
            $env:GOARCH = $t.Arch
            $outPath = Join-Path $tmpBuildDir $t.Bin
            go build -trimpath -ldflags='-s -w' -o $outPath ./cmd/splice
            if ($LASTEXITCODE -ne 0) {
                throw "cross-build failed for $($t.OS)/$($t.Arch)"
            }
        }
    } finally {
        $env:CGO_ENABLED = $origCgo
        $env:GOOS = $origOs
        $env:GOARCH = $origArch
    }

    Write-Host '==> Privacy & artifact hygiene scan' -ForegroundColor Cyan
    $files = @(git ls-files --cached --others --exclude-standard)
    if ($LASTEXITCODE -ne 0) {
        throw 'git ls-files failed'
    }

    $violations = New-Object System.Collections.Generic.List[string]
    $secretRegex = '(sk-proj-|ghp_[A-Za-z0-9]{10,}|gho_[A-Za-z0-9]{10,}|AIzaSy[A-Za-z0-9_-]{10,})'
    $userPathRegex = '(?i)(?:[A-Z]:\\Users\\|/Users/)([^\\/\s"''`]+)'
    $safeUsers = @('me', 'user', 'alice', 'bob', 'dev', 'example', 'runner', 'you')

    foreach ($rel in $files) {
        $norm = $rel -replace '\\', '/'
        if ($norm -eq 'scripts/check.ps1' -or $norm -eq 'scripts/check.sh') {
            continue
        }
        if ($norm -match '\.(exe|db|db-wal|db-shm)$' -or $norm -eq 'coverage.out' -or $norm -match '(^|/)\.splice(/|$)') {
            $violations.Add("Forbidden artifact file in repo: $norm")
            continue
        }
        $fullPath = Join-Path $RepoRoot $rel
        if (-not (Test-Path -LiteralPath $fullPath -PathType Leaf)) {
            continue
        }
        $lines = Get-Content -LiteralPath $fullPath -ErrorAction SilentlyContinue
        for ($i = 0; $i -lt $lines.Count; $i++) {
            $line = $lines[$i]
            if ($line -match $secretRegex) {
                $violations.Add("${norm}:$($i + 1): potential secret token ($($Matches[1]))")
            }
            $mAll = [regex]::Matches($line, $userPathRegex)
            foreach ($m in $mAll) {
                $uname = $m.Groups[1].Value.ToLowerInvariant()
                if ($safeUsers -notcontains $uname) {
                    $violations.Add("${norm}:$($i + 1): non-placeholder machine user path ($($m.Value))")
                }
            }
        }
    }

    if ($violations.Count -gt 0) {
        $violations | ForEach-Object { Write-Error $_ -ErrorAction Continue }
        throw "Privacy/hygiene scan failed with $($violations.Count) violation(s)"
    }

    Write-Host 'All splice check gates passed!' -ForegroundColor Green
} finally {
    if (Test-Path -LiteralPath $tmpBuildDir) {
        Remove-Item -LiteralPath $tmpBuildDir -Recurse -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
