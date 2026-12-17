# Week 1 backend specification

> **Week 1 is in progress.** This working specification will be updated as implementation and testing progress.

## Business goals

DeutschAI is a prototype learning portal for a language school. It supports German vocabulary from A1 through B2 and serves three functions.

| Function | What it provides |
| --- | --- |
| Vocabulary inventory | Learners browse words and thematic groups. A word can appear in more than one group. |
| Learning record store (LRS) | Each practice attempt records whether the learner got the word right. A session reports correct and incorrect attempt totals. |
| Unified launcher | Learners see which study apps are available, choose a group, and launch the selected app with a study session. |

## Technical requirements

- Implement the backend in **Go** and store portal data in **SQLite**.
- The API uses JSON responses and `Content-Type: application/json`. This includes validation errors, missing resources, unsupported methods, and unexpected errors.
- Import the [starter vocabulary CSV](../data/a1-b2-vocabulary.csv) as UTF-8. Preserve German spelling, CEFR levels, and group names.

## Database schema

The database has six tables. Each session has one selected activity and group. `study_activities` stores the activity selected for the session, while the Go backend defines the app catalog.

| Table | Columns and relationships |
| --- | --- |
| `words` | `id`, `german`, `english`, `parts`. Store `parts` as JSON text containing an object. |
| `groups` | `id`, `name`. Each name identifies a thematic group. |
| `words_groups` | `word_id`, `group_id`. The two columns form a composite primary key and link words and groups many-to-many. |
| `study_sessions` | `id`, `created_at`. Each session groups its vocabulary attempts. |
| `study_activities` | `id`, `study_session_id`, `group_id`, `activity_key`. The activity links a session to a group and identifies the selected study app. |
| `word_review_items` | `id`, `study_session_id`, `word_id`, `correct`, `created_at`. Each row records a single attempt. A learner can practise the same word more than once in a session. |

### SQLite definition

The server runs the [SQLite schema](../cmd/server/schema.sql) when it opens the database. Session creation saves the session and selected activity in one transaction. When recording a review, the server verifies that the word belongs to the session's group.

### Vocabulary import

- Map `german` and `english` to their word columns. Map the CSV's `level`, `part_of_speech`, `article`, `plural`, and `note` fields into `parts`. Omit optional fields when blank.
- Map the CSV's `group` field to `groups.name` and create the membership in `words_groups`.
- Process the import in a transaction. Identify repeated seed entries by German word, English meaning, CEFR level, and part of speech. Reuse those entries and group memberships on subsequent imports. Report invalid required values with the CSV row number.

## API endpoints

The following routes are implemented in the local prototype.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/api/tutor` | Send a level, an English sentence, and an optional German attempt to the local Ollama model. Return an English clue or feedback in `reply`. |
| GET | `/api/words` | List vocabulary. Allow optional `level` and `group_id` filters. |
| GET | `/api/words/{word_id}` | Return one word, with `parts` as a JSON object. |
| GET | `/api/groups` | List thematic groups. |
| GET | `/api/groups/{group_id}/words` | List words in the selected group. |
| GET | `/api/study-activities` | List the study app catalog with each app's key, title, availability, and launch URL when available. |
| POST | `/api/study-sessions` | Start a session for a `group_id` and an available `activity_key`. Return the session ID and its associated activity and launch URL. |
| GET | `/api/study-sessions` | List previous sessions. |
| GET | `/api/study-sessions/{session_id}` | Show the session, its selected group and activity, and its review totals. |
| POST | `/api/study-sessions/{session_id}/words/{word_id}/review` | Record a single attempt. Require an explicit boolean `correct` field. |

Lists return HTTP `200` with an `items` array, including an empty array when there are no matches. Successful creates return HTTP `201` with the created record. Use HTTP `400` for invalid input, `404` for an unknown resource, and `405` for an unsupported method. Return errors with an `error` object containing a stable `code` and a readable `message`.

### Example learning flow

1. The learner opens the launcher and selects an available app and a vocabulary group.
2. The portal creates a session. The chosen app uses its ID when it sends review results.
3. If the learner answers a word incorrectly and then correctly, the API stores two attempts. The session returns `{"correct_count": 1, "incorrect_count": 1}` as its review totals.

## Local Ollama

The server calls `http://127.0.0.1:11434/api/chat` using the locally installed `llama3.2:3b` model by default. The [Fedora setup](../README.md#run-on-fedora) shows how to start Ollama with cloud features disabled. The API accepts `level`, `english_sentence`, and an optional `attempt`. It returns an Ollama error in JSON when the service or model is unavailable.

The study page is served at `/study`. The app catalog provides launch links for available activities. Vocabulary scores come from deliberate review submissions in the study page.

## Acceptance checks

- A fresh import creates 800 words, 200 at each level, and keeps German characters intact. A second import keeps the same word and membership counts.
- Words can belong to two thematic groups without duplicating their word records.
- Starting a session stores its activity and group together.
- Both `{"correct": false}` and `{"correct": true}` create a review record. Missing or non-boolean `correct` and reviews outside the session's group receive a JSON error.
- Session totals count attempts and initially return zero for both outcomes.
- The launcher lists planned apps and only provides a launch URL for an available app.
