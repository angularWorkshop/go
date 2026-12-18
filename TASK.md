# Checking and updating dependencies safely

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -count=1 ./...
go vet ./...
```

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

```text
node tools/verify-native-project.mjs S17-T56-E01 --logic-only
```

Additionally from S17: node verify-native.mjs --supplemental. Measurement artifacts are in evidence/. Live advisory lookup, production PostgreSQL, and browser publication are not verified.

Update dependency/go.mod and dependency/go.sum consistently using the supplied local proxy. Set the dated offline review honestly. Run both consumer regressions; do not claim a live advisory lookup.

The trusted harness sets GOFLAGS=-modcacherw in its isolated temporary cache; consumer tests retain -mod=readonly. Wrong checksums must fail in Go itself. Successful TempDir cleanup is required.
