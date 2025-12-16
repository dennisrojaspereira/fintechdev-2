package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"fintech-go/modules/payments/api"
	"fintech-go/modules/payments/application"
	"fintech-go/modules/payments/infra/persistence"
	"fintech-go/modules/payments/infra/pix"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	mux := http.NewServeMux()

	repo := persistence.NewPgPixPaymentRepository(pool)
	gateway := pix.NewBacenPixGateway()
	createUC := application.NewCreatePixPaymentUseCase(repo, gateway)
	authorizeUC := application.NewAuthorizePixUseCase(repo, gateway)
	settleUC := application.NewSettlePixUseCase(repo, gateway)
	facade := api.NewPaymentsFacade(createUC, authorizeUC, settleUC, repo)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	facade.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Println("go-service listening on :" + port)
	log.Fatal(srv.ListenAndServe())
}

func _unused(_ ...any) { _ = strconv.ErrRange }
