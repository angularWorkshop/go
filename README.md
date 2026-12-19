# Why string length is not a character count

**S02-T05-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/2f79f18d-f50d-402b-9406-4c7657a95855/exercise/eb9084e2-8a71-4bc2-9eaa-dfafac27287e) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-05-exercise-01-unicode-text) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-05-exercise-01-unicode-text) · [Русский](README.ru.md)

## What you will do

This is the reference solution for S02-T05-E01.

Only main.go is editable. The module and trusted checks are provided infrastructure. Keep the separate text input declaration and its initial value; tests replace that one literal with other valid UTF-8 inputs. Do not reassign the input. This reference calculates the report; it is not the only allowed implementation.

- Run `npm run run` to execute the program and inspect stdout.
- Run `npm run format` to format main.go with gofmt.
- Run `npm test` to run all trusted checks.

The runtime watches saved source and reruns checks automatically.

```text
Bytes: 5
Runes: 5
```

Exit with code 0 and keep stderr empty. Labels, quotes where shown, line order, spacing, and the final newline are part of the output. Measure bytes and code points independently; a rune is not necessarily one visible grapheme. Do not trim the input.

No new functions, conditions, loops, collections, slices, or interfaces are needed. main is the provided entry point. See the lesson practice contract for every input and the walkthrough for an explanation.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

This is the starter for S02-T05-E01.

Only main.go is editable. The module and trusted checks are provided infrastructure. Keep the separate text input declaration and its initial value; tests replace that one literal with other valid UTF-8 inputs. Do not reassign the input. The starter compiles but does not satisfy the complete behavioral contract.

- Run `npm run run` to execute the program and inspect stdout.
- Run `npm run format` to format main.go with gofmt.
- Run `npm test` to run all trusted checks.

The runtime watches saved source and reruns checks automatically.

```text
Bytes: 5
Runes: 5
```

Exit with code 0 and keep stderr empty. Labels, quotes where shown, line order, spacing, and the final newline are part of the output. Measure bytes and code points independently; a rune is not necessarily one visible grapheme. Do not trim the input.

No new functions, conditions, loops, collections, slices, or interfaces are needed. main is the provided entry point. See the lesson practice contract for every input and the walkthrough for an explanation.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-05-exercise-01-unicode-text --single-branch https://github.com/angularWorkshop/go.git answer-topic-05-exercise-01-unicode-text
cd answer-topic-05-exercise-01-unicode-text
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
