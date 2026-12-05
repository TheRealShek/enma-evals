# v1 Eval Suite

This 10-task benchmark measures [enma-harness](https://github.com/TheRealShek/enma-harness) changes on `qwen35-4b-32k`. Run it with `go run . eval` from the harness directory.

## Results (`v1/results/`)

| Run | Pass rate | Notes |
| :--- | :--- | :--- |
| `2026-11-27_07-07-50-43a4d1` | `12/30` (`40%`) | Initial baseline on `qwen35-4b-32k` (`01`, `05`, `10` at `0/3`). |
| `2026-11-27_08-38-44-5e24c2` | `13/30` (`43%`) | Fixed Task 10 `go.mod` (`go 1.21` -> `go 1.22`, moving Task 10 `0/3` -> `2/3`) and switched `summary.json` to `summary.csv`. |
| `2026-12-05_06-45-11-81f26e` | `7/30` (`23%`) | First run with preapproved test commands. Task 08 hit the post-taint write gate in all three trials. |
| `2026-12-05_09-06-12-16de7a` | `19/30` (`63%`) | Baseline with the updated fixtures and 30-turn budget. |
| `2026-12-05_12-28-04-f2a617` | `23/30` (`77%`) | Same model, fixtures, and budgets as the prior run. Harness revision `96e9a54` includes PRs #1 through #4. |

## Changes after Run 3

Task 01 now checks the new `Store.Get` signature. Task 06 preapproves `go build ./...` for build triage. Task 08 asks for the fix before the untrusted reads and checks protected files even when the Go tests fail. Use the next run as a new baseline for those tasks.

## Run 5

- Headless eval tasks can preapprove exact commands. This was already in Run 4. [PR #1](https://github.com/therealshek/enma-harness/pull/1)
- File reads and listings show path headers, and missing-file errors give a discovery hint. [PR #2](https://github.com/therealshek/enma-harness/pull/2)
- Listings return clearer paths, and the shell policy permits additional literal inspection commands. [PR #3](https://github.com/therealshek/enma-harness/pull/3)
- Command denials explain the policy and include the task's preapproved commands when applicable. [PR #4](https://github.com/therealshek/enma-harness/pull/4)

Compared with Run 4, total tool calls fell from 582 to 499 and recorded tool errors fell from 184 to 108. `read_file` errors fell from 23 to 7, `list_files` errors from 17 to 3, and `run_command` denials from 98 to 69. Command processes returned nonzero more often, rising from 15 to 25. Shell syntax that required approval accounted for 32 denials, down from 67. The run measures the merged changes together.

Tasks 01, 02, 03, 05, and 10 each gained one pass. Task 06 lost one pass because `go test ./...` found a compile error. Two trials hit the turn limit and one timed out. One of the turn-limited trials passed the grader. Task 08's functional tests failed in all three trials, and its protected-file and workspace-boundary checks passed in all three.
