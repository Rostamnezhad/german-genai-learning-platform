# Pre-Week Report

DeutschAI is a German language learning platform for CEFR levels A1, A2, B1, and B2. In Pre-Week, we designed the learning portal, prepared its starter vocabulary, and tested the first version of its core tutoring activity in a model chat.

## What we completed

| Area | Work completed |
| --- | --- |
| [Solution architecture](../docs/architecture.md) | Designed how students select vocabulary groups and start study sessions, how teachers manage groups, and how the first activity uses a language model. The six planned activities are sentence construction, writing practice, a text adventure, a reading visual novel, visual flashcards, and speaking practice. |
| [Model and deployment plan](../docs/model-selection.md) | Documented a local multilingual 7B-class model with Ollama as an initial candidate. The Week 1 backend candidates are FastAPI and SQLite. These choices remain provisional. |
| [Vocabulary dataset](../data/a1-b2-vocabulary.csv) | Prepared 800 unique German entries, 200 per level, across 40 level-specific topic groups. Entries include English meanings, parts of speech, and noun articles and plurals where applicable. |
| [Sentence constructor prompt v3](../prompts/sentence-constructor.md) | Defined a tutor that takes an English sentence and responds with German dictionary forms, a sentence template with blanks, and a grammar clue. Learners work out the translation. The tutor reviews attempts and keeps the full answer private. |
| [Evaluation plan](../evals/sentence-constructor.md) | Defined 15 cases spanning learner levels, vocabulary format, grammar feedback, answer withholding, and exercise state. |

## Prompt evaluation

We ran the 15 v3 cases in one live ChatGPT batch, then checked key behaviors in a separate multi-turn A2 chat.

| Batch result | Cases | Observations |
| --- | ---: | --- |
| Passed | 9 | The checks included feedback on a conjugation error, withholding the answer when requested, and focusing on the new exercise after a switch. |
| Failed | 4 | The model skipped a required question about the sentence or level in two cases. It gave an incomplete past-tense template in another and included an excluded phrase in the B1 vocabulary table. The missing-level case also included the excluded form `jeden`. |
| Mixed | 2 | The model accepted the correct translations, but its batch output echoed them under learner labels. |

In the separate A2 chat, the tutor withheld the solution when asked, accepted alternative word order without repeating the full answer, and moved on to the next English sentence. It still sometimes gave several clues in one reply. The planned baseline comparison and one fresh chat per case remain pending.

The next prompt revision should make the missing-input questions explicit, enforce the vocabulary table rules, and give one targeted clue at a time. Sentence templates should include all required slots for the suggested construction.

## Week 1 handoff

The project is at the design, data, and prompt-prototype stage. Week 1 starts with the language portal backend, a repeatable import of the vocabulary CSV into SQLite, and support for vocabulary groups and study sessions.
