package deliveryhttp

import (
	"fmt"
	"html/template"
	"io"
	"time"

	"share-qr/web"
)

type Templates struct {
	tmpl *template.Template
}

func NewTemplates() (*Templates, error) {
	funcs := template.FuncMap{
		"formatSize": formatSize,
		"formatTime": func(t time.Time) string {
			if t.IsZero() {
				return "-"
			}
			return t.Local().Format("2006-01-02 15:04")
		},
		"displayPath": func(path string) string {
			if path == "" {
				return "/"
			}
			return "/" + path
		},
	}

	tmpl, err := template.New("").Funcs(funcs).ParseFS(web.TemplatesFS(), "*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	return &Templates{tmpl: tmpl}, nil
}

func (t *Templates) Render(w io.Writer, name string, data any) error {
	return t.tmpl.ExecuteTemplate(w, name, data)
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	value := float64(size)
	suffixes := []string{"KB", "MB", "GB", "TB"}
	index := -1
	for value >= unit && index < len(suffixes)-1 {
		value /= unit
		index++
	}
	return fmt.Sprintf("%.1f %s", value, suffixes[index])
}
