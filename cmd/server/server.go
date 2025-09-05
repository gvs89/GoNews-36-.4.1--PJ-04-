package main

import (
	"GoNews/pkg/api"
	"GoNews/pkg/storage"
	"GoNews/pkg/storage/mongo"
	"GoNews/pkg/storage/postgres"
	"log"
	"net/http"
	"time"
)

// Сервер GoNews.
type server struct {
	db  storage.Interface
	api *api.API
}

func main() {
	// Создаём объект сервера.
	var srv server

	// Создаём объекты баз данных.
	//
	// БД в памяти.
	//db := memdb.New()

	// Реляционная БД PostgreSQL.
	time.Sleep(10 * time.Second)
	db2, err := postgres.New("postgres://postgres:postgres@postgres:5432/postgres?sslmode=disable")
	if err != nil {
		log.Fatalf("Postgres connection error: %v", err)
	}

	// Документная БД MongoDB.
	time.Sleep(10 * time.Second)
	mongoConn := "mongodb://mongo:27017/"
	db3, err := mongo.New(mongoConn)
	if err != nil {
		log.Fatalf("MongoDB connection error: %v", err)
	}

	// Инициализируем хранилище сервера конкретной БД.
	// Выберите нужную базу данных, закомментировав остальные варианты.
	srv.db = db3 // По умолчанию используется база в памяти.
	//srv.db = db2 // Раскомментируйте для использования PostgreSQL.
	//srv.db = db // Раскомментируйте для использования MongoDB.

	// Убираем предупреждение о неиспользованных переменных.
	_, _ = db2, db3

	// Создаём объект API и регистрируем обработчики.
	srv.api = api.New(srv.db)

	// Запускаем веб-сервер на порту 8080 на всех интерфейсах.
	log.Println("Запуск сервера на :8080")
	err = http.ListenAndServe(":8080", srv.api.Router())
	if err != nil {
		log.Fatal(err)
	}
}
