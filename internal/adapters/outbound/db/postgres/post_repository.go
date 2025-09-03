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

func (r *PostgresPostRepository) Create(ctx context.Context, post model.Post) error {
	query := `
		INSERT INTO posts (user_id, title, content, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, created_at
	`
	row := r.pool.QueryRow(ctx, query, post.AuthorID, post.Title, post.Content)
	return row.Scan(&post.ID, &post.CreatedAt)
}

func (r *PostgresPostRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM posts WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
func (r *PostgresPostRepository) GetByID(ctx context.Context, id int) (model.Post, error) {
	var p model.Post
	query := `SELECT id, user_id, title, content, created_at FROM posts WHERE id=$1`
	err := r.pool.QueryRow(ctx, query, id).
		Scan(&p.ID, &p.AuthorID, &p.Title, &p.Content, &p.CreatedAt)
	if err != nil {
		return model.Post{}, err
	}
	return p, nil
}
