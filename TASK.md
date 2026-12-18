# Measuring time and allocations honestly

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -count=1 ./...
go vet ./...
```

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

```text
node tools/verify-native-project.mjs S17-T55-E01 --logic-only
```

Additionally from S17: node verify-native.mjs --supplemental. Measurement artifacts are in evidence/. Live advisory lookup, production PostgreSQL, and browser publication are not verified.

Implement both JSON serializers without dropping work. Run BenchmarkEncodeRooms on 0, 10, and 1000 rooms with repeated measurements and allocation reporting. Interpret output without fixed thresholds.

Each JSON object has exactly id, name, capacity, priceCents, even at zero price. Never expose NameKey or Equipment. Legal JSON whitespace is allowed. Read evidence/interpretation.en.md after the real repeated benchmark.
