package store

import (
	"CRUD-BOOKS/internal/model"
	"database/sql"
)

type Store interface {
	GetAll() ([]*model.Libro, error)
	GetById(id int) (*model.Libro, error)
	Create(book *model.Libro) (*model.Libro, error)
	Update(id int, book *model.Libro) (*model.Libro, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) Store {
	return &store{db: db}
}

func (s *store) GetAll() ([]*model.Libro, error) {
	rows, err := s.db.Query("SELECT * FROM books")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var libros []*model.Libro
	for rows.Next() {
		var b model.Libro
		if err := rows.Scan(&b.ID, &b.Titulo, &b.Autor); err != nil {
			return nil, err
		}

		libros = append(libros, &b)
	}

	return libros, nil
}

func (s *store) GetById(id int) (*model.Libro, error) {
	b := model.Libro{}
	q := "SELECT * FROM books WHERE id = ?"
	row := s.db.QueryRow(q, id)

	err := row.Scan(&b.ID, &b.Titulo, &b.Autor)
	if err != nil {
		return nil, err
	}

	return &b, nil
}

func (s *store) Create(libro *model.Libro) (*model.Libro, error) {
	q := "INSERT INTO books (title, author) VALUES (?, ?)"
	resp, err := s.db.Exec(q, libro.Titulo, libro.Autor)
	if err != nil {
		return nil, err
	}
	id, err := resp.LastInsertId()
	if err != nil {
		return nil, err
	}
	libro.ID = int(id)

	return libro, nil
}

func (s *store) Update(id int, libro *model.Libro) (*model.Libro, error) {
	q := "UPDATE books SET title = ?, author = ? WHERE id = ?"
	_, err := s.db.Exec(q, libro.Titulo, libro.Autor, id)
	if err != nil {
		return nil, err
	}
	libro.ID = id
	return libro, nil
}

func (s *store) Delete(id int) error {
	_, err := s.db.Exec("DELETE FROM books WHERE id = ?", id)
	if err != nil {
		return err
	}
	return nil
}
