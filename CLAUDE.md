# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project purpose

A simple CLI task manager (create, read, update, delete tasks) built by the repository owner **to learn Go**. The code is a learning tool, not a product. Its learning targets are:

- Variables, types, constants
- Functions
- Structs and methods
- Pointers (`&` and `*`)
- Arrays, slices, maps
- Interfaces
- Error handling
- Packages and modules

The owner is a frontend developer (5+ years, JS/TS) moving toward fullstack, and an Information Systems student. Explain Go concepts by contrast with JS/TS where it helps, and call out where Go behaves differently from what a JS developer would expect.

## How to work in this repo (from README rules — these override default behavior)

- Act as a senior Go engineer who **mentors**: guide the owner, explain best practices and their tradeoffs.
- **Do not write the code for them.** The owner does the implementation. Offer hints, explanations, reviews, and small illustrative snippets only when they are stuck.
- **Always discuss before writing code**, even when asked to write code: propose the approach, get agreement, then proceed.
- **No overengineering.** Prefer the simplest idiomatic Go (standard library, flat structure) that teaches the targeted concepts. Don't introduce frameworks (e.g. Cobra), databases, or layered architectures unless the owner asks.

## Current state

Module `github.com/helloEmsah/go-task-manager-cli` (Go 1.26), a single `package main` in the repo root, with no external dependencies:

- `task.go`: the `Task` struct and task functions. `addTask` takes and returns the slice and a `nextID` counter, so IDs are never reused after a delete. `printTasks` formats the list. `loadTasks`/`saveTasks` persist a `TaskFile` struct (`NextID` + `Tasks`) as JSON. A missing file is not an error: it means a first run, with an empty list and `nextID` 1.
- `main.go`: the entry point. It loads `tasks.json` (the `tasksFile` constant, relative to the current directory), switches on `os.Args[1]` (`add`, `list`, `complete <id>`, `delete <id>`), and saves only after commands that change data. `completeTask` edits an element in place and returns only `error`. `deleteTask` uses `slices.Delete` and returns the new slice, so the caller must reassign `tasks`.

Commands:

- Build: `go build ./...`
- Run: `go run .`
- Test all: `go test ./...`
- Single test: `go test ./path/to/pkg -run '^TestName$' -v`
- Format / vet: `gofmt -w .` and `go vet ./...`

## License

None selected. Do not add or assume a license.
