package mongo

import (
	"GoNews/pkg/storage"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Store содержит подключение к базе данных MongoDB.
type Store struct {
	client *mongo.Client
	db     *mongo.Database
}

// New создаёт новое подключение к базе данных MongoDB.
func New(connString string) (*Store, error) {
	clientOptions := options.Client().ApplyURI(connString)
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		return nil, err
	}
	err = client.Ping(context.Background(), nil)
	if err != nil {
		return nil, err
	}
	db := client.Database("gonews")
	return &Store{client: client, db: db}, nil
}

// Posts возвращает список всех публикаций.
func (s *Store) Posts() ([]storage.Post, error) {
	collection := s.db.Collection("posts")
	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())
	var posts []storage.Post
	for cursor.Next(context.Background()) {
		var p storage.Post
		err := cursor.Decode(&p)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

// AddPost добавляет новую публикацию с автоинкрементным ID.
func (s *Store) AddPost(p storage.Post) error {
	collection := s.db.Collection("posts")
	// Находим максимальный ID
	pipeline := []bson.M{
		{"$group": bson.M{"_id": nil, "maxID": bson.M{"$max": "$id"}}},
	}
	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		return err
	}
	defer cursor.Close(context.Background())
	var result struct {
		MaxID int `bson:"maxID"`
	}
	if cursor.Next(context.Background()) {
		err = cursor.Decode(&result)
		if err != nil {
			return err
		}
	} else {
		result.MaxID = 0
	}
	p.ID = result.MaxID + 1
	_, err = collection.InsertOne(context.Background(), p)
	return err
}

func (s *Store) UpdatePost(p storage.Post) error {
	collection := s.db.Collection("posts")
	filter := bson.M{"id": p.ID}
	update := bson.M{"$set": p}
	_, err := collection.UpdateOne(context.Background(), filter, update)
	return err
}

func (s *Store) DeletePost(p storage.Post) error {
	collection := s.db.Collection("posts")
	filter := bson.M{"id": p.ID}
	_, err := collection.DeleteOne(context.Background(), filter)
	return err
}
