# Reference solution

`currentSession` rejects an inactive or anonymous session before any lookup. `visibleBooking` is the only
place that decides visibility: the stored owner, or any session with `RoleAdmin`; every other caller gets
`ErrBookingNotFound`, which is also the answer for a row that does not exist, so the response cannot tell
"someone else has this id" apart from "there is nothing here".

`CancelBooking` reuses the same visibility rule and never reads `CancelInput.UserID`: the parameter is
accepted and ignored, because the body is written by the caller and cannot rename the owner. The status
check runs after visibility, so a foreign caller learns only that the booking is not theirs.

go test requires a dedicated test PostgreSQL and schema.sql; EDUTEC_TEST_DSN must never target production. Supplied tests are visible for reproduction; the grader stages immutable copies.
