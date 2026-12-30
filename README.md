# Clear Path

**Navegue pelas pastas do seu computador pelo terminal sem decorar comandos complicados.**

Você abre o terminal no **macOS** ou no **Windows**, digita apenas:

```bash
cd
```

E **pronto**: o Clear Path abre embutido direto no seu `cd`, mostrando suas pastas, atalhos (Home, Área de Trabalho, Downloads, Documentos, Projetos), favoritos e recentes — com busca instantânea que funciona até sem acentos (`musica` encontra `Músicas`, `area` encontra `Área de Trabalho`).

```text
▸ Clear Path · Navegação simples de pastas                               [PT]
~ › Projetos
Buscar: █ digite o nome de qualquer pasta...
 Pastas aqui (5) · Atalhos e Favoritos (6) · Recentes (3)
─────────────────────────────────────────────────────────────────────────────
  ✓ Entrar nesta pasta (Projetos)      │ Prévia da pasta
▸ ● Clear Path                         │ ~ › Projetos › Clear Path
  ● meus-sites                         │ 4 pasta(s) · 3 arquivo(s)
  ★ estudos                            │ ● cmd
  ● documentos-trabalho                │ ● internal
  ↩ .. (Voltar uma pasta)              │ ● scripts
                                       │ · go.mod
─────────────────────────────────────────────────────────────────────────────
↑↓ mover · → abrir · ← voltar · Enter entrar · Tab abas · Ctrl+F favoritar · Esc sair
```

---

## Como o `cd` funciona com o Clear Path

| Você digita | O que acontece |
| :--- | :--- |
| `cd` | Abre o navegador visual de pastas. Escolha com as setas e aperte `Enter` para entrar! |
| `cd musica` | Se a pasta não existir com esse nome exato, abre o Clear Path **já filtrando** por `musica` (ignora acentos e maiúsculas!). |
| `cd Documentos` | Se a pasta existe exatamente ali, entra na hora **e** salva nos Recentes. |
| `cd meus projetos` | Funciona mesmo com espaços no nome da pasta, sem precisar de aspas. |
| `cd ..` / `cd ~` / `cd -` | Continua funcionando normalmente como você já espera. |

---

## Instalação

### macOS (Terminal / zsh / bash)

Com o script automático (baixa a release quando disponível ou compila localmente se você tiver o Go instalado):

```bash
curl -fsSL https://raw.githubusercontent.com/helvinho/clearpath/main/scripts/install.sh | sh
```

Depois reinicie o terminal ou execute:

```bash
source ~/.zshrc   # ou source ~/.bashrc no bash
```

### Windows (PowerShell 5.1 / PowerShell 7)

```powershell
irm https://raw.githubusercontent.com/helvinho/clearpath/main/scripts/install.ps1 | iex
```

Depois feche e abra o terminal novamente (ou execute `. $PROFILE`).

> **Dica para CMD (Prompt de Comando):** ao rodar `clearpath setup`, o Clear Path também cria `%LOCALAPPDATA%\clearpath\init.cmd` com o atalho `doskey cd=...` e mostra o caminho para usar na sessão ou no `AutoRun`.

### Compilando direto do código-fonte (agora mesmo, antes da tag `v1.0.0`)

O Clear Path é escrito em **Go puro sem dependências externas** — compila em segundos em um único binário leve (~2–3 MB):

**macOS / Linux:**
```bash
git clone https://github.com/helvinho/clearpath.git
cd clearpath
mkdir -p ~/.local/bin
go build -o ~/.local/bin/clearpath ./cmd/clearpath
~/.local/bin/clearpath setup
```

**Windows (PowerShell):**
```powershell
git clone https://github.com/helvinho/clearpath.git
cd clearpath
New-Item -ItemType Directory -Force "$env:LOCALAPPDATA\clearpath" | Out-Null
go build -o "$env:LOCALAPPDATA\clearpath\clearpath.exe" ./cmd/clearpath
& "$env:LOCALAPPDATA\clearpath\clearpath.exe" setup
```

---

## Atalhos de teclado

| Tecla | Ação |
| :--- | :--- |
| `↑` / `↓` | Mover pela lista (`PageUp`/`PageDown`/`Home`/`End` também funcionam) |
| `Digitar` | Filtrar instantaneamente (busca na pasta atual, atalhos, favoritos e recentes) |
| `Enter` | **Entrar imediatamente** na pasta selecionada e voltar ao terminal nela |
| `→` | Espiar / abrir dentro da pasta sem sair do navegador |
| `←` (ou `Backspace` com busca vazia) | Voltar para a pasta anterior |
| `Tab` / `Shift+Tab` | Trocar entre **Pastas aqui**, **Atalhos e Favoritos** e **Recentes** |
| `Ctrl+F` | Favoritar / desfavoritar (`★`) a pasta selecionada |
| `Ctrl+O` | Mostrar ou esconder pastas ocultas (`.git`, `.config`, etc.) |
| `Ctrl+L` | Alternar idioma entre **Português (PT-BR)** e **Inglês (EN)** |
| `Ctrl+U` | Limpar campo de busca |
| `Esc` | Limpa a busca (ou sai sem mudar de pasta se a busca estiver vazia) |
| `Ctrl+C` | Sair imediatamente |

No Windows, quando você chega na raiz de um disco (`C:\`), aparece a opção **⊞ Trocar disco (C:, D:, ...)** para mudar facilmente entre unidades.

---

## Comandos extras da CLI

```bash
clearpath setup                    # Embute no cd dos seus shells detectados
clearpath setup --shell zsh        # Instala apenas em um shell específico (zsh, bash, powershell, cmd)
clearpath update                   # Atualiza para a última versão (verifica SHA-256)
clearpath update --check           # Só checa se existe versão nova sem baixar
clearpath status                   # Mostra onde está instalado, binário, config e idioma
clearpath config lang en           # Muda o idioma padrão para inglês (ou 'pt')
clearpath config hidden on         # Exibe pastas ocultas por padrão (ou 'off')
clearpath uninstall                # Remove tudo de forma limpa e volta ao cd original
```

---

## Desinstalação

Para voltar ao `cd` padrão do sistema a qualquer momento:

```bash
clearpath uninstall
```

O comando remove apenas o bloco `# >>> clearpath initialize >>> ... # <<< clearpath initialize <<<` do seu perfil sem tocar no resto das suas configurações.

---

## English Summary

**Clear Path** is a zero-dependency Go terminal folder navigator embedded directly into your `cd` command on **macOS, Windows, and Linux**.

- Type `cd` with no arguments to browse visually with live folder previews, system shortcuts (`Home`, `Desktop`, `Downloads`, `Documents`, `Projects`), favorites (`Ctrl+F`), and recents.
- Type `cd <partial>` (accent-insensitive fuzzy search) to jump straight to matching folders anywhere.
- Existing paths (`cd Documents`, `cd ..`, `cd ~`, `cd -`, or even unquoted names with spaces) keep working natively and get logged into recents.
- Switch between **Portuguese (PT-BR)** and **English (EN)** anytime with `Ctrl+L` or `clearpath config lang en`.
- Cleanly uninstall anytime with `clearpath uninstall`.

## Licença

MIT © 2026 [helvinho](https://github.com/helvinho)
