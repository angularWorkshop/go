package roombook

import "database/sql"

type CSRFStore struct{ db *sql.DB }

func NewCSRFStore(db *sql.DB) *CSRFStore { return &CSRFStore{db: db} }

func (s *CSRFStore) Add(id, userID, token string, active bool) error {
	_, e := s.db.Exec("INSERT INTO sessions(id,user_id,digest,expires,active,csrf) VALUES($1,$2,$3,now(),$4,$5)", id, userID, "digest-"+id, active, token)
	return e
}

func (s *CSRFStore) Token(sessionID string) (string, bool) {
	var token string
	e := s.db.QueryRow("SELECT csrf FROM sessions WHERE id=$1 AND active", sessionID).Scan(&token)
	if e != nil {
		return "", false
	}
	return token, true
}
