package roombook

import (
	"errors"
	"testing"
	"time"
)

type fakeRepo struct {
	permit Permit
	err    error
}

func (f fakeRepo) Load(string) (Permit, error) { return f.permit, f.err }
func TestPermitBoundary(t *testing.T) {
	expiry := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name string
		now  time.Time
		want bool
	}{{"before", expiry.Add(-time.Nanosecond), true}, {"equal", expiry, false}, {"after", expiry.Add(time.Nanosecond), false}} {
		t.Run(c.name, func(t *testing.T) {
			for i := 0; i < 3; i++ {
				got, e := Allowed(fakeRepo{permit: Permit{expiry}}, func() time.Time { return c.now }, "p")
				if e != nil || got != c.want {
					t.Fatalf("got %t error %v want %t no error", got, e, c.want)
				}
			}
		})
	}
	t.Run("repository-error", func(t *testing.T) {
		failure := errors.New("offline")
		got, e := Allowed(fakeRepo{permit: Permit{expiry}, err: failure}, func() time.Time { return expiry.Add(-time.Hour) }, "p")
		if got || !errors.Is(e, failure) {
			t.Fatalf("got %t error %v want false and repository cause", got, e)
		}
	})
}
