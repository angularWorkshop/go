package roombook

import "time"

func Rotate(store *RefreshStore, raw string, ttl time.Duration) (RefreshRecord, string, error) {
	var child RefreshRecord
	var token string
	e := store.Run(func(tx *RotationTx) error {
		parent, ok := tx.Find(DigestToken(raw))
		if !ok {
			return ErrRefreshInvalid
		}
		if parent.Rotated {
			tx.RevokeFamily(parent.Family)
			return ErrRefreshReuse
		}
		if !parent.Active || !store.Now().Before(parent.Expires) {
			return ErrRefreshInvalid
		}
		parent.Rotated = true
		tx.Save(parent)
		var e error
		child, token, e = tx.Issue(parent.UserID, parent.SessionID, parent.Family, parent.Digest, ttl)
		return e
	})
	if e != nil {
		return RefreshRecord{}, "", e
	}
	return child, token, nil
}
