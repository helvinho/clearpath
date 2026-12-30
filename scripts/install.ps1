$ErrorActionPreference = "Stop"

$Repo = "helvinho/clearpath"
$InstallDir = if ($env:CLEARPATH_INSTALL_DIR) { $env:CLEARPATH_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "clearpath" }
$BinPath = Join-Path $InstallDir "clearpath.exe"

$ArchRaw = $env:PROCESSOR_ARCHITECTURE
if ($env:PROCESSOR_ARCHITEW6432) { $ArchRaw = $env:PROCESSOR_ARCHITEW6432 }
$Arch = switch ($ArchRaw) {
    "ARM64" { "arm64" }
    default { "amd64" }
}

$Archive = "clearpath_windows_${Arch}.zip"
$Url = "https://github.com/$Repo/releases/latest/download/$Archive"
$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("clearpath-install-" + [System.Guid]::NewGuid().ToString("N"))

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
New-Item -ItemType Directory -Force -Path $TmpDir | Out-Null

try {
    Write-Host "▸ Instalando Clear Path (windows/$Arch)..."
    $Downloaded = $false
    try {
        $ZipPath = Join-Path $TmpDir $Archive
        Invoke-WebRequest -Uri $Url -OutFile $ZipPath -UseBasicParsing
        Expand-Archive -Path $ZipPath -DestinationPath $TmpDir -Force
        Copy-Item -Path (Join-Path $TmpDir "clearpath.exe") -Destination $BinPath -Force
        $Downloaded = $true
        Write-Host "✓ Binário baixado de GitHub Releases."
    } catch {
        $Downloaded = $false
    }

    if (-not $Downloaded) {
        if (Get-Command go -ErrorAction SilentlyContinue) {
            Write-Host "Nenhuma release encontrada ainda — compilando localmente com Go..."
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
            if ($LASTEXITCODE -ne 0) { throw "Falha ao compilar com Go." }
            Write-Host "✓ Binário compilado localmente com sucesso."
        } else {
            throw "Não foi possível baixar uma release e o Go não está instalado. Instale o Go (https://go.dev/dl/) ou aguarde a primeira release."
        }
    }

    # Atualiza PATH do usuário se necessário
    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $PathParts = if ($UserPath) { $UserPath.Split(';') | Where-Object { $_ -ne "" } } else { @() }
    if ($PathParts -notcontains $InstallDir) {
        $NewPath = ($PathParts + $InstallDir) -join ';'
        [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
        $env:Path = "$env:Path;$InstallDir"
        Write-Host "✓ Adicionado $InstallDir ao PATH do usuário."
    }

    & $BinPath setup
} finally {
    Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
