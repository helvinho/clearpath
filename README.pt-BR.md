<p align="center">
  <a href="README.md">English</a> • <b>Português (BR)</b> • <a href="README.es.md">Español</a>
</p>

<h1 align="center">▸ Clear Path</h1>

<p align="center">
  <b>Navegação visual e fácil de pastas embutida direto no comando <code>cd</code>.</b><br>
  Zero dependências externas · 100% offline por padrão · macOS, Windows &amp; Linux
</p>

<p align="center">
  <a href="https://github.com/helvinho/clearpath/releases/latest"><img src="https://img.shields.io/github/v/release/helvinho/clearpath?style=flat-square&color=00b4d8" alt="Última Release"></a>
  <a href="https://github.com/helvinho/clearpath/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/helvinho/clearpath/ci.yml?branch=main&style=flat-square&label=CI" alt="Status do CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" alt="Licença MIT"></a>
  <img src="https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.24">
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-lightgrey?style=flat-square" alt="Plataformas">
</p>

---

Chega de decorar caminhos longos ou brigar com erros de digitação no terminal. Abra o terminal no **macOS**, **Windows** ou **Linux** e digite apenas:

```bash
cd
```

E o **Clear Path** abre direto dentro do seu `cd` com:

- **Árvore de pastas** que você abre e fecha com as setinhas, sem sair de onde está
- **Busca recursiva instantânea em subpastas** (encontra pastas dentro de `Documentos`, `Área de Trabalho`, `Downloads`, `Projetos`, etc., mesmo se você estiver em outro diretório)
- **Busca fuzzy sem acentos** (`musica` encontra `Músicas`, `area` encontra `Área de Trabalho`)
- **Atalhos, favoritos (`★`) e recentes** integrados
- **Interface bilíngue** (`PT-BR` e `EN`; segue o idioma do sistema na primeira execução e alterna quando quiser com `Ctrl+L`)

```text
~/Projetos/clearpath/internal                   digite para buscar

Projetos
├─ ▾ clearpath
│  ├─ ▸ cmd
│  ├─ ▾ internal
│  │  ├─ search
│  │  └─ tui
│  └─ scripts
├─ estudos ★
└─ ▸ meus-sites

Enter entrar   → abrir   ← voltar   Tab favoritos   ? mais teclas
```

---

## Como o `cd` funciona com o Clear Path

| Você digita | O que acontece |
| :--- | :--- |
| `cd` | Abre o navegador visual de pastas. Escolha com as setas e aperte `Enter` para entrar. |
| `cd contratos` | Abre o Clear Path **já filtrando** por `contratos` — inclusive dentro de subpastas (sem diferenciar acentos ou maiúsculas). |
| `cd Documentos` | Entra na hora como o `cd` normal **e** registra nos **Recentes**. |
| `cd meus projetos` | Funciona mesmo com espaços no nome da pasta, sem precisar de aspas. |
| `cd ..` / `cd ~` / `cd -` | Continua funcionando normalmente como você já espera. |

---

## Instalação

### macOS e Linux (`zsh` / `bash`)

```bash
curl -fsSL https://raw.githubusercontent.com/helvinho/clearpath/main/scripts/install.sh | sh && source ~/.zshrc
```

*(Usando `bash`? Troque `source ~/.zshrc` por `source ~/.bashrc`.)*

### Windows (PowerShell 5.1 / PowerShell 7)

```powershell
irm https://raw.githubusercontent.com/helvinho/clearpath/main/scripts/install.ps1 | iex
```

Reinicie o terminal (ou execute `. $PROFILE`) e digite apenas `cd`.

> **Prompt de Comando (CMD):** ao rodar `clearpath setup`, o Clear Path também cria `%LOCALAPPDATA%\clearpath\init.cmd` com `doskey cd=...` e mostra o caminho para usar na sessão ou no `AutoRun`.

### Compilando direto do código-fonte

O Clear Path é escrito em **Go 1.24 puro, sem dependências externas** (um único binário autocontido):

```bash
git clone https://github.com/helvinho/clearpath.git
cd clearpath
go build -o ~/.local/bin/clearpath ./cmd/clearpath
clearpath setup
```

<details>
<summary>Compilar no Windows (PowerShell)</summary>

```powershell
git clone https://github.com/helvinho/clearpath.git
cd clearpath
New-Item -ItemType Directory -Force "$env:LOCALAPPDATA\clearpath" | Out-Null
go build -o "$env:LOCALAPPDATA\clearpath\clearpath.exe" ./cmd/clearpath
& "$env:LOCALAPPDATA\clearpath\clearpath.exe" setup
```
</details>

---

## Atualização

A partir da **`v0.2.0`**, atualizar é apenas um comando:

```bash
clearpath update
```

Ou apenas verifique se existe versão nova sem baixar nada:

```bash
clearpath update --check
```

