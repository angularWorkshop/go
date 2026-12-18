package roombook

import (
	"errors"
	"strings"
	"testing"
)

func newStore(t *testing.T) *BookingStore {
	t.Helper()
	store := NewBookingStore(openTestDB(t))
	for _, booking := range []Booking{
		{ID: "booking-1", UserID: "host-1", Room: "A101", Status: StatusActive, Version: 1},
		{ID: "booking-2", UserID: "host-2", Room: "B202", Status: StatusActive, Version: 1},
	} {
		if e := store.Insert(booking); e != nil {
			t.Fatal("[EDUTEC_FIXTURE_FAILURE]", e)
		}
	}
	return store
}

func TestBookingOwnershipMatrix(t *testing.T) {
	owner := Session{ID: "s-1", UserID: "host-1", Role: RoleHost, Active: true}
	other := Session{ID: "s-2", UserID: "host-2", Role: RoleHost, Active: true}
	stranger := Session{ID: "s-3", UserID: "guest-9", Role: RoleHost, Active: true}
	admin := Session{ID: "s-4", UserID: "root-1", Role: RoleAdmin, Active: true}
	inactive := Session{ID: "s-5", UserID: "host-1", Role: RoleHost, Active: false}
	anonymous := Session{ID: "s-6", UserID: "", Role: RoleHost, Active: true}

	store := newStore(t)
	own, err := LoadBooking(store, owner, "booking-1")
	if err != nil {
		t.Fatalf("owner reading own booking: got error %v, want nil", err)
	}
	if own.UserID != "host-1" || own.Room != "A101" {
		t.Errorf("own booking = %+v, want the stored owner and room", own)
	}

	foreign, err := LoadBooking(store, other, "booking-1")
	if !errors.Is(err, ErrBookingNotFound) {
		t.Errorf("host-2 reading booking-1: error = %v, want ErrBookingNotFound", err)
	}
	if foreign.ID != "" {
		t.Errorf("host-2 reading booking-1 returned %+v, want the zero booking", foreign)
	}

	if _, err := LoadBooking(store, stranger, "booking-1"); !errors.Is(err, ErrBookingNotFound) {
		t.Errorf("unrelated guest reading booking-1: error = %v, want ErrBookingNotFound", err)
	}

	managed, err := LoadBooking(store, admin, "booking-1")
	if err != nil {
		t.Errorf("admin reading booking-1: got error %v, want nil", err)
	}
	if managed.ID != "booking-1" {
		t.Errorf("admin read %+v, want booking-1", managed)
	}

	missing, missingErr := LoadBooking(store, other, "booking-404")
	if !errors.Is(missingErr, ErrBookingNotFound) {
		t.Errorf("missing booking: error = %v, want ErrBookingNotFound", missingErr)
	}
	if missing.ID != "" {
		t.Errorf("missing booking returned %+v, want the zero booking", missing)
	}
	if missingErr == nil || missingErr.Error() != ErrBookingNotFound.Error() {
		t.Errorf("another user's booking error = %v, want the same answer as a missing booking", missingErr)
	}
	if missingErr != nil && strings.Contains(missingErr.Error(), "host-1") {
		t.Errorf("missing booking error %q leaks the owner", missingErr.Error())
	}

	for name, session := range map[string]Session{"inactive session": inactive, "anonymous session": anonymous} {
		if _, err := LoadBooking(store, session, "booking-1"); !errors.Is(err, ErrSessionInvalid) {
			t.Errorf("%s: error = %v, want ErrSessionInvalid", name, err)
		}
		if _, err := CancelBooking(store, session, "booking-1", CancelInput{}); !errors.Is(err, ErrSessionInvalid) {
			t.Errorf("%s cancelling: error = %v, want ErrSessionInvalid", name, err)
		}
	}

	store = newStore(t)
	cancelled, err := CancelBooking(store, owner, "booking-1", CancelInput{UserID: "host-1", Reason: "plans changed"})
	if err != nil {
		t.Fatalf("owner cancelling own booking: got error %v, want nil", err)
	}
	if cancelled.Status != StatusCancelled {
		t.Errorf("cancelled status = %q, want %q", cancelled.Status, StatusCancelled)
	}
	if cancelled.Version != 2 {
		t.Errorf("cancelled version = %d, want 2", cancelled.Version)
	}
	if cancelled.UserID != "host-1" {
		t.Errorf("cancelled booking owner = %q, want host-1", cancelled.UserID)
	}
	if store.Count() != 2 {
		t.Errorf("store rows after cancel = %d, want 2", store.Count())
	}

	if _, err := CancelBooking(store, owner, "booking-1", CancelInput{Reason: "again"}); !errors.Is(err, ErrAlreadyCancelled) {
		t.Errorf("cancelling twice: error = %v, want ErrAlreadyCancelled", err)
	}

	store = newStore(t)
	before, _ := store.Find("booking-1")
	foreignCancel, err := CancelBooking(store, other, "booking-1", CancelInput{UserID: "host-2", Reason: "mine"})
	if !errors.Is(err, ErrBookingNotFound) {
		t.Errorf("host-2 cancelling booking-1: error = %v, want ErrBookingNotFound", err)
	}
	if foreignCancel.ID != "" {
		t.Errorf("host-2 cancelling booking-1 returned %+v, want the zero booking", foreignCancel)
	}
	after, _ := store.Find("booking-1")
	if after.Status != before.Status || after.Version != before.Version {
		t.Errorf("booking-1 after a foreign cancel = %+v, want %+v unchanged", after, before)
	}

	claimed, err := CancelBooking(store, other, "booking-1", CancelInput{UserID: "host-1", Reason: "I am the owner"})
	if !errors.Is(err, ErrBookingNotFound) {
		t.Errorf("cancel with user_id copied from the JSON body: error = %v, want ErrBookingNotFound", err)
	}
	if claimed.ID != "" {
		t.Errorf("cancel with a claimed user_id returned %+v, want the zero booking", claimed)
	}

	store = newStore(t)
	renamed, err := CancelBooking(store, owner, "booking-1", CancelInput{UserID: "guest-9", Reason: "gift"})
	if err != nil {
		t.Fatalf("owner cancelling with another user_id in the body: got error %v, want nil", err)
	}
	stored, _ := store.Find("booking-1")
	if renamed.UserID != "host-1" || stored.UserID != "host-1" {
		t.Errorf("owner after cancel = result %+v stored %+v, want host-1 in both", renamed, stored)
	}
	if renamed.Status != StatusCancelled || stored.Status != StatusCancelled {
		t.Errorf("cancel did not mark the booking cancelled: result %+v stored %+v", renamed, stored)
	}

	if _, err := CancelBooking(store, owner, "booking-404", CancelInput{}); !errors.Is(err, ErrBookingNotFound) {
		t.Errorf("cancelling a missing booking: error = %v, want ErrBookingNotFound", err)
	}
}
