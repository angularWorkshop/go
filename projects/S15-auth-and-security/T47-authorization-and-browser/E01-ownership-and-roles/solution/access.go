package roombook

func currentSession(session Session) (Session, error) {
	if !session.Valid() {
		return Session{}, ErrSessionInvalid
	}
	return session, nil
}

func visibleBooking(store *BookingStore, session Session, id string) (Booking, error) {
	booking, ok := store.Find(id)
	if !ok {
		return Booking{}, ErrBookingNotFound
	}
	if booking.UserID != session.UserID && session.Role != RoleAdmin {
		return Booking{}, ErrBookingNotFound
	}
	return booking, nil
}

func LoadBooking(store *BookingStore, session Session, id string) (Booking, error) {
	current, err := currentSession(session)
	if err != nil {
		return Booking{}, err
	}
	return visibleBooking(store, current, id)
}

func CancelBooking(store *BookingStore, session Session, id string, input CancelInput) (Booking, error) {
	current, err := currentSession(session)
	if err != nil {
		return Booking{}, err
	}
	booking, err := visibleBooking(store, current, id)
	if err != nil {
		return Booking{}, err
	}
	if booking.Status != StatusActive {
		return Booking{}, ErrAlreadyCancelled
	}
	booking.Status = StatusCancelled
	booking.Version++
	if e := store.Save(booking); e != nil {
		return Booking{}, e
	}
	return booking, nil
}