As atualizações vêm exclusivamente de [GitHub Releases](https://github.com/helvinho/clearpath/releases), validam o hash **SHA-256** no `checksums.txt` e trocam o binário com segurança sem mexer nos seus favoritos, recentes ou preferências. Os scripts de instalação (`install.sh` e `install.ps1`) também validam o mesmo hash **SHA-256** antes de extrair qualquer arquivo da release.

---

## Atalhos de teclado

| Tecla | Ação |
| :--- | :--- |
| `↑` / `↓` | Mover pela lista (`PageUp` / `PageDown` / `Home` / `End` também funcionam) |
| Digitar | Busca instantânea em subpastas, atalhos, favoritos e recentes |
| `Enter` | **Entrar imediatamente** na pasta selecionada e voltar ao terminal nela |
| `→` | Abrir a pasta na árvore, sem sair do navegador |
| `←` (ou `Backspace` com busca vazia) | Fechar a pasta, ou subir um nível |
| `Tab` | Alternar entre a **árvore de pastas** e **Favoritos, Recentes e Atalhos** |
| `Ctrl+F` | Favoritar ou desfavoritar (`★`) a pasta selecionada |
| `Ctrl+T` | Mostrar ou esconder os arquivos na árvore |
| `Ctrl+O` | Mostrar ou esconder pastas ocultas (`.git`, `.config`, etc.) |
| `Ctrl+L` | Alternar idioma entre **Português (PT-BR)** e **Inglês (EN)** |
| `Ctrl+U` | Limpar o campo de busca |
| `?` | Mostrar todas as teclas |
| `Ctrl+Z` | Suspender o Clear Path e voltar ao shell; rode `fg` para retomar (macOS/Linux) |
| `Esc` | Limpar a busca (ou sair sem mudar de pasta) |
| `Ctrl+C` | Sair imediatamente |

No Windows, aperte `←` na raiz de um disco (`C:\`) para ver os discos disponíveis.

---

## Busca rápida e privacidade por padrão

- **Busca recursiva veloz:** usa busca em largura (BFS) com limite seguro (até 4 níveis na pasta atual e 3 níveis nos atalhos, teto de 4.000 pastas). O índice fica em cache no arquivo `index-cache.json` e é reaproveitado enquanto a data de modificação das pastas verificadas não mudar — pastas novas, renomeadas ou removidas aparecem na hora. A busca lê apenas nomes de pastas (`Ctrl+T` também lista nomes de arquivos; o conteúdo deles nunca é lido) e pula automaticamente diretórios pesados (`node_modules`, `.git`, caches, `.venv`, `Library`/`AppData` diretamente na sua pasta pessoal e árvores `vendor` do Go).
- **100% offline por padrão:** **zero telemetria**, **zero analytics** e **zero chamadas de rede em segundo plano**. O único comando que acessa a internet é o `clearpath update`, e só quando você executa.
- **Zero dependências externas em Go:** usa somente a biblioteca padrão oficial do Go, facilitando auditoria completa do código.
- **Armazenamento 100% local:** idioma, preferências de ocultas e de arquivos, favoritos, até 30 pastas recentes e o cache de nomes de pastas (`index-cache.json`) ficam em:
  - **macOS:** `~/Library/Application Support/clearpath/state.json`
  - **Windows:** `%AppData%\clearpath\state.json`
  - **Linux:** `~/.config/clearpath/state.json`

---

## Comandos da CLI

```bash
clearpath setup [--shell zsh|bash|powershell|cmd]      # Embute no comando cd
clearpath update [--check]                             # Atualiza via GitHub Releases (SHA-256)
clearpath status                                       # Mostra binário, config, idioma e shells
clearpath config lang <pt|en>                          # Define o idioma padrão
clearpath config hidden <on|off>                       # Pastas ocultas por padrão
clearpath init <zsh|bash|powershell|cmd>               # Imprime o script de integração
clearpath uninstall [--shell zsh|bash|powershell|cmd]  # Remove a integração do cd
clearpath uninstall --purge [--yes]                    # Remove tudo, inclusive favoritos e o programa
```

---

## Desinstalação

Para voltar ao `cd` padrão do sistema a qualquer momento:

```bash
clearpath uninstall
```

O comando remove **apenas** o bloco `# >>> clearpath initialize >>> ... # <<< clearpath initialize <<<` do seu perfil sem tocar no resto das suas configurações.

Para apagar também favoritos, recentes, preferências e o próprio programa:

```bash
clearpath uninstall --purge
```

Ele mostra o que será apagado e pergunta antes (`--yes` pula a pergunta). Só apaga arquivos criados pelo Clear Path e não mexe no seu `PATH`, porque outros programas podem usar a mesma pasta. No Windows, ele mostra o caminho do programa para você apagar.

---

## Licença

Distribuído sob a [Licença MIT](LICENSE) © 2026 [helvinho](https://github.com/helvinho).
