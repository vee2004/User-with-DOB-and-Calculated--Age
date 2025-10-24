package routes

import (
    "github.com/gofiber/fiber/v2"
    "go.uber.org/zap"

    dbsqlc "ainyx/db/sqlc"
    "ainyx/internal/handler"
    "ainyx/internal/middleware"
    "ainyx/internal/service"
)

func Setup(app *fiber.App, store *dbsqlc.Store, lg *zap.Logger) {
    // middleware - order matters!
    app.Use(middleware.RequestID())
    app.Use(middleware.RequestLogger(lg))
    
    usvc := service.NewUserService(store)
    uh := handler.NewUserHandler(usvc, lg)

    api := app.Group("/users")
    api.Post("/", uh.Create)
    api.Get("/", uh.List)
    api.Get("/:id", uh.Get)
    api.Put("/:id", uh.Update)
    api.Delete("/:id", uh.Delete)
}
