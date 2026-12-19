# Repeating work with for, break and continue

**S02-T06-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/2f79f18d-f50d-402b-9406-4c7657a95855/exercise/84db32c4-b5d6-48bd-abd3-9eb0b1613dba) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-06-exercise-02-loops) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-06-exercise-02-loops) · [Русский](README.ru.md)

## What you will do

S02-T06-E02 reference project. Read the walkthrough for the decisions behind this implementation.

Edit only main.go. go.mod and this README are provided. The managed browser workspace supplies the command adapter; you do not install Go or npm locally or edit infrastructure files. The trusted grader is provided separately, not part of the student task.

Keep the supplied separate input declarations hours = 4, rateKopecks = 1250 (int64), and roomName = "Зал" at the start of main. Keep their names and the fmt import name. For 0 through 24 hours, charge rateKopecks for each hour from 1 through hours except multiples of three. The rate ranges from 0 through 2000000001 kopecks. Store the sum as totalKopecks, type int64, directly in main and visible at its final brace. Both money variables must remain int64. Count the valid UTF-8 name (at most 64 runes) by visiting its runes in a loop. Empty text gives zero; combining marks count separately. Only the final two lines are printed. Checks explicitly mutate hours to zero and roomName to Комната and AБ🙂, change rates, and observe the actual money types and total with a trusted print. Other correct bounded loop forms are accepted.

Expected base stdout:

```text
Total kopecks: 3750
Runes: 3
```

Finish with exit code 0, empty stderr, and no extra output. The final line ends with a newline. Source must match actual gofmt output.

Run these commands in the managed embedded terminal:

- `npm run run`: compile and show program output.
- `npm run format`: apply gofmt to the editable source.
- `npm test`: run the behavioral grader and formatting check.

The runtime also watches saved source changes automatically. Inspect the latest result after editing; an earlier passing result does not describe a changed file. The managed npm adapter is supplied when the project is packaged, not by adding files to this source snapshot.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

S02-T06-E02 starter project. The source compiles, but the full contract is not implemented.

Edit only main.go. go.mod and this README are provided. The managed browser workspace supplies the command adapter; you do not install Go or npm locally or edit infrastructure files. The trusted grader is provided separately, not part of the student task.

Keep the supplied separate input declarations hours = 4, rateKopecks = 1250 (int64), and roomName = "Зал" at the start of main. Keep their names and the fmt import name. For 0 through 24 hours, charge rateKopecks for each hour from 1 through hours except multiples of three. The rate ranges from 0 through 2000000001 kopecks. Store the sum as totalKopecks, type int64, directly in main and visible at its final brace. Both money variables must remain int64. Count the valid UTF-8 name (at most 64 runes) by visiting its runes in a loop. Empty text gives zero; combining marks count separately. Only the final two lines are printed. Checks explicitly mutate hours to zero and roomName to Комната and AБ🙂, change rates, and observe the actual money types and total with a trusted print. Other correct bounded loop forms are accepted.

Expected base stdout:

```text
Total kopecks: 3750
Runes: 3
```

Finish with exit code 0, empty stderr, and no extra output. The final line ends with a newline. Source must match actual gofmt output.

Run these commands in the managed embedded terminal:

- `npm run run`: compile and show program output.
- `npm run format`: apply gofmt to the editable source.
- `npm test`: run the behavioral grader and formatting check.

The runtime also watches saved source changes automatically. Inspect the latest result after editing; an earlier passing result does not describe a changed file. The managed npm adapter is supplied when the project is packaged, not by adding files to this source snapshot.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-06-exercise-02-loops --single-branch https://github.com/angularWorkshop/go.git answer-topic-06-exercise-02-loops
cd answer-topic-06-exercise-02-loops
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
