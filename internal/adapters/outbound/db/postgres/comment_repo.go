package postgres

import (
	"1337B04RD/internal/domain/model"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresCommentRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresCommentRepo(pool *pgxpool.Pool) *PostgresCommentRepository {
	return &PostgresCommentRepository{pool: pool}
}

func (r *PostgresCommentRepository) Create(ctx context.Context, c model.Comment) error {
	query := `
		INSERT INTO comments (post_id, user_id, text, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id
	`
	return r.pool.QueryRow(ctx, query, c.PostID, c.ID, c.Text).Scan(&c.ID)
}

func (r *PostgresCommentRepository) GetByID(ctx context.Context, id int) (model.Comment, error) {
	var c model.Comment
	query := `SELECT id, post_id FROM comments WHERE id=$1`
	err := r.pool.QueryRow(ctx, query, id).Scan(&c.ID, &c.PostID)
	if err != nil {
		return model.Comment{}, err
	}
	return c, nil
}

func (r *PostgresCommentRepository) Delete(ctx context.Context, id int) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM comments WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("comment not found")
	}
	return nil
}
