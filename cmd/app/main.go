package main

import (
	"log"
	"net/http"
	"strings"

	"url-shortener/internal/config"
	"url-shortener/internal/handler"
	"url-shortener/internal/repository"
	"url-shortener/internal/service"
	"url-shortener/internal/storage"
)

func main() {
	cfg := config.Load()

	db, err := storage.NewPostgres(cfg.DBURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewPostgresRepository(db)
	linkService := service.NewLinkService(repo)
	linkHandler := handler.NewLinkHandler(linkService)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/shorten", linkHandler.Shorten)

	mux.HandleFunc("/links/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/stats") {
			linkHandler.GetStats(w, r)
			return
		}
		linkHandler.GetByID(w, r)
	})

	mux.HandleFunc("/", linkHandler.Redirect)

	server := &http.Server{
		Addr:    cfg.HTTPPort,
		Handler: mux,
	}

	log.Println("server started on", cfg.HTTPPort)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
