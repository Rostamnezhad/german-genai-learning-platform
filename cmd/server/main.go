package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type WordParts struct {
	Level   string `json:"level"`
	Article string `json:"article"`
	Plural  string `json:"plural"`
}

type Word struct {
	ID      int       `json:"id"`
	German  string    `json:"german"`
	English string    `json:"english"`
	Parts   WordParts `json:"parts"`
}

func listWords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for this endpoint.")
		return
	}

	words := []Word{
		{
			ID:      1,
			German:  "Bahnhof",
			English: "train station",
			Parts:   WordParts{Level: "A1", Article: "der", Plural: "Bahnhöfe"},
		},
	}

	writeJSON(w, http.StatusOK, map[string][]Word{"items": words})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]map[string]string{
		"error": {"code": code, "message": message},
	})
}

func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeError(w, http.StatusNotFound, "not_found", "Endpoint not found.")
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for this endpoint.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"name":  "DeutschAI",
		"words": "/api/words",
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/words", listWords)
	mux.HandleFunc("/", home)

	// 8080 is already taken by Open WebUI on this machine.
	addr := "127.0.0.1:8081"
	log.Println("DeutschAI is running at http://" + addr)
	log.Println("Word list: http://" + addr + "/api/words")
	log.Fatal(http.ListenAndServe(addr, mux))
}
