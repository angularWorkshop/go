# Choosing a room status with if and switch

S02-T06-E01 reference project. Read the walkthrough for the decisions behind this implementation.

Edit only main.go. go.mod and this README are provided. The managed browser workspace supplies the command adapter; you do not install Go or npm locally or edit infrastructure files. The trusted grader is provided separately, not part of the student task.

## Contract

Keep capacity = 8 and occupied = 3 in separate initialized declarations at the start of main; preserve their names. Equivalent var declarations are accepted. Inputs range from -100 through 100. Capacity <= 0, occupied < 0, or occupied > capacity means invalid. Otherwise equality means full; all remaining valid inputs mean available. Choose with if/else, switch, or both, and print once. No specific implementation or comment is required. Checks mutate both declarations to exercise invalid, empty, exactly-full and last-free-seat cases.

Expected base stdout:

```text
Status: available
```

Finish with exit code 0, empty stderr, and no extra output. The final line ends with a newline. Source must match actual gofmt output.

## Embedded Terminal

Run these commands in the managed embedded terminal:

- `npm run run`: compile and show program output.
- `npm run format`: apply gofmt to the editable source.
- `npm test`: run the behavioral grader and formatting check.

The runtime also watches saved source changes automatically. Inspect the latest result after editing; an earlier passing result does not describe a changed file. The managed npm adapter is supplied when the project is packaged, not by adding files to this source snapshot.
