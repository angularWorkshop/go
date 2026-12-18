package roombook

func SignOut(store *RefreshStore, rawToken string) error {
	digest := DigestToken(rawToken)
	return store.Run(func(tx *RotationTx) error {
		record, ok := tx.Find(digest)
		if !ok {
			return ErrRefreshInvalid
		}
		record.Active = false
		tx.Save(record)
		return nil
	})
}
