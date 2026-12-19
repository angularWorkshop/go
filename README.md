# Finding a hot spot with a profile

**S17-T55-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/73573081-c2a2-4450-b17f-75827ef92f28) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-55-exercise-02-pprof) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-55-exercise-02-pprof) · [Русский](README.ru.md)

## What you will do

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

Profile the prepared SlowReport workload, remove repeated prefix copying in Report, and preserve every name and newline. Cite the actual CPU and allocation artifacts, not a promised speedup.

Capture CPU before/after separately from full allocation sampling. Read evidence/interpretation.en.md, cpu-top.txt, alloc-top.txt and copy-site.txt. Do not use allocation-instrumented timings as CPU evidence.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.23.0`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- The cause is named from profile artifacts
- Report correctness is preserved by the tests
- No promise of a fixed speedup without evidence

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-55-exercise-02-pprof --single-branch https://github.com/angularWorkshop/go.git answer-topic-55-exercise-02-pprof
cd answer-topic-55-exercise-02-pprof
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
