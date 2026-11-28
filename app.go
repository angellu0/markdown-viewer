package main

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

// Version se puede sobrescribir al compilar: -ldflags "-X main.Version=1.2.3".
var Version = "0.1.0"

// OpenResult es el documento ya renderizado que recibe el frontend.
type OpenResult struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Dir  string `json:"dir"`
	HTML string `json:"html"`
}

// Info describe la aplicación para la pantalla "Acerca de".
type Info struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Runtime  string `json:"runtime"`
	Platform string `json:"platform"`
}

type App struct {
	ctx     context.Context
	recents *recentStore
	md      goldmark.Markdown
	initial string

	mu      sync.Mutex
	watcher *fsnotify.Watcher
	files   map[string]string      // clave normalizada -> ruta original
	dirs    map[string]int         // directorio vigilado -> nº de archivos abiertos en él
	timers  map[string]*time.Timer // debounce por archivo
}

func NewApp(initial string) *App {
	return &App{
		recents: newRecentStore(),
		initial: initial,
		files:   map[string]string{},
		dirs:    map[string]int{},
		timers:  map[string]*time.Timer{},
		md: goldmark.New(
			goldmark.WithExtensions(extension.GFM, extension.Footnote),
			goldmark.WithParserOptions(parser.WithAutoHeadingID()),
			goldmark.WithRendererOptions(gmhtml.WithHardWraps()),
		),
	}
}

// key normaliza una ruta para usarla como clave (Windows no distingue mayúsculas).
func key(p string) string {
	p = filepath.Clean(p)
	if goruntime.GOOS == "windows" {
		return strings.ToLower(p)
	}
	return p
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	a.mu.Lock()
	a.watcher = w
	a.mu.Unlock()
	go a.watchLoop(w)
}

func (a *App) shutdown(context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.watcher != nil {
		a.watcher.Close()
		a.watcher = nil
	}
}

// onSecondInstance recibe los argumentos de una segunda ejecución: abre el
// archivo como pestaña nueva y trae la ventana al frente.
func (a *App) onSecondInstance(data options.SecondInstanceData) {
	for _, arg := range data.Args {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if !filepath.IsAbs(arg) {
			arg = filepath.Join(data.WorkingDirectory, arg)
		}
		runtime.EventsEmit(a.ctx, "open-path", arg)
		break
	}
	runtime.WindowUnminimise(a.ctx)
	runtime.Show(a.ctx)
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
}

func (a *App) render(path string) (*OpenResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8
	var buf bytes.Buffer
	if err := a.md.Convert(data, &buf); err != nil {
		return nil, err
	}
	return &OpenResult{
		Path: path,
		Name: filepath.Base(path),
		Dir:  filepath.Dir(path),
		HTML: buf.String(),
	}, nil
}

// About devuelve los datos de la aplicación.
func (a *App) About() Info {
	return Info{
		Name:     "Markdown Viewer",
		Version:  Version,
		Runtime:  goruntime.Version(),
		Platform: goruntime.GOOS + "/" + goruntime.GOARCH,
	}
}

// Initial devuelve el archivo pasado por línea de comandos (o "").
func (a *App) Initial() string { return a.initial }

// Open renderiza el archivo, lo agrega a recientes y empieza a vigilarlo.
func (a *App) Open(path string) (*OpenResult, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	if known, ok := a.files[key(abs)]; ok {
		abs = known // conserva la grafía de la primera apertura
	}
	a.mu.Unlock()

	res, err := a.render(abs)
	if err != nil {
		return nil, err
	}
	a.recents.Add(abs)
	a.watch(abs)
	return res, nil
}

// CloseFile deja de vigilar un archivo cuando se cierra su pestaña.
func (a *App) CloseFile(path string) { a.unwatch(path) }

// Pick abre el diálogo nativo y devuelve la ruta elegida (o "").
func (a *App) Pick() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Abrir Markdown",
		Filters: []runtime.FileFilter{
			{DisplayName: "Markdown (*.md;*.markdown;*.txt)", Pattern: "*.md;*.markdown;*.txt"},
			{DisplayName: "Todos los archivos", Pattern: "*.*"},
		},
	})
}

func (a *App) Recents() []Recent     { return a.recents.List() }
func (a *App) RemoveRecent(p string) { a.recents.Remove(p) }
func (a *App) ClearRecents()         { a.recents.Clear() }

// watch vigila el directorio del archivo (los editores suelen reemplazar el
// archivo con un rename, por lo que vigilar solo el archivo pierde eventos).
func (a *App) watch(path string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	k := key(path)
	if a.watcher == nil {
		return
	}
	if _, ok := a.files[k]; ok {
		return
	}
	dir := filepath.Dir(path)
	if a.dirs[key(dir)] == 0 {
		if err := a.watcher.Add(dir); err != nil {
			return
		}
	}
	a.dirs[key(dir)]++
	a.files[k] = path
}

func (a *App) unwatch(path string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	k := key(path)
	orig, ok := a.files[k]
	if !ok {
		return
	}
	delete(a.files, k)
	if t := a.timers[k]; t != nil {
		t.Stop()
		delete(a.timers, k)
	}
	dir := filepath.Dir(orig)
	dk := key(dir)
	if a.dirs[dk]--; a.dirs[dk] <= 0 {
		delete(a.dirs, dk)
		if a.watcher != nil {
			_ = a.watcher.Remove(dir)
		}
	}
}

func (a *App) watchLoop(w *fsnotify.Watcher) {
	for {
		select {
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) == 0 {
				continue
			}
			k := key(ev.Name)
			a.mu.Lock()
			path, tracked := a.files[k]
			if tracked {
				if t := a.timers[k]; t != nil {
					t.Stop()
				}
				a.timers[k] = time.AfterFunc(120*time.Millisecond, func() {
					if res, err := a.render(path); err == nil {
						runtime.EventsEmit(a.ctx, "file-updated", res)
					}
				})
			}
			a.mu.Unlock()
		case _, ok := <-w.Errors:
			if !ok {
				return
			}
		}
	}
}

// localFiles sirve imágenes locales referenciadas por el documento:
// /_f?p=<ruta absoluta>. Solo extensiones de imagen.
type localFiles struct{}

var imageExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".svg": true, ".webp": true, ".bmp": true, ".ico": true,
}

func (localFiles) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/_f" {
		http.NotFound(w, r)
		return
	}
	p := filepath.Clean(r.URL.Query().Get("p"))
	if !filepath.IsAbs(p) || !imageExt[strings.ToLower(filepath.Ext(p))] {
		http.Error(w, "no permitido", http.StatusForbidden)
		return
	}
	http.ServeFile(w, r, p)
}
