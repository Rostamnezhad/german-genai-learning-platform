package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

//go:embed study.html
var studyPage []byte

type server struct {
	db    *sql.DB
	tutor ollamaClient
}

func main() {
	ctx := context.Background()
	db, err := openDatabase(ctx, setting("DEUTSCHAI_DB", "deutschai.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := seedVocabulary(ctx, db, "data/a1-b2-vocabulary.csv"); err != nil {
		log.Fatalf("load vocabulary: %v", err)
	}
	prompt, err := os.ReadFile("prompts/sentence-constructor.md")
	if err != nil {
		log.Fatalf("load tutor instructions: %v", err)
	}

	app := server{db: db, tutor: ollamaClient{
		endpoint: "http://127.0.0.1:11434/api/chat",
		model:    setting("DEUTSCHAI_MODEL", "llama3.2:3b"),
		prompt:   string(prompt),
		http: &http.Client{
			Timeout:       3 * time.Minute,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}}
	httpServer := &http.Server{
		Addr:              "127.0.0.1:8081",
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      3*time.Minute + 5*time.Second,
		IdleTimeout:       time.Minute,
	}
	log.Println("DeutschAI: http://" + httpServer.Addr + "/study")
	log.Fatal(httpServer.ListenAndServe())
}

func setting(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func (s server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", only(http.MethodGet, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"name": "DeutschAI", "words": "/api/words", "study": "/study",
		})
	}))
	mux.HandleFunc("/study", only(http.MethodGet, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(studyPage); err != nil {
			log.Printf("write study page: %v", err)
		}
	}))
	mux.HandleFunc("/api/words", only(http.MethodGet, s.listWords))
	mux.HandleFunc("/api/words/{word_id}", only(http.MethodGet, s.getWord))
	mux.HandleFunc("/api/groups", only(http.MethodGet, s.listGroups))
	mux.HandleFunc("/api/groups/{group_id}/words", only(http.MethodGet, s.listWords))
	mux.HandleFunc("/api/study-activities", only(http.MethodGet, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]activity{"items": activities})
	}))
	mux.HandleFunc("/api/study-sessions", s.sessions)
	mux.HandleFunc("/api/study-sessions/{session_id}", only(http.MethodGet, s.getSession))
	mux.HandleFunc("/api/study-sessions/{session_id}/words/{word_id}/review", only(http.MethodPost, s.recordReview))
	mux.HandleFunc("/api/tutor", only(http.MethodPost, s.tutor.reply))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Endpoint not found.")
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && path.Clean(r.URL.Path) != strings.TrimSuffix(r.URL.Path, "/") {
			writeError(w, http.StatusBadRequest, "invalid_path", "Use a canonical request path.")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func only(method string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			methodError(w, method)
			return
		}
		handler(w, r)
	}
}

func methodError(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "This method is unavailable for the endpoint.")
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

func databaseError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "The requested record does not exist.")
		return
	}
	log.Printf("database request: %v", err)
	writeError(w, http.StatusInternalServerError, "database_error", "The database request failed.")
}

func parseID(value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	return id, err == nil && id > 0
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "json_required", "Use Content-Type: application/json.")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_json", "Send one valid JSON object with the expected fields.")
		return false
	}
	return true
}
