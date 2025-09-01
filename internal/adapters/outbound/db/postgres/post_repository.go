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

func (r *PostgresPostRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM posts WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
func (r *PostgresPostRepository) GetByID(ctx context.Context, id int) (model.Post, error) {
	return model.Post{}, nil
}
