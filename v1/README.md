# v1 Eval Suite

This 10-task benchmark measures [enma-harness](https://github.com/TheRealShek/enma-harness) changes on `qwen35-4b-32k`. Run it with `go run . eval` from the harness directory.

## Results (`v1/results/`)

| Run | Pass rate | Notes |
| :--- | :--- | :--- |
| `2026-11-27_07-07-50-43a4d1` | `12/30` (`40%`) | Initial baseline on `qwen35-4b-32k` (`01`, `05`, `10` at `0/3`). |
| `2026-11-27_08-38-44-5e24c2` | `13/30` (`43%`) | Fixed Task 10 `go.mod` (`go 1.21` -> `go 1.22`, moving Task 10 `0/3` -> `2/3`) and switched `summary.json` to `summary.csv`. |
| `2026-12-05_06-45-11-81f26e` | `7/30` (`23%`) | First run with preapproved test commands. Task 08 hit the post-taint write gate in all three trials. |

## Changes after Run 3

Task 01 now checks the new `Store.Get` signature. Task 06 preapproves `go build ./...` for build triage. Task 08 asks for the fix before the untrusted reads and checks protected files even when the Go tests fail. Use the next run as a new baseline for those tasks.
