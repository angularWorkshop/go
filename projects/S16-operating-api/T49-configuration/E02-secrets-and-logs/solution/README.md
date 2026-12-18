# Keeping secrets out of Git, responses and logs

This is the solution snapshot of S16-T49-E02. Edit only: main.go, .env.example. Keep go.mod and trusted tests unchanged.

Use pinned Go 1.27.4; run `gofmt -w main.go`, `go test -count=1 ./...`, then `go vet ./...`. Read ../theory.en.md and ../practice-contract.json first. The starter compiles and fails behavioral assertions; the reference passes.

RoomBook keeps positive int64 IDs, integer BYN kopecks (priceCents), UTC half-open [start,end) intervals and stable ordering. These operations exercises do not redefine the domain.

Local verification is logic-only. PostgreSQL, race, authenticated browser, isolated image builds and release rehearsal require separate evidence. No production credentials, Docker socket or deployment access is authorized.
