# A clock and fake repository

Read theory.en.md. Edit only permit_test.go. Application code and module are immutable.

gofmt -w permit_test.go; go test -count=1 ./... .

Trusted assessment is stored separately and runs unchanged tests against correct code and mutants. Empty tests do not mean acceptance. Native browser execution is not published yet.
