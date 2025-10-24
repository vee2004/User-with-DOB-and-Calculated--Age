package main

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    "time"

    _ "github.com/go-sql-driver/mysql"
    "github.com/gofiber/fiber/v2"
    "github.com/joho/godotenv"

    "ainyx/internal/logger"
    "ainyx/internal/routes"
    dbsqlc "ainyx/db/sqlc"
)

func main() {
    // Load .env file if it exists
    _ = godotenv.Load()

    // Config from env
    dsn := os.Getenv("DB_DSN")
    if dsn == "" {
        // default for local dev
        dsn = "root:password@tcp(127.0.0.1:3306)/ainyx?parseTime=true"
    }

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    // DB connection
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatalf("failed to open db: %v", err)
    }
    
    db.SetConnMaxLifetime(time.Minute * 3)
    db.SetMaxOpenConns(10)
    db.SetMaxIdleConns(2)

    // quick ping
    if err := db.Ping(); err != nil {
        log.Fatalf("failed to ping db: %v", err)
    }

    // Logger
    lg, _ := logger.NewLogger()
    defer lg.Sync()

    // wire sqlc like store
    store := dbsqlc.New(db)

    app := fiber.New()

    // Setup routes
    routes.Setup(app, store, lg)

    addr := fmt.Sprintf(":%s", port)
    lg.Sugar().Infow("starting server", "addr", addr)
    if err := app.Listen(addr); err != nil {
        lg.Sugar().Fatalw("server failed", "err", err)
    }
}
