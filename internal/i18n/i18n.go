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

	// Header & status
	AppTagline  string
	HiddenBadge string
	SearchLabel string
	SearchHint  string
	ResultsFor  string

	// Tabs
	TabBrowse    string
	TabShortcuts string
	TabRecents   string

	// Navigation rows
	EnterCurrentDir string
	GoParentDir     string
	SwitchDrive     string
	DrivesHeader    string

	// Categories / Badges
	CatCurrent  string
	CatParent   string
	CatDrive    string
	CatFolder   string
	CatFavorite string
	CatShortcut string
	CatRecent   string

	// Shortcut names
	ShortcutHome      string
	ShortcutDesktop   string
	ShortcutDownloads string
	ShortcutDocuments string
	ShortcutPictures  string
	ShortcutMusic     string
	ShortcutVideos    string
	ShortcutProjects  string

	// Preview pane
	PreviewTitle       string
	PreviewPath        string
	PreviewSummary     string
	PreviewSummaryMore string
	PreviewFoldersOnly string
	PreviewFilesOnly   string
	PreviewEmpty       string
	PreviewUnreadable  string
	PreviewSelectHint  string
	PreviewCurrentHint string
	PreviewParentHint  string
	PreviewDriveHint   string
	PreviewVisits      string
	PreviewVisitOne    string

	// Empty / error states
	EmptyFolder     string
	EmptySearch     string
	EmptyShortcuts  string
	EmptyRecents    string
	PermissionError string
	GenericDirError string

	// Toasts
	ToastFavAdded      string
	ToastFavRemoved    string
	ToastFavInvalid    string
	ToastHiddenOn      string
	ToastHiddenOff     string
	ToastLangChanged   string
	ToastAtRoot        string
	ToastSearchCleared string

	// Footer shortcuts (compact single-line legend)
	FooterMove    string
	FooterOpen    string
	FooterBack    string
	FooterConfirm string
	FooterTabs    string
	FooterFav     string
	FooterHidden  string
	FooterLang    string
	FooterQuit    string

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

	AppTagline:  "Navegação simples de pastas",
	HiddenBadge: "OCULTAS",
	SearchLabel: "Buscar:",
	SearchHint:  "digite o nome de qualquer pasta...",
	ResultsFor:  "Resultados em todo lugar",

	TabBrowse:    "Pastas aqui",
	TabShortcuts: "Atalhos e Favoritos",
	TabRecents:   "Recentes",

	EnterCurrentDir: "Entrar nesta pasta",
	GoParentDir:     ".. (Voltar uma pasta)",
	SwitchDrive:     "Trocar disco (C:, D:, ...)",
	DrivesHeader:    "Discos disponíveis",

	CatCurrent:  "Atual",
	CatParent:   "Voltar",
	CatDrive:    "Disco",
	CatFolder:   "Pasta",
	CatFavorite: "Favorito",
	CatShortcut: "Atalho",
	CatRecent:   "Recente",

	ShortcutHome:      "Pasta Pessoal (Home)",
	ShortcutDesktop:   "Área de Trabalho",
	ShortcutDownloads: "Downloads",
	ShortcutDocuments: "Documentos",
	ShortcutPictures:  "Imagens",
	ShortcutMusic:     "Músicas",
	ShortcutVideos:    "Vídeos",
	ShortcutProjects:  "Projetos",

	PreviewTitle:       "Prévia da pasta",
	PreviewPath:        "Caminho",
	PreviewSummary:     "%d pasta(s) · %d arquivo(s)",
	PreviewSummaryMore: "%d+ pasta(s) · %d+ arquivo(s) (parcial)",
	PreviewFoldersOnly: "%d pasta(s)",
	PreviewFilesOnly:   "%d arquivo(s)",
	PreviewEmpty:       "Esta pasta está vazia.",
	PreviewUnreadable:  "Sem permissão para ler esta pasta.",
	PreviewSelectHint:  "Use ↑ ↓ para escolher e Enter para entrar.",
	PreviewCurrentHint: "Pressione Enter para ficar nesta pasta.",
	PreviewParentHint:  "Pressione Enter ou ← para subir um nível.",
	PreviewDriveHint:   "Pressione Enter ou → para escolher outro disco.",
	PreviewVisits:      "Visitada %d vezes",
	PreviewVisitOne:    "Visitada 1 vez",

	EmptyFolder:     "Nenhuma subpasta aqui. Pressione Enter em 'Entrar nesta pasta' ou ← para voltar.",
	EmptySearch:     "Nenhuma pasta encontrada para \"%s\". Apague para tentar outro nome.",
	EmptyShortcuts:  "Nenhum atalho ou favorito ainda. Pressione Ctrl+F em uma pasta para favoritar.",
	EmptyRecents:    "Nenhuma pasta recente ainda. Navegue com cd para preencher esta lista.",
	PermissionError: "Sem permissão para abrir esta pasta.",
	GenericDirError: "Não foi possível abrir esta pasta: %s",

	ToastFavAdded:      "Adicionada aos favoritos: %s",
	ToastFavRemoved:    "Removida dos favoritos: %s",
	ToastFavInvalid:    "Selecione uma pasta para favoritar.",
	ToastHiddenOn:      "Pastas ocultas visíveis.",
	ToastHiddenOff:     "Pastas ocultas escondidas.",
	ToastLangChanged:   "Idioma alterado para Português (PT-BR).",
	ToastAtRoot:        "Você já está na raiz.",
	ToastSearchCleared: "Busca limpa.",

	FooterMove:    "mover",
	FooterOpen:    "abrir",
	FooterBack:    "voltar",
	FooterConfirm: "entrar",
	FooterTabs:    "abas",
	FooterFav:     "favoritar",
	FooterHidden:  "ocultas",
	FooterLang:    "idioma",
	FooterQuit:    "sair",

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

	AppTagline:  "Easy folder navigation",
	HiddenBadge: "HIDDEN",
	SearchLabel: "Search:",
	SearchHint:  "type any folder name...",
	ResultsFor:  "Results everywhere",

	TabBrowse:    "Folders here",
	TabShortcuts: "Shortcuts & Favorites",
	TabRecents:   "Recents",

	EnterCurrentDir: "Enter this folder",
	GoParentDir:     ".. (Go up one folder)",
	SwitchDrive:     "Switch drive (C:, D:, ...)",
	DrivesHeader:    "Available drives",

	CatCurrent:  "Current",
	CatParent:   "Up",
	CatDrive:    "Drive",
	CatFolder:   "Folder",
	CatFavorite: "Favorite",
	CatShortcut: "Shortcut",
	CatRecent:   "Recent",

	ShortcutHome:      "Home",
	ShortcutDesktop:   "Desktop",
	ShortcutDownloads: "Downloads",
	ShortcutDocuments: "Documents",
	ShortcutPictures:  "Pictures",
	ShortcutMusic:     "Music",
	ShortcutVideos:    "Videos",
	ShortcutProjects:  "Projects",

	PreviewTitle:       "Folder preview",
	PreviewPath:        "Path",
	PreviewSummary:     "%d folder(s) · %d file(s)",
	PreviewSummaryMore: "%d+ folder(s) · %d+ file(s) (partial)",
	PreviewFoldersOnly: "%d folder(s)",
	PreviewFilesOnly:   "%d file(s)",
	PreviewEmpty:       "This folder is empty.",
	PreviewUnreadable:  "Permission denied to read this folder.",
	PreviewSelectHint:  "Use ↑ ↓ to pick and Enter to jump in.",
	PreviewCurrentHint: "Press Enter to stay in this folder.",
	PreviewParentHint:  "Press Enter or ← to go up one level.",
	PreviewDriveHint:   "Press Enter or → to choose another drive.",
	PreviewVisits:      "Visited %d times",
	PreviewVisitOne:    "Visited 1 time",

	EmptyFolder:     "No subfolders here. Press Enter on 'Enter this folder' or ← to go back.",
	EmptySearch:     "No folders found for \"%s\". Clear the search to try another name.",
	EmptyShortcuts:  "No shortcuts or favorites yet. Press Ctrl+F on a folder to favorite it.",
	EmptyRecents:    "No recent folders yet. Browse with cd to populate this list.",
	PermissionError: "Permission denied to open this folder.",
	GenericDirError: "Could not open this folder: %s",

	ToastFavAdded:      "Added to favorites: %s",
	ToastFavRemoved:    "Removed from favorites: %s",
	ToastFavInvalid:    "Select a folder to favorite.",
	ToastHiddenOn:      "Hidden folders visible.",
	ToastHiddenOff:     "Hidden folders hidden.",
	ToastLangChanged:   "Language switched to English (EN).",
	ToastAtRoot:        "You are already at the root.",
	ToastSearchCleared: "Search cleared.",

	FooterMove:    "move",
	FooterOpen:    "open",
	FooterBack:    "back",
	FooterConfirm: "enter",
	FooterTabs:    "tabs",
	FooterFav:     "favorite",
	FooterHidden:  "hidden",
	FooterLang:    "lang",
	FooterQuit:    "quit",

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
