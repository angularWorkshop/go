# Two packages in one module

Edit catalog/catalog.go and report/report.go. Keep go.mod and public signatures. The complete task is in theory.en.md.

From the module root: go test -count=1 ./...; gofmt -w catalog/catalog.go report/report.go. Go 1.27.4; no external dependencies.

This project targets the server runner. Its browser adapter is not published yet; local author validation is not proof of website readiness.
