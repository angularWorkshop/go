package main

type Room struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	NameKey    string   `json:"-"`
	Capacity   int      `json:"capacity"`
	PriceCents int64    `json:"priceCents"`
	Equipment  []string `json:"-"`
}

func EncodeRooms(rooms []Room) ([]byte, error)       { return []byte("[]"), nil }
func EncodeRoomsStream(rooms []Room) ([]byte, error) { return []byte("[]"), nil }
func main()                                          {}
