package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Item struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Store คือสิ่งที่ handler ต้องใช้ แยกเป็น interface เพื่อให้ test ใช้ของปลอมแทนฐานข้อมูลจริงได้
type Store interface {
	ListItems(ctx context.Context) ([]Item, error)
	AddItem(ctx context.Context, name string) (Item, error)
}

type PGStore struct{ Pool *pgxpool.Pool }

// Migrate สร้างตารางถ้ายังไม่มี (รันทุกครั้งที่ backend เริ่ม)
func (s *PGStore) Migrate(ctx context.Context) error {
	_, err := s.Pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS items (
		id         BIGSERIAL PRIMARY KEY,
		name       TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`)
	return err
}

func (s *PGStore) ListItems(ctx context.Context) ([]Item, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, name, created_at FROM items ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Name, &it.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *PGStore) AddItem(ctx context.Context, name string) (Item, error) {
	var it Item
	err := s.Pool.QueryRow(ctx,
		`INSERT INTO items (name) VALUES ($1) RETURNING id, name, created_at`, name,
	).Scan(&it.ID, &it.Name, &it.CreatedAt)
	return it, err
}
