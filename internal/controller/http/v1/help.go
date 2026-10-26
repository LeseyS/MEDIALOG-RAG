package v1

import (
	"net/http"
	"path"
	"strings"
)

const (
	helpPrefix       = "/api/v1/help/"
	helpContentType  = "text/html; charset=windows-1251"
	helpCacheControl = "public, max-age=86400"
)

func (h *Handlers) HelpPage(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, helpPrefix)
	if name == "" || strings.HasSuffix(name, "/") {
		writeError(w, http.StatusNotFound, "page not found")

		return
	}

	if extension := strings.ToLower(path.Ext(name)); extension == ".htm" || extension == ".html" {
		w.Header().Set("Content-Type", helpContentType)
	}

	w.Header().Set("Cache-Control", helpCacheControl)

	http.StripPrefix(helpPrefix, http.FileServer(http.Dir(h.help.SourceDir))).ServeHTTP(w, r)
}
