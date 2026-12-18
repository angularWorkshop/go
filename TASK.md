# Keeping secrets out of Git, responses and logs

This is the exercise snapshot of S16-T49-E02. Edit only: main.go, .env.example. Keep go.mod and trusted tests unchanged.



RoomBook keeps positive int64 IDs, integer BYN kopecks (priceCents), UTC half-open [start,end) intervals and stable ordering. These operations exercises do not redefine the domain.

Local verification is logic-only. PostgreSQL, race, authenticated browser, isolated image builds and release rehearsal require separate evidence. No production credentials, Docker socket or deployment access is authorized.
