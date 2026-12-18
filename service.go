package roombook

import (
	"errors"
	"fmt"
)

var ErrRoomNotFound = errors.New("room not found")

type Finder interface{ Find(int64) (string, error) }

func RoomName(f Finder, id int64) (string, error) {
	name, err := f.Find(id)
	if err != nil {
		return "", fmt.Errorf("find room %d: %v", id, err)
	}
	return name, nil
}
