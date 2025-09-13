package postgres

import (
	"context"
	"fmt"
	"time"

	"1337B04RD/internal/domain/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresPostRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresPostRepo(pool *pgxpool.Pool) *PostgresPostRepository {
	return &PostgresPostRepository{pool: pool}
}

func (r *PostgresPostRepository) Create(ctx context.Context, post model.Post) error {
	fmt.Println("__Create__ Called")
	now := time.Now()

	query := `
        INSERT INTO posts (session_id, title, content, image_url, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	_, err := r.pool.Exec(ctx, query,
		post.SessionID,
		post.Title,
		post.Content,
		post.ImageURL, // напрямую
		now,
		now,
	)
	return err
}

func (r *PostgresPostRepository) GetByPostID(ctx context.Context, id string) (model.Post, error) {
	fmt.Println("__GetById__ called")
	query := `
        SELECT id, session_id, title, content, COALESCE(image_url, ''), created_at, updated_at, archived
        FROM posts
        WHERE id = $1`

	var post model.Post
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&post.ID,
		&post.SessionID,
		&post.Title,
		&post.Content,
		&post.ImageURL,
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.Archived,
	)
	if err != nil {
		return model.Post{}, err
	}
	return post, nil
}

func (r *PostgresPostRepository) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM posts WHERE id = $1`, id)
	return err
}

func (r *PostgresPostRepository) ListActivePosts(ctx context.Context, limit, offset int) ([]model.Post, error) {
	fmt.Println("__ListActivePosts__ called")
	query := `
        SELECT id, session_id, title, content, COALESCE(image_url, ''), created_at, updated_at
        FROM posts
        WHERE archived = false
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var post model.Post
		if err := rows.Scan(
			&post.ID,
			&post.SessionID,
			&post.Title,
			&post.Content,
			&post.ImageURL,
			&post.CreatedAt,
			&post.UpdatedAt,
		); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func (r *PostgresPostRepository) ListAllPosts(ctx context.Context, limit, offset int) ([]model.Post, error) {
	fmt.Println("ListALLPOSTS Called")
	query := `
        SELECT id, session_id, title, content, COALESCE(image_url, ''), created_at, updated_at, archived
        FROM posts
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var post model.Post
		if err := rows.Scan(
			&post.ID,
			&post.SessionID,
			&post.Title,
			&post.Content,
			&post.ImageURL,
			&post.CreatedAt,
			&post.UpdatedAt,
			&post.Archived,
		); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	fmt.Println("TOTAL POSTS:", len(posts))
	return posts, nil
}

func (r *PostgresPostRepository) Update(ctx context.Context, post model.Post) error {
	fmt.Printf("__Update__ called for PostID=%s\n", post.ID)

	query := `
        UPDATE posts 
        SET title = $1,
            content = $2,
            image_url = $3,
            updated_at = $4,
            archived = $5,
            expires_at = $6
        WHERE id = $7
    `

	result, err := r.pool.Exec(ctx, query,
		post.Title,
		post.Content,
		post.ImageURL,
		post.UpdatedAt,
		post.Archived,
		post.ExpiresAt,
		post.ID,
	)
	if err != nil {
		fmt.Printf("Update error: %v\n", err)
		return fmt.Errorf("failed to update post: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("post not found with ID: %s", post.ID)
	}

	fmt.Printf("Successfully updated post: %s\n", post.ID)
	return nil
}

const archivePost = `
UPDATE posts p
SET archived = TRUE,
    updated_at = NOW()
WHERE p.updated_at < NOW() - $1::interval
  AND EXISTS (
    SELECT 1 FROM comments c WHERE c.post_id = p.id
)
`

func (q *PostgresPostRepository) ArchivePost(ctx context.Context, interval time.Duration) error {
	_, err := q.pool.Exec(ctx, archivePost, interval)
	return err
}

const deleteOldPosts = `
DELETE FROM posts p
WHERE p.updated_at < NOW() - $1::interval
  AND NOT EXISTS (
    SELECT 1 FROM comments c WHERE c.post_id = p.id
)
`

func (q *PostgresPostRepository) DeleteOldPosts(ctx context.Context, interval time.Duration) error {
	_, err := q.pool.Exec(ctx, deleteOldPosts, interval)
	return err
}
