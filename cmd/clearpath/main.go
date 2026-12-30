package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/helvinho/clearpath/internal/i18n"
	"github.com/helvinho/clearpath/internal/shell"
	"github.com/helvinho/clearpath/internal/store"
	"github.com/helvinho/clearpath/internal/tui"
	"github.com/helvinho/clearpath/internal/updater"
)

const version = "0.2.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	st, _ := store.NewDefault()
	if st != nil {
		_ = st.Load()
	} else {
		st = store.New(os.TempDir())
	}
	msg := i18n.Get(st.State.Language)

	if len(args) > 0 {
		switch args[0] {
		case "-v", "--version", "version":
			fmt.Fprintf(stdout, "clearpath %s\n", version)
			return 0
		case "-h", "--help", "help":
			printHelp(stdout, msg)
			return 0
		case "setup":
			return cmdSetup(args[1:], msg, stdout, stderr)
		case "uninstall":
			return cmdUninstall(args[1:], msg, stdout, stderr)
		case "status":
			return cmdStatus(st, msg, stdout)
		case "init":
			return cmdInit(args[1:], msg, stdout, stderr)
		case "config":
			return cmdConfig(args[1:], st, msg, stdout, stderr)
		case "update":
			return cmdUpdate(args[1:], msg, stdout, stderr)
		case "--record":
			if len(args) >= 2 && strings.TrimSpace(args[1]) != "" {
				st.RecordVisit(args[1])
				_ = st.Save()
			}
			return 0
		}
	}

	return cmdBrowse(args, st, msg, stdout, stderr)
}

func cmdBrowse(args []string, st *store.Store, msg i18n.Messages, stdout, stderr io.Writer) int {
	var (
		outFile   string
		query     string
		startDir  string
		langOver  string
		printPath bool
	)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--out-file" && i+1 < len(args):
			i++
			outFile = args[i]
		case strings.HasPrefix(arg, "--out-file="):
			outFile = strings.TrimPrefix(arg, "--out-file=")
		case arg == "--query" && i+1 < len(args):
			i++
			query = args[i]
		case strings.HasPrefix(arg, "--query="):
			query = strings.TrimPrefix(arg, "--query=")
		case arg == "--start-dir" && i+1 < len(args):
			i++
			startDir = args[i]
		case strings.HasPrefix(arg, "--start-dir="):
			startDir = strings.TrimPrefix(arg, "--start-dir=")
		case arg == "--lang" && i+1 < len(args):
			i++
			langOver = args[i]
		case strings.HasPrefix(arg, "--lang="):
			langOver = strings.TrimPrefix(arg, "--lang=")
		case arg == "--print-path":
			printPath = true
		case arg == "-h" || arg == "--help":
			printHelp(stdout, msg)
			return 0
		case arg == "-v" || arg == "--version":
			fmt.Fprintf(stdout, "clearpath %s\n", version)
			return 0
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintf(stderr, msg.CLIErrUnknownCmd+"\n", arg)
			return 2
		default:
			if query == "" {
				query = arg
			} else {
				query += " " + arg
			}
		}
	}

	if langOver != "" {
		msg = i18n.Get(langOver)
	}

	res, err := tui.Run(tui.Options{
		StartDir:     startDir,
		InitialQuery: query,
		LangOverride: langOver,
		Store:        st,
		NoColor:      os.Getenv("NO_COLOR") != "",
	})
	if err != nil {
		fmt.Fprintf(stderr, msg.CLIErrNoTerminal+"\n", err)
		return 1
	}

	// Refresh catalog in case the user toggled language inside the TUI.
	msg = i18n.Get(st.State.Language)

	if res == nil || !res.Confirmed || res.ResultPath == "" {
		if outFile == "" && !printPath {
			fmt.Fprintln(stderr, msg.CLICanceled)
		}
		return 0
	}

	target := filepath.Clean(res.ResultPath)
	st.RecordVisit(target)
	_ = st.Save()

	if outFile != "" {
		if err := os.WriteFile(outFile, []byte(target+"\n"), 0o600); err != nil {
			fmt.Fprintf(stderr, "%v\n", err)
			return 1
		}
		return 0
	}
	if printPath {
		fmt.Fprintln(stdout, target)
		return 0
	}

	fmt.Fprintf(stdout, msg.CLISelectedDir+"\n", target)
	fmt.Fprintln(stdout, msg.CLISetupTip)
	return 0
}

