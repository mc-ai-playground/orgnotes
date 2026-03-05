package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		// Accept connections from the same host only.
		// Behind a reverse proxy the Origin header will match the public domain.
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		host := r.Host
		return strings.Contains(origin, host)
	},
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 45 * time.Second
	maxMessageSize = 1 << 20 // 1 MB
)

// handleWS upgrades the connection and runs the session until the client
// disconnects. URL pattern: /ws/{slug}
func (s *server) handleWS(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/ws/")
	if slug == "" {
		http.Error(w, "missing slug", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	room := globalHub.getOrCreate(slug)
	session := room.join()

	log.Printf("ws: session %s joined room %q (color %s)", session.ID, slug, session.Color)

	// Send init message so the client knows its own identity and colour.
	initMsg := marshalEnvelope(MsgTypeInit, "server", map[string]string{
		"id":    session.ID,
		"color": session.Color,
	})
	room.sendTo(session.ID, initMsg)

	// Send authoritative document text to the joining client.
	// Prefer in-memory room text (kept current by edits); fall back to disk
	// so reconnecting clients after the room was dropped always get good state.
	// Skip for the _global room which holds no document.
	if slug != "_global" {
		syncText := room.getPlainText()
		if syncText == "" {
			if n, err := loadNoteBySlug(slug); err == nil {
				syncText = n.Body
				room.setPlainText(syncText) // warm the room cache
			}
		}
		if syncText != "" {
			syncMsg := marshalEnvelope(MsgTypeSync, "server", map[string]string{
				"text": syncText,
			})
			room.sendTo(session.ID, syncMsg)
		}
	}

	// Broadcast updated awareness to everyone (including new joiner).
	s.broadcastAwareness(room, "")

	// Run reader and writer in separate goroutines.
	done := make(chan struct{})
	go wsWriter(conn, session, done)
	wsReader(conn, session, room, slug, s)
	close(done)

	// Clean up.
	empty := room.leave(session.ID)
	log.Printf("ws: session %s left room %q", session.ID, slug)

	// Broadcast updated awareness after departure.
	if !empty {
		s.broadcastAwareness(room, "")
		// Clear the departed session's cursor from other clients.
		cursorClear := marshalEnvelope(MsgTypeCursor, session.ID, map[string]int{"pos": -1})
		room.broadcast(cursorClear, session.ID)
	} else {
		// Last client left — flush plain text to disk and drop the room.
		if text := room.getPlainText(); text != "" {
			s.flushToDisk(slug, text)
		}
		globalHub.drop(slug)
		log.Printf("ws: room %q closed", slug)
	}
}

// wsReader reads messages from the client and routes them.
func wsReader(conn *websocket.Conn, session *Session, room *Room, slug string, s *server) {
	defer conn.Close()
	conn.SetReadLimit(maxMessageSize)
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway,
				websocket.CloseAbnormalClosure) {
				log.Printf("ws read error (session %s): %v", session.ID, err)
			}
			return
		}

		var env Envelope
		if err := json.Unmarshal(msg, &env); err != nil {
			continue
		}

		switch env.Type {
		case MsgTypePing:
			// Nothing to do — pong is handled by the WebSocket layer.

		case MsgTypeOp:
			env.From = session.ID
			type opPayload struct {
				Type  string `json:"type"`
				Pos   int    `json:"pos"`
				Chars string `json:"chars,omitempty"`
				Len   int    `json:"len,omitempty"`
				Rev   int    `json:"rev"`
				From  string `json:"from"`
			}
			var p opPayload
			if err := json.Unmarshal(env.Payload, &p); err != nil {
				continue
			}
			p.From = session.ID
			raw, _ := json.Marshal(p)
			env.Payload = raw
			out, _ := json.Marshal(env)

			// Relay to other clients only — sender must NOT receive its own op back.
			room.broadcast(out, session.ID)

			// Send a lightweight ack to the sender so it can flush pending queue.
			ack := marshalEnvelope("ack", "server", map[string]int{"rev": p.Rev})
			room.sendTo(session.ID, ack)

			s.scheduleFlush(slug, room)

		case MsgTypeUpdate:
			// Plain-text snapshot for persistence and reconciliation.
			var payload struct {
				Text     string `json:"text"`
				Snapshot bool   `json:"snapshot"`
			}
			if err := json.Unmarshal(env.Payload, &payload); err != nil {
				continue
			}
			if payload.Text != "" {
				room.setPlainText(payload.Text)
				s.scheduleFlush(slug, room)
			}
			// If this is a full snapshot, broadcast a reconcile to other clients
			// so they can silently correct any accumulated drift when idle.
			if payload.Snapshot && payload.Text != "" {
				reconcile := marshalEnvelope("reconcile", session.ID, map[string]string{
					"text": payload.Text,
				})
				room.broadcast(reconcile, session.ID)
			}

		case MsgTypeCursor:
			// Relay cursor position to all other clients.
			env.From = session.ID
			out, _ := json.Marshal(env)
			room.broadcast(out, session.ID)

		case MsgTypeSetName:
			// Client is setting/updating its display name.
			var payload struct {
				Name string `json:"name"`
			}
			if err := json.Unmarshal(env.Payload, &payload); err != nil {
				continue
			}
			name := strings.TrimSpace(payload.Name)
			if len(name) > 32 {
				name = name[:32]
			}
			if name == "" {
				continue
			}
			room.setName(session.ID, name)
			// Re-broadcast awareness so all clients see the updated name.
			s.broadcastAwareness(room, "")

		case MsgTypeAwareness:
			// Cursor/presence update: relay to all other clients.
			env.From = session.ID
			out, _ := json.Marshal(env)
			room.broadcast(out, session.ID)
		}
	}
}

// wsWriter drains the session's send channel and writes to the WebSocket.
func wsWriter(conn *websocket.Conn, session *Session, done <-chan struct{}) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()

	for {
		select {
		case msg, ok := <-session.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-done:
			return
		}
	}
}

// broadcastAwareness sends the current session list to all room members.
func (s *server) broadcastAwareness(room *Room, excludeID string) {
	msg := marshalEnvelope(MsgTypeAwareness, "server", map[string]any{
		"sessions": room.awareness(),
	})
	room.broadcast(msg, excludeID)
	// Also send to excludeID's session (the joiner needs it too).
	if excludeID != "" {
		room.sendTo(excludeID, msg)
	} else {
		// Send to everyone.
		for _, s := range room.sessions {
			room.sendTo(s.ID, msg)
		}
	}
}
