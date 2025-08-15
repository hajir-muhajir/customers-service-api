package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/hajir-muhajir/customers-service-api/internal/config"
	deliveryhttp "github.com/hajir-muhajir/customers-service-api/internal/delivery/http"
	"github.com/hajir-muhajir/customers-service-api/internal/infrastructure/db"
	"github.com/hajir-muhajir/customers-service-api/internal/repository/postgres"
	"github.com/hajir-muhajir/customers-service-api/internal/usecase"
)

func Run() {
    cfg := config.Load()

    dsn := cfg.DSN()

    sqlxDB, err := db.ConnectPostgres(dsn)
    if err != nil {
        log.Fatalf("db connect error: %v", err)
    }
    defer sqlxDB.Close()

    custRepo := postgres.NewCustomerRepository(sqlxDB)
    famRepo := postgres.NewFamilyRepository(sqlxDB)
    natRepo := postgres.NewNationalityRepository(sqlxDB)
    custUC := usecase.NewCustomerUsecase(custRepo)
    famUC := usecase.NewFamilyUsecase(famRepo, custRepo)
    natUC := usecase.NewNationalityUsecase(natRepo)


    router := deliveryhttp.NewRouter(custUC, famUC, natUC, cfg.APIKey)

    srv := &http.Server{
        Addr:              ":" + cfg.HTTPPort,
        Handler:           router,
        ReadHeaderTimeout: 10 * time.Second,
        ReadTimeout:       15 * time.Second,
        WriteTimeout:      15 * time.Second,
        IdleTimeout:       60 * time.Second,
    }

    go func() {
        log.Printf("HTTP server listening on :%s", cfg.HTTPPort)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("http server error: %v", err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, os.Interrupt)
    <-quit
    log.Println("Shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("server forced to shutdown: %v", err)
    }
    log.Println("Server stopped")
}