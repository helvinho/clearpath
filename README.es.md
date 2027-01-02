<p align="center">
  <a href="README.md">English</a> • <a href="README.pt-BR.md">Português (BR)</a> • <b>Español</b>
</p>

<h1 align="center">▸ Clear Path</h1>

<p align="center">
  <b>Navegación visual y sencilla de carpetas integrada directamente en tu comando <code>cd</code>.</b><br>
  Cero dependencias externas · 100% sin conexión por defecto · macOS, Windows y Linux
</p>

<p align="center">
  <a href="https://github.com/helvinho/clearpath/releases/latest"><img src="https://img.shields.io/github/v/release/helvinho/clearpath?style=flat-square&color=00b4d8" alt="Última Versión"></a>
  <a href="https://github.com/helvinho/clearpath/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/helvinho/clearpath/ci.yml?branch=main&style=flat-square&label=CI" alt="Estado de CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" alt="Licencia MIT"></a>
  <img src="https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.24">
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-lightgrey?style=flat-square" alt="Plataformas">
</p>

---

Deja de memorizar rutas largas o pelear con errores al escribir en la terminal. Abre tu terminal en **macOS**, **Windows** o **Linux** y escribe solo:

```bash
cd
```

Y **Clear Path** se abre directamente dentro de tu `cd` con:

- **Árbol de carpetas** que abres y cierras con las flechas, sin salir de donde estás
- **Búsqueda recursiva instantánea en subcarpetas** (encuentra carpetas dentro de `Documentos`, `Escritorio`, `Descargas`, `Proyectos`, etc., incluso desde otro directorio)
- **Búsqueda difusa sin acentos** (`musica` encuentra `Músicas`, `area` encuentra `Área de Trabalho`)
- **Atajos, favoritos (`★`) y recientes** integrados
- **Interfaz bilingüe** (`PT-BR` y `EN`; sigue el idioma del sistema en la primera ejecución y cambia cuando quieras con `Ctrl+L`)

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

## Cómo funciona `cd` con Clear Path

| Escribes | Qué pasa |
| :--- | :--- |
| `cd` | Abre el navegador visual de carpetas. Muévete con las flechas y pulsa `Enter` para entrar. |
| `cd contratos` | Abre Clear Path **ya filtrando** por `contratos` — incluyendo subcarpetas (sin distinguir acentos ni mayúsculas). |
| `cd Documentos` | Entra al instante como el `cd` normal **y** guarda la visita en **Recientes**. |
| `cd mis proyectos` | Funciona incluso con espacios en el nombre de la carpeta, sin comillas. |
| `cd ..` / `cd ~` / `cd -` | Sigue funcionando de forma nativa como siempre. |

---

## Instalación

### macOS y Linux (`zsh` / `bash`)

```bash
curl -fsSL https://raw.githubusercontent.com/helvinho/clearpath/main/scripts/install.sh | sh && source ~/.zshrc
```

*(¿Usas `bash`? Cambia `source ~/.zshrc` por `source ~/.bashrc`.)*

### Windows (PowerShell 5.1 / PowerShell 7)

```powershell
irm https://raw.githubusercontent.com/helvinho/clearpath/main/scripts/install.ps1 | iex
```

Reinicia la terminal (o ejecuta `. $PROFILE`) y escribe simplemente `cd`.

> **Símbolo del sistema (CMD):** `clearpath setup` también genera `%LOCALAPPDATA%\clearpath\init.cmd` usando `doskey cd=...` y te muestra la ruta exacta para usarlo en tu sesión o en `AutoRun`.

### Compilar desde el código fuente

Clear Path está escrito en **Go 1.24 puro sin dependencias externas** (un único binario autocontenido):

```bash
git clone https://github.com/helvinho/clearpath.git
cd clearpath
go build -o ~/.local/bin/clearpath ./cmd/clearpath
clearpath setup
```

<details>
<summary>Compilar en Windows (PowerShell)</summary>

```powershell
git clone https://github.com/helvinho/clearpath.git
cd clearpath
New-Item -ItemType Directory -Force "$env:LOCALAPPDATA\clearpath" | Out-Null
go build -o "$env:LOCALAPPDATA\clearpath\clearpath.exe" ./cmd/clearpath
& "$env:LOCALAPPDATA\clearpath\clearpath.exe" setup
```
</details>

---

## Actualización

A partir de la **`v0.2.0`**, actualizar es un solo comando:

```bash
clearpath update
```

O comprueba si hay una nueva versión sin descargar nada:

```bash
clearpath update --check
```

