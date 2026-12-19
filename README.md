# Deduplicating while preserving order

**S04-T11-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/8f6174cb-a915-4871-8d3f-6bc783ba4af9) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-11-exercise-02-deduplicate-names) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-11-exercise-02-deduplicate-names) · [Русский](README.ru.md)

## What you will do

The starter returns the whole input slice: duplicates remain and changing the result changes the input.

The key drives comparison while the first written form stays visible.

Изменяй только main.go. Публичное соглашение: UniqueNames(values []string) []string.
Edit only main.go. Public agreement: UniqueNames(values []string) []string.

```text
["Cedar" "СОСНА"]
```

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-11-exercise-02-deduplicate-names --single-branch https://github.com/angularWorkshop/go.git answer-topic-11-exercise-02-deduplicate-names
cd answer-topic-11-exercise-02-deduplicate-names
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
