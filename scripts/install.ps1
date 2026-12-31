$ErrorActionPreference = "Stop"

$Repo = "helvinho/clearpath"
$InstallDir = if ($env:CLEARPATH_INSTALL_DIR) { $env:CLEARPATH_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "clearpath" }
$BinPath = Join-Path $InstallDir "clearpath.exe"

# Bilingual messages: Portuguese for pt* UI cultures, English otherwise.
$IsPt = $false
try { $IsPt = (Get-UICulture).Name -like "pt*" } catch { }

function Say([string]$pt, [string]$en) {
    if ($IsPt) { Write-Host $pt } else { Write-Host $en }
}

$ArchRaw = $env:PROCESSOR_ARCHITECTURE
if ($env:PROCESSOR_ARCHITEW6432) { $ArchRaw = $env:PROCESSOR_ARCHITEW6432 }
$Arch = switch ($ArchRaw) {
    "ARM64" { "arm64" }
    default { "amd64" }
}

$Archive = "clearpath_windows_${Arch}.zip"
$ReleaseBase = "https://github.com/$Repo/releases/latest/download"
$Url = "$ReleaseBase/$Archive"
$ChecksumsUrl = "$ReleaseBase/checksums.txt"
$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("clearpath-install-" + [System.Guid]::NewGuid().ToString("N"))

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
New-Item -ItemType Directory -Force -Path $TmpDir | Out-Null

try {
    Say "▸ Instalando Clear Path (windows/$Arch)..." "▸ Installing Clear Path (windows/$Arch)..."
    $Downloaded = $false
    $ZipPath = Join-Path $TmpDir $Archive
    try {
        Invoke-WebRequest -Uri $Url -OutFile $ZipPath -UseBasicParsing
        $Downloaded = $true
    } catch {
        $Downloaded = $false
    }

    if ($Downloaded) {
        # Integrity check: never extract a release archive that does not match
        # the published SHA-256 in checksums.txt.
        $ChecksumsPath = Join-Path $TmpDir "checksums.txt"
        try {
            Invoke-WebRequest -Uri $ChecksumsUrl -OutFile $ChecksumsPath -UseBasicParsing
        } catch {
            throw $(if ($IsPt) { "Não foi possível obter checksums.txt da release; abortando por segurança." } else { "Could not fetch checksums.txt from the release; aborting for safety." })
        }

        $Expected = $null
        foreach ($Line in Get-Content -LiteralPath $ChecksumsPath) {
            $Parts = $Line.Trim() -split '\s+'
            if ($Parts.Count -ge 2) {
                $Name = $Parts[1].TrimStart('*')
                if ($Name -eq $Archive) {
                    $Expected = $Parts[0].ToLowerInvariant()
                    break
                }
            }
        }
        if (-not $Expected) {
            throw $(if ($IsPt) { "Checksum SHA-256 não encontrado para $Archive em checksums.txt; abortando." } else { "SHA-256 checksum for $Archive not found in checksums.txt; aborting." })
        }
        if ($Expected -notmatch '^[0-9a-f]{64}$') {
            throw $(if ($IsPt) { "Checksum SHA-256 malformado para $Archive em checksums.txt; abortando." } else { "Malformed SHA-256 checksum for $Archive in checksums.txt; aborting." })
        }

        $Actual = (Get-FileHash -LiteralPath $ZipPath -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($Actual -ne $Expected) {
            throw $(if ($IsPt) { "Checksum SHA-256 inválido para $Archive (esperado $Expected, obtido $Actual); abortando." } else { "SHA-256 checksum mismatch for $Archive (expected $Expected, got $Actual); aborting." })
        }
        Say "✓ Checksum SHA-256 verificado." "✓ SHA-256 checksum verified."

        Expand-Archive -Path $ZipPath -DestinationPath $TmpDir -Force
        Copy-Item -Path (Join-Path $TmpDir "clearpath.exe") -Destination $BinPath -Force
        Say "✓ Binário baixado de GitHub Releases." "✓ Binary downloaded from GitHub Releases."
    } else {
        if (Get-Command go -ErrorAction SilentlyContinue) {
            Say "Nenhuma release encontrada ainda — compilando localmente com Go..." "No release found yet — building locally with Go..."
            if ((Test-Path ".\go.mod") -and ((Get-Content ".\go.mod" -Raw) -match "github\.com/helvinho/clearpath")) {
                & go build -o $BinPath ./cmd/clearpath
            } else {
                $SrcDir = Join-Path $TmpDir "src"
                & git clone --depth=1 "https://github.com/$Repo.git" $SrcDir
                Push-Location $SrcDir
                try {
                    & go build -o $BinPath ./cmd/clearpath
                } finally {
                    Pop-Location
                }
            }
            if ($LASTEXITCODE -ne 0) { throw $(if ($IsPt) { "Falha ao compilar com Go." } else { "Go build failed." }) }
            Say "✓ Binário compilado localmente com sucesso." "✓ Binary built locally successfully."
        } else {
            throw $(if ($IsPt) { "Não foi possível baixar uma release e o Go não está instalado. Instale o Go (https://go.dev/dl/) ou aguarde a primeira release." } else { "Could not download a release and Go is not installed. Install Go (https://go.dev/dl/) or wait for the first release." })
        }
    }

    # Atualiza PATH do usuário se necessário
    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $PathParts = if ($UserPath) { $UserPath.Split(';') | Where-Object { $_ -ne "" } } else { @() }
    if ($PathParts -notcontains $InstallDir) {
        $NewPath = ($PathParts + $InstallDir) -join ';'
        [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
        $env:Path = "$env:Path;$InstallDir"
        Say "✓ Adicionado $InstallDir ao PATH do usuário." "✓ Added $InstallDir to the user PATH."
    }

    & $BinPath setup
} finally {
    Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
