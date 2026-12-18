package roombook

type Room struct {
	ID         int64
	Name       string
	NameKey    string
	Capacity   int
	PriceCents int64
	Equipment  []string
}
type RoomFinder interface{ Find(int64) (Room, bool) }
type Memory struct{ Rooms map[int64]Room }

func (m Memory) Find(id int64) (Room, bool) { r, ok := m.Rooms[id]; return r, ok }

type Single struct{ Room Room }

func (s Single) Find(id int64) (Room, bool) { return s.Room, s.Room.ID == id }
func Report(finder RoomFinder, id int64) string {
	r, ok := finder.Find(id)
	if !ok {
		return "missing"
	}
	return r.Name + "!"
}
