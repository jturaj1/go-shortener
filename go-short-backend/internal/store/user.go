package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jturaj1/go-shortener/internal/models"
	"github.com/mattn/go-sqlite3"
)

type UserStore struct {
	db *sql.DB
}

func (s *UserStore) Create(ctx context.Context, email string, passwordHash string) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO users (email, password) VALUES (?, ?)`, email, passwordHash)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return 0, ErrEmailTaken
		}
		return 0, fmt.Errorf("create user: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

func (s *UserStore) GetByEmail(ctx context.Context, email string) (models.User, error) {
	var u models.User
	err := s.db.QueryRowContext(ctx, `SELECT id, email, password, created_at FROM users WHERE email = ?`, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}

	if err != nil {
		return models.User{}, fmt.Errorf("fetch user by email: %w", err)
	}

	return u, nil
}
