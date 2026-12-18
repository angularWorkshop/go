package consumer

import "example.com/roomlabel"

func RoomKey(name string) string { return roomlabel.Key(name) }
