package middleware

import (
    "time"

    "github.com/gofiber/fiber/v2"
    "go.uber.org/zap"
)

// RequestLogger logs HTTP requests with duration and request ID
func RequestLogger(logger *zap.Logger) fiber.Handler {
    return func(c *fiber.Ctx) error {
        start := time.Now()
        
        // get request ID from context
        requestId, _ := c.Locals("requestId").(string)
        
        err := c.Next()
        
        duration := time.Since(start)
        
        logger.Sugar().Infow("request",
            "request_id", requestId,
            "method", c.Method(),
            "path", c.Path(),
            "status", c.Response().StatusCode(),
            "duration_ms", duration.Milliseconds(),
            "duration", duration.String(),
            "ip", c.IP(),
        )
        
        return err
    }
}
