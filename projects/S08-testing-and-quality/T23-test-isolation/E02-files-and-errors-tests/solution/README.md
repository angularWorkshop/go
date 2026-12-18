# File import regressions

Read theory.en.md. Edit only import_test.go. Application code and module are immutable.

gofmt -w import_test.go; go test -count=1 ./... .

Trusted assessment is stored separately and runs unchanged tests against correct code and mutants. Empty tests do not mean acceptance. Native browser execution is not published yet.
