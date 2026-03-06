package main

import (
	"log"
	"sync"
	"time"
)

const flushDelay = 2 * time.Second

// flushManager debounces disk writes per slug.
type flushManager struct {
	mu     sync.Mutex
	timers map[string]*time.Timer
}

var flusher = &flushManager{timers: make(map[string]*time.Timer)}

// scheduleFlush resets (or creates) a debounce timer that will flush the
// room's plain-text to disk after flushDelay of inactivity.
func (s *server) scheduleFlush(slug string, room *Room) {
	flusher.mu.Lock()
	defer flusher.mu.Unlock()
	if t, ok := flusher.timers[slug]; ok {
		t.Reset(flushDelay)
		return
	}
	flusher.timers[slug] = time.AfterFunc(flushDelay, func() {
		flusher.mu.Lock()
		delete(flusher.timers, slug)
		flusher.mu.Unlock()
		if text := room.getPlainText(); text != "" {
			s.flushToDisk(slug, text)
		}
	})
}

// cancelFlush stops any pending flush for the given slug.
func (fm *flushManager) cancelFlush(slug string) {
	fm.mu.Lock()
	defer fm.mu.Unlock()
	if t, ok := fm.timers[slug]; ok {
		t.Stop()
		delete(fm.timers, slug)
	}
}

// flushToDisk saves the plain-text back to the .org file, preserving metadata.
func (s *server) flushToDisk(slug, text string) {
	n, err := loadNoteBySlug(slug)
	if err != nil {
		log.Printf("flush: cannot load note %q: %v", slug, err)
		return
	}
	oldStem := n.ID
	n.Body = text
	n.Title = extractTitle(text)
	if err := saveNote(n, oldStem); err != nil {
		log.Printf("flush: cannot save note %q: %v", slug, err)
		return
	}
	log.Printf("flush: saved %q (%d bytes)", n.ID, len(text))
}
