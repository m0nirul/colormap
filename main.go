package main

import (
	"log"
	"net/http"
	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", renderHome).Methods("GET")
	r.HandleFunc("/preview", previewPalette).Methods("POST")
	r.HandleFunc("/export", exportPNG).Methods("POST")

	log.Println("colormap running on http://localhost:8080/")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
