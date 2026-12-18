# Building an image and rehearsing rollback

This is the reference snapshot for S18-T59-E02. Editable files: Dockerfile, release.json. Keep provided files unchanged.

Return to the S18 root (../../.. from this snapshot) and run: node verify-native.mjs S18-T59-E02. Verification uses a dedicated temporary PostgreSQL database and the pinned offline Go/race toolchain. The starter must compile but fail its target behavior.

Theory, three hints, solution walkthrough, acceptance criteria and trusted tests live one directory above. README.ru.md is the Russian version. Never use a production DSN, real keys or credentials. This is prepared course code, not a public runner or published application.
