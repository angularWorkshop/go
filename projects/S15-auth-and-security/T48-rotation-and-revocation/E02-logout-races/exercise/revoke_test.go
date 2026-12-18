package roombook

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

const lessonTTL = 30 * time.Minute

func issueSeed(t *testing.T, store *RefreshStore, userID, sessionID, family string) (RefreshRecord, string) {
	t.Helper()
	var record RefreshRecord
	var token string
	err := store.Run(func(tx *RotationTx) error {
		issued, issuedToken, err := tx.Issue(userID, sessionID, family, "", lessonTTL)
		if err != nil {
			return err
		}
		record, token = issued, issuedToken
		return nil
	})
	if err != nil {
		t.Fatalf("issue the seed token of family %s: got error %v, want nil", family, err)
	}
	return record, token
}

func TestLogoutRevokesEveryRefreshOfTheSession(t *testing.T) {
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	store := NewRefreshStore(openTestDB(t), func() time.Time { return base })

	first, firstToken := issueSeed(t, store, "1", "session-1", "family-1")
	sibling, _ := issueSeed(t, store, "1", "session-2", "family-2")
	_, childToken, err := Rotate(store, firstToken, lessonTTL)
	if err != nil {
		t.Fatalf("rotate the first token: got error %v, want nil", err)
	}
	if !store.AcceptsAccessToken("session-1") {
		t.Fatalf("the access token of session-1 was rejected before sign-out, want it accepted")
	}

	if err := SignOut(store, firstToken); err != nil {
		t.Fatalf("sign-out: got error %v, want nil", err)
	}
	if store.AcceptsAccessToken("session-1") {
		t.Errorf("the access token of session-1 is still accepted after sign-out, want it rejected")
	}
	used, found := store.Find(first.Digest)
	if !found {
		t.Fatalf("the signed-out record disappeared from the store, want rows kept for audit")
	}
	if used.Active {
		t.Errorf("the signed-out record is still active, want it revoked")
	}
	child, found := store.Find(DigestToken(childToken))
	if !found {
		t.Fatalf("the child record disappeared from the store, want rows kept for audit")
	}
	if child.Active {
		t.Errorf("the child refresh of the signed-out session is still active, want the whole family revoked")
	}
	if store.CountActive() != 1 {
		t.Errorf("active rows after sign-out = %d, want only the refresh of session-2 to stay active", store.CountActive())
	}
	siblingRecord, _ := store.Find(sibling.Digest)
	if !siblingRecord.Active {
		t.Errorf("a refresh of session-2 was revoked by signing out of session-1, want only session-1 revoked")
	}
	if store.Count() != 3 {
		t.Errorf("rows after sign-out = %d, want 3: sign-out must revoke, not delete", store.Count())
	}
	if _, _, err := Rotate(store, firstToken, lessonTTL); err == nil {
		t.Errorf("rotating the signed-out token: got nil, want a failure")
	}
	if _, _, err := Rotate(store, childToken, lessonTTL); err == nil {
		t.Errorf("rotating the child of a signed-out session: got nil, want a failure")
	}
	if err := SignOut(store, firstToken); err != nil {
		t.Errorf("a repeated sign-out: got error %v, want nil", err)
	}
	if err := SignOut(store, "never-issued"); !errors.Is(err, ErrRefreshInvalid) {
		t.Errorf("sign-out with an unknown token: error = %v, want ErrRefreshInvalid", err)
	}
	if store.AcceptsAccessToken("session-3") {
		t.Errorf("an unknown session id was accepted, want rejection")
	}
}

func TestLogoutWinsAgainstConcurrentRotation(t *testing.T) {
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	for round := 0; round < 40; round++ {
		t.Run(fmt.Sprintf("round-%02d", round), func(t *testing.T) {
			store := NewRefreshStore(openTestDB(t), func() time.Time { return base })
			var token string
			err := store.Run(func(tx *RotationTx) error {
				_, issued, err := tx.Issue("1", "session-1", "family-1", "", lessonTTL)
				token = issued
				return err
			})
			if err != nil {
				t.Fatalf("round %d: issue the seed token: %v", round, err)
			}

			start := make(chan struct{})
			var wg sync.WaitGroup
			var rotateErr error
			var signOutErr error

			wg.Add(2)
			go func() {
				defer wg.Done()
				<-start
				_, _, rotateErr = Rotate(store, token, lessonTTL)
			}()
			go func() {
				defer wg.Done()
				<-start
				signOutErr = SignOut(store, token)
			}()
			close(start)
			wg.Wait()

			if signOutErr != nil {
				t.Fatalf("round %d: sign-out returned %v, want nil", round, signOutErr)
			}
			if active := store.CountActive(); active != 0 {
				t.Fatalf("round %d: %d active rows after sign-out, want none: a rotation that won the race must not leave a live child", round, active)
			}
			if store.AcceptsAccessToken("session-1") {
				t.Errorf("round %d: the access token of session-1 is still accepted after sign-out", round)
			}
			if rotateErr == nil && store.Count() != 2 {
				t.Errorf("round %d: rotation succeeded but rows = %d, want the seed and one child", round, store.Count())
			}
			if rotateErr != nil && store.Count() != 1 {
				t.Errorf("round %d: rotation failed with %v but rows = %d, want the seed row only", round, rotateErr, store.Count())
			}
		})
	}
}
