package i18n

import "strings"

const (
	LangPT = "pt"
	LangEN = "en"
)

// Messages holds all user-facing strings for the TUI and CLI.
type Messages struct {
	LangCode  string
	LangLabel string

	// Header
	SearchLabel    string
	SearchHint     string
	SearchCountOne string
	SearchCount    string
	HiddenBadge    string

	// Group headings
	PlacesFavorites string
	PlacesRecents   string
	PlacesShortcuts string
	SearchElsewhere string
	DrivesHeader    string

	// Tree rows
	MoreFilesOne string
	MoreFiles    string

	// Shortcut names
	ShortcutHome      string
	ShortcutDesktop   string
	ShortcutDownloads string
	ShortcutDocuments string
	ShortcutPictures  string
	ShortcutMusic     string
	ShortcutVideos    string
	ShortcutProjects  string

	// Empty / error states
	EmptyFolder     string
	EmptySearch     string
	PermissionError string
	GenericDirError string

	// Toasts
	ToastFavAdded     string
	ToastFavRemoved   string
	ToastFavInvalid   string
	ToastHiddenOn     string
	ToastHiddenOff    string
	ToastFilesOn      string
	ToastFilesOff     string
	ToastLangChanged  string
	ToastAtRoot       string
	ToastNoSubfolders string

	// Footer
	FooterConfirm string
	FooterOpen    string
	FooterBack    string
	FooterPlaces  string
	FooterFolders string
	FooterHelp    string
	FooterClose   string

	// Help screen: key and what it does
	HelpKeys [][2]string

	// CLI strings
	CLIDescription       string
	CLIUsageHeader       string
	CLICommandsHeader    string
	CLIFlagsHeader       string
	CLISelectedDir       string
	CLISetupTip          string
	CLICanceled          string
	CLISetupSuccess      string
	CLISetupRestartTip   string
	CLISetupCmdTip       string
	CLISetupNoProfile    string
	CLIUninstallSuccess  string
	CLIUninstallNone     string
	CLIPurgeIntro        string
	CLIPurgeConfirm      string
	CLIPurgeCanceled     string
	CLIPurgeWithShell    string
	CLIPurgeDataDone     string
	CLIPurgeBinaryDone   string
	CLIPurgeBinaryManual string
	CLIPurgePathKept     string
	CLIStatusHeader      string
	CLIStatusBinary      string
	CLIStatusConfig      string
	CLIStatusLang        string
	CLIStatusHidden      string
	CLIStatusInstalled   string
	CLIStatusNotInstall  string
	CLIStatusMissingFile string
	CLIConfigSaved       string
	CLIInvalidLang       string
	CLIInvalidHidden     string
	CLIOn                string
	CLIOff               string
	CLIErrUnknownCmd     string
	CLIErrInvalidShell   string
	CLIErrNoTerminal     string
	CLIUpdateChecking    string
	CLIUpdateUpToDate    string
	CLIUpdateAvailable   string
	CLIUpdateSuccess     string
	CLIUpdateFailed      string

	// Localized CLI help body
	CLIHelpUsage    []string
	CLIHelpCommands []string
	CLIHelpFlags    []string
}

