package roombook

import "errors"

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

func (m *Memory) Find(id int64) (Room, bool) { r, ok := m.Rooms[id]; return r, ok }

type Service struct{ finder RoomFinder }

func NewService(f RoomFinder) (*Service, error) {
	if f == nil {
		return nil, errors.New("missing finder")
	}
	return &Service{finder: f}, nil
}
func NewMemoryService(m *Memory) (*Service, error) {
	if m == nil {
		return nil, errors.New("missing memory")
	}
	return NewService(m)
}
func (s *Service) Name(id int64) string {
	r, ok := s.finder.Find(id)
	if !ok {
		return "missing"
	}
	return r.Name
}
