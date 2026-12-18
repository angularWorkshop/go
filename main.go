package main

import (
	"bytes"
	"encoding/json"
)

type Room struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	NameKey    string   `json:"-"`
	Capacity   int      `json:"capacity"`
	PriceCents int64    `json:"priceCents"`
	Equipment  []string `json:"-"`
}

func EncodeRooms(rooms []Room) ([]byte, error) {
	if rooms == nil {
		rooms = []Room{}
	}
	return json.Marshal(rooms)
}
func EncodeRoomsStream(rooms []Room) ([]byte, error) {
	if rooms == nil {
		rooms = []Room{}
	}
	var b bytes.Buffer
	err := json.NewEncoder(&b).Encode(rooms)
	return b.Bytes(), err
}

func main() {}
