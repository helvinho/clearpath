package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/helvinho/clearpath/internal/i18n"
	"github.com/helvinho/clearpath/internal/shell"
	"github.com/helvinho/clearpath/internal/store"
	"github.com/helvinho/clearpath/internal/tui"
	"github.com/helvinho/clearpath/internal/updater"
)

// version is the fallback used by local builds. Release builds override it
// with -ldflags "-X main.version=<tag without the leading v>".
var version = "0.3.0"

// Replaced in tests.
var (
	stdin          io.Reader = os.Stdin
	executablePath           = os.Executable
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	st, _ := store.NewDefault()
	if st != nil {
		// First run: start in the user's system language when we can detect it.
		if _, err := os.Stat(st.Path()); errors.Is(err, os.ErrNotExist) {
			if lang := i18n.SystemLang(); lang != "" {
				st.SetLanguage(lang)
			}
		}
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
			return cmdUninstall(args[1:], st, msg, stdout, stderr)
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
				_ = st.Update(func(fresh *store.Store) { fresh.RecordVisit(args[1]) })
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
	_ = st.Update(func(fresh *store.Store) { fresh.RecordVisit(target) })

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

func cmdUninstall(args []string, st *store.Store, msg i18n.Messages, stdout, stderr io.Writer) int {
	var purge, assumeYes bool
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--purge":
			purge = true
		case arg == "--yes" || arg == "-y":
			assumeYes = true
		case arg == "--shell" && i+1 < len(args):
			i++
		case strings.HasPrefix(arg, "--shell="):
		default:
			fmt.Fprintf(stderr, msg.CLIErrUnknownCmd+"\n", arg)
			return 2
		}
	}
	shellName := parseShellFlag(args)
	if shellName != "" && !shell.IsValidShell(shellName) {
		fmt.Fprintf(stderr, msg.CLIErrInvalidShell+"\n", shellName)
		return 2
	}
	if purge && shellName != "" {
		fmt.Fprintln(stderr, msg.CLIPurgeWithShell)
		return 2
	}

	exe := ""
	if purge {
		exe, _ = executablePath()
		fmt.Fprintln(stdout, msg.CLIPurgeIntro)
		fmt.Fprintf(stdout, "  • %s\n", st.Dir())
		if canDeleteBinary(exe) {
			fmt.Fprintf(stdout, "  • %s\n", exe)
		}
		if !assumeYes && !confirm(msg.CLIPurgeConfirm, stdout) {
			fmt.Fprintln(stdout, msg.CLIPurgeCanceled)
			return 1
		}
	}

	removed, err := shell.Uninstall(shell.Options{Shell: shellName})
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	if len(removed) == 0 {
		fmt.Fprintln(stdout, msg.CLIUninstallNone)
	} else {
		fmt.Fprintln(stdout, msg.CLIUninstallSuccess)
		for _, p := range removed {
			fmt.Fprintf(stdout, "  • %s (%s)\n", p.Path, p.Shell)
		}
	}
	if !purge {
		return 0
	}

	if err := st.Purge(); err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, msg.CLIPurgeDataDone)
	if !canDeleteBinary(exe) {
		fmt.Fprintf(stdout, msg.CLIPurgeBinaryManual+"\n", exe)
		return 0
	}
	if err := os.Remove(exe); err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, msg.CLIPurgeBinaryDone+"\n", exe)
	fmt.Fprintf(stdout, msg.CLIPurgePathKept+"\n", filepath.Dir(exe))
	return 0
}

// canDeleteBinary is false on Windows, which locks running programs, and for
// executables that do not carry Clear Path's name (such as "go run" builds).
func canDeleteBinary(exe string) bool {
	return runtime.GOOS != "windows" && filepath.Base(exe) == "clearpath"
}

func confirm(question string, stdout io.Writer) bool {
	fmt.Fprint(stdout, question+" ")
	answer, _ := bufio.NewReader(stdin).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes", "s", "sim":
		return true
	}
	return false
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
		if err := st.Update(func(fresh *store.Store) { fresh.SetLanguage(val) }); err != nil {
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
		if err := st.Update(func(fresh *store.Store) { fresh.SetShowHidden(enabled) }); err != nil {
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
	for _, line := range msg.CLIHelpUsage {
		fmt.Fprintln(w, line)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, msg.CLICommandsHeader)
	for _, line := range msg.CLIHelpCommands {
		fmt.Fprintln(w, line)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, msg.CLIFlagsHeader)
	for _, line := range msg.CLIHelpFlags {
		fmt.Fprintln(w, line)
	}
}