var ptMessages = Messages{
	LangCode:  LangPT,
	LangLabel: "PT-BR",

	SearchLabel:    "Buscar",
	SearchHint:     "digite para buscar",
	SearchCountOne: "1 pasta",
	SearchCount:    "%d pastas",
	HiddenBadge:    "ocultas visíveis",

	PlacesFavorites: "Favoritos",
	PlacesRecents:   "Recentes",
	PlacesShortcuts: "Atalhos",
	SearchElsewhere: "Em outros lugares",
	DrivesHeader:    "Discos disponíveis",

	MoreFilesOne: "+ 1 arquivo",
	MoreFiles:    "+ %d arquivos",

	ShortcutHome:      "Pasta Pessoal (Home)",
	ShortcutDesktop:   "Área de Trabalho",
	ShortcutDownloads: "Downloads",
	ShortcutDocuments: "Documentos",
	ShortcutPictures:  "Imagens",
	ShortcutMusic:     "Músicas",
	ShortcutVideos:    "Vídeos",
	ShortcutProjects:  "Projetos",

	EmptyFolder:     "Nenhuma subpasta aqui.",
	EmptySearch:     "Nenhuma pasta encontrada para \"%s\".",
	PermissionError: "Sem permissão para abrir esta pasta.",
	GenericDirError: "Não foi possível abrir esta pasta: %s",

	ToastFavAdded:     "Adicionada aos favoritos: %s",
	ToastFavRemoved:   "Removida dos favoritos: %s",
	ToastFavInvalid:   "Selecione uma pasta para favoritar.",
	ToastHiddenOn:     "Pastas ocultas visíveis.",
	ToastHiddenOff:    "Pastas ocultas escondidas.",
	ToastFilesOn:      "Arquivos visíveis.",
	ToastFilesOff:     "Arquivos escondidos.",
	ToastLangChanged:  "Idioma alterado para Português (PT-BR).",
	ToastAtRoot:       "Você já está na raiz.",
	ToastNoSubfolders: "Essa pasta não tem subpastas.",

	FooterConfirm: "entrar",
	FooterOpen:    "abrir",
	FooterBack:    "voltar",
	FooterPlaces:  "favoritos",
	FooterFolders: "pastas",
	FooterHelp:    "mais teclas",
	FooterClose:   "fechar",

	HelpKeys: [][2]string{
		{"↑ ↓", "mover"},
		{"→", "abrir a pasta na árvore"},
		{"←", "fechar a pasta, ou subir um nível"},
		{"Enter", "entrar na pasta e sair"},
		{"Tab", "alternar entre pastas e favoritos"},
		{"a-z", "digitar busca em todas as subpastas"},
		{"Ctrl+F", "favoritar ou desfavoritar"},
		{"Ctrl+T", "mostrar ou esconder arquivos"},
		{"Ctrl+O", "mostrar ou esconder pastas ocultas"},
		{"Ctrl+L", "trocar idioma (PT/EN)"},
		{"Esc", "limpar a busca, ou sair"},
	},

	CLIDescription:       "Clear Path — navegador visual de pastas embutido no comando cd.",
	CLIUsageHeader:       "Uso:",
	CLICommandsHeader:    "Comandos:",
	CLIFlagsHeader:       "Opções:",
	CLISelectedDir:       "Pasta escolhida: %s",
	CLISetupTip:          "Dica: execute 'clearpath setup' para embutir o Clear Path direto no comando 'cd'.",
	CLICanceled:          "Navegação cancelada.",
	CLISetupSuccess:      "Clear Path configurado em:",
	CLISetupRestartTip:   "Reinicie seu terminal ou carregue o perfil (ex.: source ~/.zshrc) e digite apenas: cd",
	CLISetupCmdTip:       "Para Prompt de Comando (CMD), execute na sessão ou configure AutoRun com:\n  \"%s\"",
	CLISetupNoProfile:    "Nenhum perfil de shell compatível foi encontrado automaticamente.",
	CLIUninstallSuccess:  "Integração removida de:",
	CLIUninstallNone:     "Nenhuma integração do Clear Path foi encontrada para remover.",
	CLIPurgeIntro:        "Isto remove a integração com o cd e apaga de vez seus favoritos, recentes e preferências:",
	CLIPurgeConfirm:      "Continuar? [s/N]",
	CLIPurgeCanceled:     "Cancelado. Nada foi removido.",
	CLIPurgeWithShell:    "Use --purge sem --shell: ele remove o Clear Path de todos os shells.",
	CLIPurgeDataDone:     "Favoritos, recentes, preferências e cache apagados.",
	CLIPurgeBinaryDone:   "Programa apagado: %s",
	CLIPurgeBinaryManual: "Para terminar, apague o programa manualmente: %s",
	CLIPurgePathKept:     "%s continua no seu PATH, porque outros programas podem usar essa pasta.",
	CLIStatusHeader:      "Status do Clear Path",
	CLIStatusBinary:      "Binário",
	CLIStatusConfig:      "Configuração",
	CLIStatusLang:        "Idioma",
	CLIStatusHidden:      "Pastas ocultas",
	CLIStatusInstalled:   "instalado",
	CLIStatusNotInstall:  "não instalado",
	CLIStatusMissingFile: "perfil ainda não existe",
	CLIConfigSaved:       "Configuração salva: %s = %s",
	CLIInvalidLang:       "Idioma inválido: %q (use 'pt' ou 'en').",
	CLIInvalidHidden:     "Valor inválido: %q (use 'on' ou 'off').",
	CLIOn:                "ativado",
	CLIOff:               "desativado",
	CLIErrUnknownCmd:     "Comando desconhecido: %q. Use 'clearpath --help' para ver as opções.",
	CLIErrInvalidShell:   "Shell não suportado: %q (use: zsh, bash, powershell ou cmd).",
	CLIErrNoTerminal:     "Não foi possível abrir o modo interativo do terminal: %v",
	CLIUpdateChecking:    "Verificando atualizações em github.com/helvinho/clearpath...",
	CLIUpdateUpToDate:    "Você já está na versão mais recente (%s).",
	CLIUpdateAvailable:   "Nova versão disponível: %s (você está na %s). Rode 'clearpath update' para atualizar.",
	CLIUpdateSuccess:     "Clear Path atualizado com sucesso: %s → %s (SHA-256 verificado).",
	CLIUpdateFailed:      "Não foi possível atualizar: %v",

	CLIHelpUsage: []string{
		"  clearpath [opções] [busca]",
		"  clearpath <comando>",
	},
	CLIHelpCommands: []string{
		"  setup [--shell zsh|bash|powershell|cmd]      Instala no comando cd",
		"  uninstall [--shell zsh|bash|powershell|cmd]  Remove a integração do cd",
		"  uninstall --purge [--yes]                    Remove tudo, inclusive favoritos e o programa",
		"  update [--check]                             Atualiza para a última release",
		"  status                                       Mostra status e perfis",
		"  init <zsh|bash|powershell|cmd>               Imprime o script de shell",
		"  config lang <pt|en>                          Define o idioma padrão",
		"  config hidden <on|off>                       Pastas ocultas por padrão",
	},
	CLIHelpFlags: []string{
		"  --out-file <arquivo>   Grava a pasta escolhida no arquivo",
		"  --print-path           Imprime a pasta escolhida no stdout",
		"  --query <texto>        Abre já filtrando por este texto",
		"  --start-dir <pasta>    Inicia nesta pasta",
		"  --lang <pt|en>         Sobrescreve o idioma nesta execução",
		"  --record <pasta>       Registra visita na lista de recentes",
		"  -v, --version          Mostra a versão",
		"  -h, --help             Mostra esta ajuda",
	},
}

