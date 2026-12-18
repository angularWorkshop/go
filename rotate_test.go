package roombook

import (
	"errors"
	"testing"
	"time"
)

const lessonTTL = 30 * time.Minute

func issueFirst(t *testing.T, store *RefreshStore, userID, family string) (RefreshRecord, string) {
	t.Helper()
	var record RefreshRecord
	var token string
	err := store.Run(func(tx *RotationTx) error {
		issued, issuedToken, err := tx.Issue(userID, family, family, "", lessonTTL)
		if err != nil {
			return err
		}
		record, token = issued, issuedToken
		return nil
	})
	if err != nil {
		t.Fatalf("issue the first token of family %s: got error %v, want nil", family, err)
	}
	return record, token
}

func TestRefreshRotationMatrix(t *testing.T) {
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	store := NewRefreshStore(openTestDB(t), func() time.Time { return base })
	parent, parentToken := issueFirst(t, store, "1", "family-1")

	child, childToken, err := Rotate(store, parentToken, lessonTTL)
	if err != nil {
		t.Fatalf("first rotation: got error %v, want nil", err)
	}
	if child.Digest == parent.Digest || childToken == parentToken {
		t.Errorf("rotation returned the parent token again: record %+v", child)
	}
	if child.Family != "family-1" {
		t.Errorf("child family = %q, want it to stay in family-1", child.Family)
	}
	if child.Parent != parent.Digest {
		t.Errorf("child parent = %q, want the digest of the exchanged token", child.Parent)
	}
	if !child.Active || child.UserID != "1" {
		t.Errorf("child = %+v, want an active record of 1", child)
	}
	if store.Count() != 2 {
		t.Errorf("rows after one rotation = %d, want 2", store.Count())
	}
	storedParent, _ := store.Find(parent.Digest)
	if !storedParent.Rotated {
		t.Errorf("parent after rotation: Rotated = false, want true")
	}

	replay, replayToken, err := Rotate(store, parentToken, lessonTTL)
	if !errors.Is(err, ErrRefreshReuse) {
		t.Errorf("second exchange of the same token: error = %v, want ErrRefreshReuse", err)
	}
	if replay.Active || replayToken != "" {
		t.Errorf("second exchange returned record %+v token %q, want no result", replay, replayToken)
	}
	if store.Count() != 2 {
		t.Errorf("rows after a rejected replay = %d, want 2: no second child may be created", store.Count())
	}
	if store.CountActive() != 0 {
		t.Errorf("active rows after reuse = %d, want the whole family revoked", store.CountActive())
	}
	if _, _, err := Rotate(store, childToken, lessonTTL); !errors.Is(err, ErrRefreshInvalid) {
		t.Errorf("the earlier child after reuse: error = %v, want ErrRefreshInvalid", err)
	}

	fresh, err := NewRefreshStore(openTestDB(t), func() time.Time { return base }), error(nil)
	if err != nil {
		t.Fatalf("build a fresh store: %v", err)
	}
	first, firstToken := issueFirst(t, fresh, "1", "family-2")
	second, secondToken, err := Rotate(fresh, firstToken, lessonTTL)
	if err != nil {
		t.Fatalf("rotation of a fresh chain: got error %v, want nil", err)
	}
	third, _, err := Rotate(fresh, secondToken, lessonTTL)
	if err != nil {
		t.Fatalf("rotation of the child token: got error %v, want nil", err)
	}
	if third.Parent != second.Digest {
		t.Errorf("third record parent = %q, want the digest of the second token", third.Parent)
	}
	if fresh.Count() != 3 {
		t.Errorf("rows in a chain of two rotations = %d, want 3", fresh.Count())
	}
	if first.Parent != "" {
		t.Errorf("the first record has parent %q, want an empty parent", first.Parent)
	}

	expiredStore := NewRefreshStore(openTestDB(t), func() time.Time { return base })
	_, expiredToken := func() (RefreshRecord, string) {
		var record RefreshRecord
		var token string
		err := expiredStore.Run(func(tx *RotationTx) error {
			issued, issuedToken, err := tx.Issue("1", "family-3", "family-3", "", -time.Minute)
			if err != nil {
				return err
			}
			record, token = issued, issuedToken
			return nil
		})
		if err != nil {
			t.Fatalf("issue an expired token: %v", err)
		}
		return record, token
	}()
	if _, _, err := Rotate(expiredStore, expiredToken, lessonTTL); !errors.Is(err, ErrRefreshInvalid) {
		t.Errorf("expired token: error = %v, want ErrRefreshInvalid", err)
	}

	unknownStore := NewRefreshStore(openTestDB(t), func() time.Time { return base })
	if _, _, err := Rotate(unknownStore, "never-issued", lessonTTL); !errors.Is(err, ErrRefreshInvalid) {
		t.Errorf("unknown token: error = %v, want ErrRefreshInvalid", err)
	}
	if unknownStore.Count() != 0 {
		t.Errorf("rows after an unknown token = %d, want no row created", unknownStore.Count())
	}

	rollbackStore := NewRefreshStore(openTestDB(t), func() time.Time { return base })
	target, targetToken := issueFirst(t, rollbackStore, "1", "family-4")
	rollbackStore.FailNextIssue(true)
	failed, failedToken, err := Rotate(rollbackStore, targetToken, lessonTTL)
	if err == nil {
		t.Fatalf("rotation with a failed issue: got error nil, want a failure")
	}
	if failed.Active || failedToken != "" {
		t.Errorf("rotation with a failed issue returned record %+v token %q, want no result", failed, failedToken)
	}
	if rollbackStore.Count() != 1 {
		t.Errorf("rows after a failed issue = %d, want the parent row only", rollbackStore.Count())
	}
	afterFailure, _ := rollbackStore.Find(target.Digest)
	if afterFailure.Rotated {
		t.Errorf("parent after a failed issue: Rotated = true, want the parent kept usable")
	}
	if !afterFailure.Active {
		t.Errorf("parent after a failed issue: Active = false, want the parent kept usable")
	}
	rollbackStore.FailNextIssue(false)
	if _, _, err := Rotate(rollbackStore, targetToken, lessonTTL); err != nil {
		t.Errorf("rotating the parent after a failed issue: got error %v, want nil", err)
	}
}
