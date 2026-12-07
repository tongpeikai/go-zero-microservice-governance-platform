package main

import (
	"github.com/zeromicro/go-zero-microservice-governance-platform/internal/auth"
	"github.com/zeromicro/go-zero-microservice-governance-platform/internal/middleware"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	secret := os.Getenv("GZMP_JWT_SECRET")
	if secret == "" {
		log.Fatal("GZMP_JWT_SECRET must be set")
	}
	m, err := auth.NewManager(secret, time.Hour, 24*time.Hour)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.Handle("/api/", middleware.Identity(m, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("authenticated")) })))
	log.Println("gateway listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
