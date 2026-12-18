# Repeating work with for, break and continue

S02-T06-E02 reference project. Read the walkthrough for the decisions behind this implementation.

Edit only main.go. go.mod and this README are provided. The managed browser workspace supplies the command adapter; you do not install Go or npm locally or edit infrastructure files. The trusted grader is provided separately, not part of the student task.

## Contract

Keep the supplied separate input declarations hours = 4, rateKopecks = 1250 (int64), and roomName = "Зал" at the start of main. Keep their names and the fmt import name. For 0 through 24 hours, charge rateKopecks for each hour from 1 through hours except multiples of three. The rate ranges from 0 through 2000000001 kopecks. Store the sum as totalKopecks, type int64, directly in main and visible at its final brace. Both money variables must remain int64. Count the valid UTF-8 name (at most 64 runes) by visiting its runes in a loop. Empty text gives zero; combining marks count separately. Only the final two lines are printed. Checks explicitly mutate hours to zero and roomName to Комната and AБ🙂, change rates, and observe the actual money types and total with a trusted print. Other correct bounded loop forms are accepted.

Expected base stdout:

```text
Total kopecks: 3750
Runes: 3
```

Finish with exit code 0, empty stderr, and no extra output. The final line ends with a newline. Source must match actual gofmt output.

## Embedded Terminal

Run these commands in the managed embedded terminal:

- `npm run run`: compile and show program output.
- `npm run format`: apply gofmt to the editable source.
- `npm test`: run the behavioral grader and formatting check.

The runtime also watches saved source changes automatically. Inspect the latest result after editing; an earlier passing result does not describe a changed file. The managed npm adapter is supplied when the project is packaged, not by adding files to this source snapshot.
