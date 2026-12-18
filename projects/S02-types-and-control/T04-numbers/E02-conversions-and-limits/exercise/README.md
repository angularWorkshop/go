# Explicit conversions and numeric limits

Compiling starter for S02-T04-E02. Repair lost kopecks and expose what an explicit fractional conversion discards.

Only main.go is editable. go.mod and the trusted grader are provided; no extra functions, collections, interfaces, branches or loops are required. The full contract and input ranges are in ../practice-contract.json and ../theory.en.md. Convert hours to int64; every money intermediate and the total must remain integer. The separate fractional sample is float64. Conversion truncates; it is not validation.

Required stdout, including the final newline:

```text
Cost kopecks: 3897
Whole sample hours: 3
Discarded hours: 0.75
```

Exit 0; empty stderr; format main.go with gofmt. In the embedded terminal use npm run run to see output, npm run format to apply gofmt, and npm test to run the supplied checks. The runtime automatically rechecks saved source. The grader mutates declared inputs and observes public result types and values. A fixed copy of this output is not a solution. Keep initialized inputs on separate lines and the final brace on its own line.

The starter intentionally computes incorrect values. It builds but must fail the target checks.

Native verification is recorded in ../verification.json. Browser/WASI support and the pinned Go 1.27.4 run must be verified by the orchestrator; this README does not claim either passed. Russian instructions: README.ru.md.
