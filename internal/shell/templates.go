package shell

import (
	"fmt"
	"strings"
)

const (
	MarkerStart = "# >>> divinapp initialize >>>"
	MarkerEnd   = "# <<< divinapp initialize <<<"
)

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// RenderScript returns the shell integration script for zsh, bash, powershell, or cmd.
func RenderScript(shellName, binaryPath string) (string, error) {
	switch NormalizeShell(shellName) {
	case "zsh", "bash":
		return renderPOSIX(binaryPath), nil
	case "powershell":
		return renderPowerShell(binaryPath), nil
	case "cmd":
		return renderCmdWrapper(binaryPath), nil
	default:
		return "", fmt.Errorf("unsupported shell: %s", shellName)
	}
}

func renderPOSIX(binaryPath string) string {
	binExpr := "command -v divinapp 2>/dev/null"
	if strings.TrimSpace(binaryPath) != "" {
		quoted := shQuote(binaryPath)
		binExpr = fmt.Sprintf(`if [ -x %s ]; then printf '%%s\n' %s; else command -v divinapp 2>/dev/null; fi`, quoted, quoted)
	}

	return fmt.Sprintf(`%s
cd() {
  if [ ! -t 0 ] || [ ! -t 1 ]; then
    builtin cd "$@"
    return $?
  fi

  local _dv_bin
  _dv_bin="$(%s)"
  if [ -z "$_dv_bin" ]; then
    builtin cd "$@"
    return $?
  fi

  if [ "$#" -gt 0 ]; then
    case "$1" in
      -|-[LP]*|--*)
        builtin cd "$@"
        local _dv_rc=$?
        if [ "$_dv_rc" -eq 0 ]; then
          "$_dv_bin" --record "$PWD" >/dev/null 2>&1 || true
        fi
        return "$_dv_rc"
        ;;
    esac

    if [ "$#" -eq 1 ] && [ -d "$1" ]; then
      builtin cd -- "$1"
      local _dv_rc=$?
      if [ "$_dv_rc" -eq 0 ]; then
        "$_dv_bin" --record "$PWD" >/dev/null 2>&1 || true
      fi
      return "$_dv_rc"
    fi

    local _dv_old_ifs="$IFS"
    IFS=' '
    local _dv_joined="$*"
    IFS="$_dv_old_ifs"

    if [ -d "$_dv_joined" ]; then
      builtin cd -- "$_dv_joined"
      local _dv_rc=$?
      if [ "$_dv_rc" -eq 0 ]; then
        "$_dv_bin" --record "$PWD" >/dev/null 2>&1 || true
      fi
      return "$_dv_rc"
    fi
  fi

  local _dv_tmp
  _dv_tmp="$(mktemp "${TMPDIR:-/tmp}/divinapp.XXXXXX")" || {
    builtin cd "$@"
    return $?
  }

  if [ "$#" -gt 0 ]; then
    local _dv_old_ifs="$IFS"
    IFS=' '
    local _dv_query="$*"
    IFS="$_dv_old_ifs"
    "$_dv_bin" --out-file "$_dv_tmp" --query "$_dv_query"
  else
    "$_dv_bin" --out-file "$_dv_tmp"
  fi
  local _dv_rc=$?

  local _dv_target=""
  if [ "$_dv_rc" -eq 0 ] && [ -s "$_dv_tmp" ]; then
    IFS= read -r _dv_target < "$_dv_tmp" || true
  fi
  rm -f "$_dv_tmp"

  if [ -n "$_dv_target" ] && [ -d "$_dv_target" ]; then
    builtin cd -- "$_dv_target"
    return $?
  fi
  return 0
}
%s`, MarkerStart, binExpr, MarkerEnd)
}

