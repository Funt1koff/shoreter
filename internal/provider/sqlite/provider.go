package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
)

type Provider struct {
	db *sql.DB
}

func NewProvider(db *sql.DB) *Provider {
	return &Provider{db: db}
}

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func shorting() string {
	b := make([]byte, 5)

	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}

	return string(b)
}

func (p *Provider) Create(ctx context.Context, url string) (string, error) {
	id := shorting()
	if _, err := p.db.Exec("INSERT INTO links (link, short) VALUES ($1, $2)", url, id); err != nil {
		return "", fmt.Errorf("failed to insert provider %s: %w", id, err)
	}
	return id, nil
}

func (p *Provider) GetById(ctx context.Context, id string) (string, error) {
	var url string
	rows := p.db.QueryRow("SELECT link FROM links WHERE short = $1 limit 1", id)
	err := rows.Scan(&url)
	if err != nil {
		return "", fmt.Errorf("url not found %s: %w", id)
	}

	return url, nil
}

func (p *Provider) Close() {
	err := p.db.Close()
	if err != nil {
		_ = fmt.Errorf("failed to close sqlite connection: %v", err)
		return
	}
}
