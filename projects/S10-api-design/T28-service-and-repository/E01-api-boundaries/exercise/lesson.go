package main

import (
	"errors"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo} }
func (s *Service) save(id int64, in Input) (Room, error) {
	clean, e := in, error(nil)
	if e != nil {
		return Room{}, e
	}
	return s.repo.Save(id, clean)
}
func (s *Service) Create(in Input) (Room, error) { return s.save(0, in) }
func (s *Service) Update(id int64, in Input) (Room, error) {
	if id <= 0 {
		return Room{}, ErrInvalid
	}
	return s.save(id, in)
}
func (s *Service) Get(id int64) (Room, error) { return s.repo.Get(id) }
func (s *Service) List() []Room               { return s.repo.List() }
func (s *Service) Delete(id int64) error      { return s.repo.Delete(id) }

var _ = errors.Is
