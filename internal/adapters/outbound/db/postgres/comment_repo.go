package postgres

import "github.com/jackc/pgx/v5/pgxpool"

type PostgresCommentRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresCommentRepo(pool *pgxpool.Pool) *PostgresCommentRepository {
	return &PostgresCommentRepository{pool: pool}
}