Las actualizaciones se descargan únicamente desde [GitHub Releases](https://github.com/helvinho/clearpath/releases), verifican el hash **SHA-256** en `checksums.txt` y reemplazan el binario de forma segura sin tocar tus favoritos, recientes ni ajustes. Los scripts de instalación (`install.sh` e `install.ps1`) también verifican el mismo hash **SHA-256** antes de extraer cualquier archivo de la release.

---

## Atajos de teclado

| Tecla | Acción |
| :--- | :--- |
| `↑` / `↓` | Mover la selección (`PageUp` / `PageDown` / `Home` / `End` también funcionan) |
| Escribir texto | Búsqueda instantánea en subcarpetas, atajos, favoritos y recientes |
| `Enter` | **Entrar directamente** a la carpeta seleccionada y volver a la terminal en ella |
| `→` | Abrir la carpeta en el árbol, sin salir del navegador |
| `←` (o `Backspace` con búsqueda vacía) | Cerrar la carpeta, o subir un nivel |
| `Tab` | Cambiar entre el **árbol de carpetas** y **Favoritos, Recientes y Atajos** |
| `Ctrl+F` | Agregar o quitar carpeta de **Favoritos** (`★`) |
| `Ctrl+T` | Mostrar u ocultar los archivos en el árbol |
| `Ctrl+O` | Mostrar u ocultar carpetas ocultas (`.git`, `.config`, etc.) |
| `Ctrl+L` | Cambiar el idioma de la interfaz entre **Inglés (EN)** y **Portugués (PT-BR)** |
| `Ctrl+U` | Limpiar el campo de búsqueda |
| `?` | Mostrar todas las teclas |
| `Ctrl+Z` | Suspender Clear Path y volver a la shell; ejecuta `fg` para reanudar (macOS/Linux) |
| `Esc` | Limpiar la búsqueda (o salir sin cambiar de carpeta) |
| `Ctrl+C` | Salir inmediatamente |

En Windows, pulsa `←` en la raíz de un disco (`C:\`) para ver los discos disponibles.

---

## Búsqueda rápida y privacidad por diseño

- **Búsqueda recursiva veloz:** utiliza un recorrido en anchura (BFS) limitado (hasta 4 niveles desde la carpeta actual y 3 niveles en atajos, máximo 4.000 carpetas). El índice se guarda en caché en `index-cache.json` y se reutiliza mientras la fecha de modificación de las carpetas escaneadas no cambie, así las carpetas nuevas, renombradas o eliminadas aparecen al instante. La búsqueda solo lee nombres de carpetas (`Ctrl+T` también muestra nombres de archivos; nunca se lee su contenido) y omite directorios pesados (`node_modules`, `.git`, cachés, `.venv`, `Library`/`AppData` directamente bajo tu carpeta personal y árboles `vendor` de Go).
- **100% sin conexión por defecto:** **cero telemetría**, **cero analíticas** y **cero llamadas de red en segundo plano**. El único comando que usa la red es `clearpath update`, y solo cuando tú lo ejecutas.
- **Cero dependencias externas en Go:** solo utiliza la biblioteca estándar de Go, por lo que todo el código es fácil de auditar.
- **Solo almacenamiento local:** idioma, preferencias de ocultas y de archivos, favoritos, hasta 30 carpetas recientes y la caché de nombres de carpetas (`index-cache.json`) se guardan en:
  - **macOS:** `~/Library/Application Support/clearpath/state.json`
  - **Windows:** `%AppData%\clearpath\state.json`
  - **Linux:** `~/.config/clearpath/state.json`

---

## Comandos de la CLI

```bash
clearpath setup [--shell zsh|bash|powershell|cmd]      # Integrar en el comando cd
clearpath update [--check]                             # Actualizar desde GitHub Releases (SHA-256)
clearpath status                                       # Mostrar binario, config, idioma y shells
clearpath config lang <en|pt>                          # Definir idioma predeterminado
clearpath config hidden <on|off>                       # Mostrar carpetas ocultas por defecto
clearpath init <zsh|bash|powershell|cmd>               # Imprimir el script de integración
clearpath uninstall [--shell zsh|bash|powershell|cmd]  # Desinstalar limpiamente de cd
clearpath uninstall --purge [--yes]                    # Elimina todo, incluidos favoritos y el programa
```

---

## Desinstalación

Para volver al `cd` original de tu sistema en cualquier momento:

```bash
clearpath uninstall
```

Esto elimina **únicamente** el bloque `# >>> clearpath initialize >>> ... # <<< clearpath initialize <<<` de tu perfil sin tocar ninguna otra configuración.

Para borrar también favoritos, recientes, preferencias y el propio programa:

```bash
clearpath uninstall --purge
```

Muestra lo que se va a borrar y pregunta antes (`--yes` omite la pregunta). Solo borra archivos creados por Clear Path y no toca tu `PATH`, porque otros programas pueden usar la misma carpeta. En Windows, muestra la ruta del programa para que lo borres.

---

## Licencia

Distribuido bajo la [Licencia MIT](LICENSE) © 2026 [helvinho](https://github.com/helvinho).
