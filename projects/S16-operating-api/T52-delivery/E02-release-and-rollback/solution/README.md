# Preparing a release, checks and rollback

Reference: intended to pass trusted assertions and the local author rehearsal.

Edit only release-plan.json, expand.sql. All Go sources, dependency pins and tests are provided. main.go is a deliberately narrow PostgreSQL catalogue slice, not the full authenticated API. It exposes GET /healthz, /readyz and /api/v1/rooms; it does not promise filters or booking writes.

The trusted author executor runs node T52-delivery/verify-delivery.mjs from S16. It requires the pinned local Go/race and PostgreSQL 17 images plus the prepared lib/pq module cache. It downloads nothing. Do not run Docker from student code or mount its host socket. The executor creates vendor only in temporary build contexts.

Local commands in a provisioned native environment: go build ./...; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...; go test -tags=integration -count=1 ./.... DATABASE_URL must identify the disposable fixture for integration; missing infrastructure fails, never skips.

Read theory.en.md, walkthrough.en.md, practice-contract.json, verification.json and infrastructure-evidence.json one level above. The command transcript is one more level above. Local verification is not publication: the public GO_OPS runner and browser adapter remain blocked. Use only synthetic data. No production or public deployment.
