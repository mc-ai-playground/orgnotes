package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"
)

// ─── Colours ─────────────────────────────────────────────────────────────────

var cursorColors = []string{
	"#e06c75", // red
	"#61afef", // blue
	"#98c379", // green
	"#e5c07b", // yellow
	"#c678dd", // purple
	"#56b6c2", // cyan
	"#d19a66", // orange
	"#be5046", // dark red
}

// ─── Session ──────────────────────────────────────────────────────────────────

// Session represents a single browser connection to a document room.
type Session struct {
	ID    string // random hex, assigned on join
	Color string // cursor colour assigned from palette
	Name  string // display name set by the client
	send  chan []byte
}

// ─── Message types ───────────────────────────────────────────────────────────

const (
	MsgTypeInit        = "init"         // server → client: session identity
	MsgTypeAwareness   = "awareness"    // server → all:    presence list
	MsgTypeCursor      = "cursor"       // bidirectional:   cursor position
	MsgTypeOp          = "op"           // bidirectional:   OT operation
	MsgTypeAck         = "ack"          // server → client: op acknowledged
	MsgTypeSync        = "sync"         // server → client: full doc on join/reconnect
	MsgTypeReconcile   = "reconcile"    // server → client: full doc correction
	MsgTypeUpdate      = "update"       // client → server: plain-text snapshot
	MsgTypeSlugChanged = "slug-changed" // server → all:    note was renamed
	MsgTypeSetName     = "set-name"     // client → server: set display name
	MsgTypeNoteCreated = "note-created" // server → all:    new note appeared
	MsgTypeNoteDeleted = "note-deleted" // server → all:    note was removed
	MsgTypePing        = "ping"         // client → server: keepalive
)

// Envelope is the JSON wrapper for all WebSocket messages.
type Envelope struct {
	Type    string          `json:"type"`
	From    string          `json:"from,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// ─── Room ─────────────────────────────────────────────────────────────────────

// Room holds all active sessions for one document.
type Room struct {
	slug      string
	mu        sync.RWMutex
	sessions  map[string]*Session
	plainText string // latest plain-text content, kept in sync for persistence
	colorIdx  int    // next palette index to assign
}

func newRoom(slug string) *Room {
	return &Room{slug: slug, sessions: make(map[string]*Session)}
}

// join registers a new session, assigning it an ID and colour.
func (r *Room) join() *Session {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := &Session{
		ID:    randomHex(4),
		Color: cursorColors[r.colorIdx%len(cursorColors)],
		send:  make(chan []byte, 64),
	}
	r.colorIdx++
	r.sessions[s.ID] = s
	return s
}

// leave removes a session. Returns true if the room is now empty.
func (r *Room) leave(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, id)
	return len(r.sessions) == 0
}

// broadcast sends msg to all sessions except excludeID.
func (r *Room) broadcast(msg []byte, excludeID string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for id, s := range r.sessions {
		if id == excludeID {
			continue
		}
		select {
		case s.send <- msg:
		default: // slow client — drop rather than block
		}
	}
}

// sendTo delivers a message to a specific session.
func (r *Room) sendTo(id string, msg []byte) {
	r.mu.RLock()
	s, ok := r.sessions[id]
	r.mu.RUnlock()
	if ok {
		select {
		case s.send <- msg:
		default:
		}
	}
}

// setPlainText stores the latest plain-text content.
func (r *Room) setPlainText(text string) {
	r.mu.Lock()
	r.plainText = text
	r.mu.Unlock()
}

// getPlainText returns the latest plain-text content.
func (r *Room) getPlainText() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.plainText
}

// awareness returns a snapshot of all sessions for presence display.
func (r *Room) awareness() []map[string]string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]map[string]string, 0, len(r.sessions))
	for _, s := range r.sessions {
		out = append(out, map[string]string{
			"id":    s.ID,
			"color": s.Color,
			"name":  s.Name,
		})
	}
	return out
}

// setName updates the display name for a session.
func (r *Room) setName(sessionID, name string) {
	r.mu.Lock()
	if s, ok := r.sessions[sessionID]; ok {
		s.Name = name
	}
	r.mu.Unlock()
}

// ─── Hub ──────────────────────────────────────────────────────────────────────

// Hub manages all active rooms.
type Hub struct {
	mu    sync.RWMutex
	rooms map[string]*Room
}

var globalHub = &Hub{rooms: make(map[string]*Room)}

// getOrCreate returns the room for slug, creating it if necessary.
func (h *Hub) getOrCreate(slug string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r, ok := h.rooms[slug]; ok {
		return r
	}
	r := newRoom(slug)
	h.rooms[slug] = r
	return r
}

// getRoom returns the room for slug, or nil if it doesn't exist.
func (h *Hub) getRoom(slug string) *Room {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.rooms[slug]
}

// drop removes a room from the hub.
func (h *Hub) drop(slug string) {
	h.mu.Lock()
	delete(h.rooms, slug)
	h.mu.Unlock()
}

// broadcastAll sends msg to every session in every room.
func (h *Hub) broadcastAll(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, room := range h.rooms {
		room.mu.RLock()
		for _, s := range room.sessions {
			select {
			case s.send <- msg:
			default:
			}
		}
		room.mu.RUnlock()
	}
}

// NotifySlugChange broadcasts a slug-changed message to all sessions in the
// old room and re-registers the room under the new slug.
func (h *Hub) NotifySlugChange(oldSlug, newSlug, noteID, newTitle string) {
	if oldSlug == newSlug {
		return
	}
	h.mu.Lock()
	room, ok := h.rooms[oldSlug]
	if ok {
		delete(h.rooms, oldSlug)
		room.slug = newSlug
		h.rooms[newSlug] = room
	}
	h.mu.Unlock()
	if !ok {
		return
	}
	msg := marshalEnvelope(MsgTypeSlugChanged, "server", map[string]string{
		"id":      noteID,
		"oldSlug": oldSlug,
		"slug":    newSlug,
		"title":   newTitle,
	})
	room.broadcast(msg, "")
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func marshalEnvelope(typ, from string, payload any) []byte {
	raw, _ := json.Marshal(payload)
	b, _ := json.Marshal(Envelope{Type: typ, From: from, Payload: raw})
	return b
}
