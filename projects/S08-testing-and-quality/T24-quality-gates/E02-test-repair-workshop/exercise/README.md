# Checks that detect real faults

Read theory.en.md. Edit only catalog_test.go. Other source and module files are supplied.

gofmt -w catalog_test.go; go test -count=1 ./...; go vet ./... .

A separate trusted supervisor runs unchanged tests against the reference and mutants. It is absent from the starter; an empty local green test is not acceptance. Native website execution is not published yet.
