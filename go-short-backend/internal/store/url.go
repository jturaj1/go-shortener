package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jturaj1/go-shortener/internal/models"
)

const urlColumns = `id, long_url, click_count, last_accessed, expires_at`

type URLStore struct {
	db *sql.DB
}

type scanner interface {
	Scan(dest ...any) error
}

func scanURL(row scanner) (models.URL, error) {
	var u models.URL
	err := row.Scan(&u.ID, &u.LongURL, &u.ClickCount, &u.LastAccessed, &u.ExpiresAt)
	return u, err
}

func (s *URLStore) getOne(ctx context.Context, query string, args ...any) (models.URL, error) {
	u, err := scanURL(s.db.QueryRowContext(ctx, query, args))
	if errors.Is(err, sql.ErrNoRows) {
		return models.URL{}, ErrNotFound
	}

	if err != nil {
		return models.URL{}, fmt.Errorf("get url: %w", err)
	}

	return u, nil
}

func (s *URLStore) Create(ctx context.Context, userID int64, longURL string) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO urls (long_url, user_id, expires_at)
		VALUES (?, ?, datetime('now', '+30 days'))`, longURL, userID)
	if err != nil {
		return 0, fmt.Errorf("create url: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create url: %w", err)
	}

	return id, nil
}

func (s *URLStore) Delete(ctx context.Context, id, userID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM urls WHERE user_id = ? AND id = ? `, userID, id)
	if err != nil {
		return fmt.Errorf("delete url: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete url: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *URLStore) GetByID(ctx context.Context, id int64) (models.URL, error) {
	return s.getOne(ctx, `SELECT `+urlColumns+` FROM urls WHERE id = ?`, id)
}

func (s *URLStore) GetForUser(ctx context.Context, id, userID int64) (models.URL, error) {
	return s.getOne(ctx, `SELECT `+urlColumns+` FROM urls WHERE id = ? AND user_id = ?`, id, userID)
}

func (s *URLStore) ListUserURLS(ctx context.Context, userID int64) ([]models.URL, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT ` +urlColumns+` FROM urls WHERE user_id = ? ORDER BY id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list urls: %w", err)
	}
	defer rows.Close()

	urls := []models.URL{}
	for rows.Next() {
		u, err := scanURL(rows)
		if err != nil {
			return nil, fmt.Errorf("list urls: %w", err)
		}
		urls = append(urls, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list urls: %w", err)
	}

	return urls, nil
}

func (s *URLStore) FindActive(ctx context.Context, userID int64, longURL string) (models.URL, error) {
	return s.getOne(ctx, `SELECT `+urlColumns+` FROM urls WHERE user_id = ? AND long_url = ? AND expires_at > datetime('now') LIMIT 1`, userID, longURL)
}

func (s *URLStore) RecordClick(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE urls SET click_count = click_count + 1, last_accessed = datetime('now') WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("update click count: %w", err)
	}
	return nil
}
