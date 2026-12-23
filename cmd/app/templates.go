package main

import (
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type templateData struct {
	Flash string
}

func loadTemplateCache() (map[string]*template.Template, error) {
	files := os.DirFS("./assets")
	cache := map[string]*template.Template{}

	pages, err := fs.Glob(files, "html/pages/*.tmpl")
	if err != nil {
		return nil, err
	}
	for _, page := range pages {
		name := strings.TrimSuffix(filepath.Base(page), ".tmpl")
		patterns := []string{
			"html/base.tmpl",
			page,
			"html/partials/*.tmpl"}
		ts, err := template.New(name).ParseFS(files, patterns...)
		if err != nil {
			return nil, err
		}
		cache[name] = ts
	}
	return cache, nil
}

func (app *application) newTemplateData(r *http.Request) templateData {
	return templateData{}
}
