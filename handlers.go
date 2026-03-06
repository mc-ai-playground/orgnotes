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
	PageTitle   string
	Notes       []*Note
	Note        *Note
	ActiveSlug  string
	HTML        template.HTML
	Today       string
	BodyJSON    template.JS
	ActionHref  string
	ActionLabel string
}

// ─── Server / templates ─────────────────────────────────────────────────────

type server struct {
	tpls map[string]*template.Template
}

func mustReadTpl(name string) string {
	b, err := templateFS.ReadFile("templates/" + name)
	if err != nil {
		panic("missing template: " + name)
	}
	return string(b)
}

func newServer() *server {
	base    := mustReadTpl("base.html")
	sidebar := mustReadTpl("sidebar.html")

	makeTpl := func(pageName, fileName string) *template.Template {
		page := strings.ReplaceAll(mustReadTpl(fileName), `{{define "`+pageName+`"}}`, `{{define "body"}}`)
		return template.Must(template.New("base").Parse(base + sidebar + page))
	}

	return &server{
		tpls: map[string]*template.Template{
			"index":     makeTpl("index", "index.html"),
			"edit":      makeTpl("edit", "edit.html"),
			"view":      makeTpl("view", "view.html"),
			"not-found": makeTpl("not-found", "not-found.html"),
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
		w.WriteHeader(http.StatusNotFound)
		s.render(w, "not-found", pageData{
			PageTitle: "Page not found",
			Notes:     s.notes(),
			HTML:      "The page you're looking for doesn't exist.",
		})
		return
	}
	s.render(w, "index", pageData{
		PageTitle: "orgnotes",
		Notes:     s.notes(),
	})
}

func (s *server) handleNew(w http.ResponseWriter, r *http.Request) {
	body := "#+TITLE: "
	bodyJSON, _ := json.Marshal(body)
	s.render(w, "edit", pageData{
		PageTitle: "New Note — orgnotes",
		Notes:     s.notes(),
		Note:      &Note{},
		Today:     time.Now().Format("2006-01-02"),
		BodyJSON:  template.JS(bodyJSON),
	})
}

func (s *server) handleEdit(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/edit/")
	n, err := loadNoteBySlug(slug)
	if err != nil {
		// Slug doesn't exist — open as a new note with the title pre-derived
		// from the slug so the first save will produce the same slug back.
		title := titleFromSlug(slug)
		body := "#+TITLE: " + title + "\n\n"
		bodyJSON, _ := json.Marshal(body)
		s.render(w, "edit", pageData{
			PageTitle: title + " — orgnotes",
			Notes:     s.notes(),
			Note:      &Note{}, // empty ID = treated as new by save handler
			Today:     time.Now().Format("2006-01-02"),
			BodyJSON:  template.JS(bodyJSON),
		})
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
		w.WriteHeader(http.StatusNotFound)
		s.render(w, "not-found", pageData{
			PageTitle:   "Note not found",
			Notes:       s.notes(),
			HTML:        "This note doesn't exist yet.",
			ActionHref:  "/edit/" + slug,
			ActionLabel: "Edit to create it →",
		})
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

	// Cancel any pending WS flush for this note — the HTTP save just wrote
	// authoritative content; a stale flush must not overwrite it.
	flusher.cancelFlush(n.Slug)
	if oldSlugStr != "" && oldSlugStr != n.Slug {
		flusher.cancelFlush(oldSlugStr)
	}

	// Keep the room's in-memory plainText in sync so any subsequent flush
	// (triggered by future WS ops) uses the correct base content.
	// Look up by old slug first (room may not be re-registered yet).
	roomSlug := n.Slug
	if oldSlugStr != "" && oldSlugStr != n.Slug {
		roomSlug = oldSlugStr
	}
	if room := globalHub.getRoom(roomSlug); room != nil {
		room.setPlainText(n.Body)
	}

	// If the slug changed, notify all WebSocket sessions so they update their URL.
	if oldSlugStr != "" && oldSlugStr != n.Slug {
		globalHub.NotifySlugChange(oldSlugStr, n.Slug, n.ID, n.Title)
	}

	// On first save of a brand-new note, tell all sessions to add it to their sidebar.
	if req.ID == "" {
		msg := marshalEnvelope(MsgTypeNoteCreated, "server", map[string]string{
			"id":    n.ID,
			"slug":  n.Slug,
			"title": n.Title,
		})
		globalHub.BroadcastAll(msg)
	}

	_ = json.NewEncoder(w).Encode(map[string]string{
		"id":    n.ID,
		"slug":  n.Slug,
		"title": n.Title,
		"body":  n.Body,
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

	// Tell all sessions to remove this note from their sidebar.
	slug := slugFromStem(req.ID)
	msg := marshalEnvelope(MsgTypeNoteDeleted, "server", map[string]string{
		"id":   req.ID,
		"slug": slug,
	})
	globalHub.BroadcastAll(msg)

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
