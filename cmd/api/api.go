package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)


type application struct {
	config config
}

func(app *application) mount() http.Handler {
	router := chi.NewRouter()

  // A good base middleware stack
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

  // Set a timeout value on the request context (ctx), that will signal
  // through ctx.Done() that the request has timed out and further
  // processing should be stopped.
  router.Use(middleware.Timeout(60 * time.Second))

  router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("hi"))
	})

	// http.ListenAndServe(":3333", r)
	return router
}

func (app * application) run(handler http.Handler) error {
	server := &http.Server{
		Addr: app.config.addr,
		Handler: handler,
		WriteTimeout: time.Second * 30,
		ReadTimeout: time.Second * 10,
		IdleTimeout: time.Minute,
	}

	log.Printf("Servidor Rodando na porta: %s", app.config.addr)
	
	return server.ListenAndServe()
}

type config struct {
	addr string
	db dbConfig
}

type dbConfig struct {
	dsn string
}