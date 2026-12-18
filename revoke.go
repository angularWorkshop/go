package roombook

func SignOut(store *RefreshStore, raw string) error {
	return store.Run(func(tx *RotationTx) error {
		r, ok := tx.Find(DigestToken(raw))
		if !ok {
			return ErrRefreshInvalid
		}
		tx.RevokeFamily(r.Family)
		return nil
	})
}
