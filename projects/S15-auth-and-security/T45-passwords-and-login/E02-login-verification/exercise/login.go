package roombook

func Authenticate(store *Store, username, password string) (User, error) {
	user, ok := store.FindByUsername(username)
	if !ok {
		return User{}, ErrUnknownUser
	}
	if user.PasswordHash == password {
		return user, nil
	}
	return User{}, ErrInvalidCredentials
}
