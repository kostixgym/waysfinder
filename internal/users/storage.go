package users

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kostixgym/waysfinder/internal/dialog"
)

type Storage struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Storage {
	return &Storage{pool: pool}
}

func (r *Storage) Pool() *pgxpool.Pool { return r.pool }

func (r *Storage) EnsureUser(ctx context.Context, telegramID int64, username string) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (telegram_id, username)
		VALUES ($1, $2)
		ON CONFLICT (telegram_id) DO UPDATE SET username = EXCLUDED.username
		RETURNING id
	`, telegramID, username).Scan(&id)
	if err != nil {
		return 0, err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO dialog_state (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, id)
	return id, err
}

type DialogState struct {
	State string
	Data  dialog.Data
}

func (r *Storage) GetState(ctx context.Context, userID int64) (DialogState, error) {
	var s DialogState
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT state, data FROM dialog_state WHERE user_id = $1
	`, userID).Scan(&s.State, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return DialogState{State: dialog.StateIdle}, nil
	}
	if err != nil {
		return s, err
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &s.Data); err != nil {
			return s, fmt.Errorf("unmarshal dialog data: %w", err)
		}
	}
	return s, nil
}

func (r *Storage) SaveState(ctx context.Context, userID int64, state string, data dialog.Data) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE dialog_state SET state = $2, data = $3, updated_at = now()
		WHERE user_id = $1
	`, userID, state, payload)
	return err
}
