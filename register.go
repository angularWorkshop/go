package roombook

import "errors"

func Register(store *Store, username, password string) (User, error) {
	if UsernameKey(username) == "" {
		return User{}, errors.New("username is required")
	}
	encoded, e := HashPassword(password, HashCost)
	if e != nil {
		return User{}, e
	}
	return store.Insert(username, encoded)
}
