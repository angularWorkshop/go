# Workshop: reviewing AI-generated Go code

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -race -count=1 ./...
go vet ./...
```

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

```text
node tools/verify-native-project.mjs S17-T56-E02 --logic-only --race
```

Additionally from S17: node verify-native.mjs --supplemental. Measurement artifacts are in evidence/. Live advisory lookup, production PostgreSQL, and browser publication are not verified.

Repair resource cleanup, context propagation, the half-open date interval, and atomic claims. Reproduce all four defects and run actual -race. State the remaining PostgreSQL integration limits.
