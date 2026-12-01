Advent of Code
==============

These are my solutions to the annual event [Advent of Code](https://adventofcode.com/).

2026+ (Go)
----------

Scaffold a new day (defaults to today in America/New_York):

```sh
go run . [-year 2026] [-day 2]
```

To have `input.txt` downloaded automatically, put your adventofcode.com session
cookie in `.env` at the repo root (git-ignored) as `AOC_SESSION=...`, or export
`AOC_SESSION` (the env var wins over `.env`). Otherwise paste your input into
`YYYY/DD/input.txt`.

Run a day's tests:

```sh
go test -v ./2026/02
```

An expected answer of `0` means "unknown"; the test logs the computed value.

- Run it from anywhere inside the repo (it finds `go.mod`). Days are 1-12 from 2025 (1-25 before).
- Extra example files (e.g. `sample_2.txt`) can be added as another `aoc.Case`; leave a part at `0` to just log its answer.
- If sample and input need different parameters, branch on `filepath.Base(input)` inside the solver.