func renderPowerShell(binaryPath string) string {
	binCheck := `$dvBin = (Get-Command divinapp -ErrorAction SilentlyContinue | Select-Object -First 1).Source`
	if strings.TrimSpace(binaryPath) != "" {
		quoted := psQuote(binaryPath)
		binCheck = fmt.Sprintf(`$dvBin = %s
if (-not (Test-Path -LiteralPath $dvBin)) {
    $dvBin = (Get-Command divinapp -ErrorAction SilentlyContinue | Select-Object -First 1).Source
}`, quoted)
	}

	return fmt.Sprintf(`%s
Remove-Item Alias:cd -Force -ErrorAction SilentlyContinue
function global:cd {
    if (-not [Environment]::UserInteractive -or [Console]::IsInputRedirected -or [Console]::IsOutputRedirected) {
        Microsoft.PowerShell.Management\Set-Location @args
        return
    }

    %s
    if (-not $dvBin) {
        Microsoft.PowerShell.Management\Set-Location @args
        return
    }

    if ($args.Count -gt 0) {
        $first = [string]$args[0]
        if ($first -eq '-' -or $first -eq '+' -or $first.StartsWith('-')) {
            Microsoft.PowerShell.Management\Set-Location @args
            if ($?) {
                & $dvBin --record (Get-Location).ProviderPath *> $null
            }
            return
        }

        $joined = ($args -join ' ')
        if ($joined -eq '~') {
            Microsoft.PowerShell.Management\Set-Location -LiteralPath $HOME
            if ($?) {
                & $dvBin --record (Get-Location).ProviderPath *> $null
            }
            return
        }

        if (Test-Path -LiteralPath $joined -PathType Container) {
            Microsoft.PowerShell.Management\Set-Location -LiteralPath $joined
            if ($?) {
                & $dvBin --record (Get-Location).ProviderPath *> $null
            }
            return
        }

        if ($args.Count -eq 1 -and (Test-Path -Path $first -PathType Container)) {
            Microsoft.PowerShell.Management\Set-Location -Path $first
            if ($?) {
                & $dvBin --record (Get-Location).ProviderPath *> $null
            }
            return
        }
    }

    $tmpFile = [System.IO.Path]::GetTempFileName()
    try {
        if ($args.Count -gt 0) {
            $query = ($args -join ' ')
            & $dvBin --out-file $tmpFile --query $query
        } else {
            & $dvBin --out-file $tmpFile
        }
        if ($LASTEXITCODE -eq 0 -and (Test-Path -LiteralPath $tmpFile)) {
            $target = (Get-Content -LiteralPath $tmpFile -Raw -Encoding UTF8)
            if ($target) {
                $target = $target.Trim()
                if ($target -and (Test-Path -LiteralPath $target -PathType Container)) {
                    Microsoft.PowerShell.Management\Set-Location -LiteralPath $target
                }
            }
        }
    } finally {
        Remove-Item -LiteralPath $tmpFile -Force -ErrorAction SilentlyContinue
    }
}
%s`, MarkerStart, binCheck, MarkerEnd)
}

func renderCmdWrapper(binaryPath string) string {
	bin := "divinapp.exe"
	if strings.TrimSpace(binaryPath) != "" {
		bin = binaryPath
	}
	return fmt.Sprintf(`@echo off
setlocal
set "_DV_BIN=%s"
if not exist "%%_DV_BIN%%" set "_DV_BIN=divinapp"

if "%%~1"=="" goto :launch_empty
if "%%~1"=="-" (
  endlocal & cd /d "%%~1"
  exit /b
)
if exist "%%*\*" (
  endlocal & cd /d "%%*" & "%%_DV_BIN%%" --record "%%CD%%" >nul 2>&1
  exit /b
)
if exist "%%~1\*" (
  endlocal & cd /d "%%~1" & "%%_DV_BIN%%" --record "%%CD%%" >nul 2>&1
  exit /b
)

set "_DV_TMP=%%TEMP%%\divinapp_%%RANDOM%%_%%RANDOM%%.tmp"
"%%_DV_BIN%%" --out-file "%%_DV_TMP%%" --query "%%*"
goto :apply

:launch_empty
set "_DV_TMP=%%TEMP%%\divinapp_%%RANDOM%%_%%RANDOM%%.tmp"
"%%_DV_BIN%%" --out-file "%%_DV_TMP%%"

:apply
set "_DV_TARGET="
if exist "%%_DV_TMP%%" (
  set /p _DV_TARGET=<"%%_DV_TMP%%"
  del /q "%%_DV_TMP%%" >nul 2>&1
)
if defined _DV_TARGET (
  endlocal & cd /d "%%_DV_TARGET%%"
  exit /b
)
endlocal
`, bin)
}

func renderCmdInit(cdCmdPath string) string {
	return fmt.Sprintf(`@echo off
doskey cd="%s" $*
`, cdCmdPath)
}
