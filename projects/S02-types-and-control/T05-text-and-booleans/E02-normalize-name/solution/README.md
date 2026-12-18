# Validating and normalizing a name

This is the reference solution for S02-T05-E02.

Only main.go is editable. The module and trusted checks are provided infrastructure. Keep the separate rawName input declaration and its initial value; tests replace that one literal with other valid UTF-8 inputs. Do not reassign the input. This reference calculates the report; it is not the only allowed implementation.

## Embedded terminal

- Run `npm run run` to execute the program and inspect stdout.
- Run `npm run format` to format main.go with gofmt.
- Run `npm test` to run all trusted checks.

The runtime watches saved source and reruns checks automatically.

## Expected stdout

```text
Name: "Cedar  Room"
Key: "cedar  room"
Runes: 11
Valid: true
Invalid: false
```

Exit with code 0 and keep stderr empty. Labels, quotes where shown, line order, spacing, and the final newline are part of the output. Trim Unicode edge whitespace, preserve internal whitespace and display case, lowercase the comparison key, and validate 1–80 display-name code points inclusively. Print all derived values even when invalid; do not perform Unicode normalization.

No new functions, conditions, loops, collections, slices, or interfaces are needed. main is the provided entry point. See the lesson practice contract for every input and the walkthrough for an explanation.

The browser supplies the runtime commands above. Optional direct local execution requires the authored Go 1.27.4 toolchain; do not install packages or change the provided module for this exercise. Native author validation uses temporary copies and records its actual version in verification.json. Browser/WASI validation is a separate gate.
