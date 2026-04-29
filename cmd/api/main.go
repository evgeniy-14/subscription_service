package main

import (
	"log"
	"net/http"
	"os"
	"subscription-service/internal/handlers"
	"subscription-service/internal/middleware"
	"subscription-service/internal/repository"
)

func main() {

	DATABASE_URL := os.Getenv("DATABASE_URL")

	// Инициализируем базу данных
	db, err := repository.Init(DATABASE_URL)
	if err != nil {
		log.Fatal("Error init DB: ", err)
	}
	defer db.Close()

	// Создаем таблицу subscriptions
	err_create_table := repository.CreateTableSubscriptions(db)
	if err_create_table != nil {
		log.Fatal("Error create table: ", err_create_table)
	}

	// Маршрутизация
	handler := handlers.NewSubscriptionHandler(db)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /subscriptions", middleware.Logging(handler.Create))
	mux.HandleFunc("GET /subscriptions", middleware.Logging(handler.List))
	mux.HandleFunc("GET /subscriptions/{id}", middleware.Logging(handler.GetByID))
	mux.HandleFunc("PUT /subscriptions/{id}", middleware.Logging(handler.Update))
	mux.HandleFunc("DELETE /subscriptions/{id}", middleware.Logging(handler.Delete))
	mux.HandleFunc("GET /subscriptions/total-cost", middleware.Logging(handler.TotalCost))

	mux.HandleFunc("GET /swagger/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./docs/swagger.yaml")
	})

	http.ListenAndServe(":8080", mux)
}
