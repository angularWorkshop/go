# Mini-project: an in-memory room catalog

**S05-T15-E02 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/e1c5cc56-70ee-4df0-9197-325ac9ac247e) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-15-exercise-02-room-catalog) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-15-exercise-02-room-catalog) · [Русский](README.ru.md)

## What you will do

The starter stores the room it receives, hands out stored rooms without copying and reports a missing deletion as success.

A catalog owns room copies, and its methods keep the storage rules in one place.

Изменяй только main.go. Публичное соглашение: Catalog; (*Catalog).Add(Room) error; (*Catalog).Find(int64) (Room,bool); (*Catalog).List() []Room; (*Catalog).Delete(int64) error.
Edit only main.go. Public agreement: Catalog; (*Catalog).Add(Room) error; (*Catalog).Find(int64) (Room,bool); (*Catalog).List() []Room; (*Catalog).Delete(int64) error.

```text
Cedar cedar true <nil>
1
<nil> 0
```

[Original task notes](TASK.md)

## Project files

- Edit only: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch lesson-topic-15-exercise-02-room-catalog --single-branch https://github.com/angularWorkshop/go.git lesson-topic-15-exercise-02-room-catalog
cd lesson-topic-15-exercise-02-room-catalog
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
