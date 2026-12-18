# Reference solution

`Register` validates the login and the password length in bytes, draws a fresh salt from
`crypto/rand`, derives a key with the cost recorded in the stored string and writes that string
through `Store.Insert`, which enforces the unique normalized login.

The stored string is `pbkdf2$iterations$salt$key`; verification re-derives the key with the
recorded cost, so the cost can be raised later without breaking existing rows.
