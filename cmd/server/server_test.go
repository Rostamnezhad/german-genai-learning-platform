package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func callAPI(t *testing.T, handler http.Handler, method, path, body string, status int, output any) {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != status || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s: got %d %q (%s), want %d and JSON", method, path, response.Code,
			response.Header().Get("Content-Type"), response.Body.String(), status)
	}
	if output != nil {
		if err := json.Unmarshal(response.Body.Bytes(), output); err != nil {
			t.Fatal(err)
		}
	}
}

func TestVocabularyAndStudySession(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := openDatabase(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for range 2 {
		if err := seedVocabulary(ctx, db, "../../data/a1-b2-vocabulary.csv"); err != nil {
			t.Fatal(err)
		}
	}
	app := server{db: db}
	handler := app.routes()

	var allWords struct{ Items []word }
	callAPI(t, handler, "GET", "/api/words", "", 200, &allWords)
	if len(allWords.Items) != 800 {
		t.Fatalf("got %d words after importing twice", len(allWords.Items))
	}
	for _, level := range []string{"A1", "A2", "B1", "B2"} {
		callAPI(t, handler, "GET", "/api/words?level="+level, "", 200, &allWords)
		if len(allWords.Items) != 200 {
			t.Fatalf("level %s has %d words", level, len(allWords.Items))
		}
		for _, entry := range allWords.Items {
			if entry.Parts.Level != level {
				t.Fatalf("filter returned level %q", entry.Parts.Level)
			}
		}
	}
	var groups struct{ Items []wordGroup }
	callAPI(t, handler, "GET", "/api/groups", "", 200, &groups)
	if len(groups.Items) == 0 {
		t.Fatal("no groups imported")
	}
	groupID := groups.Items[0].ID
	groupPath := "/api/groups/" + strconv.FormatInt(groupID, 10) + "/words"
	callAPI(t, handler, "GET", groupPath, "", 200, &allWords)
	if len(allWords.Items) == 0 {
		t.Fatal("group has no words")
	}
	wordID := allWords.Items[0].ID
	var saved session
	callAPI(t, handler, "POST", "/api/study-sessions",
		`{"group_id":`+strconv.FormatInt(groupID, 10)+`,"activity_key":"sentence-constructor"}`, 201, &saved)
	if saved.CorrectCount != 0 || saved.IncorrectCount != 0 || saved.LaunchURL == "" {
		t.Fatalf("invalid new session: %+v", saved)
	}
	sessionPath := "/api/study-sessions/" + strconv.FormatInt(saved.ID, 10)
	reviewPath := sessionPath + "/words/" + strconv.FormatInt(wordID, 10) + "/review"
	callAPI(t, handler, "POST", reviewPath, `{"correct":false}`, 201, nil)
	callAPI(t, handler, "POST", reviewPath, `{"correct":true}`, 201, nil)
	callAPI(t, handler, "POST", reviewPath, `{}`, 400, nil)
	callAPI(t, handler, "POST", reviewPath, `{"correct":"false"}`, 400, nil)

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDatabase(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	callAPI(t, (server{db: reopened}).routes(), "GET", sessionPath, "", 200, &saved)
	if saved.CorrectCount != 1 || saved.IncorrectCount != 1 {
		t.Fatalf("unexpected totals after reopening SQLite: %+v", saved)
	}
}

func TestOllamaTutor(t *testing.T) {
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" || r.Method != "POST" || r.Header.Get("Authorization") != "" {
			t.Error("expected a local chat request without credentials")
		}
		var request struct {
			Model    string        `json:"model"`
			Messages []chatMessage `json:"messages"`
			Stream   *bool         `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
			request.Model != "llama3.2:3b" || request.Stream == nil || *request.Stream ||
			len(request.Messages) != 2 || request.Messages[0].Role != "system" ||
			!strings.Contains(request.Messages[1].Content, "I live in Berlin.") {
			t.Errorf("unexpected Ollama request: %+v, %v", request, err)
		}
		writeJSON(w, http.StatusOK, map[string]chatMessage{"message": {Content: "Which verb describes where someone lives?"}})
	}))
	defer stub.Close()
	app := server{tutor: ollamaClient{
		endpoint: stub.URL + "/api/chat", model: "llama3.2:3b", prompt: "Tutor with clues.", http: stub.Client(),
	}}
	handler := app.routes()
	var result map[string]string
	callAPI(t, handler, "POST", "/api/tutor", `{"level":"A1","english_sentence":"I live in Berlin."}`, 200, &result)
	if result["reply"] != "Which verb describes where someone lives?" {
		t.Fatalf("unexpected reply: %+v", result)
	}
	callAPI(t, handler, "POST", "/api/tutor", `{"english_sentence":"I live in Berlin."}`, 200, &result)
	if !strings.Contains(result["reply"], "Which level") {
		t.Fatalf("missing level clarification: %+v", result)
	}
	callAPI(t, handler, "POST", "/api/tutor", `{"level":"C3","english_sentence":"I live in Berlin."}`, 400, nil)
	callAPI(t, handler, "GET", "/api/tutor", "", 405, nil)
	callAPI(t, handler, "GET", "/api/unknown", "", 404, nil)

	stub.Close()
	callAPI(t, handler, "POST", "/api/tutor", `{"level":"A1","english_sentence":"I live in Berlin."}`, 503, nil)
}
