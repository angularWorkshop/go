package roombook

import "errors"

var ErrSessionInvalid = errors.New("session is not valid")

const (
	RoleHost  = "host"
	RoleAdmin = "admin"
)

type Session struct {
	ID     string
	UserID string
	Role   string
	Active bool
}

func (s Session) Valid() bool {
	return s.Active && s.UserID != ""
}
