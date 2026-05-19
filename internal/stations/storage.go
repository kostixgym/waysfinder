package stations

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Candidate struct {
	Code       string
	Title      string
	Region     string
	Similarity float32
}

type Storage struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Storage {
	return &Storage{pool: pool}
}

func (r *Storage) Resolve(ctx context.Context, query string) ([]Candidate, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT code, title, COALESCE(region, ''), 1.0::real AS sim
		FROM stations
		WHERE title_lower = $1
		LIMIT 5
	`, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Candidate
	for rows.Next() {
		var c Candidate
		if err := rows.Scan(&c.Code, &c.Title, &c.Region, &c.Similarity); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type StationRow struct {
	Code    string
	Title   string
	Country string
	Region  string
}

func (r *Storage) UpsertBatch(ctx context.Context, batch []StationRow) error {
	if len(batch) == 0 {
		return nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, s := range batch {
		_, err := tx.Exec(ctx, `
			INSERT INTO stations (code, title, title_lower, country, region, updated_at)
			VALUES ($1, $2, $3, $4, $5, now())
			ON CONFLICT (code) DO UPDATE
			SET title = EXCLUDED.title,
			    title_lower = EXCLUDED.title_lower,
			    country = EXCLUDED.country,
			    region = EXCLUDED.region,
			    updated_at = now()
		`, s.Code, s.Title, strings.ToLower(s.Title), s.Country, s.Region)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *Storage) Count(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM stations`).Scan(&n)
	return n, err
}
