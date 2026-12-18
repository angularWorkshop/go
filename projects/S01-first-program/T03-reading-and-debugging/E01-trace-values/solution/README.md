# Trace values from line to line

This is the reference solution for S01-T03-E01.

Edit main.go in the course browser workspace. The runtime automatically watches saved source. Use these commands in the embedded terminal:

```text
npm run run
npm test
npm run format
```

They run the program, check the contract and format the source respectively. Run npm test again after formatting. The environment provides these commands; no local installation is needed.

Expected stdout:

```text
Rooms: 12
Taken: 7
Free: 5
```

The starter compiles but only passes 6 of 11 checks. The reference passes all 11.

Only main.go is editable. go.mod and the trusted checks belong to the environment.

Automated checks confirm behaviour and nonempty comment presence only. AC03 is a separate manual reflection: the explanation must identify the premature free-room computation. Green checks do not certify its meaning.