func cmdSetup(args []string, msg i18n.Messages, stdout, stderr io.Writer) int {
	shellName := parseShellFlag(args)
	if shellName != "" && !shell.IsValidShell(shellName) {
		fmt.Fprintf(stderr, msg.CLIErrInvalidShell+"\n", shellName)
		return 2
	}

	res, err := shell.Setup(shell.Options{Shell: shellName})
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	if len(res.Updated) == 0 {
		fmt.Fprintln(stdout, msg.CLISetupNoProfile)
		return 0
	}

	fmt.Fprintln(stdout, msg.CLISetupSuccess)
	for _, p := range res.Updated {
		fmt.Fprintf(stdout, "  • %s (%s)\n", p.Path, p.Shell)
	}
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, msg.CLISetupRestartTip)
	if res.CmdInitPath != "" {
		fmt.Fprintln(stdout)
		fmt.Fprintf(stdout, msg.CLISetupCmdTip+"\n", res.CmdInitPath)
	}
	return 0
}

func cmdUninstall(args []string, msg i18n.Messages, stdout, stderr io.Writer) int {
	shellName := parseShellFlag(args)
	if shellName != "" && !shell.IsValidShell(shellName) {
		fmt.Fprintf(stderr, msg.CLIErrInvalidShell+"\n", shellName)
		return 2
	}

	removed, err := shell.Uninstall(shell.Options{Shell: shellName})
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	if len(removed) == 0 {
		fmt.Fprintln(stdout, msg.CLIUninstallNone)
		return 0
	}
	fmt.Fprintln(stdout, msg.CLIUninstallSuccess)
	for _, p := range removed {
		fmt.Fprintf(stdout, "  • %s (%s)\n", p.Path, p.Shell)
	}
	return 0
}

func cmdStatus(st *store.Store, msg i18n.Messages, stdout io.Writer) int {
	exe, _ := os.Executable()
	fmt.Fprintln(stdout, msg.CLIStatusHeader)
	fmt.Fprintf(stdout, "  %s: %s\n", msg.CLIStatusBinary, exe)
	fmt.Fprintf(stdout, "  %s: %s\n", msg.CLIStatusConfig, st.Path())
	fmt.Fprintf(stdout, "  %s: %s\n", msg.CLIStatusLang, msg.LangLabel)
	hiddenVal := msg.CLIOff
	if st.State.ShowHidden {
		hiddenVal = msg.CLIOn
	}
	fmt.Fprintf(stdout, "  %s: %s\n", msg.CLIStatusHidden, hiddenVal)

	profiles, err := shell.DetectProfiles(shell.Options{})
	if err == nil && len(profiles) > 0 {
		fmt.Fprintln(stdout)
		for _, p := range profiles {
			state := msg.CLIStatusNotInstall
			if !p.Exists {
				state = msg.CLIStatusMissingFile
			} else if p.Installed {
				state = msg.CLIStatusInstalled
			}
			fmt.Fprintf(stdout, "  • %-10s %s (%s)\n", p.Shell, p.Path, state)
		}
	}
	return 0
}

func cmdInit(args []string, msg i18n.Messages, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, msg.CLIErrInvalidShell+"\n", "")
		return 2
	}
	sh := args[0]
	if !shell.IsValidShell(sh) {
		fmt.Fprintf(stderr, msg.CLIErrInvalidShell+"\n", sh)
		return 2
	}
	exe, _ := os.Executable()
	script, err := shell.RenderScript(sh, exe)
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, script)
	return 0
}

