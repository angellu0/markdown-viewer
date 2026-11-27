# Markdown Viewer

Visualizador de Markdown de escritorio, ligero y rápido. Escrito en Go con [Wails](https://wails.io), usa el WebView del sistema en lugar de incluir un navegador propio.

| | |
|---|---|
| Ejecutable | ~11,7 MB |
| Instalador (Windows) | ~6,4 MB |
| Memoria en uso | ~32 MB |
| Plataformas | Windows (Linux previsto) |

## Funciones

- Renderizado de Markdown con GFM: tablas, listas de tareas, tachado, autoenlaces y notas al pie.
- Resaltado de sintaxis en bloques de código (Go, TypeScript, JavaScript, Java, Python, JSON, YAML, Bash, SQL y otros).
- Tema claro u oscuro según el sistema.
- Recarga automática al guardar el archivo, conservando la posición de scroll.
- Archivos recientes con su ruta, guardados entre sesiones (hasta 30).
- Imágenes locales con ruta relativa.
- Enlaces `http(s)` y `mailto` se abren en el sistema. Los enlaces a otros `.md` se abren dentro de la app.
- Panel lateral colapsable y atajos de teclado.
- Asociación de archivos `.md` y `.markdown` con el instalador de Windows.

El HTML crudo dentro del Markdown se descarta por seguridad.

## Atajos de teclado

| Atajo | Acción |
|---|---|
| `Ctrl+O` | Abrir archivo |
| `Ctrl+R` | Recientes |
| `Ctrl+1` ... `Ctrl+9` | Ir a la opción del panel según su orden |
| `Ctrl+B` | Contraer o expandir el panel |

## Uso

```
markdown-viewer.exe [archivo.md]
```

Sin argumentos muestra la lista de archivos recientes. Con el instalador, el doble clic sobre un `.md` lo abre directamente.

## Requisitos para compilar

- [Go](https://go.dev/dl/) 1.26 o superior (versión declarada en `go.mod`)
- [Wails CLI](https://wails.io/docs/gettingstarted/installation) v2: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- WebView2 en Windows (incluido en Windows 10 y 11)
- [NSIS](https://nsis.sourceforge.io) solo si quieres generar el instalador

No hace falta Node.js ni compilador de C en Windows. El frontend es HTML, CSS y JS plano, sin bundler.

## Compilar

```powershell
# Ejecutable
wails build -ldflags "-s -w" -trimpath -skipbindings

# Ejecutable e instalador (requiere NSIS en el PATH)
wails build -nsis -ldflags "-s -w" -trimpath -skipbindings
```

Los resultados quedan en `build/bin/`.

Para fijar la versión que muestra la pantalla "Acerca de":

```powershell
wails build -ldflags "-s -w -X main.Version=1.0.0"
```

Para desarrollar con recarga en caliente: `wails dev`.

## Estructura

```
.
├── main.go                  Ventana y configuración de Wails
├── app.go                   Renderizado, vigilancia de archivos y métodos expuestos al frontend
├── recents.go               Persistencia de archivos recientes
├── wails.json               Metadatos y asociaciones de archivo
├── frontend/dist/           Interfaz (HTML, CSS y JS planos)
│   ├── index.html
│   ├── app.js
│   ├── style.css
│   ├── logo.svg
│   └── hljs*.{js,css}       highlight.js y sus temas
└── build/
    ├── appicon.png          Icono fuente (1024x1024, fondo transparente)
    └── windows/             Icono .ico, manifiesto y script del instalador
```

Los archivos recientes se guardan en `%AppData%\markdown-viewer\recents.json` (en Linux, `~/.config/markdown-viewer/`).

## Cambiar el icono

Reemplaza `build/appicon.png` (PNG cuadrado de 1024x1024 con fondo transparente), borra `build/windows/icon.ico` y vuelve a compilar. Wails regenera el `.ico` solo cuando falta.

## Hoja de ruta

- [x] Visor con recientes, tema del sistema, resaltado de sintaxis y recarga automática
- [x] Panel lateral y pantalla "Acerca de"
- [x] Instalador de Windows con asociación de archivos
- [ ] Instancia única: abrir nuevos archivos en la ventana existente
- [ ] Arrastrar y soltar archivos
- [ ] Soporte para Linux
- [ ] Edición de documentos
- [ ] Pestañas de documentos

## Autor

Angel Lucero

- GitHub: [angellu0](https://github.com/angellu0)
- LinkedIn: [angellucero](https://www.linkedin.com/in/angellucero)
- Web: [angellucero.dev](https://angellucero.dev)
- Correo: angellucero.dev@gmail.com

## Licencia

Pendiente de definir.

## Créditos

- [Wails](https://wails.io)
- [goldmark](https://github.com/yuin/goldmark)
- [fsnotify](https://github.com/fsnotify/fsnotify)
- [highlight.js](https://highlightjs.org)
- Iconos de la interfaz: [Lucide](https://lucide.dev) (licencia ISC)
