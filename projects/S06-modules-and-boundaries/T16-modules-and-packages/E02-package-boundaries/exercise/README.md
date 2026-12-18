# Package boundaries

The starter intentionally contains an import cycle and does not build. Edit internal/catalog/catalog.go and internal/report/report.go; go.mod, cmd/report/main.go and tests are supplied and immutable. Read theory.en.md for the full task.

After the fix: go build ./...; go test -count=1 ./...; go run ./cmd/report. Expected output: Rooms: 2 followed by Seats: 10, each ending with a newline. Go 1.27.4, no external dependencies.

This project targets the server runner. The browser integration is not published yet; local author validation does not establish application readiness.