func cmdConfig(args []string, st *store.Store, msg i18n.Messages, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		printHelp(stderr, msg)
		return 2
	}
	key := strings.ToLower(args[0])
	val := strings.ToLower(args[1])
	switch key {
	case "lang", "language", "idioma":
		if val != "pt" && val != "pt-br" && val != "en" && val != "en-us" {
			fmt.Fprintf(stderr, msg.CLIInvalidLang+"\n", args[1])
			return 2
		}
		st.SetLanguage(val)
		if err := st.Save(); err != nil {
			fmt.Fprintf(stderr, "%v\n", err)
			return 1
		}
		msg = i18n.Get(st.State.Language)
		fmt.Fprintf(stdout, msg.CLIConfigSaved+"\n", "lang", st.State.Language)
		return 0
	case "hidden", "ocultas":
		var enabled bool
		switch val {
		case "on", "true", "1", "sim", "yes":
			enabled = true
		case "off", "false", "0", "nao", "não", "no":
			enabled = false
		default:
			fmt.Fprintf(stderr, msg.CLIInvalidHidden+"\n", args[1])
			return 2
		}
		st.SetShowHidden(enabled)
		if err := st.Save(); err != nil {
			fmt.Fprintf(stderr, "%v\n", err)
			return 1
		}
		label := msg.CLIOff
		if enabled {
			label = msg.CLIOn
		}
		fmt.Fprintf(stdout, msg.CLIConfigSaved+"\n", "hidden", label)
		return 0
	default:
		fmt.Fprintf(stderr, msg.CLIErrUnknownCmd+"\n", args[0])
		return 2
	}
}

func parseShellFlag(args []string) string {
	for i := 0; i < len(args); i++ {
		if args[i] == "--shell" && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(args[i], "--shell=") {
			return strings.TrimPrefix(args[i], "--shell=")
		}
	}
	return ""
}

func cmdUpdate(args []string, msg i18n.Messages, stdout, stderr io.Writer) int {
	checkOnly := false
	for _, a := range args {
		switch a {
		case "--check", "-c":
			checkOnly = true
		case "-h", "--help":
			printHelp(stdout, msg)
			return 0
		default:
			fmt.Fprintf(stderr, msg.CLIErrUnknownCmd+"\n", a)
			return 2
		}
	}

	fmt.Fprintln(stdout, msg.CLIUpdateChecking)
	res, err := updater.CheckOrUpdate(updater.Options{
		CurrentVersion: version,
		CheckOnly:      checkOnly,
	})
	if err != nil {
		fmt.Fprintf(stderr, msg.CLIUpdateFailed+"\n", err)
		return 1
	}
	if !res.UpdateAvailable {
		fmt.Fprintf(stdout, msg.CLIUpdateUpToDate+"\n", res.CurrentVersion)
		return 0
	}
	if checkOnly {
		fmt.Fprintf(stdout, msg.CLIUpdateAvailable+"\n", res.LatestVersion, res.CurrentVersion)
		return 0
	}
	fmt.Fprintf(stdout, msg.CLIUpdateSuccess+"\n", res.CurrentVersion, res.LatestVersion)
	return 0
}

func printHelp(w io.Writer, msg i18n.Messages) {
	fmt.Fprintln(w, msg.CLIDescription)
	fmt.Fprintln(w)
	fmt.Fprintln(w, msg.CLIUsageHeader)
	fmt.Fprintln(w, "  clearpath [opções] [busca]")
	fmt.Fprintln(w, "  clearpath <comando>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, msg.CLICommandsHeader)
	fmt.Fprintln(w, "  setup [--shell zsh|bash|powershell|cmd]      Instala no comando cd")
	fmt.Fprintln(w, "  uninstall [--shell zsh|bash|powershell|cmd]  Remove a integração do cd")
	fmt.Fprintln(w, "  update [--check]                             Atualiza para a última release")
	fmt.Fprintln(w, "  status                                       Mostra status e perfis")
	fmt.Fprintln(w, "  init <zsh|bash|powershell|cmd>               Imprime o script de shell")
	fmt.Fprintln(w, "  config lang <pt|en>                          Define o idioma padrão")
	fmt.Fprintln(w, "  config hidden <on|off>                       Pastas ocultas por padrão")
	fmt.Fprintln(w)
	fmt.Fprintln(w, msg.CLIFlagsHeader)
	fmt.Fprintln(w, "  --out-file <arquivo>   Grava a pasta escolhida no arquivo")
	fmt.Fprintln(w, "  --print-path           Imprime a pasta escolhida no stdout")
	fmt.Fprintln(w, "  --query <texto>        Abre já filtrando por este texto")
	fmt.Fprintln(w, "  --start-dir <pasta>    Inicia nesta pasta")
	fmt.Fprintln(w, "  --lang <pt|en>         Sobrescreve o idioma nesta execução")
	fmt.Fprintln(w, "  --record <pasta>       Registra visita na lista de recentes")
	fmt.Fprintln(w, "  -v, --version          Mostra a versão")
	fmt.Fprintln(w, "  -h, --help             Mostra esta ajuda")
}
