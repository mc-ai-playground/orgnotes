package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ─── Paths ────────────────────────────────────────────────────────────────

func notePath(stem string) string {
	return filepath.Join(*notesDir, stem+".org")
}

// ─── Load ─────────────────────────────────────────────────────────────────

// noteFromFile builds a Note from a .org file on disk.
func noteFromFile(path string) (*Note, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	body := string(data)
	stem := strings.TrimSuffix(filepath.Base(path), ".org")

	btime, mtime := fileTimes(path, fi)

	// #+CREATED: overrides filesystem btime when present
	if t, ok := extractCreated(body); ok {
		btime = t
	}

	return &Note{
		ID:        stem,
		Slug:      slugFromStem(stem),
		Title:     extractTitle(body),
		CreatedAt: btime,
		UpdatedAt: mtime,
		Body:      body,
	}, nil
}

// loadNote loads a note by its filename stem.
func loadNote(stem string) (*Note, error) {
	return noteFromFile(notePath(stem))
}

// loadNoteBySlug finds the .org file whose stem matches the slug.
func loadNoteBySlug(slug string) (*Note, error) {
	stem := stemFromSlug(slug)
	// Direct hit
	if n, err := loadNote(stem); err == nil {
		return n, nil
	}
	// Scan directory in case of case or encoding mismatch
	entries, err := os.ReadDir(*notesDir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".org") {
			continue
		}
		s := strings.TrimSuffix(e.Name(), ".org")
		if slugFromStem(s) == slug {
			return noteFromFile(filepath.Join(*notesDir, e.Name()))
		}
	}
	return nil, os.ErrNotExist
}

// listNotes returns all notes sorted by UpdatedAt descending.
func listNotes() ([]*Note, error) {
	entries, err := os.ReadDir(*notesDir)
	if err != nil {
		return nil, err
	}
	var notes []*Note
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".org") {
			continue
		}
		n, err := noteFromFile(filepath.Join(*notesDir, e.Name()))
		if err != nil {
			continue
		}
		notes = append(notes, n)
	}
	sort.Slice(notes, func(i, j int) bool {
		return notes[i].UpdatedAt.After(notes[j].UpdatedAt)
	})
	return notes, nil
}

// ─── Save ─────────────────────────────────────────────────────────────────

// saveNote writes the note to disk, renaming the file if the stem has changed.
// Returns the (possibly updated) note with correct ID/Slug/stem.
func saveNote(n *Note, oldStem string) error {
	newStem := uniqueStem(fileSlug(n.Title), oldStem)
	newPath := notePath(newStem)

	body := n.Body

	// Inject #+CREATED: on first save (file didn't exist before)
	if oldStem == "" {
		body = ensureCreatedHeader(body, n.CreatedAt)
	}

	if err := os.WriteFile(newPath, []byte(body), 0644); err != nil {
		return err
	}

	// Rename: if stem changed and the old file still exists, remove it
	if oldStem != "" && oldStem != newStem {
		oldPath := notePath(oldStem)
		if _, err := os.Stat(oldPath); err == nil {
			if err := os.Remove(oldPath); err != nil {
				return fmt.Errorf("rename old file: %w", err)
			}
		}
	}

	n.ID   = newStem
	n.Slug = slugFromStem(newStem)
	n.Body = body
	return nil
}

// deleteNote removes a note's .org file by stem.
func deleteNote(stem string) error {
	return os.Remove(notePath(stem))
}

// ─── Uniqueness ───────────────────────────────────────────────────────────

// uniqueStem returns a stem that doesn't collide with existing files,
// excluding the file currently named excludeStem (so a same-title save
// doesn't conflict with itself).
func uniqueStem(base, excludeStem string) string {
	if base == excludeStem {
		return base // no rename needed
	}
	stem := base
	for i := 2; ; i++ {
		path := notePath(stem)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return stem
		}
		// File exists — if it's the one we're replacing, it's fine
		if stem == excludeStem {
			return stem
		}
		stem = fmt.Sprintf("%s_%d", base, i)
	}
}


