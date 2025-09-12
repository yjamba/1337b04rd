package postgres

import (
	"1337B04RD/internal/domain/model"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresCommentRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresCommentRepo(pool *pgxpool.Pool) *PostgresCommentRepo {
	return &PostgresCommentRepo{pool: pool}
}

// Create создает новый комментарий
func (r *PostgresCommentRepo) Create(ctx context.Context, comment model.Comment) (string, error) {
	query := `
        INSERT INTO comments (post_id, session_id, text, reply_to_comment_id, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id
    `

	var replyTo interface{}
	if comment.ReplyToCommentID != nil {
		replyTo = *comment.ReplyToCommentID
	} else {
		replyTo = nil
	}

	fmt.Printf("Create comment with: ID=%s, PostID=%s, SessionID=%s, Text=%s, ReplyTo=%v\n",
		comment.ID, comment.PostID, comment.SessionID, comment.Text, replyTo)

	var returnedID string
	err := r.pool.QueryRow(ctx, query,
		comment.PostID,
		comment.SessionID,
		comment.Text,
		replyTo,
		comment.CreatedAt,
		comment.UpdatedAt,
	).Scan(&returnedID)

	if err != nil {
		fmt.Printf("Create error: %v\n", err)
		return "", err
	}

	fmt.Printf("Create successful, returned ID: %s\n", returnedID)
	return returnedID, nil
}

// GetByID возвращает комментарий по ID
func (r *PostgresCommentRepo) GetByID(ctx context.Context, id string) (model.Comment, error) {
	query := `
        SELECT id, post_id, session_id, text, reply_to_comment_id, created_at, updated_at
        FROM comments WHERE id = $1
    `

	var comment model.Comment
	var replyTo *string

	err := r.pool.QueryRow(ctx, query, id).Scan( // ← Исправлено: r.pool.QueryRow вместо r.db.QueryRowContext
		&comment.ID,
		&comment.PostID,
		&comment.SessionID,
		&comment.Text,
		&replyTo,
		&comment.CreatedAt,
		&comment.UpdatedAt,
	)

	if err != nil {
		return model.Comment{}, err
	}

	comment.ReplyToCommentID = replyTo
	return comment, nil
}

func (r *PostgresCommentRepo) GetByPostID(ctx context.Context, postID string) ([]model.Comment, error) {
	query := `
		SELECT c.id, c.post_id, c.session_id, c.text, c.reply_to_comment_id, c.created_at, c.updated_at, s.username,
		s.avatar_url
		FROM comments c
		JOIN sessions s ON c.session_id = s.id
		WHERE c.post_id = $1 
		ORDER BY c.created_at ASC`

	rows, err := r.pool.Query(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []model.Comment
	for rows.Next() {
		var comment model.Comment
		var replyTo *string

		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.SessionID,
			&comment.Text,
			&replyTo,
			&comment.CreatedAt,
			&comment.UpdatedAt,
			&comment.Username,
			&comment.AvatarURL,
		)
		if err != nil {
			return nil, err
		}
		comment.ReplyToCommentID = replyTo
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
	fmt.Printf("PostExists checking for postID: %s\n", postID)
	query := `SELECT EXISTS(SELECT 1 FROM posts WHERE id = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, postID).Scan(&exists)
	if err != nil {
		fmt.Printf("PostExists error: %v\n", err)
		return false, err
	}
	fmt.Printf("PostExists result: %v\n", exists)
	return exists, nil
}

func (r *PostgresCommentRepo) LastCommentTime(ctx context.Context, sessionID, postID string) (time.Time, error) {
	fmt.Printf("LastCommentTime for sessionID: %s, postID: %s\n", sessionID, postID)
	query := `
        SELECT created_at FROM comments 
        WHERE session_id = $1 AND post_id = $2 
        ORDER BY created_at DESC 
        LIMIT 1`

	var lastTime time.Time
	err := r.pool.QueryRow(ctx, query, sessionID, postID).Scan(&lastTime)
	if err != nil {
		// Проверяем что это действительно "no rows", а не другая ошибка
		if strings.Contains(err.Error(), "no rows") {
			fmt.Println("LastCommentTime: no previous comments found")
			return time.Time{}, nil
		}
		fmt.Printf("LastCommentTime error: %v\n", err)
		return time.Time{}, err
	}
	fmt.Printf("LastCommentTime found: %v\n", lastTime)
	return lastTime, nil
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
