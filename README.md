# DeutschAI — German GenAI Learning Platform

An independent German-language adaptation of the [ExamPro/freeCodeCamp Generative AI Bootcamp](https://www.youtube.com/watch?v=DOXJ7s1D6iE). DeutschAI is designed for CEFR levels A1, A2, B1, and B2.

## Project vision
DeutschAI is a vocabulary inventory, a launcher for study activities, and a learning record store. The first activity is an English-to-German sentence constructor that gives learners vocabulary and grammar clues.

## Run on Fedora

Install Go 1.27 or newer and Ollama. On Fedora, Go is available with `sudo dnf install golang`. Follow the [Ollama Linux installation guide](https://docs.ollama.com/linux) for Ollama.

If Ollama runs as a service, [enable local-only mode](https://docs.ollama.com/faq#how-do-i-disable-ollamas-cloud-features) and restart the service. To run it manually with cloud features disabled, use:

```bash
OLLAMA_NO_CLOUD=1 ollama serve
```

In another terminal, pull the model once and run DeutschAI from the repository root:

```bash
ollama pull llama3.2:3b
go run ./cmd/server
```

Open [DeutschAI Study](http://127.0.0.1:8081/study). Start a session by choosing a vocabulary group and the Sentence Constructor. Ask the tutor for a clue or submit a German attempt. Use the vocabulary review controls to record your own correct and incorrect attempts.

DeutschAI sends tutor requests to Ollama at `127.0.0.1:11434`. The app uses no API key. Internet access is needed for the initial model pull and to download Go dependencies for the first build. Subsequent runs can use the installed model and cached dependencies.

Set `DEUTSCHAI_MODEL` to use another locally installed model or `DEUTSCHAI_DB` to choose a SQLite file. The default database is `deutschai.db` in the repository root. Start the server from the root so it can find the CSV and tutor prompt.

Run the API and database tests with `go test ./...`. The tests use a local stub for Ollama and exercise the database without model weights.

## Week 1

The [Week 1 specification](docs/week-1-spec.md) documents the Go API, SQLite schema, and local Ollama integration.

## Pre-week deliverables
- [Architecture and requirements](docs/architecture.md)
- [Model and deployment decisions](docs/model-selection.md)
- [Sentence constructor prompt and conversation state](prompts/sentence-constructor.md)
- [German vocabulary dataset](data/a1-b2-vocabulary.csv) with 800 entries, 200 each for A1, A2, B1, and B2
- [Prompt iteration and evaluation plan](evals/sentence-constructor.md)

## Weekly Report
- [Pre-Week Report](weekly-reports/pre-week.md)

## Planned activities
Writing practice, a text adventure, a visual novel for reading practice, visual flashcards, and speaking practice.

## Status
Week 1 is in progress. The prototype imports vocabulary, launches the sentence constructor, records word reviews, and calls a local model. German teaching quality still needs evaluation with the installed Llama model.
