# Model and deployment decisions

Status: proposed, not benchmarked.

| Component | Initial candidate | Rationale |
|---|---|---|
| LLM | Local multilingual 7B-class instruct model | German quality, privacy, no per-token API fee |
| Runtime | Ollama | Local development |
| Backend | Python/FastAPI | Typed API and validation |
| Frontend | React | Interactive sessions |
| Database | SQLite | Simple local persistence |
| Vector store | ChromaDB | Retrieval prototype |
| Tests | pytest | Repeatable validation |
| Deployment | Docker | Reproducibility |

Compare local and hosted models on German grammar, alternative translations, hint quality, instruction adherence, latency and cost. A quantized model may be needed on modest hardware. No claim is made that any model meets these criteria until measured.

## Security
Keep credentials in environment variables; never commit them. Validate input, isolate untrusted retrieved content, scope cache by model/prompt/session as appropriate, validate output and minimize personal data retention. Internet retrieval is optional and must be restricted to appropriate sources.
