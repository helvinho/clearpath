package shell

import (
	"fmt"
	"strings"
)

const (
	MarkerStart = "# >>> clearpath initialize >>>"
	MarkerEnd   = "# <<< clearpath initialize <<<"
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
	binExpr := "command -v clearpath 2>/dev/null"
	if strings.TrimSpace(binaryPath) != "" {
		quoted := shQuote(binaryPath)
		binExpr = fmt.Sprintf(`if [ -x %s ]; then printf '%%s\n' %s; else command -v clearpath 2>/dev/null; fi`, quoted, quoted)
	}

	return fmt.Sprintf(`%s
cd() {
  if [ ! -t 0 ] || [ ! -t 1 ]; then
    builtin cd "$@"
    return $?
  fi

  local _cp_bin
  _cp_bin="$(%s)"
  if [ -z "$_cp_bin" ]; then
    builtin cd "$@"
    return $?
  fi

  if [ "$#" -gt 0 ]; then
    case "$1" in
      -|-[LP]*|--*)
        builtin cd "$@"
        local _cp_rc=$?
        if [ "$_cp_rc" -eq 0 ]; then
          "$_cp_bin" --record "$PWD" >/dev/null 2>&1 || true
        fi
        return "$_cp_rc"
        ;;
    esac

    if [ "$#" -eq 1 ] && [ -d "$1" ]; then
      builtin cd -- "$1"
      local _cp_rc=$?
      if [ "$_cp_rc" -eq 0 ]; then
        "$_cp_bin" --record "$PWD" >/dev/null 2>&1 || true
      fi
      return "$_cp_rc"
    fi

    local _cp_old_ifs="$IFS"
    IFS=' '
    local _cp_joined="$*"
    IFS="$_cp_old_ifs"

    if [ -d "$_cp_joined" ]; then
      builtin cd -- "$_cp_joined"
      local _cp_rc=$?
      if [ "$_cp_rc" -eq 0 ]; then
        "$_cp_bin" --record "$PWD" >/dev/null 2>&1 || true
      fi
      return "$_cp_rc"
    fi
  fi

  local _cp_tmp
  _cp_tmp="$(mktemp "${TMPDIR:-/tmp}/clearpath.XXXXXX")" || {
    builtin cd "$@"
    return $?
  }

  if [ "$#" -gt 0 ]; then
    local _cp_old_ifs="$IFS"
    IFS=' '
    local _cp_query="$*"
    IFS="$_cp_old_ifs"
    "$_cp_bin" --out-file "$_cp_tmp" --query "$_cp_query"
  else
    "$_cp_bin" --out-file "$_cp_tmp"
  fi
  local _cp_rc=$?

  local _cp_target=""
  if [ "$_cp_rc" -eq 0 ] && [ -s "$_cp_tmp" ]; then
    IFS= read -r _cp_target < "$_cp_tmp" || true
  fi
  rm -f "$_cp_tmp"

  if [ -n "$_cp_target" ] && [ -d "$_cp_target" ]; then
    builtin cd -- "$_cp_target"
    return $?
  fi
  return 0
}
%s`, MarkerStart, binExpr, MarkerEnd)
}

func renderPowerShell(binaryPath string) string {
	binCheck := `$cpBin = (Get-Command clearpath -ErrorAction SilentlyContinue | Select-Object -First 1).Source`
	if strings.TrimSpace(binaryPath) != "" {
		quoted := psQuote(binaryPath)
		binCheck = fmt.Sprintf(`$cpBin = %s
if (-not (Test-Path -LiteralPath $cpBin)) {
    $cpBin = (Get-Command clearpath -ErrorAction SilentlyContinue | Select-Object -First 1).Source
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
    if (-not $cpBin) {
        Microsoft.PowerShell.Management\Set-Location @args
        return
    }

    if ($args.Count -gt 0) {
        $first = [string]$args[0]
        if ($first -eq '-' -or $first -eq '+' -or $first.StartsWith('-')) {
            Microsoft.PowerShell.Management\Set-Location @args
            if ($?) {
                & $cpBin --record (Get-Location).ProviderPath *> $null
            }
            return
        }

        $joined = ($args -join ' ')
        if ($joined -eq '~') {
            Microsoft.PowerShell.Management\Set-Location -LiteralPath $HOME
            if ($?) {
                & $cpBin --record (Get-Location).ProviderPath *> $null
            }
            return
        }

        if (Test-Path -LiteralPath $joined -PathType Container) {
            Microsoft.PowerShell.Management\Set-Location -LiteralPath $joined
            if ($?) {
                & $cpBin --record (Get-Location).ProviderPath *> $null
            }
            return
        }

        if ($args.Count -eq 1 -and (Test-Path -Path $first -PathType Container)) {
            Microsoft.PowerShell.Management\Set-Location -Path $first
            if ($?) {
                & $cpBin --record (Get-Location).ProviderPath *> $null
            }
            return
        }
    }

    $tmpFile = [System.IO.Path]::GetTempFileName()
    try {
        if ($args.Count -gt 0) {
            $query = ($args -join ' ')
            & $cpBin --out-file $tmpFile --query $query
        } else {
            & $cpBin --out-file $tmpFile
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
	bin := "clearpath.exe"
	if strings.TrimSpace(binaryPath) != "" {
		bin = binaryPath
	}
	return fmt.Sprintf(`@echo off
setlocal
set "_CP_BIN=%s"
if not exist "%%_CP_BIN%%" set "_CP_BIN=clearpath"

if "%%~1"=="" goto :launch_empty
if "%%~1"=="-" (
  endlocal & cd /d "%%~1"
  exit /b
)
if exist "%%*\*" (
  endlocal & cd /d "%%*" & "%%_CP_BIN%%" --record "%%CD%%" >nul 2>&1
  exit /b
)
if exist "%%~1\*" (
  endlocal & cd /d "%%~1" & "%%_CP_BIN%%" --record "%%CD%%" >nul 2>&1
  exit /b
)

set "_CP_TMP=%%TEMP%%\clearpath_%%RANDOM%%_%%RANDOM%%.tmp"
"%%_CP_BIN%%" --out-file "%%_CP_TMP%%" --query "%%*"
goto :apply

:launch_empty
set "_CP_TMP=%%TEMP%%\clearpath_%%RANDOM%%_%%RANDOM%%.tmp"
"%%_CP_BIN%%" --out-file "%%_CP_TMP%%"

:apply
set "_CP_TARGET="
if exist "%%_CP_TMP%%" (
  set /p _CP_TARGET=<"%%_CP_TMP%%"
  del /q "%%_CP_TMP%%" >nul 2>&1
)
if defined _CP_TARGET (
  endlocal & cd /d "%%_CP_TARGET%%"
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
