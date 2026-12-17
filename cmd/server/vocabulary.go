package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

type wordParts struct {
	Level        string `json:"level"`
	PartOfSpeech string `json:"part_of_speech"`
	Article      string `json:"article,omitempty"`
	Plural       string `json:"plural,omitempty"`
	Note         string `json:"note,omitempty"`
}

type word struct {
	ID      int64     `json:"id"`
	German  string    `json:"german"`
	English string    `json:"english"`
	Parts   wordParts `json:"parts"`
}

type wordGroup struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type rowScanner interface {
	Scan(dest ...any) error
}

func validLevel(level string) bool {
	return slices.Contains([]string{"A1", "A2", "B1", "B2"}, level)
}

func openDatabase(ctx context.Context, path string) (*sql.DB, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: absolutePath}
	dsn.RawQuery = url.Values{"_pragma": {"foreign_keys(1)", "busy_timeout(5000)"}}.Encode()
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create database schema: %w", err)
	}
	return db, nil
}

func seedVocabulary(ctx context.Context, db *sql.DB, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("read vocabulary CSV header: %w", err)
	}
	if !slices.Equal(header, []string{"level", "group", "german", "english", "part_of_speech", "article", "plural", "note"}) {
		return errors.New("unexpected vocabulary CSV header")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return tx.Commit()
		}
		if err != nil {
			return err
		}
		line, _ := reader.FieldPos(0)
		for i := range record {
			record[i] = strings.TrimSpace(record[i])
			if !utf8.ValidString(record[i]) {
				return fmt.Errorf("vocabulary CSV line %d is not valid UTF-8", line)
			}
		}
		if !validLevel(record[0]) || record[1] == "" || record[2] == "" || record[3] == "" || record[4] == "" {
			return fmt.Errorf("vocabulary CSV line %d needs a valid level, group, word, meaning and part of speech", line)
		}
		if err := importWord(ctx, tx, record); err != nil {
			return fmt.Errorf("import vocabulary CSV line %d: %w", line, err)
		}
	}
}

func importWord(ctx context.Context, tx *sql.Tx, record []string) error {
	parts, err := json.Marshal(wordParts{
		Level: record[0], PartOfSpeech: record[4], Article: record[5], Plural: record[6], Note: record[7],
	})
	if err != nil {
		return err
	}
	var wordID, groupID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO words (german, english, parts) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET parts = excluded.parts RETURNING id`,
		record[2], record[3], string(parts),
	).Scan(&wordID)
	if err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO groups (name) VALUES (?)
		ON CONFLICT(name) DO UPDATE SET name = excluded.name RETURNING id`, record[1],
	).Scan(&groupID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO words_groups (word_id, group_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, wordID, groupID,
	)
	return err
}

func scanWord(row rowScanner) (word, error) {
	var entry word
	var parts string
	if err := row.Scan(&entry.ID, &entry.German, &entry.English, &parts); err != nil {
		return word{}, err
	}
	if err := json.Unmarshal([]byte(parts), &entry.Parts); err != nil {
		return word{}, err
	}
	return entry, nil
}

func collectRows[T any](rows *sql.Rows, scan func(rowScanner) (T, error)) ([]T, error) {
	defer rows.Close()
	items := make([]T, 0)
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
