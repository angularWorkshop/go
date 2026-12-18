# Checking compatibility with the declared Go version

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -count=1 ./...
go vet ./...
```

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

```text
node tools/verify-native-project.mjs S17-T54-E02 --logic-only
```

Additionally from S17: node verify-native.mjs --supplemental. Measurement artifacts are in evidence/. Live advisory lookup, production PostgreSQL, and browser publication are not verified.

Repair CheckLanguage and compat/go.mod. Keep the range-function source, state Go 1.23 as its minimum, and build the actual nested module with the pinned offline toolchain.
