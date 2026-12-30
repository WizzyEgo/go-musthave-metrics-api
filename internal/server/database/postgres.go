// Package database открывает соединение с PostgreSQL для сервера метрик.
package database

import (
	"context"
	"database/sql"
	"errors"

	_ "github.com/jackc/pgx/v5/stdlib"

	"go-musthave-metrics-tpl/internal/retry"
)

// ErrNotConfigured возвращается, если строка подключения пустая или клиент не создан.
var ErrNotConfigured = errors.New("database is not configured")

// Client — обёртка над пулом соединений PostgreSQL.
type Client struct {
	db *sql.DB
}

// Open открывает пул соединений по DSN. Пустой DSN возвращает ErrNotConfigured.
func Open(dsn string) (*Client, error) {
	if dsn == "" {
		return nil, ErrNotConfigured
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	return &Client{db: db}, nil
}

// DB возвращает пул соединений или nil, если клиент не создан.
func (c *Client) DB() *sql.DB {
	if c == nil {
		return nil
	}
	return c.db
}

// Ping проверяет доступность базы и повторяет временные ошибки.
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.db == nil {
		return ErrNotConfigured
	}
	return retry.Do(ctx, func() error {
		err := c.db.PingContext(ctx)
		if retry.Postgres(err) {
			return retry.Retriable(err)
		}
		return err
	})
}

// Close закрывает пул соединений.
func (c *Client) Close() error {
	if c == nil || c.db == nil {
		return nil
	}
	return c.db.Close()
}
