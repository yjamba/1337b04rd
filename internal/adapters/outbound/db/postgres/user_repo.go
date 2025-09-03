package postgres

import (
	"1337B04RD/internal/domain/model"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepo(pool *pgxpool.Pool) *PostgresUserRepo {
	return &PostgresUserRepo{pool: pool}
}

func (r *PostgresUserRepo) Create(ctx context.Context, user model.User, passwordHash string) error {
	query := `
		INSERT INTO users (username, password_hash, email, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, created_at
	`
	row := r.pool.QueryRow(ctx, query, user.Name, passwordHash, user.Email)
	err := row.Scan(&user.ID, &user.CreatedAt)
	return err
}

func (r *PostgresUserRepo) GetByID(ctx context.Context, id int) (model.User, error) {
	var u model.User
	query := `SELECT id, username, email, created_at FROM users WHERE id=$1`
	err := r.pool.QueryRow(ctx, query, id).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		return model.User{}, err
	}
	return u, nil
}

func (r *PostgresUserRepo) Delete(ctx context.Context, id int) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("user not found")
	}
	return nil
}
