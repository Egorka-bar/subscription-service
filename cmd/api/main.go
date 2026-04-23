package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"subscription-service/internal/handler"
	"subscription-service/internal/repository"
	"subscription-service/internal/service"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "subscription-service/docs" // сгенерированная документация
)

// @title Subscription Service API
// @version 1.0
// @description REST API for managing user subscriptions (test task for Effective Mobile)
// @host localhost:8080
// @BasePath /

func main() {
	log.Println("Starting subscription service...")

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env")
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"), os.Getenv("DB_SSLMODE"))

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("Cannot connect to database:", err)
	}
	log.Println("Database connected")

	repo := repository.NewSubscriptionRepository(db)
	svc := service.NewSubscriptionService(repo)
	hdl := handler.NewSubscriptionHandler(svc)

	r := mux.NewRouter()

	// API routes
	r.HandleFunc("/subscriptions", hdl.CreateSubscription).Methods("POST")
	r.HandleFunc("/subscriptions", hdl.GetAllSubscriptions).Methods("GET")
	r.HandleFunc("/subscriptions/total", hdl.GetTotalSum).Methods("GET")    // ← перенеси сюда
	r.HandleFunc("/subscriptions/{id}", hdl.GetSubscription).Methods("GET") // ← теперь после total
	r.HandleFunc("/subscriptions/{id}", hdl.UpdateSubscription).Methods("PUT")
	r.HandleFunc("/subscriptions/{id}", hdl.DeleteSubscription).Methods("DELETE")

	// Swagger docs
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Health check
	r.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	}).Methods("GET")

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server listening on :%s", port)
	log.Printf("Swagger docs: http://localhost:%s/swagger/index.html", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
