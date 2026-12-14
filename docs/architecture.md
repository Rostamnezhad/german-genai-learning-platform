# Conceptual architecture

DeutschAI is a German language learning platform for CEFR levels A1–B2. It includes six planned study activities: sentence construction, writing practice, a text adventure, a visual novel for reading practice, visual flashcards, and speaking practice.

```mermaid
flowchart TD
 S[Student] --> P[Language portal]
 T[Teacher] --> P
 D[(German vocabulary)] --> P
 P --> W[Word groups and sessions]
 W --> A[Study activities]
 A --> C[Sentence constructor]
 A --> O[Writing, adventure, reading, flashcards, speaking]
```

```mermaid
flowchart TD
 U[User query] --> R[RAG]
 V[(Vector database)] <--> R
 I[Internet retrieval] <--> R
 R --> C[Prompt cache]
 C --> G[Input guardrail]
 G --> L[7B LLM]
 L --> H[Output guardrail]
 H --> O[User response]
```

## Functional requirements
- Students select word groups and begin study sessions.
- Teachers manage vocabulary groups.
- Sentence constructor provides English-to-German exercises, hints and feedback.
- Track session state and study progress.
- Other five activities are planned.

## Non-functional requirements
- Prefer low-cost/local inference; benchmark latency and accuracy.
- Protect secrets and learner data; do not send private data to internet retrieval.
- Provide level-appropriate, grammatically accurate, testable feedback.
- Validate raw inputs before retrieval as well as model outputs. Treat retrieved text as untrusted. Cache only compatible non-private context.

## Data
The [starter dataset](../data/a1-b2-vocabulary.csv) contains 800 German vocabulary entries, 200 per level from A1 through B2. It records word groups, English meanings, parts of speech, and noun articles and plurals where applicable. Level assignments are curated for the project. The full dataset target is 2,000 entries.
