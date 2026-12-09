# Advent of Code

My Advent of Code solutions, organized by year and language.

| Year | Language | Project |
| --- | --- | --- |
| 2025 | Zig | [Days 1–12](2025/zig/) |
| 2026 | Haskell | [Days 1–2](2026/haskell/) |
| 2026 | Go | [Days 1–9](2026/go/) |

Each project has its own build and test commands. Download your personal inputs
from [Advent of Code](https://adventofcode.com/) and use the paths below.

## 2025 Zig

Use Zig 0.15.2 on your `PATH`.

```sh
cd 2025/zig
zig build
zig build test
zig build run -- 1
zig build run -- all
zig build run -- 1 /path/to/sample.txt
```

Save each Zig input as `src/dayNN/input.txt` from the Zig project directory.
Files named `input.txt` are ignored by version control.

Builds and sample tests work without personal inputs. With the 2025 inputs in
place, run `zig build regression` to check the recorded answers and
`zig build perf` to compare timings with the saved baseline. To replace the
baseline, run `zig build perf -- save-baseline`. The performance script uses
Bash 4 or later.

## 2026 Haskell

Use GHC 9.6 or later and Cabal.

```sh
cd 2026/haskell
cabal build
cabal test
cabal run aoc2026
cabal run aoc2026 -- --day 2
cabal run aoc2026 -- /path/to/sample.txt
```

Save personal inputs as `2026/inputs/dayNN/input.txt` from the repository root,
using a two-digit day number such as `01`. Both 2026 runners use this path
convention from their own project directories. Tests use embedded examples and
work without personal inputs.

## 2026 Go

```sh
cd 2026/go
go test ./...
go run .
go run . -day 2
go run . -day 2 /path/to/sample.txt
go test -bench '^BenchmarkSolve$'
```

The benchmark runs each solver on its personal input and skips days whose input
files are missing.

## Local tool paths

If your compilers are already on `PATH`, you can run the commands above
directly. To use a compiler installed elsewhere, put a `PATH_add` line in
the gitignored `.envrc.local` and run `direnv allow` from the repository root.
For example, `PATH_add "$HOME/.local/zig-0.15.2"` adds the directory containing
the pinned Zig executable.
