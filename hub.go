package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"
)

// ─── Colours ────────────────────────────────────────────────────────────────

// cursorColors is the palette used to assign distinct colours to sessions.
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

// ─── Session ─────────────────────────────────────────────────────────────────

// Session represents a single browser connection to a document room.
type Session struct {
	ID    string // random hex, stable for the browser tab
	Color string // assigned cursor colour
	Name  string // display name set by the client
	send  chan []byte
}

// ─── Messages ────────────────────────────────────────────────────────────────

// MsgType constants for the JSON envelope exchanged over WebSocket.
const (
	MsgTypeInit        = "init"         // server → client: session identity
	MsgTypeAwareness   = "awareness"    // server → client: presence list
	MsgTypeCursor      = "cursor"       // bidirectional: cursor position
	MsgTypeOp          = "op"           // bidirectional: OT operation
	MsgTypeSync        = "sync"         // server → client: full doc on join
	MsgTypeUpdate      = "update"       // client → server: plain-text snapshot
	MsgTypeSlugChanged = "slug-changed" // server → client: note was renamed
	MsgTypeSetName     = "set-name"     // client → server: set display name
	MsgTypeNoteCreated = "note-created" // server → all: new note appeared
	MsgTypeNoteDeleted = "note-deleted" // server → all: note was removed
	MsgTypePing        = "ping"         // client → server keepalive
)

// Envelope is the JSON wrapper for all WebSocket messages.
type Envelope struct {
	Type    string          `json:"type"`
	From    string          `json:"from,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// ─── Room ────────────────────────────────────────────────────────────────────

// Room holds all active sessions for one document and the in-memory Yjs state.
type Room struct {
	slug     string
	mu       sync.RWMutex
	sessions map[string]*Session // sessionID → session
	// yjsState holds the accumulated Yjs binary update log.
	// Nil until the first Yjs update arrives.
	yjsState []byte
	// plainText is the latest plain-text content sent by a client alongside
	// a Yjs update. Used for disk persistence without needing to decode Yjs.
	plainText string
	// colorIdx tracks the next colour to assign.
	colorIdx int
}

func newRoom(slug string) *Room {
	return &Room{
		slug:     slug,
		sessions: make(map[string]*Session),
	}
}

// join registers a new session and assigns it an ID and colour.
func (r *Room) join() *Session {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := randomHex(4)
	color := cursorColors[r.colorIdx%len(cursorColors)]
	r.colorIdx++

	s := &Session{
		ID:    id,
		Color: color,
		send:  make(chan []byte, 64),
	}
	r.sessions[id] = s
	return s
}

// leave removes a session from the room. Returns true if the room is now empty.
func (r *Room) leave(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, id)
	return len(r.sessions) == 0
}

// broadcast sends msg to all sessions except the one with excludeID.
func (r *Room) broadcast(msg []byte, excludeID string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for id, s := range r.sessions {
		if id == excludeID {
			continue
		}
		select {
		case s.send <- msg:
		default:
			// Slow client — drop the message rather than blocking.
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

// setYjsState replaces the accumulated Yjs state.
func (r *Room) setYjsState(state []byte) {
	r.mu.Lock()
	r.yjsState = state
	r.mu.Unlock()
}

// getYjsState returns a copy of the current Yjs state.
func (r *Room) getYjsState() []byte {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.yjsState == nil {
		return nil
	}
	cp := make([]byte, len(r.yjsState))
	copy(cp, r.yjsState)
	return cp
}

// setPlainText stores the latest plain-text content from a client update.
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

// awareness returns a snapshot of all current sessions for presence display.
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

// Hub manages all rooms.
type Hub struct {
	mu    sync.Mutex
	rooms map[string]*Room // slug → room
}

var globalHub = &Hub{
	rooms: make(map[string]*Room),
}

// getOrCreate returns the room for slug, creating it if necessary.
func (h *Hub) getOrCreate(slug string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.rooms[slug]
	if !ok {
		r = newRoom(slug)
		h.rooms[slug] = r
	}
	return r
}

// getRoom returns the room for slug if it exists, or nil.
func (h *Hub) getRoom(slug string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.rooms[slug]
}

// BroadcastAll sends msg to every session in every room.
func (h *Hub) BroadcastAll(msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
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

// drop removes a room from the hub.
func (h *Hub) drop(slug string) {
	h.mu.Lock()
	delete(h.rooms, slug)
	h.mu.Unlock()
}

// NotifySlugChange broadcasts a slug-changed message to all sessions in the
// old room, then re-registers the room under the new slug so existing
// connections continue to work. Called by the HTTP save handler on rename.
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

// ─── Helpers ─────────────────────────────────────────────────────────────────

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func marshalEnvelope(typ, from string, payload any) []byte {
	raw, _ := json.Marshal(payload)
	env := Envelope{Type: typ, From: from, Payload: raw}
	b, _ := json.Marshal(env)
	return b
}
