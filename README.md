<p align="center">
  <b>English</b> • <a href="README.pt-BR.md">Português (BR)</a> • <a href="README.es.md">Español</a>
</p>

<h1 align="center">▸ Clear Path</h1>

<p align="center">
  <b>Visual, beginner-friendly folder navigation embedded directly into your <code>cd</code> command.</b><br>
  Zero external dependencies · 100% offline by default · macOS, Windows &amp; Linux
</p>

<p align="center">
  <a href="https://github.com/helvinho/clearpath/releases/latest"><img src="https://img.shields.io/github/v/release/helvinho/clearpath?style=flat-square&color=00b4d8" alt="Latest Release"></a>
  <a href="https://github.com/helvinho/clearpath/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/helvinho/clearpath/ci.yml?branch=main&style=flat-square&label=CI" alt="CI Status"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" alt="MIT License"></a>
  <img src="https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.24">
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-lightgrey?style=flat-square" alt="Platforms">
</p>

---

Stop memorizing long paths or fighting typos in the terminal. Open your terminal on **macOS**, **Windows**, or **Linux**, type:

```bash
cd
```

And **Clear Path** opens right inside your `cd` command with:

- **Folder tree** you open and close with the arrow keys, without leaving where you are
- **Instant recursive subfolder search** (finds folders inside `Documents`, `Desktop`, `Downloads`, `Projects`, etc. even when you're in a different directory)
- **Accent-insensitive fuzzy matching** (`musica` matches `Músicas`, `area` matches `Área de Trabalho`)
- **Built-in shortcuts, favorites (`★`), and recents**
- **Bilingual UI** (`PT-BR` and `EN`; follows your system language on first run and switches anytime with `Ctrl+L`)

```text
~/Projects/clearpath/internal                       type to search

Projects
├─ ▾ clearpath
│  ├─ ▸ cmd
│  ├─ ▾ internal
│  │  ├─ search
│  │  └─ tui
│  └─ scripts
├─ studies ★
└─ ▸ websites

Enter enter   → open   ← back   Tab favorites   ? more keys
```

---

## How `cd` Works With Clear Path

| You type | What happens |
| :--- | :--- |
| `cd` | Opens the visual folder navigator. Move with arrow keys and press `Enter` to jump in. |
| `cd contracts` | Opens Clear Path **pre-filtered** for `contracts` — searching nested subfolders too (accent- and case-insensitive). |
| `cd Documents` | Enters immediately like normal `cd` **and** records the visit in **Recents**. |
| `cd my projects` | Handles unquoted folder names with spaces automatically. |
| `cd ..` / `cd ~` / `cd -` | Works natively, just as you expect. |

---

## Installation

### macOS & Linux (`zsh` / `bash`)

```bash
curl -fsSL https://raw.githubusercontent.com/helvinho/clearpath/main/scripts/install.sh | sh && source ~/.zshrc
```

*(Using `bash`? Replace `source ~/.zshrc` with `source ~/.bashrc`.)*

### Windows (PowerShell 5.1 / PowerShell 7)

```powershell
irm https://raw.githubusercontent.com/helvinho/clearpath/main/scripts/install.ps1 | iex
```

Restart your terminal (or run `. $PROFILE`) and just type `cd`.

> **Command Prompt (CMD):** `clearpath setup` also generates `%LOCALAPPDATA%\clearpath\init.cmd` using `doskey cd=...` and prints the exact path to load in your session or `AutoRun`.

### Build from Source

Clear Path is written in **pure Go 1.24 with zero external dependencies** (a single self-contained binary):

```bash
git clone https://github.com/helvinho/clearpath.git
cd clearpath
go build -o ~/.local/bin/clearpath ./cmd/clearpath
clearpath setup
```

<details>
<summary>Windows (PowerShell) build from source</summary>

```powershell
git clone https://github.com/helvinho/clearpath.git
cd clearpath
New-Item -ItemType Directory -Force "$env:LOCALAPPDATA\clearpath" | Out-Null
go build -o "$env:LOCALAPPDATA\clearpath\clearpath.exe" ./cmd/clearpath
& "$env:LOCALAPPDATA\clearpath\clearpath.exe" setup
```
</details>

---

## Updating

Starting from **`v0.2.0`**, updating is a single command:

```bash
clearpath update
```

Or check if a newer version is available without downloading anything:

```bash
clearpath update --check
```

Updates download strictly from [GitHub Releases](https://github.com/helvinho/clearpath/releases), verify the **SHA-256** checksum against `checksums.txt`, and replace the binary safely without touching your favorites, recents, or settings. The install scripts (`install.sh` and `install.ps1`) verify the same **SHA-256** checksum before extracting a release archive.

---

## Keyboard Shortcuts

| Key | Action |
| :--- | :--- |
| `↑` / `↓` | Move selection (`PageUp` / `PageDown` / `Home` / `End` supported) |
| Type anything | Instant fuzzy search across subfolders, shortcuts, favorites, and recents |
| `Enter` | **Jump straight into** the selected folder and exit back to your terminal |
| `→` | Open the folder in the tree, without leaving the browser |
| `←` (or `Backspace` when search is empty) | Close the folder, or go up one level |
| `Tab` | Switch between the **folder tree** and **Favorites, Recents & Shortcuts** |
| `Ctrl+F` | Add or remove folder from **Favorites** (`★`) |
| `Ctrl+T` | Show or hide files inside the tree |
| `Ctrl+O` | Show or hide hidden folders (`.git`, `.config`, etc.) |
| `Ctrl+L` | Toggle UI language between **English (EN)** and **Portuguese (PT-BR)** |
| `Ctrl+U` | Clear the search box |
| `?` | Show every shortcut |
| `Ctrl+Z` | Suspend Clear Path back to the shell; run `fg` to resume (macOS/Linux) |
| `Esc` | Clear search (or exit without changing directory) |
| `Ctrl+C` | Exit immediately |

On Windows, press `←` at a drive root (`C:\`) to list the available drives.

---

## Fast Search & Privacy by Design

- **Fast recursive search:** Uses a capped breadth-first scan (up to 4 levels deep from the current folder and 3 levels inside shortcuts, capped at 4,000 folders). The index is cached in `index-cache.json` and reused while the scanned folders' modification times are unchanged, so new, renamed, or removed folders show up immediately. Search reads only folder names (`Ctrl+T` also lists file names; file contents are never read), and noisy directories (`node_modules`, `.git`, caches, `.venv`, `Library`/`AppData` directly under your home, and Go `vendor` trees) are skipped automatically.
- **100% offline by default:** Clear Path has **zero telemetry**, **zero analytics**, and **zero background network calls**. The only command that ever touches the network is an explicit `clearpath update`.
- **Zero third-party Go dependencies:** Only the Go standard library is used, making the entire codebase easy to audit.
- **Local storage only:** Preferences, favorites, up to 30 recent folders, and the folder-name search cache (`index-cache.json`) are saved locally in:
  - **macOS:** `~/Library/Application Support/clearpath/state.json`
  - **Windows:** `%AppData%\clearpath\state.json`
  - **Linux:** `~/.config/clearpath/state.json`

---

## CLI Commands

```bash
clearpath setup [--shell zsh|bash|powershell|cmd]      # Embed into cd
clearpath update [--check]                             # Update from GitHub Releases (SHA-256 verified)
clearpath status                                       # Show binary, config, language, and shell status
clearpath config lang <en|pt>                          # Set default UI language
clearpath config hidden <on|off>                       # Show hidden folders by default
clearpath init <zsh|bash|powershell|cmd>               # Print the shell integration script
clearpath uninstall [--shell zsh|bash|powershell|cmd]  # Cleanly remove integration from cd
clearpath uninstall --purge [--yes]                    # Remove everything, including favorites and the program
```

---

## Uninstalling

To restore your shell's default `cd` at any time:

```bash
clearpath uninstall
```

This removes **only** the marked block (`# >>> clearpath initialize >>> ... # <<< clearpath initialize <<<`) from your shell profile without touching any other settings.

To also delete your favorites, recents, preferences and the program itself:

```bash
clearpath uninstall --purge
```

It lists what will be deleted and asks first (`--yes` skips the question). Only files created by Clear Path are deleted, and your `PATH` is left alone because other programs may use the same folder. On Windows, it prints the path of the program for you to delete.

---

## License

Released under the [MIT License](LICENSE) © 2026 [helvinho](https://github.com/helvinho).
