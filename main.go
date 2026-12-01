package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var db = func() *pgxpool.Pool {
	db, err := pgxpool.New(context.Background(), "postgresql://postgres:postgres@localhost:5432/goboard")
	if err != nil {
		log.Printf("db error: %s", err.Error())
		os.Exit(1)
	}
	return db
}()

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /create", CreateJobPost)
	mux.HandleFunc("/", GetJobPosts)

	srv := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Printf("server error: %s", err.Error())
		os.Exit(1)
	}
}

func CreateJobPost(w http.ResponseWriter, r *http.Request) {
	
}

func GetJobPosts(w http.ResponseWriter, r *http.Request) {
}
