package main

import (
	"flag"
	"log"
	"net/http"
	"os"
)

var (
	notesDir = flag.String("dir", "./notes", "directory to store notes")
	addr     = flag.String("addr", ":8080", "listen address")
)

func main() {
	flag.Parse()

	if err := os.MkdirAll(*notesDir, 0755); err != nil {
		log.Fatalf("cannot create notes dir: %v", err)
	}

	if pandocAvailable() {
		log.Println("pandoc found — using pandoc for rendering")
	} else {
		log.Println("pandoc not found — using built-in renderer")
	}

	s := newServer()
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/new", s.handleNew)
	mux.HandleFunc("/edit/", s.handleEdit)
	mux.HandleFunc("/note/", s.handleView)
	mux.HandleFunc("/api/save", s.handleSave)
	mux.HandleFunc("/api/delete", s.handleDelete)
	mux.HandleFunc("/api/preview", s.handlePreview)
	mux.HandleFunc("/ws/", s.handleWS)

	log.Printf("orgnotes listening on %s  (notes dir: %s)", *addr, *notesDir)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
