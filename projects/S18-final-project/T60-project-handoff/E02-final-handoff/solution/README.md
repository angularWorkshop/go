# RoomBook handoff

## Reproduction

Work from the S18-final-project root in this checkout. Requirements are Docker Linux, the pinned Go1.27.4/race and PostgreSQL17 images, and offline cache fixtures/gomodcache. Run node verify-native.mjs S18-T60-E02. The verifier creates temporary PostgreSQL, databases and a Unix socket, then removes its resources. Missing cache or images are infrastructure errors, not PASS. Never use an external database or real credentials.

## Request flow

HTTP → strict JSON → verified session → service → PostgreSQL constraint → commit → response. Technical health routes do not require a session. Private ownership comes from the verified session; admin authority is checked explicitly.

## Rules and evidence

- name: TrimSpace;ToLower;1..80-codepoints;global-key;no-NFC
- money: int64-BYN-kopecks;0..10000000
- id: positive-int64
- interval: UTC;[start,end);active-only
- owner: verified-session-only
- migration: repeatable;preserve-ID-display-name-history;locked-legacy
- evidence: local-author-only;not-public;not-production-ready
- limitations: public-runner;browser;HTTPS-cookie-proxy;rate-limit;security-audit;uncooperative-code

## Validation report

verification.json contains actual build/vet/race events, reference, alternative, starter and mutant outcomes, and sourceHash. Do not edit a receipt instead of rerunning. The final regression group separately accounts for unit, HTTP, race, PostgreSQL and security; a release receipt proves only the temporary author lab. Skip and not-run do not count as passed.

## Limitations

This is prepared course code and local evidence, not proof of a public runner, browser environment, HTTPS proxy or production-ready capability. Rate limiting remains unproved; log checks are not a full security audit. Shutdown requires cooperative operation cancellation and is not a safe arbitrary-code executor. Production changes, publication, real credentials and external database migration are not authorized.
