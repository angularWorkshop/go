# Finding a hot spot with a profile

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

```text
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off go test -count=1 ./...
go vet ./...
```

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

```text
node tools/verify-native-project.mjs S17-T55-E02 --logic-only
```

Additionally from S17: node verify-native.mjs --supplemental. Measurement artifacts are in evidence/. Live advisory lookup, production PostgreSQL, and browser publication are not verified.

Profile the prepared SlowReport workload, remove repeated prefix copying in Report, and preserve every name and newline. Cite the actual CPU and allocation artifacts, not a promised speedup.

Capture CPU before/after separately from full allocation sampling. Read evidence/interpretation.en.md, cpu-top.txt, alloc-top.txt and copy-site.txt. Do not use allocation-instrumented timings as CPU evidence.
