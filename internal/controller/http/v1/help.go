package v1

import (
	"net/http"
	"path"
	"strings"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const (
	helpPrefix       = "/api/v1/help/"
	helpContentType  = "text/html; charset=windows-1251"
	helpCacheControl = "public, max-age=86400"
)

func (h *Handlers) HelpPage(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, helpPrefix)
	if name == "" || strings.HasSuffix(name, "/") {
		render.JSON(w, dto.ErrorResponse{Error: "page not found"}, http.StatusNotFound)

		return
	}

	if extension := strings.ToLower(path.Ext(name)); extension == ".htm" || extension == ".html" {
		w.Header().Set("Content-Type", helpContentType)
	}

	w.Header().Set("Cache-Control", helpCacheControl)

	http.StripPrefix(helpPrefix, http.FileServer(http.Dir(h.help.SourceDir))).ServeHTTP(w, r)
}
