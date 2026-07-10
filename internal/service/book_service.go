package service

import (
	"CRUD-BOOKS/internal/model"
	"CRUD-BOOKS/internal/store"
	"errors"
)

type Logger interface {
	Log()
}

type Service struct {
	store  store.Store
	logger Logger
}

// inyectar la dependencia del store en el service
func New(s store.Store) *Service {
	return &Service{
		store:  s,
		logger: nil,
	}
}

func (s *Service) ObtenTodosLosLibros() ([]*model.Libro, error) {
	return s.store.GetAll()
}

func (s *Service) ObtenLibroPorId(id int) (*model.Libro, error) {
	return s.store.GetById(id)
}

func (s *Service) CreaLibro(libro *model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("el título del libro no puede estar vacío")
	}
	return s.store.Create(libro)
}

func (s *Service) ActualizaLibro(id int, libro *model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("el título del libro no puede estar vacío")
	}
	return s.store.Update(id, libro)
}

func (s *Service) EliminaLibro(id int) error {
	return s.store.Delete(id)
}
