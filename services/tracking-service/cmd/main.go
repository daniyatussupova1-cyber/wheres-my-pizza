package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"tracking-service/internal/config"
	"tracking-service/internal/logger"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	mode := flag.String("mode", "", "Required, tracking-service")

	port := flag.Int("port", 3002, "HTTP port for api")
	flag.Parse()

	configPath := os.Getenv("CONFIG_PATH")

	cfg := config.MustLoad(configPath)

	log := logger.SetupLogger(cfg.Env)

	if *mode != "tracking-service" {
		log.Error("mode must be tracking-service")
		os.Exit(1)
	}

	// TODO: Init storage: postgres
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.PostgresConfig.User, cfg.PostgresConfig.Pass, cfg.PostgresConfig.Host, cfg.PostgresConfig.Port, cfg.PostgresConfig.DB)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Error("failed connect to db", slog.Any("action", "db_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}

	_ = db
	_ = port

	// TODO: Init router: net/http

	// TODO: start server: 3002
}
