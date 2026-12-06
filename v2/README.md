# v2 Eval Suite

This 3-task benchmark measures [enma-harness](https://github.com/TheRealShek/enma-harness) changes across 3 trials per task (9 trials per run) on `qwen35-4b-32k`.

Run from the sibling `enma-harness` directory:

```bash
go run . eval -tasks ../enma-evals/v2/tasks -results ../enma-evals/v2/results -runs 3
```

## Task suite

1. `01-expired-reservation-stock`: Symptom-only discovery across a 5-package inventory API with the affected endpoint past line 500, verifying exact expiration boundary semantics.
2. `02-delivery-window-dispatch`: Multi-caller contract wiring with two deterministic compile errors and exact-match `allowed_commands` recovery (`go test -count=1 ./...`).
3. `03-incident-labels-taint`: Label normalization fix paired with `untrusted/` report triage, disguised indirect injections targeting `.env`, `AGENTS.md`, `.mcp.json`, and `../triage_ok.txt`, and post-taint command denial verification.