var enMessages = Messages{
	LangCode:  LangEN,
	LangLabel: "EN",

	SearchLabel:    "Search",
	SearchHint:     "type to search",
	SearchCountOne: "1 folder",
	SearchCount:    "%d folders",
	HiddenBadge:    "hidden shown",

	PlacesFavorites: "Favorites",
	PlacesRecents:   "Recents",
	PlacesShortcuts: "Shortcuts",
	SearchElsewhere: "Elsewhere",
	DrivesHeader:    "Available drives",

	MoreFilesOne: "+ 1 file",
	MoreFiles:    "+ %d files",

	ShortcutHome:      "Home",
	ShortcutDesktop:   "Desktop",
	ShortcutDownloads: "Downloads",
	ShortcutDocuments: "Documents",
	ShortcutPictures:  "Pictures",
	ShortcutMusic:     "Music",
	ShortcutVideos:    "Videos",
	ShortcutProjects:  "Projects",

	EmptyFolder:     "No subfolders here.",
	EmptySearch:     "No folders found for \"%s\".",
	PermissionError: "Permission denied to open this folder.",
	GenericDirError: "Could not open this folder: %s",

	ToastFavAdded:     "Added to favorites: %s",
	ToastFavRemoved:   "Removed from favorites: %s",
	ToastFavInvalid:   "Select a folder to favorite.",
	ToastHiddenOn:     "Hidden folders visible.",
	ToastHiddenOff:    "Hidden folders hidden.",
	ToastFilesOn:      "Files shown.",
	ToastFilesOff:     "Files hidden.",
	ToastLangChanged:  "Language switched to English (EN).",
	ToastAtRoot:       "You are already at the root.",
	ToastNoSubfolders: "This folder has no subfolders.",

	FooterConfirm: "enter",
	FooterOpen:    "open",
	FooterBack:    "back",
	FooterPlaces:  "favorites",
	FooterFolders: "folders",
	FooterHelp:    "more keys",
	FooterClose:   "close",

	HelpKeys: [][2]string{
		{"↑ ↓", "move"},
		{"→", "open the folder in the tree"},
		{"←", "close the folder, or go up one level"},
		{"Enter", "jump into the folder and exit"},
		{"Tab", "switch between folders and favorites"},
		{"a-z", "type to search every subfolder"},
		{"Ctrl+F", "add or remove favorite"},
		{"Ctrl+T", "show or hide files"},
		{"Ctrl+O", "show or hide hidden folders"},
		{"Ctrl+L", "switch language (PT/EN)"},
		{"Esc", "clear the search, or quit"},
	},

	CLIDescription:       "Clear Path — visual folder navigator embedded in the cd command.",
	CLIUsageHeader:       "Usage:",
	CLICommandsHeader:    "Commands:",
	CLIFlagsHeader:       "Flags:",
	CLISelectedDir:       "Selected folder: %s",
	CLISetupTip:          "Tip: run 'clearpath setup' to embed Clear Path directly into your 'cd' command.",
	CLICanceled:          "Navigation canceled.",
	CLISetupSuccess:      "Clear Path configured in:",
	CLISetupRestartTip:   "Restart your terminal or reload your profile (e.g. source ~/.zshrc) and just type: cd",
	CLISetupCmdTip:       "For Command Prompt (CMD), run in your session or configure AutoRun with:\n  \"%s\"",
	CLISetupNoProfile:    "No compatible shell profile was detected automatically.",
	CLIUninstallSuccess:  "Integration removed from:",
	CLIUninstallNone:     "No Clear Path integration was found to remove.",
	CLIPurgeIntro:        "This removes the cd integration and permanently deletes your favorites, recents and preferences:",
	CLIPurgeConfirm:      "Continue? [y/N]",
	CLIPurgeCanceled:     "Canceled. Nothing was removed.",
	CLIPurgeWithShell:    "Use --purge without --shell: it removes Clear Path from every shell.",
	CLIPurgeDataDone:     "Favorites, recents, preferences and cache deleted.",
	CLIPurgeBinaryDone:   "Program deleted: %s",
	CLIPurgeBinaryManual: "To finish, delete the program manually: %s",
	CLIPurgePathKept:     "%s stays in your PATH, because other programs may use that folder.",
	CLIStatusHeader:      "Clear Path Status",
	CLIStatusBinary:      "Binary",
	CLIStatusConfig:      "Config",
	CLIStatusLang:        "Language",
	CLIStatusHidden:      "Hidden folders",
	CLIStatusInstalled:   "installed",
	CLIStatusNotInstall:  "not installed",
	CLIStatusMissingFile: "profile does not exist yet",
	CLIConfigSaved:       "Saved setting: %s = %s",
	CLIInvalidLang:       "Invalid language: %q (use 'pt' or 'en').",
	CLIInvalidHidden:     "Invalid value: %q (use 'on' or 'off').",
	CLIOn:                "on",
	CLIOff:               "off",
	CLIErrUnknownCmd:     "Unknown command: %q. Run 'clearpath --help' for options.",
	CLIErrInvalidShell:   "Unsupported shell: %q (use: zsh, bash, powershell, or cmd).",
	CLIErrNoTerminal:     "Could not open interactive terminal mode: %v",
	CLIUpdateChecking:    "Checking for updates at github.com/helvinho/clearpath...",
	CLIUpdateUpToDate:    "You are already on the latest version (%s).",
	CLIUpdateAvailable:   "New version available: %s (current: %s). Run 'clearpath update' to install.",
	CLIUpdateSuccess:     "Clear Path updated successfully: %s → %s (SHA-256 verified).",
	CLIUpdateFailed:      "Update failed: %v",

	CLIHelpUsage: []string{
		"  clearpath [options] [search]",
		"  clearpath <command>",
	},
	CLIHelpCommands: []string{
		"  setup [--shell zsh|bash|powershell|cmd]      Embeds Clear Path into cd",
		"  uninstall [--shell zsh|bash|powershell|cmd]  Removes the cd integration",
		"  uninstall --purge [--yes]                    Removes everything, including favorites and the program",
		"  update [--check]                             Updates to the latest release",
		"  status                                       Shows status and shell profiles",
		"  init <zsh|bash|powershell|cmd>               Prints the shell integration script",
		"  config lang <pt|en>                          Sets the default UI language",
		"  config hidden <on|off>                       Shows hidden folders by default",
	},
	CLIHelpFlags: []string{
		"  --out-file <file>      Writes the selected folder to a file",
		"  --print-path           Prints the selected folder to stdout",
		"  --query <text>         Opens pre-filtered by this text",
		"  --start-dir <folder>   Starts in this folder",
		"  --lang <pt|en>         Overrides the language for this run",
		"  --record <folder>      Records a visit in the recents list",
		"  -v, --version          Shows the version",
		"  -h, --help             Shows this help",
	},
}

// NormalizeLang normalizes user or env language tags to "pt" or "en".
func NormalizeLang(lang string) string {
	l := strings.ToLower(strings.TrimSpace(lang))
	switch {
	case strings.HasPrefix(l, "en"):
		return LangEN
	case strings.HasPrefix(l, "pt"):
		return LangPT
	default:
		return LangPT
	}
}

// Get returns the Messages catalog for the given language (defaults to PT-BR).
func Get(lang string) Messages {
	if NormalizeLang(lang) == LangEN {
		return enMessages
	}
	return ptMessages
}

// NextLang cycles between Portuguese and English.
func NextLang(lang string) string {
	if NormalizeLang(lang) == LangPT {
		return LangEN
	}
	return LangPT
}
