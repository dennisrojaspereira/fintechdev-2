package main

import (
	"context"
	"fintech-go/apps/paymentsapi/http"
	"fintech-go/domains/payments/application"
	"fintech-go/infra/database/payments"
	"fintech-go/infra/messaging/pix"
	"log"
	"net/http"
	"os"
	"time"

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

	repo := payments.NewPgPixPaymentRepository(pool)
	gateway := pix.NewBacenPixGateway()
	createUC := application.NewCreatePixPaymentUseCase(repo, gateway)
	authorizeUC := application.NewAuthorizePixUseCase(repo, gateway)
	settleUC := application.NewSettlePixUseCase(repo, gateway)
	facade := http.NewPaymentsFacade(createUC, authorizeUC, settleUC, repo)

	mux := http.NewServeMux()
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
	log.Println("go payments-api listening on :" + port)
	log.Fatal(srv.ListenAndServe())
}
