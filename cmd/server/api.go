package main

import (
	"errors"
	"net/http"
)

func (s server) listWords(w http.ResponseWriter, r *http.Request) {
	level := r.URL.Query().Get("level")
	if level != "" && !validLevel(level) {
		writeError(w, http.StatusBadRequest, "invalid_level", "Choose A1, A2, B1, or B2.")
		return
	}
	group := r.PathValue("group_id")
	if group == "" {
		group = r.URL.Query().Get("group_id")
	}
	var groupID int64
	if group != "" {
		var ok bool
		groupID, ok = parseID(group)
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid_group", "Use a positive integer group ID.")
			return
		}
		var exists bool
		err := s.db.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM groups WHERE id = ?)", groupID).Scan(&exists)
		if err != nil {
			databaseError(w, err)
			return
		}
		if !exists {
			writeError(w, http.StatusNotFound, "not_found", "The requested group does not exist.")
			return
		}
	}
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT w.id, w.german, w.english, w.parts FROM words AS w
		WHERE (? = '' OR json_extract(w.parts, '$.level') = ?)
		  AND (? = 0 OR EXISTS (
			SELECT 1 FROM words_groups AS wg WHERE wg.word_id = w.id AND wg.group_id = ?
		  ))
		ORDER BY w.id`, level, level, groupID, groupID)
	if err != nil {
		databaseError(w, err)
		return
	}
	items, err := collectRows(rows, scanWord)
	if err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]word{"items": items})
}

func (s server) getWord(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r.PathValue("word_id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_word", "Use a positive integer word ID.")
		return
	}
	entry, err := scanWord(s.db.QueryRowContext(r.Context(), "SELECT id, german, english, parts FROM words WHERE id = ?", id))
	if err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

func (s server) listGroups(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), "SELECT id, name FROM groups ORDER BY name")
	if err != nil {
		databaseError(w, err)
		return
	}
	items, err := collectRows(rows, func(row rowScanner) (wordGroup, error) {
		var group wordGroup
		err := row.Scan(&group.ID, &group.Name)
		return group, err
	})
	if err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]wordGroup{"items": items})
}

func (s server) sessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := s.db.QueryContext(r.Context(), sessionQuery+" GROUP BY s.id ORDER BY s.id DESC")
		if err != nil {
			databaseError(w, err)
			return
		}
		items, err := collectRows(rows, scanSession)
		if err != nil {
			databaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string][]session{"items": items})
	case http.MethodPost:
		s.createSession(w, r)
	default:
		methodError(w, "GET, POST")
	}
}

func (s server) createSession(w http.ResponseWriter, r *http.Request) {
	var input struct {
		GroupID     int64  `json:"group_id"`
		ActivityKey string `json:"activity_key"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.GroupID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_group", "Choose a positive integer group ID.")
		return
	}
	for _, app := range activities {
		if app.Key == input.ActivityKey && app.Available {
			session, err := startSession(r.Context(), s.db, input.GroupID, input.ActivityKey)
			if err != nil {
				databaseError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, session)
			return
		}
	}
	writeError(w, http.StatusBadRequest, "invalid_activity", "Choose an available study activity.")
}

func (s server) getSession(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r.PathValue("session_id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_session", "Use a positive integer session ID.")
		return
	}
	session, err := scanSession(s.db.QueryRowContext(r.Context(), sessionQuery+" WHERE s.id = ? GROUP BY s.id", id))
	if err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (s server) recordReview(w http.ResponseWriter, r *http.Request) {
	sessionID, sessionOK := parseID(r.PathValue("session_id"))
	wordID, wordOK := parseID(r.PathValue("word_id"))
	if !sessionOK || !wordOK {
		writeError(w, http.StatusBadRequest, "invalid_id", "Use positive integer IDs.")
		return
	}
	var input struct {
		Correct *bool `json:"correct"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.Correct == nil {
		writeError(w, http.StatusBadRequest, "correct_required", "Set correct to true or false.")
		return
	}
	item, err := saveReview(r.Context(), s.db, sessionID, wordID, *input.Correct)
	if errors.Is(err, errWordOutsideGroup) {
		writeError(w, http.StatusBadRequest, "word_outside_group", "Choose a word from the session's group.")
		return
	}
	if err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}
