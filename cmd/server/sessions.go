package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type activity struct {
	Key       string `json:"key"`
	Title     string `json:"title"`
	Available bool   `json:"available"`
	LaunchURL string `json:"launch_url,omitempty"`
}

var activities = []activity{
	{Key: "sentence-constructor", Title: "Sentence Constructor", Available: true, LaunchURL: "/study"},
	{Key: "writing", Title: "Writing Practice"},
	{Key: "text-adventure", Title: "Text Adventure"},
	{Key: "reading", Title: "Visual Novel"},
	{Key: "flashcards", Title: "Visual Flashcards"},
	{Key: "speaking", Title: "Speaking Practice"},
}

type session struct {
	ID             int64  `json:"id"`
	GroupID        int64  `json:"group_id"`
	ActivityKey    string `json:"activity_key"`
	CreatedAt      string `json:"created_at"`
	CorrectCount   int    `json:"correct_count"`
	IncorrectCount int    `json:"incorrect_count"`
	LaunchURL      string `json:"launch_url,omitempty"`
}

type review struct {
	ID        int64  `json:"id"`
	SessionID int64  `json:"study_session_id"`
	WordID    int64  `json:"word_id"`
	Correct   bool   `json:"correct"`
	CreatedAt string `json:"created_at"`
}

const sessionQuery = `
	SELECT s.id, a.group_id, a.activity_key, s.created_at,
		COUNT(CASE WHEN r.correct = 1 THEN 1 END),
		COUNT(CASE WHEN r.correct = 0 THEN 1 END)
	FROM study_sessions AS s
	JOIN study_activities AS a ON a.study_session_id = s.id
	LEFT JOIN word_review_items AS r ON r.study_session_id = s.id`

func scanSession(row rowScanner) (session, error) {
	var s session
	err := row.Scan(&s.ID, &s.GroupID, &s.ActivityKey, &s.CreatedAt, &s.CorrectCount, &s.IncorrectCount)
	if err == nil {
		for _, app := range activities {
			if app.Key == s.ActivityKey && app.Available {
				s.LaunchURL = fmt.Sprintf("%s?session_id=%d", app.LaunchURL, s.ID)
				break
			}
		}
	}
	return s, err
}

func startSession(ctx context.Context, db *sql.DB, groupID int64, activityKey string) (session, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return session{}, err
	}
	defer tx.Rollback()

	var groupExists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM groups WHERE id = ?)", groupID).Scan(&groupExists); err != nil {
		return session{}, err
	}
	if !groupExists {
		return session{}, sql.ErrNoRows
	}

	var id int64
	if err := tx.QueryRowContext(ctx, "INSERT INTO study_sessions DEFAULT VALUES RETURNING id").Scan(&id); err != nil {
		return session{}, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO study_activities (study_session_id, group_id, activity_key) VALUES (?, ?, ?)", id, groupID, activityKey); err != nil {
		return session{}, err
	}
	s, err := scanSession(tx.QueryRowContext(ctx, sessionQuery+" WHERE s.id = ? GROUP BY s.id", id))
	if err != nil {
		return session{}, err
	}
	return s, tx.Commit()
}

var errWordOutsideGroup = errors.New("word is outside the session's group")

func saveReview(ctx context.Context, db *sql.DB, sessionID, wordID int64, correct bool) (review, error) {
	var item review
	err := db.QueryRowContext(ctx, `
		INSERT INTO word_review_items (study_session_id, word_id, correct)
		SELECT ?, ?, ? WHERE EXISTS (
			SELECT 1 FROM study_activities AS a
			JOIN words_groups AS wg ON wg.group_id = a.group_id
			WHERE a.study_session_id = ? AND wg.word_id = ?
		)
		RETURNING id, study_session_id, word_id, correct, created_at`,
		sessionID, wordID, correct, sessionID, wordID,
	).Scan(&item.ID, &item.SessionID, &item.WordID, &item.Correct, &item.CreatedAt)
	if !errors.Is(err, sql.ErrNoRows) {
		return item, err
	}
	var exists bool
	err = db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM study_sessions WHERE id = ?)
		   AND EXISTS(SELECT 1 FROM words WHERE id = ?)`, sessionID, wordID,
	).Scan(&exists)
	if err != nil {
		return review{}, err
	}
	if !exists {
		return review{}, sql.ErrNoRows
	}
	return review{}, errWordOutsideGroup
}
