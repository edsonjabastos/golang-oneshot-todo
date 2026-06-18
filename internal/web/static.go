package web

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

//go:embed all:static
var staticFiles embed.FS

func Handler() http.Handler {
	staticRoot, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}

	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		filePath, ok := resolve(staticRoot, cleanPath(request.URL.Path))
		if !ok {
			if _, err := fs.Stat(staticRoot, "index.html"); err == nil {
				filePath = "index.html"
			} else {
				writeMissingUI(response)
				return
			}
		}

		data, err := fs.ReadFile(staticRoot, filePath)
		if err != nil {
			http.NotFound(response, request)
			return
		}

		info, err := fs.Stat(staticRoot, filePath)
		if err != nil {
			http.NotFound(response, request)
			return
		}

		if contentType := mime.TypeByExtension(path.Ext(filePath)); contentType != "" {
			response.Header().Set("Content-Type", contentType)
		}

		http.ServeContent(response, request, path.Base(filePath), info.ModTime(), bytes.NewReader(data))
	})
}

func cleanPath(rawPath string) string {
	cleaned := path.Clean("/" + strings.TrimPrefix(rawPath, "/"))
	if cleaned == "/" {
		return "index.html"
	}
	return strings.TrimPrefix(cleaned, "/")
}

func resolve(staticRoot fs.FS, requestPath string) (string, bool) {
	candidates := []string{requestPath}
	if path.Ext(requestPath) == "" {
		candidates = append(candidates, requestPath+".html", path.Join(requestPath, "index.html"))
	}

	for _, candidate := range candidates {
		info, err := fs.Stat(staticRoot, candidate)
		if err == nil && !info.IsDir() {
			return candidate, true
		}
	}

	return "", false
}

func writeMissingUI(response http.ResponseWriter) {
	response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	response.WriteHeader(http.StatusOK)
	fmt.Fprintln(response, "UI not built yet. Run `make build-standalone` for the embedded app, or run `make dev-ui` beside `make dev-api`.")
}
