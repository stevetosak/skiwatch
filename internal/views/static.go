package views

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
)

//go:embed static
var embedded embed.FS

// staticFiles is static/ itself, so skiwatch.css is at its root.
var staticFiles = mustSub(embedded, "static")

// asset returns the address of a file in static/. It holds a hash of the
// content, so a browser can keep the file for ever and still gets a new one.
func asset(name string) string {
	content, err := fs.ReadFile(staticFiles, name)
	if err != nil {
		panic(err) // the name is wrong in a template
	}
	sum := sha256.Sum256(content)
	return "/static/" + name + "?v=" + hex.EncodeToString(sum[:6])
}

// Static serves the files under /static/.
func Static() http.Handler {
	files := http.StripPrefix("/static/", http.FileServerFS(staticFiles))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("v") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	})
}

func mustSub(files fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(files, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
