# Reference solution

`Authenticate` always calls `CompareHashAndPassword`: for an existing login it uses the stored record,
for a missing login it uses the provided dummy record of the same cost. Both failure paths return the
same `ErrInvalidCredentials`, and the dummy password itself is not a way to log in, because the missing
login is rejected after the comparison.

The error carries no login, no password and no stored record, so the HTTP layer can turn it into one
401 answer and the log stays free of secrets.
