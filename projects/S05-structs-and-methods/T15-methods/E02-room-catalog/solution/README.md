# Mini-project: an in-memory room catalog

The starter stores the room it receives, hands out stored rooms without copying and reports a missing deletion as success.

A catalog owns room copies, and its methods keep the storage rules in one place.

Изменяй только main.go. Публичное соглашение: Catalog; (*Catalog).Add(Room) error; (*Catalog).Find(int64) (Room,bool); (*Catalog).List() []Room; (*Catalog).Delete(int64) error.
Edit only main.go. Public agreement: Catalog; (*Catalog).Add(Room) error; (*Catalog).Find(int64) (Room,bool); (*Catalog).List() []Room; (*Catalog).Delete(int64) error.

```text
Cedar cedar true <nil>
1
<nil> 0
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
