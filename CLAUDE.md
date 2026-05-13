# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Run tests for one task
go test ./task01-chunk/...

# Run all tasks
go test ./...

# Run a single test
go test ./task01-chunk/... -run TestAppendAndReadBack
```

## Structure

One Go module (`tsdb`), one package per task. Each task directory is self-contained and can import earlier ones when noted in its `doc.md`.

```
taskNN-<slug>/
  doc.md          # learning brief for the task — read this first for context
  <name>.go       # scaffold with panic("TODO: implement ...") bodies
  <name>_test.go  # failing tests; passing all = task done
```

## Project context

This is a guided curriculum project. `README.md` is the source of truth: it tracks which tasks are done (✅), in progress (🔄), or pending (⏳), and holds cross-session notes. Do not re-plan or regenerate the curriculum — edit `README.md` directly if the plan needs to change.

Function bodies in scaffold files are intentionally left as `panic("TODO: ...")`. Do not implement them on the user's behalf unless asked.

## Model hints

- Concept explanations, design discussions, task introductions: opus
- Implementation guidance, code review, debugging: sonnet
- Test runs, quick lookups, syntax questions: haiku
