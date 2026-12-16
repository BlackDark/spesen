---
status: accepted
date: 2026-12-16
---
# An LLM suggests receipt values; the user saves them

Receipts can be read by an LLM that suggests date, supplier, amount, cost type and German VAT portions. Claude, Gemini and any OpenAI-compatible API (OpenRouter, a local Ollama) sit behind one interface and share the prompt and the plausibility checks. Local OCR without a model was not chosen because it is weak on crumpled receipts and does not tell which number is the total.

A suggestion fills only fields the user has not entered in a new expense. It never creates or changes an expense and never confirms a receipt, so a misread amount cannot reach a claim unseen.

Reading is off until the operator names a provider. Receipts are financial records and, except with a local model, leave the server; every logged-in user therefore sees which provider and model receive them. Photos are re-encoded first, which removes GPS and other metadata. PDFs are sent unchanged, including their metadata.

Waiting receipts are a state in SQLite and one worker reads them in turn. A restart can therefore read, and pay for, an interrupted receipt twice.
