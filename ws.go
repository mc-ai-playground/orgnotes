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
		origin := r.Header.Get("Origin")
		return origin == "" || strings.Contains(origin, r.Host)
	},
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 45 * time.Second
	maxMessageSize = 1 << 20 // 1 MB
)

// handleWS upgrades the connection and runs the session until disconnect.
// URL pattern: /ws/{slug}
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
	log.Printf("ws: session %s joined room %q", session.ID, slug)

	// Send the client its identity.
	room.sendTo(session.ID, marshalEnvelope(MsgTypeInit, "server", map[string]string{
		"id":    session.ID,
		"color": session.Color,
	}))

	// Send the current document text. Skip for _global (no document).
	if slug != "_global" {
		if text := s.syncText(slug, room); text != "" {
			room.sendTo(session.ID, marshalEnvelope(MsgTypeSync, "server", map[string]string{
				"text": text,
			}))
		}
	}

	// Announce the new session to everyone.
	broadcastAwareness(room)

	done := make(chan struct{})
	go wsWriter(conn, session, done)
	wsReader(conn, session, room, slug, s)
	close(done)

	empty := room.leave(session.ID)
	log.Printf("ws: session %s left room %q", session.ID, slug)

	if !empty {
		broadcastAwareness(room)
		room.broadcast(marshalEnvelope(MsgTypeCursor, session.ID, map[string]int{"pos": -1}), session.ID)
	} else {
		if text := room.getPlainText(); text != "" {
			s.flushToDisk(slug, text)
		}
		globalHub.drop(slug)
		log.Printf("ws: room %q closed", slug)
	}
}

// syncText returns the authoritative document text for a room.
// Prefers the in-memory copy; falls back to disk and warms the cache.
func (s *server) syncText(slug string, room *Room) string {
	if text := room.getPlainText(); text != "" {
		return text
	}
	if n, err := loadNoteBySlug(slug); err == nil {
		room.setPlainText(n.Body)
		return n.Body
	}
	return ""
}

// wsReader reads and dispatches messages from the client.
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
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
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
			// keepalive — pong handled by the WebSocket layer

		case MsgTypeOp:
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
			env.From = session.ID
			env.Payload = raw
			out, _ := json.Marshal(env)
			room.broadcast(out, session.ID)
			room.sendTo(session.ID, marshalEnvelope(MsgTypeAck, "server", map[string]int{"rev": p.Rev}))
			s.scheduleFlush(slug, room)

		case MsgTypeUpdate:
			var payload struct {
				Text     string `json:"text"`
				Snapshot bool   `json:"snapshot"`
			}
			if err := json.Unmarshal(env.Payload, &payload); err != nil || payload.Text == "" {
				continue
			}
			room.setPlainText(payload.Text)
			s.scheduleFlush(slug, room)
			if payload.Snapshot {
				room.broadcast(marshalEnvelope(MsgTypeReconcile, session.ID, map[string]string{
					"text": payload.Text,
				}), session.ID)
			}

		case MsgTypeCursor:
			env.From = session.ID
			out, _ := json.Marshal(env)
			room.broadcast(out, session.ID)

		case MsgTypeSetName:
			var payload struct {
				Name string `json:"name"`
			}
			if err := json.Unmarshal(env.Payload, &payload); err != nil {
				continue
			}
			name := strings.TrimSpace(payload.Name)
			if name == "" {
				continue
			}
			if len(name) > 32 {
				name = name[:32]
			}
			room.setName(session.ID, name)
			broadcastAwareness(room)
		}
	}
}

// wsWriter drains the session send channel and writes frames to the connection.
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
func broadcastAwareness(room *Room) {
	msg := marshalEnvelope(MsgTypeAwareness, "server", map[string]any{
		"sessions": room.awareness(),
	})
	room.broadcast(msg, "")
}
