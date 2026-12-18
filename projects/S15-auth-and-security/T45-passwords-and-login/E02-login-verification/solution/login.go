package roombook

func Authenticate(store *Store, username, password string) (User, error) {
	encoded := DummyHash()
	user, found := store.FindByUsername(username)
	if found {
		encoded = user.PasswordHash
	}
	if !CompareHashAndPassword(encoded, password) {
		return User{}, ErrInvalidCredentials
	}
	if !found {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}
