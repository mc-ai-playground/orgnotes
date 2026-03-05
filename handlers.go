package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
	"time"
)

// ─── Template data ──────────────────────────────────────────────────────────

type pageData struct {
	PageTitle  string
	Notes      []*Note
	Note       *Note
	ActiveSlug string
	HTML       template.HTML
	Today      string
	BodyJSON   template.JS
}

// ─── Server / templates ─────────────────────────────────────────────────────

type server struct {
	tpls map[string]*template.Template
}

func makeTpl(pageTplSrc string) *template.Template {
	src := baseTpl + sidebarTpl + pageTplSrc
	return template.Must(template.New("base").Parse(src))
}

func newServer() *server {
	indexSrc := strings.ReplaceAll(indexTpl, `{{define "index"}}`, `{{define "body"}}`)
	editSrc  := strings.ReplaceAll(editTpl,  `{{define "edit"}}`,  `{{define "body"}}`)
	viewSrc  := strings.ReplaceAll(viewTpl,  `{{define "view"}}`,  `{{define "body"}}`)
	return &server{
		tpls: map[string]*template.Template{
			"index": makeTpl(indexSrc),
			"edit":  makeTpl(editSrc),
			"view":  makeTpl(viewSrc),
		},
	}
}

func (s *server) notes() []*Note {
	ns, _ := listNotes()
	return ns
}

func (s *server) render(w http.ResponseWriter, page string, data pageData) {
	tpl, ok := s.tpls[page]
	if !ok {
		http.Error(w, "unknown page template: "+page, 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpl.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

// ─── Page handlers ──────────────────────────────────────────────────────────

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	s.render(w, "index", pageData{
		PageTitle: "orgnotes",
		Notes:     s.notes(),
	})
}

func (s *server) handleNew(w http.ResponseWriter, r *http.Request) {
	s.render(w, "edit", pageData{
		PageTitle: "New Note — orgnotes",
		Notes:     s.notes(),
		Note:      &Note{},
		Today:     time.Now().Format("2006-01-02"),
		BodyJSON:  template.JS(`""`),
	})
}

func (s *server) handleEdit(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/edit/")
	n, err := loadNoteBySlug(slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	bodyJSON, _ := json.Marshal(n.Body)
	s.render(w, "edit", pageData{
		PageTitle:  n.Title + " — orgnotes",
		Notes:      s.notes(),
		Note:       n,
		ActiveSlug: slug,
		Today:      time.Now().Format("2006-01-02"),
		BodyJSON:   template.JS(bodyJSON),
	})
}

func (s *server) handleView(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/note/")
	n, err := loadNoteBySlug(slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	html := renderNote(n.Body)
	s.render(w, "view", pageData{
		PageTitle:  n.Title + " — orgnotes",
		Notes:      s.notes(),
		Note:       n,
		ActiveSlug: slug,
		HTML:       template.HTML(html),
	})
}

// ─── API handlers ───────────────────────────────────────────────────────────

func jsonErr(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (s *server) handleSave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req struct {
		ID   string `json:"id"`   // current filename stem; empty on first save
		Body string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, "bad request")
		return
	}

	n := &Note{
		Body:      req.Body,
		Title:     extractTitle(req.Body),
		CreatedAt: time.Now(), // only used on first save
		UpdatedAt: time.Now(),
	}

	// On subsequent saves, load existing note to preserve CreatedAt and capture old slug.
	oldSlugStr := ""
	if req.ID != "" {
		if existing, err := loadNote(req.ID); err == nil {
			n.CreatedAt = existing.CreatedAt
			oldSlugStr = existing.Slug
		}
	}

	if err := saveNote(n, req.ID); err != nil {
		jsonErr(w, "failed to save: "+err.Error())
		return
	}

	// If the slug changed, notify all WebSocket sessions so they update their URL.
	if oldSlugStr != "" && oldSlugStr != n.Slug {
		globalHub.NotifySlugChange(oldSlugStr, n.Slug, n.ID, n.Title)
	}

	_ = json.NewEncoder(w).Encode(map[string]string{
		"id":    n.ID,
		"slug":  n.Slug,
		"title": n.Title,
	})
}

func (s *server) handleDelete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		jsonErr(w, "bad request")
		return
	}
	if err := deleteNote(req.ID); err != nil {
		jsonErr(w, "failed to delete")
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"ok": "1"})
}

func (s *server) handlePreview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, "bad request")
		return
	}
	html := renderNote(req.Body)
	_ = json.NewEncoder(w).Encode(map[string]string{"html": html})
}
