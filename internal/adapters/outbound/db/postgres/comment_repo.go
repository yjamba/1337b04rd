package postgres

import (
	"1337B04RD/internal/domain/model"
	"context"
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresCommentRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresCommentRepo(pool *pgxpool.Pool) *PostgresCommentRepo {
	return &PostgresCommentRepo{pool: pool}
}

func (r *PostgresCommentRepo) Create(ctx context.Context, c model.Comment) (string, error) {
	query := `
		INSERT INTO comments (id, post_id, session_id, reply_to_comment_id, text, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`

	now := time.Now()
	var id string
	err := r.pool.QueryRow(ctx, query,
		c.ID, c.PostID, c.SessionID, c.ReplyToCommentID, c.Text, now, now).Scan(&id)

	return id, err
}

func (r *PostgresCommentRepo) GetByID(ctx context.Context, id string) (model.Comment, error) {
	query := `
		SELECT id, post_id, session_id, text, created_at, updated_at
		FROM comments WHERE id = $1`

	var comment model.Comment
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&comment.ID, &comment.PostID, &comment.SessionID,
		&comment.Text, &comment.CreatedAt, &comment.UpdatedAt)

	return comment, err
}

func (r *PostgresCommentRepo) GetByPostID(ctx context.Context, postID string) ([]model.Comment, error) {
	query := `
		SELECT id, post_id, session_id, text, created_at, updated_at
		FROM comments 
		WHERE post_id = $1 
		ORDER BY created_at ASC`

	rows, err := r.pool.Query(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []model.Comment
	for rows.Next() {
		var comment model.Comment
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.SessionID,
			&comment.Text, &comment.CreatedAt, &comment.UpdatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, nil
}

func (r *PostgresCommentRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM comments WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *PostgresCommentRepo) PostExists(ctx context.Context, postID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM posts WHERE id = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, postID).Scan(&exists)
	return exists, err
}

func (r *PostgresCommentRepo) LastCommentTime(ctx context.Context, sessionID, postID string) (time.Time, error) {
	query := `
		SELECT created_at FROM comments 
		WHERE session_id = $1 AND post_id = $2 
		ORDER BY created_at DESC 
		LIMIT 1`

	var lastTime time.Time
	err := r.pool.QueryRow(ctx, query, sessionID, postID).Scan(&lastTime)
	if err == sql.ErrNoRows {
		return time.Time{}, nil
	}
	return lastTime, err
}

func (r *PostgresCommentRepo) CanUserDelete(ctx context.Context, commentID, userID string) (bool, error) {
	// Check if user is author of comment or has admin/moderator role
	query := `
		SELECT EXISTS(
			SELECT 1 FROM comments c
			JOIN sessions s ON c.session_id = s.id
			WHERE c.id = $1 AND (c.session_id = $2 OR s.role IN ('admin', 'moderator'))
		)`

	var canDelete bool
	err := r.pool.QueryRow(ctx, query, commentID, userID).Scan(&canDelete)
	return canDelete, err
}
