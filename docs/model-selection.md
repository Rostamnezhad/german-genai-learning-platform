# Model and deployment decisions

## Local runtime

| Component | Choice | Purpose |
|---|---|---|
| Language model | `llama3.2:3b` by default | Generate hints and feedback. Choose another installed model with `DEUTSCHAI_MODEL`. |
| Runtime | Ollama on `127.0.0.1:11434` | Run inference on the learner’s laptop with no API key. |
| Backend | Go | Serve JSON, import vocabulary, and record study attempts. |
| Study page | HTML and JavaScript served by Go | Launch sessions and send tutor requests. |
| Database | SQLite | Keep vocabulary, groups, sessions, and scores on the laptop. |
| Tests | Go testing and `httptest` | Check API behavior and the Ollama request contract. |

Use the [evaluation cases](../evals/sentence-constructor.md) to measure German grammar quality, hint relevance, and answer leakage on the selected local model. The Pre-Week ChatGPT results provide a reference for prompt iteration.
