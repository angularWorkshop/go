package roombook

func LoadBooking(store *BookingStore, session Session, id string) (Booking, error) {
	booking, ok := store.Find(id)
	if !ok {
		return Booking{}, ErrBookingNotFound
	}
	return booking, nil
}

func CancelBooking(store *BookingStore, session Session, id string, input CancelInput) (Booking, error) {
	booking, ok := store.Find(id)
	if !ok {
		return Booking{}, ErrBookingNotFound
	}
	booking.Status = StatusCancelled
	booking.Version++
	if e := store.Save(booking); e != nil {
		return Booking{}, e
	}
	return booking, nil
}
