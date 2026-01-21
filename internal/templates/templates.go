package templates

import (
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"path/filepath"
)

type templateStorage struct {
	tmpl *template.Template
}

func NewTemplateStorage(dir string) (*templateStorage, error) {
	pattern := filepath.Join(dir, "*.html")
	tmpl := template.New("templateStorage").Delims("[[", "]]")
	tmpl, err := tmpl.ParseGlob(pattern)
	if err != nil {
		return nil, fmt.Errorf("new template storage: %v", err)
	}
	tmplS := &templateStorage{
		tmpl: tmpl,
	}
	return tmplS, nil
}

func (tS *templateStorage) Render(ctx context.Context, w http.ResponseWriter, tmplName string, data map[string]any) {
	slog.InfoContext(ctx, "Render page",
		slog.String("page name", tmplName),
	)

	err := tS.tmpl.ExecuteTemplate(w, tmplName, data)
	if err != nil {
		slog.ErrorContext(ctx, "Render: "+err.Error(),
			slog.String("page name", tmplName),
			"data", data,
		)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
}
