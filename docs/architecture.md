# Conceptual architecture

DeutschAI is a German language learning platform for CEFR levels A1–B2. The sentence constructor is available in the local prototype. The five planned activities are writing practice, a text adventure, a visual novel for reading practice, visual flashcards, and speaking practice.

```mermaid
flowchart TD
 S[Student] --> P[Local study page]
 P --> B[Go server]
 C[Starter vocabulary CSV] --> B
 B --> D[(SQLite)]
 B --> O[Local Ollama]
```

The browser sends vocabulary, study session, and review requests to the Go server. Go imports the vocabulary CSV into SQLite on startup and reads it from the database for API requests. Each vocabulary review records one attempt and contributes to the session totals.

The sentence tutor validates the selected level and input before calling Ollama. Go sends the learner’s sentence and the tutor instructions to Ollama on the same laptop. The app displays the reply and provides separate controls for learners to record their own vocabulary results.

## Functional requirements
- Students browse vocabulary by group and level, start sessions, and record correct and incorrect attempts.
- The sentence constructor provides English-to-German hints and feedback through local Ollama.
- Planned work includes teacher management and the other five activities.

## Non-functional requirements
- Keep inference on loopback and evaluate the model on German grammar, clue quality, and latency.
- Store vocabulary and attempt results locally. Tutor requests send the exercise text to the local model.
- Provide level-appropriate, grammatically accurate, testable feedback.
- Validate inputs and handle missing models, timeouts, and malformed model replies.

## Data
The [starter dataset](../data/a1-b2-vocabulary.csv) contains 800 German vocabulary entries, 200 per level from A1 through B2. It records word groups, English meanings, parts of speech, and noun articles and plurals where applicable. Level assignments are curated for the project. The full dataset target is 2,000 entries.
