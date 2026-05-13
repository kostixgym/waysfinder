package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Pool() *pgxpool.Pool { return r.pool }

func (r *Repo) EnsureUser(ctx context.Context, telegramID int64, username string) (int64, error) {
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
	Data  map[string]any
}

func (r *Repo) GetState(ctx context.Context, userID int64) (DialogState, error) {
	var s DialogState
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT state, data FROM dialog_state WHERE user_id = $1
	`, userID).Scan(&s.State, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return DialogState{State: "idle", Data: map[string]any{}}, nil
	}
	if err != nil {
		return s, err
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &s.Data)
	}
	if s.Data == nil {
		s.Data = map[string]any{}
	}
	return s, nil
}

func (r *Repo) SaveState(ctx context.Context, userID int64, state string, data map[string]any) error {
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
