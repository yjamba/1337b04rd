package postgres

import (
	"1337B04RD/internal/domain/model"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresPostRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresPostRepo(pool *pgxpool.Pool) *PostgresPostRepository {
	return &PostgresPostRepository{pool: pool}
}

func (p *PostgresPostRepository) Create(ctx context.Context, post model.Post) error {
	return nil
}
