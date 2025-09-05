package postgres

import (
	"GoNews/pkg/storage"
	"context"

	"github.com/jackc/pgx/v4/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

// New создаёт новый пул подключений к базе данных PostgreSQL.
func New(connString string) (*Store, error) {
	pool, err := pgxpool.Connect(context.Background(), connString)
	if err != nil {
		return nil, err
	}
	return &Store{pool: pool}, nil
}

// Posts возвращает список всех публикаций с именами авторов.
func (s *Store) Posts() ([]storage.Post, error) {
	rows, err := s.pool.Query(context.Background(), `
		SELECT p.id, p.title, p.content, p.author_id, a.name, p.created_at, p.published_at
		FROM posts p
		JOIN authors a ON p.author_id = a.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []storage.Post
	for rows.Next() {
		var p storage.Post
		err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.AuthorID, &p.AuthorName, &p.CreatedAt, &p.PublishedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func (s *Store) AddPost(p storage.Post) error {
	_, err := s.pool.Exec(context.Background(), `
		INSERT INTO posts (author_id, title, content, created_at, published_at)
		VALUES ($1, $2, $3, $4, $5)
	`, p.AuthorID, p.Title, p.Content, p.CreatedAt, p.PublishedAt)
	return err
}

func (s *Store) UpdatePost(p storage.Post) error {
	_, err := s.pool.Exec(context.Background(), `
		UPDATE posts
		SET author_id = $1, title = $2, content = $3, created_at = $4, published_at = $5
		WHERE id = $6
	`, p.AuthorID, p.Title, p.Content, p.CreatedAt, p.PublishedAt, p.ID)
	return err
}

func (s *Store) DeletePost(p storage.Post) error {
	_, err := s.pool.Exec(context.Background(), `DELETE FROM posts WHERE id = $1`, p.ID)
	return err
}
