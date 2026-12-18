# Only the owner may read or cancel a booking

Implement `LoadBooking` and `CancelBooking` in `access.go`. The rules are:

1. the session must be active and carry a user id, otherwise `ErrSessionInvalid`;
2. a booking is visible to the user whose id is stored in the booking, and to a session whose role is
   `RoleAdmin`; everyone else gets `ErrBookingNotFound` — the same answer as for a booking that does not
   exist, and it must not mention the stored owner;
3. `CancelInput.UserID` comes from the request body and never decides who the owner is: the stored
   `Booking.UserID` stays unchanged;
4. cancelling sets `StatusCancelled` and increases `Version`; cancelling an already cancelled booking
   returns `ErrAlreadyCancelled`.

Run the checks with `go test ./...`. Do not edit `session.go`, `bookings.go`, `schema.sql` or `go.mod`.

go test requires a dedicated test PostgreSQL and schema.sql; EDUTEC_TEST_DSN must never target production. Supplied tests are visible for reproduction; the grader stages immutable copies.
