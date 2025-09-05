package memdb

import "GoNews/pkg/storage"

type Store struct{}

func New() *Store {
	return new(Store)
}

func (s *Store) Posts() ([]storage.Post, error) {
	return posts, nil
}

func (s *Store) AddPost(p storage.Post) error {
	posts = append(posts, p)
	return nil
}

func (s *Store) UpdatePost(p storage.Post) error {
	for i, post := range posts {
		if post.ID == p.ID {
			posts[i] = p
			return nil
		}
	}
	return nil
}

func (s *Store) DeletePost(p storage.Post) error {
	for i, post := range posts {
		if post.ID == p.ID {
			posts = append(posts[:i], posts[i+1:]...)
			return nil
		}
	}
	return nil
}

var posts = []storage.Post{
	{
		ID:      1,
		Title:   "Effective Go",
		Content: "Go is a new language. Although it borrows ideas from existing languages, it has unusual properties that make effective Go programs different in character from programs written in its relatives.",
	},
	{
		ID:      2,
		Title:   "The Go Memory Model",
		Content: "The Go memory model specifies the conditions under which reads of a variable in one goroutine can be guaranteed to observe values produced by writes to the same variable in a different goroutine.",
	},
}
