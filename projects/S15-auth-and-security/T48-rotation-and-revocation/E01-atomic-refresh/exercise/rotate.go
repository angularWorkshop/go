package roombook

import "time"

func Rotate(s *RefreshStore, raw string, ttl time.Duration) (RefreshRecord, string, error) {
	return RefreshRecord{}, "", ErrRefreshInvalid
}
