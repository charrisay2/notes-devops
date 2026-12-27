package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

// pool là connection pool dùng chung cho toàn bộ handler.
var pool *pgxpool.Pool

// schemaSQL chạy lúc khởi động (idempotent) — bảng notes thuộc user notes.
const schemaSQL = `
CREATE TABLE IF NOT EXISTS notes (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    content    TEXT        NOT NULL DEFAULT '',
    tags       TEXT[]      NOT NULL DEFAULT '{}',
    pinned     BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notes_updated_at ON notes (updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_notes_pinned ON notes (pinned);
CREATE INDEX IF NOT EXISTS idx_notes_tags ON notes USING GIN (tags);
`

// InitDB mở connection pool tới PostgreSQL và tạo bảng nếu chưa có.
func InitDB(ctx context.Context, dsn string) error {
	p, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("không tạo được pool: %w", err)
	}
	if err := p.Ping(ctx); err != nil {
		p.Close()
		return fmt.Errorf("không kết nối được PostgreSQL: %w", err)
	}
	if _, err := p.Exec(ctx, schemaSQL); err != nil {
		p.Close()
		return fmt.Errorf("không tạo được schema: %w", err)
	}
	pool = p

	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM notes`).Scan(&n); err == nil {
		notesTotal.Set(float64(n))
	}
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("thiếu biến môi trường %s (xem .env.example)", key)
	}
	return v
}
