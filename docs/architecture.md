# Conceptual architecture

Adapt the bootcamp's Japanese language portal to German. Preserve all six study activities.

```mermaid
flowchart TD
 S[Student] --> P[Language portal]
 T[Teacher] --> P
 D[(Core 2000 German words)] --> P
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
Target: 2,000 German vocabulary entries with articles, plurals, translations and word groups. The sample is illustrative; full dataset sourcing and licensing remain pending.
