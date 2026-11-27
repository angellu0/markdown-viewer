package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

// OpenResult es el documento ya renderizado que recibe el frontend.
type OpenResult struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Dir  string `json:"dir"`
	HTML string `json:"html"`
}

type App struct {
	ctx     context.Context
	recents *recentStore
	md      goldmark.Markdown
	initial string

	mu      sync.Mutex
	watcher *fsnotify.Watcher
	current string
}

func NewApp(initial string) *App {
	return &App{
		recents: newRecentStore(),
		initial: initial,
		md: goldmark.New(
			goldmark.WithExtensions(extension.GFM, extension.Footnote),
			goldmark.WithParserOptions(parser.WithAutoHeadingID()),
			goldmark.WithRendererOptions(gmhtml.WithHardWraps()),
		),
	}
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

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

// Version se puede sobrescribir al compilar: -ldflags "-X main.Version=1.2.3".
var Version = "0.1.0"

// Info describe la aplicación para la pantalla "Acerca de".
type Info struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Runtime  string `json:"runtime"`
	Platform string `json:"platform"`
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
	res, err := a.render(abs)
	if err != nil {
		return nil, err
	}
	a.recents.Add(abs)
	a.watch(abs)
	return res, nil
}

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

func (a *App) Recents() []Recent        { return a.recents.List() }
func (a *App) RemoveRecent(p string)    { a.recents.Remove(p) }
func (a *App) ClearRecents()            { a.recents.Clear() }
func (a *App) Close()                   { a.unwatch() }
func (a *App) shutdown(context.Context) { a.unwatch() }

func (a *App) unwatch() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.watcher != nil {
		a.watcher.Close()
		a.watcher = nil
	}
	a.current = ""
}

// watch vigila el directorio (los editores suelen reemplazar el archivo
// con un rename, por lo que vigilar solo el archivo pierde eventos).
func (a *App) watch(path string) {
	a.unwatch()
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	if err := w.Add(filepath.Dir(path)); err != nil {
		w.Close()
		return
	}
	a.mu.Lock()
	a.watcher, a.current = w, path
	a.mu.Unlock()

	go func() {
		var timer *time.Timer
		for {
			select {
			case ev, ok := <-w.Events:
				if !ok {
					return
				}
				if filepath.Clean(ev.Name) != path || ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) == 0 {
					continue
				}
				if timer != nil {
					timer.Stop()
				}
				timer = time.AfterFunc(120*time.Millisecond, func() {
					if res, err := a.render(path); err == nil {
						runtime.EventsEmit(a.ctx, "file-updated", res)
					}
				})
			case _, ok := <-w.Errors:
				if !ok {
					return
				}
			}
		}
	}()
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
		http.Error(w, fmt.Sprint("no permitido"), http.StatusForbidden)
		return
	}
	http.ServeFile(w, r, p)
}
