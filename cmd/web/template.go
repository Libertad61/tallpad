package main

import (
	"html/template"
	"path/filepath"
)

type TemplateCache map[string]*template.Template

func newTemplateCache() (TemplateCache, error) {
	cache := make(TemplateCache)
	pages, err := filepath.Glob("assets/templates/*.page.html")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		t, err := template.ParseFiles(page)
		if err != nil {
			return nil, err
		}
		t, err = t.ParseFiles("assets/templates/layout.html")
		if err != nil {
			return nil, err
		}
		name := filepath.Base(page)
		cache[name] = t
	}
	return cache, nil
}
