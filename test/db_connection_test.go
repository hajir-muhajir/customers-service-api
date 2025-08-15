package test

import (
	"os"
	"testing"

	"github.com/hajir-muhajir/customers-service-api/internal/config"
	"github.com/hajir-muhajir/customers-service-api/internal/infrastructure/db"
)

func TestDBConnection(t *testing.T) {

	required := []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_NAME"}
	missing := []string{}
	for _, k := range required {
		if os.Getenv(k) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		t.Skipf("Skipping DB connection test; missing env: %v", missing)
	}

	cfg := config.Load()
	dsn := cfg.DSN()

	sqlxDB, err := db.ConnectPostgres(dsn)
	if err != nil {
		t.Fatalf("failed to connect to DB: %v", err)
	}
	defer sqlxDB.Close()

	if err := sqlxDB.Ping(); err != nil {
		t.Fatalf("ping error: %v", err)
	}
}