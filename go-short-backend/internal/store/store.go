package store

import (
	"database/sql"
	"errors"
)

var (
	ErrNotFound   = errors.New("Not found")
	ErrEmailTaken = errors.New("Email already registered")
)

type Store struct {
	Users *UserStore
	URLs  *URLStore
}

func New(db *sql.DB) *Store {
	return &Store{
		Users: &UserStore{db: db},
		URLs:  &URLStore{db: db},
	}
}
