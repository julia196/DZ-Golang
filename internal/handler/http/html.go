package handlerhttp

import (
	"html/template"
	"net/http"

	"mygo/templates"
)

var (
	indexTmpl   = template.Must(template.ParseFS(templates.FS, "index.html"))
	resultsTmpl = template.Must(template.ParseFS(templates.FS, "results.html"))
)

// PageData — данные для HTML-шаблонов.
type PageData struct {
	Query  string
	Movies []MovieView
}

// MovieView — то, что показываем в HTML.
type MovieView struct {
	ID       int
	Title    string
	Year     int
	Director string
}

// Index godoc
// @Summary      HTML-страница с формой поиска
// @Tags         html
// @Produce      html
// @Success      200  {string} string "HTML"
// @Router       / [get]
func (h *MovieHandler) Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = indexTmpl.Execute(w, PageData{Query: r.URL.Query().Get("q")})
}

// SearchResults godoc
// @Summary      HTML-страница с результатами поиска
// @Tags         html
// @Produce      html
// @Param        q query string false "Поисковый запрос"
// @Success      200  {string} string "HTML"
// @Router       /results [get]
func (h *MovieHandler) SearchResults(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")

	movies, err := h.uc.Search(r.Context(), q)
	if err != nil {
		http.Error(w, "search error", http.StatusInternalServerError)
		return
	}

	view := make([]MovieView, 0, len(movies))
	for _, m := range movies {
		view = append(view, MovieView{
			ID: m.ID, Title: m.Title, Year: m.Year, Director: m.Director,
		})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = resultsTmpl.Execute(w, PageData{Query: q, Movies: view})
}
